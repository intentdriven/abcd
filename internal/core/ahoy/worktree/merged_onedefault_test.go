package worktree_test

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMergedReadsOneDefaultBranch: a fetch can rewrite the default branch
// while a judgement reads it. Each read by name would then be of another
// commit, and the two lists could show merged a branch that neither holds.
func TestMergedReadsOneDefaultBranch(t *testing.T) {
	repo, _ := repoWithCommit(t)
	base := repo.Git("rev-parse", "main")
	repo.Git("switch", "-q", "-c", "b")
	c1 := commitFile(repo, "x.txt", "x\n")
	commitFile(repo, "y.txt", "y\n")
	repo.Git("switch", "-q", "-c", "rewritten", base)
	commitFile(repo, "y.txt", "y\n")
	rewritten := repo.Git("rev-parse", "HEAD")
	// main holds the first commit and not the second, and the rewritten one a
	// copy of the second and not the first.
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--ff-only", c1)
	held := repo.Git("rev-parse", "main")
	wantMerged(t, repo, "b", false)
	repo.Git("reset", "-q", "--hard", rewritten)
	wantMerged(t, repo, "b", false)
	repo.Git("reset", "-q", "--hard", held)

	moved := filepath.Join(t.TempDir(), "moved")
	shimGit(t, `for a in "$@"; do
  if [ "$a" = rev-list ] && [ ! -e '`+moved+`' ]; then
    "$REAL" "$@"; st=$?
    "$REAL" -C '`+repo.Root()+`' update-ref refs/heads/main `+rewritten+`
    : > '`+moved+`'
    exit $st
  fi
done`)
	wantMerged(t, repo, "b", false)
	if _, err := os.Stat(moved); err != nil {
		t.Fatalf("the ref did not move: %v", err)
	}
}
