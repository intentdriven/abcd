package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/textwidth"
)

// TestVerbHelpFitsEightyColumns: a verb's help, which a bare group verb no
// longer prints but --help still does, folds every line within 80 columns,
// the global --json flag's description (once 242 columns) under its column.
func TestVerbHelpFitsEightyColumns(t *testing.T) {
	for _, path := range [][]string{{"docs"}, {"history"}, {"guard"}, {"disembark"}, {"scribe"}, {"ideate"}, {"history", "staged"}} {
		help := helpOf(t, NewRootCommand, path)
		for _, l := range strings.Split(help, "\n") {
			if w := textwidth.Columns(l); w > helpWidth {
				t.Errorf("abcd %s --help: %d columns: %q", strings.Join(path, " "), w, l)
			}
		}
		if !strings.Contains(help, "\n                            {\"abcd\":\"error\"") {
			t.Errorf("abcd %s --help does not fold the --json flag under its description:\n%s", strings.Join(path, " "), help)
		}
	}
}

// TestWrapHelpLine: a line within the width is left alone; a wider one folds
// at a word, its continuations under an entry's description, or under its own
// indent when it has no entry column.
func TestWrapHelpLine(t *testing.T) {
	for _, tc := range []struct {
		line  string
		width int
		want  []string
	}{
		{"short", 20, []string{"short"}},
		{"  cite    one two three four", 20, []string{"  cite    one two", "          three four"}},
		{"  plain words that run past", 14, []string{"  plain words", "  that run", "  past"}},
		{"unbreakableword more", 8, []string{"unbreakableword", "more"}},
	} {
		got := wrapHelpLine(tc.line, tc.width)
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("wrapHelpLine(%q, %d) = %q, want %q", tc.line, tc.width, got, tc.want)
		}
	}
}
