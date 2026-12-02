package term

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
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
// terminal print as before.
//
// The terminal is put back exactly as found on every way out:
//
//   - a return: the caller's deferred Guard, or its call to Restore.
//     Restore is idempotent (sync.Once) and only the first call writes;
//   - a panic on the caller's goroutine: Guard again, which restores and
//     then panics on with the same value; a panic in a hook, on the
//     session's signal goroutine, restores before it goes on;
//   - SIGINT, SIGTERM and SIGHUP: the program owns them, so the session
//     relays none of them, and the program's own handler calls Restore
//     before it exits or re-executes;
//   - SIGQUIT (Ctrl-\): the program does not own it, so the session
//     restores and re-raises it, and the process ends as SIGQUIT ends it.
//     One the process was started ignoring stays ignored;
//   - Ctrl-Z (SIGTSTP): the session restores, stops the process, and on
//     SIGCONT enters key mode again and calls Continued. A SIGCONT after a
//     stop from outside enters key mode again too. Once os/signal has
//     handled SIGTSTP the Go runtime keeps its handler for it and drops a
//     SIGTSTP no channel wants, so the first session hands SIGTSTP to one
//     watcher kept for the life of the process (claimStops), which, with no
//     session standing, stops the process as the default action would.
//
// The session enters only when this process's group is the terminal's
// foreground group. The first session ignores SIGTTIN for the life of the
// process, so a session moved to the background gets an error from its read
// rather than a stop. It stays ignored after the session ends because
// os/signal has no way back to the default action: Reset leaves an ignored
// signal ignored, and a Notify then Stop leaves the runtime's handler, under
// which a background read is restarted on a fresh SIGTTIN without end. The
// processes the program starts inherit it, as they would a nohup. The
// terminal is written only while this process's group holds the foreground,
// so a session ended or continued in the background never stops on SIGTTOU
// and never overwrites the attributes of the group that holds the terminal
// (a shell's job control keeps its own). A process ended by SIGKILL, or by
// a crash the runtime does not let a deferred call see (a fatal error, a
// panic on a goroutine with no recover), cannot restore anything.
//
// Resized (SIGWINCH) and Continued run on the session's signal goroutine, so
// a caller that draws from a hook serialises the drawing itself.
type KeySession struct {
	f     *os.File
	hooks Hooks
	orig  termAttrs

	mu        sync.Mutex
	closed    bool
	suspended bool

	once sync.Once
	sigs chan os.Signal
	tstp chan struct{}
	done chan struct{}
}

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

// StartKeys puts f, the terminal the program reads keys from and keeps
// writing to, into key mode and returns the session that restores it. It
// refuses a descriptor that is not a terminal, a process outside the
// terminal's foreground group, and a platform without the terminal's
// attributes, and then leaves nothing behind: no signal registration and no
// goroutine.
//
// The signals are registered before key mode is entered, so no stop can find
// the terminal changed and unwatched.
func StartKeys(f *os.File, h Hooks) (*KeySession, error) {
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
	signal.Ignore(syscall.SIGTTIN)
	go s.watch()
	if _, err := s.put(keyAttrs(s.orig)); err != nil {
		s.once.Do(s.end)
		return nil, fmt.Errorf("key mode: %w", err)
	}
	return s, nil
}

// Restore puts the terminal back as StartKeys found it and ends the session:
// its signal registration is stopped, SIGTSTP goes back to the default stop,
// and the signal goroutine is told to end. Only the first call does anything; every later
// one returns nil, so a late call never undoes a change made after the
// session ended. Called while another group holds the terminal's foreground,
// it ends the session and leaves the terminal to that group.
func (s *KeySession) Restore() error {
	var err error
	s.once.Do(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.end()
		_, err = s.put(s.orig)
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
// suspendWait.
func (s *KeySession) stop() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	_, _ = s.put(s.orig)
	s.suspended = true
	s.mu.Unlock()
	if !stopDiscarded() {
		_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
	}
}

// resume enters key mode again after a stop, ours or one from outside. It
// reports whether Continued should run: a continue arrived, the session
// stands, and key mode was entered again. In the background it enters
// nothing, and the continue that brings the process back to the foreground
// enters it.
func (s *KeySession) resume(continued bool) bool {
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
	wrote, err := s.put(keyAttrs(s.orig))
	return continued && wrote && err == nil
}

// stops is the process's one SIGTSTP watcher, started by the first session
// and kept for the life of the process: it hands each SIGTSTP to the
// standing session, and with none standing stops the process as SIGTSTP's
// default action would (see stop for why that stop is SIGSTOP).
var stops struct {
	once  sync.Once
	mu    sync.Mutex
	owner chan<- struct{}
}

// claimStops makes c the channel each SIGTSTP is handed to.
func claimStops(c chan<- struct{}) {
	stops.once.Do(func() {
		sigs := make(chan os.Signal, 1)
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
					_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
				}
			}
		}()
	})
	stops.mu.Lock()
	stops.owner = c
	stops.mu.Unlock()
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
			_ = s.Restore()
			panic(r)
		}
	}()
	var wake <-chan time.Time
	for {
		select {
		case <-s.done:
			s.drain()
			return
		case <-s.tstp:
			s.stop()
			wake = time.After(suspendWait)
		case <-wake:
			// No continue followed the stop: the kernel discarded it.
			wake = nil
			s.resume(false)
		case sig := <-s.sigs:
			switch sig {
			case syscall.SIGWINCH:
				if s.live() && s.hooks.Resized != nil {
					s.hooks.Resized()
				}
			case syscall.SIGCONT:
				wake = nil
				if s.resume(true) && s.hooks.Continued != nil {
					s.hooks.Continued()
				}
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

// relay ends the session on a signal it does not own: restore, then the
// signal's default action, so the process ends as that signal ends it.
func (s *KeySession) relay(sig os.Signal) {
	_ = s.Restore()
	signal.Reset(sig)
	if n, ok := sig.(syscall.Signal); ok {
		_ = syscall.Kill(os.Getpid(), n)
	}
}
