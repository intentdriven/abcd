package checklist_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// fencedCheckout is a linked worktree holding a checklist a write would keep.
func fencedCheckout(t *testing.T) (lane string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("one")
	lane = filepath.Join(t.TempDir(), "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", lane)
	if err := os.MkdirAll(abs(lane, checklist.TierRelPath), 0o755); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(lane, checklist.FileRelPath), marshal(t, sample()))
	return lane
}

// TestTheChecklistOfALaneInAFencedLaunchSaysSo (itd-2610161621364075,
// criterion 2): git cannot be asked there whether the files are tracked, so
// the reader shows nothing and a write is refused, each saying the lane is in
// a fenced launch, and no git starts; once the launch ends the list is read.
func TestTheChecklistOfALaneInAFencedLaunchSaysSo(t *testing.T) {
	lane := fencedCheckout(t)
	_, restore := gittest.HoldLane(t, lane)
	starts := gittest.RecordGit(t)
	before := readFile(t, abs(lane, checklist.FileRelPath))

	const want = "No checklist to show: this working copy is in a fenced launch, so abcd asks git nothing in it until the launch ends."
	if got := checklist.Read(lane); got.Source != checklist.FromNothing || got.Reason != want {
		t.Errorf("Read = %+v, want nothing shown: %q", got, want)
	}
	called := false
	err := checklist.Update(lane, func(checklist.Result) (checklist.Checklist, error) {
		called = true
		return sample(), nil
	})
	if !errors.Is(err, checklist.ErrLaneHeld) || !errors.Is(err, gitutil.ErrLaneHeld) || called {
		t.Errorf("Update = %v (change ran: %v), want ErrLaneHeld", err, called)
	}
	if err := checklist.WriteForTest(lane, sample()); !errors.Is(err, checklist.ErrLaneHeld) {
		t.Errorf("Write = %v, want ErrLaneHeld", err)
	}
	if !bytes.Equal(readFile(t, abs(lane, checklist.FileRelPath)), before) {
		t.Error("the checklist was written")
	}
	if s := starts(); len(s) != 0 {
		t.Errorf("git started: %q", s)
	}

	restore()
	if got := checklist.Read(lane); got.Source != checklist.FromFile {
		t.Errorf("once the launch has ended: %+v", got)
	}
}

// TestTheChecklistOfALaneWhoseGitFileCannotBeReadIsNotShown: a launch may hold
// it, so git is not asked.
func TestTheChecklistOfALaneWhoseGitFileCannotBeReadIsNotShown(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	lane := fencedCheckout(t)
	if err := os.Chmod(filepath.Join(lane, ".git"), 0); err != nil {
		t.Fatal(err)
	}
	starts := gittest.RecordGit(t)
	const want = "No checklist to show: this working copy's .git file cannot be read, so abcd cannot tell whether a fenced launch holds it."
	if got := checklist.Read(lane); got.Source != checklist.FromNothing || got.Reason != want {
		t.Errorf("Read = %+v, want %q", got, want)
	}
	if s := starts(); len(s) != 0 {
		t.Errorf("git started: %q", s)
	}
}
