package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// TestFrameDrawsHyperlinksOnlyWhenPainted: a link is a hyperlink only on a
// terminal the colour ladder leaves painted. TERM=dumb, NO_COLOR and
// --no-color each make the frame mono, and a mono frame draws the record
// view's link as words with the URL beneath, with no escape byte at all; off
// a terminal there is no hyperlink either.
func TestFrameDrawsHyperlinksOnlyWhenPainted(t *testing.T) {
	env := func(kv map[string]string) func(string) string {
		return func(k string) string { return kv[k] }
	}
	colour := map[string]string{"TERM": "xterm-256color", "LANG": "en_GB.UTF-8"}
	if f := frameOf(52, true, env(colour), false); !f.Links || f.Mode == term.Mono {
		t.Fatalf("a painted terminal: %+v", f)
	}
	for _, c := range []struct {
		name    string
		env     map[string]string
		tty     bool
		noColor bool
	}{
		{"TERM=dumb", map[string]string{"TERM": "dumb", "LANG": "en_GB.UTF-8"}, true, false},
		{"NO_COLOR", map[string]string{"TERM": "xterm-256color", "NO_COLOR": "1", "LANG": "en_GB.UTF-8"}, true, false},
		{"--no-color", colour, true, true},
		{"a pipe", colour, false, false},
	} {
		f := frameOf(52, c.tty, env(c.env), c.noColor)
		if f.Links || f.Mode != term.Mono {
			t.Errorf("%s: the frame is %+v", c.name, f)
		}
		for _, l := range summary.Render(recordSummary(labRecord(), labWeb), f) {
			if strings.Contains(l, "\x1b") {
				t.Errorf("%s: an escape byte reached the render: %q", c.name, l)
			}
		}
	}
}
