package cli

import (
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
)

// The setup at a terminal asks only for what its flags leave out, one step
// a screen under the answers so far, and ESC goes back a step (the Connect
// lab, connect-mock-v1-final). The steps are answered through the shared
// list's seam; nothing here draws on a real terminal or reaches a service
// other than the local fake.

// scriptedSteps answers each step asked from answers, in order: a value,
// "<back>" for ESC, or "<interrupt>" for Ctrl-C. It keeps each step's id and
// the tree drawn above it.
type scriptedSteps struct {
	mu      sync.Mutex
	answers []string
	asked   []string
	above   []string
	qs      []question.Question
}

func scriptSteps(t *testing.T, answers ...string) *scriptedSteps {
	t.Helper()
	s := &scriptedSteps{answers: answers}
	old := connectPut
	t.Cleanup(func() { connectPut = old })
	connectPut = func(tm ask.Terminal, a question.Ask) ([]ask.Answer, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		id := a.Questions[0].ID
		s.asked = append(s.asked, id)
		s.qs = append(s.qs, a.Questions[0])
		s.above = append(s.above, strings.Join(tm.Above, "\n"))
		if len(s.answers) == 0 {
			t.Fatalf("step %s asked with no answer left; asked %v", id, s.asked)
		}
		v := s.answers[0]
		s.answers = s.answers[1:]
		switch v {
		case "<back>":
			return nil, ask.ErrBack
		case "<interrupt>":
			return nil, ask.ErrInterrupted
		}
		return []ask.Answer{{ID: id, Value: v}}, nil
	}
	return s
}

// TestConnectAsksOnlyForWhatIsMissing: with the kind, the address and the
// model given, only where the key lives is asked (and the key, on hidden
// input); the name takes its default. The tree above the question shows each
// value with the flag it came from, the default marked as one.
func TestConnectAsksOnlyForWhatIsMissing(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	f := atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	s := scriptSteps(t, "abcd")
	v := newModelVertex(t, vertexConnectKey)
	_, stderr, err, _ := runConnect(t, "", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3-flash-preview")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if strings.Join(s.asked, ",") != "home" || f.reads != 1 {
		t.Errorf("asked %v and %d key read(s); want where the key lives and the key alone", s.asked, f.reads)
	}
	tree := s.above[0]
	for _, want := range []string{"Gemini on Vertex AI", "--api", "vertex", "default", "--base-url", "Key lives", "gemini-3-flash-preview", "--model"} {
		if !strings.Contains(tree, want) {
			t.Errorf("the tree above the question lacks %q:\n%s", want, tree)
		}
	}
	if !strings.Contains(machineConfig(t), `"vertex"`) {
		t.Errorf("the provider was not written under its default name:\n%s", machineConfig(t))
	}
}

// TestConnectEscapeGoesBackAStep: ESC returns to the step asked before, which
// is asked again with the tree as it stood; ESC at the first step asked
// cancels with nothing written and nothing called.
func TestConnectEscapeGoesBackAStep(t *testing.T) {
	t.Run("back", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, "sk-wizard-test-key-0123456789", nil)
		fakeConnectSeams(t, nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		s := scriptSteps(t, "openai", "<back>", "openai", "local", base, "abcd")
		_, stderr, err, _ := runConnect(t, "", "--model", "m")
		if err != nil {
			t.Fatalf("connect: %v\n%s", err, stderr)
		}
		if got := strings.Join(s.asked, ","); got != "kind,name,kind,name,address,home" {
			t.Errorf("asked %s; want the kind asked again after ESC at the name", got)
		}
		if calls.Load() != 1 || !strings.Contains(machineConfig(t), `"local"`) {
			t.Errorf("%d call(s), config %s; want one verification and the provider written", calls.Load(), machineConfig(t))
		}
	})
	t.Run("cancel", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "sk-wizard-test-key-0123456789", nil)
		fakeConnectSeams(t, nil)
		s := scriptSteps(t, "<back>")
		_, stderr, err, _ := runConnect(t, "")
		if err != nil || strings.Join(s.asked, ",") != "kind" || f.reads != 0 {
			t.Fatalf("ESC at the first step: %v, asked %v, %d read(s)\n%s", err, s.asked, f.reads, stderr)
		}
		if !strings.Contains(stderr, "nothing was written") || machineConfig(t) != "" {
			t.Errorf("a cancelled setup wrote or did not say so:\n%s\n%s", stderr, machineConfig(t))
		}
	})
}

// TestConnectOffersOllamaAtItsDefaultAddress: the address step's row for a local
// Ollama writes http://127.0.0.1:11434/v1, Ollama's default address and the one
// abcd's configuration example uses, and shows 127.0.0.1:11434 beside it.
func TestConnectOffersOllamaAtItsDefaultAddress(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, "", nil)
	fakeConnectSeams(t, nil)
	s := scriptSteps(t, "openai", "local", "<interrupt>")
	runConnect(t, "")
	if got := strings.Join(s.asked, ","); got != "kind,name,address" {
		t.Fatalf("asked %s; want the address as the third step", got)
	}
	for _, o := range s.qs[2].Options {
		if o.Label != ollamaLabel() {
			continue
		}
		if o.Value != "http://127.0.0.1:11434/v1" || o.Meaning != "127.0.0.1:11434" {
			t.Errorf("the Ollama row offers %s (%s); want http://127.0.0.1:11434/v1 (127.0.0.1:11434)", o.Value, o.Meaning)
		}
		return
	}
	t.Error("the address step offers no row for a local Ollama")
}
