package drivescreen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The drive's model (spc-2611251805244246 step 5, "The model, the outcomes and
// the plain lines"). testdata/drive-ten-runs.json is a drive of ten issues
// written for this repository: one lands at the first try, one after a round
// that did not run, one after a failed review, one after a wait with a named
// end, one after a wait long enough to stall the drive; one is handed back
// before a lane opens, one after two failed reviews, one with a question; one
// is held as a major issue and one is set aside. Two of its ids end in the
// same four digits, and one title carries an erase-screen code and a
// bidirectional override. Its steps are events, states and named moments, in
// the order the drive would hand them over; the steps of steps 6, 7 and 10
// draw the same moments.

// fixtureStep is one step of the fixture: an event, a state, or a named
// moment. An event's keys are Event's field names in lower case and a state's
// are State's JSON names, so the fixture reads into either type with no
// decoder of its own.
type fixtureStep struct {
	Event  *Event `json:"event"`
	State  *State `json:"state"`
	Moment string `json:"moment"`
}

// loadDriveFixture reads testdata/drive-ten-runs.json.
func loadDriveFixture(t testing.TB) []fixtureStep {
	t.Helper()
	data, err := os.ReadFile("testdata/drive-ten-runs.json")
	if err != nil {
		t.Fatal(err)
	}
	steps, err := decodeDriveFixture(data)
	if err != nil {
		t.Fatal(err)
	}
	return steps
}

// decodeDriveFixture reads a fixture's steps strictly: a key no field takes
// fails the read, so a mistyped key cannot silently leave its field zero, and
// so does anything after the fixture's one value.
func decodeDriveFixture(data []byte) ([]fixtureStep, error) {
	var f struct {
		Steps []fixtureStep `json:"steps"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("the fixture holds more than one value")
	}
	return f.Steps, nil
}

func TestModelFixtureLoaderRefusesAnUnknownKey(t *testing.T) {
	for _, bad := range []string{
		`{"steps": [{"event": {"at": "2026-11-28T08:00:00Z", "kidn": "judged"}}]}`,
		`{"steps": [{"state": {"state": "working", "lanes": {"done": 1, "in_fligth": 1}}}]}`,
		`{"steps": [{"momnet": "x"}]}`,
		`{"stpes": []}`,
		`{"steps": []} {"steps": []}`,
	} {
		if _, err := decodeDriveFixture([]byte(bad)); err == nil {
			t.Errorf("the loader took %s", bad)
		}
	}
	good := `{"steps": [{"event": {"at": "2026-11-28T08:00:00Z", "kind": "judged", "eligible": 3}}, {"moment": "m"}]}`
	steps, err := decodeDriveFixture([]byte(good))
	if err != nil || len(steps) != 2 || steps[0].Event.Eligible != 3 || steps[1].Moment != "m" {
		t.Errorf("the loader read %+v, %v", steps, err)
	}
}

// A lane set aside, handed back or landed that a new run opens again keeps
// nothing of the outcome it had: no pull request, no ask, no command, no
// cause and no sentence.
func TestModelReopenClearsTheOutcomesFields(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(time.Minute), Kind: KindHandedBack, Issue: "iss-1", Cause: "c", Ask: "an ask",
		Command: "abcd x", Sentence: "s"})
	m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindOpened, Issue: "iss-1", Run: "run-2", Lane: "lane-1"})
	r := m.Runs[0]
	if r.Ask != "" || r.Command != "" || r.Cause != "" || r.Sentence != "" || r.PR != 0 || !r.InHand() {
		t.Errorf("after the reopen: %+v", r)
	}
	m.Apply(Event{At: at.Add(3 * time.Minute), Kind: KindLanded, Issue: "iss-1", PR: 5})
	m.Apply(Event{At: at.Add(4 * time.Minute), Kind: KindOpened, Issue: "iss-1", Run: "run-3", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(5 * time.Minute), Kind: KindSetAside, Issue: "iss-1", Cause: "why"})
	if r.PR != 0 || r.Cause != "why" {
		t.Errorf("a reopened run set aside keeps PR #%d, cause %q", r.PR, r.Cause)
	}
}

// Two activities at the same instant, or two runs first seen at the same
// instant, give the same model whichever came first.
func TestModelBreaksTiesOfTimeTheSameWayInEitherOrder(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	open := Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"}
	a := Event{At: at.Add(time.Minute), Kind: KindActivity, Issue: "iss-1", Stage: "implement", Activity: "read a file"}
	b := Event{At: at.Add(time.Minute), Kind: KindActivity, Issue: "iss-1", Stage: "implement", Activity: "edited a file"}
	var m1, m2 Model
	for _, e := range []Event{open, a, b} {
		m1.Apply(e)
	}
	for _, e := range []Event{open, b, a} {
		m2.Apply(e)
	}
	if m1.Runs[0].Activity != m2.Runs[0].Activity {
		t.Errorf("the activity at one instant is %+v one way and %+v the other", m1.Runs[0].Activity, m2.Runs[0].Activity)
	}
	x := Event{At: at, Kind: KindOpened, Issue: "iss-2", Run: "run-2", Lane: "lane-2"}
	y := Event{At: at, Kind: KindOpened, Issue: "iss-3", Run: "run-3", Lane: "lane-3"}
	// A run first seen by its run id alone takes its place by its issue once
	// an event names it.
	z := Event{At: at, Kind: KindStageStarted, Run: "run-4", Lane: "lane-4", Stage: "worktree"}
	zi := Event{At: at.Add(time.Second), Kind: KindOpened, Issue: "iss-0", Run: "run-4", Lane: "lane-4"}
	var m3, m4 Model
	for _, e := range []Event{x, y, z, zi} {
		m3.Apply(e)
	}
	for _, e := range []Event{z, y, x, zi} {
		m4.Apply(e)
	}
	var o3, o4 []string
	for i := range m3.Runs {
		o3, o4 = append(o3, m3.Runs[i].Issue), append(o4, m4.Runs[i].Issue)
	}
	if !reflect.DeepEqual(o3, o4) || o3[0] != "iss-0" {
		t.Errorf("runs first seen at one instant are ordered %v one way and %v the other", o3, o4)
	}

	// A bundle's lead is the issue first seen with its run id: a later
	// opening of the same run at the same instant sorts before it but takes
	// nothing from it, so a stage and an outcome naming only the run id are
	// the lead's.
	var bm Model
	bm.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-5", Run: "run-1", Lane: "lane-1"})
	bm.Apply(Event{At: at.Add(time.Second), Kind: KindStageStarted, Run: "run-1", Stage: "implement", Round: 1})
	bm.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-2", Run: "run-1", Lane: "lane-1"})
	if bm.Runs[0].Issue != "iss-2" {
		t.Fatalf("the runs are ordered %s, %s: the same-instant opening did not sort first", bm.Runs[0].Issue, bm.Runs[1].Issue)
	}
	if lead := bm.Current(); lead == nil || lead.Issue != "iss-5" || bm.More(lead) != 1 {
		t.Errorf("the bundle's lead is %+v", lead)
	}
	bm.Apply(Event{At: at.Add(2 * time.Second), Kind: KindRoundFailed, Run: "run-1", Stage: "implement", Round: 1, Cause: "c"})
	ch := bm.Apply(Event{At: at.Add(3 * time.Second), Kind: KindLanded, Run: "run-1", PR: 4})
	five, two := bm.Find("iss-5"), bm.Find("iss-2")
	// The landing adds its review, pull request and merge queue to the
	// lead's implement.
	if ch.Run != five || five.Outcome != OutcomeLanded || len(five.Stages) != 4 || len(two.Stages) != 0 || two.Outcome != OutcomeNone {
		t.Errorf("the run's events went astray: iss-5 %v with %d stages, iss-2 %v with %d stages", five.Outcome, len(five.Stages), two.Outcome, len(two.Stages))
	}
}

// A hand-back or a hold says what is asked now: a lane reopened with the same
// run id, or none, and held keeps no earlier ask, command or cause.
func TestModelAHandBackOrHoldRefreshesItsAskWhateverTheRunID(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	for _, reopen := range []string{"run-1", ""} {
		var m Model
		m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
		m.Apply(Event{At: at.Add(time.Minute), Kind: KindHandedBack, Issue: "iss-1", Ask: "ask A", Command: "abcd a", Cause: "cause A", Sentence: "s A"})
		m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindOpened, Issue: "iss-1", Run: reopen, Lane: "lane-1"})
		m.Apply(Event{At: at.Add(3 * time.Minute), Kind: KindHeldBack, Issue: "iss-1", Ask: "ask B", Command: "abcd b", Cause: "cause B", Sentence: "s B"})
		r := m.Runs[0]
		if r.Outcome != OutcomeHeld || r.Ask != "ask B" || r.Command != "abcd b" || r.Cause != "cause B" || r.Sentence != "s B" {
			t.Errorf("reopened with run id %q and held: %v, ask %q, command %q, cause %q", reopen, r.Outcome, r.Ask, r.Command, r.Cause)
		}
	}
	// A merge after a landing is not a new ask: it keeps the landing's cause.
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1"})
	m.Apply(Event{At: at.Add(time.Minute), Kind: KindLanded, Issue: "iss-1", PR: 3, Cause: "landed"})
	m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindMerged, Issue: "iss-1", PR: 3, Cause: "merged"})
	if r := m.Runs[0]; r.Cause != "landed" {
		t.Errorf("a merge after its landing changed the cause to %q", r.Cause)
	}
}

// replayToMoments applies steps to a new model and returns the model as
// describeModel reads it at each named moment, in order.
func replayToMoments(steps []fixtureStep) (names []string, at []string, m *Model) {
	m = &Model{}
	for _, s := range steps {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		default:
			names = append(names, s.Moment)
			at = append(at, describeModel(m))
		}
	}
	return names, at, m
}

// describeModel is the model as the moment table states it: the counts, the
// lane in hand, what is the person's, the drive's own events and state, and
// one line per run with its lane, outcome, stages and rounds, its wait, its
// last activity and how many events it holds.
func describeModel(m *Model) string {
	var b strings.Builder
	c := m.Counts()
	fmt.Fprintf(&b, "counts eligible=%d taken=%d landed=%d in-hand=%d queued=%d yours=%d set-aside=%d passed-over=%d\n",
		c.Eligible, c.Taken, c.Landed, c.InHand, c.Queued, c.Yours, c.SetAside, c.PassedOver)
	cur := "-"
	if r := m.Current(); r != nil {
		cur = r.Issue
	}
	var yours []string
	for _, r := range m.Yours() {
		yours = append(yours, r.Issue)
	}
	fmt.Fprintf(&b, "current=%s yours=%s drive-events=%d state=%s on=%s\n", cur, strings.Join(yours, ","), len(m.Events), m.State.Word, m.State.On)
	for _, r := range m.Runs {
		lane := r.Lane
		if lane == "" {
			lane = "-"
		}
		fmt.Fprintf(&b, "%s %s %s", r.Issue, lane, r.Outcome)
		if r.PR != 0 {
			fmt.Fprintf(&b, "#%d", r.PR)
		}
		for _, st := range r.Stages {
			var rs []string
			for _, rd := range st.Rounds {
				rs = append(rs, rd.State.String())
			}
			fmt.Fprintf(&b, " %s:%s", st.Name, strings.Join(rs, ","))
		}
		if w := r.Wait; w != nil {
			if !w.Until.IsZero() {
				fmt.Fprintf(&b, " wait=%s/%s", w.Until.UTC().Format("15:04:05"), w.Cause)
			} else {
				fmt.Fprintf(&b, " wait=for %s/%s", w.For, w.Cause)
			}
		}
		if !r.Activity.At.IsZero() {
			fmt.Fprintf(&b, " act=%s@%s", r.Activity.Kind, r.Activity.At.UTC().Format("15:04:05"))
		}
		fmt.Fprintf(&b, " ev=%d\n", len(r.Events))
	}
	return b.String()
}

// The fixture's issues, in the order the drive touches them.
const (
	fxF = "iss-2611201130458812"
	fxA = "iss-2611261007224410"
	fxB = "iss-2611230845113356"
	fxC = "iss-2611271403520417"
	fxD = "iss-2611241712098045"
	fxE = "iss-2611220630447729"
	fxG = "iss-2611250918330417"
	fxH = "iss-2611211455306671"
	fxI = "iss-2611190802254493"
	fxJ = "iss-2611180911402268"
)

// The runs as each moment finds them, each line written out once and reused
// while it holds.
var (
	runF = fxF + " - handed-back ev=1"
	runA = fxA + " lane-1 merged#1902 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed act=ran a command@08:05:02 ev=14"
	runB = fxB + " lane-2 merged#1905 worktree:passed brief:passed implement:not-run,passed validate:passed review:passed pull request:passed merge queue:passed act=edited a file@08:29:00 ev=16"
	runC = fxC + " lane-3 merged#1911 worktree:passed brief:passed implement:passed,passed validate:failed,passed review:passed pull request:passed merge queue:passed ev=17"
	runD = fxD + " lane-4 merged#1918 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed ev=15"
	runE = fxE + " lane-5 merged#1925 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed ev=15"
	runG = fxG + " lane-6 handed-back worktree:passed brief:passed implement:passed,passed validate:failed,failed ev=14"
	runH = fxH + " lane-7 handed-back worktree:passed brief:passed implement:stopped ev=7"
	runI = fxI + " - held ev=1"
	runJ = fxJ + " lane-8 set-aside worktree:failed,failed ev=6"
)

func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

// fixtureMoments is the model at each of the fixture's twelve moments.
var fixtureMoments = []struct{ name, want string }{
	{"handed-back-at-judgement", lines(
		"counts eligible=10 taken=1 landed=0 in-hand=0 queued=9 yours=1 set-aside=0 passed-over=0",
		"current=- yours="+fxF+" drive-events=1 state=working on=",
		runF)},
	{"first-lane-implementing", lines(
		"counts eligible=10 taken=2 landed=0 in-hand=1 queued=8 yours=1 set-aside=0 passed-over=0",
		"current="+fxA+" yours="+fxF+" drive-events=1 state=working on="+fxA,
		runF,
		fxA+" lane-1 in-hand worktree:passed brief:passed implement:running act=ran a command@08:05:02 ev=7")},
	{"first-landed", lines(
		"counts eligible=10 taken=2 landed=1 in-hand=0 queued=8 yours=1 set-aside=0 passed-over=0",
		"current=- yours="+fxF+" drive-events=1 state=working on="+fxA,
		runF,
		fxA+" lane-1 landed#1902 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed act=ran a command@08:05:02 ev=13")},
	{"round-did-not-run", lines(
		"counts eligible=10 taken=3 landed=1 in-hand=1 queued=7 yours=1 set-aside=0 passed-over=0",
		"current="+fxB+" yours="+fxF+" drive-events=1 state=working on="+fxB,
		runF,
		fxA+" lane-1 landed#1902 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed act=ran a command@08:05:02 ev=13",
		fxB+" lane-2 in-hand worktree:passed brief:passed implement:not-run wait=08:27:29/the implementer of run-2611280824406613 did not run ev=7")},
	{"review-failed", lines(
		"counts eligible=10 taken=4 landed=2 in-hand=1 queued=6 yours=1 set-aside=0 passed-over=0",
		"current="+fxC+" yours="+fxF+" drive-events=1 state=working on="+fxC,
		runF, runA,
		fxB+" lane-2 landed#1905 worktree:passed brief:passed implement:not-run,passed validate:passed review:passed pull request:passed merge queue:passed act=edited a file@08:29:00 ev=15",
		fxC+" lane-3 in-hand worktree:passed brief:passed implement:passed validate:failed ev=9")},
	{"limit-wait", lines(
		"counts eligible=10 taken=5 landed=3 in-hand=1 queued=5 yours=1 set-aside=0 passed-over=0",
		"current="+fxD+" yours="+fxF+" drive-events=1 state=waiting on="+fxD+" implement",
		runF, runA, runB,
		fxC+" lane-3 landed#1911 worktree:passed brief:passed implement:passed,passed validate:failed,passed review:passed pull request:passed merge queue:passed ev=16",
		fxD+" lane-4 in-hand worktree:passed brief:passed implement:running wait=09:41:00/the provider's rate limit resets at a named time ev=7")},
	{"stalled", lines(
		"counts eligible=10 taken=6 landed=4 in-hand=1 queued=4 yours=1 set-aside=0 passed-over=0",
		"current="+fxE+" yours="+fxF+" drive-events=1 state=stalled on="+fxE+" implement",
		runF, runA, runB, runC, runD,
		fxE+" lane-5 in-hand worktree:passed brief:passed implement:running wait=for 5m0s/the provider is not answering ev=7")},
	{"second-review-failed", lines(
		"counts eligible=10 taken=7 landed=5 in-hand=1 queued=3 yours=1 set-aside=0 passed-over=0",
		"current="+fxG+" yours="+fxF+" drive-events=1 state=working on="+fxG,
		runF, runA, runB, runC, runD,
		fxE+" lane-5 landed#1925 worktree:passed brief:passed implement:passed validate:passed review:passed pull request:passed merge queue:passed ev=14",
		fxG+" lane-6 in-hand worktree:passed brief:passed implement:passed,passed validate:failed,failed ev=13")},
	{"question", lines(
		"counts eligible=10 taken=8 landed=5 in-hand=0 queued=2 yours=3 set-aside=0 passed-over=0",
		"current=- yours="+fxF+","+fxG+","+fxH+" drive-events=1 state=working on="+fxH,
		runF, runA, runB, runC, runD, runE, runG, runH)},
	{"held", lines(
		"counts eligible=10 taken=9 landed=5 in-hand=0 queued=1 yours=4 set-aside=0 passed-over=0",
		"current=- yours="+fxF+","+fxG+","+fxH+","+fxI+" drive-events=1 state=working on="+fxH,
		runF, runA, runB, runC, runD, runE, runG, runH, runI)},
	{"set-aside", lines(
		"counts eligible=10 taken=10 landed=5 in-hand=0 queued=0 yours=4 set-aside=1 passed-over=0",
		"current=- yours="+fxF+","+fxG+","+fxH+","+fxI+" drive-events=1 state=working on="+fxJ,
		runF, runA, runB, runC, runD, runE, runG, runH, runI, runJ)},
	{"end", lines(
		"counts eligible=10 taken=10 landed=5 in-hand=0 queued=0 yours=4 set-aside=1 passed-over=0",
		"current=- yours="+fxF+","+fxG+","+fxH+","+fxI+" drive-events=3 state=stopped on=",
		runF, runA, runB, runC, runD, runE, runG, runH, runI, runJ)},
}

func TestModelAtEachMomentOfTheFixture(t *testing.T) {
	names, got, _ := replayToMoments(loadDriveFixture(t))
	if len(names) != len(fixtureMoments) {
		t.Fatalf("the fixture names %d moments %v, the table %d", len(names), names, len(fixtureMoments))
	}
	for i, want := range fixtureMoments {
		if names[i] != want.name {
			t.Errorf("moment %d is %q, the table says %q", i, names[i], want.name)
			continue
		}
		if got[i] != want.want {
			t.Errorf("at %s the model reads\n%s\nwant\n%s", want.name, got[i], want.want)
		}
	}
}

// Every event the fixture hands over is kept: an activity as its run's last
// activity, every other kind in its run's events or the drive's own.
func TestModelDropsNoEventOfTheFixture(t *testing.T) {
	steps := loadDriveFixture(t)
	_, _, m := replayToMoments(steps)
	events, activities := 0, 0
	for _, s := range steps {
		if s.Event == nil {
			continue
		}
		if s.Event.Kind == KindActivity {
			activities++
		} else {
			events++
		}
	}
	kept := len(m.Events)
	for _, r := range m.Runs {
		kept += len(r.Events)
	}
	if kept != events {
		t.Errorf("the model keeps %d events of the %d that are not activities", kept, events)
	}
	if activities == 0 {
		t.Fatal("the fixture holds no activity")
	}
}

func TestModelOpensARunForAnEventOfAnUnknownRun(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	// A stage of a run the model has not seen, before its opening.
	ch := m.Apply(Event{At: at, Kind: KindStageStarted, Run: "run-1", Lane: "lane-1", Stage: "worktree", Round: 1})
	if len(m.Runs) != 1 || ch.Run != m.Runs[0] || m.Runs[0].Run != "run-1" {
		t.Fatalf("an event of an unknown run opened %d runs: %+v", len(m.Runs), m.Runs)
	}
	// Its opening names the issue, and finds the same run.
	m.Apply(Event{At: at.Add(time.Second), Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Title: "a title"})
	if len(m.Runs) != 1 || m.Runs[0].Issue != "iss-1" || m.Runs[0].Title != "a title" {
		t.Fatalf("the opening did not find the run its stage opened: %+v", m.Runs)
	}
	// An event naming only the lane finds the run in hand on it.
	m.Apply(Event{At: at.Add(2 * time.Second), Kind: KindStillRunning, Lane: "lane-1", Stage: "worktree", Round: 1})
	if len(m.Runs) != 1 || len(m.Runs[0].Events) != 3 {
		t.Fatalf("an event of the lane in hand was not kept on its run: %+v", m.Runs)
	}
	// An event of another issue opens another run, and one of no run is the
	// drive's own.
	m.Apply(Event{At: at.Add(3 * time.Second), Kind: KindSetAside, Issue: "iss-2", Cause: "why"})
	m.Apply(Event{At: at.Add(4 * time.Second), Kind: KindNote, Sentence: "a note"})
	if len(m.Runs) != 2 || m.Runs[1].Issue != "iss-2" || m.Runs[1].Outcome != OutcomeSetAside || len(m.Events) != 1 {
		t.Fatalf("runs %+v, drive events %+v", m.Runs, m.Events)
	}
}

// moveQuietEvents is steps with the quiet events of each stretch between two
// moments moved to the end of the stretch, in reverse order.
func moveQuietEvents(steps []fixtureStep) []fixtureStep {
	var out, quiet []fixtureStep
	for _, s := range steps {
		switch {
		case s.Event != nil && s.Event.Quiet:
			quiet = append([]fixtureStep{s}, quiet...)
		case s.Moment != "":
			out = append(append(out, quiet...), s)
			quiet = nil
		default:
			out = append(out, s)
		}
	}
	return append(out, quiet...)
}

func TestModelIsTheSameWhateverTheOrderOfItsQuietEvents(t *testing.T) {
	steps := loadDriveFixture(t)
	moved := moveQuietEvents(steps)
	if reflect.DeepEqual(steps, moved) {
		t.Fatal("moving the quiet events changed no order")
	}
	_, want, m1 := replayToMoments(steps)
	_, got, m2 := replayToMoments(moved)
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("at %s, with the quiet events moved, the model reads\n%s\nwant\n%s", fixtureMoments[i].name, got[i], want[i])
		}
	}
	if !reflect.DeepEqual(m1, m2) {
		t.Error("the models at the end differ with the quiet events moved")
	}
}

func TestModelTellsTwoIdsEndingAlikeApart(t *testing.T) {
	_, _, m := replayToMoments(loadDriveFixture(t))
	f := Frame{Cols: 80, UTF8: true}
	c, g := f.ShortID(&m.IDs, fxC), f.ShortID(&m.IDs, fxG)
	if c != "20417" || g != "30417" {
		t.Errorf("the two ids ending 0417 read %q and %q, want 20417 and 30417", c, g)
	}
	if a := f.ShortID(&m.IDs, fxA); a != "4410" {
		t.Errorf("an id no other shares reads %q, want its last four digits", a)
	}
	if p := (Frame{UTF8: true}).ShortID(&m.IDs, fxC); p != fxC {
		t.Errorf("in plain output the id reads %q, want it whole", p)
	}
}

func TestModelSaysAnOutcomeOnce(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	if ch := m.Apply(Event{At: at.Add(time.Minute), Kind: KindLanded, Issue: "iss-1", PR: 7}); !ch.Outcome {
		t.Error("a landing did not say the run's outcome")
	}
	if ch := m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindMerged, Issue: "iss-1", PR: 7}); ch.Outcome {
		t.Error("a merge after the landing said the outcome again")
	}
	r := m.Runs[0]
	if r.Outcome != OutcomeMerged || !r.Ended.Equal(at.Add(time.Minute)) || r.Took() != time.Minute {
		t.Errorf("after the merge: outcome %v, ended %v, took %v", r.Outcome, r.Ended, r.Took())
	}
	// A merge with no landing before it is the outcome.
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-2", Run: "run-2"})
	if ch := m.Apply(Event{At: at.Add(time.Minute), Kind: KindMerged, Issue: "iss-2", PR: 8}); !ch.Outcome {
		t.Error("a merge with no landing before it did not say the outcome")
	}
}

func TestModelTakesATakeOverWithItsLane(t *testing.T) {
	var m Model
	m.Apply(Event{At: time.Unix(0, 0), Kind: KindTook, Issue: "iss-1", Run: "run-1", Lane: "lane-3", Over: true, Title: "t"})
	r := m.Runs[0]
	if !r.Taken || !r.Over || r.Lane != "lane-3" || r.Title != "t" || m.Current() != r {
		t.Errorf("take-over: %+v", r)
	}
}

func TestModelSetSaysAChangeOfTheWordOnOrAct(t *testing.T) {
	var m Model
	base := State{Word: "working", Since: time.Unix(0, 0)}
	if !m.Set(base) {
		t.Error("the first state is no change")
	}
	same := base
	same.Lanes.Done = 3
	same.Written = time.Unix(60, 0)
	if m.Set(same) {
		t.Error("a change of the counts alone was said")
	}
	if m.State.Lanes.Done != 3 {
		t.Error("the model did not keep the latest state")
	}
	for _, s := range []State{{Word: "waiting"}, {Word: "waiting", On: "x"}, {Word: "waiting", On: "x", Do: "y"}} {
		if !m.Set(s) {
			t.Errorf("%+v was not said as a change", s)
		}
	}
}

func TestModelMarksEachRunAndState(t *testing.T) {
	steps := loadDriveFixture(t)
	_, _, m := replayToMoments(steps)
	for issue, want := range map[string]Mark{
		fxA: MarkDone, fxB: MarkRetried, fxC: MarkRetried, fxF: MarkYours, fxG: MarkYours,
		fxI: MarkYours, fxJ: MarkWaiting,
	} {
		if got := m.Find(issue).Mark(); got != want {
			t.Errorf("%s is marked %s, want %s", issue, got.Word(), want.Word())
		}
	}
	if got := m.Find(fxB).Retries(); got != 1 {
		t.Errorf("B retried %d times, want 1", got)
	}
	if got := m.Find(fxC).Retries(); got != 2 {
		t.Errorf("C retried %d times, want 2", got)
	}
	// A run in hand is running, or waiting in a wait.
	var r Run
	r.Stages = []*Stage{{Name: "implement", Rounds: []*Round{{N: 1, State: RoundRunning}}}}
	if r.Mark() != MarkRunning {
		t.Error("a run in hand is not marked running")
	}
	r.Wait = &Wait{Cause: "c"}
	if r.Mark() != MarkWaiting {
		t.Error("a run in a wait is not marked waiting")
	}
	r = Run{Outcome: OutcomePassedOver}
	if r.Mark() != MarkNotStarted {
		t.Error("a run passed over is not marked not started")
	}
	for word, want := range map[string]Mark{"working": MarkRunning, "waiting": MarkWaiting, "stalled": MarkYours, "stopped": MarkDone} {
		if got := (State{Word: word}).Mark(); got != want {
			t.Errorf("state %s is marked %s, want %s", word, got.Word(), want.Word())
		}
	}
	if got := (State{Word: "stopped", Do: "act"}).Mark(); got != MarkYours {
		t.Errorf("a stop that names an act is marked %s, want yours", got.Word())
	}
}

func TestModelNamesNoStageRunningAfterAFailedRoundAndTheNextOnceItStarts(t *testing.T) {
	steps := loadDriveFixture(t)
	m := &Model{}
	for _, s := range steps {
		if s.Moment == "second-review-failed" {
			break
		}
		if s.Event != nil {
			m.Apply(*s.Event)
		}
	}
	g := m.Current()
	if g == nil || g.Issue != fxG {
		t.Fatalf("the lane in hand is %+v, want G", g)
	}
	if st, _ := g.Running(); st != nil {
		t.Error("a stage is running after the round failed")
	}
	// While a stage runs, Running names it.
	m.Apply(Event{At: time.Date(2026, 11, 28, 11, 54, 41, 0, time.UTC), Kind: KindStageStarted, Issue: fxG, Stage: "implement", Round: 3})
	if st, rd := g.Running(); st == nil || st.Name != "implement" || rd.N != 3 {
		t.Errorf("running: %+v %+v", st, rd)
	}
}

func TestModelCountsTheMoreIssuesOfABundle(t *testing.T) {
	var m Model
	at := time.Unix(0, 0)
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(time.Second), Kind: KindOpened, Issue: "iss-2", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(2 * time.Second), Kind: KindOpened, Issue: "iss-3", Run: "run-1", Lane: "lane-1"})
	lead := m.Current()
	if lead == nil || lead.Issue != "iss-1" || m.More(lead) != 2 {
		t.Errorf("the lead is %+v with %d more", lead, m.More(lead))
	}
}

// TestAReopenUnderANewRunLeavesTheOldRunIDBehind: a lane set aside and opened
// again under a new run id keeps no lead for the old id, so a late event that
// names only the old id is the drive's own and never files into the reopened
// run.
func TestAReopenUnderANewRunLeavesTheOldRunIDBehind(t *testing.T) {
	at := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(time.Minute), Kind: KindSetAside, Issue: "iss-1", Run: "run-1", Cause: "its worktree failed"})
	m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindOpened, Issue: "iss-1", Run: "run-2", Lane: "lane-2"})
	ch := m.Apply(Event{At: at.Add(3 * time.Minute), Kind: KindWait, Run: "run-1", Cause: "a late wait of the old run"})
	if ch.Run != nil {
		t.Fatalf("a late event of the old run id filed into %+v", ch.Run)
	}
	r := m.Find("iss-1")
	if r.Run != "run-2" || r.Wait != nil || len(m.Runs) != 1 {
		t.Fatalf("the reopened run took the old id's event: run %q, wait %+v, %d runs", r.Run, r.Wait, len(m.Runs))
	}
	if m.Wait != nil {
		t.Fatalf("a late wait of the old run became the drive's wait: %+v", m.Wait)
	}
	if ch := m.Apply(Event{At: at.Add(4 * time.Minute), Kind: KindWait, Run: "run-2", Cause: "the new run waits"}); ch.Run != r || r.Wait == nil {
		t.Fatalf("an event of the new run id did not file into the reopened run: %+v", ch.Run)
	}
}

// The loop's wait on a role its runner did not start is one event, a round
// not run carrying the wait's end and cause: the round is marked as not run
// and the lane is in that wait, so the card says the wait and when it ends.
func TestModelARoundNotRunCarriesItsWait(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(time.Second), Kind: KindStageStarted, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: "implement", Round: 1, Role: "implementer"})
	until := at.Add(time.Minute)
	m.Apply(Event{At: at.Add(2 * time.Second), Kind: KindRoundNotRun, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: "implement", Round: 1,
		Role: "implementer", Until: until, Cause: "the login expired"})
	r := m.Runs[0]
	if st, _ := r.Running(); st != nil {
		t.Fatalf("a round not run still runs: %+v", st)
	}
	if r.Wait == nil || !r.Wait.Until.Equal(until) || r.Wait.Stage != "implement" || r.Wait.Cause != "the login expired" {
		t.Fatalf("the lane is not in the round's wait: %+v", r.Wait)
	}
	// One with no wait in it leaves the lane in none.
	var n Model
	n.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	n.Apply(Event{At: at.Add(time.Second), Kind: KindRoundNotRun, Issue: "iss-1", Stage: "implement", Round: 1})
	if n.Runs[0].Wait != nil {
		t.Fatalf("a round not run with no wait put the lane in one: %+v", n.Runs[0].Wait)
	}
}

// The loop starts a role its runner did not start again under the same
// round's number: the start is a new attempt, drawn as the stage's next round,
// and the loop's later events of that number end it, so the run keeps the
// round that did not run and counts the retry.
func TestModelARoundStartedAgainAfterItDidNotRunIsANewRound(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	for i, e := range []Event{
		{Kind: KindOpened, Run: "run-1", Lane: "lane-1"},
		{Kind: KindStageStarted, Stage: "implement", Round: 1},
		{Kind: KindRoundNotRun, Stage: "implement", Round: 1, Cause: "the login expired"},
		{Kind: KindStageStarted, Stage: "implement", Round: 1},
		{Kind: KindStageDone, Stage: "implement", Round: 1},
		{Kind: KindLanded, PR: 7},
	} {
		e.At, e.Issue = at.Add(time.Duration(i)*time.Minute), "iss-1"
		m.Apply(e)
	}
	r := m.Runs[0]
	var rounds []string
	for _, s := range r.Stages {
		for _, x := range s.Rounds {
			rounds = append(rounds, fmt.Sprintf("%s %d %v", s.Name, x.N, x.State))
		}
	}
	// The landing adds a passed round of its review, pull request and
	// merge queue after implement's two.
	if len(rounds) != 5 || r.Retries() != 1 || r.Mark() != MarkRetried {
		t.Fatalf("the retried round: %v, %d retries, mark %v", rounds, r.Retries(), r.Mark())
	}
	if st := r.Stages[0]; st.Rounds[0].State != RoundNotRun || st.Rounds[1].N != 2 || st.Rounds[1].State != RoundPassed {
		t.Fatalf("the rounds: %v", rounds)
	}
}

// TestModelASetAsideAfterAHandBackLeavesTheRunYours: a run handed back stays
// the person's while its hand-back stands, so a set-aside or a pass that
// comes after it leaves the run on the yours list, with what the hand-back
// asked; a new run of the issue opened later starts afresh.
func TestModelASetAsideAfterAHandBackLeavesTheRunYours(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	for _, after := range []Kind{KindSetAside, KindPassedOver} {
		var m Model
		m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
		m.Apply(Event{At: at.Add(time.Minute), Kind: KindHandedBack, Issue: "iss-1", Run: "run-1", Ask: "decide the folder", Cause: "a decision"})
		m.Apply(Event{At: at.Add(2 * time.Minute), Kind: after, Issue: "iss-1", Run: "run-1", Cause: "later"})
		r := m.Runs[0]
		if len(m.Yours()) != 1 || r.Outcome != OutcomeHandedBack || r.Ask != "decide the folder" {
			t.Fatalf("%v after a hand-back: %d yours, outcome %v, ask %q", after, len(m.Yours()), r.Outcome, r.Ask)
		}
		m.Apply(Event{At: at.Add(3 * time.Minute), Kind: KindOpened, Issue: "iss-1", Run: "run-2", Lane: "lane-2"})
		if len(m.Yours()) != 0 || !m.Runs[0].InHand() {
			t.Fatalf("a new run of the issue after %v: %d yours, outcome %v", after, len(m.Yours()), m.Runs[0].Outcome)
		}
	}
}

// TestModelASetAsideLaneTriedAgainUnderItsRunIsInHand: the drive tries a lane
// set aside again under the same run id, with no lane opened: the lane's work
// takes the run back in hand, so the card shows it while it works, and its
// landing is the run's outcome, said once. A run handed back keeps its
// outcome through a later set-aside (TestModelASetAsideAfterAHandBackLeavesTheRunYours).
func TestModelASetAsideLaneTriedAgainUnderItsRunIsInHand(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	ev := func(min int, kind Kind, stage string, round int) Event {
		return Event{At: at.Add(time.Duration(min) * time.Minute), Kind: kind, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: stage, Round: round}
	}
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Title: "a title"})
	m.Apply(ev(1, KindStageStarted, "implement", 1))
	if ch := m.Apply(Event{At: at.Add(30 * time.Minute), Kind: KindSetAside, Issue: "iss-1", Run: "run-1", Cause: "blocked"}); !ch.Outcome {
		t.Fatal("the set-aside was not said as the run's outcome")
	}
	if m.Current() != nil {
		t.Fatal("a run set aside is still the lane in hand")
	}
	m.Apply(ev(90, KindStageStarted, "implement", 1))
	r := m.Find("iss-1")
	if m.Current() != r || !r.InHand() || r.Wait != nil || !r.Ended.IsZero() {
		t.Fatalf("the lane tried again is not in hand: current %v, outcome %v, ended %v", m.Current(), r.Outcome, r.Ended)
	}
	m.Apply(ev(95, KindStageDone, "implement", 1))
	if ch := m.Apply(Event{At: at.Add(100 * time.Minute), Kind: KindLanded, Issue: "iss-1", Run: "run-1", PR: 7}); !ch.Outcome {
		t.Fatal("the landing after the retry was not said as the run's outcome")
	}
	if r.Outcome != OutcomeLanded || r.Cause != "" || !r.Ended.Equal(at.Add(100*time.Minute)) {
		t.Fatalf("after the landing: outcome %v, cause %q, ended %v", r.Outcome, r.Cause, r.Ended)
	}
	if ch := m.Apply(Event{At: at.Add(101 * time.Minute), Kind: KindMerged, Issue: "iss-1", Run: "run-1", PR: 7}); ch.Outcome {
		t.Fatal("the merge after the landing said the outcome again")
	}
}

// TestModelASetAsideLaneTriedAgainAndHandedBackIsSaid: a lane set aside, tried
// again under the same run id and then handed back reaches the hand-back as
// the run's outcome, said once, with its ask, and is the person's.
func TestModelASetAsideLaneTriedAgainAndHandedBackIsSaid(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	var m Model
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at.Add(30 * time.Minute), Kind: KindSetAside, Issue: "iss-1", Run: "run-1", Cause: "blocked"})
	m.Apply(Event{At: at.Add(90 * time.Minute), Kind: KindStageStarted, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: "validate", Round: 1})
	ch := m.Apply(Event{At: at.Add(95 * time.Minute), Kind: KindHandedBack, Issue: "iss-1", Run: "run-1", Ask: "decide the folder", Cause: "a decision"})
	r := m.Find("iss-1")
	if !ch.Outcome || r.Outcome != OutcomeHandedBack || r.Ask != "decide the folder" || len(m.Yours()) != 1 {
		t.Fatalf("the hand-back after the retry: said %v, outcome %v, ask %q, %d yours", ch.Outcome, r.Outcome, r.Ask, len(m.Yours()))
	}
}
