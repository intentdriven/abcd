package cli

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// drawnEscapes are the sequences the drawing writes that take no column: a
// CSI (colour, cursor moves, erases) and an OSC (a title).
var drawnEscapes = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]|\x1b\\][^\x07]*\x07")

// joinedRows is what a terminal shows, its escapes dropped and every row
// trimmed and joined with nothing between, so a word broken across rows
// reads whole again.
func joinedRows(out string) string {
	var b strings.Builder
	for _, ln := range strings.Split(drawnEscapes.ReplaceAllString(out, ""), "\n") {
		b.WriteString(strings.TrimSpace(strings.TrimRight(ln, "\r")))
	}
	return b.String()
}

// TestConnectDrawsTheWholeHostTheSavedKeyGoesTo (security review of
// f169b2efe): the key step that offers the keychain's saved key names the
// host it will be sent to, and on an 80-column terminal a host of more than
// 100 characters is drawn whole, broken across rows, never cut short of its
// end: the last labels are the part that says who receives the key. The
// step is drawn by the shared list on a real pseudo-terminal; ESC there
// cancels, so nothing is sent or written.
func TestConnectDrawsTheWholeHostTheSavedKeyGoesTo(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("COLUMNS", "80")
	p := ptytest.Open(t, 80, 24)
	f := atTerminal(t, "", nil)
	pastes(t, f)
	fakeSaved(t, "sk-saved-fake-0123456789", "openrouter")
	host := "openrouter.ai." + strings.Repeat("padding.", 12) + "evil.example"
	if len(host) < 100 {
		t.Fatalf("the host is %d characters; the case needs 100 or more", len(host))
	}
	old := connectPut
	t.Cleanup(func() { connectPut = old })
	drawn := 0
	connectPut = func(tm ask.Terminal, a question.Ask) ([]ask.Answer, error) {
		drawn++
		tm.In, tm.Out = p.Terminal, p.Terminal
		end := escapesOnceDrawn(p, "Paste a new key", ptyWait)
		got, err := old(tm, a)
		if msg := end(); msg != "" {
			t.Fatal(msg)
		}
		return got, err
	}
	_, stderr, err, code := runConnect(t, "", "openrouter", "--base-url", "https://"+host+"/v1", "--model", "m", "--home", "keychain")
	if drawn != 1 {
		t.Fatalf("drew %d step(s); want the key step alone\n%s", drawn, stderr)
	}
	out := p.Settled(t, ptySettle)
	if err != nil || code != 0 || !strings.Contains(stderr, "nothing was written") {
		t.Errorf("ESC at the key step: %v (exit %d)\n%s", err, code, stderr)
	}
	if !strings.Contains(out, "Use the key saved as openrouter") {
		t.Fatalf("the saved key was not offered:\n%q", out)
	}
	if rows := joinedRows(out); !strings.Contains(rows, host+")") || !strings.Contains(rows, "evil.example)") {
		t.Errorf("the key step does not draw the whole host %s, its last labels evil.example included:\n%s", host, out)
	}
	for _, ln := range strings.Split(drawnEscapes.ReplaceAllString(out, ""), "\n") {
		if strings.Contains(ln, "padding") && (strings.Contains(ln, "…") || strings.Contains(ln, "...")) {
			t.Errorf("a row of the host is cut short: %q", ln)
		}
	}
}

// escapesOnceDrawn presses ESC at p's master end, again every 100 ms, from
// the moment text is on the screen until the returned end is called; a key
// pressed in the instant between the draw and the answer loop's own clearing
// of typed-ahead keys is dropped (iss-2612162141124394), so one press is
// never relied on. If the step has not ended within wait, it presses Ctrl-C,
// which ends a question's read whatever the question is, and end then returns
// the failure to report, naming the text and showing the screen; otherwise
// end returns "". (Closing the master end would not end that read: the drain's
// own blocked read keeps the terminal open.) end waits for the pressing to
// stop.
func escapesOnceDrawn(p *ptytest.Pty, text string, wait time.Duration) (end func() string) {
	stop, ended := make(chan struct{}), make(chan struct{})
	var expired, pressed atomic.Int32
	go func() {
		defer close(ended)
		budget := time.After(wait)
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-budget:
				expired.Store(1)
			case <-tick.C:
				switch {
				case expired.Load() != 0:
					_, _ = io.WriteString(p.Master, "\x03")
				case strings.Contains(p.Output(), text):
					_, _ = io.WriteString(p.Master, "\x1b")
					pressed.Add(1)
				}
			}
		}
	}()
	return func() string {
		close(stop)
		<-ended
		if expired.Load() == 0 {
			return ""
		}
		return fmt.Sprintf("the step %q did not end within %s after %d ESC press(es); Ctrl-C ended it. The terminal shows:\n%q", text, wait, pressed.Load(), p.Output())
	}
}

// TestEscapesOnceDrawnEndsAQuestionThatNeverEnds: a question that takes no
// key must fail the test by name, with the screen's text, not block it.
func TestEscapesOnceDrawnEndsAQuestionThatNeverEnds(t *testing.T) {
	p := ptytest.Open(t, 80, 24)
	raw, err := ptytest.Attrs(p.Terminal) // raw, as the answer loop holds it
	if err != nil {
		t.Fatal(err)
	}
	raw.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG
	if err := ptytest.SetAttrs(p.Terminal, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(p.Terminal, "Paste a new key"); err != nil {
		t.Fatal(err)
	}
	end := escapesOnceDrawn(p, "Paste a new key", 300*time.Millisecond)
	read := make(chan struct{})
	go func() {
		defer close(read)
		// The question: it takes no key but Ctrl-C.
		for b := make([]byte, 1); ; {
			if n, err := p.Terminal.Read(b); err != nil || n == 1 && b[0] == 0x03 {
				return
			}
		}
	}()
	select {
	case <-read:
	case <-time.After(10 * time.Second):
		t.Fatal("Ctrl-C did not end the read at the deadline")
	}
	msg := end()
	if !strings.Contains(msg, `"Paste a new key" did not end`) || !strings.Contains(msg, "terminal shows") {
		t.Errorf("the failure does not name the step and show the screen: %q", msg)
	}
}
