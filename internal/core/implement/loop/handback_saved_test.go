package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// A lane that hands its own work back has its commits saved first, to a bundle
// in the run's directory, as a person's discard saves them
// (iss-2612230824596066, dcn-2612231123375374): nothing is removed before the
// save has succeeded, and the branch is deleted only at the tip that was saved.

// handingLaneBack writes, in the lane's directory, a receipt that hands the
// lane's work back with its report, and returns the receipt's path.
func handingLaneBack(t *testing.T, runID string, l Lane, dir string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ReportFileName), []byte("The two steps cannot both hold.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return writeReceipt(t, dir, LaneReceipt{SchemaVersion: ReceiptSchemaVersion, RunID: runID, Lane: l.ID, Branch: l.Branch,
		Report: ReportFileName, Model: "claude-mythos-5",
		HandBack: &LaneHandBack{Kind: HandBackDesignFinding, Reason: "step 1 writes the file step 2 says is never written", Home: "the spec"}})
}

// handedBackLine is the run record's line of the lane's own hand-back.
func handedBackLine(t *testing.T, repo *gittest.Repo, runID string) string {
	t.Helper()
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range st.Record {
		if e.Stage == string(StageHandedBack) && e.Issue == "" {
			return e.Note
		}
	}
	t.Fatalf("the run records the lane's hand-back:\n%s", recordText(st))
	return ""
}

// wantHandBackSaved wants a hand-back to have saved the lane's branch at tip to
// a bundle that verifies, named it in the result and in the run's record, and
// then removed the lane's worktree and branch.
func wantHandBackSaved(t *testing.T, repo *gittest.Repo, runID string, res StepResult, l Lane, tip string) {
	t.Helper()
	if res.HandBack == nil || res.HandBack.Discarded != tip {
		t.Fatalf("the result names the discarded head %s: %+v", tip, res.HandBack)
	}
	wantBundled(t, repo, runID, res, l.Branch, tip)
	repo.Git("bundle", "verify", filepath.Join(repo.Root(), filepath.FromSlash(res.Bundle)))
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, res.Bundle) || !strings.Contains(line, "git fetch "+res.Bundle+" "+l.Branch) {
		t.Fatalf("the record line names the bundle and how to restore it: %q", line)
	}
	wantLaneGone(t, repo, l)
}

// wantLaneGone wants the lane's worktree and branch removed.
func wantLaneGone(t *testing.T, repo *gittest.Repo, l Lane) {
	t.Helper()
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lane's worktree is removed: %v", err)
	}
	if gitErr(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+l.Branch) == nil {
		t.Fatal("the lane's branch is deleted")
	}
}

// standInSave stands a save in for saveBundle until the test ends.
func standInSave(t *testing.T, stand func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, runID string, lane Lane) (string, int, string, error)) {
	t.Helper()
	old := saveBundle
	t.Cleanup(func() { saveBundle = old })
	saveBundle = func(root *os.Root, repoRoot, runID string, lane Lane) (string, int, string, error) {
		return stand(old, root, repoRoot, runID, lane)
	}
}

func TestAnImplementersHandBackSavesTheLanesCommits(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tip := laneCommit(t, repo, l, "two.txt")
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

func TestARunWithMembersThatHandsEveryIssueBackSavesTheLanesCommits(t *testing.T) {
	repo, _, runID, l, dir := bundleAwaiting(t)
	bundleFix(t, repo, l, bundleLead)
	tip := bundleFix(t, repo, l, bundleTwo)
	rc := goodReceipt(t, runID, l, dir)
	rc.HandBacks = []IssueHandBack{handingBack(bundleLead), handingBack(bundleTwo), handingBack(bundleThree)}
	res, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("a receipt handing every issue back is taken: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

// TestAHandBackOfALaneWithNoCommitsOfItsOwnSavesNoBundle: nothing to save is
// no reason to refuse the hand-back.
func TestAHandBackOfALaneWithNoCommitsOfItsOwnSavesNoBundle(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("a lane with no commit of its own is handed back: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Discarded != l.BaseSHA || res.Bundle != "" || len(bundlesIn(t, repo, runID)) != 0 {
		t.Fatalf("handed back at its base with no bundle: %+v %v", res, bundlesIn(t, repo, runID))
	}
	if line := handedBackLine(t, repo, runID); strings.Contains(line, ".bundle") {
		t.Fatalf("the record line names no bundle: %q", line)
	}
	wantLaneGone(t, repo, l)
}

func TestAHandBackWhoseSaveFailsRemovesNothing(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	standInSave(t, func(func(*os.Root, string, string, Lane) (string, int, string, error), *os.Root, string, string, Lane) (string, int, string, error) {
		return "", 0, "", errors.New("the disk is full")
	})
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a hand-back whose commits cannot be saved is refused")
	}
	r := mustRefusal(t, err)
	receipt := RunRelDir + "/" + runID + "/" + l.ID + "/" + ReceiptFileName
	if !strings.Contains(r.Reason, "could not be saved before its branch is deleted: the disk is full") ||
		!strings.Contains(r.Remedy, "abcd implement receipt "+receipt) || !strings.Contains(r.Remedy, "nothing was removed") {
		t.Fatalf("the refusal says why and names the receipt to hand back again: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
}

// TestAHandBackDeletesTheBranchOnlyAtTheTipItSaved: a branch that moves after
// its commits were saved is refused, not deleted, and the next hand-in saves
// it where it stands.
func TestAHandBackDeletesTheBranchOnlyAtTheTipItSaved(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	saved := laneCommit(t, repo, l, "one.txt")
	moved := ""
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, at, err := save(root, repoRoot, id, lane)
		if moved == "" {
			moved = laneCommit(t, repo, l, "two.txt")
		}
		return rel, n, at, err
	})
	path := handingLaneBack(t, runID, l, dir)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a branch that moved since it was saved is not deleted")
	}
	mustRefusal(t, err)
	if got := strings.TrimSpace(repo.Git("rev-parse", "refs/heads/"+l.Branch)); got != moved {
		t.Fatalf("the branch is kept at its new tip %s: %s", moved, got)
	}
	b := bundlesIn(t, repo, runID)
	if len(b) != 1 || !strings.Contains(b[0], saved[:12]) {
		t.Fatalf("the saved tip's bundle stays: %v", b)
	}
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("handed in again, the hand-back saves the new tip: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, moved)
}

// TestAHandBackWhoseWorktreeCannotBeRemovedTakesItsBundleAway: the branch
// still holds the commits and the next hand-in writes the bundle under the
// same name, so the one this hand-in made goes with the refusal.
func TestAHandBackWhoseWorktreeCannotBeRemovedTakesItsBundleAway(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	repo.Git("worktree", "lock", l.Worktree)
	path := handingLaneBack(t, runID, l, dir)
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a locked worktree is not removed")
	}
	mustRefusal(t, err)
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("the bundle this hand-in made is taken away: %v", b)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	repo.Git("worktree", "unlock", l.Worktree)
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("handed in again once unlocked: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

// TestAHandBackWhoseBranchCannotBeDeletedCanBeHandedInAgain: the branch still
// stands at the saved tip, so its bundle goes with the refusal; left there, its
// name would refuse every later save.
func TestAHandBackWhoseBranchCannotBeDeletedCanBeHandedInAgain(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	lock := filepath.Join(repo.Root(), ".git", "refs", "heads", filepath.FromSlash(l.Branch)+".lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	path := handingLaneBack(t, runID, l, dir)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a branch git cannot delete is refused")
	}
	mustRefusal(t, err)
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("handed in again once git can delete the branch: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

// TestAHandBackHandedInAgainNamesTheBundleItSaved: a hand-in whose state was
// not saved leaves a lane still awaiting its receipt with no branch; the next
// one names the bundle the first saved, and reads no head out of its name.
func TestAHandBackHandedInAgainNamesTheBundleItSaved(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	path := handingLaneBack(t, runID, l, dir)
	state := stateBytes(t, repo.Root(), runID)
	first, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(runID))), state, 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken again: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Discarded != "" {
		t.Fatalf("no head is read from the file's name: %+v", res.HandBack)
	}
	if first.Bundle == "" || res.Bundle != first.Bundle {
		t.Fatalf("the result names the bundle the first hand-in saved, %q: %q", first.Bundle, res.Bundle)
	}
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, first.Bundle) {
		t.Fatalf("the record line names it: %q", line)
	}
}

// TestAHandBackNamesThePassedHeadTheBranchNoLongerHolds: a branch moved off the
// head the reviewers passed is discarded where it stands, and its bundle holds
// that tip alone, so the record line names the passed head too.
func TestAHandBackNamesThePassedHeadTheBranchNoLongerHolds(t *testing.T) {
	f, l := preflightFixAwaited(t)
	passed := l.Validation[len(l.Validation)-1].HeadSHA
	f.repo.Git("-C", l.Worktree, "reset", "-q", "--hard", l.BaseSHA)
	moved := laneCommit(t, f.repo, l, "aside.txt")
	handBackAtRound(t, f.repo.Root(), f.runID, l, l.pendingSync().Receipt, moved, f.stages, Options{})
	line := handedBackLine(t, f.repo, f.runID)
	want := "the reviewers passed " + shortSHA(passed) + ", which is not on the branch discarded at " + shortSHA(moved)
	if !strings.Contains(line, want) {
		t.Fatalf("the record line says %q: %q", want, line)
	}
}

// TestAHandBackThatKeepsThePassedHeadSaysNothingOfIt: commits on top of the
// passed head leave it in the bundle.
func TestAHandBackThatKeepsThePassedHeadSaysNothingOfIt(t *testing.T) {
	f, l := preflightFixAwaited(t)
	handBackAtRound(t, f.repo.Root(), f.runID, l, l.pendingSync().Receipt, l.HeadSHA, f.stages, Options{})
	if line := handedBackLine(t, f.repo, f.runID); strings.Contains(line, "the reviewers passed") {
		t.Fatalf("the passed head is on the discarded branch: %q", line)
	}
}
