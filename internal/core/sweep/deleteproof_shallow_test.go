package sweep

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestADeleteRefusedInAShallowRepositorySaysHistoryCutShort: with part of the
// history missing, even a squash-merged branch goes unproven. The refusal gives
// that as its reason, and doing what it says makes the proof pass again.
func TestADeleteRefusedInAShallowRepositorySaysHistoryCutShort(t *testing.T) {
	repo, origin := proofRepo(t)
	// The commit both branches are cut from, five commits from main's tip
	// once both have landed.
	write(t, filepath.Join(repo.Root(), "fork.txt"), "fork\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "fork")
	publish(repo)
	branchWith(repo, "feat", "f.txt")
	repo.Git("push", "-q", "origin", "feat")
	lane := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "laned", lane, "main")
	write(t, filepath.Join(lane, "lane.txt"), "lane\n")
	repo.Git("-C", lane, "add", "lane.txt")
	repo.Git("-C", lane, "commit", "-q", "-m", "lane")
	squashOnto(repo, "feat")
	squashOnto(repo, "laned")

	o := DeleteProofOptions{Forge: forgeSaying(`[]`), Probe: idleProbe()}
	targets := map[string]guard.DeleteTarget{
		"local":    localTarget(repo, "feat"),
		"origin":   {Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "feat"},
		"worktree": {Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: lane},
	}
	all := func(t *testing.T, check func(t *testing.T, p guard.DeleteProof)) {
		t.Helper()
		for name, target := range targets {
			t.Run(name, func(t *testing.T) { check(t, prove(t, o, target)) })
		}
	}
	proven := func(t *testing.T, p guard.DeleteProof) {
		if !p.Safe {
			t.Fatalf("a squash-merged branch in a whole repository is refused: %s", p.Failed)
		}
	}
	all(t, proven)

	// A cut at that commit leaves every merge base where it was: the history
	// is cut short all the same.
	repo.Git("fetch", "-q", "--depth", "5", "file://"+origin, "main")
	if got := repo.Git("rev-parse", "--is-shallow-repository"); got != "true" {
		t.Fatalf("shallow = %q after a fetch with a depth", got)
	}
	all(t, func(t *testing.T, p guard.DeleteProof) {
		refusedAs(t, p, "the repository is shallow (a clone or a fetch with a depth left history out), so abcd cannot tell whether a rebase or squash landed the branch",
			"Run `git fetch --unshallow` and try the delete again, or leave it in place.")
		if strings.Contains(p.Settle, "Merge") {
			t.Errorf("a branch that may be merged already is told to merge: %q", p.Settle)
		}
	})

	repo.Git("fetch", "-q", "--unshallow", "file://"+origin, "main")
	all(t, proven)
}
