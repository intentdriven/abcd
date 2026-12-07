package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// roothelp_test.go holds iss-2612071542595793: `abcd --help` is drawn in the
// CLI output style (a title, one line on what abcd is, the usage, the person's
// groups with one short phrase per verb, short flag help, and the two lines
// that lead to the long text), within 52 columns, while the full sentences and
// the root's long prose stay behind `abcd --help --agent`.

// rootHelpAt renders `abcd --help` in a window cols wide, piped, so plain.
func rootHelpAt(t *testing.T, cols int, args ...string) string {
	t.Helper()
	t.Setenv("COLUMNS", strconv.Itoa(cols))
	t.Setenv("NO_COLOR", "")
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	help, _ := executedHelp(t, append([]string{"--help"}, args...)...)
	return help
}

// TestRootHelpMatchesItsGolden is the root help, plain, at 52 and at 80
// columns: one drawing, since the style draws at most 52 columns whatever the
// window.
func TestRootHelpMatchesItsGolden(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "root-help.golden"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cols := range []int{52, 80} {
		if got := rootHelpAt(t, cols); got != string(want) {
			t.Errorf("abcd --help at %d columns differs from testdata/root-help.golden:\n--- got\n%s--- want\n%s", cols, got, want)
		}
	}
}

// TestRootHelpNeverRunsPastTheWindow holds every line within the window, down
// to a narrow one: a phrase is cut with an ellipsis, never wrapped.
func TestRootHelpNeverRunsPastTheWindow(t *testing.T) {
	for _, cols := range []int{80, 52, 40} {
		help := rootHelpAt(t, cols)
		for _, line := range strings.Split(help, "\n") {
			if n := textwidth.Columns(line); n > min(cols, 52) {
				t.Errorf("at %d columns a line runs to %d: %q", cols, n, line)
			}
		}
	}
}

// TestRootHelpKeepsTheLongTextBehindAgent is the other half: the full sentence
// of every person's verb, the root's own sentence and its long prose, and the
// full flag help are all in `abcd --help --agent`, and none of them is in the
// plain help.
func TestRootHelpKeepsTheLongTextBehindAgent(t *testing.T) {
	plain := rootHelpAt(t, 80)
	agent := rootHelpAt(t, 80, "--agent")
	root := NewRootCommand()
	long := []string{strings.TrimSpace(root.Short), "superseded_root", "sixteen-digit stamp"}
	for _, sub := range root.Commands() {
		if helpBlock(sub) == blockPeople && sub.Short != "" {
			long = append(long, sub.Short)
		}
	}
	long = append(long, root.Flags().Lookup("json").Usage)
	for _, s := range long {
		if !strings.Contains(agent, s) {
			t.Errorf("abcd --help --agent lost %q", s)
		}
		if strings.Contains(plain, s) {
			t.Errorf("abcd --help still carries %q", s)
		}
	}
}

// TestEveryListedVerbAndFlagHasAPhrase fails on a person's verb or a root flag
// added with no short phrase, so the plain help never falls back to a sentence.
func TestEveryListedVerbAndFlagHasAPhrase(t *testing.T) {
	_, root := executedHelp(t, "--help")
	for _, sub := range root.Commands() {
		if listed(sub) && helpBlock(sub) == blockPeople {
			if _, ok := helpPhrase(sub); !ok {
				t.Errorf("abcd %s is in the person's groups with no help phrase", sub.Name())
			}
		}
	}
	for _, path := range surface.PhrasePathsForTest() {
		cmd := findByPath(root, strings.Fields(path)[1:])
		if cmd == nil || !listed(cmd) || helpBlock(cmd) != blockPeople {
			t.Errorf("the manifest has a help phrase for %q, which the person's groups do not list", path)
		}
	}
	for _, name := range rootFlagNames(root) {
		if _, ok := rootFlagPhrases[name]; !ok {
			t.Errorf("--%s has no help phrase in rootFlagPhrases", name)
		}
	}
	for name := range rootFlagPhrases {
		if root.LocalFlags().Lookup(name) == nil {
			t.Errorf("rootFlagPhrases names --%s, which the root does not declare", name)
		}
	}
}
