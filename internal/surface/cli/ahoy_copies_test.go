package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
)

// TestAhoyListsEveryCopyUnderItsVersionBlock is the first two criteria of
// itd-2611251834407931: bare ahoy keeps its version block and adds beneath it
// one line per copy, its version and a mark on the one answering, the step
// that mends each copy that differs, and the project copy as a gap whose
// removal is printed (dcn-2612041814302005); --json carries the same list.
func TestAhoyListsEveryCopyUnderItsVersionBlock(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)

	// Bare ahoy is a summary, its version block behind --list: the copies
	// are listed beneath the summary's Run line there, and beneath the
	// version block in the full listing.
	list := string(runCLI(t, "ahoy", "--list"))
	if vintageAt, copiesAt := strings.Index(list, "vintage:"), strings.Index(list, "Copies of abcd"); vintageAt < 0 || copiesAt < vintageAt {
		t.Fatalf("ahoy --list: the copies are not listed under the version block:\n%s", list)
	}
	out := string(runCLI(t, "ahoy"))
	runAt := strings.Index(out, "Run abcd ahoy")
	copiesAt := strings.Index(out, "Copies of abcd")
	if runAt < 0 || copiesAt < runAt {
		t.Fatalf("the copies are not listed under the summary:\n%s", out)
	}
	block := out[copiesAt:]
	for _, want := range []string{
		"v0.17.1 · plugin, user scope · answering",
		"v0.18.1 · plugin, project scope",
		"! This session's plugin behind: v0.17.1",
		"\n  abcd update\n",
		"/plugin updates one scope",
		"new session",
		"\n  claude plugin uninstall abcd@abcd-marketplace --scope project --keep-data\n",
		"No release was looked for",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("the list lacks %q:\n%s", want, block)
		}
	}
	// One step levels every copy: no host command under each copy.
	if strings.Contains(block, "claude plugin update") || strings.Count(block, "abcd update") != 1 {
		t.Errorf("the list does not give abcd update once and alone:\n%s", block)
	}
	for _, l := range strings.Split(strings.TrimRight(block, "\n"), "\n") {
		// A command stands whole on its line, so it can be copied in one.
		if n := len([]rune(l)); n > 52 && !strings.HasPrefix(l, "  claude plugin ") {
			t.Errorf("line %q is %d columns, over 52", l, n)
		}
	}

	var env struct {
		Copies struct {
			Copies []struct {
				Kind      string `json:"kind"`
				Version   string `json:"version"`
				Answering bool   `json:"answering"`
				Step      string `json:"step"`
			} `json:"copies"`
			OtherProjects int `json:"other_projects"`
			Verdict       string
			Gaps          []struct {
				Command string `json:"command"`
			} `json:"gaps"`
		} `json:"copies"`
	}
	if err := json.Unmarshal(runCLI(t, "ahoy", "--json"), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Copies.Copies) != 2 || env.Copies.Verdict != "differ" || len(env.Copies.Gaps) != 1 {
		t.Fatalf("--json copies = %+v", env.Copies)
	}
	if c := env.Copies.Copies[0]; c.Kind != "plugin-user" || !c.Answering || !strings.Contains(c.Step, "--scope user") {
		t.Fatalf("--json user copy = %+v", c)
	}
}

// TestAhoyWithNoScopedHostCommandSaysTheStepInWords: where the host's help
// shows no update command that takes a scope, no host command is printed,
// the list still gives abcd update, and --json says each copy's step in
// words.
func TestAhoyWithNoScopedHostCommandSaysTheStepInWords(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	t.Cleanup(ahoy.SetHostHelpForTest(copies.HostHelp{Found: true}))
	out := string(runCLI(t, "ahoy"))
	if strings.Contains(out, "claude plugin update") || !strings.Contains(out, "\n  abcd update\n") {
		t.Fatalf("the list names a host command or lacks abcd update:\n%s", out)
	}
	var env struct {
		Copies struct {
			Copies []struct {
				Step string `json:"step"`
			} `json:"copies"`
		} `json:"copies"`
	}
	if err := json.Unmarshal(runCLI(t, "ahoy", "--json"), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Copies.Copies) == 0 || !strings.Contains(env.Copies.Copies[0].Step, "plugin manager") {
		t.Fatalf("--json does not say the step in words: %+v", env.Copies.Copies)
	}
}

// TestTheBoardNamesTheCopyInUse is dcn-2612041812481804 at the front door:
// the bare board, both views, markdown and --json, names the copy answering
// and its version, with the warning when the copies differ near its top; the
// terminal summary names the copy as its last count (dcn-2612071607407372).
func TestTheBoardNamesTheCopyInUse(t *testing.T) {
	root := managedCheckout(t)
	statusRecord(t, root)
	user := copiesFixture(t, root, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	setBoardWidth(t, 80)
	t.Setenv("NO_COLOR", "1")
	for _, args := range [][]string{{"--format", "markdown"}, {"--view", "facilitator", "--format", "markdown"}} {
		lines := strings.Split(string(runCLI(t, args...)), "\n")
		top := strings.Join(lines[:min(len(lines), 9)], "\n")
		if !strings.Contains(top, "v0.17.1") || !strings.Contains(top, "plugin, user scope") {
			t.Errorf("%v: the top of the board does not name the copy in use:\n%s", args, top)
		}
		// The copies differ: the warning names the copy behind, the one step
		// that levels every copy, that the host's /plugin updates one scope,
		// and the new session the running copy needs (dcn-2612071545079102).
		for _, want := range []string{"! This session's plugin behind: v0.17.1", "abcd update", "/plugin updates one scope", "start a new session"} {
			if !strings.Contains(top, want) {
				t.Errorf("%v: the top of the board lacks %q:\n%s", args, want, top)
			}
		}
		if strings.Contains(top, "Plugin copies differ") {
			t.Errorf("%v: the bare warning stands beside the notice:\n%s", args, top)
		}
	}
	for _, args := range [][]string{nil, {"--view", "facilitator"}} {
		text := string(runCLI(t, args...))
		lines := strings.Split(text, "\n")
		top := strings.Join(lines[:min(len(lines), 5)], "\n")
		if !strings.Contains(text, "v0.17.1  in use\n") || !strings.Contains(text, "  plugin, user scope\n") {
			t.Errorf("%v: the summary does not name the copy in use:\n%s", args, text)
		}
		// The summary's warning is the notice naming the copy behind, never
		// the bare warning beside it (dcn-2612071545079102).
		if !strings.Contains(top, "! This session's plugin behind: v0.17.1") || strings.Contains(text, "Plugin copies differ") {
			t.Errorf("%v: the summary does not lead with the notice:\n%s", args, text)
		}
		if !strings.Contains(text, "abcd update") {
			t.Errorf("%v: the summary lacks the one step:\n%s", args, text)
		}
	}
	var env struct {
		InUse struct {
			Version string `json:"version"`
			What    string `json:"what"`
			Differ  bool   `json:"differ"`
		} `json:"in_use"`
	}
	if err := json.Unmarshal(runCLI(t, "--json"), &env); err != nil {
		t.Fatal(err)
	}
	if env.InUse.Version != "v0.17.1" || env.InUse.What != "plugin, user scope" || !env.InUse.Differ {
		t.Fatalf("--json in_use = %+v", env.InUse)
	}
}
