package sweep

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// standInRoot gives the repository a second commit and then, by how, makes a
// plain `rev-list --max-parents=0 HEAD` answer a commit that is not the root
// the repository stores: a refs/replace graft ("replace") or a
// .git/info/grafts line ("graft") giving the stored root a parent rooted
// elsewhere, or a commit-graph entry claiming the tip has no parents
// ("commit-graph"). It answers the commit plain git now takes for the root.
func standInRoot(t *testing.T, repo *gittest.Repo, how string) string {
	t.Helper()
	stored := repo.Git("rev-list", "--max-parents=0", "HEAD")
	repo.Write("b.txt", "b\n")
	repo.Commit("two")
	var want string
	switch how {
	case "replace", "graft":
		want = repo.Git("commit-tree", stored+"^{tree}", "-m", "another history's root")
		if how == "replace" {
			repo.Git("replace", "--graft", stored, want)
			break
		}
		info := filepath.Join(repo.Root(), ".git", "info")
		if err := os.MkdirAll(info, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(info, "grafts"), []byte(stored+" "+want+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	case "commit-graph":
		want = repo.Git("rev-parse", "HEAD")
		repo.Git("commit-graph", "write", "--reachable")
		gittest.ForgeCommitGraphRoot(t, filepath.Join(repo.Root(), ".git"), want)
	default:
		t.Fatalf("no stand-in %q", how)
	}
	if got := repo.Git("-c", "advice.graftFileDeprecated=false", "rev-list", "-n", "1", "--max-parents=0", "HEAD"); got != want {
		t.Fatalf("the %s does not stand in: plain git reads the root as %s, want %s", how, got, want)
	}
	return want
}

// TestPromotableHereReadsTheRootCommitAsStored: the check that a checkout is
// abcd's own, behind `sweep --apply`'s promotions, reads the root commit the
// repository stores. A replace ref, a graft file or a commit-graph that makes
// plain git answer abcd's root commit for another repository leaves it
// another repository, and nothing is promotable there.
func TestPromotableHereReadsTheRootCommitAsStored(t *testing.T) {
	for _, how := range []string{"replace", "graft", "commit-graph"} {
		t.Run(how, func(t *testing.T) {
			repo, _ := sweepRepo(t)
			apparent := standInRoot(t, repo, how)
			prev := promoteRootCommit
			promoteRootCommit = apparent
			t.Cleanup(func() { promoteRootCommit = prev })

			if why := promotableHere(context.Background(), repo.Root()); !strings.Contains(why, "this checkout is another repository") {
				t.Fatalf("promotableHere = %q, want the checkout read as another repository", why)
			}
		})
	}
}
