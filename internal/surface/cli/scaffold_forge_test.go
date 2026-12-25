package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// scriptedGH puts a `gh` on PATH that runs the shell text body, so no test
// reaches a forge.
func scriptedGH(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// At the front door, `launch
// scaffold` asks the forge for the default branch, names the workflow its
// releases do not start and says the build job is empty, in text and in --json.
func TestLaunchScaffoldAsksTheForgeAndNamesWhatItsReleasesDoNotStart(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	hermeticEnv(t)
	r := binaryShipFixture(t)
	r.Git("remote", "add", "origin", "https://github.com/example-org/example-repo.git")
	r.Write(".github/workflows/publish.yml", "on:\n  release:\n    types: [published]\njobs: {}\n")
	r.Commit("a workflow that publishes on a release")
	r.Git("checkout", "-q", "-b", "feature/x")

	scriptedGH(t, "exit 1")
	out, err := shipIn(t, r, "launch", "scaffold")
	if err != nil {
		t.Fatalf("scaffold: %v\n%s", err, out)
	}
	for _, want := range []string{"branch feature/x", "is a guess", "git remote set-head origin --auto",
		"do not start publish.yml", "`workflow_run` of `auto-release`, `types: [completed]`",
		"a new release exists", "check out the new tag", "github.event.workflow_run.event == 'push'",
		"on the default branch (`github.event.workflow_run.head_branch == 'feature/x'`)",
		"never check out that run's own commit", "`if: startsWith(github.ref, 'refs/tags/')` is skipped",
		"abcd-release-gate.yml: its build job is empty"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the scaffold report does not say %q:\n%s", want, out)
		}
	}

	scriptedGH(t, `printf '%s' '{"default_branch":"trunk"}'`)
	out, err = shipIn(t, r, "launch", "scaffold", "--confirm", "--json")
	if err != nil {
		t.Fatalf("scaffold --json: %v\n%s", err, out)
	}
	var got struct {
		DefaultBranch string   `json:"default_branch"`
		BranchNote    string   `json:"branch_note"`
		NotStarted    []string `json:"not_started_workflows"`
		EmptyBuildJob string   `json:"empty_build_job"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if got.DefaultBranch != "trunk" || got.BranchNote != "" {
		t.Errorf("with the forge naming trunk: branch %q, note %q", got.DefaultBranch, got.BranchNote)
	}
	if !slices.Equal(got.NotStarted, []string{"publish.yml"}) || got.EmptyBuildJob != ".github/workflows/abcd-release-gate.yml" {
		t.Errorf("--json: not_started_workflows %v, empty_build_job %q", got.NotStarted, got.EmptyBuildJob)
	}
	// A release workflow of the project's own beside abcd's auto-release.yml:
	// the report says what each choice needs.
	r.Write(".github/workflows/release.yml", "on:\n  push:\n    tags: ['v*']\njobs: {}\n")
	out, err = shipIn(t, r, "launch", "scaffold", "--confirm")
	if err != nil {
		t.Fatalf("scaffold beside an own release.yml: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "has to go") {
		t.Errorf("the left-over report says the pair cannot stay:\n%s", out)
	}
	// The left-over release.yml is given the two choices alone, not the advice
	// to follow auto-release as well.
	if !strings.Contains(string(out), "do not start publish.yml\n") {
		t.Errorf("the left-over release.yml is also told to follow auto-release:\n%s", out)
	}
	for _, want := range []string{"choose one, so that only one of them makes the release",
		"github.event.workflow_run.head_branch == 'trunk'",
		"delete auto-release.yml, and from then on tag each merged version yourself",
		"move your build out of release.yml", "`abcd launch scaffold --confirm`, which writes",
		"the build job of .github/workflows/abcd-release-gate.yml"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the left-over report does not say %q:\n%s", want, out)
		}
	}
}
