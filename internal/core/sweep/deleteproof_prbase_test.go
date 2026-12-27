package sweep

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestDeleteProofRefusesTheBaseOfAnOpenPullRequest: a merged branch with no
// open pull request of its own, but one open with it as base, is refused, as
// the sweep keeps it; so is one whose listing by base fails, does not parse or
// comes back full, and one whose listing by head comes back full.
func TestDeleteProofRefusesTheBaseOfAnOpenPullRequest(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "lower", "l.txt")
	repo.Git("push", "-q", "origin", "lower")
	repo.Git("merge", "-q", "--ff-only", "lower")
	publish(repo)
	target := guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "lower"}
	full := func(entry string) string {
		return "[" + strings.TrimSuffix(strings.Repeat(entry+",", proofPRLimit), ",") + "]"
	}
	forge := func(heads, bases string, baseErr error) DeleteProofOptions {
		return DeleteProofOptions{Forge: viewing(func(_ string, args ...string) (string, error) {
			for _, a := range args {
				if a == "--base=lower" {
					return bases, baseErr
				}
			}
			return heads, nil
		})}
	}
	if p := prove(t, forge(`[]`, `[]`, nil), target); !p.Safe {
		t.Fatalf("merged, no pull request: refused (%s), want safe", p.Failed)
	}
	based := `[{"number":9,"headRefName":"upper","baseRefName":"lower","state":"OPEN"}]`
	p := prove(t, forge(`[]`, based, nil), target)
	proofRefused(t, p, "pull request #9 is open with it as base")
	if !strings.Contains(p.Settle, "change its base") {
		t.Errorf("the way past is not named: %q", p.Settle)
	}
	proofRefused(t, prove(t, forge(`[]`, "", errors.New("gh: timed out")), target), "has it as base (gh: timed out)")
	proofRefused(t, prove(t, forge(`[]`, `[{`, nil), target), "have it as base does not parse")
	proofRefused(t, prove(t, forge(`[]`, full(`{"number":9,"headRefName":"upper","baseRefName":"lower","state":"OPEN"}`), nil), target),
		"listed "+strconv.Itoa(proofPRLimit)+" open pull requests that have it as base")
	proofRefused(t, prove(t, forge(full(`{"number":3,"headRefName":"lower","baseRefName":"main","state":"CLOSED"}`), `[]`, nil), target),
		"listed "+strconv.Itoa(proofPRLimit)+" pull requests from it")
}
