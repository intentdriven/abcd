package loop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/gittest"
)

// stepsLanded is a three-step spec's steps section, each step landed names
// marked landed by its value. Every step needs every step before it.
func stepsLanded(landed map[int]string) string {
	var b strings.Builder
	for n, title := range []string{"The parser", "The loop", "The page"} {
		fmt.Fprintf(&b, "%d. %s\n   - packages: internal/step%d\n", n+1, title, n+1)
		if v, ok := landed[n+1]; ok {
			fmt.Fprintf(&b, "   - landed: %s\n", v)
		}
	}
	return b.String()
}

// steppedFootprint is the three-step spec with a footprint, so a run on a
// checkout with an origin can reserve its intent.
func steppedFootprint(landed map[int]string) string {
	return specWithSteps(stepsLanded(landed)) +
		"\n## Footprint\n\n- packages: internal/step1, internal/step2, internal/step3\n- tests: the steps\n"
}

// handedOutLane stands up a three-step run whose first lane has handed its
// implementer out, as run-2612111300469736's lane-1 stood when its step was
// marked landed in the spec (iss-2612111527169883).
func handedOutLane(t *testing.T) (*gittest.Repo, string, Lane) {
	t.Helper()
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(stepsLanded(nil)))
	return handOut(t, repo)
}

// handOut commits the conventions file in repo and drives a new run of
// itd-10 to its first lane's implementer.
func handOut(t *testing.T, repo *gittest.Repo) (*gittest.Repo, string, Lane) {
	t.Helper()
	repo.Write("AGENTS.md", agentsMarked)
	repo.Commit("conventions")
	if hasOrigin(repo) {
		repo.Git("push", "-q", "origin", "main")
	}
	start, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	stepTo(t, repo, start.RunID, DefaultStages(), StageImplement)
	res, err := advance(repo.Root(), start.RunID, DefaultStages(), Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleImplementer {
		t.Fatalf("the implement stage hands out an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, start.RunID)
	if l.ID != "lane-1" || l.SpecStep != 1 || l.Worktree == "" || l.Branch == "" {
		t.Fatalf("premise: lane-1 builds step 1 in its own worktree: %+v", l)
	}
	return repo, start.RunID, l
}

// hasOrigin reports whether repo has a remote named origin.
func hasOrigin(repo *gittest.Repo) bool {
	return slices.Contains(strings.Fields(repo.Git("remote")), Remote)
}

// markLanded marks the steps in steps landed by the commit the default branch
// stands at, as a merged pull request marks them, commits the spec, and puts
// that on origin's default branch as last fetched: pushed and fetched where
// the checkout has an origin, its remote-tracking ref set where it has none.
// It returns the landed value.
func markLanded(t *testing.T, repo *gittest.Repo, steps ...int) string {
	t.Helper()
	value := repo.Git("rev-parse", "--short=9", "HEAD")
	markLandedAs(t, repo, value, steps...)
	if hasOrigin(repo) {
		repo.Git("push", "-q", "origin", "main")
		repo.Git("fetch", "-q", "origin")
	} else {
		repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	}
	return value
}

// markLandedAs commits the spec with the steps in steps marked landed by
// value, and puts nothing on origin.
func markLandedAs(t *testing.T, repo *gittest.Repo, value string, steps ...int) {
	t.Helper()
	landed := map[int]string{}
	for _, n := range steps {
		landed[n] = value
	}
	body := specWithSteps(stepsLanded(landed))
	if hasOrigin(repo) {
		body = steppedFootprint(landed)
	}
	repo.Write(specRel, body)
	repo.Commit("mark steps landed")
}

// diagnosed fails the test unless a line of diags holds every part.
func diagnosed(t *testing.T, diags []string, parts ...string) {
	t.Helper()
	if !slices.ContainsFunc(diags, func(d string) bool {
		for _, p := range parts {
			if !strings.Contains(d, p) {
				return false
			}
		}
		return true
	}) {
		t.Fatalf("a line says %q: %q", parts, diags)
	}
}

// TestAResumedBuildDropsALaneWhoseStepHasSinceLanded: a build that resumes a run
// whose lane holds no work (no commit past its base, no receipt the run took, a
// clean worktree) on a step the spec now marks landed by a commit on origin's
// default branch drops that lane, removing the worktree and branch the run made
// for it, and opens the next unlanded step whose needs are met, as a fresh
// build would. The implementer's own receipt naming no commit, which is how
// the real lane stood, is no work. A pending step the spec marks landed too is
// skipped, never opened.
func TestAResumedBuildDropsALaneWhoseStepHasSinceLanded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		landed  []int
		next    int
		skipped []int
		pending []int
	}{
		{"the next step opens", []int{1}, 2, nil, []int{3}},
		{"a landed pending step is skipped", []int{1, 2}, 3, []int{2}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, runID, l := handedOutLane(t)
			dir := filepath.Dir(absIn(repo.Root(), l.Awaits[0].Receipt))
			writeReceipt(t, dir, map[string]any{"schema_version": 1, "run_id": runID, "lane": l.ID, "branch": l.Branch,
				"commits": []string{}, "report": "report.md", "model": "claude-mythos-5"})
			value := markLanded(t, repo, tc.landed...)

			res, err := Start(repo.Root(), "itd-10", Options{})
			if err != nil {
				t.Fatalf("the build resumes the run: %v", err)
			}
			if !res.Resumed || res.Finished || res.RunID != runID {
				t.Fatalf("the build resumes the run, not finishing it: %+v", res)
			}
			want := []DroppedLane{{Lane: "lane-1", Step: 1, Landed: value, Removed: true}}
			if !slices.Equal(res.Dropped, want) {
				t.Fatalf("the result names the lane dropped, its step and its landed line:\n%+v\nwant\n%+v", res.Dropped, want)
			}
			var skipped []SkippedStep
			for _, n := range tc.skipped {
				skipped = append(skipped, SkippedStep{Step: n, Landed: value})
			}
			if !slices.Equal(res.Skipped, skipped) {
				t.Fatalf("the result names each pending step skipped: %+v, want %+v", res.Skipped, skipped)
			}
			if res.Lane.ID != "lane-2" || res.Lane.SpecStep != tc.next {
				t.Fatalf("the build opens a lane for step %d: %+v", tc.next, res.Lane)
			}
			if _, err := os.Stat(l.Worktree); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the dropped lane's worktree, which the run made and is clean, is removed: %v", err)
			}
			if out := repo.Git("branch", "--list", l.Branch); strings.TrimSpace(out) != "" {
				t.Fatalf("the dropped lane's branch is deleted: %q", out)
			}
			st := stateOnDisk(t, repo.Root(), runID)
			if old := st.Lanes[0]; old.Stage != StageDone || len(old.Awaits) != 0 {
				t.Fatalf("the dropped lane is done and awaits nothing: %+v", old)
			}
			var pending []int
			for _, p := range st.Pending {
				pending = append(pending, p.Number)
			}
			if !slices.Equal(pending, tc.pending) {
				t.Fatalf("the pending steps are the unlanded ones not open: %v, want %v", pending, tc.pending)
			}
			if !slices.ContainsFunc(st.Record, func(e Entry) bool {
				return e.Lane == "lane-1" && e.Stage == StageResume && strings.Contains(e.Note, "landed: "+value)
			}) {
				t.Fatalf("the run's record says the build dropped the lane: %+v", st.Record)
			}
			next := stepTo(t, repo, runID, DefaultStages(), StageImplement)
			if next.ID != "lane-2" || next.SpecStep != tc.next || next.Branch == l.Branch {
				t.Fatalf("the run goes on in the new lane: %+v", next)
			}
		})
	}
}

// TestAResumedBuildKeepsALaneWithWork: a lane on a step the spec now marks
// landed is never dropped while it holds work: a commit past its base (its
// worktree standing or gone), an uncommitted change or an ignored file in its
// worktree, a receipt the run took, an implementer's receipt standing that
// names a commit or cannot be read, or a pull request. The run resumes as it
// stood, and a line names the work.
func TestAResumedBuildKeepsALaneWithWork(t *testing.T) {
	for _, tc := range []struct {
		name string
		why  string
		gone bool
		work func(t *testing.T, repo *gittest.Repo, runID string, l Lane)
	}{
		{"a commit", "past its base", false, func(t *testing.T, repo *gittest.Repo, _ string, l Lane) { laneCommit(t, repo, l, "one.txt") }},
		{"a commit, its worktree gone", "past its base", true, func(t *testing.T, repo *gittest.Repo, _ string, l Lane) {
			laneCommit(t, repo, l, "one.txt")
			repo.Git("worktree", "remove", l.Worktree)
		}},
		{"an uncommitted change", "uncommitted or untracked", false, func(t *testing.T, _ *gittest.Repo, _ string, l Lane) {
			if err := os.WriteFile(filepath.Join(l.Worktree, "draft.txt"), []byte("half\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"an ignored file", "ignored file(s)", false, func(t *testing.T, repo *gittest.Repo, _ string, l Lane) {
			exclude := filepath.Join(repo.Root(), ".git", "info", "exclude")
			if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(exclude, []byte("*.cache\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(l.Worktree, "build.cache"), []byte("built\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"a receipt the run took", "a receipt the run took", false, func(t *testing.T, repo *gittest.Repo, runID string, l Lane) {
			editState(t, repo.Root(), runID, func(doc map[string]any) {
				doc["lanes"].([]any)[0].(map[string]any)["receipt"] = l.Awaits[0].Receipt
			})
		}},
		{"a standing receipt naming a commit", "names 1 commit(s)", false, func(t *testing.T, repo *gittest.Repo, runID string, l Lane) {
			writeReceipt(t, filepath.Dir(absIn(repo.Root(), l.Awaits[0].Receipt)), map[string]any{"schema_version": 1, "run_id": runID,
				"lane": l.ID, "branch": l.Branch, "commits": []string{l.BaseSHA}, "report": "report.md"})
		}},
		{"an unreadable standing receipt", "cannot be read", false, func(t *testing.T, repo *gittest.Repo, _ string, l Lane) {
			writeReceipt(t, filepath.Dir(absIn(repo.Root(), l.Awaits[0].Receipt)), "{not a receipt")
		}},
		{"a pull request", "a pull request", false, func(t *testing.T, repo *gittest.Repo, runID string, _ Lane) {
			editState(t, repo.Root(), runID, func(doc map[string]any) {
				doc["lanes"].([]any)[0].(map[string]any)["pr"] = 7
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, runID, l := handedOutLane(t)
			tc.work(t, repo, runID, l)
			markLanded(t, repo, 1)

			res, err := Start(repo.Root(), "itd-10", Options{})
			if err != nil {
				t.Fatalf("the build resumes the run: %v", err)
			}
			if len(res.Dropped) != 0 || res.Finished || res.Lane.ID != "lane-1" {
				t.Fatalf("a lane with work is kept: dropped %+v, finished %v, lane %+v", res.Dropped, res.Finished, res.Lane)
			}
			diagnosed(t, res.Diagnostics, "lane-1's spec step 1 is marked landed", "the lane is kept", tc.why)
			if _, err := os.Stat(l.Worktree); !tc.gone && err != nil {
				t.Fatalf("the kept lane keeps its worktree: %v", err)
			}
			if out := repo.Git("branch", "--list", l.Branch); out == "" {
				t.Fatalf("the kept lane keeps its branch %s", l.Branch)
			}
			st := stateOnDisk(t, repo.Root(), runID)
			if st.Lanes[0].Stage != StageImplement || len(st.Lanes) != 1 {
				t.Fatalf("the run stands as it was: %+v", st.Lanes)
			}
		})
	}
}

// TestALaneHoldsWhatTheRunRecordsAsWork: each thing the run records of a lane
// on a landed step that is work keeps the lane: a stage past implement, a
// receipt the run took, a review, a pull request, a hand-back, a hold, a sync,
// a pick commit, a resolution, an auto-plan, a role awaited other than its
// implementer, and an implementer's receipt standing that names a commit or
// cannot be read. A lane holding none of them, its implementer's receipt
// absent or naming no commit, holds no work.
func TestALaneHoldsWhatTheRunRecordsAsWork(t *testing.T) {
	dir := t.TempDir()
	for rel, body := range map[string]string{
		"commits/receipt.json": `{"commits":["0123456789abcdef0123456789abcdef01234567"]}`,
		"none/receipt.json":    `{"commits":[]}`,
		"broken/receipt.json":  `{"commits":`,
	} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	implementer := func(rel string) []Await { return []Await{{Role: RoleImplementer, Receipt: rel}} }
	for _, tc := range []struct {
		name string
		edit func(l *Lane)
		why  string
	}{
		{"nothing", func(*Lane) {}, ""},
		{"its implementer's receipt absent", func(l *Lane) { l.Awaits = implementer("absent/receipt.json") }, ""},
		{"its implementer's receipt naming no commit", func(l *Lane) { l.Awaits = implementer("none/receipt.json") }, ""},
		{"a stage past implement", func(l *Lane) { l.Stage = StageValidate }, "it is at its validate stage"},
		{"a receipt the run took", func(l *Lane) { l.Receipt = "r/receipt.json" }, "a receipt the run took"},
		{"a review", func(l *Lane) { l.Validation = []ValidationRound{{}} }, "it holds a review"},
		{"a pull request", func(l *Lane) { l.PR = 7 }, "a pull request or a landing"},
		{"a hand-back", func(l *Lane) { l.HandBack = &HandBack{At: time.Now()} }, "handed back or is held"},
		{"a hold", func(l *Lane) { l.Hold = &Hold{Since: time.Now(), Cause: "a person held it"} }, "handed back or is held"},
		{"a sync", func(l *Lane) { l.Syncs = []Sync{{}} }, "a sync of the default branch"},
		{"a pick commit", func(l *Lane) { l.PickSHA = "0123456789abcdef0123456789abcdef01234567" }, "pick entry"},
		{"a resolution", func(l *Lane) { l.Resolves = []Resolution{{Issue: "iss-1"}} }, "records a resolution"},
		{"an auto-plan", func(l *Lane) { l.AutoPlan = &AutoPlan{} }, "an auto-plan's lane"},
		{"a reviewer awaited", func(l *Lane) { l.Awaits = []Await{{Role: RoleAuditor, Receipt: "a/receipt.json"}} }, "it awaits its " + RoleAuditor},
		{"its implementer's receipt naming a commit", func(l *Lane) { l.Awaits = implementer("commits/receipt.json") }, "names 1 commit(s)"},
		{"its implementer's receipt unreadable", func(l *Lane) { l.Awaits = implementer("broken/receipt.json") }, "stands and cannot be read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := Lane{ID: "lane-1", SpecStep: 1, Stage: StageImplement}
			tc.edit(&l)
			why, err := laneHeldWork(context.Background(), dir, root, l)
			if err != nil {
				t.Fatal(err)
			}
			if tc.why == "" && why != "" || tc.why != "" && !strings.Contains(why, tc.why) {
				t.Fatalf("the lane's work reads %q, want %q", why, tc.why)
			}
		})
	}
}

// TestADroppedLaneLeavesWhatTheRunDidNotMake: a lane on a landed step that
// holds no work is dropped, but its retiring removes only what the run made
// for it as it made it: a branch the run does not name for the lane (outside
// the loop's namespace, or under it with another run's or lane's name, its
// worktree gone) and a branch checked out in another worktree are left where
// they stand, and the result and the run's record say what was left and why,
// never that the worktree was left when it is gone.
func TestADroppedLaneLeavesWhatTheRunDidNotMake(t *testing.T) {
	for _, tc := range []struct {
		name   string
		branch string
		gone   bool
		left   string
		kept   string
		setup  func(t *testing.T, repo *gittest.Repo, l Lane)
	}{
		{"a branch outside the loop's namespace", "feature/mine", false, LeftBoth, "is not the one the run names for the lane", nil},
		{"another lane's branch, its worktree gone", BranchPrefix + "run-2601010000000000-lane-9", true, LeftBranch, "is not the one the run names for the lane", nil},
		{"its branch checked out in another worktree", "", true, LeftBranch, "", func(t *testing.T, repo *gittest.Repo, l Lane) {
			repo.Git("worktree", "add", "-q", filepath.Join(t.TempDir(), "elsewhere"), l.Branch)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, runID, l := handedOutLane(t)
			if tc.gone {
				repo.Git("worktree", "remove", l.Worktree)
			}
			branch := l.Branch
			if tc.branch != "" {
				branch = tc.branch
				repo.Git("branch", branch, l.BaseSHA)
				editState(t, repo.Root(), runID, func(doc map[string]any) {
					doc["lanes"].([]any)[0].(map[string]any)["branch"] = branch
				})
			}
			if tc.setup != nil {
				tc.setup(t, repo, l)
			}
			value := markLanded(t, repo, 1)

			res, err := Start(repo.Root(), "itd-10", Options{})
			if err != nil {
				t.Fatalf("the build resumes the run: %v", err)
			}
			if len(res.Dropped) != 1 {
				t.Fatalf("the lane, holding no work, is dropped: %+v %q", res.Dropped, res.Diagnostics)
			}
			d := res.Dropped[0]
			if d.Removed || d.Kept == "" || !strings.Contains(d.Kept, tc.kept) || d.Left != tc.left {
				t.Fatalf("the drop leaves what the run did not make, saying why and what is left (%s): %+v", tc.left, d)
			}
			if out := repo.Git("branch", "--list", branch); out == "" {
				t.Fatalf("the branch %s is left where it stands", branch)
			}
			if _, err := os.Stat(l.Worktree); !tc.gone && err != nil {
				t.Fatalf("the worktree is left where it stands: %v", err)
			}
			st := stateOnDisk(t, repo.Root(), runID)
			clause := LeftClause(tc.left)
			if !slices.ContainsFunc(st.Record, func(e Entry) bool {
				return e.Lane == "lane-1" && strings.Contains(e.Note, "landed: "+value) && strings.Contains(e.Note, clause)
			}) {
				t.Fatalf("the run's record says %q: %+v", clause, st.Record)
			}
			if tc.gone && strings.Contains(clause, "worktree and branch were left") {
				t.Fatalf("a gone worktree is never said to be left: %q", clause)
			}
		})
	}
}

// TestAResumedBuildKeepsAStepItCannotVerifyLanded: a `- landed:` line counts
// only when every commit it names is on origin's default branch as last
// fetched. A line naming a pull request, a commit off that branch, or any
// commit in a checkout with no fetched default branch keeps the lane and the
// pending steps as the run holds them, finishes nothing, releases nothing,
// and a line names the step and why.
func TestAResumedBuildKeepsAStepItCannotVerifyLanded(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value func(t *testing.T, repo *gittest.Repo) string
		why   string
	}{
		{"a pull request", func(*testing.T, *gittest.Repo) string { return "#41" }, "not a commit id the build can check"},
		{"a commit off the default branch", func(t *testing.T, repo *gittest.Repo) string {
			repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
			side := repo.Git("commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "a side commit")
			return side[:9]
		}, "is not on origin/main as last fetched"},
		{"no fetched default branch", func(t *testing.T, repo *gittest.Repo) string {
			return repo.Git("rev-parse", "--short=9", "HEAD")
		}, "no fetched default branch of origin"},
		{"a name git would read as a revision", func(*testing.T, *gittest.Repo) string { return "HEAD" }, "not a commit id the build can check"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, runID, l := handedOutLane(t)
			value := tc.value(t, repo)
			markLandedAs(t, repo, value, 1, 2, 3)

			res, err := Start(repo.Root(), "itd-10", Options{})
			if err != nil {
				t.Fatalf("the build resumes the run: %v", err)
			}
			if len(res.Dropped) != 0 || len(res.Skipped) != 0 || res.Finished || res.Lane.ID != "lane-1" {
				t.Fatalf("an unverified landed line drops, skips and finishes nothing: dropped %+v, skipped %+v, finished %v, lane %+v",
					res.Dropped, res.Skipped, res.Finished, res.Lane)
			}
			for _, n := range []string{"1", "2", "3"} {
				diagnosed(t, res.Diagnostics, "spec step "+n+" of spc-1 is marked landed (landed: "+value+")", "does not take it as landed", tc.why)
			}
			if _, err := os.Stat(l.Worktree); err != nil {
				t.Fatalf("the lane keeps its worktree: %v", err)
			}
			st := stateOnDisk(t, repo.Root(), runID)
			var pending []int
			for _, p := range st.Pending {
				pending = append(pending, p.Number)
			}
			if st.Lanes[0].Stage != StageImplement || len(st.Lanes) != 1 || !slices.Equal(pending, []int{2, 3}) || st.Complete() {
				t.Fatalf("the run stands as it was: %+v %v", st.Lanes, pending)
			}
		})
	}
}

// TestAResumedBuildWithEveryStepLandedSaysSo: once the spec marks every step
// landed, a resumed run whose lane held no work drops it, skips the pending
// steps, and finishes, saying no step is left to build rather than opening
// nothing silently.
func TestAResumedBuildWithEveryStepLandedSaysSo(t *testing.T) {
	repo, runID, l := handedOutLane(t)
	markLanded(t, repo, 1, 2, 3)

	res, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatalf("the build resumes the run: %v", err)
	}
	if !res.Resumed || !res.Finished {
		t.Fatalf("the run is finished: %+v", res)
	}
	if len(res.Dropped) != 1 || res.Dropped[0].Lane != l.ID || len(res.Skipped) != 2 {
		t.Fatalf("the result names the lane dropped and the steps skipped: %+v %+v", res.Dropped, res.Skipped)
	}
	if !strings.Contains(res.Next, "every step of spc-1 is marked landed") || !strings.Contains(res.Next, "nothing more was started") {
		t.Fatalf("the next move says no step is left to build: %q", res.Next)
	}
	if st := stateOnDisk(t, repo.Root(), runID); !st.Complete() {
		t.Fatalf("the run is complete: %+v %+v", st.Lanes, st.Pending)
	}
}

// TestAFinishedDropReleasesOnlyTheReservationThisCopyHolds: a resumed run the
// drop finishes releases its reservation on origin while this copy holds it,
// and leaves one this person's other copy took over since as it stands,
// naming its holder.
func TestAFinishedDropReleasesOnlyTheReservationThisCopyHolds(t *testing.T) {
	for _, tc := range []struct {
		name     string
		takeOver bool
	}{
		{"held by this copy", false},
		{"taken over by another copy", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := loopRepo(t, readyIntent("", settledQuestions), steppedFootprint(nil))
			bare := onOrigin(t, repo)
			_, runID, _ := handOut(t, repo)
			if tip := originReservation(t, bare, reservedRef); tip.commit == "" || tip.released {
				t.Fatalf("premise: the run reserved itd-10: %+v", tip)
			}
			markLanded(t, repo, 1, 2, 3)

			var res StartResult
			var err error
			if tc.takeOver {
				p2 := otherCopy(t, bare, patEmail)
				if _, err := claim.Reserve(p2, claim.Request{Record: "itd-10", Footprint: []string{"internal/step1"}, TakeOver: true}, claim.Options{}); err != nil {
					t.Fatal(err)
				}
				// A resume would back off the other copy's reservation at the
				// peers check, so the drop is asked directly, as it runs once
				// the reservation was renewed and the other copy took it since.
				res, err = dropLandedOnResume(repo.Root(), StartResult{RunID: runID, Resumed: true}, Options{})
			} else {
				res, err = Start(repo.Root(), "itd-10", Options{})
			}
			if err != nil || !res.Finished {
				t.Fatalf("the drop finishes the run: %+v %v", res, err)
			}
			tip := originReservation(t, bare, reservedRef)
			if tc.takeOver {
				if tip.released || !strings.Contains(res.Reservation, "left the reservation on itd-10 as it stands") {
					t.Fatalf("another copy's reservation is left as it stands: %+v %q", tip, res.Reservation)
				}
				return
			}
			if !tip.released || tip.holder != heldBy(t, patEmail) || !strings.Contains(res.Reservation, "released the reservation on itd-10") {
				t.Fatalf("this copy's reservation is released: %+v %q", tip, res.Reservation)
			}
		})
	}
}
