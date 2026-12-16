package ask

import (
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
)

// TestEscapeGoesBackOnlyWhereAllowed: on a list that allows it (a setup's
// step), ESC with nothing typed answers Back and records nothing; with text
// typed it clears the text first, as it always has; on any other list it
// never leaves the list.
func TestEscapeGoesBackOnlyWhereAllowed(t *testing.T) {
	a := question.Ask{Questions: []question.Question{{
		ID: "kind", Chip: "Setup", Ask: "Which service?", Choice: true,
		Options: []question.Option{{Value: "vertex", Label: "Gemini on Vertex AI"}, {Value: "openai", Label: "OpenAI-compatible"}},
		Later:   question.Option{Value: "#cancel", Label: "Cancel"},
	}}}
	p := NewPicker(a)
	if out := press(p, KeyEscape); out != Pending {
		t.Fatalf("ESC on a list without Back left it: %v", out)
	}
	p = NewPicker(a)
	p.AllowBack()
	if out := p.Apply(Key{Kind: KeyRune, Rune: 'o'}); out != Pending {
		t.Fatalf("typing left the list: %v", out)
	}
	if out := press(p, KeyEscape); out != Pending {
		t.Fatalf("ESC over typed text went back (%v); it clears the text first", out)
	}
	if out := press(p, KeyEscape); out != Back {
		t.Fatalf("ESC with nothing typed answered %v, want Back", out)
	}
	if got := p.Answers(); len(got) != 0 {
		t.Errorf("going back recorded %+v", got)
	}
}

// TestMultiSelectGoesBackKeepingTheTicks: ESC at a multi-select goes back,
// and the ticks made on screen are what it hands back, not the ones it
// started with, so the step asked again shows them.
func TestMultiSelectGoesBackKeepingTheTicks(t *testing.T) {
	p := putAt(t, 80, 24, Terminal{}, func(tm Terminal) ([]string, string, error) {
		got, err := MultiSelect(tm.In, tm.Out, nil, "What?", []MultiOption{{Value: "readings"}, {Value: "drain"}}, nil, term.Mono, false)
		return got, "", err
	})
	p.press(" ", keyDown, " ")
	p.end(keyEsc)
	if v := p.chosen; !errors.Is(p.err, ErrBack) || len(v) != 2 || v[0] != "readings" || v[1] != "drain" {
		t.Errorf("ESC handed back %v, %v; want ErrBack and both ticked on screen", v, p.err)
	}
}
