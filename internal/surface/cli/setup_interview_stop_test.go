package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// keptClause is what a stop says of the answers given before it when the
// verb keeps them.
const keptClause = "the answers given before it are kept"

// TestStoppedVerbClaimsNoAnswerKept (iss-2611302012508724): the verbs that
// ask through the setup interview's drawn door outside setup end on a stop
// through endOnStop and record none of their answers, so Ctrl-C at a question
// says nothing is recorded and never that the answers given before it are
// kept. The live brief session row answers its first question and stops the
// second, and stores no answer either; ahoy remote apply and site setup stop
// at their first question, the offer of the missing gh.
func TestStoppedVerbClaimsNoAnswerKept(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		stopAt int
		setup  func(t *testing.T) (check func(t *testing.T))
	}{
		{"session blueprint", []string{"session", "blueprint", "--release", "v0.17.1"}, 2, func(t *testing.T) func(*testing.T) {
			repo := managedSessionRepo(t)
			sessionConfig(t, repo, `{"meta": {"schema_version": 1}}`)
			return func(t *testing.T) {
				cfg, _ := os.ReadFile(filepath.Join(repo, ".abcd", "config.json"))
				var m map[string]any
				if json.Unmarshal(cfg, &m) != nil || m["sessions"] != nil {
					t.Fatalf("a stopped session question stored an answer:\n%s", cfg)
				}
			}
		}},
		{"ahoy remote apply", []string{"ahoy", "remote", "apply"}, 1, func(t *testing.T) func(*testing.T) {
			hermeticEnv(t)
			repo := newRepo(t)
			repo.Git("remote", "add", "origin", "https://github.com/example-org/example-repo.git")
			t.Chdir(repo.Root())
			if _, err := runCLIErr(t, "ahoy", "install", "--yes", "--adopt",
				"--visibility", "private", "--docs-target", "agents_md",
				"--oracle-backend", "host-delegated", "--scan-deep", "false"); err != nil {
				t.Fatalf("install: %v", err)
			}
			toolFreePath(t)
			return nil
		}},
		{"site setup", []string{"site", "setup", "--name", "example-site"}, 1, func(t *testing.T) func(*testing.T) {
			t.Setenv("HOME", t.TempDir())
			r := newRepo(t)
			r.Write("AGENTS.md", "# Example\n\n<!-- BEGIN ABCD -->\nmanaged\n<!-- END ABCD -->\n")
			r.Write(".abcd/positioning.json", `{"schema_version": 1, "block": {"file": ".abcd/development/IDENTITY.md", "heading": "Identity (canonical)"}, "severity": "warn", "surfaces": []}`+"\n")
			r.Write(".abcd/development/IDENTITY.md", "# Identity\n\n## Identity (canonical)\n\n- **Title:** Example\n- **Tagline:** An example.\n")
			r.Write("docs/README.md", "# Example\n\nThe example's documentation.\n")
			r.Commit("the example")
			r.Git("remote", "add", "origin", "https://github.com/example-owner/example-site.git")
			t.Chdir(r.Root())
			toolFreePath(t)
			return nil
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := tc.setup(t)
			swapStream, swapPut := isTerminalStream, drawnPut
			t.Cleanup(func() { isTerminalStream, drawnPut = swapStream, swapPut })
			isTerminalStream = func(*os.File) bool { return true }
			asked := 0
			drawnPut = func(_ ask.Terminal, a question.Ask) ([]ask.Answer, error) {
				asked++
				if asked < tc.stopAt {
					return []ask.Answer{{ID: a.Questions[0].ID, Value: "yes"}}, nil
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
				t.Fatalf("Ctrl-C at a question: %v, want exit %d", err, ask.ExitInterrupted)
			}
			if asked != tc.stopAt {
				t.Fatalf("%d question(s) asked, want question %d stopped", asked, tc.stopAt)
			}
			if strings.Contains(ee.Msg, keptClause) || !strings.Contains(ee.Msg, "nothing is recorded") {
				t.Fatalf("the stop: %q, want it to say nothing is recorded and claim no answer kept", ee.Msg)
			}
			if check != nil {
				check(t)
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
