package loop

// afterlane.go is the ask to stop a drive after the lane in hand
// (spc-2611251808081374 step 2; itd-2611150636498012 criterion 3). It holds
// one ask: where it came from and when. The drive's surface sets it at the
// keys, on an interrupt or from a headless app, and may withdraw it until the
// drive has ended; the loop reads it (TerminalOptions.AfterLane).
//
// While it is set the drive opens no lane, asks no new judgement, takes up no
// earlier run and tries no lane set aside again (DrainOptions.NoNewLanes); the
// lane in hand runs to its end with its waits kept, a wait that only precedes a
// lane that will now never open ends at once, no new release is taken
// (AtBoundary is not called), and the drive ends TerminalAfterLane once it
// drives no lane. The ask lives in the drive's memory, in a line on each lane
// in progress (StageStopAfterLane, StageStopAfterLaneWithdrawn) and in the
// drive's state value (DriveState.StopAfter); the drain's own state is not
// changed, so the next drive carries the drain on.
//
// Ask and Withdraw only change the value and wake the drive: they call
// nothing back, so a surface may call them while it holds its own locks. The
// loop writes the lines, the state and the events from its own goroutines.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"time"
)

// AfterLaneSource is where an ask to stop after the lane in hand came from:
// one of AfterLaneSources.
type AfterLaneSource string

// The closed list of sources.
const (
	// AfterLaneKeys: the person answered the stop question at the drive's
	// keys.
	AfterLaneKeys AfterLaneSource = "keys"
	// AfterLaneInterrupt: an interrupt where the drive reads no key.
	AfterLaneInterrupt AfterLaneSource = "interrupt"
	// AfterLaneApp: the program that started the drive headless.
	AfterLaneApp AfterLaneSource = "app"
)

// AfterLaneSources is every source an ask or a withdrawal may name.
var AfterLaneSources = []AfterLaneSource{AfterLaneKeys, AfterLaneInterrupt, AfterLaneApp}

// The run record's stages for an ask and its withdrawal: one line on each lane
// in progress, its note the source and its time the ask's or the withdrawal's.
const (
	StageStopAfterLane          = "stop-after-lane"
	StageStopAfterLaneWithdrawn = "stop-after-lane-withdrawn"
)

// ErrAfterLaneSource is an ask or a withdrawal naming a source outside
// AfterLaneSources; nothing changed.
var ErrAfterLaneSource = errors.New("the source is none of keys, interrupt or app")

// ErrAfterLaneEnded is an ask or a withdrawal after the drive has ended, or
// once it has settled on ending after its lane; nothing changed.
var ErrAfterLaneEnded = errors.New("the drive has ended, so there is no lane in hand to stop after")

// AfterLaneAsk is one ask: its source and when it was made.
type AfterLaneAsk struct {
	Source AfterLaneSource `json:"source"`
	At     time.Time       `json:"at"`
}

// afterLaneChange is one change the ask went through, for the loop to record
// and announce: an ask, or the withdrawal of Ask by Source at At.
type afterLaneChange struct {
	withdrawn bool
	// ask is the ask made, or the one withdrawn.
	ask AfterLaneAsk
	// by and at are the withdrawal's source and time.
	by AfterLaneSource
	at time.Time
}

// AfterLane holds the ask to stop after the lane in hand. Its zero value holds
// none and is ready to use; one value serves one drive.
type AfterLane struct {
	mu    sync.Mutex
	ask   *AfterLaneAsk
	ended bool
	// log is every change, in order; recorded and announced are how far the
	// loop has written lines for it and handed its events on.
	log                 []afterLaneChange
	recorded, announced int
	// wake is closed, and replaced, at each change.
	wake chan struct{}
}

// NewAfterLane is an AfterLane holding no ask.
func NewAfterLane() *AfterLane { return &AfterLane{} }

// knownSource reports whether s is one of AfterLaneSources.
func knownSource(s AfterLaneSource) bool { return slices.Contains(AfterLaneSources, s) }

// check refuses a source outside the list, a time not given, and a drive that
// has ended. The caller holds mu.
func (a *AfterLane) check(source AfterLaneSource, at time.Time) error {
	switch {
	case !knownSource(source):
		return fmt.Errorf("%w: %q", ErrAfterLaneSource, string(source))
	case at.IsZero():
		return errors.New("an ask to stop after the lane in hand, or its withdrawal, names when it was made, and this one names no time")
	case a.ended:
		return ErrAfterLaneEnded
	}
	return nil
}

// Ask sets the ask: the drive stops after the lane in hand. It returns the ask
// in force and whether this call set it: a second ask changes nothing and
// returns the first with false. A source outside AfterLaneSources is refused
// (ErrAfterLaneSource), as is an ask with no time or once the drive has ended
// (ErrAfterLaneEnded).
func (a *AfterLane) Ask(source AfterLaneSource, at time.Time) (AfterLaneAsk, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.check(source, at); err != nil {
		return AfterLaneAsk{}, false, err
	}
	if a.ask != nil {
		return *a.ask, false, nil
	}
	ask := AfterLaneAsk{Source: source, At: at}
	a.ask = &ask
	a.changedLocked(afterLaneChange{ask: ask})
	return ask, true, nil
}

// Withdraw clears the ask, so the drive opens lanes again. It returns the ask
// withdrawn and true, or nothing and false where none was set. It is refused
// as Ask is: a source outside the list, no time, or once the drive has ended,
// which includes the moment it settles on ending after its lane.
func (a *AfterLane) Withdraw(source AfterLaneSource, at time.Time) (AfterLaneAsk, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.check(source, at); err != nil {
		return AfterLaneAsk{}, false, err
	}
	if a.ask == nil {
		return AfterLaneAsk{}, false, nil
	}
	was := *a.ask
	a.ask = nil
	a.changedLocked(afterLaneChange{withdrawn: true, ask: was, by: source, at: at})
	return was, true, nil
}

// Asked is the ask in force, and whether there is one.
func (a *AfterLane) Asked() (AfterLaneAsk, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ask == nil {
		return AfterLaneAsk{}, false
	}
	return *a.ask, true
}

// Ended reports whether the drive has ended, or has settled on ending after
// its lane: from then on Ask and Withdraw are refused.
func (a *AfterLane) Ended() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ended
}

// changedLocked logs c and wakes whoever waits on a change. The caller holds
// mu.
func (a *AfterLane) changedLocked(c afterLaneChange) {
	a.log = append(a.log, c)
	if a.wake != nil {
		close(a.wake)
	}
	a.wake = make(chan struct{})
}

// changed is closed at the next change after this call.
func (a *AfterLane) changed() <-chan struct{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.wake == nil {
		a.wake = make(chan struct{})
	}
	return a.wake
}

// settle is the drive settling on ending after its lane: where the ask is
// still set it ends the value, so a withdrawal from here on is refused, and
// reports true with the ask; where it was withdrawn first it changes nothing
// and reports false, and the drive goes on.
func (a *AfterLane) settle() (AfterLaneAsk, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ask == nil || a.ended {
		return AfterLaneAsk{}, false
	}
	a.ended = true
	return *a.ask, true
}

// end ends the value as the drive ends, whatever ended it.
func (a *AfterLane) end() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ended = true
}

// unrecorded are the changes the loop has not written lines for, and marks
// them written.
func (a *AfterLane) unrecorded() []afterLaneChange {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := slices.Clone(a.log[a.recorded:])
	a.recorded = len(a.log)
	return out
}

// unannounced are the changes the loop has not handed events on for, and
// marks them handed on.
func (a *AfterLane) unannounced() []afterLaneChange {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := slices.Clone(a.log[a.announced:])
	a.announced = len(a.log)
	return out
}

// afterLaneWords is how a line names where an ask came from: "set at the
// keys", "set by an interrupt", "set by the app".
func afterLaneWords(s AfterLaneSource) string {
	switch s {
	case AfterLaneKeys:
		return "set at the keys"
	case AfterLaneInterrupt:
		return "set by an interrupt"
	case AfterLaneApp:
		return "set by the app"
	}
	return "set by " + driveText(string(s))
}

// withdrawnWords is how a line names where a withdrawal came from.
func withdrawnWords(s AfterLaneSource) string {
	switch s {
	case AfterLaneKeys:
		return "withdrawn at the keys"
	case AfterLaneInterrupt:
		return "withdrawn by an interrupt"
	case AfterLaneApp:
		return "withdrawn by the app"
	}
	return "withdrawn by " + driveText(string(s))
}

// The loop's side of the ask: what the drive reads, writes and hands on.

// afterWatch is the goroutine that hands each change's event on as it comes
// (watchAfterLane): stop ends it, and done is closed once it has.
type afterWatch struct {
	stop, done chan struct{}
}

// afterAsked is the ask in force, where the drive was handed an AfterLane.
func (t *terminal) afterAsked() (AfterLaneAsk, bool) {
	if t.o.AfterLane == nil {
		return AfterLaneAsk{}, false
	}
	return t.o.AfterLane.Asked()
}

// asking reports whether the stop after the lane in hand is asked.
func (t *terminal) asking() bool {
	_, ok := t.afterAsked()
	return ok
}

// waitCut reports whether the wait about to begin only precedes a lane that
// will never open while the ask is set: the drive drives no lane
// (driveLane) and the last move or lane left none in progress, so an ask ends
// it at once. A wait of the lane in hand, a rate limit's among them, is kept.
func (t *terminal) waitCut() bool {
	return t.o.AfterLane != nil && !t.driving && !t.laneHeld
}

// cutOnAsk is ctx for the drive's own sleep, ended by the ask where the sleep
// in progress is one the ask cuts (sleepCut): a withdrawal does not end it.
// The cancel it returns must be called once the sleep is over, which ends the
// goroutine that watches.
func (t *terminal) cutOnAsk(ctx context.Context) (context.Context, context.CancelFunc) {
	a := t.o.AfterLane
	if a == nil || !t.sleepCut {
		return ctx, func() {}
	}
	c, cancel := context.WithCancel(ctx)
	go func() {
		if g := t.o.Guard; g != nil {
			defer g()
		}
		for {
			wake := a.changed()
			if _, ok := a.Asked(); ok {
				cancel()
				return
			}
			select {
			case <-wake:
			case <-c.Done():
				return
			}
		}
	}()
	return c, cancel
}

// watchAfterLane starts the goroutine that hands on, as each comes, a change
// to the ask: a stopping event for an ask, a note for its withdrawal. The
// drive's end stops it (endAfterLane). The lines on the lanes and the state
// value are the loop's to write (noteAfterLane), since they read what the
// loop keeps.
func (t *terminal) watchAfterLane() {
	a := t.o.AfterLane
	if a == nil || t.after.stop != nil {
		return
	}
	t.after = afterWatch{stop: make(chan struct{}), done: make(chan struct{})}
	stop, done := t.after.stop, t.after.done
	go func() {
		if g := t.o.Guard; g != nil {
			defer g()
		}
		defer close(done)
		for {
			wake := a.changed()
			t.announceAfterLane()
			select {
			case <-wake:
			case <-stop:
				return
			}
		}
	}()
}

// announceAfterLane hands on the event of each change not yet handed on, at
// the change's own time, so it reads no clock: an ask is a stopping event and
// a withdrawal a note.
func (t *terminal) announceAfterLane() {
	a := t.o.AfterLane
	if a == nil {
		return
	}
	for _, c := range a.unannounced() {
		if c.withdrawn {
			t.emit(DriveEvent{At: c.at, Kind: EventNote, Cause: "the stop after the lane in hand is " + withdrawnWords(c.by),
				Sentence: fmt.Sprintf("the stop after the lane in hand is %s at %s, so the drive opens lanes again", withdrawnWords(c.by), stamp(c.at))})
			continue
		}
		cause := "the drive stops after the lane in hand, " + afterLaneWords(c.ask.Source)
		t.emit(DriveEvent{At: c.ask.At, Kind: EventStopping, Cause: cause,
			Sentence: fmt.Sprintf("stopping after the lane in hand: %s at %s; that lane runs to its end and no other opens", afterLaneWords(c.ask.Source), stamp(c.ask.At))})
	}
}

// noteAfterLane writes each change not yet written as a line on every lane in
// progress the drive holds (recordAfterLane), rewrites the drive's state with
// the ask as it now stands, and gives the moves after it the rule that no
// lane opens while the ask is set (DrainOptions.NoNewLanes).
func (t *terminal) noteAfterLane() {
	a := t.o.AfterLane
	if a == nil {
		return
	}
	if changes := a.unrecorded(); len(changes) > 0 {
		t.recordAfterLane(changes)
		t.restampState()
	}
	t.o.Drain.NoNewLanes = t.asking()
}

// recordAfterLane appends one line for each of changes to the record of every
// lane in progress the drive holds (heldInProgress) whose run is still in
// progress, through saveRecord: stage
// StageStopAfterLane with the source as its note and the ask's time, or
// StageStopAfterLaneWithdrawn with the withdrawal's. A lane the drive passed
// over gets none. The run's date is left as it was, so a line is no movement
// of the lane. A line that cannot be written is said, and the drive goes on.
func (t *terminal) recordAfterLane(changes []afterLaneChange) {
	st, _, err := readDrain(t.repoRoot)
	if err != nil {
		t.say("the stop after the lane in hand was not written on the lanes in progress, since the drain's state could not be read: %s", err.Error())
		return
	}
	for _, id := range t.heldInProgress(st) {
		err := saveRecord(t.repoRoot, id, func(_ *os.Root, run *State) (bool, error) {
			// A lane that has landed or been handed back since the drain last
			// read it is no longer in progress (the move routes it next).
			if outcome, _, _ := laneOutcome(*run); outcome != DrainLaneInProgress {
				return false, nil
			}
			for _, c := range changes {
				e := Entry{At: c.ask.At, Stage: StageStopAfterLane, Note: string(c.ask.Source)}
				if c.withdrawn {
					e = Entry{At: c.at, Stage: StageStopAfterLaneWithdrawn, Note: string(c.by)}
				}
				run.Record = append(run.Record, e)
			}
			return true, nil
		})
		if err != nil {
			t.say("%s: the stop after the lane in hand was not written on its record: %s", id, err.Error())
		}
	}
}

// restampState writes the state last written again with the ask as it now
// stands (storeState), due again when that value said, so a rewrite for the
// ask moves no reader's view of when the drive writes next. Nothing written
// yet is nothing to write again.
func (t *terminal) restampState() {
	t.stateMu.Lock()
	defer t.stateMu.Unlock()
	if t.state.State == "" {
		return
	}
	now := t.now()
	t.storeState(now, max(t.stateNext.Sub(now)-driveStateMargin, 0))
}

// endsAfterLane is the drive settling on ending after its lane, with no lane
// in hand: where the ask still stands it is ended, so a withdrawal from here
// on is refused, the drive says why it stops, and it reports true. An ask
// withdrawn first reports false, and the drive goes on.
func (t *terminal) endsAfterLane() bool {
	a := t.o.AfterLane
	if a == nil {
		return false
	}
	ask, ok := a.settle()
	if !ok {
		return false
	}
	cause := fmt.Sprintf("no lane is left in hand, and the stop after the lane was %s at %s", afterLaneWords(ask.Source), stamp(ask.At))
	t.emit(DriveEvent{Kind: EventStopping, Cause: cause, Sentence: "stopping: " + cause})
	return true
}

// endAfterLane ends the ask with the drive, whatever ended it: Ask and
// Withdraw are refused from here on, the watch is stopped, and each change it
// had not handed on is, and each not yet written is written.
func (t *terminal) endAfterLane() {
	a := t.o.AfterLane
	if a == nil {
		return
	}
	a.end()
	if t.after.stop != nil {
		close(t.after.stop)
		<-t.after.done
		t.after = afterWatch{}
	}
	t.announceAfterLane()
	if changes := a.unrecorded(); len(changes) > 0 {
		t.recordAfterLane(changes)
	}
}
