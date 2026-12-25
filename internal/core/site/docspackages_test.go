package site

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The docs build's Python packages: docs/requirements.in names what the docs ask
// for, docs/requirements.txt lists every package with its version and hashes,
// and every workflow that installs packages installs that list.
const (
	docsListRel  = "docs/requirements.txt"
	docsAskedRel = "docs/requirements.in"
	docsCheckRel = ".github/workflows/docs-build.yml"
	docsCheckJob = "docs-build"
	docsStepName = "Build the docs into site/docs"
)

type docsStep struct {
	Name string         `yaml:"name"`
	ID   string         `yaml:"id"`
	If   string         `yaml:"if"`
	Uses string         `yaml:"uses"`
	Run  string         `yaml:"run"`
	With map[string]any `yaml:"with"`
	Env  map[string]any `yaml:"env"`
}

type docsJob struct {
	If          string     `yaml:"if"`
	Needs       any        `yaml:"needs"`
	Environment any        `yaml:"environment"`
	Permissions any        `yaml:"permissions"`
	Timeout     any        `yaml:"timeout-minutes"`
	Steps       []docsStep `yaml:"steps"`
}

type docsFlow struct {
	On          any                `yaml:"on"`
	Permissions any                `yaml:"permissions"`
	Jobs        map[string]docsJob `yaml:"jobs"`
}

func readDocsFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

func parseDocsFlow(t *testing.T, rel string) docsFlow {
	t.Helper()
	var f docsFlow
	if err := yaml.Unmarshal([]byte(readDocsFile(t, rel)), &f); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	if len(f.Jobs) == 0 {
		t.Fatalf("%s: parsed no jobs", rel)
	}
	return f
}

// logicalLines joins backslash continuations and drops comments and blanks.
func logicalLines(text string) []string {
	var out []string
	held := ""
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "#") {
			continue
		}
		if before, ok := strings.CutSuffix(l, `\`); ok {
			held += strings.TrimSpace(before) + " "
			continue
		}
		if l = strings.TrimSpace(held + l); l != "" {
			out = append(out, l)
		}
		held = ""
	}
	if held != "" {
		out = append(out, strings.TrimSpace(held))
	}
	return out
}

func TestEveryDocsPackageHasAVersionAndAHash(t *testing.T) {
	pinned := regexp.MustCompile(`^([a-z0-9][a-z0-9-]*)==([0-9][0-9A-Za-z.+!-]*)( --hash=sha256:[0-9a-f]{64})+$`)
	versions := map[string]string{}
	for _, l := range logicalLines(readDocsFile(t, docsListRel)) {
		m := pinned.FindStringSubmatch(l)
		if m == nil {
			t.Errorf("%s: not one package with a version and at least one hash: %.120q", docsListRel, l)
			continue
		}
		if _, ok := versions[m[1]]; ok {
			t.Errorf("%s lists %s twice", docsListRel, m[1])
		}
		versions[m[1]] = m[2]
	}
	asked := logicalLines(readDocsFile(t, docsAskedRel))
	if len(asked) == 0 {
		t.Fatalf("%s asks for nothing", docsAskedRel)
	}
	for _, l := range asked {
		name, version, ok := strings.Cut(l, "==")
		if !ok || versions[name] != version {
			t.Errorf("%s asks for %q, and %s holds %s==%q", docsAskedRel, l, docsListRel, name, versions[name])
		}
	}
}

// Neither list is a page of the site.
func TestTheDocsPackageListsAreNotPublished(t *testing.T) {
	var cfg struct {
		ExcludeDocs string `yaml:"exclude_docs"`
	}
	if err := yaml.Unmarshal([]byte(readDocsFile(t, "mkdocs.yml")), &cfg); err != nil {
		t.Fatal(err)
	}
	excluded := strings.Fields(cfg.ExcludeDocs)
	for _, rel := range []string{docsListRel, docsAskedRel} {
		if !slices.Contains(excluded, filepath.Base(rel)) {
			t.Errorf("mkdocs.yml's exclude_docs does not name %s, so the site publishes it", filepath.Base(rel))
		}
	}
}

var pipInstallRe = regexp.MustCompile(`\b(pipx?3?|uv pip)\b.*\binstall\b`)

func TestOnlyTheHashedListIsInstalledByTheWorkflows(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot(), ".github", "workflows", "*.y*ml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	fromMain := `pip install --require-hashes --only-binary=:all: -r "$list"`
	want := map[string]string{
		siteWorkflowRel + " " + docsJobName: fromMain,
		docsCheckRel + " " + docsCheckJob:   "pip install --require-hashes --only-binary=:all: -r " + docsListRel,
	}
	got := map[string][]string{}
	for _, p := range paths {
		rel := ".github/workflows/" + filepath.Base(p)
		for name, job := range parseDocsFlow(t, rel).Jobs {
			for _, step := range job.Steps {
				for _, l := range logicalLines(step.Run) {
					if pipInstallRe.MatchString(l) {
						got[rel+" "+name] = append(got[rel+" "+name], l)
					}
				}
			}
		}
	}
	for where, lines := range got {
		if len(lines) != 1 || lines[0] != want[where] {
			t.Errorf("%s installs with %q; want %q and nothing else", where, lines, want[where])
		}
	}
	for where := range want {
		if len(got[where]) == 0 {
			t.Errorf("%s installs no packages; the parser or the workflows changed shape", where)
		}
	}
}

func docsRunOf(t *testing.T, rel, job, step string) string {
	t.Helper()
	for _, s := range parseDocsFlow(t, rel).Jobs[job].Steps {
		if s.Name == step {
			return s.Run
		}
	}
	t.Fatalf("%s has no step %q in job %q", rel, step, job)
	return ""
}

// docsRepo is a hermetic repository for the steps that read git.
func docsRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	return gittest.NewRepo(t)
}

// The docs job checks out a release tag or the pushed commit, and takes the list
// from the run's own commit either way. A list that is missing or empty there
// stops the step before anything is installed.
func TestTheSiteDocsBuildInstallsTheListOfTheRunsCommit(t *testing.T) {
	const pip = `#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_DIR/pip.args"
while [ $# -gt 1 ]; do [ "$1" = -r ] && cat "$2" > "$FAKE_DIR/pip.list"; shift; done
`
	const mkdocs = `#!/bin/sh
mkdir -p site/docs && : > site/docs/index.html
`
	for _, job := range []string{docsJobName} {
		script := docsRunOf(t, siteWorkflowRel, job, docsStepName)
		for _, c := range []struct {
			name, list string
			stops      bool
		}{
			{name: "the run's commit holds the list", list: "of-the-run==1\n"},
			{name: "the run's commit holds no list", list: "-", stops: true},
			{name: "the run's commit holds an empty list", list: "", stops: true},
		} {
			t.Run(job+"/"+c.name, func(t *testing.T) {
				r := docsRepo(t)
				r.Write(docsListRel, "seed==0\n")
				r.Commit("seed")
				if c.list == "-" {
					r.Remove(docsListRel)
				} else {
					r.Write(docsListRel, c.list)
				}
				r.Commit("the run's commit")
				run := r.Git("rev-parse", "HEAD")
				// The checkout: another commit, holding another list.
				r.Write(docsListRel, "of-the-tag==2\n")
				r.Commit("the checkout")
				fake, temp := t.TempDir(), t.TempDir()
				for name, body := range map[string]string{"pip": pip, "mkdocs": mkdocs} {
					if err := os.WriteFile(filepath.Join(fake, name), []byte(body), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
				cmd.Dir = r.Root()
				cmd.Env = append(slices.Clone(r.Env()), "FAKE_DIR="+fake, "RUNNER_TEMP="+temp, "GITHUB_SHA="+run,
					"PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"))
				out, err := cmd.CombinedOutput()
				args, _ := os.ReadFile(filepath.Join(fake, "pip.args"))
				if c.stops {
					if err == nil || len(args) != 0 {
						t.Fatalf("want a stop before pip; err=%v pip ran with %q\n%s", err, args, out)
					}
					if !strings.Contains(string(out), "::error::docs/requirements.txt is missing or empty") {
						t.Errorf("the stop does not say why:\n%s", out)
					}
					return
				}
				if err != nil {
					t.Fatalf("the step failed: %v\n%s", err, out)
				}
				if !strings.HasPrefix(string(args), "install --require-hashes --only-binary=:all: -r "+temp) {
					t.Errorf("pip ran with %q", args)
				}
				list, _ := os.ReadFile(filepath.Join(fake, "pip.list"))
				if string(list) != c.list {
					t.Errorf("pip installed %q; want the list of the run's commit, %q", list, c.list)
				}
			})
		}
	}
}

func TestTheDocsBuildCheckLooksAtTheRightChanges(t *testing.T) {
	job, ok := parseDocsFlow(t, docsCheckRel).Jobs[docsCheckJob]
	if !ok {
		t.Fatalf("%s has no %s job", docsCheckRel, docsCheckJob)
	}
	var look docsStep
	for _, s := range job.Steps {
		if s.ID == "look" {
			look = s
		}
	}
	if look.Run == "" {
		t.Fatalf("the %s job has no step `look`", docsCheckJob)
	}
	r := docsRepo(t)
	r.Write("README.md", "base\n")
	r.Write("docs/index.md", "base\n")
	r.Commit("base")
	base := r.Git("rev-parse", "HEAD")
	for _, c := range []struct {
		name, base, path string
		build            bool
	}{
		{name: "the list", path: docsListRel, build: true},
		{name: "what the docs ask for", path: docsAskedRel, build: true},
		{name: "the docs configuration", path: "mkdocs.yml", build: true},
		{name: "the site workflow", path: siteWorkflowRel, build: true},
		{name: "the check's own workflow", path: docsCheckRel, build: true},
		{name: "a docs page", path: "docs/index.md", build: false},
		{name: "a like name elsewhere", path: "tools/mkdocs.yml", build: false},
		{name: "something else", path: "README.md", build: false},
		{name: "no base named", base: "none", path: "README.md", build: true},
		{name: "a base the clone lacks", base: strings.Repeat("1", 40), path: "README.md", build: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r.Git("checkout", "-q", "--detach", base)
			r.Write(c.path, c.name+"\n")
			r.Commit(c.name)
			from := c.base
			switch from {
			case "":
				from = base
			case "none":
				from = ""
			}
			output := filepath.Join(t.TempDir(), "output")
			cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", look.Run)
			cmd.Dir = r.Root()
			cmd.Env = append(slices.Clone(r.Env()), "BASE_SHA="+from,
				"RUNNER_TEMP="+t.TempDir(), "GITHUB_OUTPUT="+output)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("the step failed, so the job would not report success: %v\n%s", err, out)
			}
			got, _ := os.ReadFile(output)
			if want := fmt.Sprintf("build=%t\n", c.build); string(got) != want {
				t.Errorf("the step answered %q; want %q\n%s", got, want, out)
			}
		})
	}
}

// The check is one job that reports on every pull request, reads the repository
// only, is not a required check, and runs the Python site.yml's docs job runs.
func TestTheDocsBuildCheckReportsOnEveryProposal(t *testing.T) {
	flow := parseDocsFlow(t, docsCheckRel)
	job, ok := flow.Jobs[docsCheckJob]
	if !ok || len(flow.Jobs) != 1 {
		t.Fatalf("%s must hold the %s job alone", docsCheckRel, docsCheckJob)
	}
	// No filter: a run a filter drops reports nothing at all.
	if got := fmt.Sprint(flow.On); got != "map[pull_request:<nil>]" {
		t.Errorf("%s runs on %s; want pull_request alone, unfiltered", docsCheckRel, got)
	}
	if got := fmt.Sprint(job.Permissions); got != "map[contents:read]" {
		t.Errorf("permissions are %s; want contents: read alone", got)
	}
	if job.Environment != nil || job.If != "" || job.Timeout == nil {
		t.Errorf("environment %v, if %q, timeout %v; want no environment, no job condition and a limit",
			job.Environment, job.If, job.Timeout)
	}
	raw := readDocsFile(t, docsCheckRel)
	for _, banned := range []string{"secrets.", "github.token", ": write"} {
		if strings.Contains(raw, banned) {
			t.Errorf("%s holds %q", docsCheckRel, banned)
		}
	}
	python := func(f docsFlow, name string) string {
		for _, s := range f.Jobs[name].Steps {
			if strings.HasPrefix(s.Uses, "actions/setup-python@") {
				return fmt.Sprintf("%s %v", s.Uses, s.With["python-version"])
			}
		}
		return ""
	}
	site := parseDocsFlow(t, siteWorkflowRel)
	if a, b := python(flow, docsCheckJob), python(site, docsJobName); a == "" || a != b {
		t.Errorf("the check sets up Python as %q and site.yml's %s job as %q", a, docsJobName, b)
	}
	built := false
	for _, s := range job.Steps {
		built = built || strings.Contains(s.Run, `test -f "${RUNNER_TEMP}/docs-site/index.html"`)
		if (strings.HasPrefix(s.Uses, "actions/setup-python@") || pipInstallRe.MatchString(s.Run)) &&
			s.If != "steps.look.outputs.build == 'true'" {
			t.Errorf("step %q runs where the check stands down (if %q)", s.Name, s.If)
		}
	}
	if !built {
		t.Errorf("the check does not require the page mkdocs writes, as the docs job does")
	}
	if strings.Contains(readDocsFile(t, ".abcd/work/rulesets/main-protection.json"), `"`+docsCheckJob+`"`) {
		t.Errorf("%s is listed as a required check", docsCheckJob)
	}
}
