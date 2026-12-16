package ask

import (
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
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
	m := newMulti([]MultiOption{{Value: "readings"}, {Value: "drain"}}, nil)
	for _, k := range []Key{{Kind: KeyRune, Rune: ' '}, {Kind: KeyDown}, {Kind: KeyRune, Rune: ' '}} {
		m.apply(k)
	}
	if got := m.apply(Key{Kind: KeyEscape}); got != multiBack {
		t.Fatalf("ESC: %d, want back", got)
	}
	v, err := m.result(multiBack)
	if !errors.Is(err, ErrBack) || len(v) != 2 || v[0] != "readings" || v[1] != "drain" {
		t.Errorf("ESC handed back %v, %v; want ErrBack and both ticked on screen", v, err)
	}
}
