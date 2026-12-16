package ask

import (
	"fmt"
	"io"
	"os"
	"sync/atomic"

	"github.com/intentdriven/abcd/internal/term"
)

// The terminal's cursor is hidden while a list is up.
const (
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// session is a raw session with the terminal's cursor hidden. The cursor is
// shown again wherever the session restores the terminal: on every return, on
// a panic, at Ctrl-Z, and, through Hooks.Leaving, on a signal that ends the
// process with no deferred call run. A stop from outside (SIGTSTP from kill,
// SIGSTOP) is seen by neither, as for the terminal's modes
// (iss-2610032115023656).
type session struct {
	raw *term.RawSession
	out io.Writer
	// left is set once the cursor is shown for good. It is no lock: Leaving
	// runs on the session's signal goroutine and must not wait on a draw.
	left atomic.Bool
}

// startSession puts in into raw mode and hides the cursor on out. h's Leaving
// is called once the cursor is shown again.
func startSession(in *os.File, out io.Writer, h term.Hooks) (*session, error) {
	s := &session{out: out}
	caller := h.Leaving
	h.Leaving = func() {
		s.show()
		if caller != nil {
			caller()
		}
	}
	raw, err := term.StartRaw(in, h)
	if err != nil {
		return nil, err
	}
	s.raw = raw
	s.hide()
	return s, nil
}

// hide hides the cursor, unless the session is over: one that ends while the
// cursor is being hidden has it shown again.
func (s *session) hide() {
	if s.left.Load() {
		return
	}
	fmt.Fprint(s.out, hideCursor)
	if s.left.Load() {
		fmt.Fprint(s.out, showCursor)
	}
}

// show shows the cursor for good.
func (s *session) show() {
	if !s.left.Swap(true) {
		fmt.Fprint(s.out, showCursor)
	}
}

// restore ends the session; every later call does nothing.
func (s *session) restore() {
	s.show()
	_ = s.raw.Restore()
}

// guard is the caller's deferred restore, as RawSession.Guard is: deferred
// directly, so its recover sees the caller's panic, which goes on.
func (s *session) guard() {
	r := recover()
	s.restore()
	if r != nil {
		panic(r)
	}
}

// suspend is Ctrl-Z: the cursor is the shell's until the process continues.
func (s *session) suspend() error {
	fmt.Fprint(s.out, showCursor)
	err := s.raw.Suspend()
	s.hide()
	return err
}

// Quiet runs do with in's cursor hidden on out and nothing typed echoed: what
// a screen's caller does between two questions, or after the last. The
// terminal's own keys still act, so Ctrl-C is the interrupt the caller's
// context catches and Ctrl-Z stops the process, its cursor shown until it
// continues, unless the caller passes term.NoSuspend, as the experiment's run
// does while it holds children in groups of their own that a stop would leave
// running: the terminal's suspend character is then off for the call, Ctrl-Z
// is a key that is dropped, no signal is made or ignored, and the terminal's
// own setting is put back on every way out. What was typed meanwhile is
// dropped. A terminal that takes no key mode, one this process is not in the foreground of among them, is an error,
// with do not run and nothing written.
func Quiet(in *os.File, out io.Writer, do func() error, keys ...term.KeyOption) error {
	show := func() { fmt.Fprint(out, showCursor) }
	hide := func() { fmt.Fprint(out, hideCursor) }
	session, err := term.StartKeys(in, term.Hooks{Leaving: show}, keys...)
	if err != nil {
		return err
	}
	defer session.Guard()
	defer func() { _ = discard(in) }()
	term.OnSuspend(func() func() { show(); return hide })
	defer term.OnSuspend(nil)
	hide()
	defer show()
	return do()
}

// WriteLines writes lines on out, each starting at the margin whatever mode
// the terminal was left in. The lines are the caller's own drawing.
func WriteLines(out io.Writer, lines ...string) error { return writeLines(out, lines...) }

// EraseLines clears the n lines last written on out, each of one row, and
// leaves the cursor where the first of them began.
func EraseLines(out io.Writer, n int) error {
	_, err := fmt.Fprintf(out, "\x1b[%dA\r\x1b[J", n)
	return err
}
