package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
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
// lines gives the plain fixture byte for byte, and none reads its input or
// enters key mode.
func TestDrivePlainLinesWhereNoRegionMayBeDrawn(t *testing.T) {
	want, err := os.ReadFile(filepath.Join(driveScreenTestdata, "plain.txt"))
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
func widest(s string) int {
	n := 0
	for _, l := range strings.FieldsFunc(driveEscape.ReplaceAllString(s, ""), func(r rune) bool { return r == '\n' || r == '\r' }) {
		n = max(n, utf8.RuneCountInString(l))
	}
	return n
}

// TestDriveRegionAtFiftyColumnsInAPseudoTerminalRepaintsOnAResize: at a
// pseudo-terminal of 50 columns, with the window as the drive reads it, the
// region is drawn in place and no row is wider than the window; once the
// window is widened to 80 and the size has held, the region is repainted at
// the new width.
func TestDriveRegionAtFiftyColumnsInAPseudoTerminalRepaintsOnAResize(t *testing.T) {
	driveTerminalEnv(t, false)
	t.Setenv("TERM", "xterm")
	countInput(t)
	p := ptytest.Open(t, 50, 24)
	wasGap, wasTicks, wasMade := driveDrawGap, driveScreenTicks, driveScreenMade
	t.Cleanup(func() { driveDrawGap, driveScreenTicks, driveScreenMade = wasGap, wasTicks, wasMade })
	driveDrawGap, driveScreenTicks = 0, false
	var scr *driveScreen
	driveScreenMade = func(s *driveScreen, _ io.Writer) { scr = s }
	steps := loadDriveSteps(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	var before, after string
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		if scr == nil || !scr.region {
			t.Fatal("no region was made at a 50-column terminal")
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
		all := p.Settled(t, 200*time.Millisecond)
		before = all[start:]
		if err := ptytest.SetSize(p.Terminal, 80, 24); err != nil {
			t.Fatal(err)
		}
		scr.resized()
		time.Sleep(3 * 350 * time.Millisecond)
		replay(half, len(steps))
		after = p.Settled(t, 200*time.Millisecond)[len(all):]
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	var errb bytes.Buffer
	if code := run([]string{"drain", "--drive", "--yes"}, p.Terminal, p.Terminal, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s", code, errb.String())
	}
	if !strings.Contains(before, "\x1b[") || !strings.Contains(before, "C-c") {
		t.Fatalf("no region was drawn in place:\n%q", before)
	}
	if n := widest(before); n > 50 {
		t.Fatalf("a row of %d columns at a 50-column window", n)
	}
	if n := widest(after); n <= 50 || n > 80 {
		t.Fatalf("after the resize the widest row is %d columns, want the 80-column window's", n)
	}
}
