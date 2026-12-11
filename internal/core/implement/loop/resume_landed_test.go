package loop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// stepsLanded is a three-step spec's steps section, each step in landed marked
// landed by pull request #4<n>. Every step needs every step before it.
func stepsLanded(landed ...int) string {
	var b strings.Builder
	for n, title := range []string{"The parser", "The loop", "The page"} {
		fmt.Fprintf(&b, "%d. %s\n   - packages: internal/step%d\n", n+1, title, n+1)
		if slices.Contains(landed, n+1) {
			fmt.Fprintf(&b, "   - landed: #4%d\n", n+1)
		}
	}
	return b.String()
}

// handedOutLane stands up a three-step run whose first lane has handed its
// implementer out, as run-2612111300469736's lane-1 stood when its step was
// marked landed in the spec (iss-2612111527169883).
func handedOutLane(t *testing.T) (*gittest.Repo, string, Lane) {
	t.Helper()
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(stepsLanded()))
	repo.Write("AGENTS.md", agentsMarked)
	repo.Commit("conventions")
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

// markLanded rewrites the spec with the steps in landed marked landed, and
// commits it, as a merged pull request marking them does.
func markLanded(t *testing.T, repo *gittest.Repo, landed ...int) {
	t.Helper()
	repo.Write(specRel, specWithSteps(stepsLanded(landed...)))
	repo.Commit("mark steps landed")
}

// TestAResumedBuildDropsALaneWhoseStepHasSinceLanded: a build that resumes a run
// whose lane holds no work (no commit past its base, no receipt the run took, a
// clean worktree) on a step the spec now marks landed drops that lane, removing
// the worktree and branch the run made for it, and opens the next unlanded step
// whose needs are met, as a fresh build would. The implementer's own receipt
// naming no commit, which is how the real lane stood, is no work. A pending step
// the spec marks landed too is skipped, never opened.
func TestAResumedBuildDropsALaneWhoseStepHasSinceLanded(t *testing.T) {
	for _, tc := range []struct {
		name    string
		landed  []int
		next    int
		skipped []SkippedStep
		pending []int
	}{
		{"the next step opens", []int{1}, 2, nil, []int{3}},
		{"a landed pending step is skipped", []int{1, 2}, 3, []SkippedStep{{Step: 2, Landed: "#42"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, runID, l := handedOutLane(t)
			dir := filepath.Dir(absIn(repo.Root(), l.Awaits[0].Receipt))
			writeReceipt(t, dir, map[string]any{"schema_version": 1, "run_id": runID, "lane": l.ID, "branch": l.Branch,
				"commits": []string{}, "report": "report.md", "model": "claude-mythos-5"})
			markLanded(t, repo, tc.landed...)

			res, err := Start(repo.Root(), "itd-10", Options{})
			if err != nil {
				t.Fatalf("the build resumes the run: %v", err)
			}
			if !res.Resumed || res.Finished || res.RunID != runID {
				t.Fatalf("the build resumes the run, not finishing it: %+v", res)
			}
			want := []DroppedLane{{Lane: "lane-1", Step: 1, Landed: "#41", Removed: true}}
			if !slices.Equal(res.Dropped, want) {
				t.Fatalf("the result names the lane dropped, its step and its landed line:\n%+v\nwant\n%+v", res.Dropped, want)
			}
			if !slices.Equal(res.Skipped, tc.skipped) {
				t.Fatalf("the result names each pending step skipped: %+v, want %+v", res.Skipped, tc.skipped)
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
				return e.Lane == "lane-1" && e.Stage == StageResume && strings.Contains(e.Note, "landed: #41")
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
// landed is never dropped while it holds work: a commit past its base, an
// uncommitted change in its worktree, a receipt the run took, or a pull
// request. The run resumes as it stood.
func TestAResumedBuildKeepsALaneWithWork(t *testing.T) {
	for _, tc := range []struct {
		name string
		work func(t *testing.T, repo *gittest.Repo, runID string, l Lane)
	}{
		{"a commit", func(t *testing.T, repo *gittest.Repo, _ string, l Lane) { laneCommit(t, repo, l, "one.txt") }},
		{"an uncommitted change", func(t *testing.T, _ *gittest.Repo, _ string, l Lane) {
			if err := os.WriteFile(filepath.Join(l.Worktree, "draft.txt"), []byte("half\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"a receipt the run took", func(t *testing.T, repo *gittest.Repo, runID string, l Lane) {
			editState(t, repo.Root(), runID, func(doc map[string]any) {
				doc["lanes"].([]any)[0].(map[string]any)["receipt"] = l.Awaits[0].Receipt
			})
		}},
		{"a pull request", func(t *testing.T, repo *gittest.Repo, runID string, _ Lane) {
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
			if _, err := os.Stat(l.Worktree); err != nil {
				t.Fatalf("the kept lane keeps its worktree: %v", err)
			}
			st := stateOnDisk(t, repo.Root(), runID)
			if st.Lanes[0].Stage != StageImplement || len(st.Lanes) != 1 {
				t.Fatalf("the run stands as it was: %+v", st.Lanes)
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
