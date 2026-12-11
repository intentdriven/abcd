package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestTheBuildTextNamesEachLaneItDropped: a resumed build that dropped a lane
// whose step the spec now marks landed prints a line for it, naming the step,
// its landed line and what came of its worktree and branch (the worktree
// removed and the branch left is never said to have left both), and a line for each pending
// step it skipped (iss-2612111527169883). The JSON carries both lists.
func TestTheBuildTextNamesEachLaneItDropped(t *testing.T) {
	res := loop.StartResult{RunID: "run-1", State: "s.json", Resumed: true,
		Dropped: []loop.DroppedLane{
			{Lane: "lane-1", Step: 1, Landed: "#41", Removed: true},
			{Lane: "lane-2", Step: 2, Landed: "abc1234", Kept: "git could not delete it", Left: loop.LeftBranch},
			{Lane: "lane-3", Step: 3, Landed: "def5678", Kept: "it is checked out elsewhere", Left: loop.LeftBoth},
		},
		Skipped: []loop.SkippedStep{{Step: 4, Landed: "#44"}},
	}
	var b strings.Builder
	renderStartHead(&b, "itd-10", res)
	want := "build itd-10: resumed run run-1\n  state:   s.json\n" +
		"  dropped: lane-1, spec step 1 is marked landed (landed: #41) and the lane held no work; its worktree and branch were removed\n" +
		"  dropped: lane-2, spec step 2 is marked landed (landed: abc1234) and the lane held no work; its worktree is gone and its branch was left where it stands: git could not delete it\n" +
		"  dropped: lane-3, spec step 3 is marked landed (landed: def5678) and the lane held no work; its worktree and branch were left where they stand: it is checked out elsewhere\n" +
		"  skipped: spec step 4, marked landed (landed: #44)\n"
	if b.String() != want {
		t.Fatalf("the head:\n%q\nwant\n%q", b.String(), want)
	}
	out, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"dropped":[{"lane":"lane-1","step":1,"landed":"#41","removed":true}`, `"skipped":[{"step":4,"landed":"#44"}]`} {
		if !strings.Contains(string(out), s) {
			t.Fatalf("the JSON carries %s: %s", s, out)
		}
	}
}
