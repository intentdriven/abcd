package worktree_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestMergedIsNotSwayedByCommitDates: git orders its listing by commit date,
// and with dates out of order it can name, among the default branch's own
// commits, one the branch already holds. Such a commit is where the branch
// came from, never where it landed.
func TestMergedIsNotSwayedByCommitDates(t *testing.T) {
	const early = "2001-01-01T00:00:00Z"
	// reverted returns a repository where main added the files and removed
	// them again, and branch b then adds them back, a commit a file, dated
	// long before.
	reverted := func(t *testing.T) (repo *gittest.Repo, mine []string) {
		t.Helper()
		repo, _ = repoWithCommit(t)
		for i := range 10 {
			repo.Write(fmt.Sprintf("f%d.txt", i), fmt.Sprintln(i))
		}
		repo.Commit("add them")
		repo.Git("revert", "--no-edit", "HEAD")
		repo.Git("switch", "-q", "-c", "b")
		for i := range 10 {
			repo.Write(fmt.Sprintf("f%d.txt", i), fmt.Sprintln(i))
			mine = append(mine, commitDated(t, repo, early, fmt.Sprintf("add %d again", i)))
		}
		repo.Git("switch", "-q", "main")
		return repo, mine
	}
	t.Run("the whole change", func(t *testing.T) {
		repo, _ := reverted(t)
		commitFile(repo, "m.txt", "m\n")
		wantMerged(t, repo, "b", false)
	})
	t.Run("one commit of a rebase", func(t *testing.T) {
		repo, _ := repoWithCommit(t)
		x := commitFile(repo, "x.txt", "x\n")
		repo.Git("revert", "--no-edit", x)
		repo.Git("switch", "-q", "-c", "b")
		repo.Write("x.txt", "x\n")
		mine := []string{commitDated(t, repo, early, "add x again")}
		for i := range 9 {
			repo.Write(fmt.Sprintf("f%d.txt", i), fmt.Sprintln(i))
			mine = append(mine, commitDated(t, repo, early, fmt.Sprintf("add %d", i)))
		}
		rebaseOnMain(repo, mine[1:]...)
		wantMerged(t, repo, "b", false)
		if worktree.Rebased(context.Background(), repo.Root(), "main", repo.Git("rev-parse", "b")) {
			t.Error("Rebased says yes")
		}
	})
}

// TestARefusalAsksForANewerGitOnlyWhereOneCouldHelp: a commit the branch
// already holds confirms nothing on any git, so its patch id is no reason to
// ask for a newer one.
func TestARefusalAsksForANewerGitOnlyWhereOneCouldHelp(t *testing.T) {
	const early = "2001-01-01T00:00:00Z"
	repo, _ := repoWithCommit(t)
	for i := range 10 {
		repo.Write("f"+strconv.Itoa(i)+".txt", "f\n")
	}
	repo.Commit("add them")
	added := repo.Git("rev-parse", "HEAD")
	repo.Git("revert", "--no-edit", "HEAD")
	repo.Git("switch", "-q", "-c", "b")
	for i := range 10 {
		repo.Write("f"+strconv.Itoa(i)+".txt", "f\n")
		commitDated(t, repo, early, "add again "+strconv.Itoa(i))
	}
	repo.Git("switch", "-q", "main")
	commitFile(repo, "m.txt", "m\n")
	if !strings.Contains(repo.Git("rev-list", "b..main"), added) {
		t.Fatal("git does not list the commit the branch holds among main's own, so this test proves nothing")
	}
	defer gitutil.SwapGitVersionForTest(func() (string, error) { return "git version 2.39.5", nil })()
	oldMergeTree(t)
	merged, by, why := worktree.Merged(context.Background(), repo.Root(), "main", "b", repo.Git("rev-parse", "b"), nil)
	if merged || why != worktree.NotLanded {
		t.Errorf("merged %v by %q, reason %d; want not merged, not landed", merged, by, why)
	}
}
