package autonomy

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// olderBuildCloses closes record.json as v0.19.1's `abcd mode back` does: read
// into its own struct, the closing set, and the whole struct written back;
// it never reads or writes settled.json.
func olderBuildCloses(t *testing.T, st Store, now time.Time) {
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
		r.Closed = &struct {
			By   string    `json:"by"`
			From string    `json:"from"`
			At   time.Time `json:"at"`
		}{By: "alice", From: "/older", At: now}
		out, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(st.RecordPath(), append(out, '\n'), 0o600)
	}); err != nil {
		t.Fatal(err)
	}
}

// TestSettingTheModeCarriesSettledStepsNoBackOfThisBuildPrinted: a record an
// older build's `abcd mode back` closed never printed its settled steps, so
// setting the mode again carries them into the new record, and the person's
// `abcd mode back` prints them; once this build's back has printed them,
// setting the mode again starts with none.
func TestSettingTheModeCarriesSettledStepsNoBackOfThisBuildPrinted(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueAndSettle(t, root, o, 7, "dcn-settled-before-the-older-back"); err != nil {
		t.Fatal(err)
	}
	olderBuildCloses(t, st, o.now())
	later := o
	later.Now = func() time.Time { return o.now().Add(time.Minute) }
	if _, err := SetAway(root, "", false, later); err != nil {
		t.Fatal(err)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got := rec.SettledSteps(); len(got) != 1 || !strings.HasPrefix(got[0].Step, "keepword-007 ") {
		t.Fatalf("settled steps after setting the mode again = %+v, want the one the older back never printed", got)
	}
	res, err := Back(root, Caller{}, later)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(res.Lines, "\n"); !strings.Contains(lines, "settled: keepword-007 ") {
		t.Fatalf("mode back's lines lack the carried settled step:\n%s", lines)
	}
	again := o
	again.Now = func() time.Time { return o.now().Add(2 * time.Minute) }
	if _, err := SetAway(root, "", false, again); err != nil {
		t.Fatal(err)
	}
	if rec, err = st.Read(); err != nil {
		t.Fatal(err)
	}
	if got := rec.SettledSteps(); len(got) != 0 {
		t.Errorf("settled steps after this build's back printed them = %+v, want none carried", got)
	}
}

// TestTheFallbackClosingKeepsTheAgentMark: when the closed record cannot be
// written whole and a closed record without its lines is written instead, an
// agent's closing keeps its mark and session in extras.json, so the record
// still waits for the person's acknowledgement.
func TestTheFallbackClosingKeepsTheAgentMark(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	now := o.now()
	cur, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	// An old-shape record whose settled steps alone pass settled.json's
	// bound: the full write fails on them.
	for n := 0; n < 140; n++ {
		cur.Queue = append(cur.Queue, QueuedStep{Step: keepWord(n), At: now, From: root, Handle: shortHash(keepWord(n)),
			Settled: &Settling{By: strings.Repeat("r", 150), From: root, At: now}})
	}
	raw, err := json.MarshalIndent(cur, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.WithLock(func() error { return os.WriteFile(st.RecordPath(), append(raw, '\n'), 0o600) }); err != nil {
		t.Fatal(err)
	}
	res, err := Back(root, Caller{Agent: "CLAUDECODE", Session: "sess-fallback"}, o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(res.Notes, "\n"), "could not be written whole") {
		t.Fatalf("notes %q: the fallback was not taken; the fixture needs more", res.Notes)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if rec == nil || rec.Closed == nil || !rec.Closed.Agent || rec.Closed.Session != "sess-fallback" || !rec.Unacknowledged() {
		t.Errorf("closing after the fallback = %+v, want an agent's, session sess-fallback, unacknowledged", rec.Closed)
	}
}
