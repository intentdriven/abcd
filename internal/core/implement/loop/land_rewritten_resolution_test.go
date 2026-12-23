package loop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A fix round that rebases or amends the lane's branch, and names no
// resolution afresh, leaves an earlier receipt's commit off the branch
// (iss-2610080243358597). The landing resolves at the commit the branch carries
// with the same change, or refuses naming the stale commit.

// rewriteFix rewrites the lane's fix commit, its tip, as a fix round's rebase
// would: the message alone, or the change too when change is set. It makes
// the new tip the judged head and the head of the lane's latest round, and
// returns it.
func (f *landFixture) rewriteFix(t *testing.T, l Lane, change bool) string {
	t.Helper()
	if change {
		return f.rewriteFixTo(t, l, "another fix\n")
	}
	return f.rewriteFixTo(t, l, "")
}

// rewriteFixTo is rewriteFix with the fix's file rewritten to content, or
// left as it is when content is "".
func (f *landFixture) rewriteFixTo(t *testing.T, l Lane, content string) string {
	t.Helper()
	if content != "" {
		if err := os.WriteFile(filepath.Join(l.Worktree, "fix.txt"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		f.repo.Git("-C", l.Worktree, "add", "--", "fix.txt")
	}
	f.repo.Git("-C", l.Worktree, "commit", "-q", "--amend", "-m", "lane: fix.txt, after a fix round")
	head := strings.TrimSpace(f.repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		cur := &st.Lanes[st.current()]
		cur.HeadSHA = head
		cur.Validation[len(cur.Validation)-1].HeadSHA = head
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	return head
}

// TestARewrittenFixIsResolvedAtTheCommitTheBranchCarries: the resolution's
// commit follows the fix to its rewritten commit, by patch id, and the
// resolved record names that one.
func TestARewrittenFixIsResolvedAtTheCommitTheBranchCarries(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	stale := l.Resolves[0].Commit
	if stale != l.HeadSHA {
		t.Fatalf("premise: the fix is the lane's tip: %s %s", stale, l.HeadSHA)
	}
	rewritten := f.rewriteFix(t, l, false)
	f.step(t) // prepare
	if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
		t.Fatalf("the landing resolves at the rewritten commit %s rather than refuse the stale %s: %v", shortSHA(rewritten), shortSHA(stale), err)
	}
	l = currentLane(t, f.repo, f.runID)
	if l.Landing == nil || !l.Landing.RecordsDone {
		t.Fatalf("the records commit is made: %+v", l.Landing)
	}
	if got := l.Resolves[0].Commit; got != rewritten {
		t.Fatalf("the lane's resolution names the rewritten commit: got %s, want %s", got, rewritten)
	}
	files := f.repo.Git("-C", l.Worktree, "ls-tree", "-r", "--name-only", l.HeadSHA, "--", ".abcd/work/issues/resolved/")
	var rec string
	for _, p := range strings.Split(strings.TrimSpace(files), "\n") {
		if strings.HasPrefix(filepath.Base(p), f.issue+"-") {
			rec = f.repo.Git("-C", l.Worktree, "show", l.HeadSHA+":"+p)
		}
	}
	if !strings.Contains(rec, rewritten) || strings.Contains(rec, stale) {
		t.Fatalf("the resolved record names the rewritten commit %s and not the stale %s:\n%s", rewritten, stale, rec)
	}
}

// TestARewrittenFixWithAnotherChangeIsRefusedNamingTheStaleCommit: a fix
// round that changed the fix leaves no commit with the same change, and the
// landing refuses before it writes anything, naming the stale commit and the
// state file and field to correct.
func TestARewrittenFixWithAnotherChangeIsRefusedNamingTheStaleCommit(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	stale := l.Resolves[0].Commit
	f.rewriteFix(t, l, true)
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, shortSHA(stale)) || !strings.Contains(r.Reason, "does not reach") || !strings.Contains(r.Reason, "no commit of the lane's") {
		t.Fatalf("the refusal names the stale commit and that no commit matched: %+v", r)
	}
	if !strings.Contains(r.Remedy, StateRelPath(f.runID)) || !strings.Contains(r.Remedy, "lanes[].resolves[].commit") {
		t.Fatalf("the remedy names the state file and the field to correct: %+v", r)
	}
	if !openIn(l.Worktree, f.issue) {
		t.Fatalf("nothing is resolved in the lane's worktree")
	}
}

// TestAResolutionNamingNoStoredCommitIsRefusedSayingSo: a resolution whose
// commit the repository no longer stores is refused naming that, not as a
// change no commit carries.
func TestAResolutionNamingNoStoredCommitIsRefusedSayingSo(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	gone := strings.Repeat("e", 40)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Resolves[0].Commit = gone
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, shortSHA(gone)) || !strings.Contains(r.Reason, "names no commit this repository stores") {
		t.Fatalf("the refusal says the commit is not stored: %+v", r)
	}
	if !openIn(l.Worktree, f.issue) {
		t.Fatalf("nothing is resolved in the lane's worktree")
	}
}

// TestARepointThatCannotReadTheLaneRefusesSayingSo: a read of the lane's
// range that fails (here a sync whose merged commit is not stored, standing
// in for an output cap or a deadline) is refused as a read that failed, never
// as a change no commit carries.
func TestARepointThatCannotReadTheLaneRefusesSayingSo(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	rewritten := f.rewriteFix(t, l, false)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		cur := &st.Lanes[st.current()]
		cur.Syncs = append(cur.Syncs, Sync{Merged: strings.Repeat("d", 40), Head: rewritten})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, "could not be read") || strings.Contains(r.Reason, "no commit of the lane's") {
		t.Fatalf("the refusal says the lane's range could not be read: %+v", r)
	}
	if !openIn(l.Worktree, f.issue) {
		t.Fatalf("nothing is resolved in the lane's worktree")
	}
}

// TestAFoundRecordsCommitKeepsTheRepointedResolution: a call killed after its
// records commit and before its state write leaves the stale commit on the
// lane; the next call finds the commit and repoints the resolution again, so
// the pull request names the commit the branch carries.
func TestAFoundRecordsCommitKeepsTheRepointedResolution(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	stale := l.Resolves[0].Commit
	rewritten := f.rewriteFix(t, l, false)
	f.step(t) // prepare
	f.wantsRecordsCommit(t)
	// The state as the killed call left it: the records commit is on the
	// branch, and the state still holds the judged head and the stale commit.
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		cur := &st.Lanes[st.current()]
		cur.HeadSHA = rewritten
		cur.Landing.Records, cur.Landing.RecordsDone = "", false
		cur.Resolves[0].Commit = stale
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
		t.Fatalf("the records commit is found: %v", err)
	}
	l = currentLane(t, f.repo, f.runID)
	if l.Landing == nil || !l.Landing.RecordsDone || l.HeadSHA == rewritten {
		t.Fatalf("premise: the records commit was found: %+v %s", l.Landing, l.HeadSHA)
	}
	if got := l.Resolves[0].Commit; got != rewritten {
		t.Fatalf("the found landing names the rewritten commit: got %s, want %s", got, rewritten)
	}
}

// TestAFoundRecordsCommitWhoseStampIsNotTheLanesIsRefused: a records commit
// found on the judged head whose resolved record names another commit than
// the lane's fix is not adopted.
func TestAFoundRecordsCommitWhoseStampIsNotTheLanesIsRefused(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	judged, fix := l.HeadSHA, l.Resolves[0].Commit
	f.step(t) // prepare
	l = f.wantsRecordsCommit(t)
	files := f.repo.Git("-C", l.Worktree, "ls-tree", "-r", "--name-only", "HEAD", "--", ".abcd/work/issues/resolved/")
	var rel string
	for _, p := range strings.Split(strings.TrimSpace(files), "\n") {
		if strings.HasPrefix(filepath.Base(p), f.issue+"-") {
			rel = p
		}
	}
	path := filepath.Join(l.Worktree, filepath.FromSlash(rel))
	body, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(body), fix) {
		t.Fatalf("premise: the resolved record names the fix: %v\n%s", err, body)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(body), fix, l.BaseSHA)), 0o644); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("-C", l.Worktree, "commit", "-q", "--amend", "--no-edit", "-a")
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		cur := &st.Lanes[st.current()]
		cur.HeadSHA = judged
		cur.Landing.Records, cur.Landing.RecordsDone = "", false
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, "the stamp of "+shortSHA(fix)) {
		t.Fatalf("the found commit is refused for its stamp: %+v", r)
	}
}

// TestAResolutionFromBeforeTheLanesBaseIsRefused: a commit the judged head
// reaches from before the lane's base, set by hand in the state, is no fix the
// lane made, and the landing refuses it before anything is written.
func TestAResolutionFromBeforeTheLanesBaseIsRefused(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Resolves[0].Commit = l.BaseSHA
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, "already reaches") || !strings.Contains(r.Remedy, "lanes[].resolves[].commit") {
		t.Fatalf("the refusal says the commit is not the lane's own: %+v", r)
	}
	if !openIn(l.Worktree, f.issue) {
		t.Fatalf("nothing is resolved in the lane's worktree")
	}
}

// TestADiffBaseThatIsNoCommitNameIsRefusedBeforeGitReadsIt: a sync's merged
// commit in the state that is not a full commit name never reaches git, where
// one shaped as an option would be read as one.
func TestADiffBaseThatIsNoCommitNameIsRefusedBeforeGitReadsIt(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	rewritten := f.rewriteFix(t, l, false)
	out := filepath.Join(t.TempDir(), "written")
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		cur := &st.Lanes[st.current()]
		cur.Syncs = append(cur.Syncs, Sync{Merged: "--output=" + out, Head: rewritten})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if written, _ := filepath.Glob(out + "*"); len(written) > 0 {
		t.Fatalf("git took the base as an option and wrote %v", written)
	}
	if !strings.Contains(r.Reason, "not a full commit name") {
		t.Fatalf("the refusal names the base: %+v", r)
	}
}

// TestAnAbbreviatedResolutionSetByHandIsTakenAtItsFullName: the remedy's
// hand-set commit may be the abbreviated name git log shows; the landing takes
// it at the full name of the commit it names.
func TestAnAbbreviatedResolutionSetByHandIsTakenAtItsFullName(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	rewritten := f.rewriteFix(t, l, true)
	if err := mutate(f.repo.Root(), f.runID, func(_ *os.Root, st *State) (bool, error) {
		st.Lanes[st.current()].Resolves[0].Commit = rewritten[:12]
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	f.step(t) // prepare
	if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err != nil {
		t.Fatalf("an abbreviated name of a stored commit on the lane is taken: %v", err)
	}
	if got := currentLane(t, f.repo, f.runID).Resolves[0].Commit; got != rewritten {
		t.Fatalf("the resolution is kept at the full name: got %s, want %s", got, rewritten)
	}
}

// TestAFixThatDiffersInWhiteSpaceIsNotTheSameChange: a fix round's commit that
// differs from the stale one in white space alone carries another change,
// which matters in a file where white space is syntax, so it is not taken.
func TestAFixThatDiffersInWhiteSpaceIsNotTheSameChange(t *testing.T) {
	f := drainLandFixture(t)
	l := f.walkIssueLaneToLand(t)
	f.rewriteFixTo(t, l, "fix. txt\n")
	f.step(t) // prepare
	r := f.wantsRefusedStep(t)
	if !strings.Contains(r.Reason, "no commit of the lane's") {
		t.Fatalf("a change in white space is no match: %+v", r)
	}
}
