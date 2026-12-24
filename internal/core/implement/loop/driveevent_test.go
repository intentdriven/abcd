package loop

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The typed event the loop hands the drive's surface (spc-2611251805244246
// step 4): one event per line the loop says, Say or Event and never both, a
// host session's words kept out of the sentence, and every field the loop did
// not write masked.

const (
	evIssue     = "iss-2612010000000001"
	evHanded    = "iss-2612010000000002"
	evPassed    = "iss-2612010000000003"
	evMerged    = "iss-2612010000000004"
	evHeld      = "iss-2612010000000005"
	evRun       = "run-2612010000000001"
	evMergedRun = "run-2612010000000004"
	evTitle     = "The board cuts a long title mid-word"
	evHandTitle = "The intake page loses its filter"
	evHeldTitle = "A stale lock blocks the status line"
)

// eventDrive is a terminal on root with a clock its waits move, keeping what it
// hands Event, when typed, and what it hands Say.
type eventDrive struct {
	tm     *terminal
	clk    *clock
	events []DriveEvent
	lines  []string
}

func newEventDrive(t *testing.T, root string, typed bool) *eventDrive {
	t.Helper()
	d := &eventDrive{clk: &clock{t: driveT0}}
	o := TerminalOptions{
		Options: Options{Now: d.clk.now},
		Say:     func(s string) { d.lines = append(d.lines, s) },
		Sleep:   func(_ context.Context, dd time.Duration) { d.clk.t = d.clk.t.Add(dd) },
	}
	if typed {
		o.Event = func(e DriveEvent) { d.events = append(d.events, e) }
	}
	d.tm = newTerminal(root, o)
	return d
}

// ofKind is every event of kind, in order.
func (d *eventDrive) ofKind(kind string) []DriveEvent {
	var out []DriveEvent
	for _, e := range d.events {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// one is the one event of kind, failing unless there is exactly one.
func (d *eventDrive) one(t *testing.T, kind string) DriveEvent {
	t.Helper()
	got := d.ofKind(kind)
	if len(got) != 1 {
		t.Fatalf("%d %s events, want 1: %+v", len(got), kind, d.events)
	}
	return got[0]
}

// eventMove is a move that judged one issue, handed one back before its lane
// opened, passed one over, finished a merged lane and opened a lane.
func eventMove() DrainResult {
	return DrainResult{
		Dispositions: []capture.DrainVerdict{
			{ID: evIssue, Title: evTitle, Outcome: capture.DrainEligible},
			{ID: evHanded, Title: evHandTitle, Outcome: capture.DrainHandBack},
			{ID: evPassed, Title: "A major issue", Outcome: capture.DrainEligible},
		},
		Judged: &DrainJudgement{Issue: evIssue, Answer: JudgementNo, Reason: "a small fix", Applied: true},
		Routed: []DrainRoute{{Issue: evHanded, From: "judgement", Kind: "user-moment", Route: RouteHome, Home: "the product thinker",
			Reason: "the filter is a product call", Wrote: "nothing"}},
		Passed:   []Excluded{{ID: evPassed, Check: CheckNeedsPerson, Reason: "a major issue needs a person"}},
		Finished: []DrainFinished{{Issue: evMerged, RunID: evMergedRun, PR: 1811, Done: true}},
		Start:    &StartResult{RunID: evRun},
		Lane:     &DrainLane{Issue: evIssue, RunID: evRun},
		Counts:   DrainCounts{LanesOpened: 2},
	}
}

// eventScenario says a move, a step, a wait with a named end, an agent's call
// and how long it has run, and a stop.
func eventScenario(d *eventDrive) {
	ctx := context.Background()
	d.tm.sayMove(eventMove())
	d.tm.sayStep(evRun, StepResult{RunID: evRun, Lane: "lane-1", PerformedStage: StageBrief})
	d.tm.waitFor(driveOnPace, driveAt(30), driveAct{})
	d.tm.sleep(ctx, 10*time.Minute, "the pace window")
	d.tm.startCall("the " + RoleImplementer)
	d.clk.t = d.clk.t.Add(terminalCallSayEvery)
	d.tm.sayCallStill()
	d.tm.endCall()
	d.tm.stoppedBy(errors.New("the check before a stage failed"))
}

// A drive with Event set gets one event per line and Say gets none; with Event
// nil, Say gets each event's sentence, the lines of today.
func TestDriveEventGoesToEventOrSayNeverBoth(t *testing.T) {
	typed := newEventDrive(t, stateRoot(t, 60, 3), true)
	plain := newEventDrive(t, stateRoot(t, 60, 3), false)
	eventScenario(typed)
	eventScenario(plain)
	if len(typed.lines) != 0 {
		t.Fatalf("a drive with Event set says nothing on Say: %q", typed.lines)
	}
	var said []string
	for _, e := range typed.events {
		if !e.Quiet {
			said = append(said, e.Sentence)
		}
	}
	if !slices.Equal(said, plain.lines) {
		t.Fatalf("the sentences are not the lines Say gets:\n%s\nwant\n%s", strings.Join(said, "\n"), strings.Join(plain.lines, "\n"))
	}
	want := []string{EventJudged, EventHandedBack, EventPassedOver, EventMerged, EventOpened, EventStageDone, EventWait,
		EventStageStarted, EventStillRunning, EventStopping}
	var kinds []string
	for _, e := range typed.events {
		if !e.Quiet {
			kinds = append(kinds, e.Kind)
		}
	}
	if !slices.Equal(kinds, want) {
		t.Fatalf("kinds %v, want %v", kinds, want)
	}
	for _, e := range typed.events {
		if e.At.IsZero() || !slices.Contains(DriveEventKinds, e.Kind) {
			t.Fatalf("an event with no time or a kind not listed: %+v", e)
		}
	}
}

// Each line carries its kind and its fields.
func TestDriveEventCarriesEachLinesFields(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	eventScenario(d)
	if e := d.one(t, EventJudged); e.Issue != evIssue || e.Title != evTitle || e.Eligible != 2 || e.Opened != 2 || e.Acts || e.Cause == "" {
		t.Fatalf("the judgement: %+v", e)
	}
	if e := d.one(t, EventHandedBack); e.Issue != evHanded || e.Title != evHandTitle || e.Ask == "" || e.Command != "abcd "+evHanded || !e.Acts {
		t.Fatalf("a hand-back before any lane opened carries its title, what is asked and its command: %+v", e)
	}
	if e := d.one(t, EventPassedOver); e.Issue != evPassed || e.Cause != "a major issue needs a person" || !e.Acts || e.Command != "abcd "+evPassed {
		t.Fatalf("the issue passed over: %+v", e)
	}
	if e := d.one(t, EventMerged); e.Issue != evMerged || e.Run != evMergedRun || e.PR != 1811 {
		t.Fatalf("the merge: %+v", e)
	}
	if e := d.one(t, EventOpened); e.Issue != evIssue || e.Run != evRun || e.Title != evTitle || e.Eligible != 2 || e.Opened != 2 {
		t.Fatalf("the opening: %+v", e)
	}
	if e := d.one(t, EventStageDone); e.Run != evRun || e.Lane != "lane-1" || e.Stage != string(StageBrief) {
		t.Fatalf("the stage done: %+v", e)
	}
	if e := d.one(t, EventWait); e.Wait != 10*time.Minute || !e.Until.Equal(driveAt(30)) || e.Cause != "the pace window" || e.Host {
		t.Fatalf("a wait with its named end: %+v", e)
	}
	if e := d.one(t, EventStageStarted); e.Role != RoleImplementer {
		t.Fatalf("the agent's start: %+v", e)
	}
	if e := d.one(t, EventStillRunning); e.Role != RoleImplementer {
		t.Fatalf("the agent still running: %+v", e)
	}
	if e := d.one(t, EventStopping); !e.Acts || e.Cause != "the check before a stage failed" {
		t.Fatalf("the stop: %+v", e)
	}
}

// A hand-back of each route kind asks the person something in the drive's own
// words and names one command composed from the route's kind and a whole,
// validated id; nothing an agent or an issue wrote reaches either.
func TestDriveEventHandBackAskAndCommandByRoute(t *testing.T) {
	draft := "itd-2612010000000009"
	cases := []struct {
		route DrainRoute
		cmd   string
	}{
		{DrainRoute{Issue: evHanded, From: "lane", Kind: "user-moment", Route: RoutePromoted, Draft: draft}, "abcd " + draft},
		{DrainRoute{Issue: evHanded, From: "lane", Kind: "trust", Route: RouteDecisionRecord, Question: "Should the agent run `rm -rf /`?"}, "abcd " + evHanded},
		{DrainRoute{Issue: evHanded, From: "field", Kind: "severity", Route: RouteRule, Rule: "severity", Reason: "major"}, "abcd " + evHanded},
		{DrainRoute{Issue: evHanded, From: "judgement", Kind: "home", Route: RouteHome, Home: "a person"}, "abcd " + evHanded},
		// A draft that is no whole id is never put in a command.
		{DrainRoute{Issue: evHanded, From: "lane", Kind: "user-moment", Route: RoutePromoted, Draft: "itd-1; rm -rf /"}, "abcd " + evHanded},
		// Nor is an issue that is no whole id.
		{DrainRoute{Issue: "iss-1\x1b[2J", From: "lane", Kind: "home", Route: RouteHome}, ""},
	}
	asks := map[string]bool{}
	for _, c := range cases {
		d := newEventDrive(t, stateRoot(t, 60, 3), true)
		d.tm.sayMove(DrainResult{Routed: []DrainRoute{c.route}})
		e := d.one(t, EventHandedBack)
		if e.Command != c.cmd || e.Ask == "" || !e.Acts {
			t.Fatalf("%s: ask %q command %q, want command %q", c.route.Route, e.Ask, e.Command, c.cmd)
		}
		for _, agent := range []string{"rm -rf", c.route.Question, c.route.Home, c.route.Reason} {
			if agent != "" && (strings.Contains(e.Ask, agent) || strings.Contains(e.Command, agent)) {
				t.Fatalf("%s: words the drive did not write reach the ask or the command: %+v", c.route.Route, e)
			}
		}
		if termsafe.SanitizeLine(e.Issue) != e.Issue {
			t.Fatalf("the issue is not masked: %q", e.Issue)
		}
		asks[c.route.Route+e.Ask] = true
	}
	if len(asks) != 4 {
		t.Fatalf("each route kind asks its own thing: %v", asks)
	}
}

// An issue held back before any lane opened carries its title, read from the
// move's own plan, what is asked and the command; one whose title the plan does
// not hold carries none.
func TestDriveEventAHoldCarriesItsTitle(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.last = DrainResult{Dispositions: []capture.DrainVerdict{{ID: evHeld, Title: evHeldTitle}}}
	for range terminalJudgeAsks {
		d.tm.holdBack(evHeld)
	}
	if e := d.one(t, EventHeldBack); e.Issue != evHeld || e.Title != evHeldTitle || e.Ask == "" || e.Command != "abcd "+evHeld || !e.Acts {
		t.Fatalf("the hold: %+v", e)
	}
	d = newEventDrive(t, stateRoot(t, 60, 3), true)
	for range terminalJudgeAsks {
		d.tm.holdBack(evHeld)
	}
	if e := d.one(t, EventHeldBack); e.Title != "" {
		t.Fatalf("a title the plan does not hold is none: %+v", e)
	}
}

// A take-over and a take-up are one kind, told apart by Over, each with the
// lane's title.
func TestDriveEventTakeOverAndTakeUp(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	run := State{RunID: evRun, Key: evIssue, Lanes: []Lane{{ID: "lane-1", Key: evIssue, StepTitle: evTitle, Stage: StageImplement}}}
	d.tm.sayTook(run, true)
	if done, _ := d.tm.tookUp(context.Background(), run, nil); done {
		t.Fatal("a lane taken up goes on")
	}
	got := d.ofKind(EventTook)
	if len(got) != 2 || !got[0].Over || got[1].Over {
		t.Fatalf("a take-over then a take-up: %+v", got)
	}
	for _, e := range got {
		if e.Issue != evIssue || e.Run != evRun || e.Lane != "lane-1" || e.Title != evTitle || e.Stage != string(StageImplement) {
			t.Fatalf("the take's fields: %+v", e)
		}
	}
	// A title that is only the id is no title.
	run.Lanes[0].StepTitle = evIssue
	d.tm.sayTook(run, false)
	if e := d.ofKind(EventTook)[2]; e.Title != "" {
		t.Fatalf("an id is not a title: %+v", e)
	}
}

// A set-aside carries the lane and its cause.
func TestDriveEventASetAside(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.setLaneAside(SetAsideLane{Issue: evIssue, Run: evRun, Reason: "another driver holds the run", Since: driveAt(0), At: driveAt(60)}, false)
	if e := d.one(t, EventSetAside); e.Issue != evIssue || e.Run != evRun || e.Cause != "another driver holds the run" || e.Acts {
		t.Fatalf("the set-aside: %+v", e)
	}
}

// A wait at a lane that awaits an agent's receipt carries Host, a cause in the
// drive's own words, and a sentence that names neither host command, on Event
// and on Say alike; a drain's next move is a host session's only where its
// words name a host session's command.
func TestDriveEventAHostSessionsWordsStayOutOfTheSentence(t *testing.T) {
	next := "start a fresh implementer agent with the brief b.md; when it has written its receipt, run `abcd implement receipt r.json`"
	for _, typed := range []bool{true, false} {
		d := newEventDrive(t, stateRoot(t, 60, 3), typed)
		d.tm.failed(context.Background(), false, d.tm.stepNext(evRun, StepResult{Lane: "lane-1", Next: next}, evRun+" did not move"))
		if !typed {
			if len(d.lines) != 1 || strings.Contains(d.lines[0], "implement receipt") || !strings.Contains(d.lines[0], "did not move") {
				t.Fatalf("the line Say gets: %q", d.lines)
			}
			continue
		}
		e := d.one(t, EventWait)
		if !e.Host || e.Detail != next || e.Run != evRun || e.Lane != "lane-1" || !strings.Contains(e.Cause, "did not move") ||
			strings.Contains(e.Cause, "implement") || hostCommand(e.Sentence) {
			t.Fatalf("the receipt's wait: %+v", e)
		}
	}
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sleep(context.Background(), time.Minute, d.tm.drainNext(DrainResult{Next: "nothing before 10:00; a lane in progress may still be driven with `abcd implement step`"}, "the drain's pace window"))
	d.tm.sleep(context.Background(), time.Hour, d.tm.drainNext(DrainResult{Next: "the drain waits until 11:00: held by quinn; run `abcd drain` again at or after 11:00"}, "work others hold"))
	got := d.ofKind(EventWait)
	if len(got) != 2 || !got[0].Host || hostCommand(got[0].Sentence) || got[0].Cause != "nothing before 10:00" {
		t.Fatalf("a drain's next move naming a host command: %+v", got)
	}
	if got[1].Host || !strings.Contains(got[1].Sentence, "run `abcd drain` again") {
		t.Fatalf("a drain's next move naming none is said as it stands: %+v", got[1])
	}
	// A stop's remedy naming a host command is left out of its sentence; one
	// naming none stays.
	d = newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.haltedBy(contend(StageStop, "", "", "a stop set by quinn holds", "the person's own `abcd implement stop --lift` lifts it; hand back any receipt you hold with `abcd implement receipt`, then stop"))
	d.tm.haltedBy(contend(StageStop, "", "", "a stop set by another account holds", "only the person lifts it"))
	got = d.ofKind(EventStopping)
	if len(got) != 2 || !got[0].Host || hostCommand(got[0].Sentence) || got[0].Cause != "a stop set by quinn holds" || !got[0].Acts {
		t.Fatalf("a stop whose remedy is a host session's: %+v", got)
	}
	if got[1].Host || !strings.Contains(got[1].Sentence, "only the person lifts it") {
		t.Fatalf("a stop whose remedy is a person's: %+v", got[1])
	}
}

// TestADrainsNextKeepsThePersonsActOnTheWait: a drain's Next that owes a
// person the withdrawal of an armed pull request, and names a host session's
// step beside it, is said on the wait without the step: the person's act
// (`gh pr merge <n> --disable-auto`) stays on the line, the step is the
// wait's Host detail, and Full keeps the whole Next for the log.
func TestADrainsNextKeepsThePersonsActOnTheWait(t *testing.T) {
	b := stuckBounds{refusals: PaceValue{Value: BundledStuckRefusals}, minutes: PaceValue{Value: BundledStuckMinutes}}
	next := evIssue + "'s lane, run " + evRun + ", needs a person: " + owedToPerson(Lane{PR: 41}, 90, true, b) +
		"; run `abcd drain` again routes the hand-back once the forge reports no arming"
	if !hostCommand(next) {
		t.Fatalf("premise: the owed Next names a host session's step: %s", next)
	}
	const act = "`gh pr merge 41 --disable-auto`"
	for _, typed := range []bool{true, false} {
		d := newEventDrive(t, stateRoot(t, 60, 3), typed)
		d.tm.sleep(context.Background(), time.Minute, d.tm.drainNext(DrainResult{Next: next}, "the drain waits on "+evIssue+"'s lane"))
		if !typed {
			if len(d.lines) != 1 || hostCommand(d.lines[0]) || !strings.Contains(d.lines[0], act) {
				t.Fatalf("the wait Say gets loses the person's act or names a host step: %q", d.lines)
			}
			continue
		}
		e := d.one(t, EventWait)
		if !e.Host || hostCommand(e.Sentence) || !strings.Contains(e.Sentence, act) || !strings.Contains(e.Sentence, "run `abcd drain` again") {
			t.Fatalf("the wait loses the person's act or names a host step: %+v", e)
		}
		if !strings.Contains(e.Detail, "abcd implement step") {
			t.Fatalf("the host session's step is not the wait's detail: %q", e.Detail)
		}
		if !strings.Contains(e.Full, next) {
			t.Fatalf("the wait's Full does not keep the whole Next for the log:\n%s", e.Full)
		}
	}
}

// TestAWaitsAndAStopsCauseNameNoHostVerb: a wait or a stop whose cause, as
// its site composed it, names a host session's command says it without the
// parts naming one, through the one judgement emit makes: those parts are
// its Host detail and Full keeps the whole line for the log.
func TestAWaitsAndAStopsCauseNameNoHostVerb(t *testing.T) {
	const why = "the lane's pull request waits on its checks, and each `abcd implement step` tries it again; a person may close it"
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sleep(context.Background(), time.Minute, why)
	d.tm.stopOn(nil, why)
	for _, kind := range []string{EventWait, EventStopping} {
		e := d.one(t, kind)
		if !e.Host || hostCommand(e.Sentence) || hostCommand(e.Cause) || !strings.Contains(e.Sentence, "a person may close it") ||
			!strings.Contains(e.Detail, "abcd implement step") || !strings.Contains(e.Full, why) {
			t.Fatalf("the %s's cause names a host session's command or loses the rest: %+v", kind, e)
		}
	}
}

// hostCommand reports whether s names a host session's command.
func hostCommand(s string) bool {
	return strings.Contains(s, "abcd implement receipt") || strings.Contains(s, "abcd implement step")
}

// A round that did not run is a wait of its own kind; a failed round is said
// once, quiet, with its stage, round, role and the findings masked, and gives
// Say nothing.
func TestDriveEventRounds(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.waitEvent(DriveEvent{Kind: EventRoundNotRun, Run: evRun, Lane: "lane-1", Role: RoleImplementer})
	d.tm.failed(context.Background(), false, "the implementer of "+evRun+" did not run: the login expired")
	if e := d.one(t, EventRoundNotRun); e.Role != RoleImplementer || e.Run != evRun || e.Wait <= 0 || e.Quiet {
		t.Fatalf("the round that did not run: %+v", e)
	}
	lane := Lane{ID: "lane-1", Key: evIssue, Stage: StageValidate, Validation: []ValidationRound{{Round: 1, Validators: []ValidatorRun{
		{Role: "reviewer", Verdict: "needs-work", Findings: []Finding{{File: "a.go\x1b[2J", Line: 3}}},
		{Role: "security-reviewer", Verdict: "ship", Pass: true},
	}}}}
	for _, typed := range []bool{true, false} {
		d := newEventDrive(t, stateRoot(t, 60, 3), typed)
		d.tm.sayRoundFailed(evRun, lane)
		d.tm.sayRoundFailed(evRun, lane)
		if !typed {
			if len(d.lines) != 0 {
				t.Fatalf("a quiet event gives Say nothing: %q", d.lines)
			}
			continue
		}
		e := d.one(t, EventRoundFailed)
		if !e.Quiet || e.Stage != string(StageValidate) || e.Round != 1 || e.Role != "reviewer" || e.Issue != evIssue ||
			len(e.Findings) != 1 || strings.ContainsRune(e.Findings[0], 0x1b) || e.Cause == "" || e.Sentence == "" {
			t.Fatalf("the failed round: %+v", e)
		}
	}
	// A round still out, or one every validator passed, is no failed round.
	lane.Validation[0].Validators[0].Verdict = ""
	d = newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sayRoundFailed(evRun, lane)
	lane.Validation[0].Validators[0] = ValidatorRun{Role: "reviewer", Verdict: "ship", Pass: true}
	d.tm.sayRoundFailed(evRun, lane)
	if len(d.events) != 0 {
		t.Fatalf("no failed round: %+v", d.events)
	}
}

// What an agent did is a quiet event, with its kind from the closed list, its
// sentence logged at most once a minute; a kind not on the list gives none.
func TestDriveEventActivityIsQuietAndLoggedOnceAMinute(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	at := driveAt(1)
	for _, a := range []runner.Activity{
		{At: at, Kind: runner.ActivityEdit},
		{At: at.Add(30 * time.Second), Kind: runner.ActivityCommand},
		{At: at.Add(61 * time.Second), Kind: runner.ActivityRead},
		{At: at.Add(62 * time.Second), Kind: runner.ActivityKind("ran `rm -rf /`\x1b[2J")},
	} {
		d.tm.activity(evRun, "lane-1", RoleImplementer, a)
	}
	got := d.ofKind(EventActivity)
	if len(got) != 3 || len(d.events) != 3 {
		t.Fatalf("three activities and nothing else: %+v", d.events)
	}
	for i, e := range got {
		if !e.Quiet || e.Run != evRun || e.Lane != "lane-1" || e.Role != RoleImplementer {
			t.Fatalf("activity %d: %+v", i, e)
		}
	}
	if got[0].Activity != string(runner.ActivityEdit) || got[0].Sentence == "" || got[1].Sentence != "" || got[2].Sentence == "" {
		t.Fatalf("logged at most once a minute: %+v", got)
	}
	plain := newEventDrive(t, stateRoot(t, 60, 3), false)
	plain.tm.activity(evRun, "lane-1", RoleImplementer, runner.Activity{At: at, Kind: runner.ActivityEdit})
	plain.tm.activityLost(evRun, "lane-1", RoleImplementer, runner.ActivityLoss{Overflowed: 2})
	if len(plain.lines) != 0 {
		t.Fatalf("a quiet event gives Say nothing: %q", plain.lines)
	}
	d.tm.activityLost(evRun, "lane-1", RoleImplementer, runner.ActivityLoss{})
	d.tm.activityLost(evRun, "lane-1", RoleImplementer, runner.ActivityLoss{Panicked: 1, Overflowed: 2, Abandoned: 3})
	if notes := d.ofKind(EventNote); len(notes) != 1 || !notes[0].Quiet || !strings.Contains(notes[0].Sentence, "6") {
		t.Fatalf("a loss is one quiet note, and none is nothing: %+v", notes)
	}
}

// A launch asks for activity only where the drive takes it, and each launch is
// handed a fresh zero count of what it lost.
func TestDriveEventEachLaunchHasAFreshActivityLoss(t *testing.T) {
	var req runner.Request
	if lost := (Options{}).activityRequest(&req, evRun, "lane-1", RoleImplementer); lost != nil || req.OnActivity != nil || req.ActivityLost != nil {
		t.Fatal("a launch no drive takes activity from asks for none")
	}
	var heard []string
	o := Options{RunnerActivity: func(run, lane, role string, a runner.Activity) {
		heard = append(heard, run+" "+lane+" "+role+" "+string(a.Kind))
	}}
	first := o.activityRequest(&req, evRun, "lane-1", RoleImplementer)
	*first = runner.ActivityLoss{Overflowed: 4}
	var again runner.Request
	second := o.activityRequest(&again, evRun, "lane-1", RoleImplementer)
	if first == second || *second != (runner.ActivityLoss{}) || again.ActivityLost != second {
		t.Fatalf("each launch is handed a fresh zero count: %+v %+v", first, second)
	}
	again.OnActivity(runner.Activity{Kind: runner.ActivityEdit})
	if len(heard) != 1 || heard[0] != evRun+" lane-1 "+RoleImplementer+" edited a file" {
		t.Fatalf("the activity reaches the drive with its run, lane and role: %q", heard)
	}
}

// Every field the loop did not write is masked, in the event and its sentence.
func TestDriveEventMasksWhatTheLoopDidNotWrite(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	hostile := "a\x1b[2J\x1b[1;1H‮b​c d"
	d.tm.emit(DriveEvent{Kind: EventNote, Issue: hostile, Run: hostile, Lane: hostile, Stage: hostile, Role: hostile, Title: hostile,
		Cause: hostile, Findings: []string{hostile}, Ask: hostile, Command: hostile, Activity: hostile, Detail: hostile, Sentence: hostile})
	e := d.one(t, EventNote)
	for _, s := range append([]string{e.Issue, e.Run, e.Lane, e.Stage, e.Role, e.Title, e.Cause, e.Ask, e.Command, e.Activity, e.Detail, e.Sentence}, e.Findings...) {
		if termsafe.SanitizeLine(s) != s || strings.ContainsRune(s, 0x1b) {
			t.Fatalf("a field is not masked: %q in %+v", s, e)
		}
	}
	// A title from the plan carrying control codes is masked too.
	d = newEventDrive(t, stateRoot(t, 60, 3), true)
	res := eventMove()
	res.Dispositions[0].Title = hostile
	d.tm.sayMove(res)
	if e := d.one(t, EventOpened); strings.ContainsRune(e.Title, 0x1b) || termsafe.SanitizeLine(e.Title) != e.Title {
		t.Fatalf("the opening's title is not masked: %q", e.Title)
	}
}

// actsSites is every DriveEvent the loop composes, by the function composing it
// and its kind, with whether a person may have to act on it. A new event is not
// composed without deciding.
var actsSites = map[string]bool{
	"activity " + EventActivity:          false,
	"activityLost " + EventNote:          false,
	"say " + EventNote:                   false,
	"sayBeforeStart " + EventNote:        false,
	"sayMove " + EventJudged:             false,
	"sayMove " + EventHandedBack:         true,
	"sayFinished " + EventMerged:         false,
	"letGoForFF " + EventNote:            false,
	"haltOnSignal " + EventNote:          false,
	"sayParked " + EventNote:             false,
	"sayFinished " + EventNote:           false,
	"sayMove " + EventOpened:             false,
	"sayMove " + EventResumed:            false,
	"notePassedOver " + EventPassedOver:  true,
	"holdBack " + EventHeldBack:          true,
	"sayStep " + EventNote:               false,
	"sayStep " + EventAgentCall:          false,
	"stopLane " + EventSetAside:          false,
	"sayToLog " + EventNote:              false,
	"sayStep " + EventStageDone:          false,
	"sayStep " + EventLanded:             false,
	"sayStep " + EventResumed:            false,
	"sayRoundFailed " + EventRoundFailed: false,
	"sayVerdicts " + EventVerdict:        false,
	"ownPreflight " + EventStillRunning:  false,
	"sayWait " + EventWait:               false,
	"startCall " + EventStageStarted:     false,
	"startCall " + EventNote:             false,
	// A judge starting is information: nothing is asked of a person until it answers.
	"startJudge " + EventNote:                false,
	"sayCallStill " + EventStillRunning:      false,
	"setLaneAside " + EventSetAside:          false,
	"sayTook " + EventTook:                   false,
	"stopOn " + EventStopping:                true,
	"stoppedOnChange " + EventStopping:       true,
	"haltedBy " + EventStopping:              true,
	"pastBound " + EventStopping:             false,
	"idle " + EventStopping:                  true,
	"limited " + EventStopping:               true,
	"ownPreflight " + EventStageStarted:      false,
	"stepNext " + EventWait:                  false,
	"drainNext " + EventWait:                 false,
	"notRun " + EventRoundNotRun:             false,
	"ownPreflight " + EventStageDone:         false,
	"sayPreflightFailed " + EventRoundFailed: false,
	// A wait for free disk space ends by itself once there is room; the act it
	// asks for is the drive state's (waitFor), as at every other wait.
	"waitDisk " + EventWait:                         false,
	"diskFoundRoom " + EventNote:                    false,
	"sayPreflightWaitsForDisk " + EventStillRunning: false,
	"sayPreflightWaitsForDisk " + EventNote:         false,
	// A preflight's failure left uncounted for a low disk: the person may have
	// to free space.
	"preflightDiskLow " + EventNote: true,
	// A check that stops a lane whose preflight passed is a wall or a tool
	// changed under the drive, and the lane waits with nothing else said.
	"ownPreflight " + EventNote: true,
	// The stop after the lane in hand is the person's own ask, set or
	// withdrawn by them, so none of its events asks them to act.
	"announceAfterLane " + EventNote:     false,
	"announceAfterLane " + EventStopping: false,
	"endsAfterLane " + EventStopping:     false,
}

// The sites that set Acts are held by a table: every DriveEvent literal in the
// package names its kind, and its Acts is what the table says for its function
// and kind. The walk reads composite literals in function bodies only: an Acts
// or a Kind set after the literal, or a literal at package level, is not seen
// (sayWait takes a held event's Kind so, and no Acts is set after a literal).
func TestDriveEventActsSitesAreHeldByATable(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				if id, ok := lit.Type.(*ast.Ident); !ok || id.Name != "DriveEvent" {
					return true
				}
				kind, acts := "", "false"
				for _, el := range lit.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key := kv.Key.(*ast.Ident).Name
					switch key {
					case "Kind":
						if id, ok := kv.Value.(*ast.Ident); ok {
							kind = id.Name
						}
					case "Acts":
						if id, ok := kv.Value.(*ast.Ident); ok {
							acts = id.Name
						} else {
							acts = "computed"
						}
					}
				}
				pos := fset.Position(lit.Pos())
				if kind == "" {
					t.Errorf("%s: a DriveEvent in %s names no kind constant", pos, fn.Name.Name)
					return true
				}
				site := fn.Name.Name + " " + kindValue(t, kind)
				want, listed := actsSites[site]
				if !listed {
					t.Errorf("%s: %q is not in the table of sites; decide whether a person may have to act", pos, site)
					return true
				}
				wantActs := "false"
				if want {
					wantActs = "true"
				}
				if acts != wantActs {
					t.Errorf("%s: %q sets Acts %s, the table says %v", pos, site, acts, want)
				}
				seen[site] = true
				return true
			})
		}
	}
	var gone []string
	for site := range actsSites {
		if !seen[site] {
			gone = append(gone, site)
		}
	}
	sort.Strings(gone)
	if len(gone) > 0 {
		t.Errorf("the table lists sites the package no longer has: %q", gone)
	}
}

// kindValue is the value of the kind constant name.
func kindValue(t *testing.T, name string) string {
	t.Helper()
	for k, v := range map[string]string{
		"EventJudged": EventJudged, "EventOpened": EventOpened, "EventTook": EventTook, "EventStageStarted": EventStageStarted,
		"EventStageDone": EventStageDone, "EventRoundFailed": EventRoundFailed, "EventRoundNotRun": EventRoundNotRun,
		"EventActivity": EventActivity, "EventStillRunning": EventStillRunning, "EventWait": EventWait, "EventResumed": EventResumed,
		"EventLanded": EventLanded, "EventMerged": EventMerged, "EventHandedBack": EventHandedBack, "EventHeldBack": EventHeldBack,
		"EventPassedOver": EventPassedOver, "EventSetAside": EventSetAside, "EventStopping": EventStopping, "EventNote": EventNote,
		"EventAgentCall": EventAgentCall, "EventVerdict": EventVerdict,
	} {
		if k == name {
			return v
		}
	}
	t.Fatalf("%s is not a kind constant", name)
	return ""
}

// On the package's drive world, a drive with Event set says nothing on Say and
// hands its lines as events: the judgement, the opening with the issue's title,
// each stage's start and end with its round, and the landing.
func TestDriveEventOnADrive(t *testing.T) {
	w := newTerminalWorld(t)
	o := w.options(t)
	o.MaxLanes = 1
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	// The land stage records the pull request's number, as land.go does, so
	// the landing's event carries it only if it is read after the stage.
	const landedPR = 4242
	for i := range o.Stages {
		if o.Stages[i].Name != StageLand {
			continue
		}
		land := o.Stages[i].Run
		o.Stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			out, err := land(c, l)
			if err == nil {
				l.PR = landedPR
			}
			return out, err
		}
	}
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalCap || len(w.lines) != 0 {
		t.Fatalf("the drive lands its lane and says nothing on Say: %+v %q", res, w.lines)
	}
	var kinds []string
	var opened, started, landed DriveEvent
	done := map[string]int{}
	for _, e := range events {
		kinds = append(kinds, e.Kind)
		switch e.Kind {
		case EventLanded:
			landed = e
		case EventOpened:
			opened = e
		case EventStageStarted:
			if e.Role == RoleImplementer {
				started = e
			}
		case EventStageDone:
			done[e.Stage] = e.Round
		}
		if hostCommand(e.Sentence) || termsafe.Sanitize(e.Sentence) != e.Sentence {
			t.Fatalf("a sentence names a host command or a control code: %+v", e)
		}
	}
	if opened.Run == "" || opened.Issue == "" || opened.Title == "" || opened.Title == opened.Issue || opened.Lane == "" {
		t.Fatalf("the opening carries its run, lane and the issue's title: %+v\n%v", opened, kinds)
	}
	if started.Run != opened.Run || started.Stage != string(StageImplement) || started.Round != 1 || started.Issue != opened.Issue {
		t.Fatalf("the implementer's start carries its lane's stage and round: %+v", started)
	}
	for s, round := range map[Stage]int{StageWorktree: 0, StageBrief: 0, StageImplement: 1, StageValidate: 1} {
		if r, ok := done[string(s)]; !ok || r != round {
			t.Fatalf("%s done, round %d: %v\n%v", s, round, done, kinds)
		}
	}
	if !slices.Contains(kinds, EventJudged) || !slices.Contains(kinds, EventLanded) {
		t.Fatalf("a judgement and a landing: %v", kinds)
	}
	if landed.PR != landedPR || landed.Run != opened.Run || landed.Stage != string(StageLand) {
		t.Fatalf("the landing carries the pull request's number the land stage recorded: %+v", landed)
	}
}

// A validate round that did not pass hands its findings to a fresh implementer,
// whose start is an event naming the validate stage and the failed round. When
// its receipt verifies, the loop ends that round with a stage-done carrying the
// same run, lane, role, stage and round, so nothing the drive shows keeps a
// round running that the loop has finished.
func TestDriveEventAFixRoundIsEndedOnADrive(t *testing.T) {
	w := newTerminalWorld(t)
	for i := range w.stages {
		if w.stages[i].Name != StageValidate {
			continue
		}
		w.stages[i].Repeats = true
		w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
			if fixReceipted(*l) {
				return Outcome{Note: "round 2 passed"}, nil
			}
			l.Validation = []ValidationRound{{Round: 1, Validators: []ValidatorRun{
				{Role: "reviewer", Verdict: "needs-work"},
				{Role: "checker", Verdict: "ship", Pass: true},
			}}}
			return Outcome{Await: &Await{Role: RoleImplementer, Brief: filepath.Join(c.RepoRoot, l.Brief),
				Receipt: filepath.Join(c.RepoRoot, RunRelDir, "receipt-fix.json")}, Note: "round 1 did not pass"}, nil
		}
		w.stages[i].Verify = func(c Context, l *Lane, receipt string) error {
			raw, err := os.ReadFile(receipt)
			if err != nil || strings.TrimSpace(string(raw)) != "{}" {
				return refuse("receipt", "", l.ID, "no receipt the contract accepts at "+receipt, "write it, then hand it back")
			}
			l.Receipts = append(l.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receipt})
			return nil
		}
	}
	o := w.options(t)
	o.MaxLanes = 1
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalCap {
		t.Fatalf("the drive lands its lane after the fix round: %+v", res)
	}
	start, end := -1, -1
	for i, e := range events {
		fix := e.Role == RoleImplementer && e.Stage == string(StageValidate)
		switch {
		case fix && e.Kind == EventStageStarted:
			start = i
		case fix && e.Kind == EventStageDone:
			end = i
		}
	}
	if start < 0 || end < 0 || end < start {
		t.Fatalf("the fix implementer's round is started (%d) and ended after it (%d): %+v", start, end, events)
	}
	s, e := events[start], events[end]
	if e.Run == "" || e.Run != s.Run || e.Lane == "" || e.Lane != s.Lane || e.Round != 1 || e.Round != s.Round || e.Issue != s.Issue || e.Sentence == "" {
		t.Fatalf("the fix round's end names its run, lane, stage and round as its start did:\nstart %+v\nend   %+v", s, e)
	}
}

// fixReceipted reports whether l holds a fix implementer's verified receipt, the
// lane's second implementer receipt.
func fixReceipted(l Lane) bool {
	n := 0
	for _, r := range l.Receipts {
		if r.Role == RoleImplementer {
			n++
		}
	}
	return n >= 2
}

// On a lane that awaits an agent's receipt, the drive's wait carries Host and
// the step's Next, and no sentence names a host session's command, while the
// run's record still holds what the Next is made from.
func TestDriveEventAReceiptWaitOnADrive(t *testing.T) {
	w := newTerminalWorld(t)
	for i := range w.stages {
		if w.stages[i].Name == StageImplement {
			w.stages[i].Run = func(c Context, l *Lane) (Outcome, error) {
				return Outcome{Await: &Await{Role: RoleAuditor, Brief: filepath.Join(c.RepoRoot, l.Brief),
					Receipt: filepath.Join(c.RepoRoot, RunRelDir, "receipt-held.json")}}, nil
			}
		}
	}
	o := w.options(t)
	o.MaxLanes = 1
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ended != TerminalOutage || res.Run == "" || len(w.lines) != 0 {
		t.Fatalf("the run ends at the outage's limit, saying nothing on Say: %+v %q", res, w.lines)
	}
	host := 0
	for _, e := range events {
		if hostCommand(e.Sentence) {
			t.Fatalf("a sentence names a host session's command: %+v", e)
		}
		if e.Kind == EventWait && e.Host {
			host++
			// The lane waits on its run's window or on its receipt: either way the
			// cause is the drive's own and the Next is the detail.
			if !strings.Contains(e.Detail, "abcd implement receipt") || e.Run != res.Run || e.Cause == "" || strings.Contains(e.Cause, "implement") {
				t.Fatalf("the receipt's wait: %+v", e)
			}
		}
	}
	if host == 0 {
		t.Fatalf("no wait carried the step's Next as a host session's: %+v", events)
	}
	run, err := ReadState(w.repo.Root(), res.Run)
	if err != nil {
		t.Fatal(err)
	}
	i := run.current()
	if i < 0 || !strings.Contains(nextMove(run, run.Lanes[i]), "abcd implement receipt") {
		t.Fatalf("the run's record no longer holds the receipt it awaits: %+v", run.Lanes)
	}
}

// A role whose runner did not start it pauses the lane, and the drive's wait on
// it is a round that did not run, with the role.
func TestDriveEventARoundNotRunOnADrive(t *testing.T) {
	w := newTerminalWorld(t, "shape", "none")
	o := w.options(t)
	o.MaxLanes = 1
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Kind == EventRoundNotRun && e.Role == RoleImplementer && e.Run != "" && e.Wait > 0 {
			// It names the round its role's start named, so the drive marks
			// that round, never one of no stage.
			if e.Stage != string(StageImplement) || e.Round != 1 || e.Issue == "" || e.Lane == "" {
				t.Fatalf("the round that did not run names its issue, lane, stage and round: %+v", e)
			}
			return
		}
	}
	t.Fatalf("no round that did not run: %+v", events)
}

// The drive's own preflight is started as an event and ended as one: a stage
// done where it exits 0, a quiet failed round where it fails, each naming the
// preflight's stage, run and lane as the start did.
func TestDriveEventAPreflightIsEndedOnADrive(t *testing.T) {
	for _, fails := range []bool{false, true} {
		w := newTerminalWorld(t)
		w.needsPreflight = !fails
		if fails {
			w.noReceipt = true
			w.preflight = errors.New("exit status 2")
		}
		o := oneLane(t, w)
		var events []DriveEvent
		o.Event = func(e DriveEvent) { events = append(events, e) }
		if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
			t.Fatal(err)
		}
		start, end := -1, -1
		for i, e := range events {
			if e.Stage != DriveStagePreflight {
				continue
			}
			switch {
			case e.Kind == EventStageStarted && start < 0:
				start = i
			case e.Kind == EventStageDone && !fails, e.Kind == EventRoundFailed && fails:
				if end < 0 {
					end = i
				}
			}
		}
		if start < 0 || end < start {
			t.Fatalf("fails %v: the preflight is started (%d) and ended after it (%d): %+v", fails, start, end, events)
		}
		if s, e := events[start], events[end]; e.Run == "" || e.Run != s.Run || e.Lane != s.Lane || e.Issue != s.Issue || e.Sentence == "" || !e.Quiet {
			t.Fatalf("fails %v: the preflight's end names what its start did:\nstart %+v\nend   %+v", fails, s, e)
		}
	}
}

// failedRoundRun is a run whose lane's latest review round every validator
// has returned and the reviewer did not pass. Its validators take roles that
// record no model and cite no located findings, so the save and the read
// accept a round no review set handed out.
func failedRoundRun(t *testing.T) (root, runID, laneID, key string) {
	t.Helper()
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := mutate(repo.Root(), start.RunID, func(_ *os.Root, st *State) (bool, error) {
		l := &st.Lanes[len(st.Lanes)-1]
		l.Validation = []ValidationRound{{Round: 1, Validators: []ValidatorRun{
			{Role: "reviewer", Verdict: "needs-work"},
			{Role: "checker", Verdict: "ship", Pass: true},
		}}}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(repo.Root(), start.RunID)
	if err != nil || len(st.Lanes) == 0 || len(st.Lanes[len(st.Lanes)-1].Validation) != 1 {
		t.Fatalf("the failed round is on the run's record: %v %+v", err, st.Lanes)
	}
	return repo.Root(), start.RunID, st.Lanes[len(st.Lanes)-1].ID, st.Key
}

// A step the drive says reports its lane's failed round, whether or not an
// agent ran on it, once; and a lane handed back reports its failed round
// before the hand-back, so a round recorded on a step the drive did not say
// is not lost when no later step is said. A drive that ends before either
// leaves it to the run's record.
func TestDriveEventAFailedRoundIsSaidAtTheStepOrTheHandBack(t *testing.T) {
	root, runID, laneID, key := failedRoundRun(t)
	d := newEventDrive(t, root, true)
	d.tm.sayStep(runID, StepResult{RunID: runID, Lane: laneID, PerformedStage: StageImplement})
	d.tm.sayStep(runID, StepResult{RunID: runID, Lane: laneID, Route: &runner.RouteRecord{Asked: "host", Ran: "host"}})
	if e := d.one(t, EventRoundFailed); e.Run != runID || e.Lane != laneID || e.Round != 1 || e.Role != "reviewer" || !e.Quiet {
		t.Fatalf("the step's failed round: %+v", e)
	}
	d = newEventDrive(t, root, true)
	d.tm.sayMove(DrainResult{
		Routed: []DrainRoute{{Issue: key, From: "validate", Kind: "user-moment", Route: RouteHome, Home: "the product thinker", Wrote: "nothing"}},
		Lanes:  []DrainLane{{Issue: key, RunID: runID}},
	})
	var kinds []string
	for _, e := range d.events {
		kinds = append(kinds, e.Kind)
	}
	if i, j := slices.Index(kinds, EventRoundFailed), slices.Index(kinds, EventHandedBack); i < 0 || j < 0 || i > j {
		t.Fatalf("the failed round is said before its lane's hand-back: %v", kinds)
	}
}

// With Event nil, a wait whose step names no Next for a host session says
// the line it said before step 4, the Next after the cause. A step's Next is
// written for whoever calls the step, so any Next with words in it is a host
// session's by its type (stepNext); the one that is not is blank, here not
// empty, so the test tells the Next kept on the line from one dropped.
func TestDriveEventAStepNextForNoHostSessionKeepsItsLine(t *testing.T) {
	const next = " \t "
	want := newEventDrive(t, stateRoot(t, 60, 3), false)
	want.tm.failed(context.Background(), false, evRun+" did not move: "+next)
	got := newEventDrive(t, stateRoot(t, 60, 3), false)
	got.tm.failed(context.Background(), false, got.tm.stepNext(evRun, StepResult{Lane: "lane-1", Next: next}, evRun+" did not move"))
	if !slices.Equal(got.lines, want.lines) || len(got.lines) == 0 {
		t.Fatalf("the line Say gets: %q, want %q", got.lines, want.lines)
	}
}

// An activity the runner gave no time is stamped by the drive's clock.
func TestDriveEventAnActivityWithNoTimeTakesTheDrivesClock(t *testing.T) {
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.activity(evRun, "lane-1", RoleImplementer, runner.Activity{Kind: runner.ActivityKinds[0]})
	if e := d.one(t, EventActivity); !e.At.Equal(d.clk.t) {
		t.Fatalf("the activity's time %v, want the drive's clock %v", e.At, d.clk.t)
	}
}

// A kept stop, a hand-back, a set-aside and an issue passed over whose words
// name a host session's command keep them as a Host detail: neither the
// sentence nor the cause names one, on Event and on Say alike.
func TestDriveEventHostWordsStayOutOfEveryActingLine(t *testing.T) {
	remedy := driveStopRemedy(evRun)
	reason := "the lane's receipt is held; hand it back with `abcd implement receipt r.json`"
	say := func(d *eventDrive) {
		d.tm.stoppedBy(refuse("state", "", "", "a drive stopped on "+evRun, remedy))
		d.tm.sayMove(DrainResult{Routed: []DrainRoute{{Issue: evHanded, From: "validate", Kind: "user-moment", Route: RouteHome,
			Home: "a person, after `abcd implement step --run " + evRun + " --discard lane-1`", Wrote: "nothing"}}})
		d.tm.setLaneAside(SetAsideLane{Issue: evIssue, Run: evRun, Reason: reason, Since: driveAt(0), At: driveAt(60)}, false)
		d.tm.notePassedOver(Excluded{ID: evPassed, Check: CheckNeedsPerson, Reason: reason})
	}
	plain := newEventDrive(t, stateRoot(t, 60, 3), false)
	say(plain)
	if len(plain.lines) < 4 {
		t.Fatalf("each line is said: %q", plain.lines)
	}
	for _, l := range plain.lines {
		if hostCommand(l) {
			t.Fatalf("a line names a host session's command: %q", l)
		}
	}
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	say(d)
	for _, kind := range []string{EventStopping, EventHandedBack, EventSetAside, EventPassedOver} {
		e := d.one(t, kind)
		if !e.Host || !hostCommand(e.Detail) || hostCommand(e.Sentence) || hostCommand(e.Cause) {
			t.Fatalf("the %s keeps the host session's words as its detail: %+v", kind, e)
		}
	}
	if e := d.one(t, EventStopping); e.Cause != "a drive stopped on "+evRun || e.Detail != remedy || !e.Acts ||
		e.Sentence != "stopping: refused at state: a drive stopped on "+evRun {
		t.Fatalf("the kept stop's cause is its reason, its detail its remedy, and its line the refusal without the remedy: %+v", e)
	}
}

// A host session's command split by a tab or a doubled space is still one, so
// it stays out of the line; a hand-back whose kind and source are not words of
// the loop's kinds is said without them.
func TestDriveEventHostWordsAreReadAsTheLineShowsThem(t *testing.T) {
	for _, reason := range []string{"hand the receipt back with `abcd implement\treceipt r.json`", "run `abcd  implement   step` again"} {
		for _, typed := range []bool{true, false} {
			d := newEventDrive(t, stateRoot(t, 60, 3), typed)
			d.tm.notePassedOver(Excluded{ID: evPassed, Check: CheckNeedsPerson, Reason: reason})
			if !typed {
				if len(d.lines) != 1 || strings.Contains(d.lines[0], "implement") {
					t.Fatalf("the line Say gets for %q: %q", reason, d.lines)
				}
				continue
			}
			if e := d.one(t, EventPassedOver); !e.Host || strings.Contains(e.Sentence, "implement") || strings.Contains(e.Cause, "implement") {
				t.Fatalf("the issue passed over for %q: %+v", reason, e)
			}
		}
	}
	d := newEventDrive(t, stateRoot(t, 60, 3), true)
	d.tm.sayMove(DrainResult{Routed: []DrainRoute{{Issue: evHanded, From: "run `abcd implement receipt r.json`", Kind: "abcd implement step",
		Route: RouteHome, Home: "the product thinker", Wrote: "nothing"}}})
	if e := d.one(t, EventHandedBack); hostCommand(e.Sentence) || hostCommand(e.Cause) || !e.Host {
		t.Fatalf("a hand-back whose kind and source name a host command: %+v", e)
	}
}

// A drive with Event set that waits on the drain's lock as it starts hands
// the wait as an event and Say nothing.
func TestDriveEventTheStartsLockWaitIsAnEvent(t *testing.T) {
	w := newTerminalWorld(t)
	root := w.repo.Root()
	shortLockTimeout(t)
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	o := w.bounded(t, 6*time.Hour)
	o.Drain.Skip, o.Drain.SkipReason = []string{eligibleIssue, secondIssue, thirdIssue}, "not this drive"
	stopAtEmptyLook(&o, make(chan struct{}))
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	held, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- fsutil.WithFileLock(filepath.Join(root, filepath.FromSlash(drainLockRel)), time.Second, func() error {
			close(held)
			time.Sleep(10 * lockTimeout)
			return nil
		})
	}()
	<-held
	_, err := RunTerminal(context.Background(), root, o)
	if lerr := <-done; lerr != nil {
		t.Fatal(lerr)
	}
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.said(), startDrainLockWaitLine) {
		t.Fatalf("Say got the lock's wait: %q", w.lines)
	}
	if !slices.ContainsFunc(events, func(e DriveEvent) bool {
		return e.Kind == EventNote && e.Sentence == startDrainLockWaitLine && !e.At.IsZero()
	}) {
		t.Fatalf("no event says the lock's wait: %+v", events)
	}
}

// TestEveryAskAHandBackGivesIsADriveAsk: what a reader of the yours list holds
// an ask to (DriveAsk) is every ask the loop gives, so no ask the drive writes is
// ever left out on read, and words that are none of them are refused.
func TestEveryAskAHandBackGivesIsADriveAsk(t *testing.T) {
	for _, route := range []string{RoutePromoted, RouteDecisionRecord, RouteRule, RouteHome, "", "anything else"} {
		ask, _ := handBackAsk(DrainRoute{Issue: "iss-2611201130458812", Route: route})
		if !DriveAsk(ask) {
			t.Errorf("the hand-back ask %q (route %q) is not a drive ask", ask, route)
		}
	}
	for _, ask := range []string{askUnjudged, askPassedOver} {
		if !DriveAsk(ask) {
			t.Errorf("the ask %q is not a drive ask", ask)
		}
	}
	for _, ask := range []string{"", "a person's look ", "A person's look", "run the fix script"} {
		if DriveAsk(ask) {
			t.Errorf("%q reads as a drive ask", ask)
		}
	}
}

// TestAnAskAnEarlierDriveWroteIsStillADriveAsk: a drive keeps what it asked a
// person, and a later one reads it, so a stuck preflight's ask is held to in
// the words up to v0.19.2 and in the words written now.
func TestAnAskAnEarlierDriveWroteIsStillADriveAsk(t *testing.T) {
	for _, ask := range []string{"its preflight kept failing: " + laneActs, "it kept being stopped at its preflight: " + laneActs} {
		if !DriveAsk(ask) {
			t.Errorf("%q does not read as a drive ask", ask)
		}
	}
}
