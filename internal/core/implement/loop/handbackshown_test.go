package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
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

// lockBranchAtRemoval leaves, once the removal's dry run is drawn, the lock
// another git process holds on the lane's branch: the worktree is removed all
// the same, and the branch's delete, the step after it, fails.
func lockBranchAtRemoval(t *testing.T, repo *gittest.Repo, branch string) {
	t.Helper()
	lock := filepath.Join(repo.Root(), ".git", "refs", "heads", filepath.FromSlash(branch)+".lock")
	onRemovalShown(t, func(string) {
		if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(lock, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	})
}

// wantWentNamed fails the test unless said names what went with the worktree.
func wantWentNamed(t *testing.T, said string) {
	t.Helper()
	if !strings.Contains(said, "its dry run listed") || !strings.Contains(said, ".abcd/.work.local/") {
		t.Fatalf("the ignored files that went with the worktree are named: %q", said)
	}
}

// wantBranchDeleteRefused fails the test unless err is the refusal of the
// branch's delete, after the worktree was removed, naming what went with it.
func wantBranchDeleteRefused(t *testing.T, err error, l Lane) {
	t.Helper()
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "could not delete") {
		t.Fatalf("the branch's delete is what was refused: %+v", r)
	}
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the worktree was removed before the delete: %v", err)
	}
	wantWentNamed(t, r.Reason)
}

// TestAHandBacksDiscardWhoseBranchDeleteFailsNamesWhatWentWithTheWorktree:
// the next hand-in finds no worktree and draws nothing, so the refusal is
// where the names are.
func TestAHandBacksDiscardWhoseBranchDeleteFailsNamesWhatWentWithTheWorktree(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	lockBranchAtRemoval(t, repo, l.Branch)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	wantBranchDeleteRefused(t, err, l)
}

func TestAPersonsDiscardNamesWhatWentWithTheWorktree(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err != nil {
		t.Fatalf("the discard goes through: %v", err)
	}
	wantLaneGone(t, repo, l)
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range st.Record {
		if e.Stage == "discard" {
			wantWentNamed(t, e.Note)
			return
		}
	}
	t.Fatalf("the run records the discard:\n%s", recordText(st))
}

func TestAPersonsDiscardWhoseBranchDeleteFailsNamesWhatWentWithTheWorktree(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	lockBranchAtRemoval(t, repo, l.Branch)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	wantBranchDeleteRefused(t, err, l)
}

// wantKeptHandBack hands the lane back and fails the test unless the hand-back
// is taken with the worktree and branch kept; it returns the record's line.
func wantKeptHandBack(t *testing.T, repo *gittest.Repo, runID string, l Lane, dir string) string {
	t.Helper()
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Discarded != "" {
		t.Fatalf("nothing is recorded as discarded: %+v", res.HandBack)
	}
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("the worktree stands: %v", err)
	}
	if gitErr(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch) != nil {
		t.Fatal("the branch stands")
	}
	return handedBackLine(t, repo, runID)
}

// TestAHandBackKeptForAWorktreeTooLargeToListNamesAWayOut: the hand-back is
// taken, so no later step tries the removal again; the record names what does.
func TestAHandBackKeptForAWorktreeTooLargeToListNamesAWayOut(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	notes := tierFile(t, l.Worktree, "notes.md")
	removalCap(t, 1)
	line := wantKeptHandBack(t, repo, runID, l, dir)
	for _, want := range []string{"by its own path", "abcd implement step --discard " + l.ID, "git worktree remove --force"} {
		if !strings.Contains(line, want) {
			t.Fatalf("the record names a way out (%q): %q", want, line)
		}
	}
	// The way it names works: the listed paths removed, the discard ends it.
	if err := os.RemoveAll(filepath.Dir(notes)); err != nil {
		t.Fatal(err)
	}
	if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err != nil {
		t.Fatalf("the named discard ends the lane: %v", err)
	}
	wantLaneGone(t, repo, l)
}

// TestAHandBacksDiscardKeepsAWorktreeWhoseRowCannotBeRead: two rows that
// could not be read are never the same row.
func TestAHandBacksDiscardKeepsAWorktreeWhoseRowCannotBeRead(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	locked := filepath.Dir(tierFile(t, l.Worktree, "locked/notes.md"))
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if line := wantKeptHandBack(t, repo, runID, l, dir); !strings.Contains(line, "could not be drawn") {
		t.Fatalf("the record says the row could not be drawn: %q", line)
	}
}
