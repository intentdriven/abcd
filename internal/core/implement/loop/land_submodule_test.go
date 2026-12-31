package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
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

// TestADiscardOfAWorktreeGitWillNotRemoveIsRefusedUntilRemovedByHand: a
// person's discard keeps nothing for them unsaid: it is refused with what to do,
// and passes once they have removed the worktree.
func TestADiscardOfAWorktreeGitWillNotRemoveIsRefusedUntilRemovedByHand(t *testing.T) {
	for name, fixture := range map[string]func(t *testing.T, repo *gittest.Repo, l Lane){
		"a submodule checked out": func(t *testing.T, repo *gittest.Repo, l Lane) { withSubmodule(t, repo, l) },
		"a submodule once held":   func(t *testing.T, repo *gittest.Repo, l Lane) { onceHeldASubmodule(t, repo, l) },
		"a lock":                  func(t *testing.T, repo *gittest.Repo, l Lane) { repo.Git("worktree", "lock", l.Worktree) },
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := issueAwaiting(t)
			fixture(t, repo, l)
			tip := laneCommit(t, repo, l, "one.txt")
			recordLane(t, repo, runID, l)
			state := stateBytes(t, repo.Root(), runID)
			_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			if err == nil {
				t.Fatal("a worktree git will not remove is not discarded")
			}
			r := mustRefusal(t, err)
			way := "settle what git reports; where it names submodules, commits made in one may exist nowhere else: fetch what you want to keep into a repository of your own, running no git inside the lane's worktree, then remove the worktree yourself with `git worktree remove --force " + fsutil.RedactHome(l.Worktree) + "`, then run `abcd implement step --run " + runID + " --discard " + l.ID + "` again"
			if !strings.Contains(r.Reason, "git will not remove the lane's worktree") || r.Remedy != way {
				t.Fatalf("the refusal says why and what to do: %+v", r)
			}
			wantNothingRemoved(t, repo, runID, l, state)
			wantLaneRecorded(t, repo, runID, l, true)
			repo.Git("worktree", "remove", "--force", "--force", l.Worktree)
			res, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			if err != nil {
				t.Fatalf("discarded once the worktree is removed: %v", err)
			}
			wantBundled(t, repo, runID, res, l.Branch, tip)
			wantLaneGone(t, repo, l)
		})
	}
}

// TestALandingRemovesAWorktreeWhoseSubmoduleIsNotCheckedOut: the last step of
// a merged lane removes its worktree where the index records a submodule that
// was never checked out.
func TestALandingRemovesAWorktreeWhoseSubmoduleIsNotCheckedOut(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	base := f.repo.Git("rev-parse", "HEAD")
	f.repo.Git("update-index", "--add", "--cacheinfo", "160000,"+base+",vendored")
	if err := os.Mkdir(filepath.Join(f.repo.Root(), "vendored"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("commit", "-q", "-m", "a submodule entry")
	f.repo.Git("push", "-q", "origin", "main")
	f.repo.Git("fetch", "-q", "origin")
	l := f.landedToArmed(t)
	if got := f.repo.Git("-C", l.Worktree, "ls-files", "--stage", "--", "vendored"); !strings.HasPrefix(got, "160000 ") {
		t.Fatalf("premise: the lane's index records the submodule: %q", got)
	}
	f.merged(t, l.HeadSHA)
	if res := f.step(t); res.PerformedStage != StageLand || !res.Complete {
		t.Fatalf("once merged, the landing completes: %+v", res)
	}
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lane's worktree is removed: %v", err)
	}
}

// TestALandingKeepsAWorktreeGitWillNotRemove: a landing forces no removal, so a
// worktree git refuses with nothing uncommitted in it is kept, with its branch,
// the record says why, and the lane completes.
func TestALandingKeepsAWorktreeGitWillNotRemove(t *testing.T) {
	for name, fixture := range map[string]func(t *testing.T, f *landFixture, l Lane){
		"a submodule once held": func(t *testing.T, f *landFixture, l Lane) {
			gitDir := f.repo.Git("-C", l.Worktree, "rev-parse", "--absolute-git-dir")
			if err := os.MkdirAll(filepath.Join(gitDir, "modules", "gone"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"a lock": func(t *testing.T, f *landFixture, l Lane) { f.repo.Git("worktree", "lock", l.Worktree) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newLandFixture(t, queueRuleset("MERGE"))
			l := f.landedToArmed(t)
			fixture(t, f, l)
			f.merged(t, l.HeadSHA)
			if res := f.step(t); res.PerformedStage != StageLand || !res.Complete {
				t.Fatalf("once merged, the landing completes: %+v", res)
			}
			wantWorktreeStands(t, f.repo, l, l.HeadSHA)
			st, err := ReadState(f.repo.Root(), f.runID)
			if err != nil {
				t.Fatal(err)
			}
			if said := recordText(st); !strings.Contains(said, "kept its worktree and branch") || !strings.Contains(said, "git will not remove") {
				t.Fatalf("the run records why they were kept:\n%s", said)
			}
		})
	}
}
