package lint_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A change that makes one package's race tests much slower passes, and the runs
// after it meet the job's cap (iss-2612281623599846). So each Linux test job
// keeps what its race step's go test printed, and a step after it compares each
// package's time with the committed reference (cmd/ci-race-times), in the job
// that ran them: the merge queue's run is the first place the times exist, and
// a failed step there stops the merge.

const (
	raceTimesStep = "Race times against the reference"
	// raceTimesLog is where the race step leaves what go test printed, one
	// runner per job.
	raceTimesLog = `"$RUNNER_TEMP/race-times.log"`
)

var raceTimesJobs = []struct{ job, race string }{
	{ubuntuSuiteJob, ubuntuRaceStep},
	{ubuntuLoopJob, ubuntuLoopRaceStep},
}

// namedStep returns the job's one step of that name and its place among the
// job's steps.
func namedStep(t *testing.T, workflow, job, name string) (jobStep, int) {
	t.Helper()
	block, ok := workflowJobBlock(workflow, job)
	if !ok {
		t.Fatalf("ci.yml defines no %s job", job)
	}
	var found []jobStep
	at := 0
	for i, s := range jobSteps(block) {
		if s.label == name {
			found, at = append(found, s), i
		}
	}
	if len(found) != 1 {
		t.Fatalf("the %s job has %d steps named %q; want one", job, len(found), name)
	}
	return found[0], at
}

// Keeping the output hides nothing: the go test line's status is the step's,
// what it printed reaches the job's log and the file, and go test stays a child
// of the step's shell, where the job clock's watchdog looks for it to have the
// test binaries dump their goroutines.
func TestTheRaceStepsKeepWhatGoTestPrinted(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	for _, j := range raceTimesJobs {
		race, _ := namedStep(t, workflow, j.job, j.race)
		if id, _ := regexpFirst(race.body, `(?m)^        id: (\S+)\s*$`); id != "race" {
			t.Errorf("the %s job's race step carries id %q; want race, which the times step reads", j.job, id)
		}
		if !strings.Contains(race.script(), " | tee "+raceTimesLog) {
			t.Errorf("the %s job's race step does not keep go test's output in %s:\n%s", j.job, raceTimesLog, race.script())
			continue
		}
		for _, status := range []string{"0", "1"} {
			dir, bin := t.TempDir(), t.TempDir()
			fakeTool(t, bin, "go", `if [ "$1" = list ]; then echo "$2"; echo other; exit 0; fi
echo "$PPID" >"$SEEN/parent"
echo "ok  	example/pkg	1.000s"
exit "$STATUS"
`)
			script := filepath.Join(dir, "step.sh")
			if err := os.WriteFile(script, []byte("echo $$ >\"$SEEN/shell\"\n"+race.script()+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RUNNER_TEMP="+dir, "SEEN="+dir, "STATUS="+status)
			out, err := cmd.Output()
			if passed := err == nil; passed != (status == "0") {
				t.Errorf("the %s job's race step with go test exiting %s: %v; want the step to end as go test did", j.job, status, err)
			}
			want := "ok  \texample/pkg\t1.000s\n"
			if string(out) != want {
				t.Errorf("the %s job's race step printed %q; want go test's %q", j.job, out, want)
			}
			if kept := readRepoFile(t, dir, "race-times.log"); kept != want {
				t.Errorf("the %s job's race step kept %q; want %q", j.job, kept, want)
			}
			if shell, parent := readRepoFile(t, dir, "shell"), readRepoFile(t, dir, "parent"); shell != parent {
				t.Errorf("the %s job's race step runs go test under process %s, not the step's shell %s; the "+
					"watchdog finds go test among the shell's children alone", j.job, strings.TrimSpace(parent), strings.TrimSpace(shell))
			}
		}
	}
}

// The comparison follows the race step in both jobs, runs however it ended and
// on every event, so that it says when it compared nothing, fails the job when
// the command does, and takes its values from the environment.
func TestEachRaceJobComparesItsTimes(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	for _, j := range raceTimesJobs {
		_, raceAt := namedStep(t, workflow, j.job, j.race)
		step, at := namedStep(t, workflow, j.job, raceTimesStep)
		if at <= raceAt {
			t.Errorf("the %s job compares its times before it runs the race tests", j.job)
		}
		if step.cond != "always()" {
			t.Errorf("the %s job's times step reads `if: %s`; want always(): it is skipped on no run, and says "+
				"itself when there is nothing to compare", j.job, step.cond)
		}
		if strings.Contains(step.body, "continue-on-error") {
			t.Errorf("the %s job's times step may not fail the job; it stops nothing then", j.job)
		}
		if strings.Contains(step.body, "GH_TOKEN") || step.uses != "" {
			t.Errorf("the %s job's times step takes a token or an action; it reads two files", j.job)
		}
		if got, _ := regexpFirst(step.body, `(?m)^\s+RACE_OUTCOME: (.+?)\s*$`); got != "${{ steps.race.outcome }}" {
			t.Errorf("the %s job's times step: RACE_OUTCOME is %q; want the race step's outcome", j.job, got)
		}
		script := step.script()
		if strings.Contains(script, "${{") {
			t.Errorf("the %s job's times step interpolates an expression inside run:; pass values through env", j.job)
		}
		for _, status := range []int{0, 1} {
			dir, bin := t.TempDir(), t.TempDir()
			fakeTool(t, bin, "go", `printf '%s\n' "$@" >args
exit "$STATUS"
`)
			out, code := runScript(t, "set -eo pipefail\n"+script, dir, bin, map[string]string{
				"RUNNER_TEMP": "/a runner's temp", "RACE_OUTCOME": "success", "GITHUB_RUN_ID": "521",
				"STATUS": []string{"0", "1"}[status],
			})
			if code != status {
				t.Errorf("the %s job's times step exits %d when the command exits %d:\n%s", j.job, code, status, out)
			}
			want := []string{"run", "./cmd/ci-race-times", "-job", j.job, "-log", "/a runner's temp/race-times.log",
				"-ran", "success", "-run-id", "521"}
			if got := strings.Split(strings.TrimSuffix(readRepoFile(t, dir, "args"), "\n"), "\n"); !equalStrings(got, want) {
				t.Errorf("the %s job's times step runs go %q; want go %q", j.job, got, want)
			}
		}
	}
}

func equalStrings(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") }
