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

// TestWrapHelpKeepsExamplesWhole: a worked example is a command to copy, so
// it is never folded, though the flag lines after it still are.
func TestWrapHelpKeepsExamplesWhole(t *testing.T) {
	example := `  abcd capture admit rdi-1 --grounds "` + strings.Repeat("a widened configuration ", 4) + `"`
	flag := "      --grounds string   " + strings.Repeat("why the proposal is admitted ", 4)
	got := wrapHelp("Examples:\n" + example + "\n\nFlags:\n" + flag)
	if !strings.Contains(got, "\n"+example+"\n") {
		t.Errorf("the example was folded:\n%s", got)
	}
	for _, l := range strings.Split(got, "\n") {
		if l != example && textwidth.Columns(l) > helpWidth {
			t.Errorf("%q is wider than %d", l, helpWidth)
		}
	}
}

// TestWrapProseReflowsAWideParagraph: a paragraph of prose with a line past
// 80 columns is reflowed whole, so no word is left alone on a line; one within
// the width, and an indented or listed block, keep their lines.
func TestWrapProseReflowsAWideParagraph(t *testing.T) {
	wide := strings.Repeat("word ", 15) + "its usage\nline continues here."
	got := wrapProse(wide)
	for _, l := range strings.Split(got, "\n") {
		if textwidth.Columns(l) > helpWidth {
			t.Errorf("%q is wider than %d", l, helpWidth)
		}
		if strings.TrimSpace(l) == "line" {
			t.Errorf("a word was left alone on a line:\n%s", got)
		}
	}
	if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(wide), " ") {
		t.Errorf("the reflow changed the words:\n%s", got)
	}
	for _, keep := range []string{"short line\nanother", "- " + strings.Repeat("item ", 20)} {
		if got := wrapProse(keep); strings.Contains(keep, "short") && got != keep {
			t.Errorf("a block within the width changed: %q", got)
		}
	}
	listed := wrapProse("- " + strings.Repeat("item ", 20) + "\n- next")
	if !strings.Contains(listed, "\n- next") {
		t.Errorf("a list was reflowed into one paragraph:\n%s", listed)
	}
}
