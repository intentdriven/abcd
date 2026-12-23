package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/sessionname"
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
	if !strings.Contains(e.Full, note) {
		t.Fatalf("Full does not keep the whole note for the log: %q", e.Full)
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
	e := eventWith(t, events, "iss-2612020000000001")
	hostFreeLine(t, e, "`abcd implement step --run "+runID+" --discard lane-1`")
	if !strings.Contains(e.Full, note) {
		t.Fatalf("Full does not keep the whole note for the log: %q", e.Full)
	}
}

// hostWordsNote is a note as a site might write it, naming both host-only
// verbs among a person's acts.
const hostWordsNote = "run-2612030000000001 is left as it stands; `abcd implement step --run run-2612030000000001` claims it, or `abcd implement receipt ret-1` hands it in; nothing else of it moves"

// TestEveryNoteTheTerminalSaysNamesNoHostVerb: whatever site writes a note,
// the line the drive says names no host session's command, to Event or to
// Say, before the drive's terminal exists or after: the parts naming one are
// the event's Host detail, the rest is said, and Full keeps the note whole
// for the log.
func TestEveryNoteTheTerminalSaysNamesNoHostVerb(t *testing.T) {
	check := func(t *testing.T, e DriveEvent) {
		t.Helper()
		hostFreeLine(t, e, "`abcd implement step --run run-2612030000000001`")
		if !strings.Contains(e.Detail, "`abcd implement receipt ret-1`") || e.Full != hostWordsNote {
			t.Fatalf("the detail or the whole note is lost: detail %q, full %q", e.Detail, e.Full)
		}
		if !strings.Contains(e.Sentence, "is left as it stands") || !strings.Contains(e.Sentence, "nothing else of it moves") {
			t.Fatalf("the parts free of a host session's words were not said: %s", e.Sentence)
		}
	}
	t.Run("say, to Event", func(t *testing.T) {
		var events []DriveEvent
		tm := newTerminal(t.TempDir(), TerminalOptions{Event: eventsInto(&events)})
		tm.say("%s", hostWordsNote)
		check(t, eventWith(t, events, "is left as it stands"))
	})
	t.Run("before the start, to Event", func(t *testing.T) {
		var events []DriveEvent
		sayBeforeStart(TerminalOptions{Event: eventsInto(&events)}, hostWordsNote)
		check(t, eventWith(t, events, "is left as it stands"))
	})
	for name, say := range map[string]func(TerminalOptions){
		"say, to Say":              func(o TerminalOptions) { newTerminal(t.TempDir(), o).say("%s", hostWordsNote) },
		"before the start, to Say": func(o TerminalOptions) { sayBeforeStart(o, hostWordsNote) },
	} {
		t.Run(name, func(t *testing.T) {
			var lines []string
			say(TerminalOptions{Say: sayInto(&lines)})
			if len(lines) != 1 || !strings.Contains(lines[0], "nothing else of it moves") {
				t.Fatalf("the note was not said: %q", lines)
			}
			noHostVerb(t, lines[0])
		})
	}
}

// TestTheDeclinedFastForwardNamesNoHostVerb: a lane in progress of a run
// that moved within its lease declines the fast-forward, and the line naming
// what frees it ends in the run's driver stepping it on, a host session's
// step: the line the drive says leaves it to the Host detail.
func TestTheDeclinedFastForwardNamesNoHostVerb(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	runID := runOnDisk(t, repo, staleIssue, Lane{ID: "lane-1", Stage: StageImplement, Branch: "abcd/lane-1"})
	run, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	r := judgeFFRun(repo.Root(), run, time.Now(), func() (sessionname.Table, error) { return sessionname.Table{}, nil })
	if r.gone || !strings.Contains(r.why, "`abcd implement step --run "+runID+"`") {
		t.Fatalf("premise: the run is held and the line names its driver's step: %+v", r)
	}
	var events []DriveEvent
	tm := newTerminal(repo.Root(), TerminalOptions{Event: eventsInto(&events)})
	tm.sayFFDeclined("main", ffResult{Kind: ffLaneInProgress, Sentence: "a lane is in progress in run " + runID}, []string{r.why})
	hostFreeLine(t, eventWith(t, events, "has no live driver but last moved at"), "`abcd implement step --run "+runID+"`")
	for _, e := range events {
		noHostVerb(t, e.Sentence)
	}
}

// TestTheProfileMarkLeftNamesNoHostVerb: a drive's profile mark left on a run
// whose file states another version says why, and the take-up the refusal's
// remedy names begins with a host session's step: the line keeps the reason
// and leaves the step to the Host detail.
func TestTheProfileMarkLeftNamesNoHostVerb(t *testing.T) {
	repo, runID, _, _ := awaitingLane(t)
	home, _ := stopWorld(t, false)
	o := Options{stopHome: home, Profile: "work"}
	claimedBy(t, repo.Root(), runID, o, hostTwo, hostOne, hostOne, hostTwo)
	stateAtVersion(t, repo.Root(), runID, schemaVersionPrevious)
	var events []DriveEvent
	drive := &terminal{repoRoot: repo.Root(), o: TerminalOptions{Options: o, Event: eventsInto(&events)}}
	if err := drive.markProfile(runID); err != nil {
		t.Fatalf("the mark refused the drive: %v", err)
	}
	e := eventWith(t, events, "its profile is not marked work")
	hostFreeLine(t, e, "`abcd implement step --run "+runID+"`")
	if !strings.Contains(e.Sentence, leftLine(runID, schemaVersionPrevious)) || !strings.Contains(e.Sentence, "`abcd implement resume --take "+runID+"`") {
		t.Fatalf("the line lost the reason or the take-over: %s", e.Sentence)
	}
	// The take-over keeps its own condition, so the line reads whole with
	// the step's clause left out.
	if !strings.Contains(e.Sentence, "a stop's mark stands on it, `abcd implement resume --take "+runID+"` takes it over") ||
		strings.Contains(e.Sentence, "while one does") || strings.Contains(e.Sentence, "either") {
		t.Fatalf("the take-over is said without its condition: %s", e.Sentence)
	}
	// The driver is alive, so the take-over waits for it to be gone, whole and as said.
	if over := "once it is gone and a stop's mark stands on it, `abcd implement resume --take " + runID + "`"; !strings.Contains(e.Full, over) || !strings.Contains(e.Sentence, over) {
		t.Fatalf("the take-over does not wait for the live driver:\n%s\n%s", e.Full, e.Sentence)
	}
	if !strings.Contains(e.Full, "claims it for this abcd once it is gone and no stop's mark stands on it") {
		t.Fatalf("the step does not wait for the live driver:\n%s", e.Full)
	}
}

// TestAHostFreeNoteReadsWhole: a part naming a host session's command is left
// out of a note with what hangs on it. A part after it that a joining word
// begins stands alone, the word left out; a part after it that no joining
// word begins goes on from it, and is left out with it.
func TestAHostFreeNoteReadsWhole(t *testing.T) {
	const step = "`abcd implement step --run run-2612030000000001` claims it"
	for _, c := range []struct{ name, note, said, detail string }{
		{"a dropped first part", step + ", and the lane keeps its branch", "the lane keeps its branch", step},
		{"a dropped middle part", "the run is left as it stands, " + step + ", or a person decides it", "the run is left as it stands, a person decides it", step},
		{"a part that depends on a dropped one", "the run is left as it stands, " + step + ", naming the driver it replaces; nothing else moves",
			"the run is left as it stands; nothing else moves", step + ", naming the driver it replaces"},
		{"a quoted text naming one", "run-1 is stuck, so it goes back: \"in implement step; \\\"go on\\\", it says\"; the lane keeps its branch",
			"run-1 is stuck; the lane keeps its branch", "so it goes back: \"in implement step; \\\"go on\\\", it says\""},
		{"a quote that never closes", "run-1 is stuck; it said \"in implement step; go on, it says", "run-1 is stuck", "it said \"in implement step; go on, it says"},
	} {
		said, detail, host := hostFreeNote(c.note)
		if !host || said != c.said || detail != c.detail {
			t.Errorf("%s: said %q, detail %q (host %v); want %q, %q", c.name, said, detail, host, c.said, c.detail)
		}
	}
}
