package autonomy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// storeFor is the away store of the checkout at root under o's home.
func storeFor(t *testing.T, root string, o Options) Store {
	t.Helper()
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// keepWord is the n-th step's words: a token no other step carries, then
// filler to make the step long.
func keepWord(n int) string {
	return fmt.Sprintf("keepword-%03d %s", n, strings.Repeat("w ", 230))
}

// queueAndSettle queues the n-th step and settles it as an agent's session
// does, by the given words.
func queueAndSettle(t *testing.T, root string, o Options, n int, by string) (QueuedStep, error) {
	t.Helper()
	if _, err := queueStep(root, keepWord(n), o); err != nil {
		t.Fatalf("queueing step %d: %v", n, err)
	}
	var h string
	for _, q := range queueOf(t, root, o) {
		if q.Open() && strings.HasPrefix(q.Step, fmt.Sprintf("keepword-%03d ", n)) {
			h = q.ID()
		}
	}
	if h == "" {
		t.Fatalf("step %d is not open in the queue", n)
	}
	_, q, err := SettleStep(root, h, by, Caller{Agent: "CLAUDECODE", Session: "sess-keep"}, o)
	return q, err
}

// TestEverySettledStepIsPrintedPastTheQueueBudget: settling and queueing past
// the queue's budget lets no settled step go; `abcd mode back` prints the
// words of every one, and the listing reads every one back.
func TestEverySettledStepIsPrintedPastTheQueueBudget(t *testing.T) {
	root, o := awayFor(t)
	const settled = 40
	for n := 0; n < settled; n++ {
		if _, err := queueAndSettle(t, root, o, n, "superseded by a later step"); err != nil {
			t.Fatalf("settling step %d: %v", n, err)
		}
	}
	for n := settled; n < settled+20; n++ {
		if _, err := queueStep(root, keepWord(n), o); err != nil {
			if errors.Is(err, ErrQueueFull) {
				break
			}
			t.Fatal(err)
		}
	}
	rec, err := storeFor(t, root, o).Read()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(rec.SettledSteps()); got != settled {
		t.Errorf("%d settled steps read back, want %d", got, settled)
	}
	if rec.ShedSettled != 0 {
		t.Errorf("ShedSettled = %d, want 0: no settled step is let go", rec.ShedSettled)
	}
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Join(res.Lines, "\n")
	for n := 0; n < settled; n++ {
		if !strings.Contains(lines, fmt.Sprintf("settled: keepword-%03d ", n)) {
			t.Errorf("mode back's lines lack settled step %d", n)
		}
	}
}

// TestASettleIsRefusedWhenTheSettledFileIsFull: once settled.json would pass
// its bound the settle is refused, naming the file and saying the step stays
// open; the step is still open and no file of the store changed.
func TestASettleIsRefusedWhenTheSettledFileIsFull(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	by := strings.Repeat("r", MaxSettledByLen)
	var refused error
	n := 0
	for ; n < 300 && refused == nil; n++ {
		_, refused = queueAndSettle(t, root, o, n, by)
	}
	if refused == nil {
		t.Fatalf("%d settles were never refused", n)
	}
	if !strings.Contains(refused.Error(), "settled.json") || !strings.Contains(refused.Error(), "stays open") {
		t.Errorf("refusal %q, want it to name settled.json and say the step stays open", refused)
	}
	var open bool
	for _, q := range queueOf(t, root, o) {
		if strings.HasPrefix(q.Step, fmt.Sprintf("keepword-%03d ", n-1)) {
			open = q.Open()
		}
	}
	if !open {
		t.Errorf("the refused step %d is not open", n-1)
	}
	before := snapshotStore(t, st)
	h := ""
	for _, q := range queueOf(t, root, o) {
		if q.Open() {
			h = q.ID()
		}
	}
	// The same settling of the same step, refused again: nothing written.
	if _, _, err := SettleStep(root, h, by, Caller{Agent: "CLAUDECODE", Session: "sess-keep"}, o); err == nil {
		t.Fatal("a second settle past the bound was accepted")
	}
	if after := snapshotStore(t, st); !equalSnapshots(before, after) {
		t.Errorf("a refused settle changed the store:\nbefore %v\nafter  %v", keys(before), keys(after))
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if rec.ShedSettled != 0 || len(rec.SettledSteps()) != n-1 {
		t.Errorf("%d settled kept, %d let go; want %d kept and none let go", len(rec.SettledSteps()), rec.ShedSettled, n-1)
	}
}

func snapshotStore(t *testing.T, st Store) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	entries, err := os.ReadDir(st.Dir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() == LockFile {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(st.Dir(), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = raw
	}
	return out
}

func equalSnapshots(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}

func keys(m map[string][]byte) []string {
	var out []string
	for k, v := range m {
		out = append(out, fmt.Sprintf("%s:%d", k, len(v)))
	}
	return out
}

// TestASettleNeedsNoRoomInTheQueue: a queue full of open steps still takes a
// settling, and, the settled step having left it, a new step after.
func TestASettleNeedsNoRoomInTheQueue(t *testing.T) {
	root, o := awayFor(t)
	full := false
	for n := 0; n < 200 && !full; n++ {
		if _, err := queueStep(root, keepWord(n), o); err != nil {
			if !errors.Is(err, ErrQueueFull) {
				t.Fatal(err)
			}
			full = true
		}
	}
	for n := 0; n < 400; n++ {
		if _, err := queueStep(root, fmt.Sprintf("x%d", n), o); err != nil {
			if !errors.Is(err, ErrQueueFull) {
				t.Fatal(err)
			}
			break
		}
	}
	q := queueOf(t, root, o)
	if _, _, err := SettleStep(root, q[0].ID(), strings.Repeat("r", 150), Caller{}, o); err != nil {
		t.Fatalf("a settle in a full queue was refused: %v", err)
	}
	if _, err := queueStep(root, "a new step after the settle", o); err != nil {
		t.Fatalf("the queue refused a new step once a step was settled: %v", err)
	}
}

// v0191 is the away record as v0.19.1 reads and writes it, every field it
// knows and no other: an older build's write is this struct written back.
type v0191Record struct {
	SchemaVersion int         `json:"schema_version"`
	SetBy         string      `json:"set_by"`
	SetFrom       string      `json:"set_from"`
	Start         time.Time   `json:"start"`
	Until         time.Time   `json:"until"`
	OpenEnded     bool        `json:"open_ended"`
	HoldPushes    bool        `json:"hold_pushes"`
	Queue         []v0191Step `json:"queue"`
	HandedBack    []struct {
		Branch string    `json:"branch"`
		Head   string    `json:"head"`
		At     time.Time `json:"at"`
	} `json:"handed_back"`
	Stops  []Stop `json:"stops"`
	Closed *struct {
		By   string    `json:"by"`
		From string    `json:"from"`
		At   time.Time `json:"at"`
	} `json:"closed,omitempty"`
	DroppedStops     int `json:"dropped_stops,omitempty"`
	DroppedHandBacks int `json:"dropped_handed_back,omitempty"`
	DroppedSteps     int `json:"dropped_queue,omitempty"`
}

type v0191Step struct {
	Step string    `json:"step"`
	At   time.Time `json:"at"`
	From string    `json:"from"`
}

// olderBuildWrites rewrites record.json as v0.19.1 does: read into its own
// struct, a stop added, and the whole struct written back under the lock.
func olderBuildWrites(t *testing.T, st Store, now time.Time) {
	t.Helper()
	if err := st.WithLock(func() error {
		raw, err := os.ReadFile(st.RecordPath())
		if err != nil {
			return err
		}
		var r v0191Record
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		r.Stops = append(r.Stops, Stop{Kind: StopNoNextLook, Count: 1, First: now, Last: now})
		out, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(st.RecordPath(), append(out, '\n'), 0o600)
	}); err != nil {
		t.Fatal(err)
	}
}

// TestAnOlderBuildsWriteKeepsTheNewerFields: a v0.19.1 write of record.json
// erases nothing added since: the class still refuses an agent's settle, a
// settled step is still listed settled, and the record's, the hand-back's
// and the closing's newer fields read back as they were.
func TestAnOlderBuildsWriteKeepsTheNewerFields(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	now := o.now()
	if _, err := QueueStepAct(root, "publish the release", "publish", false, o); err != nil {
		t.Fatal(err)
	}
	if _, err := queueAndSettle(t, root, o, 1, "dcn-settled-for-the-test"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordHandBack("feat/x", strings.Repeat("a", 40), "the forge's conflict, replaced", now); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Update(func(cur *Record) (*Record, error) {
		cur.ShedSettled = 2
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	was, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	olderBuildWrites(t, st, now)
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Stops) != len(was.Stops)+1 {
		t.Fatalf("the older build's stop is not read back: %d stops, want %d", len(rec.Stops), len(was.Stops)+1)
	}
	var publish QueuedStep
	for _, q := range rec.Queue {
		if q.Step == "publish the release" {
			publish = q
		}
	}
	if publish.Act != "publish" {
		t.Errorf("the step's class is %q after an older build's write, want publish", publish.Act)
	}
	if got := rec.SettledSteps(); len(got) != 1 || got[0].Settled.By != "dcn-settled-for-the-test" || !got[0].Settled.Agent || got[0].Settled.Session != "sess-keep" {
		t.Errorf("settled steps after an older build's write = %+v, want the one settled by an agent", got)
	}
	if rec.SentinelLaid != was.SentinelLaid || len(rec.HomeDirs) != len(was.HomeDirs) || rec.ShedSettled != 2 {
		t.Errorf("record fields after an older build's write: sentinel %v, home dirs %d, shed %d; want %v, %d, 2", rec.SentinelLaid, len(rec.HomeDirs), rec.ShedSettled, was.SentinelLaid, len(was.HomeDirs))
	}
	if len(rec.HandedBack) != 1 || rec.HandedBack[0].Note != "the forge's conflict, replaced" {
		t.Errorf("hand-backs after an older build's write = %+v, want the note kept", rec.HandedBack)
	}
	if _, _, err := SettleStep(root, publish.ID(), "an agent's word", Caller{Agent: "CLAUDECODE"}, o); !errors.Is(err, ErrSettleReserved) {
		t.Errorf("an agent's settle of the classed step after an older build's write: %v, want ErrSettleReserved", err)
	}

	// An agent's session closes the record; an older build's write of the
	// closed record leaves it unacknowledged, still in front of the person.
	if _, err := Back(root, Caller{Agent: "CLAUDECODE", Session: "sess-close"}, o); err != nil {
		t.Fatal(err)
	}
	olderBuildWrites(t, st, now)
	rec, err = st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Unacknowledged() || rec.Closed.Session != "sess-close" {
		t.Errorf("closing after an older build's write = %+v, want an agent's, unacknowledged, session sess-close", rec.Closed)
	}
	if len(rec.SettledSteps()) != 1 {
		t.Errorf("%d settled steps on the closed record, want 1", len(rec.SettledSteps()))
	}
}

// TestAnOldShapeRecordMovesOnTheNextWrite: a record written before the split,
// its settled steps and newer fields inside record.json, reads whole, and the
// next write moves them out of record.json with nothing lost.
func TestAnOldShapeRecordMovesOnTheNextWrite(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	now := o.now()
	cur, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	cur.SentinelLaid = true
	cur.ShedSettled = 4
	cur.HomeDirs = []HomeDir{{Name: "Documents"}}
	cur.HomeDirsUnwatched = 3
	cur.CarriedFromAgent = &Closing{By: "alice", From: root, At: now, Agent: true, Session: "sess-old"}
	cur.HandedBack = []HandBack{{Branch: "feat/y", Head: strings.Repeat("b", 40), At: now, Note: "a note kept"}}
	cur.Queue = []QueuedStep{
		{Step: "an open step under a class", At: now, From: root, Act: "publish", Handle: "aaaa0001"},
		{Step: "a settled step", At: now, From: root, Handle: "aaaa0002", Settled: &Settling{By: "dcn-old", From: root, At: now, Agent: true, Session: "sess-s"}},
		{Step: "a settled classed step", At: now, From: root, Act: "embargo-approve", Handle: "aaaa0003", Settled: &Settling{By: "the person", From: root, At: now}},
		{Step: "an open step shown", At: now, From: root, Handle: "aaaa0004", ShownToPerson: true},
	}
	raw, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.WithLock(func() error { return os.WriteFile(st.RecordPath(), append(raw, '\n'), 0o600) }); err != nil {
		t.Fatal(err)
	}
	read, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Queue) != 4 || len(read.SettledSteps()) != 2 {
		t.Fatalf("the old-shape record reads %d steps, %d settled; want 4 and 2", len(read.Queue), len(read.SettledSteps()))
	}
	if _, err := queueStep(root, "a step after the move", o); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(st.RecordPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{`"settled"`, `"act"`, `"handle"`, `"sentinel_laid"`, `"shed_settled"`, `"home_dirs"`, `"carried_from_agent"`, `"note"`, `"shown_to_person"`, "a settled step"} {
		if bytes.Contains(onDisk, []byte(gone)) {
			t.Errorf("record.json still holds %s after the next write", gone)
		}
	}
	settledRaw, err := os.ReadFile(filepath.Join(st.Dir(), "settled.json"))
	if err != nil || !bytes.Contains(settledRaw, []byte("a settled step")) || !bytes.Contains(settledRaw, []byte("a settled classed step")) {
		t.Fatalf("settled.json = %q, err %v; want both settled steps in it", settledRaw, err)
	}
	got, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	want := append(cur.Queue, QueuedStep{})
	if len(got.Queue) != len(want) {
		t.Fatalf("queue after the move = %+v, want %d steps", got.Queue, len(want))
	}
	for i, q := range cur.Queue {
		g := got.Queue[i]
		if g.Step != q.Step || g.Act != q.Act || g.Handle != q.Handle || g.ShownToPerson != q.ShownToPerson || (g.Settled == nil) != (q.Settled == nil) {
			t.Errorf("step %d after the move = %+v, want %+v", i, g, q)
		}
		if s, w := g.Settled, q.Settled; w != nil && (s.By != w.By || s.From != w.From || !s.At.Equal(w.At) || s.Session != w.Session || s.Agent != w.Agent) {
			t.Errorf("step %d's settling after the move = %+v, want %+v", i, *g.Settled, *q.Settled)
		}
	}
	if !got.SentinelLaid || got.ShedSettled != 4 || len(got.HomeDirs) != 1 || got.HomeDirsUnwatched != 3 || got.CarriedFromAgent == nil || got.CarriedFromAgent.Session != "sess-old" {
		t.Errorf("record fields after the move = sentinel %v shed %d dirs %d unwatched %d carried %+v", got.SentinelLaid, got.ShedSettled, len(got.HomeDirs), got.HomeDirsUnwatched, got.CarriedFromAgent)
	}
	if len(got.HandedBack) != 1 || got.HandedBack[0].Note != "a note kept" {
		t.Errorf("hand-backs after the move = %+v", got.HandedBack)
	}
}

// TestRecordSchemaVersionStaysOne: record.json keeps schema_version 1, the
// number every release up to v0.19.1 reads; `abcd mode back` in those
// replaces a record of any other number with an empty closed one.
func TestRecordSchemaVersionStaysOne(t *testing.T) {
	if SchemaVersion != 1 {
		t.Fatalf("SchemaVersion = %d, want 1", SchemaVersion)
	}
	root, o := awayFor(t)
	if _, err := queueAndSettle(t, root, o, 1, "dcn-x"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(storeFor(t, root, o).RecordPath())
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(raw, &v); err != nil || v.SchemaVersion != 1 {
		t.Errorf("record.json schema_version = %d, err %v, want 1", v.SchemaVersion, err)
	}
}

// TestMergeReadsASettledStepOnceAndCarriesAnUnreadFile: a step settled in
// settled.json and still open in record.json (a write cut short between the
// two) is read once, as settled; a settled.json written for another record
// is carried while it lacks the printed marker, and left out once it has it.
func TestMergeReadsASettledStepOnceAndCarriesAnUnreadFile(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	open := QueuedStep{Step: "the step", At: now, From: "/copy"}
	settled := open
	settled.Handle = open.ID()
	settled.Settled = &Settling{By: "dcn-x", At: now}
	r := &Record{Start: now, SetBy: "alice", SetFrom: "/copy", Queue: []QueuedStep{open}}
	r.merge(&settledDoc{SchemaVersion: 1, Record: r.stamp(), Steps: []QueuedStep{settled}}, nil)
	if len(r.Queue) != 1 || r.Queue[0].Open() {
		t.Fatalf("queue = %+v, want the one step, settled", r.Queue)
	}
	other := recordStamp{Start: now.Add(-time.Hour), SetBy: "alice", SetFrom: "/copy"}
	for _, unread := range []bool{true, false} {
		r := &Record{Start: now, SetBy: "alice", SetFrom: "/copy"}
		r.merge(&settledDoc{SchemaVersion: 1, Record: other, Printed: !unread, Steps: []QueuedStep{settled}}, nil)
		if got := len(r.SettledSteps()); (got == 1) != unread {
			t.Errorf("unread %v: %d settled steps carried", unread, got)
		}
	}
}

// TestAnUnreadableSideFileIsRefusedAndNeverReplaced: a settled.json that does
// not parse refuses every read that writes, naming it; `abcd mode back` still
// ends the mode, saying so, and leaves the file as it stands.
func TestAnUnreadableSideFileIsRefusedAndNeverReplaced(t *testing.T) {
	root, o := awayFor(t)
	if _, err := queueAndSettle(t, root, o, 1, "dcn-x"); err != nil {
		t.Fatal(err)
	}
	st := storeFor(t, root, o)
	p := filepath.Join(st.Dir(), SettledFile)
	if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := queueStep(root, "another step", o); !errors.Is(err, ErrUnsafe) || !strings.Contains(err.Error(), SettledFile) {
		t.Errorf("queueing over an unreadable settled.json: %v, want ErrUnsafe naming it", err)
	}
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(res.Notes, "\n"), SettledFile) || res.Record == nil || res.Record.Closed == nil {
		t.Errorf("back: notes %q, record %+v; want a note naming settled.json and the record closed", res.Notes, res.Record)
	}
	if raw, err := os.ReadFile(p); err != nil || string(raw) != "{not json" {
		t.Errorf("settled.json = %q, err %v; want it left as it stood", raw, err)
	}
	if _, err := SetAway(root, "", false, o); !errors.Is(err, ErrUnsafe) || !strings.Contains(err.Error(), "move it out") {
		t.Errorf("setting the mode over an unreadable settled.json: %v, want a refusal saying to move it out", err)
	}
}

// TestSettledFullIsARefusal: the settle's refusal at settled.json's bound is
// ErrSettledFull, which the front door maps to a refusal.
func TestSettledFullIsARefusal(t *testing.T) {
	r := &Record{}
	long := strings.Repeat("w ", 240)
	now := time.Now()
	var err error
	for n := 0; n < 400 && err == nil; n++ {
		if e := r.AddStep(fmt.Sprintf("%d %s", n, long), "/copy", now); e != nil {
			t.Fatal(e)
		}
		_, err = r.Settle(r.OpenSteps()[0].ID(), strings.Repeat("r", MaxSettledByLen), "/copy", Caller{}, now)
	}
	if !errors.Is(err, ErrSettledFull) {
		t.Fatalf("settling past settled.json's bound: %v, want ErrSettledFull", err)
	}
	if len(r.OpenSteps()) != 1 || r.settledFileLen() > MaxFileBytes {
		t.Errorf("%d open steps, settled.json %d bytes; want the refused step open and the file within %d", len(r.OpenSteps()), r.settledFileLen(), MaxFileBytes)
	}
}
