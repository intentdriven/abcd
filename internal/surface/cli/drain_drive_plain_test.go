package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// Where the drive writes plain lines (spc-2611251805244246 step 10,
// "Terminal or plain"): --accessible plain, a pipe, TERM=dumb, TERM unset and
// an input that is another terminal each give the plain fixture byte for
// byte, read no input and enter no key mode, through the window as the drive
// reads it, never pinned.

// countInput counts the key sessions entered and the readers of the
// terminal's answers started, and refuses key mode so no test enters it.
func countInput(t *testing.T) (keys, readers *atomic.Int32) {
	t.Helper()
	keys, readers = &atomic.Int32{}, &atomic.Int32{}
	wasKeys, wasRead := driveStartKeys, readDriveAnswers
	t.Cleanup(func() { driveStartKeys, readDriveAnswers = wasKeys, wasRead })
	driveStartKeys = func(io.Reader, term.Hooks) (driveKeys, error) {
		keys.Add(1)
		return nil, os.ErrPermission
	}
	readDriveAnswers = func(r io.Reader) *driveAnswers {
		readers.Add(1)
		return wasRead(r)
	}
	return keys, readers
}

// replayPlainDrive runs a drive whose loop replays the fixture's events and
// states, with out and in as its output and input.
func replayPlainDrive(t *testing.T, in io.Reader, out io.Writer, args ...string) {
	t.Helper()
	steps := loadDriveSteps(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		for _, s := range steps {
			switch {
			case s.Event != nil:
				o.Event(*s.Event)
			case s.State != nil:
				o.State(*s.State)
			}
		}
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	var errb bytes.Buffer
	if code := run(append([]string{"drain", "--drive", "--yes"}, args...), in, out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s", code, errb.String())
	}
}

// TestDrivePlainLinesWhereNoRegionMayBeDrawn: each way the drive writes plain
// lines gives the plain feed of the fixture byte for byte, and none reads its input or
// enters key mode.
func TestDrivePlainLinesWhereNoRegionMayBeDrawn(t *testing.T) {
	want, err := os.ReadFile(filepath.Join(driveScreenTestdata, "feed.txt"))
	if err != nil {
		t.Fatal(err)
	}
	// The plain look draws its marks in ASCII.
	wantASCII, err := os.ReadFile(filepath.Join(driveScreenTestdata, "feed-ascii.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		term string
		set  bool
		run  func(t *testing.T) string
	}{
		{"accessible plain", "xterm", true, func(t *testing.T) string {
			p := ptytest.Open(t, 80, 24)
			replayPlainDrive(t, p.Terminal, p.Terminal, "--accessible", "plain")
			return p.Settled(t, 200*time.Millisecond)
		}},
		{"a pipe", "xterm", true, func(t *testing.T) string {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { r.Close(); w.Close() })
			var out bytes.Buffer
			replayPlainDrive(t, r, &out)
			return out.String()
		}},
		{"TERM=dumb", "dumb", true, func(t *testing.T) string {
			p := ptytest.Open(t, 80, 24)
			replayPlainDrive(t, p.Terminal, p.Terminal)
			return p.Settled(t, 200*time.Millisecond)
		}},
		{"TERM unset", "", false, func(t *testing.T) string {
			p := ptytest.Open(t, 80, 24)
			replayPlainDrive(t, p.Terminal, p.Terminal)
			return p.Settled(t, 200*time.Millisecond)
		}},
		{"an input that is another terminal", "xterm", true, func(t *testing.T) string {
			p, other := ptytest.Open(t, 80, 24), ptytest.Open(t, 80, 24)
			replayPlainDrive(t, other.Terminal, p.Terminal)
			return p.Settled(t, 200*time.Millisecond)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			driveTerminalEnv(t, false)
			if c.set {
				t.Setenv("TERM", c.term)
			} else {
				t.Setenv("TERM", "")
				os.Unsetenv("TERM")
			}
			keys, readers := countInput(t)
			got := strings.ReplaceAll(c.run(t), "\r\n", "\n")
			want := want
			if c.name == "accessible plain" {
				want = wantASCII
			}
			if !strings.Contains(got, string(want)) {
				t.Fatalf("the plain fixture is not in the output byte for byte:\n%s", got)
			}
			if strings.Contains(got, "\x1b[") {
				t.Fatalf("plain output holds an escape:\n%q", got)
			}
			if k, r := keys.Load(), readers.Load(); k != 0 || r != 0 {
				t.Fatalf("key mode entered %d times and the input read by %d readers", k, r)
			}
		})
	}
}

// driveEscape is one control sequence the drive writes.
var driveEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// widest is the widest row of what was written, its controls taken out.
func widestLineOf(s string) int {
	n := 0
	for _, l := range strings.FieldsFunc(driveEscape.ReplaceAllString(s, ""), func(r rune) bool { return r == '\n' || r == '\r' }) {
		n = max(n, utf8.RuneCountInString(l))
	}
	return n
}

// ptyKeys stands in for key mode on a pseudo-terminal this test process does
// not control: term.StartKeys enters only on the controlling terminal of the
// process's own session, in its foreground, which a test binary's pty is not
// (term's own tests prove the real session from a child they start on one).
// So it does what key mode does to the terminal (line buffering and echo
// off) through the pty's attributes, hands a window-size signal sent to this
// process to the drive's Resized hook as the key session's watcher does, and
// restores the attributes on Restore.
type ptyKeys struct {
	f    *os.File
	was  syscall.Termios
	ch   chan os.Signal
	done chan struct{}
}

func startPtyKeys(t *testing.T, f *os.File, h term.Hooks) (*ptyKeys, error) {
	was, err := ptytest.Attrs(f)
	if err != nil {
		return nil, err
	}
	keys := was
	keys.Lflag &^= syscall.ICANON | syscall.ECHO
	keys.Cc[syscall.VMIN], keys.Cc[syscall.VTIME] = 1, 0
	if err := ptytest.SetAttrs(f, keys); err != nil {
		return nil, err
	}
	k := &ptyKeys{f: f, was: was, ch: make(chan os.Signal, 1), done: make(chan struct{})}
	signal.Notify(k.ch, syscall.SIGWINCH)
	go func() {
		for {
			select {
			case <-k.ch:
				h.Resized()
			case <-k.done:
				return
			}
		}
	}()
	return k, nil
}

func (k *ptyKeys) Restore() error {
	signal.Stop(k.ch)
	close(k.done)
	return ptytest.SetAttrs(k.f, k.was)
}

// TestDriveRegionAtFiftyColumnsInAPseudoTerminalRepaintsOnAResize: at a
// pseudo-terminal of 50 columns, with the window as the drive reads it, the
// region is drawn in place and no row is wider than the window, the drive's
// cursor question is answered through the terminal and read back; once the
// window is widened to 80 and a window-size signal is sent, the region is
// repainted at the new width when the size has held.
func TestDriveRegionAtFiftyColumnsInAPseudoTerminalRepaintsOnAResize(t *testing.T) {
	driveTerminalEnv(t, false)
	t.Setenv("TERM", "xterm")
	countInput(t)
	p := ptytest.Open(t, 50, 24)
	var keys *ptyKeys
	driveStartKeys = func(in io.Reader, h term.Hooks) (driveKeys, error) {
		f, ok := in.(*os.File)
		if !ok {
			return nil, os.ErrInvalid
		}
		k, err := startPtyKeys(t, f, h)
		keys = k
		return k, err
	}
	// The terminal answers each cursor question as a terminal does, from its
	// last row.
	asked := make(chan struct{})
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	go func() {
		answered := 0
		for {
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
			}
			if n := strings.Count(p.Output(), "\x1b[6n"); n > answered {
				answered = n
				_, _ = io.WriteString(p.Master, "\x1b[24;1R")
				if answered == 1 {
					close(asked)
				}
			}
		}
	}()
	wasGap, wasTicks, wasMade := driveDrawGap, driveScreenTicks, driveScreenMade
	t.Cleanup(func() { driveDrawGap, driveScreenTicks, driveScreenMade = wasGap, wasTicks, wasMade })
	driveDrawGap, driveScreenTicks = 0, false
	var scr *driveScreen
	driveScreenMade = func(s *driveScreen, _ io.Writer) { scr = s }
	steps := loadDriveSteps(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	var before, after string
	var readBack int64
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		if scr == nil || !scr.region || keys == nil {
			t.Fatal("no region and key mode were made at a 50-column terminal")
		}
		replay := func(from, to int) {
			for _, s := range steps[from:to] {
				switch {
				case s.Event != nil:
					o.Event(*s.Event)
				case s.State != nil:
					o.State(*s.State)
				}
			}
		}
		start := len(p.Settled(t, 200*time.Millisecond))
		half := len(steps) / 2
		replay(0, half)
		select {
		case <-asked:
		case <-time.After(5 * time.Second):
			t.Fatal("the drive asked the terminal nothing")
		}
		all := p.Settled(t, 200*time.Millisecond)
		before = all[start:]
		readBack = scr.answers.read.Load()
		if err := ptytest.SetSize(p.Terminal, 80, 24); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * 350 * time.Millisecond)
		replay(half, len(steps))
		after = p.Settled(t, 200*time.Millisecond)[len(all):]
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	var errb bytes.Buffer
	if code := run([]string{"drain", "--drive", "--yes"}, p.Terminal, p.Terminal, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s", code, errb.String())
	}
	if readBack < int64(len("\x1b[24;1R")) {
		t.Fatalf("the terminal's answer was not read back (%d bytes)", readBack)
	}
	if !strings.Contains(before, "\x1b[") || !strings.Contains(before, "stop all") {
		t.Fatalf("no region was drawn in place:\n%q", before)
	}
	if n := widestLineOf(before); n > 50 {
		t.Fatalf("a row of %d columns at a 50-column window", n)
	}
	if n := widestLineOf(after); n <= 50 || n > 80 {
		t.Fatalf("after the resize the widest row is %d columns, want the 80-column window's", n)
	}
	if tio, err := ptytest.Attrs(p.Terminal); err != nil || tio.Lflag&syscall.ICANON == 0 {
		t.Fatalf("the terminal's attributes were not restored (%v)", err)
	}
}
