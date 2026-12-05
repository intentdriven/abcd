package loop

// checkoutff_lanes_test.go holds which lanes, read from the runs' state on
// disk, decline a drive's fast-forward of its checkout (ffRunsInProgress;
// dcn-2611282233438843).

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// TestTheLanesInProgressAreTheOnesThatRunSomething: a lane at each stage
// with a body names its run; a lane parked on its pull request, a run a newer
// run of its issue followed, and a lane handed back, held or discarded name
// none.
func TestTheLanesInProgressAreTheOnesThatRunSomething(t *testing.T) {
	const issue = "iss-2611290000000001"
	pushed := strings.Repeat("a", 40)
	type run struct {
		key  string
		lane Lane
	}
	issueLane := func(stage Stage) run { return run{key: issue, lane: Lane{ID: "lane-1", Stage: stage}} }
	cases := []struct {
		name  string
		runs  []run
		named bool
	}{
		{name: "worktree", runs: []run{issueLane(StageWorktree)}, named: true},
		{name: "brief", runs: []run{issueLane(StageBrief)}, named: true},
		{name: "implement", runs: []run{issueLane(StageImplement)}, named: true},
		{name: "validate", runs: []run{issueLane(StageValidate)}, named: true},
		{name: "land, not parked", runs: []run{issueLane(StageLand)}, named: true},
		{name: "parked on its pull request", runs: []run{{key: issue, lane: Lane{ID: "lane-1", Stage: StageLand, PR: 7,
			Landing: &Landing{Merge: "queue", Armed: true, Pushed: pushed}}}}},
		{name: "superseded", runs: []run{
			{key: issue, lane: Lane{ID: "lane-1", Stage: StageImplement, HandBack: &HandBack{Reason: "stuck"}}},
			issueLane(StageDone)}},
		{name: "handed back", runs: []run{issueLane(StageHandedBack)}},
		{name: "held", runs: []run{issueLane(StageHeld)}},
		{name: "discarded", runs: []run{issueLane(StageDiscarded)}},
		{name: "done", runs: []run{issueLane(StageDone)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo, _, _ := hookedOrigin(t)
			start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
			if err != nil {
				t.Fatal(err)
			}
			base, err := ReadState(repo.Root(), start.RunID)
			if err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			var ids []string
			for i, r := range tc.runs {
				st := base
				if i > 0 {
					st.RunID = "run-" + strings.Repeat("9", 15) + string(rune('0'+i))
					if err := fsutil.EnsureRealDirAll(repo.Root(), runRel(st.RunID), dirPerm); err != nil {
						t.Fatal(err)
					}
				}
				st.Key = r.key
				st.CreatedAt = base.CreatedAt.Add(time.Duration(i) * time.Minute)
				st.Lanes = []Lane{r.lane}
				st.Pending = nil
				if err := writeState(root, st); err != nil {
					t.Fatal(err)
				}
				ids = append(ids, st.RunID)
			}
			runs, err := ffRunsInProgress(repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, run := range runs {
				got = append(got, run.RunID)
			}
			if tc.named && !slices.Equal(got, ids[:1]) {
				t.Fatalf("the lane names its run %s: %q", ids[0], got)
			}
			if !tc.named && len(got) > 0 {
				t.Fatalf("no lane in progress is named: %q", got)
			}
		})
	}
}
