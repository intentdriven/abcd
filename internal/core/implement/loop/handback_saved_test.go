package loop

import (
	"bytes"
	"encoding/json"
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
	if !strings.Contains(r.Reason, "could not be saved before its branch is deleted: \"the disk is full\"") ||
		!strings.Contains(r.Remedy, "abcd implement receipt "+receipt) || !strings.Contains(r.Remedy, "this hand-in removed nothing") {
		t.Fatalf("the refusal says why and names the receipt to hand back again: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
}

// TestAHandBackKeepsAWorktreeWhoseBranchMovedWhileItsCommitsWereSaved: the
// removal's dry run was drawn before the save, so the worktree and branch are
// kept, and so is the bundle of the tip that was saved.
func TestAHandBackKeepsAWorktreeWhoseBranchMovedWhileItsCommitsWereSaved(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	saved := laneCommit(t, repo, l, "one.txt")
	moved := ""
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, at, err := save(root, repoRoot, id, lane)
		moved = laneCommit(t, repo, l, "two.txt")
		return rel, n, at, err
	})
	line := wantKeptHandBack(t, repo, runID, l, dir)
	if !strings.Contains(line, "HEAD moved") {
		t.Fatalf("the record says why it was kept: %q", line)
	}
	wantWorktreeStands(t, repo, l, moved)
	if b := bundlesIn(t, repo, runID); len(b) != 1 || !strings.Contains(b[0], saved[:12]) {
		t.Fatalf("the saved tip's bundle stays: %v", b)
	}
}

// TestAHandBackDeletesTheBranchOnlyAtTheTipItSaved: a branch that moves after
// its commits were saved is refused, not deleted, and the next hand-in saves
// it where it stands. The worktree is already gone, so no removal's dry run
// stands before the delete.
func TestAHandBackDeletesTheBranchOnlyAtTheTipItSaved(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	saved := laneCommit(t, repo, l, "one.txt")
	repo.Git("worktree", "remove", "--", l.Worktree)
	moved := ""
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, at, err := save(root, repoRoot, id, lane)
		if moved == "" {
			moved = strings.TrimSpace(repo.Git("commit-tree", saved+"^{tree}", "-p", saved, "-m", "lane: moved"))
			repo.Git("update-ref", "refs/heads/"+l.Branch, moved)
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

// wantWorktreeStands wants the lane's worktree there and its branch at tip.
func wantWorktreeStands(t *testing.T, repo *gittest.Repo, l Lane, tip string) {
	t.Helper()
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("the lane's worktree is kept: %v", err)
	}
	if got := repo.Git("rev-parse", "refs/heads/"+l.Branch); got != tip {
		t.Fatalf("the lane's branch stands at %s: %s", tip, got)
	}
}

// wantHandBackKeeps hands the lane back and wants it taken with its worktree
// and branch kept: the branch at tip, no bundle, the lane ended handed back,
// and the result and the record saying what was kept and why, with nothing
// said to be discarded.
func wantHandBackKeeps(t *testing.T, repo *gittest.Repo, runID string, l Lane, path, tip string) StepResult {
	t.Helper()
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	if res.HandBack == nil || res.HandBack.Discarded != "" {
		t.Fatalf("the lane is handed back, and no head is named as discarded: %+v", res.HandBack)
	}
	wantWorktreeStands(t, repo, l, tip)
	if b := bundlesIn(t, repo, runID); len(b) != 0 || res.Bundle != "" {
		t.Fatalf("no bundle is left while the branch stands: %v %q", b, res.Bundle)
	}
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Lanes[0].Stage != StageHandedBack {
		t.Fatalf("the lane ends handed back: %s", st.Lanes[0].Stage)
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	line := handedBackLine(t, repo, runID)
	if !strings.Contains(string(b), `"kept":`) || !strings.Contains(string(b), "git will not remove") ||
		!strings.Contains(line, "kept its worktree and branch "+l.Branch) || !strings.Contains(line, "git will not remove") ||
		!strings.Contains(line, "`git worktree remove --force ") {
		t.Fatalf("the result and the record say what was kept and why: %s / %q", b, line)
	}
	if strings.Contains(line, "is discarded") || strings.Contains(res.Next, "is discarded") {
		t.Fatalf("nothing is said to be discarded: %q / %q", line, res.Next)
	}
	return res
}

func TestAHandBackOfALockedWorktreeKeepsIt(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	repo.Git("worktree", "lock", l.Worktree)
	wantHandBackKeeps(t, repo, runID, l, handingLaneBack(t, runID, l, dir), tip)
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
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, "an earlier hand-in saved commits of this lane to "+first.Bundle) {
		t.Fatalf("the record line names it, claiming no more than some of the lane's commits: %q", line)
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

// TestASecondHandInSaysAPassedHeadMayNotBeSaved: with no branch left there is
// nothing to compare the passed head with, so the record names it and says
// that it is not known whether it was saved.
func TestASecondHandInSaysAPassedHeadMayNotBeSaved(t *testing.T) {
	f, l := preflightFixAwaited(t)
	passed := l.Validation[len(l.Validation)-1].HeadSHA
	f.repo.Git("worktree", "remove", "--force", l.Worktree)
	f.repo.Git("branch", "-D", l.Branch)
	handBackAtRound(t, f.repo.Root(), f.runID, l, l.pendingSync().Receipt, "", f.stages, Options{})
	line := handedBackLine(t, f.repo, f.runID)
	want := "the reviewers passed " + shortSHA(passed) + ", and with no branch left it is not known whether it was saved"
	if !strings.Contains(line, want) {
		t.Fatalf("the record line says %q: %q", want, line)
	}
}

// TestAHandBackKeepsTheBundleOfABranchThatMovedBeforeItsWorktreeFailed: the
// bundle of a tip the branch no longer stands at may be the only copy, so the
// refusal that follows leaves it.
func TestAHandBackKeepsTheBundleOfABranchThatMovedBeforeItsWorktreeFailed(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	saved := laneCommit(t, repo, l, "one.txt")
	repo.Git("worktree", "lock", l.Worktree)
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, at, err := save(root, repoRoot, id, lane)
		repo.Git("-C", l.Worktree, "reset", "-q", "--hard", l.BaseSHA)
		return rel, n, at, err
	})
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	wantWorktreeStands(t, repo, l, l.BaseSHA)
	if b := bundlesIn(t, repo, runID); len(b) != 1 || !strings.Contains(b[0], saved[:12]) {
		t.Fatalf("the bundle of the tip the branch left stays: %v", b)
	}
	if line := handedBackLine(t, repo, runID); !strings.Contains(res.Bundle, saved[:12]) || !strings.Contains(line, res.Bundle) {
		t.Fatalf("the result and the record name it: %q %q", res.Bundle, line)
	}
}

// leaveBundle leaves, as a discard cut off between its save and its deletion
// does, the whole bundle of the lane's branch at its tip.
func leaveBundle(t *testing.T, repo *gittest.Repo, runID string, l Lane) string {
	t.Helper()
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	rel, _, _, err := saveLaneBundle(root, repo.Root(), runID, l)
	if err != nil || rel == "" {
		t.Fatalf("premise: a bundle of the lane is left: %q %v", rel, err)
	}
	return rel
}

func TestAHandBackPassesOverTheBundleACutOffHandInLeft(t *testing.T) {
	for name, gone := range map[string]bool{"the worktree there": false, "the worktree gone": true} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			tip := laneCommit(t, repo, l, "one.txt")
			left := leaveBundle(t, repo, runID, l)
			if gone {
				repo.Git("worktree", "remove", l.Worktree)
			}
			res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
			if err != nil {
				t.Fatalf("the bundle left at the tip is written afresh: %v", err)
			}
			if res.Bundle != left {
				t.Fatalf("the bundle is written under the same name %q: %q", left, res.Bundle)
			}
			wantHandBackSaved(t, repo, runID, res, l, tip)
		})
	}
}

func TestADiscardPassesOverTheBundleACutOffDiscardLeft(t *testing.T) {
	for name, gone := range map[string]bool{"the worktree there": false, "the worktree gone": true} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := issueAwaiting(t)
			tip := laneCommit(t, repo, l, "one.txt")
			left := leaveBundle(t, repo, runID, l)
			if gone {
				repo.Git("worktree", "remove", l.Worktree)
			}
			res, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			if err != nil {
				t.Fatalf("the bundle left at the tip is written afresh: %v", err)
			}
			if res.Bundle != left {
				t.Fatalf("the bundle is written under the same name %q: %q", left, res.Bundle)
			}
			wantBundled(t, repo, runID, res, l.Branch, tip)
			wantLaneGone(t, repo, l)
		})
	}
}

// TestOnlyTheLanesOwnLeftBundleIsWrittenOver: a link, even one to a whole
// bundle of the tip, a file that is no bundle, and a bundle of another tip
// under the name are each still refused and left.
func TestOnlyTheLanesOwnLeftBundleIsWrittenOver(t *testing.T) {
	// Each case leaves something under the name the bundle of the lane's tip
	// takes, and returns that path.
	type stood func(t *testing.T, repo *gittest.Repo, runID string, l Lane, named func() string) string
	saved := func(t *testing.T, repo *gittest.Repo, runID string, l Lane) string {
		return filepath.Join(repo.Root(), filepath.FromSlash(leaveBundle(t, repo, runID, l)))
	}
	for name, stand := range map[string]stood{
		"a link to a whole bundle": func(t *testing.T, repo *gittest.Repo, runID string, l Lane, named func() string) string {
			left := saved(t, repo, runID, l)
			if err := os.Rename(left, filepath.Join(filepath.Dir(left), "kept-bundle")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("kept-bundle", left); err != nil {
				t.Fatal(err)
			}
			return left
		},
		"a file that is no bundle": func(t *testing.T, _ *gittest.Repo, _ string, _ Lane, named func() string) string {
			if err := os.WriteFile(named(), []byte("kept\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			return named()
		},
		"a bundle of another tip": func(t *testing.T, repo *gittest.Repo, runID string, l Lane, named func() string) string {
			left := saved(t, repo, runID, l)
			laneCommit(t, repo, l, "two.txt")
			if err := os.Rename(left, named()); err != nil {
				t.Fatal(err)
			}
			return named()
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			laneCommit(t, repo, l, "one.txt")
			at := stand(t, repo, runID, l, func() string {
				tip := strings.TrimSpace(repo.Git("rev-parse", "refs/heads/"+l.Branch))
				return filepath.Join(repo.Root(), filepath.FromSlash(runRel(runID)), l.ID+"-"+tip[:12]+".bundle")
			})
			before, err := os.Lstat(at)
			if err != nil {
				t.Fatal(err)
			}
			state := stateBytes(t, repo.Root(), runID)
			_, err = Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
			if err == nil {
				t.Fatal("the name is taken by a file the hand-back did not make")
			}
			if r := mustRefusal(t, err); !strings.Contains(r.Reason, "already exists") {
				t.Fatalf("refused, naming the name already taken: %+v", r)
			}
			if after, err := os.Lstat(at); err != nil || !os.SameFile(before, after) {
				t.Fatalf("what stands under the name is left: %v", err)
			}
			wantNothingRemoved(t, repo, runID, l, state)
		})
	}
}

// Uncommitted work may be a person's own, so it refuses the hand-back, as it
// refuses a person's discard.

// uncommitted writes body at name in the lane's worktree and commits nothing.
func uncommitted(t *testing.T, l Lane, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(l.Worktree, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// wantStillUncommitted wants the file in the lane's worktree as it was left.
func wantStillUncommitted(t *testing.T, l Lane, name, want string) {
	t.Helper()
	if got, err := os.ReadFile(filepath.Join(l.Worktree, name)); err != nil || string(got) != want {
		t.Fatalf("%s is left in the worktree as %q: %q %v", name, want, got, err)
	}
}

// wantHandBackRefused hands the lane back and wants a refusal that removes
// nothing and leaves no bundle.
func wantHandBackRefused(t *testing.T, repo *gittest.Repo, runID string, l Lane, path string) *Refusal {
	t.Helper()
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("the hand-back is refused")
	}
	r := mustRefusal(t, err)
	wantNothingRemoved(t, repo, runID, l, state)
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("no bundle is left: %v", b)
	}
	return r
}

// wantHandBackTaken hands the lane back and wants its branch at tip saved and
// the lane gone.
func wantHandBackTaken(t *testing.T, repo *gittest.Repo, runID string, l Lane, path, tip string) {
	t.Helper()
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("the hand-back is taken: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

func TestAHandBackWithAnythingUncommittedIsRefused(t *testing.T) {
	headOf := func(repo *gittest.Repo, l Lane) string {
		return strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
	}
	for name, c := range map[string]struct {
		leave  func(t *testing.T, repo *gittest.Repo, l Lane)
		named  string
		settle func(t *testing.T, repo *gittest.Repo, l Lane)
	}{
		"a tracked change": {
			leave: func(t *testing.T, _ *gittest.Repo, l Lane) { uncommitted(t, l, "one.txt", "a person's own edit\n") },
			named: `"one.txt"`,
			settle: func(_ *testing.T, repo *gittest.Repo, l Lane) {
				repo.Git("-C", l.Worktree, "commit", "-q", "-m", "keep the edit", "--", "one.txt")
			},
		},
		"an untracked file": {
			leave: func(t *testing.T, _ *gittest.Repo, l Lane) { uncommitted(t, l, "notes.txt", "half a thought\n") },
			named: `"notes.txt"`,
			settle: func(t *testing.T, _ *gittest.Repo, l Lane) {
				if err := os.Remove(filepath.Join(l.Worktree, "notes.txt")); err != nil {
					t.Fatal(err)
				}
			},
		},
		"a change only in the index": {
			leave: func(t *testing.T, repo *gittest.Repo, l Lane) {
				uncommitted(t, l, "staged.txt", "staged\n")
				repo.Git("-C", l.Worktree, "add", "--", "staged.txt")
				if err := os.Remove(filepath.Join(l.Worktree, "staged.txt")); err != nil {
					t.Fatal(err)
				}
			},
			named:  `"staged.txt"`,
			settle: func(_ *testing.T, repo *gittest.Repo, l Lane) { repo.Git("-C", l.Worktree, "reset", "-q") },
		},
		"a nested repository": {
			leave: func(t *testing.T, repo *gittest.Repo, l Lane) {
				nested := gittest.NewRepo(t)
				nested.Write("n.txt", "n\n")
				nested.Commit("nested")
				repo.Git("clone", "-q", nested.Root(), filepath.Join(l.Worktree, "nested"))
			},
			named: `"nested/"`,
			settle: func(t *testing.T, _ *gittest.Repo, l Lane) {
				if err := os.RemoveAll(filepath.Join(l.Worktree, "nested")); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			laneCommit(t, repo, l, "one.txt")
			c.leave(t, repo, l)
			path := handingLaneBack(t, runID, l, dir)
			r := wantHandBackRefused(t, repo, runID, l, path)
			receipt := RunRelDir + "/" + runID + "/" + l.ID + "/" + ReceiptFileName
			if !strings.Contains(r.Reason, "not committed") || !strings.Contains(r.Reason, c.named) ||
				!strings.Contains(r.Remedy, "commit what is worth keeping on "+l.Branch) ||
				!strings.Contains(r.Remedy, "abcd implement receipt "+receipt) || !strings.Contains(r.Remedy, "this hand-in removed nothing") {
				t.Fatalf("the refusal names %s and the way out: %+v", c.named, r)
			}
			c.settle(t, repo, l)
			wantHandBackTaken(t, repo, runID, l, path, headOf(repo, l))
		})
	}
}

func TestAHandBackRefusalNamesFiveUncommittedPathsAndHowManyMore(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		uncommitted(t, l, name, name+"\n")
	}
	r := wantHandBackRefused(t, repo, runID, l, handingLaneBack(t, runID, l, dir))
	if !strings.Contains(r.Reason, `"a", "b", "c", "d", "e" and 2 more`) {
		t.Fatalf("five paths and how many more: %s", r.Reason)
	}
}

// TestAHandBackChecksTheConfigurationBeforeItReadsTheWorktree: reading a
// status can run a filter the repository's configuration names, so a setting
// changed during the run refuses the hand-back before any is read.
func TestAHandBackChecksTheConfigurationBeforeItReadsTheWorktree(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	if err := configTripwire(repo.Root(), runID); err != nil {
		t.Fatalf("premise: the run has its fingerprint: %v", err)
	}
	uncommitted(t, l, "notes.txt", "half a thought\n")
	repo.Git("config", "filter.added.clean", "cat")
	r := wantHandBackRefused(t, repo, runID, l, handingLaneBack(t, runID, l, dir))
	if !strings.Contains(r.Reason, "git configuration changed during the run") {
		t.Fatalf("refused at the configuration check: %+v", r)
	}
}

// A lane with a submodule: git removes no worktree that holds one, or once
// held one, without --force.

// withSubmodule commits, in the lane's worktree, a submodule checked out at
// vendored, writing nothing to the repository's configuration, and returns the
// lane's tip.
func withSubmodule(t *testing.T, repo *gittest.Repo, l Lane) string {
	t.Helper()
	sub := gittest.NewRepo(t)
	sub.Write("s.txt", "s\n")
	sub.Commit("sub seed")
	repo.Git("clone", "-q", sub.Root(), filepath.Join(l.Worktree, "vendored"))
	uncommitted(t, l, ".gitmodules", "[submodule \"vendored\"]\n\tpath = vendored\n\turl = "+sub.Root()+"\n")
	repo.Git("-C", l.Worktree, "add", "--", ".gitmodules", "vendored")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored")
	return strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
}

// onceHeldASubmodule adds a submodule to the lane and takes it out again, which
// leaves the worktree's own modules directory behind, and returns the tip.
func onceHeldASubmodule(t *testing.T, repo *gittest.Repo, l Lane) string {
	t.Helper()
	withSubmodule(t, repo, l)
	repo.Git("-C", l.Worktree, "submodule", "absorbgitdirs")
	repo.Git("-C", l.Worktree, "rm", "-q", "-f", "vendored")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored taken out")
	return strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
}

func TestAHandBackOfALaneWithASubmoduleNotCheckedOutIsTaken(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	repo.Git("-C", l.Worktree, "update-index", "--add", "--cacheinfo", "160000,"+l.BaseSHA+",vendored")
	if err := os.Mkdir(filepath.Join(l.Worktree, "vendored"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored")
	tip := strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
	wantHandBackTaken(t, repo, runID, l, handingLaneBack(t, runID, l, dir), tip)
}

// commitInSubmodule commits, inside the lane's vendored directory, what exists
// nowhere else, records it on the lane, and returns that commit and the lane's
// tip.
func commitInSubmodule(t *testing.T, repo *gittest.Repo, l Lane) (only, tip string) {
	t.Helper()
	sub := filepath.Join(l.Worktree, "vendored")
	repo.Git("-C", sub, "commit", "-q", "--allow-empty", "-m", "made only here")
	only = repo.Git("-C", sub, "rev-parse", "HEAD")
	repo.Git("-C", l.Worktree, "add", "-A")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored moved")
	return only, repo.Git("-C", l.Worktree, "rev-parse", "HEAD")
}

func TestAHandBackOfALaneWithACheckedOutSubmoduleKeepsItsWorktree(t *testing.T) {
	for name, fixture := range map[string]func(t *testing.T, repo *gittest.Repo, l Lane){
		"a declared submodule": func(t *testing.T, repo *gittest.Repo, l Lane) {
			withSubmodule(t, repo, l)
			repo.Git("-C", l.Worktree, "submodule", "absorbgitdirs")
		},
		"a clone with an entry for it": func(t *testing.T, repo *gittest.Repo, l Lane) {
			withSubmodule(t, repo, l)
		},
		"a clone taken in with everything else": func(t *testing.T, repo *gittest.Repo, l Lane) {
			sub := gittest.NewRepo(t)
			sub.Write("s.txt", "s\n")
			sub.Commit("sub seed")
			repo.Git("clone", "-q", sub.Root(), filepath.Join(l.Worktree, "vendored"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			fixture(t, repo, l)
			only, tip := commitInSubmodule(t, repo, l)
			wantHandBackKeeps(t, repo, runID, l, handingLaneBack(t, runID, l, dir), tip)
			repo.Git("-C", filepath.Join(l.Worktree, "vendored"), "cat-file", "-e", only)
		})
	}
}

func TestAHandBackOfALaneThatOnceHeldASubmoduleKeepsItsWorktree(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	withSubmodule(t, repo, l)
	only, _ := commitInSubmodule(t, repo, l)
	repo.Git("-C", l.Worktree, "submodule", "absorbgitdirs")
	repo.Git("-C", l.Worktree, "rm", "-q", "-f", "vendored")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored taken out")
	tip := repo.Git("-C", l.Worktree, "rev-parse", "HEAD")
	wantHandBackKeeps(t, repo, runID, l, handingLaneBack(t, runID, l, dir), tip)
	gitDir := repo.Git("-C", l.Worktree, "rev-parse", "--absolute-git-dir")
	// The submodule's own working tree is gone, so another is named.
	repo.Git("--git-dir="+filepath.Join(gitDir, "modules", "vendored"), "--work-tree="+l.Worktree, "cat-file", "-e", only)
}

// TestAHandBackIsRefusedForAFileThatAppeared: a file made after the worktree
// was first read refuses the receipt and stays, as one there at that read does.
func TestAHandBackIsRefusedForAFileThatAppeared(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	onceHeldASubmodule(t, repo, l)
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		uncommitted(t, l, "late.txt", "made since the worktree was read\n")
		return save(root, repoRoot, id, lane)
	})
	r := wantHandBackRefused(t, repo, runID, l, handingLaneBack(t, runID, l, dir))
	if !strings.Contains(r.Reason, "holds what is not committed") || !strings.Contains(r.Reason, "late.txt") {
		t.Fatalf("the refusal says why: %+v", r)
	}
	wantStillUncommitted(t, l, "late.txt", "made since the worktree was read\n")
}

// TestAHandBackAndADiscardQuoteWhatGitSaid: a refusal carries git's own words
// quoted, here a worktree lock's reason, with no line break and no escape in
// them.
func TestAHandBackAndADiscardQuoteWhatGitSaid(t *testing.T) {
	lock := func(repo *gittest.Repo, l Lane) {
		repo.Git("worktree", "lock", "--reason", "one\ntwo \x1b[31mthree", l.Worktree)
	}
	check := func(t *testing.T, r *Refusal, said string) {
		t.Helper()
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var read Refusal
		if err := json.Unmarshal(b, &read); err != nil {
			t.Fatal(err)
		}
		for _, reason := range []string{r.Reason, read.Reason} {
			if !strings.Contains(reason, said) || !strings.Contains(reason, "locked") || strings.ContainsAny(reason, "\n\x1b") {
				t.Fatalf("git's words are carried quoted, without a line break or an escape: %q", reason)
			}
		}
	}
	t.Run("a hand-back", func(t *testing.T) {
		repo, runID, l, dir := awaitingLane(t)
		lock(repo, l)
		tip := repo.Git("-C", l.Worktree, "rev-parse", "HEAD")
		res := wantHandBackKeeps(t, repo, runID, l, handingLaneBack(t, runID, l, dir), tip)
		b, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		var read struct {
			Kept string `json:"kept"`
		}
		if err := json.Unmarshal(b, &read); err != nil {
			t.Fatal(err)
		}
		for _, said := range []string{read.Kept, handedBackLine(t, repo, runID)} {
			if !strings.Contains(said, "locked") || strings.ContainsAny(said, "\n\x1b") {
				t.Fatalf("git's words are carried quoted, without a line break or an escape: %q", said)
			}
		}
	})
	t.Run("a discard", func(t *testing.T) {
		repo, runID, l, _ := issueAwaiting(t)
		lock(repo, l)
		_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
		if err == nil {
			t.Fatal("a locked worktree is not removed")
		}
		check(t, mustRefusal(t, err), "though nothing in it is uncommitted: \"")
	})
}

// TestAHandBackOfAWorktreeThatStandsAgainIsRefused: a worktree that was not
// there when the configuration was to be checked was never read, so one that
// stands at the removal is left.
func TestAHandBackOfAWorktreeThatStandsAgainIsRefused(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	aside := filepath.Join(t.TempDir(), "aside")
	if err := os.Rename(l.Worktree, aside); err != nil {
		t.Fatal(err)
	}
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		if err := os.Rename(aside, l.Worktree); err != nil {
			t.Fatal(err)
		}
		return save(root, repoRoot, id, lane)
	})
	r := wantHandBackRefused(t, repo, runID, l, handingLaneBack(t, runID, l, dir))
	if !strings.Contains(r.Reason, "was not there") || !strings.Contains(r.Remedy, "hand the receipt in again") {
		t.Fatalf("the refusal says why and what to do: %+v", r)
	}
}

// TestAHandBackRefusalBoundsALongPath: a path is the lane's text, and each one
// a refusal names is cut at the bound a named path has.
func TestAHandBackRefusalBoundsALongPath(t *testing.T) {
	long := strings.Repeat("a", 230)
	want := `"` + strings.Repeat("a", 200) + `…"`
	wantBounded := func(t *testing.T, said string) {
		t.Helper()
		if !strings.Contains(said, want) || strings.Contains(said, strings.Repeat("a", 201)) {
			t.Fatalf("the path is cut at its bound: %q", said)
		}
	}
	t.Run("an uncommitted file", func(t *testing.T) {
		repo, runID, l, dir := awaitingLane(t)
		uncommitted(t, l, long, "x\n")
		wantBounded(t, wantHandBackRefused(t, repo, runID, l, handingLaneBack(t, runID, l, dir)).Reason)
	})
}

// TestAHandBackNamesNoFileThatIsNotTheLanesBundle: the bundle an earlier
// hand-in saved is named only where the file of that name is one: a regular
// file, no link, whose header lists the lane's branch at the commit its name
// begins.
func TestAHandBackNamesNoFileThatIsNotTheLanesBundle(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, at, branch, tip string){
		"a link": func(t *testing.T, at, _, _ string) {
			aside := filepath.Join(t.TempDir(), "bundle")
			if err := os.Rename(at, aside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(aside, at); err != nil {
				t.Fatal(err)
			}
		},
		"another branch's": func(t *testing.T, at, _, tip string) {
			if err := os.WriteFile(at, []byte("# v2 git bundle\n"+tip+" refs/heads/main\n\nPACK"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"a commit the name does not begin": func(t *testing.T, at, _, _ string) {
			other := filepath.Join(filepath.Dir(at), "lane-1-000000000000.bundle")
			if err := os.Rename(at, other); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			tip := laneCommit(t, repo, l, "one.txt")
			path := handingLaneBack(t, runID, l, dir)
			state := stateBytes(t, repo.Root(), runID)
			first, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
			if err != nil || first.Bundle == "" {
				t.Fatalf("premise: the first hand-in saves a bundle: %q %v", first.Bundle, err)
			}
			if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(runID))), state, 0o600); err != nil {
				t.Fatal(err)
			}
			spoil(t, filepath.Join(repo.Root(), filepath.FromSlash(first.Bundle)), l.Branch, tip)
			res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
			if err != nil {
				t.Fatalf("the hand-back is taken again: %v", err)
			}
			if line := handedBackLine(t, repo, runID); res.Bundle != "" || strings.Contains(line, "an earlier hand-in saved") {
				t.Fatalf("no file that is not the lane's bundle is named: %q, %q", res.Bundle, line)
			}
		})
	}
}

// TestADiscardKeepsTheBundleOfABranchThatMovedBeforeItsRemovalFailed: the
// bundle is then the one copy of the tip it was saved at that the discard
// knows the branch no longer stands at.
func TestADiscardKeepsTheBundleOfABranchThatMovedBeforeItsRemovalFailed(t *testing.T) {
	repo, runID, l, _ := issueAwaiting(t)
	laneCommit(t, repo, l, "one.txt")
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, tip, err := save(root, repoRoot, id, lane)
		laneCommit(t, repo, l, "two.txt")
		repo.Git("worktree", "lock", l.Worktree)
		return rel, n, tip, err
	})
	if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err == nil {
		t.Fatal("a locked worktree is not removed")
	}
	if b := bundlesIn(t, repo, runID); len(b) != 1 {
		t.Fatalf("the bundle of the saved tip stays: %v", b)
	}
}

// TestTheWayPastAHandedBackRunSaysWhatToTakeFirst: the run's directory holds
// what its lanes saved, and nothing of the run is left once it is removed to
// remove a worktree a lane still has.
func TestTheWayPastAHandedBackRunSaysWhatToTakeFirst(t *testing.T) {
	st := State{RunID: "run-2612230000000001", Lanes: []Lane{{ID: "lane-1", Stage: StageHandedBack, Worktree: t.TempDir()}}}
	said := handedBackWayOut(st)
	bundle := strings.Index(said, "take what you want from any bundle in the run's directory")
	worktree := strings.Index(said, "remove the worktree lane-1 still has")
	dir := strings.Index(said, "remove that directory, "+RunRelDir+"/"+st.RunID)
	if bundle < 0 || worktree < bundle || dir < worktree {
		t.Fatalf("the bundles, then the worktree, then the directory: %q", said)
	}
	if strings.Contains(said, "--discard") {
		t.Fatalf("a discard does not take every handed-back lane: %q", said)
	}
	st.Lanes[0].Worktree = filepath.Join(t.TempDir(), "gone")
	if said = handedBackWayOut(st); strings.Contains(said, "worktree") || !strings.Contains(said, "any bundle in the run's directory") {
		t.Fatalf("a lane with no worktree left names none: %q", said)
	}
}

// recordLane records the run's fingerprint with the lane's worktree in it, as
// the worktree stage does where it proves the lane's hooks, so that a later
// check has a worktree to miss.
func recordLane(t *testing.T, repo *gittest.Repo, runID string, l Lane) {
	t.Helper()
	if _, err := AcceptConfigChange(repo.Root(), runID, Options{}); err != nil {
		t.Fatal(err)
	}
	wantLaneRecorded(t, repo, runID, l, true)
}

// wantLaneRecorded wants the run's recorded fingerprint to hold the lane's
// worktree, or not, as held says.
func wantLaneRecorded(t *testing.T, repo *gittest.Repo, runID string, l Lane, held bool) {
	t.Helper()
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	was, ok, err := readFingerprint(root, runID)
	if err != nil || !ok {
		t.Fatalf("premise: the run records its fingerprint: %v", err)
	}
	if _, got := was.Worktrees[filepath.Clean(l.Worktree)]; got != held {
		t.Fatalf("premise: the fingerprint holds the lane's worktree is %v, not %v: %+v", got, held, was.Worktrees)
	}
}

// TestTheWayPastAHandedBackRunIsOpenOnceItsWorktreeIsGone: a worktree the loop
// removed at the hand-back, or one kept and then removed by hand, is no change
// to the repository's configuration, for the lane's discard or for any other
// check of the run. Anything left standing at its path is.
func TestTheWayPastAHandedBackRunIsOpenOnceItsWorktreeIsGone(t *testing.T) {
	// handedBack hands a lane back, keeping its worktree when kept and then
	// removing it by hand. The run's fingerprint holds the worktree when
	// recorded, and was taken before the lane had one otherwise.
	handedBack := func(t *testing.T, kept, recorded bool) (*gittest.Repo, string, Lane) {
		t.Helper()
		repo, runID, l, dir := awaitingLane(t)
		laneCommit(t, repo, l, "one.txt")
		if recorded {
			recordLane(t, repo, runID, l)
		} else {
			wantLaneRecorded(t, repo, runID, l, false)
		}
		if kept {
			repo.Git("worktree", "lock", l.Worktree)
		}
		if _, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{}); err != nil {
			t.Fatalf("the hand-back is taken: %v", err)
		}
		if kept {
			wantLaneRecorded(t, repo, runID, l, recorded)
			repo.Git("worktree", "remove", "--force", "--force", l.Worktree)
		}
		return repo, runID, l
	}
	for name, c := range map[string]struct{ kept, recorded bool }{
		"removed by the loop":             {recorded: true},
		"removed by hand":                 {kept: true, recorded: true},
		"removed by hand, never recorded": {kept: true},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, _ := handedBack(t, c.kept, c.recorded)
			if err := configTripwire(repo.Root(), runID); err != nil {
				t.Fatalf("the run's own check: %v", err)
			}
			if err := ConfigTripwire(repo.Root()); err != nil {
				t.Fatalf("every run's check: %v", err)
			}
		})
	}
	t.Run("discarded", func(t *testing.T) {
		repo, runID, l := handedBack(t, true, true)
		if _, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID)); err != nil {
			t.Fatalf("the lane is discarded: %v", err)
		}
		wantLaneGone(t, repo, l)
	})
	// A link is read and recorded as a change; git cannot enter a file, so the
	// check stops on the read.
	for name, c := range map[string]struct {
		stand func(path string) error
		said  string
	}{
		"a link": {
			stand: func(path string) error { return os.Symlink(filepath.Dir(path), path) },
			said:  "git configuration changed",
		},
		"a file": {
			stand: func(path string) error { return os.WriteFile(path, []byte("x\n"), 0o600) },
			said:  "a read the check of the repository's git configuration depends on gave no answer it can take",
		},
	} {
		t.Run(name+" at its path", func(t *testing.T) {
			repo, runID, l := handedBack(t, true, true)
			if err := c.stand(l.Worktree); err != nil {
				t.Fatal(err)
			}
			refused := func(what string, err error) {
				t.Helper()
				if r := mustRefusal(t, err); r.Stage != StageConfig || !strings.Contains(r.Reason, c.said) {
					t.Fatalf("%s: %+v", what, r)
				}
			}
			refused("the run's own check", configTripwire(repo.Root(), runID))
			_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			refused("the discard", err)
		})
	}
}

// TestAHandBackOfAGoneWorktreeStillChecksTheConfiguration: a changed shared
// setting refuses it, and the gone worktree alone does not.
func TestAHandBackOfAGoneWorktreeStillChecksTheConfiguration(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	recordLane(t, repo, runID, l)
	if err := os.Rename(l.Worktree, filepath.Join(t.TempDir(), "aside")); err != nil {
		t.Fatal(err)
	}
	path := handingLaneBack(t, runID, l, dir)
	repo.Git("config", "filter.added.clean", "cat")
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("the hand-back is refused")
	}
	if r := mustRefusal(t, err); r.Stage != StageConfig || !strings.Contains(r.Reason, "git configuration changed") {
		t.Fatalf("refused at the configuration check: %+v", r)
	}
	if got := repo.Git("rev-parse", "refs/heads/"+l.Branch); got != tip || !bytes.Equal(state, stateBytes(t, repo.Root(), runID)) || len(bundlesIn(t, repo, runID)) != 0 {
		t.Fatalf("nothing is removed or saved: %s %v", got, bundlesIn(t, repo, runID))
	}
	repo.Git("config", "--unset", "filter.added.clean")
	wantHandBackTaken(t, repo, runID, l, path, tip)
}

// TestTheWayPastAHandedBackRunLooksAgainBeforeADiscardRemoves: a discard
// whose check found no worktree compares what stands there by the removal.
func TestTheWayPastAHandedBackRunLooksAgainBeforeADiscardRemoves(t *testing.T) {
	for name, meanwhile := range map[string]func(t *testing.T, repo *gittest.Repo, l Lane, aside string){
		"the worktree put back beside a changed setting": func(t *testing.T, repo *gittest.Repo, l Lane, aside string) {
			if err := os.Rename(aside, l.Worktree); err != nil {
				t.Fatal(err)
			}
			repo.Git("config", "filter.added.clean", "cat")
		},
		"a repository of its own at the path": func(t *testing.T, repo *gittest.Repo, l Lane, _ string) {
			own := filepath.Join(t.TempDir(), "own")
			repo.Git("init", "-q", own)
			repo.Git("-C", own, "config", "filter.added.clean", "cat")
			if err := os.Mkdir(l.Worktree, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(l.Worktree, ".git"), []byte("gitdir: "+filepath.Join(own, ".git")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, runID, l, _ := issueAwaiting(t)
			laneCommit(t, repo, l, "one.txt")
			recordLane(t, repo, runID, l)
			aside := filepath.Join(t.TempDir(), "aside")
			if err := os.Rename(l.Worktree, aside); err != nil {
				t.Fatal(err)
			}
			standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
				meanwhile(t, repo, l, aside)
				return save(root, repoRoot, id, lane)
			})
			state := stateBytes(t, repo.Root(), runID)
			_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			if err == nil {
				t.Fatal("the discard is refused")
			}
			if r := mustRefusal(t, err); r.Stage != StageConfig || !strings.Contains(r.Reason, "git configuration changed") {
				t.Fatalf("refused at the configuration check: %+v", r)
			}
			wantNothingRemoved(t, repo, runID, l, state)
			if b := bundlesIn(t, repo, runID); len(b) != 0 {
				t.Fatalf("no bundle is left: %v", b)
			}
		})
	}
}
