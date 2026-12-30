package loop

import (
	"context"
	"io/fs"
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
	if named, lane := printedDiscard(t, r.Remedy); named != runID || lane != l.ID {
		t.Fatalf("the way out names this run's lane: %q %q", named, lane)
	}
	if _, err := os.Stat(late); err != nil {
		t.Fatalf("the lane's worktree and the file written after the dry run stay: %v", err)
	}
	if gitErr(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch) != nil {
		t.Fatal("the lane's branch stays")
	}
}

// removalCap lowers the removal row's entry cap for one test.
func removalCap(t *testing.T, n int) {
	t.Helper()
	was := maxRemovalEntries
	t.Cleanup(func() { maxRemovalEntries = was })
	maxRemovalEntries = n
}

// TestALandingKeepsALaneWorktreeThatChangedAfterItsRemovalsDryRun: the land
// step's own retirement of a merged lane keeps a worktree written in after
// the removal's dry run, as the build's closing does: the lane is done, its
// worktree and branch stay, and the landing's record entry says why.
func TestALandingKeepsALaneWorktreeThatChangedAfterItsRemovalsDryRun(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	sweepCalls(t, func(string) string { return "" })
	late := filepath.Join(l.Worktree, ".abcd", ".work.local", "late.md")
	onRemovalShown(t, func(string) {
		if err := os.MkdirAll(filepath.Dir(late), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(late, []byte("written after the dry run\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	})

	f.merged(t, l.HeadSHA)
	if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
		t.Fatalf("the landing goes through: %v", err)
	}
	if _, err := os.Stat(late); err != nil {
		t.Fatalf("the file written after the dry run stays: %v", err)
	}
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil || st.Lanes[0].Stage != StageDone {
		t.Fatalf("the lane is done: %+v, %v", st.Lanes, err)
	}
	if !slices.ContainsFunc(st.Record, func(e Entry) bool {
		return e.Stage == string(StageLand) && strings.Contains(e.Note, "landed") &&
			strings.Contains(e.Note, "kept its worktree and branch") && strings.Contains(e.Note, ".abcd/.work.local/")
	}) {
		t.Fatalf("the landing's record says the worktree was kept and why: %+v", st.Record)
	}
}

// TestALaneWorktreeTooLargeForItsRemovalsDryRunIsKeptSayingWhatToDo: a
// worktree whose untracked and ignored files exceed what the removal's row
// reads is kept, and the record says what the person can do about it rather
// than to run the build again.
func TestALaneWorktreeTooLargeForItsRemovalsDryRunIsKeptSayingWhatToDo(t *testing.T) {
	f, l := mergedLaneFixture(t)
	f.mergeCommit(t, l.Landing.Pushed)
	removalCap(t, 1)
	if _, err := Start(f.repo.Root(), "itd-10", Options{noReserve: true}); err != nil {
		t.Fatalf("the build resumes the run: %v", err)
	}
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("the lane's worktree is kept: %v", err)
	}
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(st.Record, func(e Entry) bool {
		return e.Lane == l.ID && strings.Contains(e.Note, "kept its worktree and branch") &&
			strings.Contains(e.Note, "more than 1 files and directories") && strings.Contains(e.Note, "by its own path") &&
			strings.Contains(e.Note, "running the step again does not try this lane's removal again") &&
			strings.Contains(e.Note, "`abcd sweep` lists the worktree once it can be cleared")
	}) {
		t.Fatalf("the record says the row was too large and what to do: %+v", st.Record)
	}
	// The lane has ended, so running the step again removes nothing of it.
	if slices.ContainsFunc(st.Record, func(e Entry) bool { return strings.Contains(e.Note, "run the step again") }) {
		t.Fatalf("the record sends nobody to a step that removes nothing: %+v", st.Record)
	}
}

// TestADiscardOfALaneTooLargeForItsRemovalsDryRunSaysWhatToDo: the held
// discard of such a lane is refused, and its remedy names what the person
// can do instead of running the discard again.
func TestADiscardOfALaneTooLargeForItsRemovalsDryRunSaysWhatToDo(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	laneCommit(t, repo, l, "one.txt")
	big := filepath.Join(l.Worktree, ".abcd", ".work.local", "big")
	if err := os.MkdirAll(big, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(big, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	removalCap(t, 2)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	r, ok := AsRefusal(err)
	if !ok || !strings.Contains(r.Remedy, "by its own path") || !strings.Contains(r.Remedy, "git worktree remove") {
		t.Fatalf("the refusal's remedy says what the person can do: %v", err)
	}
	if _, err := os.Stat(big); err != nil {
		t.Fatalf("nothing of the lane is removed: %v", err)
	}
}

// TestARemovalRowPastItsCapNamesTheWholeAndTheLargest: the cap is the whole
// worktree's, so the row says its untracked and ignored paths together pass
// it and names the largest of them, not the path the count ran out at; the
// held discard says what to do once, in its remedy.
func TestARemovalRowPastItsCapNamesTheWholeAndTheLargest(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	laneCommit(t, repo, l, "one.txt")
	big := filepath.Join(l.Worktree, ".abcd", ".work.local", "big")
	if err := os.MkdirAll(big, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a", "b", "c", "d"} {
		if err := os.WriteFile(filepath.Join(big, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tier := 0
	if err := filepath.WalkDir(filepath.Join(l.Worktree, ".abcd", ".work.local"), func(string, fs.DirEntry, error) error {
		tier++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"u1.txt", "u2.txt"} {
		if err := os.WriteFile(filepath.Join(l.Worktree, n), []byte(n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	removalCap(t, tier+1)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	r, ok := AsRefusal(err)
	if !ok {
		t.Fatalf("the discard is refused: %v", err)
	}
	if !strings.Contains(r.Reason, "together") || !strings.Contains(r.Reason, "the largest is .abcd/.work.local/") || strings.Contains(r.Reason, "u2.txt holds") {
		t.Errorf("the reason names the whole and its largest path: %s", r.Reason)
	}
	if strings.Contains(r.Reason, "git worktree remove") || !strings.Contains(r.Remedy, "git worktree remove") {
		t.Errorf("what to do is said once, in the remedy: reason %q, remedy %q", r.Reason, r.Remedy)
	}
}
