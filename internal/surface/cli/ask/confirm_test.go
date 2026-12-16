package ask

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/ptytest"
)

// TestWhichKeysOfAReadAnswer: an approval takes one key at a time, once it has
// been up a moment; a plain choice takes the keys that move its cursor
// together too; a long or typed list takes typing and a paste, with only ENTER
// held back; ESC on its own and Ctrl-C always act.
func TestWhichKeysOfAReadAnswer(t *testing.T) {
	const down = "\x1b[B"
	for _, c := range []struct {
		read  string
		ready bool
		pace  pace
		want  string
	}{
		{"y", true, oneKey, "y"},
		{"y", false, oneKey, ""},
		{"\r", false, oneKey, ""},
		{"y\r", true, oneKey, ""},
		{down + down, true, oneKey, ""},
		{"\x1b", false, oneKey, "\x1b"},
		{"y\x1b", true, oneKey, ""},
		{"\x03", false, oneKey, "\x03"},
		{"y\x03\r", true, oneKey, "\x03"},
		{down + down, true, moves, down + down},
		{down + down, false, moves, ""},
		{down + "\r", true, moves, down},
		{"ab", true, moves, ""},
		{"\r", true, moves, "\r"},
		{"abc\r", true, typing, "abc\r"},
		{"abc\r", false, typing, "abc"},
	} {
		keys, _ := DecodeKeys([]byte(c.read))
		want, _ := DecodeKeys([]byte(c.want))
		got, dropped := answering(keys, c.ready, c.pace)
		if !slices.Equal(got, want) || dropped != (len(want) < len(keys)) {
			t.Errorf("%q, ready %v, pace %d: %+v (dropped %v), want %+v", c.read, c.ready, c.pace, got, dropped, want)
		}
	}
}

// approval is a question of a few options, its default the one that declines.
func approval() question.Question {
	return question.Question{ID: "change", Chip: "Setup Q1", Ask: "Make the change?",
		Options: []question.Option{{Value: "yes", Label: "Yes, make the change"}, {Value: "no", Label: "No, leave it"}},
		Later:   question.Option{Value: "later", Label: "Decide later"}, Default: "no"}
}

// TestLettersMoveNothingAtAnApproval: a question of a few options is read as an
// approval unless its caller says it is a plain choice: a letter leaves the
// list whole and its cursor where it was, with a note, whatever is typed.
func TestLettersMoveNothingAtAnApproval(t *testing.T) {
	texts := []string{"Yes, make the change", "Decide"}
	for letter := 'a'; letter <= 'z'; letter++ {
		texts = append(texts, string(letter))
	}
	for _, text := range texts {
		p := NewPicker(question.Ask{Questions: []question.Question{approval()}})
		typeText(p, text)
		_, live := p.Lines(Frame{Width: 80})
		if p.Current() != 1 || len(p.Shown()) != 2 || !strings.Contains(strings.Join(live, "\n"), lettersNote) {
			t.Errorf("%q: current %d of %v\n%s", text, p.Current(), p.Shown(), strings.Join(live, "\n"))
		}
		if press(p, KeyEnter) != Done || p.Answers()[0].Value != "no" {
			t.Errorf("%q then ENTER answered %+v", text, p.Answers())
		}
	}
	q := approval()
	q.Choice = true
	p := NewPicker(question.Ask{Questions: []question.Question{q}})
	typeText(p, "y")
	if len(p.Shown()) != 1 {
		t.Errorf("a plain choice is not narrowed by typing: %v", p.Shown())
	}
}

// TestANumberMovesTheHighlightAtAnApproval: the number typed and the entry
// highlighted are one answer, the one ENTER takes: a digit moves the highlight
// to its answer; a number no answer has, or one taken back, returns it to where
// the list opened; and an arrow key moves on from it and drops the number.
func TestANumberMovesTheHighlightAtAnApproval(t *testing.T) {
	digit := func(r rune) Key { return Key{Kind: KeyRune, Rune: r} }
	for _, c := range []struct {
		name    string
		keys    []Key
		current int
		line    string // the number line, "" for none
		answer  string // what ENTER then takes, "" for none
	}{
		{"a digit", []Key{digit('1')}, 0, "number: 1", "yes"},
		{"the last", []Key{digit('3')}, 2, "number: 3", "later"},
		{"none has it", []Key{digit('9')}, 1, "number: 9", ""},
		{"two digits", []Key{digit('1'), digit('2')}, 1, "number: 12", ""},
		{"a digit taken back", []Key{digit('1'), digit('2'), {Kind: KeyBackspace}}, 0, "number: 1", "yes"},
		{"all taken back", []Key{digit('1'), {Kind: KeyBackspace}}, 1, "", "no"},
		{"cleared", []Key{digit('1'), {Kind: KeyEscape}}, 1, "", "no"},
		{"then a letter", []Key{digit('1'), digit('n')}, 0, "number: 1", "yes"},
		{"then an arrow", []Key{digit('1'), {Kind: KeyDown}}, 1, "", "no"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := NewPicker(question.Ask{Questions: []question.Question{approval()}})
			for _, k := range c.keys {
				p.Apply(k)
			}
			_, live := p.Lines(Frame{Width: 80})
			shown := strings.Join(live, "\n")
			if p.Current() != c.current || strings.Contains(shown, "number: ") != (c.line != "") || !strings.Contains(shown, c.line) {
				t.Errorf("current %d, want %d with the line %q:\n%s", p.Current(), c.current, c.line, shown)
			}
			got := ""
			if press(p, KeyEnter) == Done {
				got = p.Answers()[0].Value
			}
			if got != c.answer {
				t.Errorf("ENTER answered %q, want %q", got, c.answer)
			}
		})
	}
}

// TestNoAnswerIsTakenWhereTheInputCannotBeCleared: at a terminal whose waiting
// input cannot be dropped, every reader declines and says so.
func TestNoAnswerIsTakenWhereTheInputCannotBeCleared(t *testing.T) {
	old := discardInput
	t.Cleanup(func() { discardInput = old })
	discardInput = func(*os.File) error { return errors.New("refused") }
	const says = "could not be cleared"
	p := ptytest.Open(t, 80, 24)
	p.Type(t, "y\r1\r")

	if NewLines(p.Terminal).Confirm(p.Terminal, "Change it? [y/N] ") {
		t.Error("a line confirm agreed")
	}
	p.WaitFor(t, 0, says, wait)
	if yes, err := ConfirmKey(p.Terminal, p.Terminal, "Change it? (y/N) "); yes || err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("a one-key confirm: %v, %v", yes, err)
	}
	for _, accessible := range []string{"", "1"} {
		env := map[string]string{"TERM": "xterm", "ABCD_ACCESSIBLE": accessible}
		tm := Terminal{In: p.Terminal, Out: p.Terminal, Getenv: func(k string) string { return env[k] }, Roots: layered.Roots{Home: t.TempDir()}}
		if got, err := tm.Put(question.Ask{Questions: []question.Question{approval()}}); got != nil || err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("a list (accessible %q): %v, %v", accessible, got, err)
		}
	}
	if _, err := MultiSelect(p.Terminal, p.Terminal, nil, "What?", []MultiOption{{Value: "a", Label: "a"}}, nil, term.Mono, false); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("a list of ticks: %v", err)
	}
	if _, err := WaitBackOrDone(p.Terminal); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("a finished screen: %v", err)
	}
}

// TestPipedAnswersLineUpWithTheirQuestions: off a terminal one reader answers
// each question with the next line, the last one with no newline included,
// and only y or yes is a yes.
func TestPipedAnswersLineUpWithTheirQuestions(t *testing.T) {
	var w bytes.Buffer
	in := NewLines(strings.NewReader("y\n\nYES\nyep\nno\ny"))
	var got []bool
	for range 7 {
		got = append(got, in.Confirm(&w, "Change it? [y/N] "))
	}
	if want := []bool{true, false, true, false, false, true, false}; !slices.Equal(got, want) {
		t.Errorf("answered %v, want %v", got, want)
	}
	if n := strings.Count(w.String(), "Change it? [y/N] "); n != 7 {
		t.Errorf("the question was written %d times", n)
	}
}
