//go:build unix

package gitleaks

import (
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestRefusesABinaryBesideAHeldLane: the trees around a lane a fenced launch
// holds cannot be told, so a gitleaks in the main checkout is refused from the
// lane rather than judged against the lane alone.
func TestRefusesABinaryBesideAHeldLane(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("one")
	lane := filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", lane)
	bin := filepath.Join(repo.Root(), "bin", "gitleaks")
	writeExecutable(t, bin)
	gittest.HoldLane(t, lane)
	assertRefused(t, newTrustProbe(bin), lane, Config{Enabled: true})
}
