package cli

// drain_drive_stop.go is the one way a stop is applied to a drive
// (spc-2611251808081374 step 3, "The interrupt, and the one way a stop is
// applied"; itd-2611150636498012 criteria 4 and 5). applyDriveStop sets the
// stop after the lane in hand, withdraws it, or makes the stop now; the keys,
// the signal handling and the headless channel each call it, so a stop has the
// same effect and the same record whichever of them made it:
//
//	after       loop.AfterLane.Ask: the loop writes a stop-after-lane line on each lane in progress
//	keep-going  loop.AfterLane.Withdraw: the loop writes a stop-after-lane-withdrawn line
//	now         `stop` is closed: the loop halts each lane in progress and writes the halt's record
//
// How the drive's process exits follows from what stopped it
// (dcn-2612022147133051): 0 for a stop chosen at the keys or by the app and for
// a stop after the lane; 130 for an interrupt that stopped it now or killed it;
// 143 for a termination; 129 for a hang-up. A drive that held issues back
// exits 3 whichever way it was stopped.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// driveStopKind is what applyDriveStop does: one of driveStopKinds.
type driveStopKind string

// The closed list of kinds.
const (
	// driveStopAfter asks the drive to stop after the lane in hand.
	driveStopAfter driveStopKind = "after"
	// driveStopKeepGoing withdraws that ask.
	driveStopKeepGoing driveStopKind = "keep-going"
	// driveStopNow stops the drive now.
	driveStopNow driveStopKind = "now"
)

// driveStopKinds is every kind applyDriveStop takes.
var driveStopKinds = []driveStopKind{driveStopAfter, driveStopKeepGoing, driveStopNow}

// driveStoppedExit is the exit of a drive a stop ended before the loop began,
// or whose stop no signal handling made: a stop as it was before a stop could
// be chosen.
const driveStoppedExit = 3

// driveStopAsker is the seam a key reader fills (attachKeys): askStop opens
// the stop question and sets nothing. The signal handling calls it on a
// goroutine of its own for an interrupt where keys are read.
type driveStopAsker interface{ askStop() }

// errDriveStopKind and errDriveStopSource refuse a kind or a source outside
// its closed list; nothing changed.
var (
	errDriveStopKind   = errors.New("the stop is none of after, keep-going or now")
	errDriveStopSource = errors.New("the stop's source is none of keys, interrupt or app")
	// errDriveNoLoop refuses a stop after the lane, or its withdrawal, before
	// the loop has begun: there is no lane to stop after.
	errDriveNoLoop = errors.New("the drive's loop has not begun, so there is no lane in hand to stop after")
	// errDriveStoppingNow refuses a stop after the lane, or its withdrawal,
	// once the drive is stopping now.
	errDriveStoppingNow = errors.New("the drive is already stopping now")
)

// driveStopDone is what applyDriveStop did: the ask in force after it (for
// after and keep-going: the ask set or withdrawn), and whether this call
// changed anything.
type driveStopDone struct {
	Kind    driveStopKind
	Source  loop.AfterLaneSource
	At      time.Time
	Ask     loop.AfterLaneAsk
	Changed bool
}

// applyDriveStop applies a stop of kind from source: the one function the
// keys, the signal handling and the headless channel call. A kind or a source
// outside its list is refused with nothing changed, and so is a stop after the
// lane or its withdrawal before the loop has begun or once the drive is
// stopping now. A stop now from the keys or the app ends the drive with exit
// 0, and one from an interrupt with an interrupt's exit, 130: the exit is the
// call's, never that of whatever signal was handled last.
func (s *driveSignals) applyDriveStop(kind driveStopKind, source loop.AfterLaneSource) (driveStopDone, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ask, changed, err := s.applyLocked(kind, source, signalExit(os.Interrupt))
	if err != nil {
		return driveStopDone{}, err
	}
	return driveStopDone{Kind: kind, Source: source, At: ask.At, Ask: ask, Changed: changed}, nil
}

// applyLocked is applyDriveStop with s.mu held, sigExit the exit a stop now
// from an interrupt ends the drive with: the signal the caller is handling.
// For a stop now the ask it returns carries the source and the time alone.
func (s *driveSignals) applyLocked(kind driveStopKind, source loop.AfterLaneSource, sigExit int) (loop.AfterLaneAsk, bool, error) {
	if !slices.Contains(driveStopKinds, kind) {
		return loop.AfterLaneAsk{}, false, fmt.Errorf("%w: %q", errDriveStopKind, string(kind))
	}
	if !slices.Contains(loop.AfterLaneSources, source) {
		return loop.AfterLaneAsk{}, false, fmt.Errorf("%w: %q", errDriveStopSource, string(source))
	}
	at := s.now()
	switch kind {
	case driveStopNow:
		code := 0
		if source == loop.AfterLaneInterrupt {
			code = sigExit
			switch {
			case s.after == nil:
				// Before the loop: the stop it always was.
				code = driveStoppedExit
			case code == 0:
				code = driveKilledExit
			}
		}
		was := s.stopped
		s.stopNowLocked(code)
		return loop.AfterLaneAsk{Source: source, At: at}, !was, nil
	case driveStopAfter, driveStopKeepGoing:
		switch {
		case s.after == nil:
			return loop.AfterLaneAsk{}, false, errDriveNoLoop
		case s.stopped:
			return loop.AfterLaneAsk{}, false, errDriveStoppingNow
		}
		if kind == driveStopAfter {
			return s.after.Ask(source, at)
		}
		return s.after.Withdraw(source, at)
	}
	return loop.AfterLaneAsk{}, false, nil
}

// driveAfterInterruptLine is what a first interrupt where no key is read says:
// that the drive stops after the lane in hand, or already does, and how to
// stop it now.
func driveAfterInterruptLine(ask loop.AfterLaneAsk, set bool, err error) string {
	const now = "; press Ctrl-C again to stop now"
	switch {
	case errors.Is(err, loop.ErrAfterLaneEnded):
		return driveLine + "the drive is already ending" + now
	case err != nil:
		return driveLine + "the stop after the lane in hand could not be set: " + err.Error() + now
	case set:
		return driveLine + "stopping after the lane in hand: it runs to its end and no new lane opens" + now
	}
	return driveLine + "the drive already stops after the lane in hand, " + driveAskWords(ask) + now
}

// driveAskWords is where an ask to stop after the lane came from, and when:
// "set at the keys at 2026-12-05T09:17:00Z".
func driveAskWords(ask loop.AfterLaneAsk) string {
	by := map[loop.AfterLaneSource]string{
		loop.AfterLaneKeys:      "set at the keys",
		loop.AfterLaneInterrupt: "set by an interrupt",
		loop.AfterLaneApp:       "set by the app",
	}[ask.Source]
	if by == "" {
		by = "set"
	}
	return by + " at " + ask.At.UTC().Format(time.RFC3339)
}

// renderDriveAfterLane says, below a drive's end, where the stop after the
// lane that ended it came from and when.
func renderDriveAfterLane(w io.Writer, ask loop.AfterLaneAsk) {
	fmt.Fprintf(w, "  stopped after its lane: the stop was %s\n", driveAskWords(ask))
}

// driveStopEnd is the exit of a drive that ended as res says, s its signal
// handling: driveEndExit, but for a stop now, whose exit is the one its source
// gave (applyDriveStop), and a kill, whose exit is the killing signal's. A
// drive that held issues back still exits 3, as driveEndExit says.
func driveStopEnd(res loop.TerminalResult, s *driveSignals) error {
	held := len(res.HeldBack) > 0 && res.Ended != loop.TerminalKilled && res.Ended != loop.TerminalWall
	if s == nil || held {
		return driveEndExit(res)
	}
	s.mu.Lock()
	stopExit, killExit := s.stopExit, s.killExit
	s.mu.Unlock()
	switch res.Ended {
	case loop.TerminalStopped:
		switch stopExit {
		case driveStoppedExit:
			return driveEndExit(res)
		case 0:
			return nil
		}
		// A signal's exit is no refusal: it carries no refusal code.
		return exitWith(stopExit, refusal.None, driveLine+"stopped now, on "+driveSignalWords(stopExit))
	case loop.TerminalKilled:
		return exitWith(killExit, refusal.None, driveLine+"killed, on "+driveSignalWords(killExit))
	}
	return driveEndExit(res)
}

// driveSignalWords names the signal an exit stands for.
func driveSignalWords(code int) string {
	switch code {
	case 143:
		return "a termination"
	case 129:
		return "a hang-up"
	}
	return "an interrupt"
}
