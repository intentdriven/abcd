package loop

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// adoptIssueFixture is an issue's run on a repository whose default branch is
// on a local bare remote, with the stub forge client first on PATH, its one
// lane awaiting its implementer: the lane a person then finishes by hand
// (iss-2610261739363732).
func adoptIssueFixture(t *testing.T) *landFixture {
	t.Helper()
	runID, w := builtOnce(t, "adoptIssueFixture", func(w *fixtureWorld) string {
		repo := issueRepo(t)
		asPatInEnv(t)
		gittest.InitBare(t, w.bare)
		repo.Git("remote", "add", "origin", w.bare)
		repo.Git("push", "-q", "origin", "main")
		repo.Git("fetch", "-q", "origin")
		installStubGH(t, w.gh)
		w.putGHFirst(t)
		start, err := Start(repo.Root(), eligibleIssue, Options{noReserve: true})
		if err != nil {
			t.Fatal(err)
		}
		stepTo(t, repo, start.RunID, DefaultStages(), StageImplement)
		if res, err := advance(repo.Root(), start.RunID, DefaultStages(), Options{}); err != nil || res.Awaiting == nil {
			t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
		}
		return start.RunID
	})
	asPatInEnv(t)
	w.putGHFirst(t)
	return &landFixture{repo: w.repo, bare: w.bare, gh: w.gh, issue: eligibleIssue, runID: runID, stages: DefaultStages(), world: w}
}

// forgeHolds tells the stub forge what `implement adopt` reads of pull request
// pr: its state, head branch, head commit, base and whether it comes from
// another repository.
func (f *landFixture) forgeHolds(t *testing.T, pr int, state, branch, head, base string, cross bool) {
	t.Helper()
	b, err := json.Marshal(map[string]any{"number": pr, "url": "https://example.com/o/r/pull/" + strconv.Itoa(pr), "state": state,
		"headRefName": branch, "headRefOid": head, "baseRefName": base, "isCrossRepository": cross})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.gh, "adopt.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.gh, "state"), []byte(state+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// finishedByHand commits a fix on the lane's own branch, as a person finishing
// the lane outside the loop does, resolving the lane's issue in the same
// commit when resolve is set, and returns the commit.
func finishedByHand(t *testing.T, f *landFixture, l Lane, resolve bool) string {
	t.Helper()
	wt := l.Worktree
	if err := os.WriteFile(filepath.Join(wt, "fixed-by-hand.txt"), []byte("fixed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.repo.Git("-C", wt, "add", "--", "fixed-by-hand.txt")
	if resolve {
		open := strings.TrimSpace(f.repo.Git("-C", wt, "ls-files", "--", ".abcd/work/issues/open/"+f.issue+"-*"))
		if open == "" {
			t.Fatalf("premise: %s is open on the lane's branch", f.issue)
		}
		if err := os.MkdirAll(filepath.Join(wt, ".abcd", "work", "issues", "resolved"), 0o755); err != nil {
			t.Fatal(err)
		}
		f.repo.Git("-C", wt, "mv", "--", open, strings.Replace(open, "/open/", "/resolved/", 1))
	}
	f.repo.Git("-C", wt, "commit", "-q", "-m", "fix by hand")
	return strings.TrimSpace(f.repo.Git("-C", wt, "rev-parse", "HEAD"))
}

// TestALaneFinishedByHandIsAdoptedAndTheDrainMovesOn is iss-2610261739363732:
// a drain lane its implementer never handed back, finished by hand on its own
// branch with its issue resolved there and a pull request opened for it, is
// adopted as the lane's landing. The drain then reads the lane at its pull
// request, the loop never arms or pushes to the person's pull request, and
// once it has merged the lane's next step cleans the lane up and completes
// the run.
func TestALaneFinishedByHandIsAdoptedAndTheDrainMovesOn(t *testing.T) {
	f := adoptIssueFixture(t)
	l := currentLane(t, f.repo, f.runID)
	head := finishedByHand(t, f, l, true)
	f.repo.Git("-C", l.Worktree, "push", "-q", "origin", "HEAD:refs/heads/"+l.Branch)
	f.forgeHolds(t, 7, "OPEN", l.Branch, head, "main", false)

	run, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	if outcome, _, _ := laneOutcome(run); outcome != DrainLaneInProgress {
		t.Fatalf("premise: the lane finished by hand still reads as in progress: %s", outcome)
	}

	res, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, pastTheLease(t, f.repo, f.runID))
	if err != nil {
		t.Fatalf("a pull request on the lane's own branch carrying its head and its resolved issue is adopted: %v", err)
	}
	if res.PR != 7 || res.Head != head || res.State != "OPEN" {
		t.Fatalf("the adoption says what it recorded: %+v", res)
	}
	run, err = ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	outcome, pr, _ := laneOutcome(run)
	if outcome != DrainLanePullRequest || pr != 7 {
		t.Fatalf("the drain reads an adopted lane at its pull request, so its next move opens the next lane: %s #%d", outcome, pr)
	}
	got := run.Lanes[0]
	if got.Stage != StageLand || len(got.Awaits) != 0 || got.Landing == nil || got.Landing.AdoptedFrom != l.Branch || got.Landing.Pushed != head {
		t.Fatalf("the lane waits at its landing for the adopted pull request's merge, its implementer's slot freed: %+v", got)
	}
	_, err = Adopt(f.repo.Root(), f.runID, l.ID, 7, Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "already lands through pull request #7") {
		t.Fatalf("a lane already landing is not adopted twice: %+v", r)
	}

	// Not merged yet: the loop waits, and neither arms nor pushes anything.
	_, err = advance(f.repo.Root(), f.runID, f.stages, Options{})
	if r := mustRefusal(t, err); !r.Contention || !strings.Contains(r.Reason, "not merged") {
		t.Fatalf("an adopted pull request not yet merged is waited on: %+v", r)
	}
	if log := f.ghLog(t); strings.Contains(log, "pr merge") || strings.Contains(log, "pr create") || strings.Contains(log, "pr edit") {
		t.Fatalf("the loop arms, opens and edits nothing of a pull request it adopted:\n%s", log)
	}

	f.merged(t, head)
	step := f.step(t)
	if step.PerformedStage != StageLand || !step.Complete {
		t.Fatalf("once merged, the adopted landing cleans the lane up and completes the run: %+v", step)
	}
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lane's worktree is removed: %v", err)
	}
	if out := f.repo.Git("branch", "--list", l.Branch); out != "" {
		t.Fatalf("the lane's branch is removed: %q", out)
	}
}

// TestAnIntentLaneLandedFromAnotherBranchIsAdopted is the stuck run the
// person was shown (run-2612090107083784): an intent's lane waiting at its
// landing for a preflight receipt whose work was landed by hand from another
// branch, carrying the loop's records commit and a fix on top, and merged.
// Adopting that pull request lets the lane's next step see the merge and
// clean the lane up.
func TestAnIntentLaneLandedFromAnotherBranchIsAdopted(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.validatedOnce(t)
	f.step(t)
	f.step(t)
	l := currentLane(t, f.repo, f.runID)
	if l.Landing == nil || !l.Landing.RecordsDone {
		t.Fatalf("premise: the lane's records commit is made: %+v", l.Landing)
	}
	_, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "preflight receipt") {
		t.Fatalf("premise: the lane waits for a preflight receipt: %+v", r)
	}

	tree := strings.TrimSpace(f.repo.Git("rev-parse", l.HeadSHA+"^{tree}"))
	byHand := strings.TrimSpace(f.repo.Git("commit-tree", tree, "-p", l.HeadSHA, "-m", "test: read the record from whichever folder holds it"))
	f.repo.Git("push", "-q", "origin", byHand+":refs/heads/by-hand")
	f.forgeHolds(t, 9, "MERGED", "by-hand", byHand, "main", false)
	f.repo.Git("push", "-q", "origin", byHand+":refs/heads/main")

	if _, err := Adopt(f.repo.Root(), f.runID, "", 9, Options{}); err != nil {
		t.Fatalf("a merged pull request from another branch carrying the lane's records commit is adopted: %v", err)
	}
	res := f.step(t)
	if res.PerformedStage != StageLand || !res.Complete {
		t.Fatalf("the adopted landing sees the merge and completes the run: %+v", res)
	}
	if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lane's worktree is removed: %v", err)
	}
}

// TestAnAdoptionIsRefusedForAPullRequestThatIsNotTheLanes: a pull request is
// adopted only when it is this repository's, into the default branch, not
// closed, carries the lane's head, and holds the lane's issue resolved; any
// other is refused naming why, and the run is left as it was.
func TestAnAdoptionIsRefusedForAPullRequestThatIsNotTheLanes(t *testing.T) {
	f := adoptIssueFixture(t)
	l := currentLane(t, f.repo, f.runID)
	unresolved := finishedByHand(t, f, l, false)
	tree := strings.TrimSpace(f.repo.Git("rev-parse", unresolved+"^{tree}"))
	orphan := strings.TrimSpace(f.repo.Git("commit-tree", tree, "-m", "unrelated"))
	resolved := finishedByHand(t, f, currentLane(t, f.repo, f.runID), true)
	f.repo.Git("push", "-q", "origin", resolved+":refs/heads/squashed-away")
	o := pastTheLease(t, f.repo, f.runID)

	cases := []struct {
		name, state, branch, head, base string
		cross                           bool
		want                            string
	}{
		{"the issue open at its head", "OPEN", l.Branch, unresolved, "main", false, f.issue},
		{"closed", "CLOSED", l.Branch, resolved, "main", false, "closed"},
		{"from another repository", "OPEN", l.Branch, resolved, "main", true, "another repository"},
		{"into another base", "OPEN", l.Branch, resolved, "release", false, "release"},
		{"not carrying the lane's head", "OPEN", l.Branch, orphan, "main", false, "does not carry"},
		// The lane has no commit of its own yet, so any pull request built
		// on main carries its head: only its own branch proves the work.
		{"from another branch before the lane has a commit", "OPEN", "someone-elses", resolved, "main", false, "no commit of its own"},
		// Merged by a squash: its head never reaches main, so the landing
		// could never prove the merge.
		{"merged off the default branch", "MERGED", l.Branch, resolved, "main", false, "squash"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f.forgeHolds(t, 7, c.state, c.branch, c.head, c.base, c.cross)
			_, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, o)
			if r := mustRefusal(t, err); r.Contention || !strings.Contains(r.Reason, c.want) {
				t.Fatalf("the adoption is refused naming %q: %+v", c.want, r)
			}
			if got := currentLane(t, f.repo, f.runID); got.PR != 0 || got.Landing != nil || got.Stage != StageImplement {
				t.Fatalf("a refused adoption leaves the lane as it was: %+v", got)
			}
		})
	}
	_, err := Adopt(f.repo.Root(), f.runID, "lane-9", 7, o)
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "lane-9") {
		t.Fatalf("a lane the run does not have is refused naming it: %+v", r)
	}
}

// TestADrainsNextSaysHowToAdoptOrRetireALaneInWork: the drain's next line
// for a lane in work says how to adopt its pull request when its work landed
// outside the loop, and how to end it, not only how to drive it.
func TestADrainsNextSaysHowToAdoptOrRetireALaneInWork(t *testing.T) {
	run := State{RunID: evRun, Lanes: []Lane{{ID: "lane-1", Stage: StageImplement}}}
	one := []inWorkLane{{lane: DrainLane{Issue: evIssue, RunID: evRun}, run: run}}
	two := []inWorkLane{one[0], {lane: DrainLane{Issue: secondIssue, RunID: "run-2612010000000002"},
		run: State{RunID: "run-2612010000000002", Lanes: []Lane{{ID: "lane-1", Stage: StageImplement}}}}}
	for _, next := range []string{inHandNext(one, 1, nil, stuckBounds{}), inHandNext(two, 2, nil, stuckBounds{})} {
		for _, want := range []string{
			"`abcd implement adopt --run " + evRun + " --pr <number>`",
			"`abcd implement step --run " + evRun + " --discard lane-1`",
		} {
			if !strings.Contains(next, want) {
				t.Errorf("the drain's next names %s:\n%s", want, next)
			}
		}
	}
}

// adoptedOpen is adoptIssueFixture's lane finished by hand on its own branch
// with its issue resolved, pushed, and adopted at open pull request #7.
func adoptedOpen(t *testing.T) (*landFixture, Lane) {
	t.Helper()
	f := adoptIssueFixture(t)
	l := currentLane(t, f.repo, f.runID)
	head := finishedByHand(t, f, l, true)
	f.repo.Git("-C", l.Worktree, "push", "-q", "origin", "HEAD:refs/heads/"+l.Branch)
	f.forgeHolds(t, 7, "OPEN", l.Branch, head, "main", false)
	if _, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, pastTheLease(t, f.repo, f.runID)); err != nil {
		t.Fatal(err)
	}
	return f, currentLane(t, f.repo, f.runID)
}

// TestAnAdoptedLandingIsTheVersionAfterUnadopted: a landing's adopted_from
// joined the state at version 35. A file of version 34 carrying it is not one
// its version wrote, and is refused naming it.
func TestAnAdoptedLandingIsTheVersionAfterUnadopted(t *testing.T) {
	if schemaVersionUnadopted+1 != 35 {
		t.Fatalf("an adopted landing raises the state to version 35, not %d", schemaVersionUnadopted+1)
	}
	f, _ := adoptedOpen(t)
	good := stateBytes(t, f.repo.Root(), f.runID)
	older := bytes.Replace(good, []byte(fmt.Sprintf(`"schema_version": %d,`, SchemaVersion)), []byte(`"schema_version": 34,`), 1)
	if bytes.Equal(older, good) {
		t.Fatal("premise: the version changed")
	}
	if err := os.WriteFile(runStatePath(f.repo.Root(), f.runID), older, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := ReadState(f.repo.Root(), f.runID)
	if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Reason, "`adopted_from`") || !strings.Contains(r.Reason, "which version 34 never wrote") {
		t.Fatalf("the read refuses naming adopted_from: %v", err)
	}
}

// TestAnAdoptedLandingIsNeverHeld: a hold after a sibling's hand-back clears a
// landing's merge rule, after which its next step would arm the pull request;
// an adopted landing is the person's, so it is not held and only waits for
// its merge, nothing armed.
func TestAnAdoptedLandingIsNeverHeld(t *testing.T) {
	f, l := adoptedOpen(t)
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	lane := l
	_, err = holdLane(Context{RepoRoot: f.repo.Root(), State: st, Now: time.Now().UTC()}, &lane)
	if r := mustRefusal(t, err); !r.Contention || !strings.Contains(r.Reason, "not merged") {
		t.Fatalf("an adopted landing waits for its merge rather than being held: %+v", r)
	}
	if lane.Hold != nil || lane.Landing.Merge == "" || lane.Landing.Armed {
		t.Fatalf("the adopted landing keeps its merge rule and is not held: %+v %+v", lane.Hold, lane.Landing)
	}
	if log := f.ghLog(t); strings.Contains(log, "pr merge") {
		t.Fatalf("nothing is armed:\n%s", log)
	}
}

// TestAnIntentLaneIsAdoptedOnlyOnceItsRecordsAreMade: an intent's lane lands
// the records its landing commits, so a pull request is adopted for it only
// once that commit is made.
func TestAnIntentLaneIsAdoptedOnlyOnceItsRecordsAreMade(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.validatedOnce(t)
	f.repo.Git("push", "-q", "origin", l.HeadSHA+":refs/heads/by-hand")
	f.forgeHolds(t, 9, "OPEN", "by-hand", l.HeadSHA, "main", false)
	_, err := Adopt(f.repo.Root(), f.runID, "", 9, Options{})
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "records commit") {
		t.Fatalf("an intent's lane with no records commit is not adopted: %+v", r)
	}
}

// TestADrainReadsAnAdoptedPullRequestFromAnotherBranch: an issue lane with
// its own commit, landed by hand from another branch and adopted, is read by
// the drain's parked listing at that branch (or, where the listing of the
// person's own does not show it, by its number): closed, it is handed back as
// closed; conflicting, it is left to the person and never synced.
func TestADrainReadsAnAdoptedPullRequestFromAnotherBranch(t *testing.T) {
	adopted := func(t *testing.T) *landFixture {
		t.Helper()
		f := syncFixture(t)
		l := f.passToLandOnce(t, "fix.txt")
		head := finishedByHand(t, f, l, true)
		f.repo.Git("-C", l.Worktree, "reset", "-q", "--hard", l.HeadSHA)
		f.repo.Git("push", "-q", "origin", head+":refs/heads/by-hand")
		f.forgeHolds(t, 7, "OPEN", "by-hand", head, "main", false)
		if _, err := Adopt(f.repo.Root(), f.runID, "", 7, Options{}); err != nil {
			t.Fatalf("a pull request from another branch carrying the lane's own commit is adopted: %v", err)
		}
		return f
	}
	for _, c := range []struct {
		name   string
		listed bool
		state  string
		want   string
	}{
		{"closed, listed", true, "CLOSED", ParkedClosed},
		{"closed, viewed by its number", false, "CLOSED", ParkedClosed},
		{"conflicting", true, "OPEN", ParkedConflicting},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := adopted(t)
			pr := stubPR{Number: 7, HeadRefName: "by-hand", State: c.state}
			if c.want == ParkedConflicting {
				pr.Mergeable, pr.MergeStateStatus = MergeableConflicting, "DIRTY"
			}
			if c.listed {
				f.listPRs(t, pr)
			} else {
				f.listPRs(t)
				b, err := json.Marshal(pr)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(f.gh, "view.json"), b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			byHand := f.remoteBranch(t, "by-hand")
			res, err := Drain(f.repo.Root(), Options{}, DrainOptions{})
			if err != nil {
				t.Fatalf("a drain move over an adopted pull request does not fail: %v", err)
			}
			if p := parkedOf(t, res, f.runID); p.State != c.want {
				t.Fatalf("the drain reads the adopted pull request as %s: %+v", c.want, p)
			}
			if got := f.remoteBranch(t, "by-hand"); got != byHand {
				t.Fatalf("nothing is pushed to the adopted pull request's branch: %s, was %s", got, byHand)
			}
			if log := f.ghLog(t); strings.Contains(log, "pr merge") {
				t.Fatalf("nothing is armed:\n%s", log)
			}
		})
	}
}

// TestAnAdoptedLaneIsDiscardedLeavingItsPullRequestOpen: a pull request adopted
// from outside the loop is the person's, so a discard ends the lane without
// reading or closing it: open, squash-merged after the adoption (whose step
// would otherwise refuse for good), or on a run a drive stopped on, where the
// forge names the lane's pull request. One merged with its head on the default
// branch has landed, so its discard is refused for the step that records it.
func TestAnAdoptedLaneIsDiscardedLeavingItsPullRequestOpen(t *testing.T) {
	for _, tc := range []struct {
		name   string
		state  string
		stop   bool
		onMain bool
	}{
		{"open", "OPEN", false, false},
		{"squash-merged after the adoption", "MERGED", false, false},
		{"on a run a drive stopped on", "OPEN", true, false},
		{"merged with its head on the default branch", "MERGED", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, l := adoptedOpen(t)
			f.forgeHolds(t, 7, tc.state, l.Branch, l.Landing.Pushed, "main", false)
			if err := os.WriteFile(filepath.Join(f.gh, "pr.json"), []byte(`[{"number":7,"url":"https://example.com/o/r/pull/7"}]`), 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.stop {
				if err := recordDriveStop(f.runID); err != nil {
					t.Fatal(err)
				}
				p, err := driveStopPath(f.runID)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Remove(p) })
			}
			if tc.onMain {
				f.repo.Git("push", "-q", "origin", l.Landing.Pushed+":refs/heads/main")
			}
			before := stateBytes(t, f.repo.Root(), f.runID)
			res, err := Discard(f.repo.Root(), f.runID, l.ID, pastTheLease(t, f.repo, f.runID))
			if tc.onMain {
				if r := mustRefusal(t, err); !strings.Contains(r.Reason, "has landed") || !strings.Contains(r.Remedy, "records the landing") {
					t.Fatalf("the discard of a landed adoption is refused for the step: %+v", r)
				}
				if !bytes.Equal(stateBytes(t, f.repo.Root(), f.runID), before) {
					t.Fatal("the refused discard changed the run's state")
				}
				return
			}
			if err != nil {
				t.Fatalf("an adopted lane is discarded: %v", err)
			}
			if res.Stage != StageDiscarded {
				t.Fatalf("the lane is discarded: %+v", res)
			}
			if log := f.ghLog(t); strings.Contains(log, "pr close") {
				t.Fatalf("the adopted pull request is left open:\n%s", log)
			}
			st, err := ReadState(f.repo.Root(), f.runID)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(recordText(st), "adopted from outside the loop, to the person") {
				t.Fatalf("the record says the pull request was left to the person:\n%s", recordText(st))
			}
		})
	}
}

// TestAnAdoptionIsRefusedOnARunStoppedOrDriven: an adoption moves a lane, so
// it is refused, changing nothing, on a run a drive stopped on and on one
// whose implementer is still out.
func TestAnAdoptionIsRefusedOnARunStoppedOrDriven(t *testing.T) {
	f := adoptIssueFixture(t)
	l := currentLane(t, f.repo, f.runID)
	head := finishedByHand(t, f, l, true)
	f.repo.Git("-C", l.Worktree, "push", "-q", "origin", "HEAD:refs/heads/"+l.Branch)
	f.forgeHolds(t, 7, "OPEN", l.Branch, head, "main", false)
	before := stateBytes(t, f.repo.Root(), f.runID)
	unchanged := func(t *testing.T) {
		t.Helper()
		if !bytes.Equal(stateBytes(t, f.repo.Root(), f.runID), before) {
			t.Fatal("the refused adoption changed the run's state")
		}
		if log := f.ghLog(t); strings.Contains(log, "isCrossRepository") {
			t.Fatalf("a refused adoption asks the forge nothing:\n%s", log)
		}
	}
	t.Run("a drive stopped on it", func(t *testing.T) {
		if err := recordDriveStop(f.runID); err != nil {
			t.Fatal(err)
		}
		p, err := driveStopPath(f.runID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Remove(p) }()
		_, err = Adopt(f.repo.Root(), f.runID, l.ID, 7, pastTheLease(t, f.repo, f.runID))
		if r := mustRefusal(t, err); !strings.Contains(r.Reason, "a drive stopped on") {
			t.Fatalf("the adoption is refused naming the stop: %+v", r)
		}
		unchanged(t)
	})
	t.Run("its implementer still out", func(t *testing.T) {
		_, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, Options{})
		if r := mustRefusal(t, err); !r.Contention {
			t.Fatalf("the adoption waits for the run's agents: %+v", r)
		}
		unchanged(t)
	})
}
