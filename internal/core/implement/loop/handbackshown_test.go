package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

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
	line := handedBackLine(t, repo, runID)
	if !strings.Contains(line, "kept its worktree and branch") || !strings.Contains(line, "dry run") {
		t.Fatalf("the record says the worktree was kept and why: %q", line)
	}
	if named, lane := printedDiscard(t, line); named != runID || lane != l.ID {
		t.Fatalf("the way out names this run's lane: %q %q", named, lane)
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
	if r := mustRefusal(t, err); !strings.Contains(r.Remedy, "--run "+runID+" --discard "+l.ID) {
		t.Fatalf("the way out names the discard with its run: %+v", r)
	}
}

// A worktree with nothing to list is removed all the same, so a refusal of the
// step after it never reads as nothing written.
func TestABranchDeleteRefusedAfterAnUnlistedRemovalStillSaysTheWorktreeWent(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	// A lane's worktree holds an ignored local tier from the start; without it
	// the dry run has nothing to list.
	if err := os.RemoveAll(filepath.Join(l.Worktree, ".abcd", ".work.local")); err != nil {
		t.Fatal(err)
	}
	if row := showRemoval(context.Background(), repo.Root(), l.Worktree); row.Path == "" || row.Unread != "" || len(row.Taken) != 0 {
		t.Fatalf("premise: the dry run draws the worktree and lists nothing: %+v", row)
	}
	lockBranchAtRemoval(t, repo, l.Branch)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	r := mustRefusal(t, err)
	if _, serr := os.Stat(l.Worktree); !errors.Is(serr, os.ErrNotExist) {
		t.Fatalf("premise: the worktree was removed before the delete: %v", serr)
	}
	if r.Wrote == "" || !strings.Contains(r.Reason, "worktree was removed") || strings.Contains(r.Reason, "dry run listed") {
		t.Fatalf("the refusal says the worktree went and lists nothing: %+v", r)
	}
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

// printedDiscard takes the run and the lane out of the discard said names, and
// fails the test where it names none, or says to delete the branch by hand.
func printedDiscard(t *testing.T, said string) (runID, laneID string) {
	t.Helper()
	m := regexp.MustCompile("`abcd implement step --run (run-[0-9]+) --discard (lane-[0-9]+)`").FindStringSubmatch(said)
	if m == nil {
		t.Fatalf("the way out names the discard with its run and lane: %q", said)
	}
	if strings.Contains(said, "delete its branch") {
		t.Fatalf("the branch holds the only copy of the commits, so no way deletes it by hand: %q", said)
	}
	return m[1], m[2]
}

// TestAHandBackKeptForAWorktreeTooLargeToListNamesAWayOut: the hand-back is
// taken, so no later step tries the removal again; the record names what does.
func TestAHandBackKeptForAWorktreeTooLargeToListNamesAWayOut(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	notes := tierFile(t, l.Worktree, "notes.md")
	removalCap(t, 1)
	line := wantKeptHandBack(t, repo, runID, l, dir)
	for _, want := range []string{"by its own path", "git worktree remove --force"} {
		if !strings.Contains(line, want) {
			t.Fatalf("the record names a way out (%q): %q", want, line)
		}
	}
	named, lane := printedDiscard(t, line)
	// The way it names works: the listed paths removed, the discard ends it.
	if err := os.RemoveAll(filepath.Dir(notes)); err != nil {
		t.Fatal(err)
	}
	if _, err := Discard(repo.Root(), named, lane, pastTheLease(t, repo, named)); err != nil {
		t.Fatalf("the named discard ends the lane: %v", err)
	}
	wantLaneGone(t, repo, l)
}

// TestTheWayOutOfAKeptHandBackEndsItsOwnRunBesideANewerOne: a newer run of the
// same issue has a lane-1 too, and a discard that names no run takes that one.
// The printed line, followed to its end by removing the worktree by hand, ends
// the handed-back lane with its commits saved and leaves the newer run's alone.
func TestTheWayOutOfAKeptHandBackEndsItsOwnRunBesideANewerOne(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	c := &clock{t: time.Now().UTC().Truncate(time.Second)}
	o := Options{Now: c.now}
	old := drainToLane(t, repo, o, DrainOptions{}).Start.RunID
	advanceTo(t, repo, old, StageImplement)
	st, err := ReadState(repo.Root(), old)
	if err != nil {
		t.Fatal(err)
	}
	l := st.Lanes[0]
	tip := laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	removalCap(t, 1)
	handBackLaneOf(t, repo, old, o, LaneHandBack{Kind: HandBackDesignFinding, Reason: "the page needs a decision", Home: "the brief"})
	line := handedBackLine(t, repo, old)

	c.t = c.t.Add(time.Minute)
	if _, err := Drain(repo.Root(), o, DrainOptions{}); err != nil {
		t.Fatal(err)
	}
	editOnOrigin(t, bare, secondIssue)
	c.t = c.t.Add(time.Minute)
	again, err := Drain(repo.Root(), o, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(time.Minute)
	opened := judge(t, repo, o, again, JudgementNo, "", "an internal page fix")
	if opened.Start == nil || opened.Start.RunID == old {
		t.Fatalf("premise: a newer run of the issue: %+v", opened.Start)
	}
	newer := opened.Start.RunID
	advanceTo(t, repo, newer, StageImplement)
	ns, err := ReadState(repo.Root(), newer)
	if err != nil {
		t.Fatal(err)
	}
	other := ns.Lanes[0]
	if got, err := Resolve(repo.Root(), ""); err != nil || got != newer || other.ID != l.ID {
		t.Fatalf("premise: with no run named, %s of the newer run is the one addressed: %q %q %v", l.ID, got, other.ID, err)
	}

	named, lane := printedDiscard(t, line)
	repo.Git("worktree", "remove", "--force", l.Worktree)
	res, err := Discard(repo.Root(), named, lane, o)
	if err != nil {
		t.Fatalf("the named discard ends the handed-back lane: %v", err)
	}
	wantBundled(t, repo, old, res, l.Branch, tip)
	wantLaneGone(t, repo, l)
	if _, err := os.Stat(other.Worktree); err != nil {
		t.Fatalf("the newer run's worktree stands: %v", err)
	}
	if gitErr(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+other.Branch) != nil {
		t.Fatal("the newer run's branch stands")
	}
}

// TestAPersonsDiscardOfAWorktreeTooLargeToListNamesTheDiscard: the refusal's
// way out ends with the discard again, which saves the commits, never with the
// branch deleted by hand.
func TestAPersonsDiscardOfAWorktreeTooLargeToListNamesTheDiscard(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	tip := laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	removalCap(t, 1)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	named, lane := printedDiscard(t, mustRefusal(t, err).Remedy)
	repo.Git("worktree", "remove", "--force", l.Worktree)
	res, err := Discard(repo.Root(), named, lane, pastTheLease(t, repo, named))
	if err != nil {
		t.Fatalf("the named discard ends the lane: %v", err)
	}
	wantBundled(t, repo, runID, res, l.Branch, tip)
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
	line := wantKeptHandBack(t, repo, runID, l, dir)
	if !strings.Contains(line, "could not be drawn") {
		t.Fatalf("the record says the row could not be drawn: %q", line)
	}
	printedDiscard(t, line)
}

// TestAHandBackKeptAfterGitRefusedNamesTheWayOut: git refuses before it
// removes anything, with nothing uncommitted to name, so nothing is said to be
// gone and the record names the discard.
func TestAHandBackKeptAfterGitRefusedNamesTheWayOut(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	failRemoval(t, func(string) {})
	line := wantKeptHandBack(t, repo, runID, l, dir)
	if strings.Contains(line, "may be gone") {
		t.Fatalf("nothing was begun, so nothing is said to be gone: %q", line)
	}
	printedDiscard(t, line)
}

// TestAHandBackIsRefusedWhenTheSecondStatusCannotBeRead: the row differs and
// git cannot say whether anything is uncommitted, so the hand-back is refused,
// as at the first read.
func TestAHandBackIsRefusedWhenTheSecondStatusCannotBeRead(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	index := strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "--path-format=absolute", "--git-path", "index"))
	onRemovalShown(t, func(string) {
		if err := os.WriteFile(index, []byte("not an index\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	if err == nil {
		t.Fatal("the hand-back is refused")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "could not say whether") {
		t.Fatalf("the refusal is the first read's: %+v", r)
	}
	if _, err := os.Stat(l.Worktree); err != nil {
		t.Fatalf("the worktree stands: %v", err)
	}
	for _, f := range runDirFiles(t, repo, runID) {
		if strings.HasSuffix(f, ".bundle") {
			t.Fatalf("a refused hand-in leaves no bundle: %q", f)
		}
	}
}

// failRemoval stands in for git's removal failing, having first done to the
// worktree what began does.
func failRemoval(t *testing.T, began func(worktree string)) {
	t.Helper()
	was := gitRemoveWorktree
	t.Cleanup(func() { gitRemoveWorktree = was })
	gitRemoveWorktree = func(_, path string) error {
		began(path)
		return errors.New("git worktree: exit status 255 (error: failed to delete the worktree: Permission denied)")
	}
}

// failRemovalPartway is git's removal failing once the local tier is gone.
func failRemovalPartway(t *testing.T) {
	t.Helper()
	failRemoval(t, func(worktree string) {
		if err := os.RemoveAll(filepath.Join(worktree, ".abcd", ".work.local")); err != nil {
			t.Fatal(err)
		}
	})
}

// wantMayBeGone fails the test unless err is a refusal saying that files may be
// gone and naming what the dry run listed, not claiming nothing was written.
func wantMayBeGone(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("a removal git did not finish is refused")
	}
	r := mustRefusal(t, err)
	for _, want := range []string{"could not", "files may be gone", "its dry run had listed", ".abcd/.work.local/"} {
		if !strings.Contains(r.Reason, want) {
			t.Fatalf("the refusal says %q: %q", want, r.Reason)
		}
	}
	if r.Wrote == "" {
		t.Fatalf("the refusal does not say that nothing was written: %+v", r)
	}
}

func TestAHandBacksRemovalThatStopsPartwayNamesWhatMayBeGone(t *testing.T) {
	repo, runID, l, dir := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	failRemovalPartway(t)
	_, err := Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
	wantMayBeGone(t, err)
}

func TestAPersonsDiscardWhoseRemovalStopsPartwayNamesWhatMayBeGone(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	tierFile(t, l.Worktree, "notes.md")
	failRemovalPartway(t)
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	wantMayBeGone(t, err)
}

func TestALandingsRemovalThatStopsPartwayNamesWhatMayBeGone(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	sweepCalls(t, func(string) string { return "" })
	failRemovalPartway(t)
	f.merged(t, l.HeadSHA)
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	wantMayBeGone(t, err)
}

// TestALandingWhoseBranchDeleteFailsNamesWhatWentAndThenSaysTheWorktreeWasGone:
// the refusal is where the names are; the step after it finds no worktree and
// says so, never that its dry run listed nothing.
func TestALandingWhoseBranchDeleteFailsNamesWhatWentAndThenSaysTheWorktreeWasGone(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	sweepCalls(t, func(string) string { return "" })
	lockBranchAtRemoval(t, f.repo, l.Branch)
	f.merged(t, l.HeadSHA)
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	if err == nil {
		t.Fatal("the branch's delete is refused")
	}
	wantBranchDeleteRefused(t, err, l)
	if r := mustRefusal(t, err); r.Wrote == "" {
		t.Fatalf("the refusal does not say that nothing was written: %+v", r)
	}

	afterRemovalShown = func(context.Context, string) {}
	if err := os.Remove(filepath.Join(f.repo.Root(), ".git", "refs", "heads", filepath.FromSlash(l.Branch)+".lock")); err != nil {
		t.Fatal(err)
	}
	f.step(t)
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if text := recordText(st); !strings.Contains(text, "worktree was already gone") || strings.Contains(text, "listed nothing") {
		t.Fatalf("the record says the worktree was already gone:\n%s", text)
	}
}

// TestAPersonsDiscardRefusesAnUntrackedFileWhateverGitIsSetToShow: git reads
// the status itself before a removal, by the person's
// status.showUntrackedFiles.
func TestAPersonsDiscardRefusesAnUntrackedFileWhateverGitIsSetToShow(t *testing.T) {
	repo, runID, l, _ := awaitingLane(t)
	laneCommit(t, repo, l, "one.txt")
	cfg := filepath.Join(testHome(t), ".gitconfig")
	if err := os.WriteFile(cfg, []byte("[status]\n\tshowUntrackedFiles = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	untracked := filepath.Join(l.Worktree, "draft.txt")
	if err := os.WriteFile(untracked, []byte("a draft\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
	if _, statErr := os.Stat(untracked); statErr != nil {
		t.Fatalf("the untracked file stands: %v (the discard answered %v)", statErr, err)
	}
	if err == nil {
		t.Fatal("the discard is refused")
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "could not remove") || strings.Contains(r.Reason, "may be gone") {
		t.Fatalf("git refused before it began: %+v", r)
	}
}

// lockRunAfterRemoval makes the run's directory unwritable once git has removed
// the worktree, so the run's state cannot be saved after the removal.
func lockRunAfterRemoval(t *testing.T, repo *gittest.Repo, runID string) {
	t.Helper()
	dir := filepath.Join(repo.Root(), filepath.FromSlash(runRel(runID)))
	was := gitRemoveWorktree
	t.Cleanup(func() {
		gitRemoveWorktree = was
		_ = os.Chmod(dir, 0o755)
	})
	gitRemoveWorktree = func(root, path string) error {
		err := was(root, path)
		if cerr := os.Chmod(dir, 0o500); cerr != nil {
			t.Fatal(cerr)
		}
		return err
	}
}

func TestADiscardWhoseStateCannotBeSavedNamesWhatWentWithTheWorktree(t *testing.T) {
	for _, by := range []string{"a person", "a hand-back"} {
		t.Run(by, func(t *testing.T) {
			repo, runID, l, dir := awaitingLane(t)
			laneCommit(t, repo, l, "one.txt")
			tierFile(t, l.Worktree, "notes.md")
			lockRunAfterRemoval(t, repo, runID)
			var err error
			if by == "a person" {
				_, err = Discard(repo.Root(), runID, l.ID, pastTheLease(t, repo, runID))
			} else {
				_, err = Receipt(repo.Root(), runID, handingLaneBack(t, runID, l, dir), DefaultStages(), Options{})
			}
			if _, statErr := os.Stat(l.Worktree); !errors.Is(statErr, os.ErrNotExist) || err == nil {
				t.Fatalf("premise: the worktree was removed and the save failed: %v %v", statErr, err)
			}
			wantWentNamed(t, err.Error())
		})
	}
}
