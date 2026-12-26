package sweep

import (
	"path/filepath"
	"testing"
)

// TestADeleteIsRefusedForWhatTheBranchTookBack: the branch adds a file and
// removes it again, main picks the addition and the branch's other commit, and
// the delete is refused all the same.
func TestADeleteIsRefusedForWhatTheBranchTookBack(t *testing.T) {
	for name, inMerge := range map[string]bool{"in a commit": false, "in the branch's merge commit alone": true} {
		t.Run(name, func(t *testing.T) {
			repo, _ := proofRepo(t)
			commit := func(rel string) string {
				t.Helper()
				write(t, filepath.Join(repo.Root(), rel), rel+"\n")
				repo.Git("add", "-A")
				repo.Git("commit", "-q", "-m", "change "+rel)
				return repo.Git("rev-parse", "HEAD")
			}
			pick := func(c string) {
				repo.Git("switch", "-q", "main")
				repo.Git("cherry-pick", c)
				repo.Git("switch", "-q", "b")
			}
			repo.Git("switch", "-q", "-c", "b")
			c1 := commit("x.txt")
			repo.Git("switch", "-q", "main")
			commit("m.txt")
			repo.Git("switch", "-q", "b")
			if inMerge {
				repo.Git("merge", "-q", "--no-commit", "--no-ff", "main")
				repo.Git("rm", "-q", "-f", "x.txt")
				repo.Git("commit", "-q", "-m", "merge main without x")
				pick(c1)
			} else {
				pick(c1)
				repo.Git("rm", "-q", "x.txt")
				repo.Git("commit", "-q", "-m", "remove x")
			}
			pick(commit("w.txt"))
			repo.Git("switch", "-q", "main")
			publish(repo)
			refusedAs(t, prove(t, DeleteProofOptions{}, localTarget(repo, "b")),
				"is merged into origin/main, as last fetched (none from ancestry, or from a rebase or squash)",
				"Merge it first")
		})
	}
}
