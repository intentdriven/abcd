package term

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// KeySession is one stretch of key mode on a terminal the program keeps
// writing to (spc-2611251805244246, "The key mode"): the second session
// beside RawSession, so no call site touches the terminal's modes itself.
//
// Key mode clears line buffering and echo only (ICANON and ECHO), so a key is
// read the moment it is typed and is not echoed. Everything else stays:
// ISIG, so Ctrl-C is SIGINT and Ctrl-Z is SIGTSTP as they are in cooked
// mode, and OPOST, so the program's writers and any child that inherits the
// terminal print as before. With PassControls (spc-2611251808081374, "Key
// names and reading them") it also clears output flow control (IXON) and the
// extended input characters (IEXTEN), so C-s, C-q, C-v and C-o reach the
// program as keys rather than freezing the output or quoting the next key;
// ISIG and OPOST still stay.
//
// The terminal is put back exactly as found on every way out. The caller
// must restore on every way out it takes itself, os.Exit included: no
// deferred Guard runs on os.Exit, so the program's one exit path calls
// Restore first.
//
//   - a return: the caller's deferred Guard, or its call to Restore.
//     Restore is idempotent (sync.Once) and only the first call writes;
//   - a panic on the caller's goroutine: Guard again, which restores and
//     then panics on with the same value; a panic in a hook, on the
//     session's signal goroutine, calls Leaving and restores before it
//     goes on;
//   - SIGINT, SIGTERM and SIGHUP: the program owns them, so the session
//     relays none of them, and the program's own handler calls Restore
//     before it exits or re-executes;
//   - SIGQUIT (Ctrl-\): the program does not own it, so the session
//     calls Leaving, restores and re-raises it, and the process ends as
//     SIGQUIT ends it. One the process was started ignoring stays ignored;
//   - Ctrl-Z (SIGTSTP): the session restores, stops the process, and on
//     SIGCONT enters key mode again and calls Continued. A SIGCONT after a
//     stop from outside enters key mode again too. A continue taken in the
//     background (the shell's bg) enters nothing, and since the shell's fg
//     hands a running job the terminal with no signal, the session then
//     looks for the foreground every foregroundPoll and, on regaining it,
//     enters key mode and calls Continued once. Once os/signal has
//     handled SIGTSTP the Go runtime keeps its handler for it and drops a
//     SIGTSTP no channel wants, so the first session hands SIGTSTP to one
//     watcher kept for the life of the process (claimStops), which, with no
//     session standing, stops the process as the default action would.
//
// The session enters only when this process's group is the terminal's
// foreground group. The first session to enter key mode ignores SIGTTIN for
// the life of the process, so a session moved to the background gets an
// error from its read
// rather than a stop. It stays ignored after the session ends because
// os/signal has no way back to the default action: Reset leaves an ignored
// signal ignored, and a Notify then Stop leaves the runtime's handler, under
// which a background read is restarted on a fresh SIGTTIN without end. The
// processes the program starts inherit it, as they would a nohup. The
// terminal is written only while this process's group holds the foreground,
// so a session ended or continued in the background never stops on SIGTTOU
// and never overwrites the attributes of the group that holds the terminal
// (a shell's job control keeps its own); a Restore that finds the terminal
// in key mode and another group holding it answers ErrLeftInKeyMode. A
// process ended by SIGKILL, or by a crash the runtime does not let a
// deferred call see (a fatal error, a panic on a goroutine with no
// recover), cannot restore anything.
//
// Resized (SIGWINCH) and Continued run on the session's signal goroutine, so
// a caller that draws from a hook serialises the drawing itself. A
// KeySession and a RawSession never stand at once: both act on a stop and
// its continue, and their writes after it land in no fixed order.
type KeySession struct {
	f        *os.File
	hooks    Hooks
	orig     termAttrs
	controls bool // PassControls: IXON and IEXTEN cleared too

	mu        sync.Mutex
	closed    bool
	suspended bool
	inKeys    bool // the terminal holds key mode, as far as this session wrote it
	waiting   bool // key mode is wanted, and another group holds the foreground

	once sync.Once
	sigs chan os.Signal
	tstp chan struct{}
	done chan struct{}
}

// ErrLeftInKeyMode is Restore's answer when the terminal was in key mode and
// another process group held its foreground, so the attributes could not be
// written back without stopping this process on SIGTTOU. The terminal may
// still be in key mode; the caller tells the person how to reset it.
var ErrLeftInKeyMode = errors.New("the terminal was left in key mode: another process group holds it")

// errNotForeground refuses a session to a process whose group the terminal
// does not hold in its foreground.
var errNotForeground = errors.New("this process's group is not the terminal's foreground group")

// inForeground reports whether this process's group is fd's foreground
// group. A descriptor that is not this process's controlling terminal has no
// foreground group to be in, and answers an error. Tests on a
// pseudo-terminal that is not theirs pin it.
var inForeground = func(fd int) (bool, error) {
	g, err := foregroundGroup(fd)
	if err != nil {
		return false, err
	}
	return g == syscall.Getpgrp(), nil
}

// KeyOption is an option of StartKeys.
type KeyOption int

// PassControls also clears output flow control (IXON) and the extended input
// characters (IEXTEN) while key mode stands, so C-s, C-q, C-v and C-o are read
// as keys: the drive's key mode. Restore puts both back as found.
const PassControls KeyOption = 1

// StartKeys puts f, the terminal the program reads keys from and keeps
// writing to, into key mode and returns the session that restores it. It
// refuses a descriptor that is not a terminal, a process outside the
// terminal's foreground group, and a platform without the terminal's
// attributes, and then leaves nothing behind: no signal registration and no
// goroutine.
//
// The signals are registered before key mode is entered, so no stop can find
// the terminal changed and unwatched. So a first write that fails, after
// them, ends the session and leaves one thing: the process-wide SIGTSTP
// watcher (claimStops). It must stay, because the runtime keeps the handler
// Notify installed and would drop every later SIGTSTP; with no session
// standing it stops the process as the default action does. The other
// registrations are stopped, and the runtime handlers left for them act as
// those signals' default actions do. SIGTTIN is ignored only once key mode
// is entered, so a refused write leaves it as found.
//
// With no option, key mode clears ICANON and ECHO alone, as it always has;
// PassControls clears IXON and IEXTEN too.
func StartKeys(f *os.File, h Hooks, opts ...KeyOption) (*KeySession, error) {
	if f == nil {
		return nil, errors.New("no terminal to enter key mode on")
	}
	s := &KeySession{
		f:     f,
		hooks: h,
		sigs:  make(chan os.Signal, 8),
		tstp:  make(chan struct{}, 1),
		done:  make(chan struct{}),
	}
	for _, o := range opts {
		if o == PassControls {
			s.controls = true
		}
	}
	err := withFd(f, func(fd int) error {
		a, err := getAttrs(fd)
		if err != nil {
			return err
		}
		s.orig = a
		fg, err := inForeground(fd)
		if err != nil {
			return err
		}
		if !fg {
			return errNotForeground
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("key mode: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	watched := []os.Signal{syscall.SIGWINCH, syscall.SIGCONT}
	if !signal.Ignored(syscall.SIGQUIT) {
		watched = append(watched, syscall.SIGQUIT)
	}
	signal.Notify(s.sigs, watched...)
	if !signal.Ignored(syscall.SIGTSTP) {
		claimStops(s.tstp)
	}
	go s.watch()
	wrote, err := s.put(keyAttrs(s.orig, s.controls))
	if err == nil && !wrote {
		err = errNotForeground // the foreground moved since the check
	}
	if err != nil {
		s.once.Do(s.end)
		return nil, fmt.Errorf("key mode: %w", err)
	}
	s.inKeys = true
	signal.Ignore(syscall.SIGTTIN)
	return s, nil
}

// FlushInput discards what f's terminal holds that nothing has read yet: keys
// typed before a question appeared, which must never answer it. It refuses a
// descriptor that is not a terminal and a platform without the terminal's
// attributes. Bytes a reader has already taken from the terminal are past it.
func FlushInput(f *os.File) error {
	if f == nil {
		return errors.New("no terminal to flush")
	}
	return withFd(f, flushInput)
}

// Restore puts the terminal back as StartKeys found it and ends the session:
// its signal registration is stopped, SIGTSTP goes back to the default stop,
// and the signal goroutine is told to end. The write comes first, so a
// Ctrl-\ or Ctrl-Z landing before the watching ends still finds a watcher.
// Only the first call does anything; every later one returns nil, so a late
// call never undoes a change made after the session ended. Called while
// another group holds the terminal's foreground, it writes nothing, which
// would stop this process on SIGTTOU, and leaves the terminal to that group;
// it answers ErrLeftInKeyMode when this session had left the terminal in key
// mode, and nil when a stop had already restored it.
func (s *KeySession) Restore() error {
	var err error
	s.once.Do(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		wrote, perr := s.put(s.orig)
		switch {
		case perr != nil:
			err = perr
		case !wrote && s.inKeys:
			err = ErrLeftInKeyMode
		}
		s.inKeys = false
		s.end()
	})
	return err
}

// Guard is the caller's deferred restore: `defer s.Guard()` directly, so its
// recover sees the caller's panic. It restores, then panics on with the
// recovered value, if there was one.
func (s *KeySession) Guard() {
	r := recover()
	_ = s.Restore()
	if r != nil {
		panic(r)
	}
}

// end ends the session's watching: it stops its registration, hands SIGTSTP
// back to the default stop, and tells the signal goroutine to end. The
// caller holds mu and runs it once.
func (s *KeySession) end() {
	s.closed = true
	signal.Stop(s.sigs)
	releaseStops(s.tstp)
	close(s.done)
}

// put writes a to the terminal when this process's group holds its
// foreground, or when that cannot be told (the write then reports what is
// wrong). It reports whether it wrote. The caller holds mu, or is StartKeys
// before the session is returned.
func (s *KeySession) put(a termAttrs) (bool, error) {
	wrote := false
	err := withFd(s.f, func(fd int) error {
		if fg, err := inForeground(fd); err == nil && !fg {
			return nil
		}
		wrote = true
		return setAttrs(fd, a)
	})
	return wrote && err == nil, err
}

// stop is Ctrl-Z: restore the terminal, then stop this process. The
// terminal's own Ctrl-Z has already reached the rest of the process group.
// The stop is SIGSTOP, not SIGTSTP again: once os/signal has handled
// SIGTSTP the runtime keeps its own handler for it, so a SIGTSTP raised
// here would come back to stops and not stop the process. SIGSTOP stops
// even a group the kernel deems orphaned, where SIGTSTP would be discarded
// and no shell is there to continue it, so such a group is not stopped at
// all (stopDiscarded); the next pass of watch enters key mode again after
// suspendWait. stopSelf returns only once the process is continued, so the
// hook's resume never runs before the stop has taken hold.
func (s *KeySession) stop() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	// The hook says the pause and stops what the program leads, before the
	// terminal is put back; what it returns runs once the process continues.
	// A stop the kernel would discard pauses nothing, so it calls no hook.
	discarded := stopDiscarded()
	resumed := func() {}
	if !discarded {
		resumed = suspendHook()
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		resumed()
		return
	}
	if wrote, _ := s.put(s.orig); wrote {
		s.inKeys = false
	}
	s.suspended = true
	s.waiting = false
	s.mu.Unlock()
	if !discarded {
		stopSelf()
	}
	resumed()
}

// resume enters key mode again after a stop, ours or one from outside, or
// on regaining the foreground. It reports whether it entered key mode. In
// the background it enters nothing and marks the session waiting, so watch
// looks for the foreground until it is back.
func (s *KeySession) resume() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if s.suspended {
		s.suspended = false
		select {
		case <-s.tstp: // a second Ctrl-Z typed before the stop took hold
		default:
		}
	}
	wrote, err := s.put(keyAttrs(s.orig, s.controls))
	s.waiting = err == nil && !wrote
	if wrote {
		s.inKeys = true
	}
	return wrote
}

// awaitingForeground reports whether the session stands waiting to enter
// key mode until its group holds the foreground again.
func (s *KeySession) awaitingForeground() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed && s.waiting
}

// foregroundPoll is how often a session waiting outside key mode asks
// whether its group holds the foreground again: one ioctl, only while a
// job continued in the background runs on.
const foregroundPoll = 250 * time.Millisecond

// stops is the process's one SIGTSTP watcher, started by the first session
// and kept for the life of the process: it hands each SIGTSTP to the
// standing session, and with none standing stops the process as SIGTSTP's
// default action would (see stop for why that stop is SIGSTOP).
var stops struct {
	once  sync.Once
	mu    sync.Mutex
	owner chan<- struct{}
	sigs  atomic.Pointer[chan os.Signal] // the watcher's channel, once started
}

// suspending is the process's suspend hook (OnSuspend), nil for none.
var suspending atomic.Pointer[func() func()]

// OnSuspend sets fn as the hook called before each stop this process takes on
// a SIGTSTP, whether a key session stands or not; the function fn returns, if
// any, is called once the process continues. A program whose children lead
// process groups of their own stops them here, since the terminal's stop
// reaches its own group alone (GNU C Library manual, Implementing a Job
// Control Shell). nil clears it.
func OnSuspend(fn func() func()) {
	if fn == nil {
		suspending.Store(nil)
		return
	}
	suspending.Store(&fn)
}

// suspendHook calls the suspend hook, returning what to call once continued
// (never nil).
func suspendHook() func() {
	if fn := suspending.Load(); fn != nil {
		if resumed := (*fn)(); resumed != nil {
			return resumed
		}
	}
	return func() {}
}

// WatchStops starts the process's one SIGTSTP watcher with no session, so a
// program that takes no key mode still calls its suspend hook (OnSuspend)
// around a stop. A SIGTSTP the process was started ignoring stays ignored.
func WatchStops() {
	if !signal.Ignored(syscall.SIGTSTP) {
		startStops()
	}
}

// claimStops makes c the channel each SIGTSTP is handed to.
func claimStops(c chan<- struct{}) {
	startStops()
	stops.mu.Lock()
	stops.owner = c
	stops.mu.Unlock()
}

// IgnoreStops makes this process ignore the terminal's stop signal (SIGTSTP),
// so Ctrl-Z does nothing, and returns the call that puts the stop back to the
// watcher that takes it (startStops), which stops the process as the default
// action does when no session stands. os/signal cannot put the default back
// itself: once the runtime has handled SIGTSTP it keeps its own handler, and
// Reset leaves the signal ignored. A program calls this around work it must not
// leave running unwatched, as a stop of its own group would leave the process
// groups its children lead. A stop already ignored when it is called, as for a
// process started ignoring it, stays ignored, and the returned call does
// nothing.
//
// Every child started meanwhile inherits the ignored stop: exec keeps what
// was ignored and resets only what was caught.
func IgnoreStops() (restore func()) {
	if signal.Ignored(syscall.SIGTSTP) {
		return func() {}
	}
	signal.Ignore(syscall.SIGTSTP)
	var once sync.Once
	return func() {
		once.Do(func() {
			startStops()
			signal.Notify(*stops.sigs.Load(), syscall.SIGTSTP)
		})
	}
}

// startStops starts the watcher, once for the life of the process.
func startStops() {
	stops.once.Do(func() {
		sigs := make(chan os.Signal, 1)
		stops.sigs.Store(&sigs)
		signal.Notify(sigs, syscall.SIGTSTP)
		go func() {
			for range sigs {
				stops.mu.Lock()
				owner := stops.owner
				stops.mu.Unlock()
				switch {
				case owner != nil:
					select {
					case owner <- struct{}{}:
					default:
					}
				case !stopDiscarded():
					resumed := suspendHook()
					stopSelf()
					resumed()
				}
			}
		}()
	})
}

// releaseStops hands SIGTSTP back to the default stop, if c still holds it.
func releaseStops(c chan<- struct{}) {
	stops.mu.Lock()
	if stops.owner == c {
		stops.owner = nil
	}
	stops.mu.Unlock()
}

// stopDiscarded reports whether the kernel would discard a stop of this
// process's group from the terminal, as it does for an orphaned group, one
// with no member whose parent is in another group of the same session: no
// shell is there to continue it. A group that cannot be told is taken as
// orphaned, so a stop never risks a process no one continues.
//
// It looks at this process's own parent, since the rest of a program's group
// is its own children. The session leader's group is orphaned; a parent in
// another session leaves the group orphaned; a parent in another group of
// this session is the shell that will continue it. A parent in this same
// group (a wrapper that started the program without its own job) is taken to
// be a job a shell made, as a shell makes every group outside the leader's.
func stopDiscarded() bool {
	sid, err := sessionOf(0)
	if err != nil {
		return true
	}
	if syscall.Getpgrp() == sid {
		return true
	}
	pp := os.Getppid()
	psid, err := sessionOf(pp)
	if err != nil || psid != sid {
		return true
	}
	return false
}

// watch is the session's signal goroutine. It ends when the session does.
func (s *KeySession) watch() {
	defer func() {
		if r := recover(); r != nil {
			s.hooks.leave()
			_ = s.Restore()
			panic(r)
		}
	}()
	var wake, poll <-chan time.Time
	// again looks for the foreground while the session waits for it.
	again := func() {
		poll = nil
		if s.awaitingForeground() {
			poll = time.After(foregroundPoll)
		}
	}
	// back enters key mode again and, when it did, calls Continued.
	back := func() {
		if s.resume() && s.hooks.Continued != nil {
			s.hooks.Continued()
		}
		again()
	}
	for {
		select {
		case <-s.done:
			s.drain()
			return
		case <-s.tstp:
			poll = nil
			s.stop()
			wake = time.After(suspendWait)
		case <-wake:
			// No continue followed the stop: the kernel discarded it, and
			// nothing else wrote the terminal, so Continued does not run.
			wake = nil
			s.resume()
			again()
		case <-poll:
			back()
		case sig := <-s.sigs:
			switch sig {
			case syscall.SIGWINCH:
				if s.live() && s.hooks.Resized != nil {
					s.hooks.Resized()
				}
			case syscall.SIGCONT:
				wake = nil
				back()
			default:
				s.relay(sig)
				return
			}
		}
	}
}

// drain reads what is left on the signal channel once the session has ended,
// and relays a SIGQUIT delivered while this goroutine was in a hook, which a
// select that took done first would otherwise drop.
func (s *KeySession) drain() {
	for {
		select {
		case sig := <-s.sigs:
			switch sig {
			case syscall.SIGWINCH, syscall.SIGCONT:
			default:
				s.relay(sig)
				return
			}
		default:
			return
		}
	}
}

// live reports whether the session is in key mode: not ended, and not
// stopped by Ctrl-Z.
func (s *KeySession) live() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed && !s.suspended
}

// relay ends the session on a signal it does not own: Leaving, restore, then
// the signal's default action, so the process ends as that signal ends it
// and nothing the program hid on the terminal stays hidden.
func (s *KeySession) relay(sig os.Signal) {
	s.hooks.leave()
	_ = s.Restore()
	signal.Reset(sig)
	if n, ok := sig.(syscall.Signal); ok {
		_ = syscall.Kill(os.Getpid(), n)
	}
}
