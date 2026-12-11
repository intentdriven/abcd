package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/docfidelity"
	"github.com/intentdriven/abcd/internal/core/history"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// updateBare rewrites the bare group verbs' golden renders under
// testdata/barestate, when ABCD_UPDATE_BARE is set: an environment variable
// rather than a flag, so the run stays one the load gate counts as narrow.
var updateBare = os.Getenv("ABCD_UPDATE_BARE") != ""

// bareCases is every bare group verb's state in the shapes it takes, as the
// model the verb draws.
func bareCases() map[string]summary.Model {
	return map[string]summary.Model{
		"docs": docsModel(docsState{Citations: &docsCitations{Cited: 415, Owed: 7, Broken: 2},
			Fidelity: true, Surfaces: 236, Uncovered: 3, Review: docfidelity.ReviewStale}),
		"docs-current": docsModel(docsState{Citations: &docsCitations{Cited: 51},
			Fidelity: true, Surfaces: 236, Review: docfidelity.ReviewMatch}),
		"docs-outside":  docsModel(docsState{OutsideRepo: true}),
		"history":       historyModel(history.Peek{Stored: 4054, Staged: 5, Pending: 1, Quarantined: 2, Overdue: 1}, true),
		"history-all":   historyModel(history.Peek{Stored: 4054}, true),
		"session":       sessionModel(sessionState{Where: "local", Answered: true, App: true}),
		"session-new":   sessionModel(sessionState{}),
		"session-cloud": sessionModel(sessionState{Where: "cloud", Answered: true}),
		"scribe":        scribeModel(scribeState{Runs: 2, Answered: 30, Waiting: 12}),
		"scribe-none":   scribeModel(scribeState{}),
		"guard":         guardModel(guardState{Refused: 68, Warned: 9}),
		"guard-off":     guardModel(guardState{Refused: 68, Warned: 9, Disabled: true, LayerDropped: true}),
		"ideate":        ideateModel(ideateState{Private: 23, Public: 5}),
		"identity":      identityModel(identityState{Recorded: true, InStep: 5, Adrift: 1, Absent: 1}),
		"identity-new":  identityModel(identityState{}),
		"embark":        embarkModel(),
		"disembark":     disembarkModel(),
	}
}

// bareGolden compares lines with testdata/barestate/<name>.golden, or rewrites
// it under ABCD_UPDATE_BARE. An escape byte is written as \e.
func bareGolden(t *testing.T, name string, lines []string) {
	t.Helper()
	p := filepath.Join("testdata", "barestate", name+".golden")
	got := strings.ReplaceAll(strings.Join(lines, "\n")+"\n", "\x1b", `\e`)
	if updateBare {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run with ABCD_UPDATE_BARE=1 to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from its golden:\n--- got\n%s--- want\n%s", name, got, want)
	}
}

// TestBareGroupVerbsDrawTheirState: each bare group verb's state is the
// summary layout, at 52 columns and at 40, every line but a command within
// the width and the output within 22 rows, opening with the title block.
func TestBareGroupVerbsDrawTheirState(t *testing.T) {
	for name, m := range bareCases() {
		for _, width := range []int{52, 40} {
			got := summary.Render(m, summary.Frame{Width: width, Mode: term.Mono})
			bareGolden(t, name+"-"+itoa(width), got)
			if len(got) > 22 {
				t.Errorf("%s at %d: %d rows, more than 22", name, width, len(got))
			}
			if len(got) < 2 || got[0] != "" || !strings.HasPrefix(got[1], "  abcd ") {
				t.Errorf("%s at %d does not open with the title block:\n%s", name, width, strings.Join(got, "\n"))
			}
			for _, l := range got {
				// A command is drawn whole past the width, as the renderer
				// draws every command: cut, it would not run.
				if strings.HasPrefix(strings.TrimLeft(l, " │├└─"), "abcd ") {
					continue
				}
				if w := textwidth.Columns(l); w > width {
					t.Errorf("%s at %d: %q is %d columns", name, width, l, w)
				}
			}
		}
	}
}

// TestBareDocsInColour: the docs state in colour is the plain render with
// the palette's roles painted, the commands grey.
func TestBareDocsInColour(t *testing.T) {
	m := bareCases()["docs"]
	got := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	bareGolden(t, "docs-52-colour", got)
	plain := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	sgr := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for i := range got {
		if sgr.ReplaceAllString(got[i], "") != plain[i] {
			t.Errorf("line %d with its escapes taken out is %q, want %q", i, sgr.ReplaceAllString(got[i], ""), plain[i])
		}
	}
	if !strings.Contains(strings.Join(got, "\n"), "\x1b[2mabcd docs cite refresh\x1b[0m") {
		t.Error("the command under a group is not painted grey")
	}
}

// TestBareGroupVerbsShowStateNotHelp: run bare, each of the nine group verbs
// prints its state and exits 0 where it printed its help; --help still prints
// the help, and --json still prints it too, the bare verb's output under
// --json unchanged.
func TestBareGroupVerbsShowStateNotHelp(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	for _, verb := range []string{"docs", "history", "session", "scribe", "guard", "ideate", "embark", "identity", "disembark"} {
		stdout, stderr, code := runFrontDoor(verb)
		if code != 0 {
			t.Errorf("bare %s exit = %d, want 0\n%s", verb, code, stderr)
		}
		if !strings.HasPrefix(stdout, "\n  abcd "+verb+"\n") && !strings.HasPrefix(stdout, "\n  abcd "+verb+" ") {
			t.Errorf("bare %s does not open with its title block:\n%s", verb, stdout)
		}
		if strings.Contains(stdout, "Usage:") || strings.Contains(stdout, "Available Commands:") || strings.Contains(stdout, "\n  Usage\n") {
			t.Errorf("bare %s still prints its help:\n%s", verb, stdout)
		}
		for _, args := range [][]string{{verb, "--help"}, {verb, "--json"}} {
			out, _, code := runFrontDoor(args...)
			if code != 0 || !strings.Contains(out, "\n  Commands\n") {
				t.Errorf("%v exit = %d, want 0 and the help:\n%s", args, code, out)
			}
		}
	}
}
