package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// passedRunsPage is how many passed runs one page of an event's question
// reads back. A page of 30 runs is about 300 KiB (scheduledRunsPage), so 50
// keeps a page well inside MaxOutputBytes.
const passedRunsPage = 50

// passedEvents are the events whose passed runs measure a suite's durations:
// the merge queue's, the schedule's and a person's dispatch on the default
// branch (dcn-2612070904135095). A pull-request run stands lanes down, so its
// durations do not compare.
var passedEvents = []string{"merge_group", "schedule", "workflow_dispatch"}

// PassedRuns asks the forge for the passed runs of the workflow whose file is
// named workflow, created on or after since's date, that the merge queue made
// for branch or a schedule or a person's dispatch started on it, in the
// repository origin names at cwd (GET
// /repos/{owner}/{repo}/actions/workflows/{file}/runs, for each event page by
// page, passedRunsPage a page, up to passedPagesCap pages). It answers
// truncated when an event's last page within the cap came back full, so older
// runs in the window may be left unread. Each run carries its head branch, so
// the caller holds a queue run to the branch it tested for. An answer holding a run that does not
// read as one is an error; one that reads as a run but not as a passed run of
// the event on the branch is left out. The read of origin's URL and gh are both
// ended when ctx does.
func PassedRuns(ctx context.Context, cwd, workflow, branch string, since time.Time) ([]ScheduledRun, bool, error) {
	if !PlainName(workflow) {
		return nil, false, fmt.Errorf("the workflow name is not a plain file name, so it will not be used to build an API path")
	}
	origin, err := originURL(ctx, cwd)
	if err != nil {
		return nil, false, err
	}
	owner, name, err := ParseRemote(origin)
	if err != nil {
		return nil, false, err
	}
	var runs []ScheduledRun
	truncated := false
	for _, event := range passedEvents {
		q := url.Values{"event": {event}, "status": {"success"}, "per_page": {strconv.Itoa(passedRunsPage)},
			"created": {">=" + since.UTC().Format("2006-01-02")}, "exclude_pull_requests": {"true"}}
		if event != "merge_group" {
			q.Set("branch", branch)
		}
		// The pages are read until one comes back short, so a busy queue's
		// window is read whole rather than cut to its newest days; past the cap
		// the reading stops and says it was truncated.
		for page := 1; page <= passedPagesCap; page++ {
			q.Set("page", strconv.Itoa(page))
			out, err := apiContext(ctx, cwd, nil, "repos/"+owner+"/"+name+"/actions/workflows/"+workflow+"/runs?"+q.Encode())
			if err != nil {
				return nil, false, err
			}
			got, listed, err := passedPage(out, event, branch)
			if err != nil {
				return nil, false, err
			}
			runs = append(runs, got...)
			if listed < passedRunsPage {
				break
			}
			if page == passedPagesCap {
				truncated = true
			}
		}
	}
	return runs, truncated, nil
}

// passedPage reads one event's answer, keeping only the runs of the event asked
// for that passed on the branch: the merge queue's runs on the queue's branches
// for branch, the others on branch itself. A run that does not read as a run
// is an error.
func passedPage(out []byte, event, branch string) (runs []ScheduledRun, listed int, err error) {
	var page struct {
		Runs *[]struct {
			ID         int64  `json:"id"`
			Event      string `json:"event"`
			HeadBranch string `json:"head_branch"`
			HeadSHA    string `json:"head_sha"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			URL        string `json:"html_url"`
			UpdatedAt  string `json:"updated_at"`
			CreatedAt  string `json:"created_at"`
		} `json:"workflow_runs"`
	}
	if err := json.Unmarshal(out, &page); err != nil {
		return nil, 0, fmt.Errorf("the forge's list of runs did not parse: %v", err)
	}
	if page.Runs == nil {
		return nil, 0, fmt.Errorf("the forge's answer holds no list of runs")
	}
	runs = make([]ScheduledRun, 0, len(*page.Runs))
	for _, r := range *page.Runs {
		onBranch := r.HeadBranch == branch
		if event == "merge_group" {
			onBranch = strings.HasPrefix(r.HeadBranch, "gh-readonly-queue/"+branch+"/")
		}
		// A run the forge's filters let through that is not a passed run of
		// the event for the branch is left out, never counted: leaving one
		// out only thins the reading.
		if r.Event != event || !slices.Contains(passedEvents, r.Event) || !onBranch || r.Status != "completed" || r.Conclusion != "success" {
			continue
		}
		if r.ID <= 0 {
			return nil, 0, fmt.Errorf("the forge listed a run with no number")
		}
		if r.HeadSHA != "" && !headSHARe.MatchString(r.HeadSHA) {
			return nil, 0, fmt.Errorf("the forge listed a run whose commit is not in the shape of an object name")
		}
		if !ValidRunURL(r.URL) {
			return nil, 0, fmt.Errorf("the forge listed a run with no URL in the shape a run's page has")
		}
		created, perr := time.Parse(time.RFC3339, r.CreatedAt)
		if perr != nil {
			return nil, 0, fmt.Errorf("the forge listed a run with no time it was created")
		}
		runs = append(runs, ScheduledRun{Status: r.Status, Conclusion: r.Conclusion, URL: r.URL, UpdatedAt: timeOrZero(r.UpdatedAt),
			CreatedAt: created.UTC(), ID: r.ID, Event: r.Event, HeadSHA: r.HeadSHA, HeadBranch: r.HeadBranch})
	}
	return runs, len(*page.Runs), nil
}

// passedPagesCap bounds the pages one event's question reads: 20 pages of 50
// is the 1,000 runs the forge answers a filtered listing with at most. A test
// lowers it.
var passedPagesCap = 20
