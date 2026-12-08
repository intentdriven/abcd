package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/textwidth"
)

// verbhelp_test.go holds the per-verb help to the CLI output style: every
// visible command's own --help opens with the title block (an empty line,
// `abcd <path>` and a grey `help`, an empty line) and no line of it runs past
// 80 columns, whatever the window.

// verbHelpMaxColumns is the widest a line of a verb's own --help may run.
const verbHelpMaxColumns = 80

// verbHelpAt renders `abcd <args> --help` piped, so plain, in a window cols
// wide.
func verbHelpAt(t *testing.T, cols int, args ...string) string {
	t.Helper()
	t.Setenv("COLUMNS", strconv.Itoa(cols))
	t.Setenv("NO_COLOR", "")
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	help, _ := executedHelp(t, append(args, "--help")...)
	return help
}

// TestEveryVerbHelpKeepsTheStyle walks every visible command and fails on a
// help that does not open with the title block or that has a line over 80
// columns, at 80 and at 52.
func TestEveryVerbHelpKeepsTheStyle(t *testing.T) {
	cmds := visibleCommands(executedTree(NewRootCommand)())[1:]
	if len(cmds) < 50 {
		t.Fatalf("the walk found %d commands; the tree has more", len(cmds))
	}
	for _, c := range cmds {
		path := strings.Fields(c.CommandPath())[1:]
		for _, cols := range []int{80, 52} {
			help := verbHelpAt(t, cols, path...)
			lines := strings.Split(help, "\n")
			want := []string{"", "  " + c.CommandPath() + " help", ""}
			if len(lines) < 3 || lines[0] != want[0] || lines[1] != want[1] || lines[2] != want[2] {
				head := lines
				if len(head) > 3 {
					head = head[:3]
				}
				t.Errorf("%s --help at %d: opens %q, want %q", c.CommandPath(), cols, head, want)
			}
			for _, l := range lines {
				if n := textwidth.Columns(l); n > verbHelpMaxColumns {
					t.Errorf("%s --help at %d: a line runs to %d columns: %q", c.CommandPath(), cols, n, l)
				}
			}
		}
	}
}

// TestModeVerbHelpMatchesItsGolden is one verb's help, plain, at 80 columns:
// the title block, the phrase, the usage, the sub-commands and the flags with
// a short phrase each, and the Run line to `abcd explain mode`.
func TestModeVerbHelpMatchesItsGolden(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "verb-help-mode.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if got := verbHelpAt(t, 80, "mode"); got != string(want) {
		t.Errorf("abcd mode --help differs from testdata/verb-help-mode.golden:\n--- got\n%s--- want\n%s", got, want)
	}
}
