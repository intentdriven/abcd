package lint_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A release goes out only where no test on the runners it rests on could write
// the settings in the home folder (iss-2612241040255608). The release requires
// the merge queue's check and smoke on the released commit, and a pass of every
// macOS shard, so every step of those jobs that runs tests, but realWallStep,
// is started through cmd/write-proof, which raises the wall, proves it from inside and only then
// becomes the step's own shell.

// walled is what a step under the wall's shell starts with.
const walled = "go run ./cmd/write-proof -around -try-missing -- "

// runsTestsRe finds a line of a step's script that starts tests: go test, one of
// abcd's own test runners, or a make target whose recipe or prerequisites test.
var runsTestsRe = regexp.MustCompile(`(?m)\bgo( -C \S+)? test\b|\bcmd/(check-tests|precheck-audits)\b|` +
	`\bmake\b[^\n;&|]*[ \t](test|smoke|evals-cold-reading|preflight|preflight-stages|preflight-wall-tests|` +
	`real-wall-tests|preflight-records|precheck|fence)([ \t;&|)]|$)`)

// realWallStep is the one step that runs tests outside the wall: inside one,
// the tests of the true sandbox can only skip.
const realWallStep = "Test (real wall, macOS)"

// wallShellRe is a step's own shell key, under the wall. A script's lines are
// indented further, so a shell named inside one is not read as the step's.
var wallShellRe = regexp.MustCompile(`(?m)^(      - |        )shell: ` + regexp.QuoteMeta(walled))

// releaseWorkflows are the workflows a release runs, whose test steps the wall
// is around.
var releaseWorkflows = []string{".github/workflows/ci.yml", macOSSuiteWorkflow, ".github/workflows/release.yml", ".github/workflows/auto-release.yml"}

type testingStep struct {
	job, label string
	walled     bool
}

// testingSteps reads the steps of workflow whose script starts tests.
func testingSteps(workflow string) []testingStep {
	var out []testingStep
	for _, id := range workflowJobIDs(workflow) {
		job, _ := workflowJobBlock(workflow, id)
		for _, step := range jobSteps(job) {
			if runsTestsRe.MatchString(step.script()) {
				out = append(out, testingStep{job: id, label: step.label, walled: wallShellRe.MatchString(step.body)})
			}
		}
	}
	return out
}

func TestEveryStepThatRunsTestsIsUnderTheWall(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	held := map[string]int{}
	for _, file := range releaseWorkflows {
		for _, step := range testingSteps(readRepoFile(t, root, file)) {
			if file == macOSSuiteWorkflow && step.label == realWallStep {
				if step.walled {
					t.Errorf("%s job %s: %q is under the wall, where its tests can only skip", file, step.job, step.label)
				}
				continue
			}
			held[step.job]++
			if !step.walled {
				t.Errorf("%s job %s: step %q runs tests with no wall: give it a shell that starts %q", file, step.job, step.label, walled)
			}
		}
	}
	// The jobs the release rests on, and the eval lane beside them.
	for job, steps := range map[string]int{
		"ubuntu-suite": 3, "ubuntu-loop-race": 1, "smoke": 1, "cold-reading-evals": 1, "shard": 2,
	} {
		if held[job] != steps {
			t.Errorf("job %s: %d steps that run tests were read, want %d: a step added or gone is one to look at", job, held[job], steps)
		}
		delete(held, job)
	}
	if len(held) != 0 {
		t.Errorf("tests also run in %v, which this test does not name", held)
	}
}

// TestAPlantedStepThatTestsWithNoWallIsSeen: each way a step can start tests is
// read, and only the step's own shell counts as the wall.
func TestAPlantedStepThatTestsWithNoWallIsSeen(t *testing.T) {
	planted := func(step string) []testingStep {
		return testingSteps("on: push\njobs:\n  planted:\n    steps:\n      - name: planted\n" + step)
	}
	for kind, step := range map[string]string{
		"go test":                           "        run: go test ./...\n",
		"go test in a folder":               "        run: go -C sub test ./...\n",
		"go test in a block":                "        run: |\n          set -e\n          go test ./...\n",
		"make test":                         "        run: make test\n",
		"make with a flag":                  "        run: make -j4 smoke\n",
		"make and another":                  "        run: make test && echo done\n",
		"the preflight":                     "        run: make preflight\n",
		"the preflight stages":              "        run: make preflight-stages\n",
		"the records preflight":             "        run: make preflight-records\n",
		"the precheck":                      "        run: make precheck\n",
		"the sandbox tests":                 "        run: make preflight-wall-tests\n",
		"the fenced lane":                   "        run: make fence\n",
		"check-tests":                       "        run: go run ./cmd/check-tests race ./run.sh\n",
		"precheck-audits":                   "        run: go run ./cmd/precheck-audits -gated\n",
		"the wall only named in the script": "        run: |\n          echo 'shell: " + walled + "'\n          go test ./...\n",
	} {
		if got := planted(step); len(got) != 1 || got[0].walled {
			t.Errorf("%s: read as %v, want one step with no wall", kind, got)
		}
	}
	if got := planted("        shell: " + walled + "bash {0}\n        run: make test\n"); len(got) != 1 || !got[0].walled {
		t.Errorf("a step under the wall is read as %v", got)
	}
	for _, step := range []string{"        run: make fmt-check\n", "        run: make build VERSION=v1\n", "        run: make preflight-write-proof\n"} {
		if got := planted(step); len(got) != 0 {
			t.Errorf("%q is read as running tests", step)
		}
	}
}

// TestTheTrueSandboxIsStillTriedOnTheForgesMac: the wall around the shard would leave
// the tests of the sandbox itself to skip, so one step runs them outside it,
// where each must start it. The target it names is the preflight's own, so the
// two run the same tests.
func TestTheTrueSandboxIsStillTriedOnTheForgesMac(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if !strings.Contains(readRepoFile(t, root, "Makefile"), "\nreal-wall-tests: preflight-wall-tests\n") {
		t.Error("make real-wall-tests does not run what preflight-wall-tests runs")
	}
	job, ok := workflowJobBlock(readRepoFile(t, root, macOSSuiteWorkflow), "shard")
	if !ok {
		t.Fatal("no shard job")
	}
	for _, step := range jobSteps(job) {
		if step.label != realWallStep {
			continue
		}
		for _, want := range []string{"if: inputs.shard == 1\n", "shell: " + watchdogBash, "run: make real-wall-tests\n"} {
			if !strings.Contains(step.body+"\n", want) {
				t.Errorf("%q lacks %q:\n%s", realWallStep, want, step.body)
			}
		}
		return
	}
	t.Errorf("no %q step", realWallStep)
}

// TestTheStepsCachesAreAFolderOfTheirOwn: the wall leaves a home's cache folder
// refused but for the one the test steps are told to use, so no tool's settings
// below it become writable.
func TestTheStepsCachesAreAFolderOfTheirOwn(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	want := `echo "XDG_CACHE_HOME=$HOME/.cache/abcd-ci" >>"$GITHUB_ENV"`
	if got := strings.Count(workflow, want); got != 2 {
		t.Errorf("ci.yml pins the steps' cache folder %d times as %s, want 2", got, want)
	}
}

// TestAManagedRepositorysWorkflowsNameNoProof: the program is abcd's own, so no
// workflow the scaffold renders elsewhere may start it.
func TestAManagedRepositorysWorkflowsNameNoProof(t *testing.T) {
	root := filepath.Join("..", "..", "..", "internal", "core", "launch", "scaffold", "templates")
	read := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		read++
		if strings.Contains(string(raw), "cmd/write-proof") {
			t.Errorf("%s names cmd/write-proof, which a managed repository has not", path)
		}
		return err
	})
	if err != nil || read == 0 {
		t.Fatalf("the templates were not read: %d, %v", read, err)
	}
}
