package loop

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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

	res, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, Options{})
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
	if got.Stage != StageLand || len(got.Awaits) != 0 || got.Landing == nil || !got.Landing.Adopted || got.Landing.Pushed != head {
		t.Fatalf("the lane waits at its landing for the adopted pull request's merge, its implementer's slot freed: %+v", got)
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

	cases := []struct {
		name, state, head, base string
		cross                   bool
		want                    string
	}{
		{"the issue open at its head", "OPEN", unresolved, "main", false, f.issue},
		{"closed", "CLOSED", resolved, "main", false, "closed"},
		{"from another repository", "OPEN", resolved, "main", true, "another repository"},
		{"into another base", "OPEN", resolved, "release", false, "release"},
		{"not carrying the lane's head", "OPEN", orphan, "main", false, "does not carry"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f.forgeHolds(t, 7, c.state, l.Branch, c.head, c.base, c.cross)
			_, err := Adopt(f.repo.Root(), f.runID, l.ID, 7, Options{})
			if r := mustRefusal(t, err); r.Contention || !strings.Contains(r.Reason, c.want) {
				t.Fatalf("the adoption is refused naming %q: %+v", c.want, r)
			}
			if got := currentLane(t, f.repo, f.runID); got.PR != 0 || got.Landing != nil || got.Stage != StageImplement {
				t.Fatalf("a refused adoption leaves the lane as it was: %+v", got)
			}
		})
	}
	_, err := Adopt(f.repo.Root(), f.runID, "lane-9", 7, Options{})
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
