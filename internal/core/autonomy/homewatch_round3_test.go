package autonomy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// awayLosingA sets the away mode in a managed copy whose home holds a and
// b, then removes a, and returns the copy, its home and when it was set.
func awayLosingA(t *testing.T) (root, home string, now time.Time) {
	t.Helper()
	root, home = managedCopy(t)
	mkdirs(t, home, "a", "b")
	now = time.Now().Truncate(time.Second)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	return root, home, now
}

// wantNamesAOnly fails unless alarm names ~/a as gone and not ~/b.
func wantNamesAOnly(t *testing.T, what, alarm string) {
	t.Helper()
	if !strings.Contains(alarm, `"~/a" (gone)`) || strings.Contains(alarm, `"~/b"`) {
		t.Errorf("%s: alarm %q, want it naming ~/a as gone, and not ~/b", what, alarm)
	}
}

// TestBackAgainAfterAnAgentsCloseNamesAMissingHomeDir: an agent's session
// ends the mode with ~/a gone; a later `abcd mode back`, the agent's or the
// person's, finds nothing to end but still names ~/a, because the person
// has not yet read that close.
func TestBackAgainAfterAnAgentsCloseNamesAMissingHomeDir(t *testing.T) {
	root, home, now := awayLosingA(t)
	res, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "the agent's back", res.HomeDirsAlarm)
	for _, c := range []Caller{agentCaller, {}} {
		res, err = Back(root, c, fixedOptions(home, now.Add(2*time.Minute)))
		if err != nil {
			t.Fatal(err)
		}
		if res.State != "none" {
			t.Errorf("back again (%+v): state %q, want none", c, res.State)
		}
		wantNamesAOnly(t, fmt.Sprintf("back again (%+v)", c), res.HomeDirsAlarm)
	}
}

// TestSetAwayAgainAfterAnAgentsCloseKeepsAMissingHomeDir: setting the mode
// again over a record an agent's session closed, not yet acknowledged,
// keeps watching ~/a, which had gone, and says so.
func TestSetAwayAgainAfterAnAgentsCloseKeepsAMissingHomeDir(t *testing.T) {
	root, home, now := awayLosingA(t)
	if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	var said string
	o := fixedOptions(home, now.Add(2*time.Minute))
	o.HomeDirsMissing = func(alarm string) { said = alarm }
	rec, err := SetAway(root, "", false, o)
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "set again over the agent's close", said)
	if !slices.Contains(rec.HomeDirNames(), "a") {
		t.Errorf("set again: the record watches %q, want ~/a still among them", rec.HomeDirNames())
	}
	wantNamesAOnly(t, "the stop check after the set", storeOf(t, root, home).AwayAlarm(rec, now.Add(3*time.Minute)))
}

// storeOf is the away store of root under home.
func storeOf(t *testing.T, root, home string) Store {
	t.Helper()
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// TestStopCheckWatchesARecordAnAgentClosed: the stop check goes on reading
// the sentinel and the watched directories while the record an agent's
// session closed waits for the person, and stops once they acknowledge it;
// the person's own close ends it at once.
func TestStopCheckWatchesARecordAnAgentClosed(t *testing.T) {
	root, home := managedCopy(t)
	mkdirs(t, home, "a", "b")
	now := time.Now().Truncate(time.Second)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	st := storeOf(t, root, home)
	at := now.Add(2 * time.Minute)
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got := st.AwayAlarm(rec, at); got != "" {
		t.Fatalf("agent-closed, all in place: alarm %q, want none", got)
	}
	if err := os.Remove(filepath.Join(home, "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(st.SentinelPath()); err != nil {
		t.Fatal(err)
	}
	got := st.AwayAlarm(rec, at)
	wantNamesAOnly(t, "agent-closed, ~/a gone", got)
	if !strings.Contains(got, "has gone") {
		t.Errorf("agent-closed, sentinel gone: alarm %q, want it naming the sentinel", got)
	}
	if _, err := Acknowledge(root, Caller{}, fixedOptions(home, at)); err != nil {
		t.Fatal(err)
	}
	if rec, err = st.Read(); err != nil {
		t.Fatal(err)
	}
	if got := st.AwayAlarm(rec, at); got != "" {
		t.Errorf("acknowledged: alarm %q, want none", got)
	}

	root, home, now = awayLosingA(t)
	if _, err := Back(root, Caller{}, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	st = storeOf(t, root, home)
	if rec, err = st.Read(); err != nil {
		t.Fatal(err)
	}
	if got := st.AwayAlarm(rec, now.Add(2*time.Minute)); got != "" {
		t.Errorf("the person's own close: alarm %q, want none", got)
	}
}

// TestAnAgentsCloseKeepsWhatWasMissing: the close records the watched
// directories missing at that moment, eight by name and the rest counted,
// and a view shows them beside what is missing now, so a directory made
// again under its name before the person looks is still told.
func TestAnAgentsCloseKeepsWhatWasMissing(t *testing.T) {
	root, home := managedCopy(t)
	names := []string{"a"}
	for i := range 10 {
		names = append(names, fmt.Sprintf("d%02d", i))
	}
	mkdirs(t, home, append(names, "b")...)
	now := time.Now().Truncate(time.Second)
	if _, err := SetAway(root, "", false, fixedOptions(home, now)); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if err := os.Remove(filepath.Join(home, n)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	st := storeOf(t, root, home)
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	c := rec.Closed
	if c == nil || len(c.HomeDirsMissing) != 8 || c.HomeDirsMissingMore != 3 {
		t.Fatalf("closing %+v, want eight missing named and three more counted", c)
	}
	if c.HomeDirsMissing[0] != `"~/a" (gone)` {
		t.Errorf("first missing %q, want %q", c.HomeDirsMissing[0], `"~/a" (gone)`)
	}

	// ~/a made again: a fresh read alone may not see it, but the close did.
	mkdirs(t, home, "a")
	at := now.Add(2 * time.Minute)
	shown := st.ShownHomeDirsAlarm(rec, at)
	if !strings.Contains(shown, `"~/a" (gone)`) || !strings.Contains(shown, "and 3 more") || strings.Contains(shown, `"~/b"`) {
		t.Errorf("view of the agent's close: %q, want ~/a and three more from the close, never ~/b", shown)
	}
	if !strings.Contains(shown, "When the away mode was closed") || !strings.Contains(shown, "the away mode watches") {
		t.Errorf("view of the agent's close: %q, want the close's list and a fresh read beside it", shown)
	}
}

// TestAcknowledgeNamesTheMissingHomeDirs: the person's acknowledgement
// tells them which watched directories were missing at the agent's close
// and which are missing now; once acknowledged, no view names them.
func TestAcknowledgeNamesTheMissingHomeDirs(t *testing.T) {
	root, home, now := awayLosingA(t)
	if _, err := Back(root, agentCaller, fixedOptions(home, now.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	at := now.Add(2 * time.Minute)
	res, err := Acknowledge(root, Caller{}, fixedOptions(home, at))
	if err != nil || !res.Acked {
		t.Fatalf("acknowledge: %+v %v", res, err)
	}
	wantNamesAOnly(t, "the acknowledgement", res.HomeDirsAlarm)
	if !strings.Contains(res.HomeDirsAlarm, "When the away mode was closed") || !strings.Contains(res.HomeDirsAlarm, "the away mode watches") {
		t.Errorf("the acknowledgement: %q, want what was missing at the close and what is missing now", res.HomeDirsAlarm)
	}
	if got := storeOf(t, root, home).ShownHomeDirsAlarm(res.Record, at); got != "" {
		t.Errorf("after the acknowledgement: view %q, want none", got)
	}
}

// TestShownHomeDirsAlarmWhileTheModeHolds: while the mode holds, a view
// names a watched directory that has gone; once the person ends the mode,
// none does.
func TestShownHomeDirsAlarmWhileTheModeHolds(t *testing.T) {
	root, home, now := awayLosingA(t)
	st := storeOf(t, root, home)
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	wantNamesAOnly(t, "view while the mode holds", st.ShownHomeDirsAlarm(rec, now.Add(time.Minute)))
	res, err := Back(root, Caller{}, fixedOptions(home, now.Add(time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	if got := st.ShownHomeDirsAlarm(res.Record, now.Add(2*time.Minute)); got != "" {
		t.Errorf("after the person's back: view %q, want none", got)
	}
}
