package scaffold

// What the scaffold says and writes in a project that is not abcd's: the default
// branch it releases from, the workflows its releases do not start, and the
// words above the secrets line.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/gittest"
)

// projectKind is one of the four kinds of project the scaffold gives different
// files: a declared kind, and a release workflow of its own if it keeps one.
type projectKind struct{ name, kind, own string }

var projectKinds = []projectKind{
	{name: "plugin", kind: "plugin"},
	{name: "application without a release workflow", kind: "application"},
	{name: "application with release.yml", kind: "application", own: "release.yml"},
	{name: "application with release.yaml", kind: "application", own: "release.yaml"},
}

const ownRelease = "name: release\non:\n  push:\n    tags: ['v*']\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: make\n"

// projectOfKind is a project of kind k with branch checked out and no
// origin/HEAD.
func projectOfKind(t *testing.T, k projectKind, branch string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/x\n\ngo 1.22\n")
	gitInit(t, dir, branch)
	mustWrite(t, filepath.Join(dir, filepath.FromSlash(launch.ArtefactRelPath)), `{"kind": "`+k.kind+`"}`+"\n")
	if k.own != "" {
		mustWrite(t, filepath.Join(dir, ".github", "workflows", k.own), ownRelease)
	}
	return dir
}

// forgeAnswer is a forge that answers name, or fails with err.
type forgeAnswer struct {
	name string
	err  error
}

func (f forgeAnswer) DefaultBranch(context.Context) (string, error) { return f.name, f.err }

// The checked-out branch is no default branch. The forge
// is asked first, and where nothing names one the report says it is a guess.
func TestScaffoldAsksTheForgeForTheDefaultBranchAndSaysWhenItGuesses(t *testing.T) {
	for _, k := range projectKinds {
		t.Run(k.name, func(t *testing.T) {
			rep, err := Scaffold(Request{RepoRoot: projectOfKind(t, k, "feature/x")})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"feature/x is a guess", "git remote set-head origin --auto", "abcd launch scaffold --confirm",
				"or main where git would not name the branch",
				"commit your changes, then run `abcd launch scaffold --confirm`, which overwrites every file of abcd's edited by hand"} {
				if !strings.Contains(rep.BranchNote, want) {
					t.Errorf("with nothing to name the default branch the note does not say %q: %q", want, rep.BranchNote)
				}
			}

			dir := projectOfKind(t, k, "feature/x")
			rep, err = Scaffold(Request{RepoRoot: dir, Forge: forgeAnswer{name: "trunk"}})
			if err != nil {
				t.Fatal(err)
			}
			if rep.DefaultBranch != "trunk" || rep.BranchNote != "" {
				t.Errorf("with the forge naming trunk: branch %q, note %q", rep.DefaultBranch, rep.BranchNote)
			}
			if k.own == "" {
				auto := readFile(t, filepath.Join(dir, filepath.FromSlash(AutoReleaseYMLPath)))
				if !strings.Contains(auto, "branches: [trunk]") {
					t.Error("auto-release.yml is not triggered by the branch the forge named")
				}
			}

			// A forge that stays silent ends as an error, and the run ends with
			// the checkout's branch.
			silent := forgeAnswer{err: errors.New("gh did not answer within 30s")}
			rep, err = Scaffold(Request{RepoRoot: projectOfKind(t, k, "feature/x"), Forge: silent})
			if err != nil {
				t.Fatal(err)
			}
			if rep.DefaultBranch != "feature/x" || !strings.Contains(rep.BranchNote, "the forge did not answer: gh did not answer within 30s") {
				t.Errorf("with the forge silent: branch %q, note %q", rep.DefaultBranch, rep.BranchNote)
			}

			dir = projectOfKind(t, k, "feature/x")
			mustWrite(t, filepath.Join(dir, ".git", "refs", "remotes", "origin", "HEAD"), "ref: refs/remotes/origin/main\n")
			rep, err = Scaffold(Request{RepoRoot: dir})
			if err != nil {
				t.Fatal(err)
			}
			// The forge gives no answer, so what origin/HEAD records is
			// written, and the report says it was not confirmed.
			if rep.DefaultBranch != "main" {
				t.Errorf("with origin/HEAD naming main: branch %q", rep.DefaultBranch)
			}
			dir = projectOfKind(t, k, "feature/x")
			mustWrite(t, filepath.Join(dir, ".git", "refs", "remotes", "origin", "HEAD"), "ref: refs/remotes/origin/main\n")
			rep, err = Scaffold(Request{RepoRoot: dir, Forge: silent})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"branch main comes from origin/HEAD as last recorded",
				"the forge did not answer: gh did not answer within 30s", "git remote set-head origin --auto"} {
				if !strings.Contains(rep.BranchNote, want) {
					t.Errorf("with the forge silent and origin/HEAD set, the note does not say %q: %q", want, rep.BranchNote)
				}
			}
		})
	}
}

// otherWorkflows are a repository's own workflows, by name: first the ones a
// release made with the built-in token leaves still, then the ones to leave
// unnamed.
var (
	stillWorkflows = map[string]string{
		"publish.yml":    "on:\n  release:\n    types: [published]\njobs: {}\n",
		"packages.yaml":  "on:\n  push:\n    tags: ['v*']\njobs: {}\n",
		"ref-tested.yml": "on: push\njobs:\n  publish:\n    if: startsWith(github.ref, 'refs/tags/v')\n    runs-on: ubuntu-latest\n    steps:\n      - run: make publish\n",
	}
	unnamedWorkflows = map[string]string{
		"pr.yml":      "on:\n  pull_request:\njobs: {}\n",
		"main.yml":    "on:\n  push:\n    branches: [main]\njobs: {}\n",
		"ci.yml":      "on: [push, pull_request]\njobs: {}\n",
		"follows.yml": "on:\n  release:\n    types: [published]\n  workflow_run:\n    workflows: [auto-release]\n    types: [completed]\njobs: {}\n",
	}
)

// A release auto-release.yml makes starts no workflow
// that runs on a published release or a pushed tag, so each is named.
func TestScaffoldNamesTheWorkflowsAutoReleaseDoesNotStart(t *testing.T) {
	writeOthers := func(t *testing.T, dir string) {
		t.Helper()
		for _, set := range []map[string]string{stillWorkflows, unnamedWorkflows} {
			for name, body := range set {
				mustWrite(t, filepath.Join(dir, ".github", "workflows", name), body)
			}
		}
	}
	want := []string{"packages.yaml", "publish.yml", "ref-tested.yml"}
	for _, k := range projectKinds {
		t.Run(k.name, func(t *testing.T) {
			dir := projectOfKind(t, k, "main")
			writeOthers(t, dir)
			rep, err := Scaffold(Request{RepoRoot: dir})
			if err != nil {
				t.Fatal(err)
			}
			named := want
			if k.own != "" {
				// No auto-release.yml is written, so no release is made with
				// the built-in token.
				named = nil
			}
			if !slices.Equal(rep.NotStartedWorkflows, named) {
				t.Errorf("named %v, want %v", rep.NotStartedWorkflows, named)
			}
			// The second run finds the files it wrote and names the same.
			again, err := Scaffold(Request{RepoRoot: dir})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(again.NotStartedWorkflows, named) {
				t.Errorf("the second run named %v, want %v", again.NotStartedWorkflows, named)
			}
		})
	}
	// An older scaffold wrote release.yml and an auto-release.yml that calls
	// it, so the release does start it; the pair is left over.
	t.Run("the pair an older scaffold wrote", func(t *testing.T) {
		dir := projectOfKind(t, projectKinds[2], "main")
		for _, name := range []string{"auto-release.yml", "release.yml"} {
			mustWrite(t, filepath.Join(dir, ".github", "workflows", name),
				readFile(t, filepath.Join("testdata", "old-pair", name)))
		}
		rep, err := Scaffold(Request{RepoRoot: dir})
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.NotStartedWorkflows) != 0 || rep.LeftoverAutoRelease != "release.yml" {
			t.Errorf("named %v, left over beside %q; want none, beside release.yml",
				rep.NotStartedWorkflows, rep.LeftoverAutoRelease)
		}
		writeOthers(t, dir)
		if rep, err = Scaffold(Request{RepoRoot: dir}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(rep.NotStartedWorkflows, want) {
			t.Errorf("beside the pair, named %v, want %v", rep.NotStartedWorkflows, want)
		}
		// The second choice the report offers: with the own release.yml
		// gone, --confirm writes auto-release.yml anew, calling the gate.
		if err := os.Remove(filepath.Join(dir, ".github", "workflows", "release.yml")); err != nil {
			t.Fatal(err)
		}
		if _, err = Scaffold(Request{RepoRoot: dir, Confirm: true}); err != nil {
			t.Fatal(err)
		}
		auto := readFile(t, filepath.Join(dir, filepath.FromSlash(AutoReleaseYMLPath)))
		if !strings.Contains(auto, "uses: ./"+GateWorkflowPath+"\n") {
			t.Error("--confirm did not write auto-release.yml anew")
		}
	})
	// Left over, an auto-release.yml that calls the gate starts no release.yml.
	t.Run("a left-over auto-release.yml that calls the gate", func(t *testing.T) {
		dir := projectOfKind(t, projectKinds[1], "main")
		if _, err := Scaffold(Request{RepoRoot: dir}); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(dir, ".github", "workflows", "release.yml"), ownRelease)
		rep, err := Scaffold(Request{RepoRoot: dir, Confirm: true})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(rep.NotStartedWorkflows, []string{"release.yml"}) || rep.LeftoverAutoRelease != "release.yml" {
			t.Errorf("named %v, left over beside %q; want release.yml in both", rep.NotStartedWorkflows, rep.LeftoverAutoRelease)
		}
	})
	// The calls of an auto-release.yml this run overwrites are gone with it.
	t.Run("a call this run overwrites", func(t *testing.T) {
		dir := projectOfKind(t, projectKinds[0], "main")
		if _, err := Scaffold(Request{RepoRoot: dir}); err != nil {
			t.Fatal(err)
		}
		auto := filepath.Join(dir, filepath.FromSlash(AutoReleaseYMLPath))
		mustWrite(t, auto, readFile(t, auto)+"  publish:\n    uses: ./.github/workflows/publish.yml\n")
		mustWrite(t, filepath.Join(dir, ".github", "workflows", "publish.yml"), stillWorkflows["publish.yml"])
		// Refused, the file stays, and so does its call.
		rep, err := Scaffold(Request{RepoRoot: dir})
		if !errors.Is(err, ErrScaffoldBlocked) || len(rep.NotStartedWorkflows) != 0 {
			t.Errorf("refused: %v, named %v", err, rep.NotStartedWorkflows)
		}
		if rep, err = Scaffold(Request{RepoRoot: dir, Confirm: true}); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(rep.NotStartedWorkflows, []string{"publish.yml"}) {
			t.Errorf("overwritten: named %v, want publish.yml", rep.NotStartedWorkflows)
		}
	})
	// What a hand-written auto-release.yml does is not abcd's to say.
	t.Run("a hand-written auto-release.yml beside an own release.yml", func(t *testing.T) {
		dir := projectOfKind(t, projectKinds[2], "main")
		mustWrite(t, filepath.Join(dir, filepath.FromSlash(AutoReleaseYMLPath)), "name: auto-release\non:\n  push:\n    branches: [main]\njobs: {}\n")
		writeOthers(t, dir)
		rep, err := Scaffold(Request{RepoRoot: dir})
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.NotStartedWorkflows) != 0 || rep.LeftoverAutoRelease != "" {
			t.Errorf("named %v, left over beside %q; want neither", rep.NotStartedWorkflows, rep.LeftoverAutoRelease)
		}
	})
}

// git's reftable format keeps HEAD in no file: .git/HEAD reads
// refs/heads/.invalid, which is no branch of this repository.
func TestScaffoldReadsTheBranchOfAReftableRepository(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	git := func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = gittest.Env(t)
		return cmd.Run()
	}
	if git("init", "-q", "--ref-format=reftable", "-b", "feature/x") != nil {
		t.Skip("this git writes no reftable repository")
	}
	mustWrite(t, filepath.Join(dir, filepath.FromSlash(launch.ArtefactRelPath)), `{"kind": "plugin"}`+"\n")
	rep, err := Scaffold(Request{RepoRoot: dir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.DefaultBranch != "feature/x" {
		t.Errorf("the checked-out branch read as %q", rep.DefaultBranch)
	}
	if err := git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk"); err != nil {
		t.Fatal(err)
	}
	if rep, err = Scaffold(Request{RepoRoot: dir, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if rep.DefaultBranch != "trunk" {
		t.Errorf("origin/HEAD read as %q", rep.DefaultBranch)
	}
}

// The build job abcd writes is empty, and the report and
// the runbook say so wherever the gate is written.
func TestScaffoldSaysTheBuildJobIsEmpty(t *testing.T) {
	for _, k := range projectKinds {
		t.Run(k.name, func(t *testing.T) {
			dir := projectOfKind(t, k, "main")
			rep, err := Scaffold(Request{RepoRoot: dir})
			if err != nil {
				t.Fatal(err)
			}
			gate := GateWorkflowPath
			if k.kind == "plugin" {
				gate = ReleaseYMLPath
			}
			if rep.EmptyBuildJob != gate {
				t.Errorf("the report names %q as having an empty build job, want %q", rep.EmptyBuildJob, gate)
			}
			book := readFile(t, filepath.Join(dir, filepath.FromSlash(RunbookPath)))
			words := []string{"is written empty"}
			if k.own == "" {
				words = append(words, "starts no other workflow", "`workflow_run` of `auto-release`",
					"`types: [completed]`", "a new release exists", "check out the new tag",
					"`github.event.workflow_run.event == 'push'`) on the default branch (`github.event.workflow_run.head_branch == 'main'`)", "never check out that run's own commit",
					"`if: startsWith(github.ref, 'refs/tags/')` is skipped", "zizmor names `workflow_run`")
			}
			if strings.Contains(book, "call it from the build job") {
				t.Error("the runbook says to call a workflow from the build job, which no step can do")
			}
			for _, want := range words {
				if !strings.Contains(strings.Join(strings.Fields(book), " "), want) {
					t.Errorf("the runbook does not say %q:\n%s", want, book)
				}
			}
		})
	}
}

// Another project's workflow keeps the secrets line and
// says nothing of abcd's repository or of which secrets the project has.
func TestScaffoldedSecretsLineSaysNothingOfAbcdsRepository(t *testing.T) {
	for _, k := range projectKinds {
		if k.own != "" {
			continue // written no auto-release.yml
		}
		t.Run(k.name, func(t *testing.T) {
			dir := projectOfKind(t, k, "main")
			if _, err := Scaffold(Request{RepoRoot: dir}); err != nil {
				t.Fatal(err)
			}
			auto := readFile(t, filepath.Join(dir, filepath.FromSlash(AutoReleaseYMLPath)))
			_, after, found := strings.Cut(auto, "ref: ${{ needs.detect.outputs.release_ref }}\n")
			if !found {
				t.Fatal("auto-release.yml does not pass the ref")
			}
			block, _, found := strings.Cut(after, "    secrets: inherit # zizmor: ignore[secrets-inherit]\n")
			if !found {
				t.Fatalf("the secrets line is gone:\n%s", after)
			}
			for _, banned := range []string{"site.yml", "TestRelease", "iss-", "holds no repository-scoped", "of its own"} {
				if strings.Contains(block, banned) {
					t.Errorf("the words above the secrets line say %q:\n%s", banned, block)
				}
			}
			for _, want := range []string{"organisation's secrets", "zizmor"} {
				if !strings.Contains(block, want) {
					t.Errorf("the words above the secrets line do not say %q:\n%s", want, block)
				}
			}
			if strings.Contains(auto, "site.yml") {
				t.Error("another project's auto-release.yml names site.yml")
			}
		})
	}
}
