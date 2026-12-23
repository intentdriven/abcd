package lint_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/actionsexpr"
)

// The ruleset requires `check (ubuntu-latest)` by name, and the work behind it is
// two ubuntu jobs: the suite job and a job that runs internal/core/implement/loop
// under -race alone. Beside every other package that race run took 3378 to 3592
// seconds, and three merge-group runs in two days met the job clock's watchdog at
// 80 minutes with no test failing; starting it first made it slower. A job cap
// cannot rise past the merge queue's response timeout, and only another runner
// shortens what one runner has to do, so the loop package runs on a runner of its own, and a small job with the id `check`
// reports the context from both results, as check-macos does for the macOS shards.

// checkUbuntuLoopJobPasses evaluates the loop job per event and classifier
// verdict: it stands down on a pull request, where the suite job runs no test
// either, and on every other event it makes one race pass over ubuntuLoopPackage
// and no other test pass. It reads no classifier, so it needs no job: a need on
// one would only add a way for the queue's run to skip it.
func checkUbuntuLoopJobPasses(t *testing.T, workflow string, events []string) {
	t.Helper()
	job, ok := workflowJobBlock(workflow, ubuntuLoopJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job, which races %s", ubuntuLoopJob, ubuntuLoopPackage)
	}
	if strings.Contains(job, "matrix:") {
		t.Errorf("the %s job carries a matrix; it is one runner", ubuntuLoopJob)
	}
	if r, _ := jobKey(job, "runs-on"); r != "ubuntu-latest" {
		t.Errorf("the %s job runs on %q; want ubuntu-latest", ubuntuLoopJob, r)
	}
	if n, ok := jobKey(job, "needs"); ok {
		t.Errorf("the %s job needs %q; want no need: it reads no other job's answer", ubuntuLoopJob, n)
	}
	jobIf, _ := jobKey(job, "if")
	items := jobSteps(job)
	for _, event := range events {
		verdicts := []string{"false", ""}
		if event == "pull_request" {
			verdicts = append(verdicts, "true")
		}
		for _, inert := range verdicts {
			t.Run(fmt.Sprintf("loop/%s/inert=%s", event, inert), func(t *testing.T) {
				ctx := map[string]any{
					"github.event_name":           event,
					"needs.changes.outputs.inert": inert,
					"success()":                   true,
					"failure()":                   false,
					"cancelled()":                 false,
				}
				run := true
				if jobIf != "" {
					var err error
					if run, err = actionsexpr.EvalIf(jobIf, ctx); err != nil {
						t.Fatalf("cannot evaluate the %s job's if %q: %v", ubuntuLoopJob, jobIf, err)
					}
				}
				if want := event != "pull_request"; run != want {
					t.Fatalf("the %s job's if %q runs it=%v on a %s event with inert=%q; want %v: it stands "+
						"down on a pull request alone",
						ubuntuLoopJob, jobIf, run, event, inert, want)
				}
				if !run {
					return
				}
				passes := goTestPasses(runningSteps(t, items, ctx))
				if len(passes) != 1 || !strings.HasPrefix(passes[0], "go test -race ") ||
					!strings.HasSuffix(passes[0], " "+ubuntuLoopPackage) {
					t.Errorf("the %s job on a %s event runs %q; want one race pass over %s and nothing else",
						ubuntuLoopJob, event, passes, ubuntuLoopPackage)
				}
			})
		}
	}
}

// ubuntuTestSteps are the suite job's three test steps: the step's name, the id
// the job exports its outcome under, and the variable the check reads it from.
var ubuntuTestSteps = []struct{ name, id, env string }{
	{"Test (outside internal)", "outside", "OUTSIDE_OUTCOME"},
	{"Test (plain-only guards)", "guards", "GUARDS_OUTCOME"},
	{"Test (race, internal)", "race", "RACE_OUTCOME"},
}

// checkStep returns the check job's one step of that name.
func checkStep(t *testing.T, workflow, name string) jobStep {
	t.Helper()
	job, ok := workflowJobBlock(workflow, ubuntuCheckJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job, which reports the required check (ubuntu-latest)", ubuntuCheckJob)
	}
	var found []jobStep
	for _, step := range jobSteps(job) {
		if step.label == name {
			found = append(found, step)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the %s job has %d steps named %q; want one", ubuntuCheckJob, len(found), name)
	}
	return found[0]
}

// TestUbuntuCheckFailsUnlessBothJobsSucceeded runs the `check (ubuntu-latest)`
// job's own script over every result its needs can read, per event and verdict.
// On a pull request it passes only when the suite job succeeded, the loop job
// was skipped, as it stands down there, and the changes job gave its answer; it
// says in the log and the step summary that the long tests run in the merge
// queue. On every other event it passes only when both jobs succeeded. A
// failure, a cancellation, a skip anywhere else, or a result that reads as
// nothing fails it. The job and its step both read always(), so a run cancelled
// midway reads as failed rather than as a job whose skipped steps conclude
// success.
//
// It reads each of the suite job's test steps too, since a job whose test steps
// were skipped still succeeds: each must read success on every event but a pull
// request, and skipped on one. The tests that hold the workflow's conditions run
// inside those steps.
func TestUbuntuCheckFailsUnlessBothJobsSucceeded(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	job, ok := workflowJobBlock(workflow, ubuntuCheckJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job, which reports the required check (ubuntu-latest)", ubuntuCheckJob)
	}
	for key, want := range map[string]string{
		"name":    "check (ubuntu-latest)",
		"needs":   "[changes, " + ubuntuSuiteJob + ", " + ubuntuLoopJob + "]",
		"if":      "always()",
		"runs-on": "ubuntu-latest",
	} {
		if got, _ := jobKey(job, key); got != want {
			t.Errorf("the %s job's %s is %q; want %q", ubuntuCheckJob, key, got, want)
		}
	}
	if queue := mergeQueueResponseTimeout(t, root); jobTimeoutMinutes(t, "ci.yml job "+ubuntuCheckJob, job) > queue-checkUbuntuCeilingMinutes*time.Minute {
		t.Errorf("the %s job's timeout-minutes leaves it no room after the jobs it needs under the "+
			"merge queue's %s cap", ubuntuCheckJob, queue)
	}
	perms, _ := regexpFirst(job+"\n", `(?m)^    permissions:\n((?:      .*\n)+)`)
	if perms != "      contents: read\n" {
		t.Errorf("the %s job's permissions are %q; want contents: read and nothing else, which lists the "+
			"merge queue's refs", ubuntuCheckJob, perms)
	}
	if n := len(jobSteps(job)); n != 2 {
		t.Fatalf("the %s job has %d steps; want the one that reads the merge queue's refs and the one "+
			"that reads both jobs' results", ubuntuCheckJob, n)
	}

	suiteJob, ok := workflowJobBlock(workflow, ubuntuSuiteJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job", ubuntuSuiteJob)
	}
	outputs, _ := regexpFirst(suiteJob+"\n", `(?m)^    outputs:\n((?:      .*\n)+)`)
	for _, ts := range ubuntuTestSteps {
		if want := "      " + ts.id + ": ${{ steps." + ts.id + ".outcome }}\n"; !strings.Contains(outputs, want) {
			t.Errorf("the %s job exports no outcome of %q: its outputs are %q", ubuntuSuiteJob, ts.name, outputs)
		}
		var ids []string
		for _, step := range jobSteps(suiteJob) {
			if step.label != ts.name {
				continue
			}
			id, _ := regexpFirst(step.body, `(?m)^        id: (\S+)\s*$`)
			ids = append(ids, id)
		}
		if len(ids) != 1 || ids[0] != ts.id {
			t.Errorf("the %s job's %q carries ids %q; want one step with id %s", ubuntuSuiteJob, ts.name, ids, ts.id)
		}
	}

	queueStep := checkStep(t, workflow, "Leave a queue entry's commit to the queue's run")
	if id, _ := regexpFirst(queueStep.body, `(?m)^        id: (\S+)\s*$`); id != "queue" {
		t.Errorf("the %s job's queue step carries id %q; want queue", ubuntuCheckJob, id)
	}
	step := checkStep(t, workflow, "Require both Linux test jobs' success")
	if step.cond != "always()" {
		t.Errorf("the %s job's step reads `if: %s`; want always(): a step skipped on a cancelled run leaves "+
			"a job that concludes success", ubuntuCheckJob, step.cond)
	}
	if step.uses != "" {
		t.Errorf("the %s job's step uses %s; it reads two results and takes no action", ubuntuCheckJob, step.uses)
	}
	script := step.script()
	if m := toolchainCommandRe.FindString(script); m != "" {
		t.Errorf("the %s job's step runs %q; it runs nothing but its verdict", ubuntuCheckJob, strings.TrimSpace(m))
	}
	if strings.Contains(script, "${{") {
		t.Errorf("the %s job's step interpolates an expression inside run:; pass values through env", ubuntuCheckJob)
	}
	env := map[string]string{
		"EVENT_NAME":    "${{ github.event_name }}",
		"INERT":         "${{ needs.changes.outputs.inert }}",
		"SUITE_RESULT":  "${{ needs." + ubuntuSuiteJob + ".result }}",
		"LOOP_RESULT":   "${{ needs." + ubuntuLoopJob + ".result }}",
		"QUEUE_OUTCOME": "${{ steps.queue.outcome }}",
	}
	for _, ts := range ubuntuTestSteps {
		env[ts.env] = "${{ needs." + ubuntuSuiteJob + ".outputs." + ts.id + " }}"
	}
	for key, want := range env {
		if got, _ := regexpFirst(step.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
			t.Errorf("the %s job's step: %s is %q; want %q", ubuntuCheckJob, key, got, want)
		}
	}

	results := []string{"success", "failure", "cancelled", "skipped", "", "neutral"}
	// asMeant is what a test step reads on the event when the workflow is as
	// meant, and loopAsMeant what the loop job reads.
	asMeant := func(event string) string {
		if event == "pull_request" {
			return "skipped"
		}
		return "success"
	}
	judge := func(t *testing.T, event, inert, suite, loop string, outcomes []string, want bool) {
		t.Helper()
		stoodDown := event == "pull_request"
		summary := filepath.Join(t.TempDir(), "summary")
		// The flags the runner gives bash for a step that names no shell.
		cmd := exec.Command("bash", "-e", "-c", script)
		cmd.Env = append(os.Environ(), "EVENT_NAME="+event, "INERT="+inert,
			"SUITE_RESULT="+suite, "LOOP_RESULT="+loop, "GITHUB_STEP_SUMMARY="+summary)
		// The queue step runs on a pull request alone.
		queueStepRead := "skipped"
		if stoodDown {
			queueStepRead = "success"
		}
		cmd.Env = append(cmd.Env, "QUEUE_OUTCOME="+queueStepRead)
		for i, ts := range ubuntuTestSteps {
			cmd.Env = append(cmd.Env, ts.env+"="+outcomes[i])
		}
		out, err := cmd.CombinedOutput()
		if pass := err == nil; pass != want {
			t.Errorf("exit %v on %s with inert=%q, suite %q, loop %q and test steps %q; want pass=%v:\n%s",
				err, event, inert, suite, loop, outcomes, want, out)
		}
		if !want && !strings.Contains(string(out), "::error") {
			t.Errorf("a refusal says nothing on the log:\n%s", out)
		}
		written, _ := os.ReadFile(summary)
		if want && stoodDown {
			for _, says := range []string{"stood down", "merge queue", "before anything lands"} {
				if !strings.Contains(string(out), says) || !strings.Contains(string(written), says) {
					t.Errorf("the pull-request pass does not say %q in both the log and the summary:\n%s\nsummary:\n%s",
						says, out, written)
				}
			}
		} else if len(written) != 0 {
			t.Errorf("a %s run with pass=%v wrote a step summary; only a passing pull request "+
				"stands anything down:\n%s", event, want, written)
		}
	}
	// A refused queue entry's commit is told nothing reassuring; the step's own
	// verdict is unchanged, and the queue step has already failed the job.
	t.Run("pull_request/queue=failure", func(t *testing.T) {
		summary := filepath.Join(t.TempDir(), "summary")
		cmd := exec.Command("bash", "-e", "-c", script)
		cmd.Env = append(os.Environ(), "EVENT_NAME=pull_request", "INERT=false", "SUITE_RESULT=success",
			"LOOP_RESULT=skipped", "QUEUE_OUTCOME=failure", "GITHUB_STEP_SUMMARY="+summary)
		for _, ts := range ubuntuTestSteps {
			cmd.Env = append(cmd.Env, ts.env+"=skipped")
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("exit %v; want the results step's own verdict unchanged:\n%s", err, out)
		}
		if written, _ := os.ReadFile(summary); len(written) != 0 || strings.Contains(string(out), "::notice") {
			t.Errorf("a refused commit was still told the check covers it:\n%s\nsummary:\n%s", out, written)
		}
	})
	for _, event := range workflowTriggers(workflow) {
		ran := []string{asMeant(event), asMeant(event), asMeant(event)}
		for _, inert := range []string{"true", "false", ""} {
			for _, suite := range results {
				for _, loop := range results {
					t.Run(fmt.Sprintf("%s/inert=%s/suite=%s/loop=%s", event, inert, suite, loop), func(t *testing.T) {
						want := suite == "success" && loop == "success"
						if event == "pull_request" {
							want = suite == "success" && loop == "skipped" && inert != ""
						}
						judge(t, event, inert, suite, loop, ran, want)
					})
				}
			}
		}
		for i, ts := range ubuntuTestSteps {
			for _, outcome := range results {
				t.Run(fmt.Sprintf("%s/%s=%s", event, ts.id, outcome), func(t *testing.T) {
					outcomes := append([]string(nil), ran...)
					outcomes[i] = outcome
					judge(t, event, "false", "success", asMeant(event), outcomes, outcome == asMeant(event))
				})
			}
		}
	}
}

// TestAQueueEntrysCommitIsJudgedByTheQueuesRun holds that a queue entry's
// commit is judged by the queue's run: on a pull request whose head is the head
// of a merge-queue entry the check job fails, as it does when those refs cannot
// be read.
func TestAQueueEntrysCommitIsJudgedByTheQueuesRun(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	step := checkStep(t, workflow, "Leave a queue entry's commit to the queue's run")
	for _, event := range workflowTriggers(workflow) {
		// always(), so a cancelled run does not skip it.
		run, err := actionsexpr.EvalIf(step.cond, map[string]any{
			"github.event_name": event,
			"always()":          true,
			"success()":         false,
			"failure()":         false,
			"cancelled()":       true,
		})
		if err != nil {
			t.Fatalf("cannot evaluate the step's if %q: %v", step.cond, err)
		}
		if want := event == "pull_request"; run != want {
			t.Errorf("the step's if %q runs it=%v on a cancelled %s run; want %v", step.cond, run, event, want)
		}
	}
	for key, want := range map[string]string{
		"GH_TOKEN": "${{ github.token }}",
		"HEAD_SHA": "${{ github.event.pull_request.head.sha }}",
	} {
		if got, _ := regexpFirst(step.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
			t.Errorf("the step's %s is %q; want %q", key, got, want)
		}
	}
	if step.uses != "" {
		t.Errorf("the step uses %s; it makes one read and takes no action", step.uses)
	}
	script := step.script()
	if strings.Contains(script, "${{") {
		t.Error("the step interpolates an expression inside run:; pass values through env")
	}

	const head = "1111111111111111111111111111111111111111"
	const other = "2222222222222222222222222222222222222222"
	const list = "api --paginate repos/o/r/git/matching-refs/heads/gh-readonly-queue/ --jq .[].object.sha"
	for _, c := range []struct {
		name, head, gh string
		want           bool
		says           string
	}{
		{name: "no entry is queued", head: head, gh: "exit 0", want: true},
		{name: "other entries are queued", head: head, gh: "echo " + other, want: true},
		{name: "the head is a queued entry's", head: head, gh: "echo " + other + "; echo " + head,
			says: "judged by the queue's run"},
		{name: "the list cannot be read", head: head, gh: "exit 1", says: "could not be read"},
		{name: "the list is cut short", head: head, gh: "echo " + other + "; exit 1", says: "could not be read"},
		{name: "the event names no head", head: "", gh: "exit 0", says: "names no head commit"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, bin := t.TempDir(), t.TempDir()
			fakeTool(t, bin, "gh", "echo \"$*\" >>called\n"+c.gh+"\n")
			out, code := runScript(t, "set -e\n"+script, dir, bin, map[string]string{
				"GH_TOKEN": "fake", "HEAD_SHA": c.head, "GITHUB_REPOSITORY": "o/r",
			})
			if pass := code == 0; pass != c.want {
				t.Fatalf("exit %d; want pass=%v:\n%s", code, c.want, out)
			}
			if !c.want && (!strings.Contains(out, "::error") || !strings.Contains(out, c.says)) {
				t.Errorf("the refusal does not say %q:\n%s", c.says, out)
			}
			if c.head != "" {
				if got := strings.TrimSpace(readRepoFile(t, dir, "called")); got != list {
					t.Errorf("the step asked gh for %q; want %q", got, list)
				}
			}
		})
	}
}
