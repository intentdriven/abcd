package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/landing"
)

// --ignore-checks reaches the core from the verb (iss-2612231314447367): a
// landing over a failed check arms nothing without it, and arms with it,
// naming the check.
func TestLandIgnoreChecksArmsOverAFailedCheck(t *testing.T) {
	dir, origin := landWorld(t)
	gitCmd(t, dir, "checkout", "-q", "main")
	writeRel(t, dir, ".abcd/work/rulesets/main-protection.json",
		`{"conditions":{"ref_name":{"exclude":[],"include":["~DEFAULT_BRANCH"]}},"enforcement":"active","name":"main","rules":[{"type":"deletion"}],"target":"branch"}`+"\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "ruleset")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(landing.TierRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))

	armed, state := 0, `"autoMergeRequest":null`
	landSeams.Forge = func(_ string, args ...string) (string, error) {
		call := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(call, "repo view"):
			return `{"nameWithOwner":"o/r","url":"` + origin + `","sshUrl":"git@example.com:o/r.git","defaultBranchRef":{"name":"main"}}`, nil
		case strings.HasPrefix(call, "pr list") && slices.Contains(args, "--state=merged"):
			return `[]`, nil
		case strings.HasPrefix(call, "pr list"):
			return `[{"number":7,"url":"https://example.com/o/r/pull/7","isCrossRepository":false,"headRefOid":"` + head + `","baseRefName":"main"}]`, nil
		case strings.HasPrefix(call, "pr merge"):
			armed, state = armed+1, `"autoMergeRequest":{"mergeMethod":"MERGE"}`
			return "", nil
		case slices.Contains(args, "query="+landing.PRStateQuery):
			return `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequest":{"id":"PR_7","state":"OPEN","mergeable":"MERGEABLE","mergeStateStatus":"UNSTABLE","isInMergeQueue":false,"mergeQueueEntry":null,` + state + `,"headRefOid":"` + head + `"}}}}`, nil
		case slices.Contains(args, "query="+landing.ChecksQuery):
			return `{"data":{"repository":{"pullRequest":{"headRefOid":"` + head + `","mergeStateStatus":"UNSTABLE","reviewDecision":null,"createdAt":"2020-01-01T00:00:00Z","updatedAt":"2020-01-01T00:00:00Z","statusCheckRollup":{"contexts":{"pageInfo":{"hasNextPage":false},"nodes":[{"name":"lint","status":"COMPLETED","conclusion":"FAILURE","databaseId":1,"isRequired":false,"checkSuite":{"databaseId":1,"workflowRun":null}}]}}},"object":{"checkSuites":{"pageInfo":{"hasNextPage":false},"nodes":[]}}}}}`, nil
		case strings.Contains(call, "pullRequests(") && strings.Contains(call, "query="):
			return `{"data":{"viewer":{"login":"alice"},"repository":{"pullRequests":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}}`, nil
		case strings.Contains(call, "body") && strings.Contains(call, "query="):
			return `{"data":{"repository":{"pullRequest":{"number":7,"state":"OPEN","isInMergeQueue":false,"baseRefName":"main","createdAt":"2020-01-01T00:00:00Z","body":""}}}}`, nil
		case strings.Contains(call, "viewer{login}"):
			return `{"data":{"viewer":{"login":"alice"}}}`, nil
		case strings.HasPrefix(call, "api repos/o/r/collaborators/"):
			return `{"permission":"admin","role_name":"admin"}`, nil
		case call == "api repos/o/r/pulls/7":
			return `{"user":{"login":"alice"},"head":{"sha":"` + head + `","ref":"feat/x"}}`, nil
		case strings.HasPrefix(call, "api repos/o/r/pulls/7/reviews"):
			return `[]`, nil
		}
		t.Errorf("unexpected forge call %q", call)
		return "", os.ErrInvalid
	}

	if code, _, stderr := reserveRun(t, dir, "land", "--approve", "--ignore-checks"); code != 2 || !strings.Contains(stderr, "--ignore-checks") {
		t.Fatalf("exit %d, stderr %q: want --approve with --ignore-checks refused", code, stderr)
	}
	if code, _, stderr := reserveRun(t, dir, "land", "--approve"); code != 0 {
		t.Fatalf("--approve: exit %d, stderr %q", code, stderr)
	}
	code, stdout, stderr := reserveRun(t, dir, "land")
	if code != 0 || armed != 0 || !strings.Contains(stdout, "nothing was armed") || !strings.Contains(stdout, "lint (failure)") {
		t.Fatalf("exit %d, armed %d, stdout %q, stderr %q: want the failed check named and nothing armed", code, armed, stdout, stderr)
	}
	code, stdout, stderr = reserveRun(t, dir, "land", "--ignore-checks", "--json")
	if code != 0 || armed != 1 || !strings.Contains(stdout, `"checks_passed_over"`) || !strings.Contains(stdout, "--ignore-checks passed over: lint (failure)") {
		t.Fatalf("exit %d, armed %d, stdout %q, stderr %q: want the merge armed and the check named", code, armed, stdout, stderr)
	}
}
