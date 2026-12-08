package cilimits

import (
	"errors"
	"testing"
	"time"
)

var day0 = time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)

// TestTheReadingCountsOnlyPassedQueueScheduledAndDispatchedRuns: a failed or
// cancelled run measures the limit and a pull-request run stands lanes down, so
// only a passed merge-queue, scheduled or dispatched run on the default branch
// inside the window counts (dcn-2612070904135095).
func TestTheReadingCountsOnlyPassedQueueScheduledAndDispatchedRuns(t *testing.T) {
	since := day0
	cases := []struct {
		name string
		run  Run
		want bool
	}{
		{"queue entry passed", Run{Event: "merge_group", HeadBranch: "gh-readonly-queue/main/pr-12-abc", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, true},
		{"schedule passed", Run{Event: "schedule", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, true},
		{"dispatch passed", Run{Event: "workflow_dispatch", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, true},
		{"failed", Run{Event: "schedule", HeadBranch: "main", Conclusion: "failure", CreatedAt: day0.Add(time.Hour)}, false},
		{"cancelled", Run{Event: "merge_group", HeadBranch: "gh-readonly-queue/main/pr-1-a", Conclusion: "cancelled", CreatedAt: day0.Add(time.Hour)}, false},
		{"timed out", Run{Event: "merge_group", HeadBranch: "gh-readonly-queue/main/pr-1-a", Conclusion: "timed_out", CreatedAt: day0.Add(time.Hour)}, false},
		{"pull request", Run{Event: "pull_request", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, false},
		{"push", Run{Event: "push", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, false},
		{"dispatch on a branch", Run{Event: "workflow_dispatch", HeadBranch: "topic", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, false},
		{"queue for another branch", Run{Event: "merge_group", HeadBranch: "gh-readonly-queue/release/pr-1-a", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, false},
		{"queue for a branch named after main", Run{Event: "merge_group", HeadBranch: "gh-readonly-queue/mainline/pr-1-a", Conclusion: "success", CreatedAt: day0.Add(time.Hour)}, false},
		{"before the window", Run{Event: "schedule", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(-time.Second)}, false},
	}
	for _, c := range cases {
		if got := isCounted(c.run, "main", since); got != c.want {
			t.Errorf("%s: Counted = %v; want %v", c.name, got, c.want)
		}
	}
}

// TestSamplesTakeEachPassedJobOfACountedRunAndRefuseAnUnreadRun: a counted
// run's passed jobs become samples, oldest first; a job that failed or carries
// no times is left out; a run whose jobs cannot be read fails the reading, so
// no trend is drawn from part of the record.
func TestSamplesTakeEachPassedJobOfACountedRunAndRefuseAnUnreadRun(t *testing.T) {
	runs := []Run{
		{ID: 2, Event: "schedule", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(48 * time.Hour), URL: "u2"},
		{ID: 1, Event: "schedule", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(24 * time.Hour), URL: "u1"},
		{ID: 3, Event: "pull_request", HeadBranch: "main", Conclusion: "success", CreatedAt: day0.Add(24 * time.Hour), URL: "u3"},
	}
	asked := map[int64]bool{}
	jobs := func(r Run) ([]Job, error) {
		asked[r.ID] = true
		start := r.CreatedAt.Add(time.Minute)
		return []Job{
			{Name: "suite", Conclusion: "success", Started: start, Completed: start.Add(time.Duration(r.ID) * 10 * time.Minute)},
			{Name: "lint", Conclusion: "skipped", Started: start, Completed: start.Add(time.Minute)},
			{Name: "never ran", Conclusion: "success"},
		}, nil
	}
	got, err := readSamples(runs, "main", day0, jobs)
	if err != nil {
		t.Fatal(err)
	}
	if asked[3] {
		t.Errorf("the jobs of a pull-request run were asked for")
	}
	if len(got) != 2 || got[0].RunURL != "u1" || got[0].Duration != 10*time.Minute || got[1].RunURL != "u2" || got[1].Duration != 20*time.Minute {
		t.Fatalf("Samples = %+v; want the suite job of u1 (10m) then u2 (20m)", got)
	}
	if _, err := readSamples(runs, "main", day0, func(Run) ([]Job, error) { return nil, errors.New("no answer") }); err == nil {
		t.Fatalf("a run whose jobs could not be read gave samples; want the reading refused")
	}
}
