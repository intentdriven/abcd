package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// keptClause is what a stop says of the answers given before it when the
// verb keeps them.
const keptClause = "the answers given before it are kept"

// stoppedRepo is the managed checkout ahoy remote apply and site setup run
// in, with origin on the forge.
func stoppedRepo(t *testing.T) string {
	t.Helper()
	hermeticEnv(t)
	r := newRepo(t)
	r.Git("remote", "add", "origin", "https://github.com/example-org/example-repo.git")
	t.Chdir(r.Root())
	if _, err := runCLIErr(t, "ahoy", "install", "--yes", "--adopt",
		"--visibility", "private", "--docs-target", "agents_md",
		"--oracle-backend", "host-delegated", "--scan-deep", "false"); err != nil {
		t.Fatalf("install: %v", err)
	}
	return r.Root()
}

// siteRepo is the managed checkout site setup composes a site for, with
// origin on the forge.
func siteRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	r := newRepo(t)
	r.Write("AGENTS.md", "# Example\n\n<!-- BEGIN ABCD -->\nmanaged\n<!-- END ABCD -->\n")
	r.Write(".abcd/positioning.json", `{"schema_version": 1, "block": {"file": ".abcd/development/IDENTITY.md", "heading": "Identity (canonical)"}, "severity": "warn", "surfaces": []}`+"\n")
	r.Write(".abcd/development/IDENTITY.md", "# Identity\n\n## Identity (canonical)\n\n- **Title:** Example\n- **Tagline:** An example.\n")
	r.Write("docs/README.md", "# Example\n\nThe example's documentation.\n")
	r.Commit("the example")
	r.Git("remote", "add", "origin", "https://github.com/example-owner/example-site.git")
	t.Chdir(r.Root())
	return r.Root()
}

// standInGH puts a gh on PATH that answers every call with out, so a verb
// reaches the questions it asks once the forge answers.
func standInGH(t *testing.T, out string) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash unavailable")
	}
	dir := t.TempDir()
	script := "#!/usr/bin/env bash\ncat >/dev/null\nprintf '%s' '" + out + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestStoppedVerbSaysWhatIsTrueAtTheStop (iss-2611302012508724): the verbs
// that ask through the setup interview's drawn door outside setup end a stop
// through endOnStop, which records no answer, so Ctrl-C at a question never
// says the answers given before it are kept. What it does say is what holds
// at that point. A live brief session verb acts on no answer until it has
// them all, so its stop says nothing is recorded, and it stores no answer.
// ahoy remote apply and site setup act on each answer as it is given (gh
// installed, files written, environments created on the forge), so their
// stop says nothing is done for the stopped question and that the steps
// before it stay done. Each of those two is stopped at its first question, the
// offer of the missing gh, and at a later one: ahoy remote apply at the
// settings confirmation, which follows the gh step (a yes to the offer
// downloads gh, which a test binary cannot, so gh is put on PATH instead),
// and site setup at the environments question, after a yes to the switch
// wrote the site's files.
func TestStoppedVerbSaysWhatIsTrueAtTheStop(t *testing.T) {
	const (
		recordsNothing = "nothing is recorded, for it or for the answers given before it"
		stepsStayDone  = "the steps before it stay done"
	)
	for _, tc := range []struct {
		name   string
		args   []string
		stopAt int
		want   string
		setup  func(t *testing.T) (check func(t *testing.T, asked []string))
	}{
		{"session blueprint", []string{"session", "blueprint", "--release", "v0.17.1"}, 2, recordsNothing, func(t *testing.T) func(*testing.T, []string) {
			repo := managedSessionRepo(t)
			sessionConfig(t, repo, `{"meta": {"schema_version": 1}}`)
			return func(t *testing.T, asked []string) {
				cfg, _ := os.ReadFile(filepath.Join(repo, ".abcd", "config.json"))
				var m map[string]any
				if json.Unmarshal(cfg, &m) != nil || m["sessions"] != nil {
					t.Fatalf("a stopped session question stored an answer:\n%s", cfg)
				}
			}
		}},
		{"ahoy remote apply at the gh offer", []string{"ahoy", "remote", "apply"}, 1, stepsStayDone, func(t *testing.T) func(*testing.T, []string) {
			stoppedRepo(t)
			toolFreePath(t)
			return nil
		}},
		{"ahoy remote apply at the settings confirmation", []string{"ahoy", "remote", "apply"}, 1, stepsStayDone, func(t *testing.T) func(*testing.T, []string) {
			stoppedRepo(t)
			standInGH(t, `{"security_and_analysis":{"secret_scanning":{"status":"disabled"},"secret_scanning_push_protection":{"status":"disabled"}}}`)
			return nil
		}},
		{"site setup at the gh offer", []string{"site", "setup", "--name", "example-site"}, 1, stepsStayDone, func(t *testing.T) func(*testing.T, []string) {
			siteRepo(t)
			toolFreePath(t)
			return nil
		}},
		{"site setup after the switch, at the environments question", []string{"site", "setup", "--name", "example-site", "--provider", "github-pages"}, 2, stepsStayDone, func(t *testing.T) func(*testing.T, []string) {
			root := siteRepo(t)
			standInGH(t, `{"default_branch":"main","visibility":"public","private":false,"total_count":0,"environments":[]}`)
			return func(t *testing.T, asked []string) {
				if !strings.Contains(asked[0], "switch") {
					t.Fatalf("the first question was not the switch: %q", asked)
				}
				if ents, err := os.ReadDir(filepath.Join(root, ".github", "workflows")); err != nil || len(ents) == 0 {
					t.Fatalf("the files the first answer wrote are not there (%v), so the stop was not after a step was done", err)
				}
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := tc.setup(t)
			swapStream, swapPut := isTerminalStream, drawnPut
			t.Cleanup(func() { isTerminalStream, drawnPut = swapStream, swapPut })
			isTerminalStream = func(*os.File) bool { return true }
			var asked []string
			drawnPut = func(_ ask.Terminal, a question.Ask) ([]ask.Answer, error) {
				q := a.Questions[0]
				asked = append(asked, q.Chip+": "+q.Ask)
				if len(asked) < tc.stopAt {
					return []ask.Answer{{ID: q.ID, Value: "yes"}}, nil
				}
				return nil, ask.ErrInterrupted
			}
			in, _ := pipeWith(t, "")
			cmd := NewRootCommand()
			cmd.SetIn(in)
			cmd.SetOut(tempStream(t, "stdout"))
			cmd.SetErr(tempStream(t, "stderr"))
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			var ee *exitError
			if !errors.As(err, &ee) || ee.Code != ask.ExitInterrupted {
				t.Fatalf("Ctrl-C at question %d: %v, want exit %d; asked %q", tc.stopAt, err, ask.ExitInterrupted, asked)
			}
			if len(asked) != tc.stopAt {
				t.Fatalf("%d question(s) asked, want question %d stopped: %q", len(asked), tc.stopAt, asked)
			}
			if strings.Contains(ee.Msg, keptClause) || !strings.Contains(ee.Msg, tc.want) {
				t.Fatalf("the stop: %q, want it to say %q and claim no answer kept", ee.Msg, tc.want)
			}
			if check != nil {
				check(t, asked)
			}
		})
	}
}

// TestSetupQuestionStopSaysTheAnswersAreKept: the setup interview keeps the
// answers given before a stop, so its drawn door still says so.
func TestSetupQuestionStopSaysTheAnswersAreKept(t *testing.T) {
	swap := drawnPut
	t.Cleanup(func() { drawnPut = swap })
	drawnPut = func(ask.Terminal, question.Ask) ([]ask.Answer, error) { return nil, ask.ErrInterrupted }
	p := &drawnPrompter{setupQuestions: setupQuestions{w: &bytes.Buffer{}}}
	stop := stopOf(t, func() { p.Prompt("visibility", []string{"private", "public"}, "") })
	if stop.code != ask.ExitInterrupted || !stop.keep || !strings.Contains(stop.msg, keptClause) {
		t.Fatalf("a setup question's stop: code %d keep %v %q", stop.code, stop.keep, stop.msg)
	}
}
