package sweep

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestADeleteIsRefusedWithSeveralCommonAncestors: a branch that removed what
// main still holds, and whose other commit main picked, has two best common
// ancestors with main, and is not proven by content.
func TestADeleteIsRefusedWithSeveralCommonAncestors(t *testing.T) {
	for name, ours := range map[string]bool{"a removal in a commit of its own": false, "a removal held only in the merge commit": true} {
		t.Run(name, func(t *testing.T) {
			repo, _ := proofRepo(t)
			commit := func(rel, content, date string) string {
				t.Helper()
				write(t, filepath.Join(repo.Root(), rel), content)
				repo.Git("add", "-A")
				// git merge-base names the newer of two bases, by the
				// committer's date.
				cmd := exec.Command("git", "-C", repo.Root(), "-c", "user.email=fixture@example.invalid",
					"-c", "user.name=Fixture", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "change "+rel)
				cmd.Env = append(gittest.Env(t), "GIT_COMMITTER_DATE="+date)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git commit: %v\n%s", err, out)
				}
				return repo.Git("rev-parse", "HEAD")
			}
			repo.Git("switch", "-q", "-c", "b")
			repo.Git("switch", "-q", "main")
			p := commit("x.txt", "x\n", "2020-01-01T00:00:00Z")
			repo.Git("switch", "-q", "b")
			commit("c1.txt", "c1\n", "2020-01-02T00:00:00Z")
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
			w := commit("w.txt", "w\n", "2020-01-03T00:00:00Z")
			repo.Git("switch", "-q", "main")
			repo.Git("cherry-pick", w)
			publish(repo)
			refusedAs(t, prove(t, DeleteProofOptions{}, localTarget(repo, "b")),
				"is merged into origin/main, as last fetched (none from ancestry, or from a rebase or squash)",
				"Merge it first")
		})
	}
}
