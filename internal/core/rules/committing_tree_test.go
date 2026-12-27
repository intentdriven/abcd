package rules

import (
	"strings"
	"testing"
)

// TestCommittingTellsAnAgentInAWorktreeToNameTheTree: a session's shell may be
// put back in the main checkout unannounced, so a relative command acts where
// the agent did not mean it to (iss-2608230847432285). The shipped rule says to
// name the tree in every command, and a prompt that names only a worktree
// recalls it, so it reaches an agent sent to work in one.
func TestCommittingTellsAnAgentInAWorktreeToNameTheTree(t *testing.T) {
	res := Inject(Defaults(), "do this work in the worktree made for your lane", SessionState{}, 0, BracketUnknown)
	low := strings.ToLower(res.Text)
	for _, want := range []string{
		"## committing",
		"name the tree in every command",
		"absolute path",
		"`git -c <path>`",
		"dropped back into the main checkout",
	} {
		if !strings.Contains(low, want) {
			t.Errorf("the rendered domain does not say %q:\n%s", want, res.Text)
		}
	}
}
