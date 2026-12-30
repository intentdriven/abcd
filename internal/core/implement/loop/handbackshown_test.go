package loop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A hand-back's discard removes the lane's worktree only where the drive's own
// dry run of that removal still holds just before it (iss-2611281623098395).
// Ignored files go with a worktree, so the run's record names them.

// tierFile writes one ignored file in the worktree's local tier.
func tierFile(t *testing.T, worktree, name string) string {
	t.Helper()
	path := filepath.Join(worktree, ".abcd", ".work.local", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("notes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAHandBacksDiscardNamesWhatItsDryRunListed(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	if _, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{}); err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	wantLaneGone(t, repo, l)
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, "its dry run listed") || !strings.Contains(line, ".abcd/.work.local/") {
		t.Fatalf("the record names the ignored files that went with the worktree: %q", line)
	}
}

func TestAHandBacksDiscardKeepsAWorktreeChangedAfterItsDryRun(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	was := afterRemovalShown
	t.Cleanup(func() { afterRemovalShown = was })
	var arrived string
	afterRemovalShown = func(_ context.Context, worktree string) { arrived = tierFile(t, worktree, "arrived.md") }

	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	if _, err := os.Stat(arrived); err != nil || arrived == "" {
		t.Fatalf("the worktree and what arrived in it stand: %q %v", arrived, err)
	}
	if got := repo.Git("rev-parse", "refs/heads/"+l.Branch); strings.TrimSpace(got) != tip {
		t.Fatalf("the branch stands at %s, got %s", tip, got)
	}
	if res.HandBack == nil || res.HandBack.Discarded != "" {
		t.Fatalf("nothing is recorded as discarded: %+v", res.HandBack)
	}
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, "kept its worktree and branch") || !strings.Contains(line, "dry run") {
		t.Fatalf("the record says the worktree was kept and why: %q", line)
	}
}
