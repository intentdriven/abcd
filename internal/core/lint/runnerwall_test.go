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
// macOS shard, so every step of those jobs that runs tests is started through
// cmd/write-proof, which raises the wall, proves it from inside and only then
// becomes the step's own shell.

// walled is what a step under the wall's shell starts with.
const walled = "go run ./cmd/write-proof -around -try-missing -- "

// runsTestsRe finds a step's line that starts tests.
var runsTestsRe = regexp.MustCompile(`\bgo test\b|\bmake (smoke|evals-cold-reading|real-wall-tests)\b`)

// realWallStep is the one step that runs tests outside the wall: inside one,
// the tests of the true sandbox can only skip.
const realWallStep = "Test (real wall, macOS)"

func TestEveryStepThatRunsTestsIsUnderTheWall(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	held := map[string]int{}
	for _, file := range []string{".github/workflows/ci.yml", macOSSuiteWorkflow} {
		workflow := readRepoFile(t, root, file)
		for _, id := range workflowJobIDs(workflow) {
			job, _ := workflowJobBlock(workflow, id)
			for _, step := range jobSteps(job) {
				if !runsTestsRe.MatchString(step.script()) {
					continue
				}
				under := strings.Contains(step.body, "shell: "+walled)
				if step.label == realWallStep {
					if under {
						t.Errorf("%s job %s: %q is under the wall, where its tests can only skip", file, id, step.label)
					}
					continue
				}
				held[id]++
				if !under {
					t.Errorf("%s job %s: step %q runs tests with no wall: give it a shell that starts %q", file, id, step.label, walled)
				}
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
