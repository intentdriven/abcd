package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The drive's lines that quote words written for a host session (a stored
// note, a refusal's remedy, the act that ends a run for good) name no host
// session's command (hostOnlyVerbs): the line says the part free of it, and
// the words are the event's Host detail.

// hostFreeLine fails unless e's sentence names no host session's command and
// its detail, marked Host, keeps want.
func hostFreeLine(t *testing.T, e DriveEvent, want string) {
	t.Helper()
	noHostVerb(t, e.Sentence)
	if !e.Host || !strings.Contains(e.Detail, want) {
		t.Fatalf("the host session's words are not the line's Host detail (host %v): %q\nline: %s", e.Host, e.Detail, e.Sentence)
	}
}

// eventsInto is an Event option that keeps each event.
func eventsInto(events *[]DriveEvent) func(DriveEvent) {
	return func(e DriveEvent) { *events = append(*events, e) }
}

// eventWith is the one event whose sentence holds part.
func eventWith(t *testing.T, events []DriveEvent, part string) DriveEvent {
	t.Helper()
	for _, e := range events {
		if strings.Contains(e.Sentence, part) {
			return e
		}
	}
	t.Fatalf("no event says %q: %+v", part, events)
	return DriveEvent{}
}

// TestTheFastForwardsLetGoLineNamesNoHostVerb: a run let go for the
// fast-forward is ended for good by discarding its lanes, a host session's
// step; the let-go line says the let-go, and the discard is its Host detail.
func TestTheFastForwardsLetGoLineNamesNoHostVerb(t *testing.T) {
	repo, bare, _ := hookedOrigin(t)
	procsAre(t, terminalProcs(time.Now()))
	peerPushes(t, repo, bare)
	runID := staleLane(t, repo, &LiveDriver{PID: 4242, StartUnix: time.Now().Add(-100 * time.Hour).Unix()})
	reserveStale(t, repo, runID, time.Now().Add(-73*time.Hour))
	opened := time.Now().Add(-73 * time.Hour).UTC()
	if err := writeDrain(repo.Root(), DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: opened, UpdatedAt: opened,
		Lanes: []DrainLane{{Issue: staleIssue, RunID: runID, OpenedAt: opened, Outcome: DrainLaneTakenOver}}}); err != nil {
		t.Fatal(err)
	}
	var events []DriveEvent
	tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Event: eventsInto(&events)})
	id, err := tm.startHold()
	if err != nil {
		t.Fatal(err)
	}
	tm.setHold(id)
	e := eventWith(t, events, "so the fast-forward lets it go")
	hostFreeLine(t, e, "`abcd implement step --run "+runID+" --discard ")
	if !strings.Contains(e.Sentence, "no drive takes it up again until a person takes it over") {
		t.Fatalf("the let-go line lost what follows the discard: %s", e.Sentence)
	}
}

// TestTheStopLineOfARunItCouldNotStopNamesNoHostVerb: the stop a signal sets
// could not be applied to a run another session drives; the claim's refusal
// names a host session's step in its remedy, so the line says the refusal
// short of it, and the remedy is its Host detail.
func TestTheStopLineOfARunItCouldNotStopNamesNoHostVerb(t *testing.T) {
	w, run, _ := stopUnclaimable(t, schemaVersionPrevious)
	root := w.repo.Root()
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(DrainStateRel))); err != nil {
		t.Fatal(err)
	}
	var events []DriveEvent
	tm := newTerminal(root, TerminalOptions{Options: Options{Now: w.clock.now}, Event: eventsInto(&events)})
	tm.stepped = []string{run.RunID}
	tm.haltOnSignal()
	tm.leftHeld(errors.New("the comparison did not finish"), w.clock.t)
	e := eventWith(t, events, run.RunID+": the stop could not be applied, so its reservation is kept")
	hostFreeLine(t, e, "`abcd implement step --run "+run.RunID+"`")
	if !strings.Contains(e.Sentence, "refused at driver") {
		t.Fatalf("the stop line lost the refusal's reason: %s", e.Sentence)
	}
	for _, e := range events {
		noHostVerb(t, e.Sentence)
	}
}

// TestAParkedLanesNoteNamesNoHostVerb: a lane whose pull request was closed
// is handed back with a home naming the discard, a host session's step; the
// parked lane's note says the hand-back, and the home is its Host detail.
func TestAParkedLanesNoteNamesNoHostVerb(t *testing.T) {
	const runID = "run-2612030000000001"
	note := "iss-2612020000000001 is handed back as closed: pull request #7 was closed without merging; its home: a person: the issue stays open, and the lane's run " +
		runID + " keeps its worktree and branch until `abcd implement step --run " + runID + " --discard lane-1` discards them"
	var events []DriveEvent
	tm := newTerminal(t.TempDir(), TerminalOptions{Event: eventsInto(&events)})
	tm.sayParked([]DrainParked{{Issue: "iss-2612020000000001", RunID: runID, PR: 7, State: ParkedClosed, Note: note, acted: true}})
	e := eventWith(t, events, "iss-2612020000000001")
	hostFreeLine(t, e, "`abcd implement step --run "+runID+" --discard lane-1`")
	if !strings.Contains(e.Sentence, "pull request #7 was closed without merging") || !strings.Contains(e.Sentence, "the issue stays open") {
		t.Fatalf("the note lost what is free of the host session's step: %s", e.Sentence)
	}
}

// TestAFinishedLanesNoteNamesNoHostVerb: a finished lane's note that names a
// host session's step says it as its Host detail.
func TestAFinishedLanesNoteNamesNoHostVerb(t *testing.T) {
	const runID = "run-2612030000000001"
	note := "the lane is left as it stands; `abcd implement step --run " + runID + " --discard lane-1` discards it"
	var events []DriveEvent
	tm := newTerminal(t.TempDir(), TerminalOptions{Event: eventsInto(&events)})
	tm.sayFinished([]DrainFinished{{Issue: "iss-2612020000000001", RunID: runID, Note: note}})
	hostFreeLine(t, eventWith(t, events, "iss-2612020000000001"), "`abcd implement step --run "+runID+" --discard lane-1`")
}
