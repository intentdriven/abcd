package github

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// passedEntry is one listed run with its head branch, event and conclusion.
func passedEntry(id, event, branch, conclusion string) string {
	return `{"id":` + id + `,"head_branch":"` + branch + `","event":"` + event + `","status":"completed","conclusion":"` + conclusion + `",` +
		`"html_url":"https://github.com/example-org/example-app/actions/runs/` + id + `","created_at":"2026-12-01T09:48:00Z","updated_at":"2026-12-01T11:00:00Z"}`
}

// TestPassedRunsAsksEachCountedEventAndKeepsOnlyPassedRunsForTheBranch: the
// merge queue's, the schedule's and a dispatch's passed runs since the window's
// first day are asked for in turn, the queue's with no branch filter since its
// runs are on the queue's own branches; a run the filters let through that did
// not pass, or that the queue made for another branch, is left out
// (dcn-2612070904135095).
func TestPassedRunsAsksEachCountedEventAndKeepsOnlyPassedRunsForTheBranch(t *testing.T) {
	logPath := fakeByPath(t, []string{"event=merge_group", "event=schedule"}, map[string]string{
		"event=merge_group": `{"total_count":3,"workflow_runs":[` + passedEntry("11", "merge_group", "gh-readonly-queue/main/pr-7-abc", "success") + `,` +
			passedEntry("12", "merge_group", "gh-readonly-queue/release/pr-8-abc", "success") + `,` +
			passedEntry("13", "merge_group", "gh-readonly-queue/main/pr-9-abc", "failure") + `]}`,
		"event=schedule": `{"total_count":1,"workflow_runs":[` + passedEntry("21", "schedule", "main", "success") + `]}`,
	})
	since := time.Date(2026, 11, 8, 14, 0, 0, 0, time.UTC)
	got, _, err := PassedRuns(context.Background(), originAt(t, "https://github.com/example-org/example-app.git"), "ci.yml", "main", since)
	if err != nil {
		t.Fatalf("PassedRuns: %v", err)
	}
	if len(got) != 2 || got[0].ID != 11 || got[0].HeadBranch != "gh-readonly-queue/main/pr-7-abc" || got[1].ID != 21 || got[1].Event != "schedule" {
		t.Fatalf("PassedRuns = %+v; want the queue's run 11 for main and the scheduled run 21", got)
	}
	argv, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"event=merge_group", "event=schedule", "event=workflow_dispatch", "status=success", "created=%3E%3D2026-11-08"} {
		if !strings.Contains(string(argv), want) {
			t.Errorf("gh was asked:\n%s\nwant it to carry %q", argv, want)
		}
	}
	for _, line := range strings.Split(string(argv), "\n") {
		if strings.Contains(line, "event=merge_group") && strings.Contains(line, "branch=") {
			t.Errorf("the queue's question names a branch, which hides every queue run: %s", line)
		}
	}
}

// TestPassedRunsRefusesARunItCannotVouchFor: a listed run with no URL in the
// shape a run's page has, or no time it was created, fails the reading.
func TestPassedRunsRefusesARunItCannotVouchFor(t *testing.T) {
	root := originAt(t, "https://github.com/example-org/example-app.git")
	good := passedEntry("21", "schedule", "main", "success")
	for name, body := range map[string]string{
		"a foreign URL":   strings.Replace(good, "https://github.com/", "https://evil.example/", 1),
		"no created time": strings.Replace(good, `"created_at":"2026-12-01T09:48:00Z"`, `"created_at":"yesterday"`, 1),
		"not a list":      `{"message":"nothing"}`,
	} {
		fakeByPath(t, []string{"event=schedule"}, map[string]string{"event=schedule": `{"total_count":1,"workflow_runs":[` + body + `]}`})
		if body == `{"message":"nothing"}` {
			fakeByPath(t, []string{"event=schedule"}, map[string]string{"event=schedule": body})
		}
		if got, _, err := PassedRuns(context.Background(), root, "ci.yml", "main", time.Now()); err == nil {
			t.Errorf("%s: PassedRuns = %+v; want an error", name, got)
		}
	}
}

// TestRunJobsReadsEachJobsNameAndTimes: a job's name and when it started and
// ended are read, which its duration comes from; a time that is not one reads
// as the zero time.
func TestRunJobsReadsEachJobsNameAndTimes(t *testing.T) {
	timed := strings.Replace(jobEntry("success", "ubuntu-latest", true), `"status":"completed"`,
		`"started_at":"2026-12-01T10:00:00Z","completed_at":"2026-12-01T11:00:30Z","status":"completed"`, 1)
	untimed := strings.Replace(jobEntry("skipped", "ubuntu-latest", false), `"status":"completed"`, `"started_at":"soon","status":"completed"`, 1)
	fakeByPath(t, []string{"/jobs"}, map[string]string{"/jobs": `{"total_count":2,"jobs":[` + timed + `,` + untimed + `]}`})
	got, err := RunJobs(context.Background(), originAt(t, "https://github.com/example-org/example-app.git"), 41809971949)
	if err != nil {
		t.Fatalf("RunJobs: %v", err)
	}
	if len(got) != 2 || got[0].Name != "macos-suite (1) / shard" || got[0].Completed.Sub(got[0].Started) != time.Hour+30*time.Second {
		t.Fatalf("RunJobs = %+v; want the job's name and an hour and thirty seconds between its times", got)
	}
	if !got[1].Started.IsZero() || !got[1].Completed.IsZero() {
		t.Errorf("a job with no times read as %v to %v; want the zero time", got[1].Started, got[1].Completed)
	}
	long := strings.Replace(timed, `"name":"macos-suite (1) / shard"`, `"name":"`+strings.Repeat("x", 300)+`"`, 1)
	fakeByPath(t, []string{"/jobs"}, map[string]string{"/jobs": `{"total_count":1,"jobs":[` + long + `]}`})
	if _, err := RunJobs(context.Background(), originAt(t, "https://github.com/example-org/example-app.git"), 41809971949); err == nil {
		t.Errorf("a job named past %d bytes was read; want an error", maxJobName)
	}
}

// queuePage is a page of n passed queue runs for main, numbered from first.
func queuePage(first, n int) string {
	var entries []string
	for i := range n {
		entries = append(entries, passedEntry(strconv.Itoa(first+i), "merge_group", "gh-readonly-queue/main/pr-1-abc", "success"))
	}
	return `{"total_count":999,"workflow_runs":[` + strings.Join(entries, ",") + `]}`
}

// queueQuery is the queue question's path up to its page, as a shell pattern
// for the stand-in gh: each ? stands for the & between parameters.
const queueQuery = "event=merge_group?exclude_pull_requests=true?page="

// TestPassedRunsReadsEveryPageOfTheWindow: a busy queue fills more than one
// page; the pages are read until one comes back short, so the window is read
// whole and not cut to its newest days.
func TestPassedRunsReadsEveryPageOfTheWindow(t *testing.T) {
	logPath := fakeByPath(t, []string{queueQuery + "1?", queueQuery + "2?"}, map[string]string{
		queueQuery + "1?": queuePage(1000, passedRunsPage), queueQuery + "2?": queuePage(2000, 30)})
	got, truncated, err := PassedRuns(context.Background(), originAt(t, "https://github.com/example-org/example-app.git"), "ci.yml", "main", time.Now())
	if err != nil {
		t.Fatalf("PassedRuns: %v", err)
	}
	if len(got) != passedRunsPage+30 || truncated {
		t.Fatalf("PassedRuns read %d runs, truncated %v; want %d and not truncated", len(got), truncated, passedRunsPage+30)
	}
	argv, _ := os.ReadFile(logPath)
	if strings.Contains(string(argv), "&page=3&") {
		t.Errorf("a third page was asked for after a short second one:\n%s", argv)
	}
}

// TestPassedRunsSaysWhenThePageCapCutTheWindow: past the page cap the
// reading stops and says the record was truncated.
func TestPassedRunsSaysWhenThePageCapCutTheWindow(t *testing.T) {
	old := passedPagesCap
	passedPagesCap = 1
	t.Cleanup(func() { passedPagesCap = old })
	fakeByPath(t, []string{queueQuery + "1?"}, map[string]string{queueQuery + "1?": queuePage(1000, passedRunsPage)})
	got, truncated, err := PassedRuns(context.Background(), originAt(t, "https://github.com/example-org/example-app.git"), "ci.yml", "main", time.Now())
	if err != nil || !truncated || len(got) != passedRunsPage {
		t.Fatalf("PassedRuns at the cap = %d runs, truncated %v, %v; want %d and truncated", len(got), truncated, err, passedRunsPage)
	}
}
