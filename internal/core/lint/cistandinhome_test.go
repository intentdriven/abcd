package lint_test

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The check's steps start go test without the load gate, which is what gives a
// gated go test its stand-in home, so each sets it itself
// (iss-2612232316506102): HOME a folder nobody can make, git told to make up no
// name, and Go's own folders pinned by an earlier step of the same job.
func TestCIGoTestStepsRunUnderTheStandInHome(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	_, jobs, ok := strings.Cut(workflow, "\njobs:\n")
	if !ok {
		t.Fatal("ci.yml has no jobs: key")
	}
	held := 0
	for _, m := range regexp.MustCompile(`(?m)^  ([A-Za-z0-9_-]+):\s*$`).FindAllStringSubmatch(jobs, -1) {
		job, ok := workflowJobBlock(workflow, m[1])
		if !ok {
			t.Fatalf("job %s was not found again", m[1])
		}
		pinned := false
		for _, s := range jobSteps(job) {
			if strings.Contains(s.script(), "GITHUB_ENV") && strings.Contains(s.script(), "GOCACHE GOMODCACHE GOPATH GOENV") {
				pinned = true
			}
			passes := goTestPasses([]jobStep{s})
			if len(passes) == 0 && !strings.HasPrefix(s.script(), "go test ") {
				continue
			}
			held++
			if !pinned {
				t.Errorf("%s, step %q: no earlier step of the job pins Go's folders", m[1], s.label)
			}
			for _, want := range []string{
				"\n          HOME: /a-test-must-set-its-own-HOME\n",
				"\n          GIT_CONFIG_COUNT: \"1\"\n",
				"\n          GIT_CONFIG_KEY_0: user.useConfigOnly\n",
				"\n          GIT_CONFIG_VALUE_0: \"true\"\n",
			} {
				if !strings.Contains(s.body, want) {
					t.Errorf("%s, step %q: its env lacks %q", m[1], s.label, strings.TrimSpace(want))
				}
			}
		}
	}
	if held != 4 {
		t.Errorf("held %d steps that start go test, want 4: a step added or gone is one to look at", held)
	}
}
