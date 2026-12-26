package ask

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/vttest"
)

// Terminal.Withhold on the arrow-key list, driven on a pseudo-terminal. Every
// typed value here is made up.

const (
	// refusedText and refusedNumber are refused by the child's Withhold.
	refusedText   = "zz-madeup"
	refusedNumber = "7777777"
)

// withholdChild puts one choice with a typed part through the arrow-key list,
// its Withhold refusing text with a '-' or a leading digit. The "record" case
// leaves the answer's record line; every other erases it. It never writes the
// answer itself.
func withholdChild(c string) int {
	t := Terminal{In: os.Stdin, Out: os.Stderr, Getenv: os.Getenv, Mode: term.Mono,
		Roots: layered.Roots{Home: os.Getenv(childHomeEnv)}, Back: true, Erase: c != "withhold:record",
		Above: []string{"  above the question"},
		Withhold: func(typed string) bool {
			return strings.Contains(typed, "-") || typed != "" && typed[0] >= '0' && typed[0] <= '9'
		}}
	term.EnterReadyHook = func() { fmt.Fprint(os.Stderr, enterReady) }
	got, err := t.Put(question.Ask{Questions: []question.Question{{ID: "env", Chip: "Setup",
		Ask:     "Which variable holds the key?",
		Options: []question.Option{{Value: "GOOGLE_API_KEY", Label: "GOOGLE_API_KEY", Meaning: "set in this shell"}},
		Typed:   "Another variable…", Choice: true,
		Later: question.Option{Value: "#back", Label: "Back", Meaning: "the step before"}}}})
	switch {
	case errors.Is(err, ErrInterrupted):
		return 130
	case errors.Is(err, ErrBack):
		fmt.Fprint(os.Stderr, "WENT BACK\r\n")
	case err != nil:
		fmt.Fprintf(os.Stderr, "ERROR %v\r\n", err)
		return 3
	default:
		fmt.Fprintf(os.Stderr, "ANSWERED typed=%v length=%d\r\n", got[0].Typed, len(got[0].Value))
	}
	return 0
}

// typedOn starts the child of case c, types value and waits until the list has
// drawn it.
func typedOn(t *testing.T, c, value string) *child {
	t.Helper()
	ch := startChild(t, c)
	drawn := "filter: " + value
	if isNumber(value) {
		drawn = "number: " + value
	}
	ch.pty.Type(t, value)
	ch.pty.WaitFor(t, 0, drawn, wait)
	return ch
}

// lacksOnScreen fails where the child's window, or what scrolled off it,
// holds value.
func (c *child) lacksOnScreen(t *testing.T, value string) {
	t.Helper()
	out := c.pty.Settled(t, 100*time.Millisecond)
	v := vttest.New(t, 80, 24)
	// The loop erases a line from its margin, so to its end is the whole of
	// it; the bell is the child's own mark.
	fmt.Fprint(v, strings.NewReplacer("\x1b[2K", "\x1b[K", enterReady, "").Replace(out))
	screen := strings.Join(append(v.Scrollback(), v.Screen()...), "\n")
	// A replay that holds neither is no reading of the child's output.
	if !strings.Contains(screen, "above the question") && !strings.Contains(screen, "ANSWERED") && !strings.Contains(screen, "WENT BACK") {
		t.Fatalf("the screen holds neither the question nor how it ended:\n%s", screen)
	}
	if strings.Contains(screen, value) {
		t.Errorf("the screen still holds the typed value:\n%s", screen)
	}
}

// exits holds the child to exit status want.
func (c *child) exits(t *testing.T, want int) {
	t.Helper()
	if ws := c.exit(t); !ws.Exited() || ws.ExitStatus() != want {
		t.Errorf("wait status %v, want exit %d; the terminal shows:\n%q", ws, want, c.pty.Output())
	}
}

func TestWithholdOnTheArrowList(t *testing.T) {
	t.Run("answered", func(t *testing.T) {
		c := typedOn(t, "withhold", refusedText)
		c.pty.Type(t, "\r")
		c.pty.WaitFor(t, 0, "ANSWERED typed=true length=9", wait)
		c.exits(t, 0)
		c.lacksOnScreen(t, refusedText)
	})
	t.Run("answered, not erased", func(t *testing.T) {
		c := typedOn(t, "withhold:record", refusedText)
		c.pty.Type(t, "\r")
		c.pty.WaitFor(t, 0, "ANSWERED typed=true length=9", wait)
		c.exits(t, 0)
		c.lacksOnScreen(t, refusedText)
	})
	t.Run("a number ENTER refuses", func(t *testing.T) {
		c := typedOn(t, "withhold", refusedNumber)
		c.pty.Type(t, "\r")
		c.pty.WaitFor(t, 0, "there is no such number", wait)
		c.lacksOnScreen(t, refusedNumber)
		c.pty.Type(t, "\x03")
		c.exits(t, 130)
	})
	t.Run("back", func(t *testing.T) {
		c := typedOn(t, "withhold", refusedText)
		mark := len(c.pty.Output())
		// The first ESC clears what is typed, the second goes back.
		c.pty.Type(t, "\x1b")
		c.pty.WaitFor(t, mark, "GOOGLE_API_KEY", wait)
		c.pty.Type(t, "\x1b")
		c.pty.WaitFor(t, mark, "WENT BACK", wait)
		c.exits(t, 0)
		c.lacksOnScreen(t, refusedText)
	})
	for kind, value := range map[string]string{"text": refusedText, "digits": refusedNumber} {
		t.Run("Ctrl-C, "+kind, func(t *testing.T) {
			c := typedOn(t, "withhold", value)
			c.pty.Type(t, "\x03")
			c.exits(t, 130)
			c.lacksOnScreen(t, value)
		})
		for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
			t.Run(fmt.Sprintf("%v from outside, %s", sig, kind), func(t *testing.T) {
				c := typedOn(t, "withhold", value)
				if err := c.cmd.Process.Signal(sig); err != nil {
					t.Fatal(err)
				}
				if ws := c.exit(t); !ws.Signaled() || ws.Signal() != sig {
					t.Errorf("wait status %v, want the process ended by %v", ws, sig)
				}
				c.lacksOnScreen(t, value)
			})
		}
		t.Run("Ctrl-Z, "+kind, func(t *testing.T) {
			c := typedOn(t, "withhold", value)
			c.pty.Type(t, "\x1a")
			c.stopped(t, "after Ctrl-Z")
			c.lacksOnScreen(t, value)
			mark := len(c.pty.Output())
			c.continued(t, mark, "Which variable holds the key?", c.cmd.Process.Signal)
			c.pty.Type(t, "\x03")
			c.exits(t, 130)
			c.lacksOnScreen(t, value)
		})
	}
}
