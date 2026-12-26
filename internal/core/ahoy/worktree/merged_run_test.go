package worktree_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
)

// TestAChangeRevertedBeforeTheBranchWasCutIsNoLanding (iss-2612230106446889):
// the default branch made and reverted a change before the branch made it
// again, and another branch cut earlier has the run read that commit too.
func TestAChangeRevertedBeforeTheBranchWasCutIsNoLanding(t *testing.T) {
	repo, _ := repoWithCommit(t)
	older := addToLane(t, repo, "before")
	commitIn(t, repo, older, "old.txt", "old\n")
	x := commitFile(repo, "x.txt", "x\n")
	repo.Git("revert", "--no-edit", x)
	again := addToLane(t, repo, "remade")
	commitIn(t, repo, again, "x.txt", "x\n")
	got, err := worktree.List(repo.Root(), worktree.ListOptions{Forge: unreachable})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"before", "remade"} {
		if r := rowNamed(t, got.Worktrees, name); r.Merged != "unmerged" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	wantMerged(t, repo, "remade", false)
}

// patchLog stands in a git that keeps every patch abcd hands `patch-id`, and
// returns how often the patch of commit sha was handed over.
func patchLog(t *testing.T) func(sha string) int {
	t.Helper()
	log := filepath.Join(t.TempDir(), "patches")
	shimGit(t, `for a in "$@"; do
  if [ "$a" = "patch-id" ]; then
    tee -a '`+log+`' | "$REAL" "$@"
    exit $?
  fi
done`)
	return func(sha string) int {
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(b), "commit "+sha)
	}
}

// TestOneRunReadsEachDefaultBranchCommitOnce (iss-2612230106446889): a
// listing of several unmerged branches reads each of the default branch's
// patches once, not once a branch.
func TestOneRunReadsEachDefaultBranchCommitOnce(t *testing.T) {
	repo, _ := repoWithCommit(t)
	for _, name := range []string{"one", "two", "three"} {
		p := addToLane(t, repo, name)
		commitIn(t, repo, p, name+".txt", name+"\n")
	}
	landed := []string{commitFile(repo, "m1.txt", "m1\n"), commitFile(repo, "m2.txt", "m2\n")}
	handed := patchLog(t)
	if _, err := worktree.List(repo.Root(), worktree.ListOptions{Forge: unreachable}); err != nil {
		t.Fatal(err)
	}
	for _, sha := range landed {
		if n := handed(sha); n != 1 {
			t.Errorf("the patch of %s was read %d times, want once", sha, n)
		}
	}
}

// TestARunOutOfTimeListsTheRestAsNotJudged (iss-2612230106446889): once a run's
// time has run out, the rows left are neither merged nor unmerged, and prune
// keeps them.
func TestARunOutOfTimeListsTheRestAsNotJudged(t *testing.T) {
	repo, _ := repoWithCommit(t)
	mergedWorktree(t, repo, "done")
	p := addToLane(t, repo, "wip")
	commitIn(t, repo, p, "w.txt", "w\n")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The run's time ends while the forge is asked, before any worktree is
	// judged.
	ends := func(string, ...string) (string, error) {
		cancel()
		return "[]", nil
	}
	got, err := worktree.List(repo.Root(), worktree.ListOptions{Forge: ends, Run: worktree.NewRun(ctx, repo.Root())})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"done", "wip"} {
		if r := rowNamed(t, got.Worktrees, name); r.Merged != "" || r.State != "" || !strings.Contains(r.Reason, "time ran out") {
			t.Errorf("%s: want it not judged, %+v", name, r)
		}
	}
}

// TestRebasedIsNoForARunThatEnded: the exported judgement of a rebase merge
// says no when it cannot read.
func TestRebasedIsNoForARunThatEnded(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	c := commitFile(repo, "f.py", plain)
	rebaseOnMain(repo, c)
	tip := repo.Git("rev-parse", "b")
	if !worktree.Rebased(context.Background(), repo.Root(), "main", tip) {
		t.Fatal("a rebase-merged branch reads as not rebased")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if worktree.Rebased(ctx, repo.Root(), "main", tip) {
		t.Fatal("a run that ended shows a branch rebased")
	}
}

// TestAPatchReadCutShortIsNoLanding: a `git log` that fails proves nothing,
// whatever it had written.
func TestAPatchReadCutShortIsNoLanding(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "b")
	wantMerged(t, repo, "b", true)
	shimGit(t, `for a in "$@"; do
  if [ "$a" = "-p" ]; then
    "$REAL" "$@"
    exit 128
  fi
done`)
	wantMerged(t, repo, "b", false)
}

// TestAJudgementOfItsOwnWhoseTimeIsOverIsNotMerged: with the time limit already
// past, Merged says no to branches it otherwise accepts, one held by ancestry
// and one found by content, and to a merge the forge records.
func TestAJudgementOfItsOwnWhoseTimeIsOverIsNotMerged(t *testing.T) {
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "held")
	commitFile(repo, "held.txt", "held\n")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--no-ff", "--no-edit", "held")
	repo.Git("switch", "-q", "-c", "squashed")
	commitFile(repo, "f.py", plain)
	squashOnMain(repo, "squashed")
	tip := repo.Git("rev-parse", "squashed")
	forge := []byte(`[{"headRefName":"squashed","headRefOid":"` + tip + `","baseRefName":"main","state":"MERGED"}]`)
	ask := func(prs []byte) (bool, string, worktree.Unshown) {
		return worktree.Merged(context.Background(), repo.Root(), "refs/heads/main", "refs/heads/squashed", tip, prs)
	}
	wantMerged(t, repo, "held", true)
	wantMerged(t, repo, "squashed", true)
	if merged, _, _ := ask(forge); !merged {
		t.Fatal("the forge's word does not merge it")
	}
	defer worktree.SwapSingleTimeForTest(0)()
	wantMerged(t, repo, "held", false)
	wantMerged(t, repo, "squashed", false)
	if merged, by, why := ask(forge); merged || why != worktree.OutOfTime {
		t.Errorf("after the time was over: merged %v by %q, reason %d, want out of time", merged, by, why)
	}
}

// TestAListingWhoseTimeIsOverSaysNotJudged: a listing a person runs has a
// time of its own, and a row it does not reach is not judged, in this
// repository's listing and in the listing of every lane.
func TestAListingWhoseTimeIsOverSaysNotJudged(t *testing.T) {
	repo, _ := repoWithCommit(t)
	mergedWorktree(t, repo, "done")
	defer worktree.SwapListingTimeForTest(0)()
	one, err := worktree.List(repo.Root(), worktree.ListOptions{Forge: unreachable})
	if err != nil {
		t.Fatal(err)
	}
	all, err := worktree.ListAll(worktree.AllOptions{Here: repo.Root(), Forge: unreachable})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Lanes) != 1 {
		t.Fatalf("lanes: %+v", all.Lanes)
	}
	for name, rows := range map[string][]worktree.Row{"this repository": one.Worktrees, "every lane": all.Lanes[0].Worktrees} {
		if r := rowNamed(t, rows, "done"); r.Merged != "" || r.State != "" || !strings.Contains(r.Reason, "time ran out") {
			t.Errorf("%s: want it not judged, %+v", name, r)
		}
	}
}
