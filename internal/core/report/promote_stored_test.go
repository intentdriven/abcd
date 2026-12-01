package report

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// standInRoot gives the repository a second commit and then, by how, makes a
// plain `rev-list --max-parents=0 HEAD` answer a commit that is not the root
// the repository stores: a refs/replace graft ("replace") or a
// .git/info/grafts line ("graft") giving the stored root a parent rooted
// elsewhere, or a commit-graph entry claiming the tip has no parents
// ("commit-graph"). It answers the commit plain git now takes for the root.
func standInRoot(t *testing.T, r *gittest.Repo, how string) string {
	t.Helper()
	stored := r.Git("rev-list", "--max-parents=0", "HEAD")
	r.Write("b.txt", "b\n")
	r.Commit("two")
	var want string
	switch how {
	case "replace", "graft":
		want = r.Git("commit-tree", stored+"^{tree}", "-m", "another history's root")
		if how == "replace" {
			r.Git("replace", "--graft", stored, want)
			break
		}
		info := filepath.Join(r.Root(), ".git", "info")
		if err := os.MkdirAll(info, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(info, "grafts"), []byte(stored+" "+want+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	case "commit-graph":
		want = r.Git("rev-parse", "HEAD")
		r.Git("commit-graph", "write", "--reachable")
		gittest.ForgeCommitGraphRoot(t, filepath.Join(r.Root(), ".git"), want)
	default:
		t.Fatalf("no stand-in %q", how)
	}
	if got := r.Git("-c", "advice.graftFileDeprecated=false", "rev-list", "-n", "1", "--max-parents=0", "HEAD"); got != want {
		t.Fatalf("the %s does not stand in: plain git reads the root as %s, want %s", how, got, want)
	}
	return want
}

// TestPromoteReadsTheRootCommitAsStored: Promote's check that the ledger is
// abcd's own reads the root commit the repository stores. A replace ref, a
// graft file or a commit-graph that makes plain git answer abcd's root commit
// for another repository is refused as another repository, and nothing is
// written: not the capture, not the promoted log, not the move.
func TestPromoteReadsTheRootCommitAsStored(t *testing.T) {
	for _, how := range []string{"replace", "graft", "commit-graph"} {
		t.Run(how, func(t *testing.T) {
			home := sandbox(t, time.Date(2026, 9, 23, 15, 0, 0, 0, time.UTC))
			other := committedRepo(t)
			t.Cleanup(SetAbcdRootCommitForTest(standInRoot(t, other, how)))
			f, err := File(mustParse(t, filled(t)), Sender{Key: strings.Repeat("a", 40), Name: "elsewhere"})
			if err != nil {
				t.Fatal(err)
			}

			_, err = Promote(other.Root(), f.ID, nil)
			if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "abcd's own checkout") {
				t.Fatalf("Promote = %v, want a refusal naming abcd's own checkout", err)
			}
			if st := other.Git("-c", "advice.graftFileDeprecated=false", "status", "--porcelain", "--untracked-files=all"); st != "" {
				t.Errorf("a refused promotion wrote into the repository:\n%s", st)
			}
			if _, err := os.Stat(abcdhome.Path(home, "inbox", promotedLogName)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("a refused promotion recorded itself (%v)", err)
			}
		})
	}
}
