package cli

// drain_drive_signal.go is a drive's stop (spc-2610230813348813 step 5;
// dcn-2611041608057544, dcn-2611041550139264). The first interrupt, hang-up or
// termination asks for a stop and leaves the context live, so the runner's call
// in flight finishes: the launcher kills an agent's process group when its
// context ends, and only the second signal ends it. Agents and a preflight lead
// process groups of their own, so the terminal's interrupt reaches neither.

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// driveKillGrace is how long a second signal leaves the drive to kill the group
// and say so before the process exits whatever it is doing; a seam the tests
// shorten.
var driveKillGrace = 5 * time.Second

// driveSayWait is how long closing the handling waits on a line a signal is still saying.
var driveSayWait = driveKillGrace

// driveNoticeWait is how long the first signal waits on its notice before the stop
// takes effect, so the notice stands above the end the stop brings
// (iss-2612071556025819). A notice held by an output that stopped reading holds the
// stop no longer than this.
var driveNoticeWait = time.Second

// driveKilledExit is the exit a second signal ends the process with.
const driveKilledExit = 130

// driveExit is os.Exit, a seam the tests replace.
var driveExit = os.Exit

// driveSignals is one drive's signal handling.
type driveSignals struct {
	// stop is closed by the first signal.
	stop chan struct{}
	// ctx ends on the second.
	ctx    context.Context
	cancel context.CancelFunc
	ch     chan os.Signal
	// pipes takes SIGPIPE and is never read.
	pipes chan os.Signal
	once  sync.Once
	// done is closed when the handling has said all it will.
	done chan struct{}
}

// watchDriveSignals starts the handling. first and second say what each signal
// did.
func watchDriveSignals(first, second func()) *driveSignals {
	ctx, cancel := context.WithCancel(context.Background())
	s := &driveSignals{stop: make(chan struct{}), done: make(chan struct{}), ctx: ctx, cancel: cancel, ch: make(chan os.Signal, 2), pipes: make(chan os.Signal, 1)}
	// The drive outlives a terminal that closed, so a write to it is no reason
	// to die. SIGPIPE is caught, not ignored: an ignored signal stays ignored
	// across exec, and an agent's or a preflight's pipeline needs its own.
	signal.Notify(s.pipes, syscall.SIGPIPE)
	signal.Notify(s.ch, os.Interrupt, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		// A panic here, while key mode stands, restores the terminal first.
		defer driveRecoverRestoring()
		// Each signal's notice is said on a goroutine of its own: a notice
		// goes to standard error, which a region routes through the screen's
		// lock, and a loop goroutine can hold that lock in a write to an
		// output that stopped reading. The first notice is waited on, for
		// driveNoticeWait at most, before the stop is asked for, so it is said
		// before the end the stop brings; nothing stands between the second
		// read and the kill.
		var said sync.WaitGroup
		defer func() {
			said.Wait()
			close(s.done)
		}()
		say := func(notice func()) {
			said.Go(func() {
				defer driveRecoverRestoring()
				notice()
			})
		}
		if _, ok := <-s.ch; !ok {
			return
		}
		noticed := make(chan struct{})
		say(func() {
			defer close(noticed)
			first()
		})
		select {
		case <-noticed:
		case <-time.After(driveNoticeWait):
		}
		close(s.stop)
		if _, ok := <-s.ch; !ok {
			return
		}
		cancel()
		// The kill's exit outlives every deferred restore, so it ends key
		// mode itself first (driveExitRestoring). It is never stopped, by a
		// drive that ends inside the grace either: a second signal asks the
		// process to end, and a drive whose last words stall after it has
		// returned still ends.
		time.AfterFunc(driveKillGrace, func() { driveExitRestoring(driveKilledExit) })
		say(second)
	}()
	return s
}

// stopAsked reports whether the first signal has come.
func (s *driveSignals) stopAsked() bool {
	select {
	case <-s.stop:
		return true
	default:
		return false
	}
}

// close ends the handling, and waits for a line a signal is still saying: what the drive
// writes once it returns takes no lock, so that line has to be out first. A terminal that
// stopped reading holds that line for good, so the wait has a limit. SIGPIPE stays caught
// until the wait is over: the line may be written to a terminal that closed, and with
// SIGPIPE back at its default that write would end the process before the line or the
// drive's last words are out (iss-2611070737186731).
func (s *driveSignals) close() {
	s.once.Do(func() {
		signal.Stop(s.ch)
		close(s.ch)
		s.cancel()
		select {
		case <-s.done:
		case <-time.After(driveSayWait):
		}
		signal.Stop(s.pipes)
	})
}
