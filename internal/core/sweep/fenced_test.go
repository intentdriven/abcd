package sweep

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/gittest"
)

// noGitIn fails when a start of git names the folder at dir.
func noGitIn(t *testing.T, starts []string, dir string) {
	t.Helper()
	for _, s := range gittest.StartsIn(starts, dir) {
		t.Errorf("git ran in the held worktree: %s", s)
	}
}

// TestAWorktreeInAFencedLaunchIsKept (itd-2610161621364075, criterion 2): the
// sweep keeps a merged, clean worktree a launch holds, says it is in a fenced
// launch, and starts no git in it, in the dry run and in the apply.
func TestAWorktreeInAFencedLaunchIsKept(t *testing.T) {
	repo, home := sweepRepo(t)
	p := mergedAdd(t, repo, "held")
	mergedAdd(t, repo, "free")
	gittest.HoldLane(t, p)
	starts := gittest.RecordGit(t)

	res := dryRun(t, repo, sweepOpts())
	r := rowFor(t, res, "held")
	kept(t, r, "in a fenced launch; its state is unknown until the launch ends")
	if strings.Contains(r.Reason, "cannot classify") || strings.Contains(r.Reason, home) || !hasEvidence(r, KindStore, Proven) {
		t.Errorf("the held worktree's row: %+v", r)
	}
	if got := rowFor(t, res, "free"); got.Action != ActionRemove {
		t.Errorf("the worktree beside it: %+v", got)
	}

	o := sweepOpts()
	asked := recordPrunes(&o)
	apply(t, repo, o)
	if len(*asked) != 1 || (*asked)[0] != "free" || !exists(p) {
		t.Errorf("the apply asked for %q; held still there: %v", *asked, exists(p))
	}
	noGitIn(t, starts(), p)
}

// TestADeleteOfAHeldWorktreeIsUnproven: the guard's delete proof names the
// launch, for the worktree itself, for a tree inside it and for a command run
// in it, and starts no git there.
func TestADeleteOfAHeldWorktreeIsUnproven(t *testing.T) {
	repo, _ := proofRepo(t)
	p := mergedAdd(t, repo, "held")
	publish(repo)
	gittest.HoldLane(t, p)
	starts := gittest.RecordGit(t)
	for what, target := range map[string]guard.DeleteTarget{
		"the worktree":        {Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p},
		"a file in it":        {Kind: guard.DeleteTree, Dir: repo.Root(), Path: filepath.Join(p, "a.txt")},
		"a command run in it": {Kind: guard.DeleteLocalBranch, Dir: p, Branch: "held"},
	} {
		t.Run(what, func(t *testing.T) {
			proofRefused(t, prove(t, DeleteProofOptions{Probe: idleProbe()}, target), "in a fenced launch")
		})
	}
	noGitIn(t, starts(), p)
}
