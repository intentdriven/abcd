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

// controlsOn is a's attributes with output flow control and the extended
// input characters switched on, as a fresh terminal has them, so a test of
// PassControls starts from what it switches off whatever the platform's
// default.
func controlsOn(t *testing.T, f *os.File) syscall.Termios {
	t.Helper()
	a := attrs(t, f)
	a.Iflag |= syscall.IXON
	a.Lflag |= syscall.IEXTEN
	if err := ptytest.SetAttrs(f, a); err != nil {
		t.Fatal(err)
	}
	return attrs(t, f)
}

// TestKeyModePassingControlsAlsoClearsFlowControlAndExtendedInput holds the
// drive's key mode (spc-2611251808081374, "The key mode"): PassControls also
// clears IXON and IEXTEN, so C-s, C-q, C-v and C-o reach the program, and
// changes nothing else; ISIG and OPOST stay, and Restore puts back exactly
// what it found.
func TestKeyModePassingControlsAlsoClearsFlowControlAndExtendedInput(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := controlsOn(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{}, PassControls)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	got := attrs(t, p.Terminal)
	want := before
	want.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.IEXTEN
	want.Iflag &^= syscall.IXON
	want.Cc[syscall.VMIN] = 1
	want.Cc[syscall.VTIME] = 0
	if !ptytest.Same(got, want) {
		t.Errorf("key mode passing the controls left %+v, want %+v", got, want)
	}
	if got.Lflag&syscall.ISIG == 0 {
		t.Errorf("key mode passing the controls cleared ISIG: lflag %#x", got.Lflag)
	}
	if got.Oflag&syscall.OPOST == 0 {
		t.Errorf("key mode passing the controls cleared OPOST: oflag %#x", got.Oflag)
	}
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, before) {
		t.Errorf("Restore left %+v, want %+v", got, before)
	}
}

// TestKeyModeWithoutPassControlsKeepsFlowControl holds the existing call
// shape: a session started without the option leaves IXON and IEXTEN as it
// found them.
func TestKeyModeWithoutPassControlsKeepsFlowControl(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := controlsOn(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	got := attrs(t, p.Terminal)
	if got.Iflag&syscall.IXON != before.Iflag&syscall.IXON || got.Lflag&syscall.IEXTEN != before.Lflag&syscall.IEXTEN {
		t.Errorf("key mode without the option changed IXON or IEXTEN: iflag %#x lflag %#x", got.Iflag, got.Lflag)
	}
}

// TestKeyModePassingControlsReadsTheControlKeysAndKeepsOutputFlowing holds
// what the option is for: C-s, C-q, C-v and C-o typed at the terminal are
// read as keys, none swallowed by the terminal, and the output is not frozen
// by the C-s.
func TestKeyModePassingControlsReadsTheControlKeysAndKeepsOutputFlowing(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	controlsOn(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{}, PassControls)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	const typed = "\x13\x11\x16\x0fx"
	got := readThrough(p.Terminal, 'x')
	p.Type(t, "\x13")
	p.Type(t, "\x11")
	p.Type(t, "\x16")
	p.Type(t, "\x0f")
	p.Type(t, "x")
	select {
	case r := <-got:
		if r != typed {
			t.Errorf("read %q, want %q: a control key was swallowed by the terminal", r, typed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the typed keys were not all read")
	}
	// A C-s with flow control on would stop the output here, until a C-q.
	again := readThrough(p.Terminal, 0x13)
	p.Type(t, "\x13")
	select {
	case r := <-again:
		if r != "\x13" {
			t.Fatalf("read %q, want the second C-s", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second C-s was not read")
	}
	off := len(p.Output())
	if _, err := p.Terminal.WriteString("still flowing\r\n"); err != nil {
		t.Fatal(err)
	}
	p.WaitFor(t, off, "still flowing", 5*time.Second)
}

// TestKeyModeResumePassesTheControlsAgain holds that the option outlives a
// suspend: entering key mode again after a stop clears IXON and IEXTEN again.
func TestKeyModeResumePassesTheControlsAgain(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := controlsOn(t, p.Terminal)
	s, err := StartKeys(p.Terminal, Hooks{}, PassControls)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	inKeys := attrs(t, p.Terminal)
	// A stop puts the terminal back as found, as KeySession.stop does
	// before it stops the process.
	s.mu.Lock()
	if _, err := s.put(s.orig); err != nil {
		s.mu.Unlock()
		t.Fatal(err)
	}
	s.suspended = true
	s.mu.Unlock()
	if got := attrs(t, p.Terminal); !ptytest.Same(got, before) {
		t.Fatalf("the stand-in stop left %+v, want %+v", got, before)
	}
	if !s.resume() {
		t.Fatal("resume entered no key mode")
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, inKeys) {
		t.Errorf("after a resume the terminal is %+v, want %+v", got, inKeys)
	}
}

// readThrough reads f on a goroutine until a read ends with the byte last,
// or fails, and sends what it read.
func readThrough(f *os.File, last byte) <-chan string {
	got := make(chan string, 1)
	go func() {
		var read []byte
		b := make([]byte, 16)
		for {
			n, err := f.Read(b)
			read = append(read, b[:n]...)
			if err != nil || n > 0 && b[n-1] == last {
				break
			}
		}
		got <- string(read)
	}()
	return got
}

// NoSuspend switches the suspend character off while key mode stands, so
// Ctrl-Z makes no signal, and Restore puts the terminal back exactly as found;
// a session without it leaves the character alone.
func TestKeyModeNoSuspendSwitchesTheSuspendCharacterOff(t *testing.T) {
	pinForeground(t, true)
	p := ptytest.Open(t, 80, 24)
	before := attrs(t, p.Terminal)
	if before.Cc[syscall.VSUSP] == vdisable {
		t.Skip("the terminal starts with no suspend character")
	}
	plain, err := StartKeys(p.Terminal, Hooks{})
	if err != nil {
		t.Fatal(err)
	}
	if got := attrs(t, p.Terminal).Cc[syscall.VSUSP]; got != before.Cc[syscall.VSUSP] {
		t.Errorf("key mode without NoSuspend changed the suspend character to %#x", got)
	}
	if err := plain.Restore(); err != nil {
		t.Fatal(err)
	}
	s, err := StartKeys(p.Terminal, Hooks{}, NoSuspend)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Guard()
	if got := attrs(t, p.Terminal).Cc[syscall.VSUSP]; got != vdisable {
		t.Errorf("the suspend character is %#x under NoSuspend, want it off", got)
	}
	if attrs(t, p.Terminal).Lflag&syscall.ISIG == 0 {
		t.Error("NoSuspend cleared ISIG: Ctrl-C would no longer interrupt")
	}
	if err := s.Restore(); err != nil {
		t.Fatal(err)
	}
	if got := attrs(t, p.Terminal); !ptytest.Same(got, before) {
		t.Errorf("Restore left %+v, want %+v", got, before)
	}
}
