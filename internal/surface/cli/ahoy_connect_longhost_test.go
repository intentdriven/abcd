package cli

import (
	"io"
	"regexp"
	"strings"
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
		stop := make(chan struct{})
		defer close(stop)
		go func() {
			// ESC once the step is on screen: a key typed before the
			// question is drawn is dropped as typed ahead.
			deadline := time.Now().Add(ptyWait)
			for !strings.Contains(p.Output(), "Paste a new key") {
				select {
				case <-stop:
					return
				case <-time.After(10 * time.Millisecond):
				}
				if time.Now().After(deadline) {
					return
				}
			}
			_, _ = io.WriteString(p.Master, "\x1b")
		}()
		return old(tm, a)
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
