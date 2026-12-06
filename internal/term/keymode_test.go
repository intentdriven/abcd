package term

import (
	"errors"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// pinForeground stands in for the foreground check: a pseudo-terminal a test
// opens is not the test process's controlling terminal, so the real check
// would refuse every session these in-process tests start. The child tests
// in keymode_child_test.go run the real check on a controlling terminal.
func pinForeground(t *testing.T, fg bool) {
	t.Helper()
	old := inForeground
	inForeground = func(int) (bool, error) { return fg, nil }
	t.Cleanup(func() { inForeground = old })
}

// TestStartKeysRefusesOffATerminal holds that key mode on a descriptor that
// is not a terminal is an error the caller falls back on, and leaves no
// goroutine behind.
func TestStartKeysRefusesOffATerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	refuse := func() {
		if s, err := StartKeys(r, Hooks{}); err == nil {
			s.Restore()
			t.Fatal("key mode on a pipe was granted")
		}
	}
	refuse()
	time.Sleep(50 * time.Millisecond)
	before := runtime.NumGoroutine()
	refuse()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("%d goroutines after a refused key mode, want %d", runtime.NumGoroutine(), before)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s, err := StartKeys(nil, Hooks{}); err == nil {
		s.Restore()
		t.Fatal("key mode with no file was granted")
	}
}

// TestStartKeysRefusesOutsideTheForeground holds that a process group the
// terminal does not hold in its foreground is refused, and the terminal is
// left as it was.
func TestStartKeysRefusesOutsideTheForeground(t *testing.T) {
	pinForeground(t, false)
	p := ptytest.Open(t, 80, 24)
	before := attrs(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{})
	if err == nil {
		s.Restore()
		t.Fatal("key mode outside the foreground was granted")
	}
	if !errors.Is(err, errNotForeground) {
		t.Errorf("refused with %v, want errNotForeground", err)
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, before) {
		t.Errorf("a refused key mode changed the terminal: %+v, want %+v", got, before)
	}
}

// TestKeyModeClearsOnlyLineBufferingAndEcho holds the one change key mode
// makes: ICANON and ECHO are cleared, a read returns at the first byte, and
// every other attribute stays, ISIG and OPOST among them.
func TestKeyModeClearsOnlyLineBufferingAndEcho(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := attrs(t, p.Terminal)
	if before.Lflag&syscall.ICANON == 0 || before.Lflag&syscall.ECHO == 0 {
		t.Fatalf("a fresh pseudo-terminal is not in cooked mode: lflag %#x", before.Lflag)
	}
	s, err := StartKeys(p.Terminal, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	got := attrs(t, p.Terminal)
	want := before
	want.Lflag &^= syscall.ICANON | syscall.ECHO
	want.Cc[syscall.VMIN] = 1
	want.Cc[syscall.VTIME] = 0
	if !ptytest.Same(got, want) {
		t.Errorf("key mode left %+v, want %+v", got, want)
	}
	if got.Lflag&syscall.ISIG == 0 {
		t.Errorf("key mode cleared ISIG: lflag %#x", got.Lflag)
	}
	if got.Oflag&syscall.OPOST == 0 {
		t.Errorf("key mode cleared OPOST: oflag %#x", got.Oflag)
	}
}

// TestKeyModeReadsAKeyAtOnceUnechoed holds what key mode is for: a key typed
// is read at once, with no newline after it, and nothing is echoed.
func TestKeyModeReadsAKeyAtOnceUnechoed(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	s, err := StartKeys(p.Terminal, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	got := make(chan byte, 1)
	go func() {
		b := make([]byte, 1)
		if n, _ := p.Terminal.Read(b); n == 1 {
			got <- b[0]
		}
	}()
	p.Type(t, "x")
	select {
	case b := <-got:
		if b != 'x' {
			t.Errorf("read %q, want 'x'", b)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a typed key was not read without a newline")
	}
	if out := p.Settled(t, 200*time.Millisecond); strings.Contains(out, "x") {
		t.Errorf("the key was echoed: the terminal shows %q", out)
	}
}

// TestKeyModeRestoresOnce holds Restore: it puts back exactly the attributes
// it found, and a second call is a no-op that changes nothing set in
// between. SIGTTIN stays ignored, as the session's comment says why.
func TestKeyModeRestoresOnce(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := attrs(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, before) {
		t.Errorf("Restore left %+v, want %+v", got, before)
	}
	if !signal.Ignored(syscall.SIGTTIN) {
		t.Error("after Restore SIGTTIN is not ignored: a background read would no longer be an error")
	}
	changed := before
	changed.Lflag &^= syscall.ECHO
	if err := ptytest.SetAttrs(p.Terminal, changed); err != nil {
		t.Fatal(err)
	}
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, changed) {
		t.Errorf("a second Restore wrote the terminal: %+v, want %+v", got, changed)
	}
}

// TestKeyModeGuardRestoresAndRepanics holds the deferred guard: a panic
// inside the session restores the terminal, then panics on with the same
// value.
func TestKeyModeGuardRestoresAndRepanics(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := attrs(t, p.Terminal)
	var got any
	func() {
		defer func() { got = recover() }()
		s, err := StartKeys(p.Terminal, Hooks{})
		if err != nil {
			t.Fatal(err)
		}
		defer s.Guard()
		panic("inside the key session")
	}()
	if got != "inside the key session" {
		t.Errorf("the guard re-panicked with %v, want the original value", got)
	}
	if after := attrs(t, p.Terminal); !ptytest.Same(after, before) {
		t.Errorf("after the panic the terminal is %+v, want %+v", after, before)
	}
}
