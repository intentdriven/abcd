package sweep

import (
	"os"
	"path/filepath"
	"testing"
)

// TestADeleteProofReadsOneDefaultBranch: the ancestry read and the merged
// judgement are of one commit of origin's default branch, though a fetch
// rewrites it between two of their reads.
func TestADeleteProofReadsOneDefaultBranch(t *testing.T) {
	repo, _ := proofRepo(t)
	base := repo.Git("rev-parse", "main")
	commit := func(rel string) {
		t.Helper()
		write(t, filepath.Join(repo.Root(), rel), rel+"\n")
		repo.Git("add", "-A")
		repo.Git("commit", "-q", "-m", "change "+rel)
	}
	repo.Git("switch", "-q", "-c", "b")
	commit("x.txt")
	c1 := repo.Git("rev-parse", "HEAD")
	commit("y.txt")
	repo.Git("switch", "-q", "-c", "rewritten", base)
	commit("y.txt")
	rewritten := repo.Git("rev-parse", "HEAD")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--ff-only", c1)
	publish(repo)

	moved := filepath.Join(t.TempDir(), "moved")
	standInGit(t, `for a in "$@"; do
  if [ "$a" = rev-list ] && [ ! -e '`+moved+`' ]; then
    "$REAL" "$@"; st=$?
    "$REAL" -C '`+repo.Root()+`' update-ref refs/remotes/origin/main `+rewritten+`
    : > '`+moved+`'
    exit $st
  fi
done`)
	proofRefused(t, prove(t, DeleteProofOptions{}, localTarget(repo, "b")), "found no proof that")
	if _, err := os.Stat(moved); err != nil {
		t.Fatalf("the ref did not move: %v", err)
	}
}
