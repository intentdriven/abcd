package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// The stop after the lane in hand (spc-2611251808081374 step 2; itd-2611150636498012
// criterion 3): asked while a lane is in hand, that lane runs to its end, no lane opens
// after it, and the drive ends TerminalAfterLane with the drain left open; the ask is on
// the lane's record, in the drive's state and in one event, and can be withdrawn until
// the drive has ended.

// afterLaneDrive is a terminal world whose drive is handed an AfterLane, whose lane
// stages call onStage with how often each has started, and which counts each boundary
// and keeps every state and event the drive hands on.
type afterLaneDrive struct {
	*terminalWorld
	ask        *AfterLane
	starts     map[Stage]int
	onStage    func(stage Stage, n int)
	boundaries int
	states     []DriveState
	events     []DriveEvent
}

func newAfterLaneDrive(t *testing.T, script ...string) (*afterLaneDrive, TerminalOptions) {
	t.Helper()
	d := &afterLaneDrive{terminalWorld: newTerminalWorld(t, script...), ask: NewAfterLane(), starts: map[Stage]int{}}
	d.wrapStages()
	o := d.options(t)
	d.attach(&o)
	return d, o
}

// wrapStages has each lane stage count its starts and call onStage.
func (d *afterLaneDrive) wrapStages() {
	for i := range d.stages {
		stage := d.stages[i]
		run := stage.Run
		stage.Run = func(c Context, l *Lane) (Outcome, error) {
			d.starts[stage.Name]++
			if d.onStage != nil {
				d.onStage(stage.Name, d.starts[stage.Name])
			}
			return run(c, l)
		}
		d.stages[i] = stage
	}
}

// attach hands o the drive's AfterLane and its stages, and has it count the
// boundaries and keep the states and events.
func (d *afterLaneDrive) attach(o *TerminalOptions) {
	o.Stages = d.stages
	o.AfterLane = d.ask
	o.AtBoundary = func(context.Context) bool {
		d.boundaries++
		return false
	}
	o.State = func(s DriveState) { d.states = append(d.states, s) }
	o.Event = func(e DriveEvent) {
		d.events = append(d.events, e)
		if !e.Quiet {
			d.lines = append(d.lines, e.Sentence)
		}
	}
}

// mustAsk asks the stop after the lane from source at at, failing unless it set it.
func (d *afterLaneDrive) mustAsk(t *testing.T, source AfterLaneSource, at time.Time) {
	t.Helper()
	if _, set, err := d.ask.Ask(source, at); err != nil || !set {
		t.Errorf("the ask from %s was not set: %v", source, err)
	}
}

// eventsOf are the events of kind the drive handed on.
func (d *afterLaneDrive) eventsOf(kind string) []DriveEvent {
	var out []DriveEvent
	for _, e := range d.events {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// stopLines are the lines for the stop after the lane on runID's record, in order.
func stopLines(t *testing.T, root, runID string) []Entry {
	t.Helper()
	run, err := ReadState(root, runID)
	if err != nil {
		t.Fatal(err)
	}
	var out []Entry
	for _, e := range run.Record {
		if e.Stage == StageStopAfterLane || e.Stage == StageStopAfterLaneWithdrawn {
			out = append(out, e)
		}
	}
	return out
}

// drainLanes are the lanes the checkout's drain has opened, and whether it is open.
func drainLanes(t *testing.T, root string) ([]DrainLane, bool) {
	t.Helper()
	st, live, err := readDrain(root)
	if err != nil {
		t.Fatal(err)
	}
	return st.Lanes, live
}

// An ask while the first lane is at its implement stage lets that lane run through its
// review, its preflight and its landing, opens no lane after it though two eligible
// issues remain, takes no new release, and ends TerminalAfterLane with the drain open.
// The lane's record holds one line naming the source and the time, a second ask changes
// nothing, one stopping event says so, and the state carries the ask from the move after
// it. Once the drive has ended an ask and a withdrawal are refused, and the next drive on
// the same world carries the drain on and opens the next lane.
func TestAnAskAtTheImplementStageLandsThatLaneAndOpensNoOther(t *testing.T) {
	d, o := newAfterLaneDrive(t)
	d.needsPreflight = true
	var askedAt time.Time
	d.onStage = func(stage Stage, n int) {
		if stage != StageImplement || n != 1 {
			return
		}
		askedAt = d.clock.now()
		d.mustAsk(t, AfterLaneKeys, askedAt)
		got, set, err := d.ask.Ask(AfterLaneInterrupt, askedAt.Add(time.Minute))
		if err != nil || set || got.Source != AfterLaneKeys || !got.At.Equal(askedAt) {
			t.Errorf("a second ask changed something: %+v, set %v, %v", got, set, err)
		}
	}

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if res.Ended != TerminalAfterLane {
		t.Fatalf("the drive ends after its lane, not %q\n%s", res.Ended, d.said())
	}
	if res.Run != "" || res.Resume != "" {
		t.Fatalf("nothing is left on a branch: %+v", res)
	}
	lanes, live := drainLanes(t, d.repo.Root())
	if len(lanes) != 1 || !live {
		t.Fatalf("one lane opened and the drain stays open: %+v, live %v\n%s", lanes, live, d.said())
	}
	if got := lanesDone(t, d.repo); len(got) != 1 || got[0] != lanes[0].Issue {
		t.Fatalf("the lane in hand ran to its landing: %v\n%s", got, d.said())
	}
	if d.starts[StageValidate] != 1 || len(d.preflights) != 1 {
		t.Fatalf("the lane ran its review and its preflight: %d reviews, preflights %v", d.starts[StageValidate], d.preflights)
	}
	if d.boundaries != 0 {
		t.Fatalf("a boundary was called %d times while the ask stood", d.boundaries)
	}
	lines := stopLines(t, d.repo.Root(), lanes[0].RunID)
	if len(lines) != 1 || lines[0].Stage != StageStopAfterLane || lines[0].Note != string(AfterLaneKeys) || !lines[0].At.Equal(askedAt) {
		t.Fatalf("the lane's record holds one line naming the keys and %v: %+v", askedAt, lines)
	}
	stopping := d.eventsOf(EventStopping)
	asked := 0
	for _, e := range stopping {
		if strings.Contains(e.Cause, "after the lane in hand, set at the keys") {
			asked++
		}
	}
	if asked != 1 {
		t.Fatalf("one stopping event says the ask, got %d of %+v", asked, stopping)
	}
	carried := slices.IndexFunc(d.states, func(s DriveState) bool {
		return s.StopAfter != nil && s.StopAfter.Source == AfterLaneKeys && s.StopAfter.At.Equal(askedAt)
	})
	if carried < 0 {
		t.Fatalf("no state carried the ask: %+v", d.states)
	}
	if line := DriveLine(d.states[carried], d.states[carried].Written); !strings.Contains(line, "stops after this lane, set at the keys "+askedAt.UTC().Format("15:04")) {
		t.Fatalf("the line does not name the ask: %q", line)
	}
	if last := d.states[len(d.states)-1]; last.State != DriveStopped || last.StopAfter != nil {
		t.Fatalf("the drive's last state is stopped and carries no ask: %+v", last)
	}
	if _, _, err := d.ask.Withdraw(AfterLaneKeys, d.clock.now()); !errors.Is(err, ErrAfterLaneEnded) {
		t.Fatalf("a withdrawal after the drive ended: %v", err)
	}
	if _, _, err := d.ask.Ask(AfterLaneKeys, d.clock.now()); !errors.Is(err, ErrAfterLaneEnded) {
		t.Fatalf("an ask after the drive ended: %v", err)
	}

	next := d.options(t)
	next.MaxLanes = 1
	res, err = RunTerminal(context.Background(), d.repo.Root(), next)
	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	after, _ := drainLanes(t, d.repo.Root())
	if res.Ended != TerminalCap || len(after) != 2 || after[0].RunID != lanes[0].RunID || len(lanesDone(t, d.repo)) != 2 {
		t.Fatalf("the next drive carries the drain on and opens the next lane: %q, %+v\n%s", res.Ended, after, d.said())
	}
}

// A withdrawal before the lane ends writes its line after the ask's, and the drive goes
// on: the boundary is called again and the next move opens a lane.
func TestAWithdrawalBeforeTheLaneEndsOpensLanesAgain(t *testing.T) {
	d, o := newAfterLaneDrive(t)
	o.MaxLanes = 2
	var askedAt, withdrawnAt time.Time
	d.onStage = func(stage Stage, n int) {
		switch {
		case stage == StageImplement && n == 1:
			askedAt = d.clock.now()
			d.mustAsk(t, AfterLaneKeys, askedAt)
		case stage == StageValidate && n == 1:
			withdrawnAt = d.clock.now().Add(time.Second)
			was, cleared, err := d.ask.Withdraw(AfterLaneKeys, withdrawnAt)
			if err != nil || !cleared || !was.At.Equal(askedAt) {
				t.Errorf("the withdrawal did not clear the ask: %+v, %v, %v", was, cleared, err)
			}
		}
	}

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if res.Ended != TerminalCap || len(lanesDone(t, d.repo)) != 2 {
		t.Fatalf("the drive goes on to its cap: %q, done %v\n%s", res.Ended, lanesDone(t, d.repo), d.said())
	}
	if d.boundaries == 0 {
		t.Fatalf("no boundary was called after the withdrawal\n%s", d.said())
	}
	lanes, _ := drainLanes(t, d.repo.Root())
	lines := stopLines(t, d.repo.Root(), lanes[0].RunID)
	if len(lines) != 2 || lines[0].Stage != StageStopAfterLane || !lines[0].At.Equal(askedAt) ||
		lines[1].Stage != StageStopAfterLaneWithdrawn || lines[1].Note != string(AfterLaneKeys) || !lines[1].At.Equal(withdrawnAt) {
		t.Fatalf("the first lane's record holds the ask and its withdrawal: %+v", lines)
	}
	if got := stopLines(t, d.repo.Root(), lanes[1].RunID); len(got) != 0 {
		t.Fatalf("the lane opened after the withdrawal carries a line: %+v", got)
	}
	withdrawn := slices.ContainsFunc(d.eventsOf(EventNote), func(e DriveEvent) bool { return strings.Contains(e.Sentence, "withdrawn at the keys") })
	if !withdrawn {
		t.Fatalf("no note says the withdrawal\n%s", d.said())
	}
}

// An ask with no lane in hand, made before the drive's first move, ends the drive on its
// next pass: no agent runs, no drain begins, no release is looked for.
func TestAnAskWithNoLaneInHandEndsTheDriveOnItsNextPass(t *testing.T) {
	d, o := newAfterLaneDrive(t)
	d.mustAsk(t, AfterLaneApp, d.clock.now())

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if res.Ended != TerminalAfterLane || d.launches(t) != 0 || d.boundaries != 0 {
		t.Fatalf("the drive ends on its next pass with nothing run: %q, %d launches, %d boundaries\n%s", res.Ended, d.launches(t), d.boundaries, d.said())
	}
	if _, err := os.Stat(filepath.Join(d.repo.Root(), filepath.FromSlash(DrainStateRel))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a drain was begun: %v", err)
	}
}

// An ask during the pace window's wait, with the lane before it landed, ends that wait at
// once: the drive waits no more of the pause and ends after its lane.
func TestAnAskDuringThePaceWindowsWaitEndsItAtOnce(t *testing.T) {
	d, o := newAfterLaneDrive(t)
	o.Options.Pace = strp("60/300")
	d.onStage = func(stage Stage, n int) {
		if stage == StageValidate && n == 1 {
			d.clock.t = d.clock.t.Add(61 * time.Minute)
		}
	}
	waits := -1
	d.onSleep = func(time.Duration) {
		if waits < 0 && d.starts[StageLand] > 0 {
			waits = len(d.sleeps)
			d.mustAsk(t, AfterLaneKeys, d.clock.now())
		}
	}

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if !slices.ContainsFunc(d.states, func(s DriveState) bool { return s.State == DriveWaiting && s.On == driveOnPace }) {
		t.Fatalf("premise: the drive waited on the pace window: %+v\n%s", d.states, d.said())
	}
	if waits < 0 || len(d.sleeps) != waits {
		t.Fatalf("the pace window's wait went on after the ask: asked at wait %d of %v\n%s", waits, d.sleeps, d.said())
	}
	if res.Ended != TerminalAfterLane || len(lanesDone(t, d.repo)) != 1 {
		t.Fatalf("the drive ends after its one lane: %q, done %v\n%s", res.Ended, lanesDone(t, d.repo), d.said())
	}
}

// An ask during a rate limit's wait, the lane in hand's own, keeps that wait to the reset,
// then lands the lane and ends the drive after it.
func TestAnAskDuringARateLimitKeepsWaitingAndLandsTheLane(t *testing.T) {
	w := newTerminalWorld(t, "shape", "limited")
	w.realWorktree()
	d := &afterLaneDrive{terminalWorld: w, ask: NewAfterLane(), starts: map[Stage]int{}}
	d.wrapStages()
	o := w.bounded(t, 30*24*time.Hour)
	o.MaxLanes = 3
	d.attach(&o)
	reset := w.resetIn(t, terminalReleaseAfter-time.Minute)
	asked := false
	w.onSleep = func(time.Duration) {
		if !asked {
			asked = true
			d.mustAsk(t, AfterLaneKeys, w.clock.now())
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if !asked || w.clock.t.Before(reset) {
		t.Fatalf("the limit's wait was not kept to its reset at %v: the clock reads %v\n%s", reset, w.clock.t, w.said())
	}
	if res.Ended != TerminalAfterLane || w.launches(t) != 3 || len(lanesDone(t, w.repo)) != 1 {
		t.Fatalf("the lane lands after the reset and the drive ends after it: %q, %d launches, done %v\n%s", res.Ended, w.launches(t), lanesDone(t, w.repo), w.said())
	}
}

// An ask during, or just before, the wait of a judge's rate limit, with no lane in
// hand, ends the drive after its lane: no lane follows the wait, so no probe asks
// whether the limit still holds and no agent starts.
func TestAnAskDuringAJudgesRateLimitWaitEndsTheDrive(t *testing.T) {
	// probeCap ends a drive that goes on probing, so the test fails rather than hangs.
	const probeCap = 8
	for _, tc := range []struct {
		name          string
		named, before bool
	}{
		{name: "asked during the wait for a named reset", named: true},
		{name: "asked before the wait for a named reset", named: true, before: true},
		{name: "asked during a wait that names no reset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newTerminalWorld(t, "limited")
			d := &afterLaneDrive{terminalWorld: w, ask: NewAfterLane(), starts: map[Stage]int{}}
			d.wrapStages()
			if tc.named {
				w.resetIn(t, 24*time.Hour)
			}
			o := w.bounded(t, 30*24*time.Hour)
			d.attach(&o)
			probes := 0
			o.Probe = func(context.Context, string, string) (bool, *runner.Failure) {
				probes++
				return probes >= probeCap, limitedNoReset()
			}
			asked := false
			ask := func() {
				if !asked && w.launches(t) == 1 {
					asked = true
					d.mustAsk(t, AfterLaneKeys, w.clock.now())
				}
			}
			if tc.before {
				o.Moved = ask
			} else {
				w.onSleep = func(time.Duration) { ask() }
			}

			res, err := RunTerminal(context.Background(), w.repo.Root(), o)

			if err != nil {
				t.Fatalf("%v\n%s", err, w.said())
			}
			if !asked {
				t.Fatalf("premise: the stop after the lane was never asked\n%s", w.said())
			}
			if res.Ended != TerminalAfterLane || probes > 1 || w.launches(t) != 1 {
				t.Fatalf("the drive ends at once with nothing more started: ended %q, %d probes, %d launches, waits %v\n%s",
					res.Ended, probes, w.launches(t), w.sleeps, w.said())
			}
		})
	}
}

// A lane the drive passed over gets no line and does not hold the drive: asked as the
// only lane is left at a version the drive may not save, the drive ends after its lane
// rather than open another, and the lane's files are as they were left.
func TestALanePassedOverGetsNoLineAndDoesNotHoldTheDrive(t *testing.T) {
	w, o := newPassedOverWorld(t, 0)
	a := NewAfterLane()
	o.AfterLane = a
	moved := o.Moved
	o.Moved = func() {
		moved()
		if w.runID != "" {
			if _, ok := a.Asked(); !ok {
				if _, _, err := a.Ask(AfterLaneKeys, w.clock.now()); err != nil {
					t.Error(err)
				}
			}
		}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(w.lines, "\n"))
	}
	if res.Ended != TerminalAfterLane {
		t.Fatalf("the lane passed over does not hold the drive: ended %q\n%s", res.Ended, strings.Join(w.lines, "\n"))
	}
	w.wantUntouched(t)
	if got := w.launches(t); got != 1 {
		t.Fatalf("only the lane's judge ran, got %d launches", got)
	}
	if !drainLive(t, w.repo.Root()) {
		t.Fatal("the drain stopped")
	}
}

// A stop closed after the ask ends the drive as a stop does today.
func TestAStopAfterTheAskEndsTheDriveStopped(t *testing.T) {
	d, o := newAfterLaneDrive(t)
	d.onStage = func(stage Stage, n int) {
		switch {
		case stage == StageImplement && n == 1:
			d.mustAsk(t, AfterLaneKeys, d.clock.now())
		case stage == StageValidate && n == 1:
			close(d.stop)
		}
	}

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if res.Ended != TerminalStopped {
		t.Fatalf("a stop wins over the ask: ended %q\n%s", res.Ended, d.said())
	}
}

// --until passing before the lane in hand ends ends the drive as it does today.
func TestUntilPassingFirstEndsTheDriveAsToday(t *testing.T) {
	d := &afterLaneDrive{terminalWorld: newTerminalWorld(t), ask: NewAfterLane(), starts: map[Stage]int{}}
	d.wrapStages()
	o := d.bounded(t, 2*time.Hour)
	o.MaxLanes = 3
	d.attach(&o)
	d.onStage = func(stage Stage, n int) {
		switch {
		case stage == StageImplement && n == 1:
			d.mustAsk(t, AfterLaneKeys, d.clock.now())
		case stage == StageValidate && n == 1:
			d.clock.t = o.Until.Add(time.Minute)
		}
	}

	res, err := RunTerminal(context.Background(), d.repo.Root(), o)

	if err != nil {
		t.Fatalf("%v\n%s", err, d.said())
	}
	if res.Ended != TerminalUntil {
		t.Fatalf("--until wins over the ask: ended %q\n%s", res.Ended, d.said())
	}
}

// The drive's own wait, one that only precedes a lane that will never open, ends at once
// when the stop after the lane is asked, on the real clock.
func TestAnAskEndsTheDrivesOwnWaitAtOnce(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	a := NewAfterLane()
	tm := newTerminal(t.TempDir(), TerminalOptions{AfterLane: a, Stop: make(chan struct{})})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(100 * time.Millisecond)
		if _, _, err := a.Ask(AfterLaneApp, time.Now()); err != nil {
			t.Error(err)
		}
	}()
	// The wait the ask must cut short is long, and the call is judged by a
	// share of it (testtiming.CutShort), never by a constant a slow runner
	// can outlast.
	const wait = 10 * time.Minute
	start := time.Now()
	tm.sleep(ctx, wait, "the drain's window has elapsed")
	took := time.Since(start)
	if ctx.Err() != nil {
		t.Fatalf("the wait's context ended (%v)", ctx.Err())
	}
	if err := testtiming.CutShort.Check("the wait after the ask", took, wait); err != nil {
		t.Fatal(err)
	}
}

// An ask names one of the closed list of sources and a time; anything else is refused
// and changes nothing.
func TestAnAskOrWithdrawalOutsideTheListIsRefused(t *testing.T) {
	a := NewAfterLane()
	at := driveAt(17)
	for _, s := range []AfterLaneSource{"", "mouse", "Keys", "keys "} {
		if _, _, err := a.Ask(s, at); !errors.Is(err, ErrAfterLaneSource) {
			t.Errorf("an ask from %q: %v", s, err)
		}
		if _, _, err := a.Withdraw(s, at); !errors.Is(err, ErrAfterLaneSource) {
			t.Errorf("a withdrawal from %q: %v", s, err)
		}
	}
	if _, _, err := a.Ask(AfterLaneKeys, time.Time{}); err == nil {
		t.Error("an ask with no time was taken")
	}
	if _, ok := a.Asked(); ok {
		t.Fatal("a refused ask set the stop")
	}
	for _, s := range AfterLaneSources {
		got, set, err := a.Ask(s, at)
		if err != nil || !set || got.Source != s || !got.At.Equal(at) {
			t.Fatalf("an ask from %s: %+v, %v, %v", s, got, set, err)
		}
		again, set, err := a.Ask(AfterLaneKeys, at.Add(time.Minute))
		if err != nil || set || again != got {
			t.Fatalf("a second ask changed the first: %+v, %v, %v", again, set, err)
		}
		if was, cleared, err := a.Withdraw(s, at.Add(time.Minute)); err != nil || !cleared || was != got {
			t.Fatalf("the withdrawal from %s: %+v, %v, %v", s, was, cleared, err)
		}
		if _, cleared, err := a.Withdraw(s, at.Add(2*time.Minute)); err != nil || cleared {
			t.Fatalf("a withdrawal with nothing set cleared something: %v, %v", cleared, err)
		}
	}
}
