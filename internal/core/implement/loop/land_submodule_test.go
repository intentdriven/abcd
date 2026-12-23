package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The removal of a lane's worktree in a repository with a submodule, by a
// person's discard and by the landing of a merged lane. git removes no
// worktree that holds one, or once held one, without --force.

func TestADiscardOfALaneWithASubmoduleNotCheckedOutIsTaken(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	repo.Git("-C", l.Worktree, "update-index", "--add", "--cacheinfo", "160000,"+l.BaseSHA+",vendored")
	if err := os.Mkdir(filepath.Join(l.Worktree, "vendored"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored")
	if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err != nil {
		t.Fatalf("the lane is discarded: %v", err)
	}
	wantLaneGone(t, repo, l)
}

func TestADiscardOfALaneThatOnceHeldASubmoduleIsTaken(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	tip := onceHeldASubmodule(t, repo, l)
	res, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	if err != nil {
		t.Fatalf("the lane is discarded: %v", err)
	}
	wantBundled(t, repo, runID, res, l.Branch, tip)
	wantLaneGone(t, repo, l)
}

func TestADiscardOfALaneWithACheckedOutSubmoduleIsRefusedUntilItIsMovedOut(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	_, settings := declaredSubmodule(t, repo, runID, l)
	state := stateBytes(t, repo.Root(), runID)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	if err == nil {
		t.Fatal("a checked-out submodule is not removed unseen")
	}
	r := mustRefusal(t, err)
	wantSubmoduleRefusal(t, r, wayOfADeclaredSubmodule)
	if !strings.Contains(r.Remedy, "abcd implement step --discard "+l.ID) {
		t.Fatalf("the refusal names the command again: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	moveOut(t, l)
	if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err != nil {
		t.Fatalf("discarded once it is moved out: %v", err)
	}
	wantLaneGone(t, repo, l)
	if got := mainSubmoduleConfig(repo); got != settings {
		t.Fatalf("the main checkout's submodule settings are as they were:\n%s\nwant:\n%s", got, settings)
	}
}

// TestALandingRemovesASubmoduleWorktreeAsADiscardDoes: the last step of a
// merged lane removes its worktree in a repository with a submodule, one whose
// entry is not checked out and one that leaves git's modules directory in the
// worktree behind.
func TestALandingRemovesASubmoduleWorktreeAsADiscardDoes(t *testing.T) {
	for name, held := range map[string]bool{"an entry not checked out": false, "a modules directory left behind": true} {
		t.Run(name, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			if !held {
				base := strings.TrimSpace(f.repo.Git("rev-parse", "HEAD"))
				f.repo.Git("update-index", "--add", "--cacheinfo", "160000,"+base+",vendored")
				if err := os.Mkdir(filepath.Join(f.repo.Root(), "vendored"), 0o755); err != nil {
					t.Fatal(err)
				}
				f.repo.Git("commit", "-q", "-m", "a submodule entry")
				f.repo.Git("push", "-q", "origin", "main")
				f.repo.Git("fetch", "-q", "origin")
			}
			l := f.landedToArmed(t)
			if !held {
				if got := f.repo.Git("-C", l.Worktree, "ls-files", "--stage", "--", "vendored"); !strings.HasPrefix(got, "160000 ") {
					t.Fatalf("premise: the lane's index records the submodule: %q", got)
				}
			} else {
				gitDir := strings.TrimSpace(f.repo.Git("-C", l.Worktree, "rev-parse", "--absolute-git-dir"))
				if err := os.MkdirAll(filepath.Join(gitDir, "modules", "gone"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			f.merged(t, l.HeadSHA)
			if res := f.step(t); res.PerformedStage != StageLand || !res.Complete {
				t.Fatalf("once merged, the landing completes: %+v", res)
			}
			if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the lane's worktree is removed: %v", err)
			}
		})
	}
}
