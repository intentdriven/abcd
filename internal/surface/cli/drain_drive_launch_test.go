package cli

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/term"
)

// keysApartPause is the pause before each key keysApart hands: far longer
// than term.EnterDebounce, so a stalled test process still reads each key as
// typed at the question, never ahead of it.
const keysApartPause = 10 * drivekeys.EscWait

// keysApart is a terminal's input typed a key at a time: each Read hands the
// next key, after keysApartPause, so no two keys read as typed together; once they are spent it blocks until the test ends, as a
// terminal nobody types at does.
type keysApart struct {
	keys [][]byte
	mu   sync.Mutex
	end  chan struct{}
	// ahead is set where the first key was typed as the question appeared: it
	// is read sooner than an approval takes a key.
	ahead bool
}

func newKeysApart(t *testing.T, keys ...string) *keysApart {
	k := &keysApart{end: make(chan struct{})}
	for _, key := range keys {
		k.keys = append(k.keys, []byte(key))
	}
	t.Cleanup(func() { close(k.end) })
	return k
}

func (k *keysApart) Read(p []byte) (int, error) {
	k.mu.Lock()
	if len(k.keys) == 0 {
		k.mu.Unlock()
		<-k.end
		return 0, io.EOF
	}
	key := k.keys[0]
	k.keys = k.keys[1:]
	ahead := k.ahead
	k.ahead = false
	k.mu.Unlock()
	pause := keysApartPause
	if ahead {
		pause = term.EnterDebounce / 2
	}
	select {
	case <-time.After(pause):
	case <-k.end:
		return 0, io.EOF
	}
	return copy(p, key), nil
}

// Where the start reads keys, its question is one line of keys under the
// plan, ESC first: ESC cancels, y starts, ? shows the full plan and the keys
// again, n cancels unlisted, and any other key does nothing. No typed
// question is asked.
func TestDriveStartAsksWithKeysWhereItReadsThem(t *testing.T) {
	for _, c := range []struct {
		name  string
		keys  []string
		calls int
		plans int
	}{
		{"ESC cancels", []string{"x", "?", "\x1b"}, 0, 1},
		{"y starts", []string{"j", "y"}, 1, 0},
		{"n cancels", []string{"n"}, 0, 0},
		// A y typed as the question appeared is no answer to it.
		{"typed ahead", []string{"y", "\x1b"}, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			driveTerminalEnv(t, false)
			pinDriveWindow(t, 80)
			keys := recordKeyMode(t)
			// The terminal's unread input is discarded once, with key mode
			// standing, before any key is read.
			var flushes, flushedInKeys atomic.Int32
			wasFlush := driveFlushInput
			t.Cleanup(func() { driveFlushInput = wasFlush })
			driveFlushInput = func(io.Reader) error {
				flushes.Add(1)
				if keys.starts.Load() > keys.restores.Load() {
					flushedInKeys.Add(1)
				}
				return nil
			}
			input := newKeysApart(t, c.keys...)
			input.ahead = c.name == "typed ahead"
			wasInput := driveAnswerInput
			t.Cleanup(func() { driveAnswerInput = wasInput })
			driveAnswerInput = func(io.Reader) io.Reader { return input }
			out, err := runCLIPipedStdin(t, "", "drain", "--drive")
			if err != nil {
				t.Fatalf("drive: %v\n%s", err, out)
			}
			text := driveEscape.ReplaceAllString(string(out), "")
			if strings.Contains(text, "Start?") {
				t.Errorf("a start that reads keys asks a typed question:\n%s", text)
			}
			if got := strings.Count(text, "  ESC cancel   y start   ? plan"); got != c.plans+1 {
				t.Errorf("the key line is drawn %d times, want %d:\n%s", got, c.plans+1, text)
			}
			if got := strings.Count(text, "\n  cap:"); got != c.plans {
				t.Errorf("the full plan is shown %d times, want %d:\n%s", got, c.plans, text)
			}
			if w.terminalCalls != c.calls {
				t.Fatalf("%s: the drive started %d times, want %d", c.name, w.terminalCalls, c.calls)
			}
			if keys.starts.Load() == 0 || keys.restores.Load() < keys.starts.Load() {
				t.Errorf("key mode entered %d times and ended %d", keys.starts.Load(), keys.restores.Load())
			}
			if flushes.Load() != 1 || flushedInKeys.Load() != 1 {
				t.Errorf("the input was flushed %d times, %d of them in key mode; want once, in key mode", flushes.Load(), flushedInKeys.Load())
			}
		})
	}
}

// An interrupt or a termination while the start's key line waits (the start's
// context ends) cancels the start: the key line goes, key mode ends, and
// nothing is started, rather than the terminal being left in key mode for a
// second signal to kill the process over.
func TestAnInterruptAtTheStartsKeyLineCancelsAndRestoresTheTerminal(t *testing.T) {
	keys := recordKeyMode(t)
	wasFlush := driveFlushInput
	t.Cleanup(func() { driveFlushInput = wasFlush })
	driveFlushInput = func(io.Reader) error { return nil }
	input := newKeysApart(t)
	wasInput := driveAnswerInput
	t.Cleanup(func() { driveAnswerInput = wasInput })
	driveAnswerInput = func(io.Reader) io.Reader { return input }
	starting, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out, errOut bytes.Buffer
	frame := drivescreen.Frame{Cols: 80, Rows: 24, UTF8: true}
	type answer struct{ yes, asked bool }
	done := make(chan answer, 1)
	go func() {
		yes, asked := driveAskKeys(starting, &out, strings.NewReader(""), &errOut, frame, drivescreen.Plan{})
		done <- answer{yes, asked}
	}()
	time.Sleep(2 * term.EnterDebounce)
	cancel()
	select {
	case a := <-done:
		if a.yes || !a.asked {
			t.Errorf("the interrupted question answered yes %v, asked %v; want a no that was asked", a.yes, a.asked)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the key line still waits after the start's context ended")
	}
	if !strings.HasSuffix(out.String(), driveKeysLineGone) {
		t.Errorf("the key line was left on the screen: %q", out.String())
	}
	if keys.starts.Load() != 1 || keys.restores.Load() < keys.starts.Load() {
		t.Errorf("key mode entered %d times and ended %d", keys.starts.Load(), keys.restores.Load())
	}
}

// Where what waits at the terminal cannot be cleared, the start is declined
// with no key read, a line says so, and key mode ends.
func TestTheStartIsDeclinedWhereTheInputCannotBeCleared(t *testing.T) {
	keys := recordKeyMode(t)
	wasFlush := driveFlushInput
	t.Cleanup(func() { driveFlushInput = wasFlush })
	driveFlushInput = func(io.Reader) error { return io.ErrClosedPipe }
	var out, errOut bytes.Buffer
	yes, asked := driveAskKeys(context.Background(), &out, strings.NewReader("y"), &errOut, drivescreen.Frame{Cols: 80, Rows: 24, UTF8: true}, drivescreen.Plan{})
	if yes || !asked || !strings.Contains(errOut.String(), "could not be cleared") {
		t.Errorf("yes %v, asked %v, and it said %q", yes, asked, errOut.String())
	}
	if keys.restores.Load() < keys.starts.Load() {
		t.Error("key mode was left on")
	}
}
