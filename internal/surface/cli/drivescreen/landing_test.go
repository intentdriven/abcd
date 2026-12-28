package drivescreen

import (
	"strings"
	"testing"
	"time"
)

// landingRun applies evs to a fresh lane of mockIssue at mockClock(11, m, 0)
// for each event's minute, and draws its stages at the last.
func landingRows(t *testing.T, evs ...Event) (*Run, map[string]string) {
	t.Helper()
	m := &Model{}
	last := mockClock(11, 0, 0)
	m.Apply(Event{At: last, Kind: KindOpened, Issue: mockIssue, Run: "run-2612111100001048", Lane: "lane-1"})
	for _, e := range evs {
		e.Issue, e.Run, e.Lane = mockIssue, "run-2612111100001048", "lane-1"
		if e.At.After(last) {
			last = e.At
		}
		m.Apply(e)
	}
	r := m.Find(mockIssue)
	rows := map[string]string{}
	for _, l := range mockFrame.stageLines(r, nil, last, 0) {
		text := strings.Join(strings.Fields(l.text()), " ")
		_, rest, _ := strings.Cut(text, " ")
		for _, name := range laneStages {
			if rest == name || strings.HasPrefix(rest, name+" ") {
				rows[name] = text
			}
		}
	}
	return r, rows
}

// The land stage is drawn as three: the landing's review, which takes the
// review round its records commit goes to, the pull request with its number
// once open, and the merge queue, running once armed and failed at its time,
// naming the check, where the queue dropped it.
func TestTheLandingIsDrawnAsReviewPullRequestAndMergeQueue(t *testing.T) {
	at := func(m int) time.Time { return mockClock(11, m, 0) }
	evs := []Event{
		{At: at(1), Kind: KindStageStarted, Stage: "validate", Round: 1},
		{At: at(9), Kind: KindStageDone, Stage: "validate", Round: 1},
		{At: at(10), Kind: KindNote, Stage: "land", Landing: LandingReview},
		{At: at(10), Kind: KindStageStarted, Stage: "validate", Round: 2, Landing: LandingReview},
		{At: at(24), Kind: KindStageDone, Stage: "validate", Round: 2, Landing: LandingReview},
	}
	_, rows := landingRows(t, evs...)
	for name, want := range map[string]string{"validate": "✓ validate 8m", StageReview: "✓ review 14m",
		StagePullRequest: "· pull request", StageQueue: "· merge queue"} {
		if rows[name] != want {
			t.Errorf("before the push, %s draws %q, want %q", name, rows[name], want)
		}
	}
	evs = append(evs, Event{At: at(25), Kind: KindNote, Stage: "land", Landing: LandingOpen, PR: 2081},
		Event{At: at(26), Kind: KindNote, Stage: "land", Landing: LandingQueued, PR: 2081})
	_, rows = landingRows(t, evs...)
	if want := "✓ pull request 1m #2081"; rows[StagePullRequest] != want {
		t.Errorf("an open pull request draws %q, want %q", rows[StagePullRequest], want)
	}
	if !strings.HasPrefix(rows[StageQueue], "⠋ merge queue") {
		t.Errorf("an armed pull request's queue draws %q, want it running", rows[StageQueue])
	}
	dropped := append(evs, Event{At: mockClock(12, 2, 0), Kind: KindNote, Landing: LandingDropped, PR: 2081, Cause: "ubuntu suite"})
	r, rows := landingRows(t, dropped...)
	if want := "✗ merge queue 12:02 ubuntu suite failed"; rows[StageQueue] != want {
		t.Errorf("a dropped pull request's queue draws %q, want %q", rows[StageQueue], want)
	}
	if want := "✓ pull request 1m #2081"; rows[StagePullRequest] != want {
		t.Errorf("the pull request stays passed when the queue drops it: %q", rows[StagePullRequest])
	}
	if r.Dropped() == nil || !r.InHand() {
		t.Fatalf("a dropped lane is still in hand and says it was dropped: %+v", r)
	}
	var b Board
	m := &Model{}
	m.Apply(Event{At: at(0), Kind: KindOpened, Issue: mockIssue, Run: "run-2612111100001048", Lane: "lane-1"})
	for _, e := range dropped {
		e.Issue, e.Run, e.Lane = mockIssue, "run-2612111100001048", "lane-1"
		m.Apply(e)
	}
	b.Key(m, "RET", mockClock(12, 3, 0))
	if got := linesText(b.Lines(mockFrame, m, mockHead(25), mockClock(12, 3, 0), 0)); !strings.Contains(got, "! the queue dropped the pull request; it waits to be armed again") {
		t.Errorf("the opened run says the queue dropped it:\n%s", got)
	}
	landed := append(evs, Event{At: at(50), Kind: KindLanded, Stage: "land", PR: 2081})
	_, rows = landingRows(t, landed...)
	if want := "✓ merge queue 24m"; rows[StageQueue] != want {
		t.Errorf("a landed lane's queue draws %q, want %q", rows[StageQueue], want)
	}
}

// A parked lane's note that moves its landing nowhere, as a drive says a stuck
// entry refused at its bound (the loop's
// TestAStuckEntryRefusedAtTheBoundStaysAWaitingLaneOnADrain), leaves the merge queue
// running: the pull request is still in it, and no line says it was dropped.
// The plain feed says the note's sentence; an opened run draws no note's.
func TestAParkedNoteWithNoLandingLeavesTheQueueRunning(t *testing.T) {
	at := func(m int) time.Time { return mockClock(11, m, 0) }
	const said = "pull request #2081's entry in main's merge queue is still UNMERGEABLE"
	evs := []Event{
		{At: at(25), Kind: KindNote, Stage: "land", Landing: LandingOpen, PR: 2081},
		{At: at(26), Kind: KindNote, Stage: "land", Landing: LandingQueued, PR: 2081},
		{At: at(59), Kind: KindNote, Sentence: said},
	}
	r, rows := landingRows(t, evs...)
	if !strings.HasPrefix(rows[StageQueue], "⠋ merge queue") || r.Dropped() != nil || !r.InHand() {
		t.Errorf("the queue's row draws %q, want it running", rows[StageQueue])
	}
	var b Board
	m := &Model{}
	feed := Feed{Frame: mockFrame, Model: m}
	fed := feed.Apply(Event{At: at(0), Kind: KindOpened, Issue: mockIssue, Run: "run-2612111100001048", Lane: "lane-1"})
	for _, e := range evs {
		e.Issue, e.Run, e.Lane = mockIssue, "run-2612111100001048", "lane-1"
		fed = append(fed, feed.Apply(e)...)
	}
	if got, want := linesText(fed), said+"\n"; got != want {
		t.Errorf("the plain feed says %q, want the note alone, %q", got, want)
	}
	b.Key(m, "RET", at(59))
	got := linesText(b.Lines(mockFrame, m, mockHead(25), at(59), 0))
	if !strings.Contains(got, "⠋ merge queue") || strings.Contains(got, "dropped") || strings.Contains(got, "armed again") {
		t.Errorf("the opened run draws the merge queue running and no drop:\n%s", got)
	}
}

// A lane taken up again draws the stages it passed under an earlier drive as
// done, with no time, since this drive did not see them run
// (iss-2612092211102670); one taken up in the merge queue draws the review
// and its pull request so too.
func TestALaneTakenUpAgainDrawsTheStagesItPassedAsDone(t *testing.T) {
	_, rows := landingRows(t, Event{At: mockClock(11, 1, 0), Kind: KindTook, Stage: "validate"},
		Event{At: mockClock(11, 1, 0), Kind: KindStageStarted, Stage: "validate", Round: 1})
	for _, name := range []string{"worktree", "brief", "implement"} {
		if want := "✓ " + name; rows[name] != want {
			t.Errorf("a lane taken up at validate draws %s as %q, want %q", name, rows[name], want)
		}
	}
	if !strings.HasPrefix(rows["validate"], "⠋ validate") || rows[StageReview] != "· review" {
		t.Errorf("the stage taken up at and the one after it: %q, %q", rows["validate"], rows[StageReview])
	}
	_, rows = landingRows(t, Event{At: mockClock(11, 1, 0), Kind: KindTook, Stage: "land", Landing: LandingQueued, PR: 2081})
	if rows[StageReview] != "✓ review" || rows[StagePullRequest] != "✓ pull request #2081" || !strings.HasPrefix(rows[StageQueue], "⠋ merge queue") {
		t.Errorf("a lane taken up in the merge queue: %q, %q, %q", rows[StageReview], rows[StagePullRequest], rows[StageQueue])
	}
}

// linesText is ls as plain text, a line each.
func linesText(ls []Line) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(l.text() + "\n")
	}
	return b.String()
}

// Each reviewer of the review is a row of its own under it, in its state's
// colour: a reviewer that passed with the time it took and its verdict, one
// that asked for fixes red with its clock and findings, one still reading
// spinning; the review takes their outcome, and a run in hand says who asked
// for fixes. A drive with one reviewer draws one row, closing the tree.
func TestTheReviewDrawsARowForEachReviewer(t *testing.T) {
	at := func(m int) time.Time { return mockClock(11, m, 0) }
	start := []Event{
		{At: at(10), Kind: KindStageStarted, Stage: "validate", Round: 4, Role: "ruthless-reviewer", Landing: LandingReview},
		{At: at(11), Kind: KindStageStarted, Stage: "validate", Round: 4, Role: "security-reviewer", Landing: LandingReview},
	}
	r, rows := landingRows(t, start...)
	roles := []string{"ruthless-reviewer", "security-reviewer"}
	f := mockFrame
	got := linesText(f.reviewerLines(r, roles, at(20), 0))
	if want := "    ├─ ⠋ ruthless 10m       \n    └─ ⠋ security 9m        \n"; got != want || !strings.HasPrefix(rows[StageReview], "⠋ review") {
		t.Fatalf("two reviewers reading:\n%q, review %q", got, rows[StageReview])
	}
	passed := append(start, Event{At: at(22), Kind: KindVerdict, Stage: "validate", Round: 4, Role: "ruthless-reviewer", Landing: LandingReview, Cause: "SHIP", Passed: true})
	r, rows = landingRows(t, passed...)
	if !strings.HasPrefix(rows[StageReview], "⠋ review") {
		t.Fatalf("one reviewer still reading leaves the review running: %q", rows[StageReview])
	}
	failed := append(passed, Event{At: at(25), Kind: KindVerdict, Stage: "validate", Round: 4, Role: "security-reviewer", Landing: LandingReview,
		Cause: "FIX FIRST", Findings: []string{"security-reviewer: a.go:3", "security-reviewer: b.go:9"}})
	r, rows = landingRows(t, failed...)
	if got, want := linesText(f.reviewerLines(r, roles, at(26), 0)), "    ├─ ✓ ruthless 12m        ship\n    └─ ✗ security 11:25      fix first: 2 findings\n"; got != want {
		t.Fatalf("a reviewer asked for fixes:\n%q\nwant\n%q", got, want)
	}
	if rows[StageReview] != "✗ review 11:25 round 1" {
		t.Fatalf("the review takes its reviewer's outcome: %q", rows[StageReview])
	}
	if l := f.fixesLine(r); l == nil || l.text() != "  ! security asked for fixes; implement takes them, then both reviewers read again" {
		t.Fatalf("the run in hand says who asked for fixes: %v", l)
	}
	approved := append(passed, Event{At: at(25), Kind: KindVerdict, Stage: "validate", Round: 4, Role: "security-reviewer", Landing: LandingReview, Cause: "APPROVE", Passed: true})
	r, rows = landingRows(t, approved...)
	if rows[StageReview] != "✓ review 15m" || f.fixesLine(r) != nil {
		t.Fatalf("every reviewer passed: %q", rows[StageReview])
	}
	if got := linesText(f.reviewerLines(&Run{}, []string{"ruthless-reviewer"}, at(0), 0)); got != "    └─ · ruthless\n" {
		t.Fatalf("one reviewer to come: %q", got)
	}
}

// A lane past implement never reads "starting" on the lanes list: through its
// sync, its landing's records, that commit's review round and the landing's
// preflight, the row names the stage it is at, and the lane's view draws the
// preflight as its pull request's, noted.
func TestTheLanesListFollowsALaneThroughItsLanding(t *testing.T) {
	at := func(m int) time.Time { return mockClock(11, m, 0) }
	evs := []Event{
		{At: at(1), Kind: KindStageStarted, Stage: "implement", Round: 1, Role: "implementer"},
		{At: at(5), Kind: KindStageDone, Stage: "implement", Round: 1},
		{At: at(5), Kind: KindStageStarted, Stage: "validate", Round: 1, Role: "ruthless-reviewer"},
		{At: at(9), Kind: KindStageDone, Stage: "validate", Round: 1},
	}
	steps := []struct {
		e    Event
		want string
	}{
		{Event{At: at(10), Kind: KindNote, Stage: "validate", Landing: LandingReview, Sentence: "synced with main"}, "review"},
		{Event{At: at(11), Kind: KindNote, Stage: "land", Landing: LandingReview, Sentence: "committed the landing's records"}, "review"},
		{Event{At: at(12), Kind: KindStageStarted, Stage: "validate", Round: 2, Role: "ruthless-reviewer", Landing: LandingReview}, "review"},
		{Event{At: at(20), Kind: KindStageDone, Stage: "validate", Round: 2, Landing: LandingReview}, "review"},
		{Event{At: at(21), Kind: KindStageStarted, Stage: "preflight", Round: 1}, "preflight"},
		{Event{At: at(50), Kind: KindStageDone, Stage: "preflight", Round: 1}, "landing"},
		{Event{At: at(52), Kind: KindNote, Stage: "land", Landing: LandingOpen, PR: 2081}, "#2081"},
	}
	for i, st := range steps {
		evs = append(evs, st.e)
		r, rows := landingRows(t, evs...)
		row := mockFrame.runningRow(r, st.e.At, 0)
		if row.stage != st.want {
			t.Errorf("after %s %s, the lanes list reads %q, want %q", st.e.Kind, st.e.Stage, row.stage, st.want)
		}
		if i == 4 && !strings.HasPrefix(rows[StagePullRequest], "⠋ pull request") || i == 4 && !strings.HasSuffix(rows[StagePullRequest], "preflight") {
			t.Errorf("the running preflight draws %q, want the pull request running, noted", rows[StagePullRequest])
		}
	}
	_, rows := landingRows(t, evs...)
	if rows[StagePullRequest] != "✓ pull request 31m #2081" || rows[StageReview] != "✓ review 8m" {
		t.Errorf("the landing so far: %q, %q", rows[StageReview], rows[StagePullRequest])
	}
}

// A landing preflight held at the load gate spins with the wait in its note,
// as the gate's own lines move, and the lanes list keeps it at preflight: a
// lane waiting there never looks idle.
func TestAPreflightWaitingAtTheLoadGateSaysSo(t *testing.T) {
	at := func(m int) time.Time { return mockClock(11, m, 0) }
	evs := []Event{
		{At: at(1), Kind: KindStageStarted, Stage: "implement", Round: 1, Role: "implementer"},
		{At: at(5), Kind: KindStageDone, Stage: "implement", Round: 1},
		{At: at(21), Kind: KindStageStarted, Stage: "preflight", Round: 1},
		{At: at(22), Kind: KindStillRunning, Stage: "preflight", Cause: "waiting for the load gate, 5 ahead"},
	}
	r, rows := landingRows(t, evs...)
	if got := rows[StagePullRequest]; !strings.HasPrefix(got, "⠋ pull request") || !strings.HasSuffix(got, "preflight · waiting for the load gate, 5 ahead") {
		t.Fatalf("the waiting preflight draws %q", got)
	}
	if row := mockFrame.runningRow(r, at(30), 0); row.stage != "preflight" || row.mark != mockFrame.Spinner(0) {
		t.Errorf("the lanes list reads %q %q while the preflight waits", row.mark, row.stage)
	}
	evs = append(evs, Event{At: at(36), Kind: KindStillRunning, Stage: "preflight", Cause: "waiting for the load gate, 2 ahead"})
	if _, rows := landingRows(t, evs...); !strings.HasSuffix(rows[StagePullRequest], "2 ahead") {
		t.Errorf("the wait does not move with the queue: %q", rows[StagePullRequest])
	}
	// A still-running event with no cause (the preflight call's 30-minute
	// heartbeat) says nothing of the gate: the wait still stands.
	evs = append(evs, Event{At: at(51), Kind: KindStillRunning, Stage: "preflight"})
	if _, rows := landingRows(t, evs...); !strings.HasSuffix(rows[StagePullRequest], "preflight · waiting for the load gate, 2 ahead") {
		t.Errorf("a heartbeat cleared the wait at the gate: %q", rows[StagePullRequest])
	}
	evs = append(evs, Event{At: at(52), Kind: KindStillRunning, Stage: "preflight", Cause: GateLetThrough})
	if _, rows := landingRows(t, evs...); !strings.HasSuffix(rows[StagePullRequest], " preflight") {
		t.Errorf("the gate let it through, but the row reads %q", rows[StagePullRequest])
	}
}
