package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/interview"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// TestAnApprovalAskedOnALineShowsNoControlCharacter: an approval's text can
// carry the repository's own names, so the line it is asked on is made safe.
func TestAnApprovalAskedOnALineShowsNoControlCharacter(t *testing.T) {
	var w bytes.Buffer
	p := &stdinPrompter{r: ask.NewLines(strings.NewReader("n\n")), w: &w, cwd: t.TempDir()}
	p.Confirm("A file named a\x1b[2Jb.\nMake the change?")
	if strings.ContainsRune(w.String(), '\x1b') {
		t.Errorf("a control character is shown: %q", w.String())
	}
}

// TestTheDetailLinesShowNoControlCharacter: the lines --details lists are made
// safe for the terminal.
func TestTheDetailLinesShowNoControlCharacter(t *testing.T) {
	var w bytes.Buffer
	writeDetail(&w, "changed", []string{"a\x1b[2Jb", "plain"})
	if got := w.String(); strings.ContainsRune(got, '\x1b') || !strings.Contains(got, "  changed: plain\n") {
		t.Errorf("the detail lines are %q", got)
	}
}

// TestAWaitingLineLeavesGitsListingAlone: run with --yes, with its answers
// piped or with an answers file, setup asks nothing about the /.abcd/ line, so
// git lists after the run what it listed before, past the person's own lines
// that follow abcd's block.
func TestAWaitingLineLeavesGitsListingAlone(t *testing.T) {
	const ignore = "# BEGIN ABCD\n/.abcd/\n/memory/\n# END ABCD\n!/.abcd/\n/.abcd/.work.local/\n"
	const record = ".abcd/development/plan.md"
	install := func(t *testing.T, stdin string, args ...string) {
		t.Helper()
		in, w := pipeWith(t, stdin)
		_ = w.Close()
		stderr := tempStream(t, "stderr")
		cmd := NewRootCommand()
		cmd.SetIn(in)
		cmd.SetOut(tempStream(t, "stdout"))
		cmd.SetErr(stderr)
		cmd.SetArgs(append([]string{"ahoy", "install"}, args...))
		if err := cmd.Execute(); err != nil {
			got, _ := os.ReadFile(stderr.Name())
			t.Fatalf("install %v: %v\n%s", args, err, got)
		}
	}
	ways := map[string]func(*testing.T){
		"yes flag": func(t *testing.T) { install(t, "", "--yes") },
		"a pipe":   func(t *testing.T) { install(t, strings.Repeat("y\n", 40)) },
		"an answers file": func(t *testing.T) {
			answers := []interview.FileAnswer{{ID: ahoy.PlanQuestionID, Value: "proceed"}}
			for _, id := range []string{ahoy.OracleRoutingMachineGapID, ahoy.OracleRoutingRepoGapID,
				ahoy.SessionsOfferGapID, ahoy.HooksArmGapID, "git_identity.establish", "docs_lint.em_dash_in_list_item"} {
				answers = append(answers, interview.FileAnswer{ID: id, Value: "later"})
			}
			install(t, "", "--answers", answersFileWith(t, answers...))
		},
	}
	for name, run := range ways {
		t.Run(name, func(t *testing.T) {
			newSetupRun(t)
			dir := t.TempDir()
			repo := gittest.NewRepoAt(t, dir)
			repo.Commit("first")
			t.Chdir(repo.Root())
			install(t, "", "--adopt", "--yes", "--visibility", "public")
			// Git tracks a record, so the line waits for its yes.
			repo.Write(".abcd/work/tracked.md", "x\n")
			repo.Git("add", "-f", "--", ".abcd/work/tracked.md")
			repo.Write(".gitignore", ignore)
			repo.Write(record, "x\n")
			listing := func() []string {
				return strings.Split(repo.Git("ls-files", "--others", "--exclude-standard", "--", record), "\n")
			}
			before := listing()
			if !slices.Contains(before, record) {
				t.Fatalf("before the run git lists %q", before)
			}
			// A new machine: the run has a change of configuration to approve.
			t.Setenv("ABCD_BIN_TARGET", filepath.Join(t.TempDir(), "bin", "abcd"))
			run(t)
			if after := listing(); !slices.Equal(after, before) {
				t.Errorf("git listed %q, and now %q", before, after)
			}
			if got, err := os.ReadFile(filepath.Join(repo.Root(), ".gitignore")); err != nil || string(got) != ignore {
				t.Errorf(".gitignore is %q (%v)", got, err)
			}
		})
	}
}

// TestTheIgnoreLineQuestionOnALineListsTheFiles: asked on a line, where there
// is no ? to type, the question about the /.abcd/ line follows every file a yes
// uncovers.
func TestTheIgnoreLineQuestionOnALineListsTheFiles(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(".gitignore", "# BEGIN ABCD\n/.abcd/\n/memory/\n# END ABCD\n")
	repo.Write(".abcd/config.json", `{"repo": {"visibility": "private"}}`+"\n")
	names := []string{"one", "two", "three", "four", "five"}
	for _, name := range names {
		repo.Write(".abcd/development/"+name+".md", "x\n")
	}
	var w bytes.Buffer
	p := &stdinPrompter{r: ask.NewLines(strings.NewReader("n\n")), w: &w, cwd: repo.Root()}
	p.Confirm("A yes uncovers files.\nReplace the line /.abcd/, so git stops ignoring abcd's records?")
	for _, name := range names {
		if !strings.Contains(w.String(), "  - .abcd/development/"+name+".md\n") {
			t.Errorf("the list lacks %s:\n%s", name, w.String())
		}
	}
}
