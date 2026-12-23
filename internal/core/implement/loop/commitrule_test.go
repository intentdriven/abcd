package loop

import (
	"slices"
	"strings"
	"testing"
)

// TestEveryBriefSaysWhereACommitMessageGoes is iss-2612230539037074: every
// agent a session starts shares the host's scratchpad, and two builders that
// wrote their commit messages there under one name committed with each other's.
// Every implementer brief, the bundle's included, says on one line that the
// file goes in the lane worktree's own local tier, and has the builder read
// each commit's message back and make a wrong one again before any push.
func TestEveryBriefSaysWhereACommitMessageGoes(t *testing.T) {
	briefs := briefsForTest()
	lane := Lane{ID: "lane-1", Branch: "build/x", BaseSHA: strings.Repeat("a", 40), Worktree: "wt"}
	briefs["bundle"] = string(renderIssueBrief(State{RunID: "run-1", Key: "iss-2609300000000101"}, lane, "lane-dir", issueBriefSources{
		issuePath: "issue.md", conventionsFrom: "the whole file",
		members: []memberSource{{id: "iss-2609300000000102", path: "member.md"}},
	}))
	if !strings.Contains(briefs["bundle"], "## Handing an issue back") {
		t.Fatalf("the fixture did not render the bundle brief:\n%s", briefs["bundle"])
	}
	for name, brief := range briefs {
		oneLine := slices.ContainsFunc(strings.Split(brief, "\n"), func(l string) bool {
			return strings.Contains(l, "commit message") && strings.Contains(l, "your worktree's `.abcd/.work.local/`")
		})
		if !oneLine {
			t.Errorf("the %s brief does not say on one line where a commit-message file goes:\n%s", name, brief)
		}
		flat := strings.Join(strings.Fields(brief), " ")
		for _, want := range []string{
			"the host's scratchpad is shared by every agent of the session",
			"read the message back with `git log -1 --format=%B`",
			"compare its subject and its `Assisted-by:`, `Refs:` and `Resolves:` lines with what you meant",
			"make a wrong commit again before anything is pushed",
		} {
			if n := strings.Count(flat, want); n != 1 {
				t.Errorf("the %s brief says %q %d times, want once:\n%s", name, want, n, brief)
			}
		}
	}
}
