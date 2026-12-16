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

// startSession puts in into raw mode and hides the cursor on out.
func startSession(in *os.File, out io.Writer, h term.Hooks) (*session, error) {
	s := &session{out: out}
	h.Leaving = s.show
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
