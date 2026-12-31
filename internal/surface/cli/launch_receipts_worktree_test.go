package cli

import (
	"strings"
	"testing"
)

// TestLaunchReceiptsNextStepsNameTheReleaseWorktree holds that the three next
// steps of `launch receipts` that ask for a commit say where it is made: an
// agent is refused a commit in a main checkout, so each names the release's
// worktree and the command that makes one.
func TestLaunchReceiptsNextStepsNameTheReleaseWorktree(t *testing.T) {
	r, roll := receiptsRepo(t)
	dir := t.TempDir()
	says := func(step string, out []byte, next string) {
		t.Helper()
		for _, want := range []string{next, "release's own worktree", "`abcd ahoy worktree add <name>`"} {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s does not say %q:\n%s", step, want, out)
			}
		}
	}

	out, err := shipIn(t, r, "launch", "receipts", "write",
		"--return-json", "docs-currency-reviewer="+writeReturnFile(t, dir, "docs.json", "claude-opus-4-8"),
		"--return-json", "iss35-brief-surface-crosscheck="+writeReturnFile(t, dir, "cross.json", "claude-opus-4-8"))
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("write exit = %d, want 0\n%s", code, out)
	}
	says("the write", out, "commit the receipts on top of the roll")

	out, _ = shipIn(t, r, "launch", "receipts")
	says("the check over uncommitted receipts", out, "commit them first")

	r.Commit("receipts")
	out, err = shipIn(t, r, "launch", "receipts", "--carry", roll)
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("carry exit = %d, want 0\n%s", code, out)
	}
	says("the carry", out, "every receipt names HEAD: commit them")
}
