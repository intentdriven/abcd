package cli

import (
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// keysApart is a terminal's input typed a key at a time: each Read hands the
// next key, after a pause longer than drivekeys.EscWait, so no two keys read
// as typed together; once they are spent it blocks until the test ends, as a
// terminal nobody types at does.
type keysApart struct {
	keys [][]byte
	mu   sync.Mutex
	end  chan struct{}
	// ahead is set where the first key was typed ahead of the question: it
	// is read at once.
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
	if ahead {
		return copy(p, key), nil
	}
	select {
	case <-time.After(3 * drivekeys.EscWait):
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
		// A y typed before the question appeared is no answer to it.
		{"typed ahead", []string{"y", "\x1b"}, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			withTerminal(t)
			driveTerminalEnv(t, false)
			pinDriveWindow(t, 80)
			keys := recordKeyMode(t)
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
		})
	}
}
