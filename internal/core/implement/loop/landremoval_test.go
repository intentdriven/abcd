package loop

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The drive's own dry run of a lane worktree's removal (iss-2611281623098395):
// a drive runs unattended, so nobody runs the removal's dry run for it. The
// step that retires a landed lane draws the removal's dry-run row itself before
// anything is removed, and removes the worktree only when the row it draws
// again immediately before the removal is the same.

// onRemovalShown runs act once the removal's dry run is drawn and before
// anything of the lane is removed.
func onRemovalShown(t *testing.T, act func(worktree string)) {
	t.Helper()
	was := afterRemovalShown
	t.Cleanup(func() { afterRemovalShown = was })
	afterRemovalShown = func(_ context.Context, worktree string) { act(worktree) }
}

// TestALaneWorktreeThatChangedAfterItsRemovalsDryRunIsKept: a file written in
// the lane's worktree after the removal's dry run was drawn, here in its own
// local tier, which goes with the worktree, is not removed: the lane is closed,
// since its pull request merged, but its worktree and branch are kept and the
// run's record names what changed.
func TestALaneWorktreeThatChangedAfterItsRemovalsDryRunIsKept(t *testing.T) {
	f, l := mergedLaneFixture(t)
	m := f.mergeCommit(t, l.Landing.Pushed)
	late := filepath.Join(l.Worktree, ".abcd", ".work.local", "late.md")
	onRemovalShown(t, func(string) {
		if err := os.MkdirAll(filepath.Dir(late), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(late, []byte("written after the dry run\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	})

	res, err := Start(f.repo.Root(), "itd-10", Options{noReserve: true})
	if err != nil {
		t.Fatalf("the build resumes the run: %v", err)
	}
	if len(res.Closed) != 1 || res.Closed[0] != (ClosedLane{Lane: l.ID, PR: 7, Merged: m}) {
		t.Fatalf("the merged lane is closed: %+v", res.Closed)
	}
	if _, err := os.Stat(late); err != nil {
		t.Fatalf("the file written after the dry run stays: %v", err)
	}
	if out := f.repo.Git("branch", "--list", l.Branch); strings.TrimSpace(out) == "" {
		t.Fatal("the lane keeps its branch, which its kept worktree has checked out")
	}
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(st.Record, func(e Entry) bool {
		return e.Lane == l.ID && strings.Contains(e.Note, "kept its worktree and branch") &&
			strings.Contains(e.Note, ".abcd/.work.local/") && strings.Contains(e.Note, "dry run")
	}) {
		t.Fatalf("the run's record says the worktree was kept, naming what changed since its dry run: %+v", st.Record)
	}
}

// TestALaneWorktreesRemovalNamesWhatItsDryRunListed: an undisturbed removal
// goes ahead, and the run's record names what the dry run listed beyond the
// commits, which went with the worktree: the lane's own local tier, where the
// fixture's preflight receipt stands.
func TestALaneWorktreesRemovalNamesWhatItsDryRunListed(t *testing.T) {
	f, l := mergedLaneFixture(t)
	f.mergeCommit(t, l.Landing.Pushed)
	shown := 0
	onRemovalShown(t, func(worktree string) {
		if filepath.Clean(worktree) != filepath.Clean(l.Worktree) {
			t.Errorf("the dry run is drawn for the lane's worktree %s, not %s", l.Worktree, worktree)
		}
		shown++
	})

	if _, err := Start(f.repo.Root(), "itd-10", Options{noReserve: true}); err != nil {
		t.Fatalf("the build resumes the run: %v", err)
	}
	if shown != 1 {
		t.Fatalf("the removal's dry run is drawn once before the removal, not %d times", shown)
	}
	if _, err := os.Stat(l.Worktree); !os.IsNotExist(err) {
		t.Fatalf("the merged lane's worktree is removed: %v", err)
	}
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(st.Record, func(e Entry) bool {
		return e.Lane == l.ID && strings.Contains(e.Note, "removing its worktree and branch") &&
			strings.Contains(e.Note, "its dry run listed") && strings.Contains(e.Note, ".abcd/.work.local/")
	}) {
		t.Fatalf("the run's record names what the removal's dry run listed: %+v", st.Record)
	}
}

// TestADiscardRefusesALaneWorktreeThatChangedAfterItsRemovalsDryRun: the held
// discard, a person's command, draws the removal's dry run too, and a worktree
// written in after it was drawn is refused rather than kept: nothing of the
// lane is removed, and the refusal names what changed.
func TestADiscardRefusesALaneWorktreeThatChangedAfterItsRemovalsDryRun(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	laneCommit(t, repo, l, "one.txt")
	late := filepath.Join(l.Worktree, ".abcd", ".work.local", "late.md")
	onRemovalShown(t, func(string) {
		if err := os.MkdirAll(filepath.Dir(late), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(late, []byte("written after the dry run\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	})

	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	r, ok := AsRefusal(err)
	if !ok || !strings.Contains(r.Reason, "dry run") || !strings.Contains(r.Reason, ".abcd/.work.local/") {
		t.Fatalf("the discard is refused, naming what changed since the removal's dry run: %v", err)
	}
	if _, err := os.Stat(late); err != nil {
		t.Fatalf("the lane's worktree and the file written after the dry run stay: %v", err)
	}
	if gitErr(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch) != nil {
		t.Fatal("the lane's branch stays")
	}
}
