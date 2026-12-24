package autonomy

import (
	"strings"
	"testing"
	"time"
)

// TestANoteAnOlderBuildsBackNeverPrintedIsPrinted: this build stored a note on
// the record, an older build's back closed it without printing it, and the
// person's back and the next set still carry it.
func TestANoteAnOlderBuildsBackNeverPrintedIsPrinted(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(time.Minute))
	later := after(o, 2*time.Minute)
	if _, err := queueStep(root, "a step on the older build's record", later); err != nil {
		t.Fatal(err)
	}
	olderBuildCloses(t, st, later.now())
	res, err := Back(root, Caller{}, later)
	if err != nil {
		t.Fatal(err)
	}
	if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, pathsAgent.Session) {
		t.Errorf("the person's back does not print the note: %q", res.Notes)
	}
	if _, err := SetAway(root, "", false, after(o, 3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(mustRead(t, st).Lines(), "\n"); !strings.Contains(lines, pathsAgent.Session) {
		t.Errorf("the next record lost the note:\n%s", lines)
	}
}

// TestARemovedRecordCountsItsUnprintedSettledSteps: the note that says
// record.json is missing counts the settled steps no back printed and names
// the file holding them.
func TestARemovedRecordCountsItsUnprintedSettledSteps(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueAndSettle(t, root, o, 8, "dcn-x"); err != nil {
		t.Fatal(err)
	}
	mustRemove(t, st.RecordPath())
	lines := strings.Join(mustRead(t, st).Lines(), "\n")
	if !strings.Contains(lines, "1 settled step not yet printed") || !strings.Contains(lines, SettledFile) {
		t.Errorf("the note does not count the settled step or name its file:\n%s", lines)
	}
}
