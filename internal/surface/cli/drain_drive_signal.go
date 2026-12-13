package cli

// drain_drive_signal.go is a drive's signal handling (spc-2610230813348813
// step 5; dcn-2611041608057544, dcn-2611041550139264; spc-2611251808081374
// step 3, "The interrupt, and the one way a stop is applied"; adr-2610222222326104
// as amended on 2026-12-04). No signal ends the context until the drive is
// stopping now, so the runner's call in flight finishes: the launcher kills an
// agent's process group when its context ends. Agents and a preflight lead
// process groups of their own, so the terminal's interrupt reaches neither.
//
// The levels, once the loop has begun (armAfterLane):
//
//   - Where no key is read: the first interrupt asks the drive to stop after the
//     lane in hand (applyDriveStop(after, interrupt)), which changes nothing
//     where that is already asked; a second interrupt stops it now (`stop` is
//     closed); any signal after that kills.
//   - Where keys are read (attachKeys): an interrupt opens the stop question
//     and sets nothing; a second within driveSecondInterrupt of the one that
//     asked stops the drive now, and a later one asks again; once the drive is
//     stopping now, whatever made it stop, any signal kills.
//   - A termination or a hang-up stops the drive now from any level below that,
//     and a further signal kills.
//
// Before the loop begins (the start, the live proof) there is no lane in hand,
// and the first signal of any kind is the stop it always was, with its words
// and its exit, and the second kills.

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// driveKillGrace is how long a kill leaves the drive to kill the group and say
// so before the process exits whatever it is doing; a seam the tests shorten.
var driveKillGrace = 5 * time.Second

// driveSayWait is how long closing the handling waits on a line a signal is still saying.
var driveSayWait = driveKillGrace

// driveNoticeWait is how long a stop now waits on its notice before it takes
// effect, so the notice stands above the end the stop brings
// (iss-2612071556025819). A notice held by an output that stopped reading holds the
// stop no longer than this. A further signal kills meanwhile, as it would after.
var driveNoticeWait = time.Second

// driveKilledExit is the exit an interrupt that killed the drive ends the
// process with, and the exit of a stop made before the loop began that a kill
// followed.
const driveKilledExit = 130

// driveSecondInterrupt is how soon after the interrupt that opened the stop
// question a second interrupt stops the drive now, where keys are read.
const driveSecondInterrupt = 2 * time.Second

// driveExit is os.Exit, a seam the tests replace.
var driveExit = os.Exit

// driveSignalClock is the clock the signal handling and applyDriveStop read:
// the time an ask is made, and the second interrupt's window. A seam the tests
// pin.
var driveSignalClock = time.Now

// driveSignalsMade, when set, is handed each drive's signal handling as it is
// made. A test seam, nil outside tests.
var driveSignalsMade func(*driveSignals)

// driveSignals is one drive's signal handling, and the state applyDriveStop
// (drain_drive_stop.go) changes.
type driveSignals struct {
	// stop is closed when the drive is to stop now.
	stop chan struct{}
	// ctx ends on a kill.
	ctx    context.Context
	cancel context.CancelFunc
	ch     chan os.Signal
	// pipes takes SIGPIPE and is never read.
	pipes chan os.Signal
	once  sync.Once
	// done is closed when the handling has said all it will.
	done chan struct{}
	// stopping and killing are said when the drive stops now and when it is
	// killed.
	stopping, killing func()
	now               func() time.Time
	// heard is when the handling last received a signal, by the wall clock,
	// whatever it did with it (heardAt).
	heard time.Time
	// atStop, where set (atStopNow), is told of the stop now as it is made, under
	// the lock, so its notice, said later on a goroutine of its own, says what
	// stood at that moment.
	atStop func()

	mu sync.Mutex
	// said is every notice still being said; waiting is set once the
	// handling's goroutine waits on it, after which nothing more is said.
	said    sync.WaitGroup
	waiting bool
	// after is the loop's ask to stop after the lane in hand, nil until the
	// loop begins, and tell says a line of the levels below the stop now.
	after *loop.AfterLane
	tell  func(string)
	// keys is the key reader's seam, nil where no key is read.
	keys driveStopAsker
	// asked is when the last interrupt opened the stop question.
	asked time.Time
	// raised is set by the first interrupt where no key is read.
	raised bool
	// stopped and killed are the stop now and the kill, and stopExit and
	// killExit the exits each ends the process with. sigExit is the exit of
	// the signal being handled.
	stopped, killed    bool
	stopExit, killExit int
	sigExit            int
}

// watchDriveSignals starts the handling. stopping says the drive stops now,
// and killing that it is being killed.
func watchDriveSignals(stopping, killing func()) *driveSignals {
	ctx, cancel := context.WithCancel(context.Background())
	s := &driveSignals{stop: make(chan struct{}), done: make(chan struct{}), ctx: ctx, cancel: cancel, ch: make(chan os.Signal, 2), pipes: make(chan os.Signal, 1),
		stopping: stopping, killing: killing, now: driveSignalClock, stopExit: driveStoppedExit, killExit: driveKilledExit}
	// The drive outlives a terminal that closed, so a write to it is no reason
	// to die. SIGPIPE is caught, not ignored: an ignored signal stays ignored
	// across exec, and an agent's or a preflight's pipeline needs its own.
	signal.Notify(s.pipes, syscall.SIGPIPE)
	signal.Notify(s.ch, os.Interrupt, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		// A panic here, while key mode stands, restores the terminal first.
		defer driveRecoverRestoring()
		defer func() {
			s.mu.Lock()
			s.waiting = true
			s.mu.Unlock()
			s.said.Wait()
			close(s.done)
		}()
		for sig := range s.ch {
			s.signal(sig)
		}
	}()
	if driveSignalsMade != nil {
		driveSignalsMade(s)
	}
	return s
}

// signalExit is the exit a drive stopped now or killed by sig ends with: 128
// and the signal's number, as a shell reads it.
func signalExit(sig os.Signal) int {
	switch sig {
	case syscall.SIGTERM:
		return 143
	case syscall.SIGHUP:
		return 129
	}
	return driveKilledExit
}

// signal takes one signal at the level the drive is at. It never waits on a
// notice: each is said on a goroutine of its own, since a notice goes to
// standard error, which a region routes through the screen's lock, and a loop
// goroutine can hold that lock in a write to an output that stopped reading.
// No notice stands between two signals, or between a signal and the kill.
func (s *driveSignals) signal(sig os.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heard = time.Now()
	s.sigExit = signalExit(sig)
	switch {
	case s.killed:
	case s.stopped:
		s.killLocked()
	case s.after == nil, sig != os.Interrupt, s.raised:
		// Before the loop, the stop it always was; a termination or a
		// hang-up; a second interrupt where no key is read.
		_, _, _ = s.applyLocked(driveStopNow, loop.AfterLaneInterrupt, s.sigExit)
	case s.keys != nil:
		if at := s.now(); !s.asked.IsZero() && at.Sub(s.asked) <= driveSecondInterrupt {
			_, _, _ = s.applyLocked(driveStopNow, loop.AfterLaneInterrupt, s.sigExit)
		} else {
			s.asked = at
			keys := s.keys
			s.sayLocked(keys.askStop)
		}
	default:
		s.raised = true
		ask, set, err := s.applyLocked(driveStopAfter, loop.AfterLaneInterrupt, s.sigExit)
		s.tellLocked(driveAfterInterruptLine(ask, set, err))
	}
}

// killLocked ends the context, which kills the agent's process group, and
// arms the process's exit. The exit outlives every deferred restore, so it
// ends key mode itself first (driveExitRestoring). It is never stopped, by a
// drive that ends inside the grace either: a kill asks the process to end, and
// a drive whose last words stall after it has returned still ends.
func (s *driveSignals) killLocked() {
	s.killed, s.killExit = true, s.sigExit
	s.cancel()
	code := s.killExit
	time.AfterFunc(driveKillGrace, func() { driveExitRestoring(code) })
	s.sayLocked(s.killing)
}

// stopNowLocked closes stop, once, and keeps code as the exit of the drive it
// stops.
func (s *driveSignals) stopNowLocked(code int) {
	if s.stopped {
		return
	}
	s.stopped, s.stopExit = true, code
	if s.atStop != nil {
		s.atStop()
	}
	if s.stopping == nil || s.waiting {
		close(s.stop)
		return
	}
	noticed := make(chan struct{})
	stopping := s.stopping
	s.sayLocked(func() {
		defer close(noticed)
		stopping()
	})
	// The stop takes effect once its notice is said, or after driveNoticeWait,
	// off the lock, so a further signal still reaches the kill meanwhile.
	go func() {
		select {
		case <-noticed:
		case <-time.After(driveNoticeWait):
		}
		close(s.stop)
	}()
}

// sayLocked says notice on a goroutine of its own, unless the handling has
// said all it will.
func (s *driveSignals) sayLocked(notice func()) {
	if notice == nil || s.waiting {
		return
	}
	s.said.Go(func() {
		defer driveRecoverRestoring()
		notice()
	})
}

// tellLocked says line through tell.
func (s *driveSignals) tellLocked(line string) {
	if tell := s.tell; tell != nil && line != "" {
		s.sayLocked(func() { tell(line) })
	}
}

// armAfterLane is the loop beginning: from here a first interrupt where no key
// is read asks the drive to stop after the lane in hand, through after, and
// tell says what each such interrupt did.
func (s *driveSignals) armAfterLane(after *loop.AfterLane, tell func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.after, s.tell = after, tell
}

// awaitStopNotice waits, where a stop now was asked, until its notice is
// said and the stop's channel closes, driveNoticeWait at most, as the stop
// itself does (stopNowLocked): what the drive says of its end comes after.
func (s *driveSignals) awaitStopNotice() {
	s.mu.Lock()
	stopped := s.stopped
	s.mu.Unlock()
	if !stopped {
		return
	}
	select {
	case <-s.stop:
	case <-time.After(driveNoticeWait):
	}
}

// heardAt is when the handling last received a signal, zero for never
// (loop.TerminalOptions.SignalHeard): where keys are read an interrupt opens
// the stop question and asks no stop, yet it is the person's.
func (s *driveSignals) heardAt() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.heard
}

// atStopNow sets what is told of the stop now as it is made (atStop).
func (s *driveSignals) atStopNow(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.atStop = fn
}

// attachKeys attaches the key reader's seam: from here an interrupt opens the
// stop question through it, or, within driveSecondInterrupt of the one that
// did, stops the drive now. nil detaches it, and the levels where no key is
// read apply again.
func (s *driveSignals) attachKeys(keys driveStopAsker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys, s.asked, s.raised = keys, time.Time{}, false
}

// stopAsked reports whether the drive is stopping now: from the stop now on,
// though the stop's channel closes only once its notice is said, a second at
// most later (stopNowLocked).
func (s *driveSignals) stopAsked() bool {
	select {
	case <-s.stop:
		return true
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopped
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
