package lint_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/actionsexpr"
)

// GitHub sometimes gives a macOS shard no runner: after about 15 minutes it
// cancels the job, and the gate that needs every shard fails the run (release run
// 46863809645, nightly ci run 46731101893). A job cannot re-run its siblings,
// since GitHub re-runs a run's jobs only once the whole run has completed, so
// runner-retry.yml runs when a ci or auto-release run completes and asks for a
// re-run of its failed jobs only when that is all that went wrong
// (iss-2612021110112059).

const (
	runnerRetryWorkflow = ".github/workflows/runner-retry.yml"
	runnerRetryJob      = "rerun"
	// autoReleaseCallerJob is auto-release.yml's job that calls release.yml, so the
	// first part of every release job's name in an auto-release run.
	autoReleaseCallerJob = "release"
	// notAcquiredByRunner is the part of the annotation GitHub writes on a job it
	// cancelled because no hosted runner took it.
	notAcquiredByRunner = "was not acquired by Runner"
)

// The names GitHub gives the macOS jobs in each run, built from the job ids the
// workflows declare, so a renamed job fails here rather than leaving the retry
// matching nothing.
func ciShardName(n int) string { return fmt.Sprintf("%s (%d) / %s", macOSSuiteJob, n, macOSShardJob) }

func releaseShardName(n int) string {
	return fmt.Sprintf("%s / %s / %s", autoReleaseCallerJob, releaseMacOSShardJob(n), macOSShardJob)
}

var releaseGateName = autoReleaseCallerJob + " / " + releaseMacOSGateJob

// The annotations GitHub wrote on the shards runs 46863809645 and 46731101893
// lost, and the one a job cancelled any other way carries.
var (
	notAcquiredAnnotations = []map[string]string{
		{"annotation_level": "failure", "message": "The job was not acquired by Runner of type hosted even after multiple attempts"},
		{"annotation_level": "notice", "message": "Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times."},
	}
	cancelledAnnotations = []map[string]string{
		{"annotation_level": "failure", "message": "The operation was canceled."},
	}
)

// rrJob is one job of the triggering run as the jobs API lists it.
type rrJob struct {
	name        string
	conclusion  string // "" reads as null: a job that never finished
	attempt     int    // 0: the attempt the run is on
	page2       bool   // served only to a listing that pages
	annotations []map[string]string
	// runner is what the listing says of the job's runner: "" a runner took it
	// and ran its steps, "none" runner_id 0 and no steps, as on the jobs GitHub
	// cancelled before any runner took them, "stepped" runner_id 0 beside a step
	// it ran, and "missing" no runner_id at all.
	runner string
}

// rrWorld is the triggering run: what the event says, what the API answers now,
// its jobs, the runs of its workflow, newest first, and the one call, if any,
// the fake gh fails.
type rrWorld struct {
	workflow, event, attempt, runID string
	nowAttempt                      int
	nowStatus                       string
	jobs                            []rrJob
	runs                            []map[string]any
	// fail is a bash glob over "<METHOD> <path>"; a call it matches fails as gh
	// does on an HTTP error.
	fail string
}

// The triggering run's place among its workflow's runs: run 46863809645's
// workflow id and run number.
const (
	rrWorkflowID = 315267806
	rrRunNumber  = 1608
)

func (w *rrWorld) add(name, conclusion string, annotations []map[string]string) {
	w.jobs = append(w.jobs, rrJob{name: name, conclusion: conclusion, annotations: annotations})
}

// lose adds a shard GitHub cancelled because no runner took it, as the listing
// and the annotations show one.
func (w *rrWorld) lose(name string) {
	w.jobs = append(w.jobs, rrJob{name: name, conclusion: "cancelled", annotations: notAcquiredAnnotations, runner: "none"})
}

// job is the world's job by name, so a case changes the job it means whatever
// place the suite's shard count gives it in the listing.
func (w *rrWorld) job(name string) *rrJob {
	for i := range w.jobs {
		if w.jobs[i].name == name {
			return &w.jobs[i]
		}
	}
	panic("the world lists no job " + name)
}

// withRuns lists the triggering run as the newest of its workflow on its branch,
// beside a newer run on another branch and an older one on its own.
func withRuns(w rrWorld) rrWorld {
	w.runs = []map[string]any{
		{"id": 46900000000, "run_number": rrRunNumber + 1, "head_branch": "dependabot/go_modules/x", "status": "queued"},
		{"id": 46863809645, "run_number": rrRunNumber, "head_branch": "main", "status": w.nowStatus},
		{"id": 46816624748, "run_number": rrRunNumber - 1, "head_branch": "main", "status": "completed"},
	}
	return w
}

// nightlyWorld is ci run 46731101893: shard 4 never got a runner, so
// check (macos-latest) failed.
func nightlyWorld() rrWorld {
	w := rrWorld{workflow: "ci", event: "schedule", attempt: "1", runID: "46731101893", nowAttempt: 1, nowStatus: "completed"}
	w.add("changes", "success", nil)
	w.add("check (ubuntu-latest)", "success", nil)
	w.add("smoke", "skipped", nil)
	for n := 1; n < macOSShardCount; n++ {
		w.add(ciShardName(n), "success", nil)
	}
	w.lose(ciShardName(macOSShardCount))
	w.add(macOSContext, "failure", nil)
	w.jobs = append(w.jobs, rrJob{name: "govulncheck", conclusion: "success", page2: true})
	return withRuns(w)
}

// releaseWorld is a constructed auto-release run that lost only to runners:
// shards 2 and 3 never got one, the gate failed for them, and nothing else did.
// It borrows run 46863809645's id and number, but not that run's jobs, which
// release46863809645 holds.
func releaseWorld() rrWorld {
	w := rrWorld{workflow: "auto-release", event: "push", attempt: "1", runID: "46863809645", nowAttempt: 1, nowStatus: "completed"}
	w.add("detect", "success", nil)
	w.add(autoReleaseCallerJob+" / verify", "success", nil)
	for n := 1; n <= macOSShardCount; n++ {
		if n == 2 || n == 3 {
			w.lose(releaseShardName(n))
		} else {
			w.add(releaseShardName(n), "success", nil)
		}
	}
	w.add(releaseGateName, "failure", nil)
	for _, job := range []string{"tag", "release", "site"} {
		w.add(autoReleaseCallerJob+" / "+job, "skipped", nil)
	}
	return withRuns(w)
}

// release46863809645 is auto-release run 46863809645's first attempt as the jobs
// API listed it: shards 2 and 3 never got a runner, but shard 1 failed a test,
// and shard 4, the tag and the release jobs were cancelled with the run. Shard 1
// failed again on the second attempt, so it is left for a person.
func release46863809645() rrWorld {
	w := rrWorld{workflow: "auto-release", event: "push", attempt: "1", runID: "46863809645", nowAttempt: 1, nowStatus: "completed"}
	w.add("detect", "success", nil)
	w.add(autoReleaseCallerJob+" / verify", "success", nil)
	w.add(releaseShardName(1), "failure", nil)
	w.lose(releaseShardName(2))
	w.lose(releaseShardName(3))
	w.add(releaseShardName(4), "cancelled", cancelledAnnotations)
	w.add(releaseGateName, "failure", nil)
	for _, job := range []string{"tag", "release"} {
		w.jobs = append(w.jobs, rrJob{name: autoReleaseCallerJob + " / " + job, conclusion: "cancelled", runner: "missing"})
	}
	for _, job := range []string{"pushed-tag", "rehearsal", "site"} {
		w.add(autoReleaseCallerJob+" / "+job, "skipped", nil)
	}
	return withRuns(w)
}

// onAttempt moves a world to the given attempt, as the event and the API both
// read it.
func onAttempt(w rrWorld, n int) rrWorld {
	w.attempt, w.nowAttempt = strconv.Itoa(n), n
	return w
}

// TestRunnerRetryReRunsOnlyShardsThatNeverGotARunner runs runner-retry.yml's own
// script, read from the committed workflow, against a fake gh that plays the
// Actions and check-runs APIs. It asks GitHub to re-run a run's failed jobs only
// for a ci run of the schedule or a dispatch, or an auto-release run of a push, on
// its first or second attempt, whose every job that neither succeeded nor was
// skipped is a cancelled macOS shard that the jobs listing shows no runner took
// and whose annotation says so, or the gate that needs the shards, with one such
// shard at least; and an auto-release run only while no newer run of it exists on
// its branch. So most cases are ones it must leave for a person: a real failure
// must not burn macOS minutes again. The annotation alone proves nothing, since a
// job's own output can write one.
//
// The fake answers as GitHub did for runs 46731101893 and 46863809645: a job no
// runner took lists runner_id 0 and no steps, and one that ran lists its runner
// and steps.
func TestRunnerRetryReRunsOnlyShardsThatNeverGotARunner(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("jq is required by the step and is missing on a CI runner")
		}
		t.Skip("jq not on PATH; the step reads gh's JSON with it")
	}
	root := filepath.Join("..", "..", "..")
	script := stepScript(t, findStep(t, readRepoFile(t, root, runnerRetryWorkflow), runnerRetryWorkflow, "rerun-failed-jobs"))
	if !strings.Contains(script, notAcquiredByRunner) {
		t.Errorf("%s's step does not look for %q in a shard's annotations", runnerRetryWorkflow, notAcquiredByRunner)
	}

	cases := []struct {
		name  string
		world func() rrWorld
		rerun bool
		// say is what the step's one decision line must hold.
		say []string
		// quiet: the step decides on the event's values alone, asking the API nothing.
		quiet bool
	}{
		{name: "a nightly shard that never got a runner is re-run", world: nightlyWorld, rerun: true,
			say: []string{ciShardName(macOSShardCount), macOSContext}},
		{name: "a dispatched ci run is re-run", world: func() rrWorld {
			w := nightlyWorld()
			w.event = "workflow_dispatch"
			return w
		}, rerun: true, say: []string{ciShardName(macOSShardCount)}},
		{name: "a release whose shards never got a runner is re-run", world: releaseWorld, rerun: true,
			say: []string{releaseShardName(2), releaseShardName(3), releaseGateName}},
		{name: "a release whose gate passed beside a lost shard is not re-run", world: func() rrWorld {
			w := releaseWorld()
			w.job(releaseGateName).conclusion = "success"
			for _, job := range []string{"tag", "release", "site"} {
				w.job(autoReleaseCallerJob + " / " + job).conclusion = "success"
			}
			return w
		}, say: []string{releaseGateName, "passed, so nothing waits on a shard it lost"}},
		{name: "a gate that passed on an earlier attempt holds nothing now", world: func() rrWorld {
			w := onAttempt(releaseWorld(), 2)
			w.jobs = append(w.jobs, rrJob{name: releaseGateName, conclusion: "success", attempt: 1})
			return w
		}, rerun: true, say: []string{releaseShardName(2)}},
		{name: "the second attempt is re-run, reading only its own jobs", world: func() rrWorld {
			w := onAttempt(releaseWorld(), 2)
			w.jobs = append(w.jobs, rrJob{name: autoReleaseCallerJob + " / verify", conclusion: "failure", attempt: 1})
			return w
		}, rerun: true, say: []string{releaseShardName(2)}},
		{name: "the third attempt is not re-run", world: func() rrWorld { return onAttempt(nightlyWorld(), 3) },
			say: []string{"attempt 3"}, quiet: true},
		{name: "a later attempt is not re-run", world: func() rrWorld { return onAttempt(releaseWorld(), 7) },
			say: []string{"attempt 7"}, quiet: true},
		{name: "an attempt that is not a number is not re-run", world: func() rrWorld {
			w := nightlyWorld()
			w.attempt = "1x"
			return w
		}, say: []string{"attempt 1x"}, quiet: true},
		{name: "a run id that is not a number is not used", world: func() rrWorld {
			w := nightlyWorld()
			w.runID = "46731101893/cancel"
			return w
		}, say: []string{"not a number"}, quiet: true},
		{name: "a pull request's ci run is its author's", world: func() rrWorld {
			w := nightlyWorld()
			w.event = "pull_request"
			return w
		}, say: []string{"pull_request"}, quiet: true},
		{name: "a merge-queue entry's ci run is its author's", world: func() rrWorld {
			w := nightlyWorld()
			w.event = "merge_group"
			return w
		}, say: []string{"merge_group"}, quiet: true},
		{name: "a ci run of a push is not re-run", world: func() rrWorld {
			w := nightlyWorld()
			w.event = "push"
			return w
		}, say: []string{"push"}, quiet: true},
		{name: "a dispatched auto-release run is not re-run", world: func() rrWorld {
			w := releaseWorld()
			w.event = "workflow_dispatch"
			return w
		}, say: []string{"workflow_dispatch"}, quiet: true},
		{name: "an auto-release run of a pull request is not re-run", world: func() rrWorld {
			w := releaseWorld()
			w.event = "pull_request"
			return w
		}, say: []string{"pull_request"}, quiet: true},
		{name: "another workflow's run is not re-run", world: func() rrWorld {
			w := releaseWorld()
			w.workflow = "release"
			return w
		}, say: []string{"release run"}, quiet: true},
		{name: "a shard cancelled another way is left for a person", world: func() rrWorld {
			w := nightlyWorld()
			shard := w.job(ciShardName(1))
			shard.conclusion, shard.annotations = "cancelled", cancelledAnnotations
			return w
		}, say: []string{ciShardName(1)}},
		{name: "a shard the listing shows no runner took is left for a person when its annotations do not say so", world: func() rrWorld {
			w := nightlyWorld()
			w.job(ciShardName(macOSShardCount)).annotations = cancelledAnnotations
			return w
		}, say: []string{ciShardName(macOSShardCount)}},
		{name: "a shard whose tests failed is left for a person", world: func() rrWorld {
			w := releaseWorld()
			w.job(releaseShardName(1)).conclusion = "failure"
			return w
		}, say: []string{releaseShardName(1)}},
		{name: "a shard that timed out is left for a person", world: func() rrWorld {
			w := nightlyWorld()
			w.job(ciShardName(1)).conclusion = "timed_out"
			return w
		}, say: []string{ciShardName(1)}},
		{name: "a Linux failure beside the shard is left for a person", world: func() rrWorld {
			w := nightlyWorld()
			w.job("check (ubuntu-latest)").conclusion = "failure"
			return w
		}, say: []string{"check (ubuntu-latest)"}},
		{name: "a job that never finished is left for a person", world: func() rrWorld {
			w := releaseWorld()
			w.job(autoReleaseCallerJob + " / verify").conclusion = ""
			return w
		}, say: []string{autoReleaseCallerJob + " / verify"}},
		{name: "a failure on the listing's second page is read", world: func() rrWorld {
			w := nightlyWorld()
			w.jobs[len(w.jobs)-1].conclusion = "failure"
			return w
		}, say: []string{"govulncheck"}},
		{name: "a ci run reads only its own gate", world: func() rrWorld {
			w := nightlyWorld()
			w.add(releaseGateName, "failure", nil)
			return w
		}, say: []string{releaseGateName}},
		{name: "an auto-release run reads only its own gate", world: func() rrWorld {
			w := releaseWorld()
			w.add(macOSContext, "failure", nil)
			return w
		}, say: []string{macOSContext}},
		{name: "a ci run reads only its own shards", world: func() rrWorld {
			w := nightlyWorld()
			w.lose(releaseShardName(1))
			return w
		}, say: []string{releaseShardName(1)}},
		{name: "a shard that failed is left for a person, though its annotation says no runner took it", world: func() rrWorld {
			w := nightlyWorld()
			w.job(ciShardName(macOSShardCount)).conclusion = "failure"
			return w
		}, say: []string{ciShardName(macOSShardCount)}},
		{name: "an annotation a shard that had a runner wrote proves nothing", world: func() rrWorld {
			w := releaseWorld()
			w.job(releaseShardName(2)).runner = ""
			return w
		}, say: []string{releaseShardName(2)}},
		{name: "a shard listed with no runner_id is not taken for one no runner took", world: func() rrWorld {
			w := nightlyWorld()
			w.job(ciShardName(macOSShardCount)).runner = "missing"
			return w
		}, say: []string{ciShardName(macOSShardCount)}},
		{name: "a shard listed with runner_id 0 beside a step it ran is not taken for one no runner took", world: func() rrWorld {
			w := nightlyWorld()
			w.job(ciShardName(macOSShardCount)).runner = "stepped"
			return w
		}, say: []string{ciShardName(macOSShardCount)}},
		{name: "release run 46863809645's first attempt is left for a person", world: release46863809645,
			say: []string{releaseShardName(1), releaseShardName(4)}},
		{name: "a run that cannot be read is left for a person", world: func() rrWorld {
			w := nightlyWorld()
			w.fail = "GET repos/*/actions/runs/46731101893"
			return w
		}, say: []string{"could not be read", "gh run rerun 46731101893 --failed"}},
		{name: "jobs that cannot be listed are left for a person", world: func() rrWorld {
			w := nightlyWorld()
			w.fail = "GET repos/*/jobs?*"
			return w
		}, say: []string{"jobs", "could not be read", "gh run rerun 46731101893 --failed"}},
		{name: "annotations that cannot be read are left for a person", world: func() rrWorld {
			w := releaseWorld()
			w.fail = "GET repos/*/check-runs/*/annotations*"
			return w
		}, say: []string{"annotations", releaseShardName(2), releaseShardName(3), "could not be read", "gh run rerun 46863809645 --failed"}},
		{name: "a failure beside annotations that cannot be read is named instead", world: func() rrWorld {
			w := releaseWorld()
			w.job(releaseShardName(1)).conclusion = "failure"
			w.fail = "GET repos/*/check-runs/*/annotations*"
			return w
		}, say: []string{releaseShardName(1)}},
		{name: "an auto-release run whose newer runs cannot be listed is left for a person", world: func() rrWorld {
			w := releaseWorld()
			w.fail = "GET repos/*/actions/workflows/*"
			return w
		}, say: []string{"could not be read", "gh run rerun 46863809645 --failed"}},
		{name: "a newer auto-release run waiting on the branch stops the re-run", world: func() rrWorld {
			w := releaseWorld()
			w.runs = append([]map[string]any{{"id": 46900000001, "run_number": rrRunNumber + 2, "head_branch": "main", "status": "pending"}}, w.runs...)
			return w
		}, say: []string{fmt.Sprint(rrRunNumber + 2)}},
		{name: "a newer auto-release run that has completed stops the re-run too", world: func() rrWorld {
			w := releaseWorld()
			w.runs = append([]map[string]any{{"id": 46900000001, "run_number": rrRunNumber + 2, "head_branch": "main", "status": "completed"}}, w.runs...)
			return w
		}, say: []string{fmt.Sprint(rrRunNumber + 2)}},
		{name: "an auto-release run past the listing's first page reads as superseded", world: func() rrWorld {
			w := releaseWorld()
			w.runs = []map[string]any{{"id": 47000000000, "run_number": rrRunNumber + 100, "head_branch": "main", "status": "completed"}}
			return w
		}, say: []string{fmt.Sprint(rrRunNumber + 100)}},
		{name: "a gate that failed with no shard lost is left for a person", world: func() rrWorld {
			w := releaseWorld()
			w.job(releaseShardName(2)).conclusion, w.job(releaseShardName(3)).conclusion = "success", "success"
			return w
		}, say: []string{releaseGateName}},
		{name: "a run that has moved on to its next attempt is not asked again", world: func() rrWorld {
			w := nightlyWorld()
			w.nowAttempt, w.nowStatus = 2, "queued"
			return w
		}, say: []string{"queued"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := c.world()
			state := t.TempDir()
			writeRunnerRetryWorld(t, state, w)
			bin := t.TempDir()
			fakeTool(t, bin, "gh", fakeRunnerRetryGH)
			out, code := runScript(t, script, state, bin, map[string]string{
				"STATE":             state,
				"GITHUB_REPOSITORY": "intentdriven/abcd",
				"GH_TOKEN":          "fake",
				"RUN_ID":            w.runID,
				"RUN_ATTEMPT":       w.attempt,
				"RUN_EVENT":         w.event,
				"WORKFLOW":          w.workflow,
				"FAIL":              w.fail,
			})
			if code != 0 {
				t.Fatalf("the step exited %d:\n%s", code, out)
			}
			raw, _ := os.ReadFile(filepath.Join(state, "calls"))
			var calls []string
			if s := strings.TrimSpace(string(raw)); s != "" {
				calls = strings.Split(s, "\n")
			}
			var reruns int
			for _, l := range calls {
				switch {
				case l == "POST repos/intentdriven/abcd/actions/runs/"+w.runID+"/rerun-failed-jobs":
					reruns++
				case strings.HasPrefix(l, "GET "):
				default:
					t.Errorf("the step made an unexpected call: %s", l)
				}
			}
			if want := map[bool]int{true: 1, false: 0}[c.rerun]; reruns != want {
				t.Errorf("the step asked for %d re-runs; want %d\n%s", reruns, want, out)
			}
			if c.quiet && len(calls) != 0 {
				t.Errorf("the step called the API before deciding on the event's own values: %q", calls)
			}
			var lines []string
			for _, l := range strings.Split(out, "\n") {
				if strings.HasPrefix(l, "::notice title=runner retry::") {
					lines = append(lines, l)
				}
			}
			if len(lines) != 1 {
				t.Fatalf("the step printed %d decision lines; want one saying what it decided and why:\n%s", len(lines), out)
			}
			if got := strings.Contains(lines[0], "no re-run"); got == c.rerun {
				t.Errorf("the decision line does not match the decision (re-run %v): %s", c.rerun, lines[0])
			}
			for _, s := range c.say {
				if !strings.Contains(lines[0], s) {
					t.Errorf("the decision line does not say %q: %s", s, lines[0])
				}
			}
		})
	}
}

// writeRunnerRetryWorld lays out the fake gh's answers: the run as it reads now,
// the jobs listing as two pages, each job's annotations, and the workflow's runs.
func writeRunnerRetryWorld(t *testing.T, state string, w rrWorld) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(state, "annotations"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustJSON := func(path string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		writeSweepFile(t, path, string(b)+"\n")
	}
	mustJSON(filepath.Join(state, "run.json"), map[string]any{
		"id": 46863809645, "run_attempt": w.nowAttempt, "status": w.nowStatus,
		"workflow_id": rrWorkflowID, "run_number": rrRunNumber, "head_branch": "main",
	})
	mustJSON(filepath.Join(state, "runs.json"), map[string]any{"total_count": len(w.runs), "workflow_runs": w.runs})
	pages := [2][]map[string]any{{}, {}}
	for i, j := range w.jobs {
		id := 143399884000 + i
		attempt := j.attempt
		if attempt == 0 {
			attempt = w.nowAttempt
		}
		var conclusion any = j.conclusion
		status := "completed"
		if j.conclusion == "" {
			conclusion, status = nil, "in_progress"
		}
		page := 0
		if j.page2 {
			page = 1
		}
		listed := map[string]any{
			"id": id, "name": j.name, "status": status, "conclusion": conclusion, "run_attempt": attempt,
			"runner_id": 1000060188, "runner_name": "GitHub Actions 1000060188",
			"steps": []map[string]any{{"name": "Set up job", "status": "completed", "conclusion": "success"}},
		}
		switch j.runner {
		case "none":
			listed["runner_id"], listed["runner_name"], listed["steps"] = 0, "", []any{}
		case "stepped":
			listed["runner_id"], listed["runner_name"] = 0, ""
		case "missing":
			delete(listed, "runner_id")
			delete(listed, "runner_name")
			listed["steps"] = []any{}
		}
		pages[page] = append(pages[page], listed)
		if j.annotations != nil {
			mustJSON(filepath.Join(state, "annotations", strconv.Itoa(id)), j.annotations)
		}
	}
	for i, p := range pages {
		mustJSON(filepath.Join(state, fmt.Sprintf("jobs.%d", i+1)), map[string]any{"total_count": len(w.jobs), "jobs": p})
	}
}

// fakeRunnerRetryGH plays the slice of `gh api` the step calls, answering raw
// JSON for the step's jq to read. Every call is logged as "<METHOD> <path>". The
// jobs listing's second page is served only to a call that pages, a flag the
// fake does not know fails the call, so the step cannot lean on one it ignores,
// and a call FAIL matches fails as gh does on an HTTP error.
const fakeRunnerRetryGH = `log="$STATE/calls"
[ "$1" = api ] && shift
method=GET; url=""; paginate=no
while [ $# -gt 0 ]; do
  case "$1" in
    --paginate) paginate=yes ;;
    -X | --method) method=$2; shift ;;
    -*) echo "fake gh: unknown flag $1" >&2; exit 2 ;;
    *) url=$1 ;;
  esac
  shift
done
echo "$method $url" >>"$log"
if [ -n "${FAIL:-}" ] && [[ "$method $url" == $FAIL ]]; then
  echo "gh: Server Error (HTTP 502)" >&2
  exit 1
fi
case "$method $url" in
  "POST repos/"*"/actions/runs/"*"/rerun-failed-jobs") exit 0 ;;
  "GET repos/"*"/actions/runs/"*"/jobs?"*)
    case "$url" in *filter=all*) ;; *) echo "fake gh: the listing must ask for every attempt's jobs" >&2; exit 2 ;; esac
    cat "$STATE/jobs.1"
    [ "$paginate" = yes ] && cat "$STATE/jobs.2"
    exit 0
    ;;
  "GET repos/"*"/check-runs/"*"/annotations"*)
    id=${url#*/check-runs/}; id=${id%%/*}
    cat "$STATE/annotations/$id" 2>/dev/null || echo '[]'
    ;;
  "GET repos/"*"/actions/workflows/315267806/runs?"*) cat "$STATE/runs.json" ;;
  "GET repos/"*"/actions/runs/"*) cat "$STATE/run.json" ;;
  *) echo "fake gh: unexpected call $method $url" >&2; exit 2 ;;
esac
`

// TestRunnerRetryIsScopedAndNeverRequired holds the workflow's shape: it runs when
// a run of ci or auto-release completes and on nothing else; its job runs only for
// a failed run whose head repository is this one; it checks out nothing and uses
// no action; it holds actions: write and checks: read and nothing else, the second
// so a job's annotations stay readable if the repository goes private; its one
// step takes the
// run's id, attempt, event and workflow name through env and no free text from the
// event; one decision is made per triggering run; and it is not a required check.
func TestRunnerRetryIsScopedAndNeverRequired(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	wf := readRepoFile(t, root, runnerRetryWorkflow)

	if got := workflowTriggers(wf); !slices.Equal(got, []string{"workflow_run"}) {
		t.Errorf("%s triggers on %q; want workflow_run alone", runnerRetryWorkflow, got)
	}
	for _, want := range []string{"    workflows: [ci, auto-release]", "    types: [completed]"} {
		if !slices.Contains(strings.Split(wf, "\n"), want) {
			t.Errorf("%s's workflow_run trigger does not read %q", runnerRetryWorkflow, strings.TrimSpace(want))
		}
	}
	for file, want := range map[string]string{".github/workflows/ci.yml": "ci", ".github/workflows/auto-release.yml": "auto-release"} {
		if got, _ := regexpFirst(readRepoFile(t, root, file), `(?m)^name: (.+?)\s*$`); got != want {
			t.Errorf("%s is named %q; %s's trigger names it %q", file, got, runnerRetryWorkflow, want)
		}
	}
	if !strings.Contains(wf, "\n  workflow_run: # zizmor: ignore[dangerous-triggers]\n") {
		t.Errorf("%s's workflow_run trigger does not carry zizmor's dangerous-triggers ignore", runnerRetryWorkflow)
	}
	if !strings.Contains(wf, "checks out nothing") || !strings.Contains(wf, "runs no code from the triggering run") {
		t.Errorf("%s does not state why the workflow_run trigger is safe: it checks out nothing and runs no code from the triggering run", runnerRetryWorkflow)
	}
	if !regexp.MustCompile(`(?m)^permissions: \{\}\s*$`).MatchString(wf) {
		t.Errorf("%s does not drop every workflow-level permission (`permissions: {}`)", runnerRetryWorkflow)
	}
	if group, _ := regexpFirst(wf, `(?m)^  group: (.+?)\s*$`); !strings.Contains(group, "${{ github.event.workflow_run.id }}") ||
		!strings.Contains(wf, "\n  cancel-in-progress: false\n") {
		t.Errorf("%s's concurrency group is %q; want one keyed on the triggering run's id that cancels nothing in progress", runnerRetryWorkflow, group)
	}

	// No action of any kind and no checkout: the job reads the API through gh.
	for i, l := range strings.Split(wf, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		if regexp.MustCompile(`^\s*(-\s+)?uses:`).MatchString(l) || strings.Contains(l, "actions/checkout") {
			t.Errorf("%s line %d uses an action: %s", runnerRetryWorkflow, i+1, strings.TrimSpace(l))
		}
		// Only the triggering run's id, attempt, event and workflow name, and the
		// two fields the job's condition reads, are taken from the event.
		for _, m := range regexp.MustCompile(`github\.event\.([A-Za-z_.]+)`).FindAllStringSubmatch(l, -1) {
			switch m[1] {
			case "workflow_run.id", "workflow_run.run_attempt", "workflow_run.event", "workflow_run.name",
				"workflow_run.conclusion", "workflow_run.head_repository.full_name":
			default:
				t.Errorf("%s line %d reads github.event.%s; only the run's id, attempt, event, workflow name, "+
					"conclusion and head repository are read, never free text", runnerRetryWorkflow, i+1, m[1])
			}
		}
	}

	if ids := workflowJobIDs(wf); !slices.Equal(ids, []string{runnerRetryJob}) {
		t.Fatalf("%s defines jobs %q; want the one %s job", runnerRetryWorkflow, ids, runnerRetryJob)
	}
	job, _ := workflowJobBlock(wf, runnerRetryJob)
	if r, _ := jobKey(job, "runs-on"); r != "ubuntu-latest" {
		t.Errorf("%s: the job runs on %q; want ubuntu-latest", runnerRetryWorkflow, r)
	}
	if _, ok := jobKey(job, "timeout-minutes"); !ok {
		t.Errorf("%s: the job carries no timeout-minutes", runnerRetryWorkflow)
	}
	if !strings.Contains(job, "\n    permissions:\n") {
		t.Errorf("%s: the job states no permissions of its own", runnerRetryWorkflow)
	}
	var granted []string
	for _, p := range regexp.MustCompile(`(?m)^      ([a-z-]+): ([a-z]+)\s*$`).FindAllStringSubmatch(job, -1) {
		granted = append(granted, p[1]+": "+p[2])
	}
	if !slices.Equal(granted, []string{"actions: write", "checks: read"}) {
		t.Errorf("%s: the job is granted %q; want actions: write and checks: read alone", runnerRetryWorkflow, granted)
	}

	// The job runs only for a failed run whose head repository is this one: a
	// fork's run of these workflows is never re-run from here.
	cond, ok := jobKey(job, "if")
	if !ok {
		t.Fatalf("%s: the job carries no if, so it runs for every completed run", runnerRetryWorkflow)
	}
	for _, conclusion := range []string{"failure", "success", "cancelled", "timed_out", "action_required", "neutral", "skipped", "startup_failure", "stale"} {
		for _, head := range []string{"intentdriven/abcd", "someone/abcd"} {
			run, err := actionsexpr.EvalIf(cond, map[string]any{
				// The job needs nothing, so the implicit success() holds.
				"success()":                            true,
				"github.repository":                    "intentdriven/abcd",
				"github.event.workflow_run.conclusion": conclusion,
				"github.event.workflow_run.head_repository.full_name": head,
			})
			if err != nil {
				t.Fatalf("%s: the job's if %q cannot be evaluated: %v", runnerRetryWorkflow, cond, err)
			}
			if want := conclusion == "failure" && head == "intentdriven/abcd"; run != want {
				t.Errorf("%s: the job's if %q reads %v for a %s run from %s; want %v", runnerRetryWorkflow, cond, run, conclusion, head, want)
			}
		}
	}

	// The decision is one bash step, which takes the event's values through env.
	steps := jobSteps(job)
	if len(steps) != 1 {
		t.Fatalf("%s: the job has %d steps; want the one that decides", runnerRetryWorkflow, len(steps))
	}
	step := findStep(t, wf, runnerRetryWorkflow, "rerun-failed-jobs")
	// The script compares the branch inside jq, between two answers of the API; the
	// event's own head_branch never reaches it.
	if script := stepScript(t, step); strings.Contains(script, "${{") || strings.Contains(script, "workflow_run.head_branch") {
		t.Errorf("%s: the step's script interpolates an expression or reads the event's head branch; pass the run's values through env", runnerRetryWorkflow)
	}
	want := map[string]string{
		"GH_TOKEN":    "${{ github.token }}",
		"RUN_ID":      "${{ github.event.workflow_run.id }}",
		"RUN_ATTEMPT": "${{ github.event.workflow_run.run_attempt }}",
		"RUN_EVENT":   "${{ github.event.workflow_run.event }}",
		"WORKFLOW":    "${{ github.event.workflow_run.name }}",
	}
	if len(step.env) != len(want) {
		t.Errorf("%s: the step's env is %q; want exactly %q", runnerRetryWorkflow, step.env, want)
	}
	for k, v := range want {
		if step.env[k] != v {
			t.Errorf("%s: the step's env %s is %q; want %q", runnerRetryWorkflow, k, step.env[k], v)
		}
	}

	var ruleset struct {
		Rules []struct {
			Parameters struct {
				RequiredStatusChecks []struct {
					Context string `json:"context"`
				} `json:"required_status_checks"`
			} `json:"parameters"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(readRepoFile(t, root, rulesetMirror)), &ruleset); err != nil {
		t.Fatal(err)
	}
	for _, r := range ruleset.Rules {
		for _, c := range r.Parameters.RequiredStatusChecks {
			if c.Context == runnerRetryJob || strings.HasPrefix(c.Context, "runner-retry") {
				t.Errorf("%s requires %q; the retry must never be a required check", rulesetMirror, c.Context)
			}
		}
	}
}
