package worktree_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
)

// oneAncestor fails the test unless main and b have one best common ancestor,
// in a whole history.
func oneAncestor(t *testing.T, repo *gittest.Repo) {
	t.Helper()
	if n := len(strings.Fields(repo.Git("merge-base", "--all", "main", "b"))); n != 1 {
		t.Fatalf("main and b have %d best common ancestors, want 1", n)
	}
}

// pickOnMain picks commits onto main and leaves b checked out.
func pickOnMain(repo *gittest.Repo, commits ...string) {
	repo.Git("switch", "-q", "main")
	for _, c := range commits {
		repo.Git("cherry-pick", c)
	}
	repo.Git("switch", "-q", "b")
}

// TestMergedSeesWhatTheBranchTookBack: work a branch added and later removed
// leaves no trace in the diff from the ancestor to its tip. If main took only
// the addition, that diff cannot tell.
func TestMergedSeesWhatTheBranchTookBack(t *testing.T) {
	// begun returns a repository whose branch b committed x, which main,
	// after a commit of its own, has or has not picked yet.
	begun := func(t *testing.T) (*gittest.Repo, string) {
		t.Helper()
		repo, _ := repoWithCommit(t)
		repo.Git("switch", "-q", "-c", "b")
		c1 := commitFile(repo, "x.txt", "x\n")
		repo.Git("switch", "-q", "main")
		commitFile(repo, "m.txt", "m\n")
		repo.Git("switch", "-q", "b")
		return repo, c1
	}
	ends := func(t *testing.T, repo *gittest.Repo) {
		t.Helper()
		pickOnMain(repo, commitFile(repo, "w.txt", "w\n"))
		oneAncestor(t, repo)
		repo.Git("switch", "-q", "main")
		wantMerged(t, repo, "b", false)
		if merged, by := worktree.NewRun(context.Background(), repo.Root()).Merged("main", "b", repo.Git("rev-parse", "b"), nil); merged {
			t.Errorf("a listing's judgement: merged by %q", by)
		}
	}
	t.Run("in a commit", func(t *testing.T) {
		repo, c1 := begun(t)
		pickOnMain(repo, c1)
		repo.Git("rm", "-q", "x.txt")
		repo.Git("commit", "-q", "-m", "remove x")
		ends(t, repo)
	})
	t.Run("in the branch's merge commit alone", func(t *testing.T) {
		repo, c1 := begun(t)
		repo.Git("merge", "-q", "--no-commit", "--no-ff", "main")
		repo.Git("rm", "-q", "-f", "x.txt")
		repo.Git("commit", "-q", "-m", "merge main without x")
		pickOnMain(repo, c1)
		ends(t, repo)
	})
	// The branch's first commit is measured from where it started, which a
	// later merge of main moves away from.
	t.Run("main made the branch's change itself and took it back", func(t *testing.T) {
		repo, _ := begun(t)
		repo.Git("switch", "-q", "main")
		commitFile(repo, "x.txt", "x\n")
		repo.Git("switch", "-q", "b")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", "main")
		repo.Git("switch", "-q", "main")
		repo.Git("rm", "-q", "x.txt")
		repo.Git("commit", "-q", "-m", "main removes x")
		repo.Git("switch", "-q", "b")
		ends(t, repo)
	})
}

// TestMergedStillCountsATrueSquash: the stricter test for a squash must not turn
// these away. In each, main takes in one commit the branch's whole change since
// the two parted. In the first the branch also added a file and removed it
// again, which main never had and the test does not ask for.
func TestMergedStillCountsATrueSquash(t *testing.T) {
	lines := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n"
	with := func(three string) string { return strings.Replace(lines, "3\n", three+"\n", 1) }
	for name, build := range map[string]func(repo *gittest.Repo){
		"a file added and removed that main never had": func(repo *gittest.Repo) {
			commitFile(repo, "t.txt", "t\n")
			commitFile(repo, "a1.txt", "a1\n")
			repo.Git("rm", "-q", "t.txt")
			repo.Git("commit", "-q", "-m", "remove t")
		},
		"one line changed three times": func(repo *gittest.Repo) {
			commitFile(repo, "l.txt", with("three"))
			commitFile(repo, "l.txt", with("III"))
			commitFile(repo, "l.txt", with("drei"))
		},
		"main merged into the branch once": func(repo *gittest.Repo) {
			commitFile(repo, "a1.txt", "a1\n")
			repo.Git("switch", "-q", "main")
			commitFile(repo, "m.txt", "m\n")
			repo.Git("switch", "-q", "b")
			repo.Git("merge", "-q", "--no-ff", "--no-edit", "main")
			commitFile(repo, "a2.txt", "a2\n")
		},
		"main changed the same file away from the branch's lines": func(repo *gittest.Repo) {
			commitFile(repo, "l.txt", with("three"))
			commitFile(repo, "l.txt", strings.Replace(with("three"), "5\n", "five\n", 1))
			repo.Git("switch", "-q", "main")
			commitFile(repo, "l.txt", strings.Replace(lines, "11\n", "eleven\n", 1))
			repo.Git("switch", "-q", "b")
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo := cut(t, map[string]string{"l.txt": lines})
			build(repo)
			squashOnMain(repo, "b")
			oneAncestor(t, repo)
			if merged, by := mergedInto(t, repo, "b"); !merged || by != "content" {
				t.Errorf("merged %v by %q, want content", merged, by)
			}
		})
	}
}

// squashedCommits returns a repository whose branch b, of n commits, was
// squashed onto main, and b's tip.
func squashedCommits(t *testing.T, n int) (*gittest.Repo, string) {
	t.Helper()
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	for i := range n {
		commitFile(repo, "n/"+strconv.Itoa(i)+".txt", "n\n")
	}
	squashOnMain(repo, "b")
	return repo, repo.Git("rev-parse", "b")
}

// TestASquashOfAHundredCommitsIsJudged: a squash is tested once from every
// earlier state of the branch, each test a git process, all in one temporary
// repository that is gone on return.
func TestASquashOfAHundredCommitsIsJudged(t *testing.T) {
	repo, tip := squashedCommits(t, 100)
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	made := filepath.Join(t.TempDir(), "repositories")
	shimGit(t, `for a in "$@"; do
  case "$a" in --git-dir=*) echo "$a" >> '`+made+`' ;; esac
done`)
	defer worktree.SwapSingleTimeForTest(time.Hour)()
	start := time.Now()
	merged, by, _ := worktree.Merged(context.Background(), repo.Root(), "main", "b", tip, nil)
	t.Logf("one judgement of a squashed branch of 100 commits took %s", time.Since(start).Round(time.Millisecond))
	if !merged || by != "content" {
		t.Fatalf("merged %v by %q, want content", merged, by)
	}
	b, err := os.ReadFile(made)
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Fields(string(b))
	repos := map[string]bool{}
	for _, a := range asked {
		repos[a] = true
	}
	if len(asked) != 101 || len(repos) != 1 {
		t.Errorf("%d merges in %d repositories, want the replay and a merge from each of 100 states, in one", len(asked), len(repos))
	}
	left, err := os.ReadDir(temp)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		if strings.HasPrefix(e.Name(), "abcd-replay-") {
			t.Errorf("the judgement left %s behind", e.Name())
		}
	}
}

// TestASingleJudgementBoundsTheStatesItAsksAbout: each of those tests uses one
// of the replays a single judgement is allowed. A branch that needs more is
// reported as not judged in full, while a listing's run, which has no such cap,
// works through them all.
func TestASingleJudgementBoundsTheStatesItAsksAbout(t *testing.T) {
	repo, tip := squashedCommits(t, 257)
	defer worktree.SwapSingleTimeForTest(time.Hour)()
	merged, by, why := worktree.Merged(context.Background(), repo.Root(), "main", "b", tip, nil)
	if merged || why != worktree.NotInFull {
		t.Errorf("merged %v by %q, reason %d; want not judged in full", merged, by, why)
	}
	if merged, by := worktree.NewRun(context.Background(), repo.Root()).Merged("main", "b", tip, nil); !merged {
		t.Errorf("a run of its own: merged %v by %q, want merged", merged, by)
	}
}
