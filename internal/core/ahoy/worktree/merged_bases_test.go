package worktree_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// commitDated commits the working tree as it stands with the committer's date
// set to date, which no setting of git's can set.
func commitDated(t *testing.T, repo *gittest.Repo, date, msg string) string {
	t.Helper()
	repo.Git("add", "-A")
	cmd := exec.Command("git", "-C", repo.Root(), "-c", "user.email=fixture@example.invalid",
		"-c", "user.name=Fixture", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", msg)
	cmd.Env = append(repo.Env(), "GIT_COMMITTER_DATE="+date)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	return repo.Git("rev-parse", "HEAD")
}

// twoBases returns a repository whose branch b and main have two best common
// ancestors, and whose branch removed x, which main still holds: b committed
// c1, main merged it, b merged the commit of main's that added x, removed x
// and committed w, and main picked w alone. ours makes the removal part of
// b's merge commit, with no commit of its own.
func twoBases(t *testing.T, ours bool) *gittest.Repo {
	t.Helper()
	repo, _ := repoWithCommit(t)
	repo.Git("switch", "-q", "-c", "b")
	repo.Git("switch", "-q", "main")
	repo.Write("x.txt", "x\n")
	p := commitDated(t, repo, "2020-01-01T00:00:00Z", "add x")
	repo.Git("switch", "-q", "b")
	repo.Write("c1.txt", "c1\n")
	commitDated(t, repo, "2020-01-02T00:00:00Z", "c1")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--no-ff", "--no-edit", "b")
	repo.Git("switch", "-q", "b")
	if ours {
		repo.Git("merge", "-q", "--no-ff", "--no-edit", "-s", "ours", p)
	} else {
		repo.Git("merge", "-q", "--no-ff", "--no-edit", p)
		repo.Git("rm", "-q", "x.txt")
		repo.Git("commit", "-q", "-m", "remove x")
	}
	w := commitFile(repo, "w.txt", "w\n")
	repo.Git("switch", "-q", "main")
	repo.Git("cherry-pick", w)
	if n := len(strings.Fields(repo.Git("merge-base", "--all", "main", "b"))); n != 2 {
		t.Fatalf("main and b have %d best common ancestors, want 2", n)
	}
	return repo
}

// TestMergedNeedsOneCommonAncestor: with two best common ancestors the change
// since either one of them leaves out what the other holds, so content shows
// nothing merged.
func TestMergedNeedsOneCommonAncestor(t *testing.T) {
	for name, ours := range map[string]bool{"a removal in a commit of its own": false, "a removal held only in the merge commit": true} {
		t.Run(name, func(t *testing.T) {
			wantMerged(t, twoBases(t, ours), "b", false)
		})
	}
	t.Run("one of them brought by an octopus merge", func(t *testing.T) {
		repo, _ := repoWithCommit(t)
		repo.Git("switch", "-q", "-c", "b")
		repo.Git("switch", "-q", "-c", "side")
		commitFile(repo, "side.txt", "side\n")
		repo.Git("switch", "-q", "main")
		repo.Write("x.txt", "x\n")
		p := commitDated(t, repo, "2020-01-01T00:00:00Z", "add x")
		repo.Git("switch", "-q", "b")
		repo.Write("c1.txt", "c1\n")
		commitDated(t, repo, "2020-01-02T00:00:00Z", "c1")
		repo.Git("switch", "-q", "main")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", "b")
		repo.Git("switch", "-q", "b")
		repo.Git("merge", "-q", "--no-ff", "--no-edit", p, "side")
		repo.Git("rm", "-q", "x.txt")
		repo.Git("commit", "-q", "-m", "remove x")
		repo.Git("switch", "-q", "main")
		repo.Git("merge", "-q", "--squash", "b")
		repo.Git("checkout", "-q", "HEAD", "--", "x.txt")
		repo.Git("commit", "-q", "-m", "land all but the removal")
		wantMerged(t, repo, "b", false)
	})
}
