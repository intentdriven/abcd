package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"time"
)

// scheduledRunsPage is how many runs one question reads back: enough to find a
// verdict under a run of cancelled nights, and to read a workflow's cycle from.
// A page of this size is about 300 KiB, well inside MaxOutputBytes.
const scheduledRunsPage = 30

// scheduledEvents are the events whose runs are read: the schedule's own, and a
// run a person started by hand (workflow_dispatch), which on the default branch
// is the same full run. A release cut dispatches one, since the forge can start
// a schedule hours late (iss-2612021227080192). The forge filters runs by one
// event at a time, so each is asked for on its own.
var scheduledEvents = []string{"schedule", "workflow_dispatch"}

// ScheduledRun is one run of a workflow, as the forge reports it: its status,
// "completed" or one of runPendingStatuses for a run still going; its
// conclusion ("" until it completes); its page and when it last changed, which
// for a completed run is when it ended; when it was created, which orders runs;
// its number, which its jobs are asked by; the event that started it; and the
// commit it ran on, "" when the forge named none.
type ScheduledRun struct {
	Status     string
	Conclusion string
	URL        string
	UpdatedAt  time.Time
	CreatedAt  time.Time
	ID         int64
	Event      string
	HeadSHA    string
	// HeadBranch is the branch the run ran on, read by PassedRuns: a merge
	// queue's run is on one of the queue's own branches.
	HeadBranch string
}

// runPendingStatuses are the statuses of a run not yet completed. A run whose
// jobs are re-run is one of these again, keeping its created_at, until the
// re-run ends.
var runPendingStatuses = []string{"requested", "queued", "pending", "waiting", "in_progress"}

// runConclusionRe is the shape of a conclusion: the forge's own closed words,
// never prose, since the value reaches a person's and an agent's reading.
var runConclusionRe = regexp.MustCompile(`^[a-z_]{1,32}$`)

// headSHARe is the shape of the commit a run names: a full object name, under
// SHA-1 or SHA-256.
var headSHARe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// runURLRe is the shape of a run's page on the forge, and nothing after it.
// The owner and the repository are read from the answer, not compared with
// origin's: a renamed repository answers under its new name through the old
// one's redirect.
var runURLRe = regexp.MustCompile(`^https://` + regexp.QuoteMeta(Host) + `/[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+/actions/runs/[0-9]+(/attempts/[0-9]+)?$`)

// MaxRunURL is the longest a run's page may be. GitHub's owner and repository
// names are at most 39 and 100 characters, a run's number at most 19 digits and
// an attempt's at most 10, so a real run's page is at most 212 characters; the
// bound sizes what a kept reading of runs can grow to (claim's maxKeptGreens).
const MaxRunURL = 256

// ValidRunURL reports whether s has the shape of a run's page on the forge, at
// most MaxRunURL long: the check an answer is held to when it arrives, and again
// when a kept copy is read.
func ValidRunURL(s string) bool { return len(s) <= MaxRunURL && runURLRe.MatchString(s) }

// ScheduledRuns asks the forge for the latest runs a schedule or a person
// (workflow_dispatch) started of the workflow whose file is named workflow, on
// branch, in the repository origin names at cwd (GET
// /repos/{owner}/{repo}/actions/workflows/{file}/runs, once per event, in
// turn), completed or still going, the newest created first, at most
// scheduledRunsPage of them; a run both answers list is read once. The
// question names no status: the forge's status filter does not agree with the
// status it lists a run under (a run listed in_progress was found only under
// status=queued), and a run whose jobs are re-run leaves a completed-only
// listing until the re-run ends, so the latest completed run there can be an
// older one. It answers none and no error when the forge lists none. An answer
// holding anything that is not such a run, or does not read as one, is an
// error: only runs it can vouch for replace what a caller knew. The read of
// origin's URL and gh are both ended when ctx does.
func ScheduledRuns(ctx context.Context, cwd, workflow, branch string) ([]ScheduledRun, error) {
	if !PlainName(workflow) {
		return nil, fmt.Errorf("the workflow name is not a plain file name, so it will not be used to build an API path")
	}
	origin, err := originURL(ctx, cwd)
	if err != nil {
		return nil, err
	}
	owner, name, err := ParseRemote(origin)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var runs []ScheduledRun
	for _, event := range scheduledEvents {
		answer, err := runsOf(ctx, cwd, owner, name, workflow, branch, event)
		if err != nil {
			return nil, err
		}
		for _, r := range answer {
			if !seen[r.URL] {
				seen[r.URL] = true
				runs = append(runs, r)
			}
		}
	}
	// Newest by when each was created, never by when it last changed: a run on an
	// older commit that ends, or is re-run, after a later one must not stand over
	// it, and a red on the newer commit stays the verdict. A re-run moves
	// updated_at and never created_at. Two created in the same second go by their
	// number.
	sort.SliceStable(runs, func(i, j int) bool {
		if !runs[i].CreatedAt.Equal(runs[j].CreatedAt) {
			return runs[i].CreatedAt.After(runs[j].CreatedAt)
		}
		return runs[i].ID > runs[j].ID
	})
	if len(runs) > scheduledRunsPage {
		runs = runs[:scheduledRunsPage]
	}
	return runs, nil
}

// runsOf is one event's question: the latest runs event started of workflow on
// branch, completed or not.
func runsOf(ctx context.Context, cwd, owner, name, workflow, branch, event string) ([]ScheduledRun, error) {
	q := url.Values{"branch": {branch}, "event": {event}, "per_page": {strconv.Itoa(scheduledRunsPage)}, "exclude_pull_requests": {"true"}}
	out, err := apiContext(ctx, cwd, nil, "repos/"+owner+"/"+name+"/actions/workflows/"+workflow+"/runs?"+q.Encode())
	if err != nil {
		return nil, err
	}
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
		return nil, fmt.Errorf("the forge's list of runs did not parse: %v", err)
	}
	if page.Runs == nil {
		return nil, fmt.Errorf("the forge's answer holds no list of runs")
	}
	runs := make([]ScheduledRun, 0, len(*page.Runs))
	for _, r := range *page.Runs {
		if !slices.Contains(scheduledEvents, r.Event) || r.HeadBranch != branch || (r.Status != "completed" && !slices.Contains(runPendingStatuses, r.Status)) {
			return nil, fmt.Errorf("the forge listed a run that is not a scheduled or dispatched run on %s, completed or still going", branch)
		}
		if r.ID <= 0 {
			return nil, fmt.Errorf("the forge listed a run with no number")
		}
		if r.HeadSHA != "" && !headSHARe.MatchString(r.HeadSHA) {
			return nil, fmt.Errorf("the forge listed a run whose commit is not in the shape of an object name")
		}
		if r.Status == "completed" && !runConclusionRe.MatchString(r.Conclusion) {
			return nil, fmt.Errorf("the forge listed a completed run with no conclusion in the shape a conclusion has")
		}
		if r.Status != "completed" && r.Conclusion != "" {
			return nil, fmt.Errorf("the forge listed a run still going with a conclusion")
		}
		if !ValidRunURL(r.URL) {
			return nil, fmt.Errorf("the forge listed a run with no URL in the shape a run's page has")
		}
		at, err := time.Parse(time.RFC3339, r.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("the forge listed a run with no time it can be dated by")
		}
		created, err := time.Parse(time.RFC3339, r.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("the forge listed a run with no time it was created")
		}
		runs = append(runs, ScheduledRun{Status: r.Status, Conclusion: r.Conclusion, URL: r.URL, UpdatedAt: at.UTC(), CreatedAt: created.UTC(), ID: r.ID, Event: r.Event, HeadSHA: r.HeadSHA})
	}
	return runs, nil
}

// runJobsPage is how many jobs one question reads back: every job of a run of
// a workflow this size, and an answer that is not all of them is refused, so a
// verdict is never read from part of a run.
const runJobsPage = 100

// maxJobLabels and maxJobLabel bound the labels a job is read with: a label
// is only ever compared, never shown.
const (
	maxJobLabels = 32
	maxJobLabel  = 128
)

// RunJob is one job of a run as the forge reports it: its conclusion, the
// labels it asked a runner by, and whether a runner took it. A job GitHub never
// gave a runner ("was not acquired by Runner") carries no runner's number or
// name and ran no step. Its name and when it started and ended are what a
// job's duration is read from (iss-2612060929398072); a time the forge gave
// none for, or none in the shape of a time, is the zero time.
type RunJob struct {
	Conclusion string
	Labels     []string
	Runner     bool
	Name       string
	Started    time.Time
	Completed  time.Time
}

// maxJobName bounds a job's name as it is read: a name is compared and shown.
const maxJobName = 256

// RunJobs asks the forge for the jobs of run runID, from its latest attempt, in
// the repository origin names at cwd (GET
// /repos/{owner}/{repo}/actions/runs/{id}/jobs). An answer that is not every
// job of a completed run, or holds one that does not read as a job, is an
// error. The read of origin's URL and gh are both ended when ctx does.
func RunJobs(ctx context.Context, cwd string, runID int64) ([]RunJob, error) {
	if runID <= 0 {
		return nil, fmt.Errorf("the run's number is not one the forge gives, so it will not be used to build an API path")
	}
	origin, err := originURL(ctx, cwd)
	if err != nil {
		return nil, err
	}
	owner, name, err := ParseRemote(origin)
	if err != nil {
		return nil, err
	}
	q := url.Values{"filter": {"latest"}, "per_page": {strconv.Itoa(runJobsPage)}}
	out, err := apiContext(ctx, cwd, nil, "repos/"+owner+"/"+name+"/actions/runs/"+strconv.FormatInt(runID, 10)+"/jobs?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var page struct {
		Total *int `json:"total_count"`
		Jobs  *[]struct {
			Status     string            `json:"status"`
			Conclusion string            `json:"conclusion"`
			Name       string            `json:"name"`
			StartedAt  string            `json:"started_at"`
			Completed  string            `json:"completed_at"`
			Labels     []string          `json:"labels"`
			RunnerID   *int64            `json:"runner_id"`
			RunnerName *string           `json:"runner_name"`
			Steps      []json.RawMessage `json:"steps"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(out, &page); err != nil {
		return nil, fmt.Errorf("the forge's list of jobs did not parse: %v", err)
	}
	if page.Jobs == nil || page.Total == nil {
		return nil, fmt.Errorf("the forge's answer holds no list of jobs")
	}
	if *page.Total != len(*page.Jobs) {
		return nil, fmt.Errorf("the forge's list of jobs holds %d of the run's %d", len(*page.Jobs), *page.Total)
	}
	jobs := make([]RunJob, 0, len(*page.Jobs))
	for _, j := range *page.Jobs {
		if j.Status != "completed" {
			return nil, fmt.Errorf("the forge listed a job that has not completed")
		}
		if !runConclusionRe.MatchString(j.Conclusion) {
			return nil, fmt.Errorf("the forge listed a job with no conclusion in the shape a conclusion has")
		}
		if len(j.Labels) > maxJobLabels || slices.ContainsFunc(j.Labels, func(l string) bool { return len(l) > maxJobLabel }) {
			return nil, fmt.Errorf("the forge listed a job with more labels, or longer ones, than a runner is asked by")
		}
		if len(j.Name) > maxJobName {
			return nil, fmt.Errorf("the forge listed a job with a name longer than %d bytes", maxJobName)
		}
		runner := (j.RunnerID != nil && *j.RunnerID > 0) || (j.RunnerName != nil && *j.RunnerName != "") || len(j.Steps) > 0
		jobs = append(jobs, RunJob{Conclusion: j.Conclusion, Labels: j.Labels, Runner: runner, Name: j.Name,
			Started: timeOrZero(j.StartedAt), Completed: timeOrZero(j.Completed)})
	}
	return jobs, nil
}

// timeOrZero reads an RFC 3339 time, the zero time when s is not one.
func timeOrZero(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}
