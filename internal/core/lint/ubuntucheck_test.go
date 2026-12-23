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
func TestUbuntuCheckFailsUnlessBothJobsSucceeded(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	job, ok := workflowJobBlock(workflow, ubuntuCheckJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job, which reports the required check (ubuntu-latest)", ubuntuCheckJob)
	}
	for key, want := range map[string]string{
		"name":        "check (ubuntu-latest)",
		"needs":       "[changes, " + ubuntuSuiteJob + ", " + ubuntuLoopJob + "]",
		"if":          "always()",
		"runs-on":     "ubuntu-latest",
		"permissions": "{}",
	} {
		if got, _ := jobKey(job, key); got != want {
			t.Errorf("the %s job's %s is %q; want %q", ubuntuCheckJob, key, got, want)
		}
	}
	if queue := mergeQueueResponseTimeout(t, root); jobTimeoutMinutes(t, "ci.yml job "+ubuntuCheckJob, job) > queue-checkUbuntuCeilingMinutes*time.Minute {
		t.Errorf("the %s job's timeout-minutes leaves it no room after the jobs it needs under the "+
			"merge queue's %s cap", ubuntuCheckJob, queue)
	}
	steps := jobSteps(job)
	if len(steps) != 1 {
		t.Fatalf("the %s job has %d steps; want the one that reads both jobs' results", ubuntuCheckJob, len(steps))
	}
	step := steps[0]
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
	for key, want := range map[string]string{
		"EVENT_NAME":   "${{ github.event_name }}",
		"INERT":        "${{ needs.changes.outputs.inert }}",
		"SUITE_RESULT": "${{ needs." + ubuntuSuiteJob + ".result }}",
		"LOOP_RESULT":  "${{ needs." + ubuntuLoopJob + ".result }}",
	} {
		if got, _ := regexpFirst(step.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
			t.Errorf("the %s job's step: %s is %q; want %q", ubuntuCheckJob, key, got, want)
		}
	}

	results := []string{"success", "failure", "cancelled", "skipped", "", "neutral"}
	for _, event := range workflowTriggers(workflow) {
		for _, inert := range []string{"true", "false", ""} {
			for _, suite := range results {
				for _, loop := range results {
					t.Run(fmt.Sprintf("%s/inert=%s/suite=%s/loop=%s", event, inert, suite, loop), func(t *testing.T) {
						stoodDown := event == "pull_request"
						want := suite == "success" && loop == "success"
						if stoodDown {
							want = suite == "success" && loop == "skipped" && inert != ""
						}
						summary := filepath.Join(t.TempDir(), "summary")
						// The flags the runner gives bash for a step that names no shell.
						cmd := exec.Command("bash", "-e", "-c", script)
						cmd.Env = append(os.Environ(), "EVENT_NAME="+event, "INERT="+inert,
							"SUITE_RESULT="+suite, "LOOP_RESULT="+loop, "GITHUB_STEP_SUMMARY="+summary)
						out, err := cmd.CombinedOutput()
						if pass := err == nil; pass != want {
							t.Errorf("exit %v on %s with inert=%q, suite %q and loop %q; want pass=%v:\n%s",
								err, event, inert, suite, loop, want, out)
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
					})
				}
			}
		}
	}
}
