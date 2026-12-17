package ask

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
)

// plainChoice is a plain choice between answers written as sentences, as an
// interview's are, so one answer's first letter stands inside another.
func plainChoice() question.Ask {
	return question.Ask{Questions: []question.Question{{ID: "record", Chip: "Tech Q1", Ask: "Record the change?", Choice: true,
		Options: []question.Option{
			{Value: "a", Label: "Yes, record the change", Meaning: "It is written down."},
			{Value: "b", Label: "No, leave it", Meaning: "Nothing is written."},
		},
		Later: question.Option{Value: "later", Label: "Decide later"}}}}
}

// TestAPlainChoiceNarrowsByHowALabelStarts: at a plain choice the typed text
// keeps the answers whose label starts with it, and only where none does those
// that hold it, in both readers. A long list and one with a typed part are
// searched anywhere in a name, as before.
func TestAPlainChoiceNarrowsByHowALabelStarts(t *testing.T) {
	for _, c := range []struct {
		typed  string
		shown  []int
		answer string
	}{
		{"n", []int{1}, "b"},
		{"N", []int{1}, "b"},
		{"no", []int{1}, "b"},
		{"y", []int{0}, "a"},
		{"cha", []int{0}, "a"},    // no label starts with it
		{"v", []int{1}, "b"},      // nor with this
		{"d", []int{}, "later"},   // decide later does, and the yes holds one
		{"zzz", []int{}, "later"}, // nothing matches
	} {
		p := NewPicker(plainChoice())
		typeText(p, c.typed)
		if got := p.Shown(); !slices.Equal(got, c.shown) {
			t.Errorf("%q keeps %v, want %v", c.typed, got, c.shown)
		}
		_, live := p.Lines(Frame{Width: 80})
		if says := strings.Contains(strings.Join(live, "\n"), "nothing matches"); says != (c.typed == "zzz") {
			t.Errorf("%q: the list says nothing matches: %v", c.typed, says)
		}
		if press(p, KeyEnter) != Done || p.Answers()[0].Value != c.answer {
			t.Errorf("%q then ENTER answered %+v, want %q", c.typed, p.Answers(), c.answer)
		}
	}

	var out bytes.Buffer
	tm := Terminal{In: pipeIn(t, "n\n2\n"), Out: &out, Getenv: env("TERM", "xterm"), Mode: term.Mono, Roots: roots(t, numberedSetting, "")}
	if _, err := tm.Put(plainChoice()); err != nil {
		t.Fatal(err)
	}
	if n := lineCount(out.String(), "1. Yes, record the change"); n != 1 {
		t.Errorf("the numbered reader lists the yes %d times, want once, before n was typed:\n%s", n, out.String())
	}

	models := []question.Option{{Value: "x", Label: "coder-large"}, {Value: "y", Label: "vendor/coder-small"}}
	for _, q := range []question.Question{
		{ID: "m", List: &question.List{Choices: models}},
		{ID: "m", Options: models, Typed: "Type part of a name"},
	} {
		p := NewPicker(question.Ask{Questions: []question.Question{q}})
		typeText(p, "coder")
		if got := p.Shown(); !slices.Equal(got, []int{0, 1}) {
			t.Errorf("a search keeps %v, want both names", got)
		}
	}
}
