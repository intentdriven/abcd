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

// TestSessionQuestionStopClaimsNoAnswerKept (iss-2611302012508724): the live
// brief session question is asked through the setup interview's drawn door,
// and a session verb records none of its answers, so Ctrl-C at the second
// question says nothing is recorded and never that the first answer is kept;
// the answer is not stored either.
func TestSessionQuestionStopClaimsNoAnswerKept(t *testing.T) {
	repo := managedSessionRepo(t)
	sessionConfig(t, repo, `{"meta": {"schema_version": 1}}`)
	swapStream, swapPut := isTerminalStream, drawnPut
	t.Cleanup(func() { isTerminalStream, drawnPut = swapStream, swapPut })
	isTerminalStream = func(*os.File) bool { return true }
	asked := 0
	drawnPut = func(_ ask.Terminal, a question.Ask) ([]ask.Answer, error) {
		asked++
		if asked == 1 {
			return []ask.Answer{{ID: a.Questions[0].ID, Value: "yes"}}, nil
		}
		return nil, ask.ErrInterrupted
	}
	in, _ := pipeWith(t, "")
	cmd := NewRootCommand()
	cmd.SetIn(in)
	cmd.SetOut(tempStream(t, "stdout"))
	cmd.SetErr(tempStream(t, "stderr"))
	cmd.SetArgs([]string{"session", "blueprint", "--release", "v0.17.1"})
	err := cmd.Execute()
	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != ask.ExitInterrupted {
		t.Fatalf("Ctrl-C at the session question: %v, want exit %d", err, ask.ExitInterrupted)
	}
	if asked != 2 {
		t.Fatalf("%d question(s) asked, want the second one stopped", asked)
	}
	if strings.Contains(ee.Msg, keptClause) || !strings.Contains(ee.Msg, "nothing is recorded") {
		t.Fatalf("a session question's stop: %q, want it to say nothing is recorded and claim no answer kept", ee.Msg)
	}
	cfg, _ := os.ReadFile(filepath.Join(repo, ".abcd", "config.json"))
	var m map[string]any
	if json.Unmarshal(cfg, &m) != nil || m["sessions"] != nil {
		t.Fatalf("a stopped session question stored an answer:\n%s", cfg)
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
