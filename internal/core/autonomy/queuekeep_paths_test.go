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

var pathsAgent = Caller{Agent: "CLAUDECODE", Session: "sess-paths"}

// after is o with its clock moved d past o's.
func after(o Options, d time.Duration) Options {
	now := o.now()
	o.Now = func() time.Time { return now.Add(d) }
	return o
}

func mustRead(t *testing.T, st Store) *Record {
	t.Helper()
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if rec == nil {
		t.Fatal("no record reads")
	}
	return rec
}

func mustWrite(t *testing.T, p string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func mustFile(t *testing.T, p string) []byte {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func mustRemove(t *testing.T, p string) {
	t.Helper()
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
}

// keptCopies are the store's files named name plus a suffix.
func keptCopies(st Store, name string) []string {
	m, _ := filepath.Glob(filepath.Join(st.Dir(), name+".*"))
	return m
}

func queueClassed(t *testing.T, root, words string, o Options) {
	t.Helper()
	if _, err := QueueStepAct(root, words, "publish", false, o); err != nil {
		t.Fatal(err)
	}
}

func openStep(t *testing.T, rec *Record, words string) QueuedStep {
	t.Helper()
	for _, q := range rec.OpenSteps() {
		if strings.HasPrefix(q.Step, words) {
			return q
		}
	}
	t.Fatalf("no open step %q among %+v", words, rec.Queue)
	return QueuedStep{}
}

// olderBuildSets writes record.json as v0.19.1's `abcd mode autonomous` does
// over a closed record: a fresh one, nothing carried.
func olderBuildSets(t *testing.T, st Store, now time.Time) {
	t.Helper()
	raw, err := json.MarshalIndent(v0191Record{SchemaVersion: 1, SetBy: "alice", SetFrom: "/older", Start: now, Until: now.Add(time.Hour)}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), append(raw, '\n'))
}

func wantAgentClose(t *testing.T, rec *Record) {
	t.Helper()
	if !rec.Unacknowledged() || !rec.Closed.Agent || rec.Closed.Session != pathsAgent.Session {
		t.Errorf("closing = %+v, want an agent's, unacknowledged, session %s", rec.Closed, pathsAgent.Session)
	}
}

// TestAnAgentsBackOverAnUnreadableRecordStaysInFront: the stub written in its
// place says an agent closed it, extras.json is kept with record.json, and the
// person's view names both copies.
func TestAnAgentsBackOverAnUnreadableRecordStaysInFront(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	mustWrite(t, st.RecordPath(), []byte(`{"schema_version": 1, "queue": [`))
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	rec := mustRead(t, st)
	wantAgentClose(t, rec)
	lines := strings.Join(rec.Lines(), "\n")
	for _, name := range []string{RecordFile, ExtrasFile} {
		copies := keptCopies(st, name)
		if len(copies) != 1 {
			t.Fatalf("kept copies of %s: %v, want one", name, copies)
		}
		if !strings.Contains(lines, filepath.Base(copies[0])) {
			t.Errorf("the closed record's lines %q do not name %s", lines, filepath.Base(copies[0]))
		}
	}
	if c := keptCopies(st, ExtrasFile); len(c) == 1 && !bytes.Contains(mustFile(t, c[0]), []byte(`"publish"`)) {
		t.Errorf("the kept %s lacks the step's class", ExtrasFile)
	}
}

// TestAnAgentsBackOverUnreadableExtrasKeepsTheMark: the unreadable file is
// kept aside, a new one holds the agent's mark, and the carried step, whose
// class is now unknown, is not an agent's to settle.
func TestAnAgentsBackOverUnreadableExtrasKeepsTheMark(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	bad := []byte("{not json")
	mustWrite(t, filepath.Join(st.Dir(), ExtrasFile), bad)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	rec := mustRead(t, st)
	wantAgentClose(t, rec)
	copies := keptCopies(st, ExtrasFile)
	if len(copies) != 1 || !bytes.Equal(mustFile(t, copies[0]), bad) {
		t.Fatalf("kept copies of %s: %v, want the unreadable file as it stood", ExtrasFile, copies)
	}
	if len(keptCopies(st, RecordFile)) != 1 {
		t.Errorf("record.json was not kept with it")
	}
	later := after(o, time.Minute)
	if _, err := SetAway(root, "", false, later); err != nil {
		t.Fatal(err)
	}
	q := openStep(t, mustRead(t, st), "publish the release")
	if _, _, err := SettleStep(root, q.ID(), "an agent's word", pathsAgent, later); !errors.Is(err, ErrSettleReserved) {
		t.Errorf("an agent's settle of a step whose class was lost: %v, want ErrSettleReserved", err)
	}
}

// TestAnAgentsBackIsRefusedWhenTheMarkCannotBeKept: with no name free to keep
// the unreadable extras.json under, the agent's close changes nothing, and the
// person's own close still goes through.
func TestAnAgentsBackIsRefusedWhenTheMarkCannotBeKept(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	mustWrite(t, filepath.Join(st.Dir(), ExtrasFile), []byte("{not json"))
	stamp := o.now().UTC().Format("20060102T150405Z")
	for i := 1; i < 120; i++ {
		for _, kind := range []string{".unreadable-", ".kept-"} {
			name := ExtrasFile + kind + stamp
			if i > 1 {
				name = fmt.Sprintf("%s-%d", name, i)
			}
			mustWrite(t, filepath.Join(st.Dir(), name), []byte("taken"))
		}
	}
	before := mustFile(t, st.RecordPath())
	if _, err := Back(root, pathsAgent, o); err == nil {
		t.Error("an agent's close whose mark cannot be kept was accepted")
	} else if !strings.Contains(err.Error(), "own terminal") {
		t.Errorf("refusal %q does not say what to do", err)
	}
	if !bytes.Equal(before, mustFile(t, st.RecordPath())) {
		t.Error("the refused close changed record.json")
	}
	res, err := Back(root, Caller{}, o)
	if err != nil || res.Record == nil || res.Record.Closed == nil {
		t.Errorf("the person's own close: %+v, err %v; want the record closed", res.Record, err)
	}
}

// TestTheFallbackClosingKeepsACopyOfWhatItReplaces: the stub without lines
// replaces no record that is not first kept.
func TestTheFallbackClosingKeepsACopyOfWhatItReplaces(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	now := o.now()
	cur := mustRead(t, st)
	cur.Queue = []QueuedStep{{Step: "an open step nobody has seen", At: now, From: root, Handle: "0000aaaa"}}
	for n := 0; n < 140; n++ {
		cur.Queue = append(cur.Queue, QueuedStep{Step: keepWord(n), At: now, From: root, Handle: shortHash(keepWord(n)),
			Settled: &Settling{By: strings.Repeat("r", 150), From: root, At: now}})
	}
	raw, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), append(raw, '\n'))
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	rec := mustRead(t, st)
	wantAgentClose(t, rec)
	copies := keptCopies(st, RecordFile)
	if len(copies) != 1 || !bytes.Contains(mustFile(t, copies[0]), []byte("an open step nobody has seen")) {
		t.Fatalf("kept copies %v, want one holding the open step", copies)
	}
	if lines := strings.Join(rec.Lines(), "\n"); !strings.Contains(lines, filepath.Base(copies[0])) {
		t.Errorf("lines %q do not name the copy", lines)
	}
}

// TestASetCutShortKeepsTheEarlierRecordsFields: a set that wrote extras.json
// and not record.json leaves the earlier record reading whole: the agent's
// mark, the class and, on the next set, the queue.
func TestASetCutShortKeepsTheEarlierRecordsFields(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	earlier := mustFile(t, st.RecordPath())
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), earlier)
	rec := mustRead(t, st)
	wantAgentClose(t, rec)
	if q := openStep(t, rec, "publish the release"); q.Act != "publish" {
		t.Errorf("the step's class is %q after a set cut short, want publish", q.Act)
	}
	// Cut short a second time, the earlier record's fields are still there.
	if _, err := SetAway(root, "", false, after(o, 2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), earlier)
	wantAgentClose(t, mustRead(t, st))
	if _, err := SetAway(root, "", false, after(o, 3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if q := openStep(t, mustRead(t, st), "publish the release"); q.Act != "publish" {
		t.Errorf("the carried step's class is %q, want publish", q.Act)
	}
}

// TestARemovedRecordLosesNoSettledStep: with record.json gone, the side files
// are read, the settled step no back printed is carried, and the views say
// record.json is missing.
func TestARemovedRecordLosesNoSettledStep(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueAndSettle(t, root, o, 3, "dcn-before-the-removal"); err != nil {
		t.Fatal(err)
	}
	queueClassed(t, root, "publish the release", o)
	mustRemove(t, st.RecordPath())
	later := after(o, time.Minute)
	if _, err := SetAway(root, "", false, later); err != nil {
		t.Fatal(err)
	}
	rec := mustRead(t, st)
	lines := strings.Join(rec.Lines(), "\n")
	if !strings.Contains(lines, "settled: keepword-003 ") || !strings.Contains(lines, RecordFile+" was missing") {
		t.Errorf("lines after setting the mode over a removed record.json:\n%s\nwant the settled step and record.json named", lines)
	}
}

// TestAMissingSideFileIsNamed: a side file removed though its traces say it
// existed is named, and a step whose class it held is not an agent's to
// settle.
func TestAMissingSideFileIsNamed(t *testing.T) {
	for _, name := range []string{ExtrasFile, SettledFile} {
		t.Run(name, func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			if _, err := queueAndSettle(t, root, o, 4, "dcn-x"); err != nil {
				t.Fatal(err)
			}
			queueClassed(t, root, "publish the release", o)
			mustRemove(t, filepath.Join(st.Dir(), name))
			rec := mustRead(t, st)
			if lines := strings.Join(rec.Lines(), "\n"); !strings.Contains(lines, name+" is missing") {
				t.Errorf("lines do not name the missing %s:\n%s", name, lines)
			}
			if name == ExtrasFile {
				q := openStep(t, rec, "publish the release")
				if _, _, err := SettleStep(root, q.ID(), "an agent's word", pathsAgent, o); !errors.Is(err, ErrSettleReserved) {
					t.Errorf("an agent's settle with %s missing: %v, want ErrSettleReserved", name, err)
				}
			}
			// The name stays with the record through its next write.
			if _, err := queueStep(root, "another step", o); err != nil {
				t.Fatal(err)
			}
			if lines := strings.Join(mustRead(t, st).Lines(), "\n"); !strings.Contains(lines, name+" is missing") {
				t.Errorf("after a write the missing %s is no longer named:\n%s", name, lines)
			}
		})
	}
}

// TestAClosingSurvivesARemovedExtrasFile: with extras.json gone nobody can say
// the person closed the record, so it stays in front of them.
func TestAClosingSurvivesARemovedExtrasFile(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	mustRemove(t, filepath.Join(st.Dir(), ExtrasFile))
	if !mustRead(t, st).Unacknowledged() {
		t.Error("the record reads as closed by the person")
	}
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	openStep(t, mustRead(t, st), "publish the release")
}

// TestAStepWithNoKnownClassIsNotAnAgentsToSettle: a step an older build queued
// carries no class abcd can read, so the person settles it.
func TestAStepWithNoKnownClassIsNotAnAgentsToSettle(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	var r v0191Record
	if err := json.Unmarshal(mustFile(t, st.RecordPath()), &r); err != nil {
		t.Fatal(err)
	}
	r.Queue = append(r.Queue, v0191Step{Step: "queued by an older build", At: o.now(), From: root})
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), append(raw, '\n'))
	q := openStep(t, mustRead(t, st), "queued by an older build")
	if _, _, err := SettleStep(root, q.ID(), "an agent's word", pathsAgent, o); !errors.Is(err, ErrSettleReserved) {
		t.Errorf("an agent's settle: %v, want ErrSettleReserved", err)
	}
	if _, _, err := SettleStep(root, q.ID(), "the person's word", Caller{}, o); err != nil {
		t.Errorf("the person's settle: %v", err)
	}
}

// TestThePersonsBackPrintsSettledStepsNoBackPrinted: after an older build's
// back closed the record, or over a record that cannot be read, the person's
// own back prints them, once.
func TestThePersonsBackPrintsSettledStepsNoBackPrinted(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, st Store, now time.Time){
		"closed by an older build": olderBuildCloses,
		"record unreadable": func(t *testing.T, st Store, _ time.Time) {
			mustWrite(t, st.RecordPath(), []byte("{"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			if _, err := queueAndSettle(t, root, o, 5, "dcn-x"); err != nil {
				t.Fatal(err)
			}
			spoil(t, st, o.now())
			res, err := Back(root, Caller{}, o)
			if err != nil {
				t.Fatal(err)
			}
			if lines := strings.Join(res.Lines, "\n"); !strings.Contains(lines, "settled: keepword-005 ") {
				t.Errorf("the person's back lacks the settled step: %q", lines)
			}
			res, err = Back(root, Caller{}, after(o, time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Lines) != 0 {
				t.Errorf("a second back printed %q again", res.Lines)
			}
		})
	}
}

// TestAnAgentsCloseAnOlderBuildSetOverIsNamed: the person never acknowledged
// it, so the record an older build set over it says so, and goes on saying so
// after this build writes extras.json.
func TestAnAgentsCloseAnOlderBuildSetOverIsNamed(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(time.Minute))
	later := after(o, 2*time.Minute)
	for _, when := range []string{"before a write", "after a write"} {
		lines := strings.Join(mustRead(t, st).Lines(), "\n")
		if !strings.Contains(lines, pathsAgent.Session) || !strings.Contains(lines, "publish") {
			t.Errorf("%s, lines %q do not name the agent's close and the class of the step lost", when, lines)
		}
		if _, err := queueStep(root, "a step "+when, later); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAStepWithInvalidUTF8KeepsItsClass: the words are made valid before the
// step is keyed, so the next read finds its class and handle.
func TestAStepWithInvalidUTF8KeepsItsClass(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	words := "publish the release \xc3"
	queueClassed(t, root, words, o)
	q := openStep(t, mustRead(t, st), "publish the release")
	if q.Act != "publish" || q.Handle == "" {
		t.Errorf("the step reads back with class %q and handle %q", q.Act, q.Handle)
	}
	if _, _, err := SettleStep(root, q.ID(), "an agent's word", pathsAgent, o); !errors.Is(err, ErrSettleReserved) {
		t.Errorf("an agent's settle: %v, want ErrSettleReserved", err)
	}
	queued, _, err := QueueStepOnceAct(root, words, "publish", o)
	if err != nil || queued {
		t.Errorf("the same words offered again: queued %v, err %v; want not queued twice", queued, err)
	}
}

// fillSettled settles steps until settled.json holds exactly MaxFileBytes, or
// the store refuses the last settle that would take it there.
func fillSettled(t *testing.T, root string, o Options) {
	t.Helper()
	p := filepath.Join(storeFor(t, root, o).Dir(), SettledFile)
	size := func() int { return len(mustFile(t, p)) }
	n := 0
	settle := func(words, by int) error {
		n++
		step := fmt.Sprintf("f%04d", n)
		step += strings.Repeat("w", words-len(step))
		if _, err := queueStep(root, step, o); err != nil {
			t.Fatal(err)
		}
		var h string
		for _, q := range queueOf(t, root, o) {
			if q.Open() && q.Step == step {
				h = q.ID()
			}
		}
		_, _, err := SettleStep(root, h, strings.Repeat("r", by), pathsAgent, o)
		return err
	}
	if err := settle(100, 100); err != nil {
		t.Fatal(err)
	}
	first := size()
	if err := settle(100, 100); err != nil {
		t.Fatal(err)
	}
	base := size() - first - 200
	for MaxFileBytes-size() > base+700 {
		if err := settle(100, 100); err != nil {
			if errors.Is(err, ErrSettledFull) {
				return
			}
			t.Fatal(err)
		}
	}
	want := MaxFileBytes - size() - base
	words := min(500, want-1)
	if err := settle(words, want-words); err != nil && !errors.Is(err, ErrSettledFull) {
		t.Fatal(err)
	}
}

// TestAFullSettledFileNeverStopsTheAcknowledgement: a settled.json filled to
// the last byte the store accepts still takes the printed marker.
func TestAFullSettledFileNeverStopsTheAcknowledgement(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	fillSettled(t, root, o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	if _, err := Acknowledge(root, Caller{}, o); err != nil {
		t.Fatalf("the person's acknowledgement was refused: %v", err)
	}
	if _, err := SetAway(root, "", false, after(o, time.Minute)); err != nil {
		t.Fatal(err)
	}
	if n := len(mustRead(t, st).SettledSteps()); n != 0 {
		t.Errorf("%d settled steps carried after the acknowledgement printed them", n)
	}
}

// TestAMarkerThatCannotBeWrittenRefusesNothing: a settled.json too full for
// its printed marker (one a build with no margin wrote) refuses neither the
// acknowledgement nor the close, and the close replaces no record.
func TestAMarkerThatCannotBeWrittenRefusesNothing(t *testing.T) {
	for _, ack := range []bool{true, false} {
		t.Run(fmt.Sprintf("ack=%v", ack), func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			if _, err := queueAndSettle(t, root, o, 6, "probe"); err != nil {
				t.Fatal(err)
			}
			queueClassed(t, root, "publish the release", o)
			p := filepath.Join(st.Dir(), SettledFile)
			raw := mustFile(t, p)
			pad := strings.Repeat("p", MaxFileBytes-len(raw)-5)
			mustWrite(t, p, bytes.Replace(raw, []byte(`"by": "probe`), []byte(`"by": "probe`+pad), 1))
			if ack {
				if _, err := Back(root, pathsAgent, o); err != nil {
					t.Fatal(err)
				}
				if _, err := Acknowledge(root, Caller{}, o); err != nil {
					t.Fatalf("the acknowledgement was refused: %v", err)
				}
			} else {
				res, err := Back(root, Caller{}, o)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(strings.Join(res.Notes, "\n"), "could not be written whole") {
					t.Errorf("the record was replaced: %q", res.Notes)
				}
			}
			openStep(t, mustRead(t, st), "publish the release")
		})
	}
}

// TestASettledLineCleansAStoredHandle: a handle that is not one abcd writes is
// never printed.
func TestASettledLineCleansAStoredHandle(t *testing.T) {
	q := QueuedStep{Step: "s", Handle: "\x1b[2Jx", Settled: &Settling{By: "b"}}
	if line := q.SettledLine(); strings.ContainsRune(line, '\x1b') {
		t.Errorf("the settled line holds an escape: %q", line)
	}
}
