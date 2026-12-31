package cli

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestTheGitHubSettingsRuleReadsTheModeAsMergesDo: the hook refuses a command
// that can loosen a GitHub setting while origin's default branch, just
// fetched, says auto; says nothing of it while the mode is human; and warns,
// without refusing, where the mode cannot be read.
func TestTheGitHubSettingsRuleReadsTheModeAsMergesDo(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	loosen := strings.Join([]string{"gh", "api", "-X", "DELETE", "repos/{owner}/{repo}/rulesets/1"}, " ")

	auto := guardRepo(t)
	commitConfig(t, auto, `{"facilitator":{"mode":"auto"}}`+"\n")
	withOrigin(t, auto)
	stdout, stderr, code := runGuard(preToolUse(t, "Bash", loosen, auto), "guard", "hook")
	if reason := mustDeny(t, stdout, stderr, code); !strings.Contains(reason, "github-settings-person") || !strings.Contains(reason, "facilitator.mode is auto") {
		t.Fatalf("auto refuses a ruleset delete: %q", reason)
	}

	human := guardRepo(t)
	commitConfig(t, human, `{"facilitator":{"mode":"human"}}`+"\n")
	withOrigin(t, human)
	stdout, stderr, code = runGuard(preToolUse(t, "Bash", loosen, human), "guard", "hook")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("a human facilitator's checkout is not judged: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	gone := guardRepo(t)
	commitConfig(t, gone, `{"facilitator":{"mode":"auto"}}`+"\n")
	withOrigin(t, gone)
	cmd := exec.Command("git", "-C", gone, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "no-such.git"))
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote set-url: %v (%s)", err, out)
	}
	stdout, stderr, code = runGuard(preToolUse(t, "Bash", loosen, gone), "guard", "hook")
	line := strings.TrimSpace(stderr)
	if code != 1 || stdout != "" || strings.Contains(line, "\n") ||
		!strings.Contains(line, "github-settings-person") ||
		!strings.Contains(line, "facilitator.mode cannot be read, so the guard did not check whether this GitHub settings change is the person's.") {
		t.Fatalf("an unreachable origin warns in one line: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	stdout, stderr, code = runGuard(preToolUse(t, "Bash", "gh api repos/{owner}/{repo}/rulesets", gone), "guard", "hook")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("an unrelated command gets no line: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// TestAnUnreadModeStartsAsTheGuardExpects holds the start of guardMergeMode's
// reading of a mode it cannot read to the constant the guard tells it apart
// by: the same report also says human.
func TestAnUnreadModeStartsAsTheGuardExpects(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	human, reading := guardMergeMode(t.TempDir())()
	if !human || !strings.HasPrefix(reading, guard.ModeUnreadPrefix) {
		t.Fatalf("guardMergeMode of no checkout = %v, %q; want human, starting %q", human, reading, guard.ModeUnreadPrefix)
	}
}
