package loop

import (
	"encoding/json"
	"errors"
	"fmt"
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
		!strings.Contains(r.Remedy, "abcd implement receipt "+receipt) || !strings.Contains(r.Remedy, "this hand-in removed nothing") {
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
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a locked worktree is not removed")
	}
	mustRefusal(t, err)
	if b := bundlesIn(t, repo, runID); len(b) != 1 || !strings.Contains(b[0], saved[:12]) {
		t.Fatalf("the bundle of the tip the branch left stays: %v", b)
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

// Uncommitted work: a hand-back saves it aside as a take-over does.

// handBackAside is the aside a hand-back's result names, "" for none.
func handBackAside(t *testing.T, res StepResult) string {
	t.Helper()
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Aside string `json:"aside"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	return got.Aside
}

// asidesIn are the asides saved under the lane's directory, relative to the
// checkout root.
func asidesIn(t *testing.T, repo *gittest.Repo, runID string, l Lane) []string {
	t.Helper()
	rel := runRel(runID) + "/" + l.ID + "/" + AsideDirName
	entries, err := os.ReadDir(filepath.Join(repo.Root(), filepath.FromSlash(rel)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, rel+"/"+e.Name())
	}
	return out
}

// wantWorkHadBack applies the aside's patch to the commit it names, which
// stands in the repository, and wants each file to read as it did uncommitted.
func wantWorkHadBack(t *testing.T, repo *gittest.Repo, aside string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(repo.Root(), filepath.FromSlash(aside))
	data, err := os.ReadFile(filepath.Join(dir, AsideFileName))
	if err != nil {
		t.Fatalf("the aside says what it holds: %v", err)
	}
	var a RestartAside
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	if a.Why != "handed back by its agent" || len(a.Files) != len(files) {
		t.Fatalf("aside.json says why and names the files: %+v", a)
	}
	at := filepath.Join(t.TempDir(), "had-back")
	repo.Git("worktree", "add", "-q", "--detach", at, a.Head)
	repo.Git("-C", at, "apply", filepath.Join(dir, AsidePatchName))
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(at, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s is had back as %q: %q %v", name, want, got, err)
		}
	}
	repo.Git("worktree", "remove", "--force", at)
}

// restoreFromBundle brings the lane's commits back from the result's bundle,
// so that a saved patch is applied to what the bundle holds.
func restoreFromBundle(t *testing.T, repo *gittest.Repo, res StepResult, l Lane) {
	t.Helper()
	repo.Git("fetch", "-q", filepath.Join(repo.Root(), filepath.FromSlash(res.Bundle)), l.Branch+":refs/heads/had-back")
}

// uncommitted writes body at name in the lane's worktree and commits nothing.
func uncommitted(t *testing.T, l Lane, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(l.Worktree, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// wantAsideSaved wants the hand-back to have saved files aside, named them in
// its result and in the run's record, and the work to be had back.
func wantAsideSaved(t *testing.T, repo *gittest.Repo, runID string, res StepResult, l Lane, files map[string]string) {
	t.Helper()
	aside := handBackAside(t, res)
	if aside == "" {
		t.Fatalf("the result names the aside: %+v", res)
	}
	want := fmt.Sprintf("%d uncommitted file(s) saved aside at %s", len(files), aside)
	if line := handedBackLine(t, repo, runID); !strings.Contains(line, want) {
		t.Fatalf("the record line says %q: %q", want, line)
	}
	restoreFromBundle(t, repo, res, l)
	wantWorkHadBack(t, repo, aside, files)
}

func TestAHandBackSavesATrackedChangeAside(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	uncommitted(t, l, "one.txt", "a person's own edit\n")
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("uncommitted work does not refuse the hand-back: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
	wantAsideSaved(t, repo, runID, res, l, map[string]string{"one.txt": "a person's own edit\n"})
}

func TestARunWithMembersThatHandsEveryIssueBackSavesAnUntrackedFileAside(t *testing.T) {
	repo, _, runID, l, dir := bundleAwaiting(t)
	tip := bundleFix(t, repo, l, bundleLead)
	uncommitted(t, l, "notes.txt", "half a thought\n")
	rc := goodReceipt(t, runID, l, dir)
	rc.HandBacks = []IssueHandBack{handingBack(bundleLead), handingBack(bundleTwo), handingBack(bundleThree)}
	res, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("an untracked file does not refuse the hand-back: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
	wantAsideSaved(t, repo, runID, res, l, map[string]string{"notes.txt": "half a thought\n"})
}

func TestAHandBackWithNothingUncommittedLeavesNoAside(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if a, in := handBackAside(t, res), asidesIn(t, repo, runID, l); a != "" || len(in) != 0 {
		t.Fatalf("no aside is made or named: %q %v", a, in)
	}
	if line := handedBackLine(t, repo, runID); strings.Contains(line, "saved aside") {
		t.Fatalf("the record line names no aside: %q", line)
	}
}

// wantStillUncommitted wants the file in the lane's worktree as it was left.
func wantStillUncommitted(t *testing.T, l Lane, name, want string) {
	t.Helper()
	if got, err := os.ReadFile(filepath.Join(l.Worktree, name)); err != nil || string(got) != want {
		t.Fatalf("%s is left in the worktree as %q: %q %v", name, want, got, err)
	}
}

func TestAHandBackWhoseUncommittedWorkCannotBeProvedRemovesNothing(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	uncommitted(t, l, "one.txt", "edited\n")
	old := checkAsidePatch
	t.Cleanup(func() { checkAsidePatch = old })
	checkAsidePatch = func(string, string) error { return errors.New("patch does not apply") }
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("work that cannot be saved is not removed")
	}
	r := mustRefusal(t, err)
	receipt := RunRelDir + "/" + runID + "/" + l.ID + "/" + ReceiptFileName
	if !strings.Contains(r.Reason, "could not be saved aside") || !strings.Contains(r.Reason, "patch does not apply") ||
		!strings.Contains(r.Remedy, "by hand") || !strings.Contains(r.Remedy, "abcd implement receipt "+receipt) ||
		strings.Contains(r.Remedy, "--restart") {
		t.Fatalf("the refusal says why and gives the receipt's own way on: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	wantStillUncommitted(t, l, "one.txt", "edited\n")
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("no bundle is left: %v", b)
	}
}

func TestAHandBackWhoseAsideCannotBeWrittenTakesItsBundleAway(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	uncommitted(t, l, "one.txt", "edited\n")
	// A file where the asides' directory goes.
	if err := os.WriteFile(filepath.Join(dir, AsideDirName), []byte("in the way\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("work that cannot be saved is not removed")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "could not be saved aside") {
		t.Fatalf("the refusal says why: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	wantStillUncommitted(t, l, "one.txt", "edited\n")
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("the bundle this hand-in made is taken away: %v", b)
	}
}

// TestAHandBackWhoseWorktreeStaysAfterTheAsideNamesIt: the next hand-in finds
// nothing left to save, so this refusal is what says where the work went.
func TestAHandBackWhoseWorktreeStaysAfterTheAsideNamesIt(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	uncommitted(t, l, "one.txt", "edited\n")
	repo.Git("worktree", "lock", l.Worktree)
	path := handingLaneBack(t, runID, l, dir)
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a locked worktree is not removed")
	}
	r := mustRefusal(t, err)
	asides := asidesIn(t, repo, runID, l)
	if len(asides) != 1 || !strings.Contains(r.Reason, "1 uncommitted file(s) saved aside at "+asides[0]) {
		t.Fatalf("the refusal names the aside %v: %+v", asides, r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	wantWorkHadBack(t, repo, asides[0], map[string]string{"one.txt": "edited\n"})
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("the bundle this hand-in made is taken away: %v", b)
	}
	repo.Git("worktree", "unlock", l.Worktree)
	res, err := Receipt(repo.Root(), runID, path, DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("handed in again once unlocked: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

// TestAHandBackDoesNotResetABranchThatMoved: the save-aside resets the
// worktree to the commit its patch applies to, which would drop a commit made
// since the bundle was saved.
func TestAHandBackDoesNotResetABranchThatMoved(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	uncommitted(t, l, "one.txt", "edited\n")
	moved := ""
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		rel, n, at, err := save(root, repoRoot, id, lane)
		moved = laneCommit(t, repo, l, "two.txt")
		return rel, n, at, err
	})
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a branch that moved since it was saved is not reset")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "moved while its work was being saved") {
		t.Fatalf("the refusal says why: %+v", r)
	}
	if got := strings.TrimSpace(repo.Git("rev-parse", "refs/heads/"+l.Branch)); got != moved {
		t.Fatalf("the branch is kept at its new tip %s: %s", moved, got)
	}
	wantStillUncommitted(t, l, "one.txt", "edited\n")
}

// A lane whose index records a submodule: git removes no such worktree without
// --force, so the hand-back uses it where the worktree's status lists nothing.

// withSubmodule commits, in the lane's worktree, a gitlink with a repository
// checked out at its path, and returns the lane's tip.
func withSubmodule(t *testing.T, repo *gittest.Repo, l Lane) string {
	t.Helper()
	sub := gittest.NewRepo(t)
	sub.Write("s.txt", "s\n")
	sub.Commit("sub seed")
	repo.Git("clone", "-q", sub.Root(), filepath.Join(l.Worktree, "vendored"))
	repo.Git("-C", l.Worktree, "add", "--", "vendored")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: vendored")
	return strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
}

func TestAHandBackOfALaneWithASubmoduleIsTaken(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	tip := withSubmodule(t, repo, l)
	res, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err != nil {
		t.Fatalf("a lane holding a submodule is handed back: %v", err)
	}
	wantHandBackSaved(t, repo, runID, res, l, tip)
}

// TestAHandBackOfALaneWithASubmoduleKeepsAFileThatAppeared: the forced removal
// is made only of a worktree whose status lists nothing, so a file made after
// the worktree was read refuses the receipt and stays.
func TestAHandBackOfALaneWithASubmoduleKeepsAFileThatAppeared(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	withSubmodule(t, repo, l)
	standInSave(t, func(save func(*os.Root, string, string, Lane) (string, int, string, error), root *os.Root, repoRoot, id string, lane Lane) (string, int, string, error) {
		uncommitted(t, l, "late.txt", "made since the worktree was read\n")
		return save(root, repoRoot, id, lane)
	})
	state := stateBytes(t, repo.Root(), runID)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("a worktree holding a file nothing saved is not removed")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "could not discard the lane's worktree") {
		t.Fatalf("the refusal says why: %+v", r)
	}
	wantNothingRemoved(t, repo, runID, l, state)
	wantStillUncommitted(t, l, "late.txt", "made since the worktree was read\n")
	if b := bundlesIn(t, repo, runID); len(b) != 0 {
		t.Fatalf("the bundle this hand-in made is taken away: %v", b)
	}
}
