package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// readmeCommandRe is a command as README.md writes one: a prompt line of an
// example, a line of its own in a fenced block, or an inline span.
var readmeCommandRe = regexp.MustCompile("(?m)^\\$ (abcd[^\n]*)$|^(abcd [^\n]*)$|`(/?abcd(?::[a-z]+)?(?: [^`\n]*)?)`")

// readmeArgRe is one argument of such a command, a quoted one whole.
var readmeArgRe = regexp.MustCompile(`"[^"]*"|\S+`)

// readmeFirstRun is README.md's First run section and the commands it names, in
// the order it names them, each once.
func readmeFirstRun(t *testing.T) (string, []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "\n## First run\n")
	if !found {
		t.Fatal("README.md has no First run section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	var commands []string
	for _, m := range readmeCommandRe.FindAllStringSubmatch(section, -1) {
		if c := m[1] + m[2] + m[3]; !slices.Contains(commands, c) {
			commands = append(commands, c)
		}
	}
	return section, commands
}

// readmeArgs are the arguments abcd is run with for a command as README.md
// writes it, a plugin command's name being its verb.
func readmeArgs(command string) []string {
	rest := strings.TrimPrefix(strings.TrimPrefix(command, "/"), "abcd")
	rest = strings.TrimPrefix(rest, ":")
	var args []string
	for _, a := range readmeArgRe.FindAllString(rest, -1) {
		switch a {
		case `"..."`:
			a = "the first thing to revisit"
		default:
			a = strings.Trim(a, `"`)
		}
		args = append(args, a)
	}
	return args
}

// iss-2612230107098662: the README's first issue was filed with a plugin command
// inside the person's own checkout, where abcd refuses an agent's record
// (dcn-2612111200395493). Each command of the First run section runs here as an
// agent session runs it, in a repository's main checkout. The one that is
// refused there is the one the README says goes through a worktree, and the
// terminal form it gives beside it files in one step.
func TestEveryCommittedReadmeFirstRunCommandRunsAsAnAgentRunsIt(t *testing.T) {
	section, commands := readmeFirstRun(t)
	repo := hermeticRepo(t)
	asPerson(t)
	gitCmd(t, repo, "init", "-q", "-b", "main")
	writeRel(t, repo, "hello.txt", "hello\n")
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "first")

	asAgent := func(args []string) ([]byte, error) {
		t.Setenv("CLAUDECODE", "1")
		defer t.Setenv("CLAUDECODE", "")
		return runCLIErr(t, args...)
	}
	// filed is the one issue record of dir's ledger that was not in had.
	filed := func(dir string, had []string) string {
		t.Helper()
		for _, rec := range issueRecords(t, dir) {
			if !slices.Contains(had, rec) {
				return regexp.MustCompile(`^iss-[0-9]+`).FindString(filepath.Base(rec))
			}
		}
		t.Fatalf("no issue was filed in %s", dir)
		return ""
	}
	var ran, byTerminal, byPlugin []string
	for _, command := range commands {
		args := readmeArgs(command)
		switch {
		case command == "abcd build <id>":
			// Named as what the facilitator's view shows, not as a step.
			continue
		case command == "/abcd:ahoy install":
			// The agent answers the install's questions as flags.
			args = append(args, "--yes", "--adopt", "--visibility", "private",
				"--docs-target", "agents_md", "--oracle-backend", "host-delegated", "--scan-deep", "false")
		case command == "/abcd iss-N" || command == "abcd iss-N":
			if len(byTerminal) == 0 && len(byPlugin) == 0 {
				t.Fatalf("%s comes before any issue is filed", command)
			}
			for _, id := range slices.Concat(byTerminal, byPlugin) {
				out, err := asAgent([]string{id})
				if err != nil || !strings.Contains(string(out), "open") {
					t.Errorf("%s: %s reports no open issue: %v\n%s", command, id, err, out)
				}
			}
			ran = append(ran, command)
			continue
		}
		if len(args) == 0 || args[0] != "capture" {
			if out, err := asAgent(args); err != nil {
				t.Errorf("%s: an agent session is refused: %v\n%s", command, err, out)
			}
			ran = append(ran, command)
			continue
		}
		// Filing is refused to an agent in the main checkout.
		had := issueRecords(t, repo)
		_, err := asAgent(args)
		wantAgentRefusal(t, args, err)
		if !strings.HasPrefix(command, "/") {
			// The terminal form is the person's own, and files in one step.
			if out, err := runCLIErr(t, args...); err != nil {
				t.Fatalf("%s: a person at a terminal is refused: %v\n%s", command, err, out)
			}
			byTerminal = append(byTerminal, filed(repo, had))
			ran = append(ran, command)
			continue
		}
		for _, said := range []string{"worktree", "at least one commit", "merged"} {
			if !strings.Contains(section, said) {
				t.Errorf("%s is refused in the main checkout, and the First run section does not say %q", command, said)
			}
		}
		// The agent goes on as the refusal says: a worktree, the issue filed
		// there, and the branch merged.
		if out, err := asAgent([]string{"ahoy", "worktree", "add", "first-issue"}); err != nil {
			t.Fatalf("worktree add: %v\n%s", err, out)
		}
		lane := abcdhome.Path(os.Getenv("HOME"), "worktrees", gittest.RootCommit(t, repo), "first-issue")
		t.Chdir(lane)
		hadThere := issueRecords(t, lane)
		if out, err := asAgent(args); err != nil {
			t.Fatalf("%s in a worktree: %v\n%s", command, err, out)
		}
		id := filed(lane, hadThere)
		// The record alone is committed: the ledger's lock file beside the
		// status folders is no part of it.
		gitCmd(t, lane, "add", "--", ".abcd/work/issues/open")
		gitCommit(t, lane, "commit", "-q", "-m", "file the first issue")
		t.Chdir(repo)
		if slices.ContainsFunc(issueRecords(t, repo), func(r string) bool { return strings.Contains(r, id) }) {
			t.Errorf("%s: the issue is in the main checkout before the merge", command)
		}
		gitCommit(t, repo, "merge", "-q", "--no-edit", "first-issue")
		byPlugin = append(byPlugin, id)
		ran = append(ran, command)
	}
	if !slices.ContainsFunc(ran, func(c string) bool { return strings.HasPrefix(c, "abcd capture ") }) || len(byTerminal) != 1 {
		t.Errorf("the First run section gives no `abcd capture` for a terminal, the way that files in one step: ran %q", ran)
	}
	if !strings.Contains(section, "command-line install") {
		t.Error("the First run section does not say the terminal form needs the command-line install")
	}
	if len(byPlugin) != 1 || !slices.Contains(ran, "/abcd:ahoy install") || !slices.Contains(ran, "/abcd iss-N") {
		t.Errorf("the First run section's plugin steps did not all run: %q", ran)
	}
}
