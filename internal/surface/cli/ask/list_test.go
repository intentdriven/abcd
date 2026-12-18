package ask

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/ptytest"
	"github.com/intentdriven/abcd/internal/term/vttest"
)

// The keys the list tests type.
const (
	keyUp, keyDown = "\x1b[A", "\x1b[B"
	keyEnter       = "\r"
	keyEsc         = "\x1b"
	keyCtrlC       = "\x03"
)

// put is one question put on a pseudo-terminal by a goroutine of the test.
type put struct {
	t     *testing.T
	pty   *ptytest.Pty
	cols  int
	rows  int
	ready chan struct{}
	read  chan Key
	// idle is told each time the loop waits for keys, all before it drawn.
	idle chan struct{}
	done chan struct{}
	open bool // ready was heard
	out  *recorder
	// What it ended on, once done is closed.
	chosen   []string
	at       string
	err      error
	panicked any
}

// recorder is the terminal as the question writes to it, which keeps what was
// written: a test waits until the pseudo-terminal has shown that much, rather
// than for a quiet moment.
type recorder struct {
	tty io.Writer
	mu  sync.Mutex
	b   bytes.Buffer
}

func (r *recorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.b.Write(p)
	return r.tty.Write(p)
}

func (r *recorder) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.b.String()
}

// putAt puts ask at a window of cols by rows and waits until it is drawn. The terminal's output processing is off, as raw mode has it and as a
// program that ran before may have left it, so a bare line feed shows.
func putAt(t *testing.T, cols, rows int, tm Terminal, ask func(Terminal) ([]string, string, error)) *put {
	t.Helper()
	p := &put{t: t, pty: ptytest.Open(t, cols, rows), cols: cols, rows: rows,
		ready: make(chan struct{}, 1), read: make(chan Key, 64), idle: make(chan struct{}, 1), done: make(chan struct{})}
	p.out = &recorder{tty: p.pty.Terminal}
	a, err := ptytest.Attrs(p.pty.Terminal)
	if err != nil {
		t.Fatal(err)
	}
	a.Oflag = 0
	if err := ptytest.SetAttrs(p.pty.Terminal, a); err != nil {
		t.Fatal(err)
	}
	oldReady, oldKey, oldIdle := term.EnterReadyHook, keyHook, idleHook
	term.EnterReadyHook = func() { p.ready <- struct{}{} }
	keyHook = func(k Key) {
		if k.Rune == '!' {
			panic("forced inside the loop")
		}
		p.heard()
		p.read <- k
	}
	idleHook = func() {
		p.heard()
		p.idle <- struct{}{}
	}
	t.Cleanup(func() {
		select {
		case <-p.done:
		default: // a failed test left the question up
			p.pty.Type(t, keyCtrlC)
			p.waitFor(p.done, "Ctrl-C ends the question")
		}
		term.EnterReadyHook, keyHook, idleHook = oldReady, oldKey, oldIdle
	})
	tm.In, tm.Out, tm.Getenv = p.pty.Terminal, p.out, env("TERM", "xterm")
	go func() {
		defer close(p.done)
		defer func() { p.panicked = recover() }()
		p.chosen, p.at, p.err = ask(tm)
	}()
	select {
	case <-p.idle:
	case <-p.done:
		t.Fatalf("the question ended before it was asked: %v, panic %v", p.err, p.panicked)
	case <-time.After(wait):
		t.Fatalf("the question was never drawn; the terminal shows:\n%q", p.pty.Output())
	}
	return p
}

// heard forgets an idle moment no one waited for.
func (p *put) heard() {
	select {
	case <-p.idle:
	default:
	}
}

// send types s in one write, once the question takes an answer. ESC and
// Ctrl-C alone act from the start, so nothing is waited for before them.
func (p *put) send(s string) {
	p.t.Helper()
	if !p.open && s != keyEsc && s != keyCtrlC {
		p.waitFor(p.ready, "the question takes an answer")
		p.open = true
	}
	p.heard()
	p.pty.Type(p.t, s)
}

// putList puts l in an 80 by 24 window.
func putList(t *testing.T, tm Terminal, l List) *put {
	t.Helper()
	return putAt(t, 80, 24, tm, func(tm Terminal) ([]string, string, error) { return tm.PutList(l) })
}

func (p *put) waitFor(c chan struct{}, what string) {
	p.t.Helper()
	select {
	case <-c:
	case <-time.After(wait):
		p.t.Fatalf("waited %s until %s; the terminal shows:\n%q", wait, what, p.pty.Output())
	}
}

// press types keys one at a time, each once the one before was applied and
// drawn.
func (p *put) press(keys ...string) {
	p.t.Helper()
	for _, k := range keys {
		p.send(k)
		select {
		case <-p.read:
			p.waitFor(p.idle, "the key is drawn")
		case <-time.After(wait):
			p.t.Fatalf("%q was never applied; the terminal shows:\n%q", k, p.pty.Output())
		}
	}
}

// end types the key that ends the question and waits for its answer.
func (p *put) end(key string) {
	p.t.Helper()
	p.send(key)
	p.waitFor(p.done, "the question ends")
}

// written is everything written, once the terminal has shown it all; the loop
// is waiting for keys, or has ended, so no more is on its way.
func (p *put) written() string {
	p.t.Helper()
	want := p.out.String()
	for deadline := time.Now().Add(wait); len(p.pty.Output()) < len(want); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			p.t.Fatalf("the terminal shows\n%q\nof\n%q", p.pty.Output(), want)
		}
	}
	if got := p.pty.Output(); got != want {
		p.t.Errorf("the terminal shows\n%q\nwhich is not what was written\n%q", got, want)
	}
	return want
}

// replay is the window a person sees after out. It fails the test on a line
// feed no carriage return goes before, which the replay itself would not show.
func (p *put) replay(out string) *vttest.Terminal {
	p.t.Helper()
	for i := range out {
		if out[i] == '\n' && (i == 0 || out[i-1] != '\r') {
			p.t.Errorf("a line break does not return to the margin: %q", out[max(0, i-30):i+1])
		}
	}
	v := vttest.New(p.t, p.cols, p.rows)
	// The loop erases a line from its margin, so to its end is the whole of it.
	fmt.Fprint(v, strings.ReplaceAll(out, "\x1b[2K", "\x1b[K"))
	return v
}

// shows holds the rows on screen to want.
func (p *put) shows(want ...string) *vttest.Terminal {
	p.t.Helper()
	v := p.replay(p.written())
	if got := v.Rows(); !slices.Equal(got, want) {
		p.t.Errorf("the screen shows\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	return v
}

// three is three rows, the middle one not to be chosen.
func three() []MultiOption {
	return []MultiOption{
		{Value: "a", Label: "Issues", Note: "open issues"},
		{Value: "b", Label: "Both", Note: "the lab takes no issue yet", Blocked: true},
		{Value: "c", Label: "Intents", Note: "planned intents"},
	}
}

const (
	pickKeys = "  ESC back   ↑↓ choose   ENTER select"
	tickKeys = "  ESC back   ↑↓ choose   SPACE select   ENTER done"
)

// TestEachKindOfListIsDrawnAsApproved: the pointer and the label of the
// cursor's row are yellow and its note grey, no cell is in reverse video, a
// row that cannot be chosen is grey whole, the title's deciding word is yellow
// and bold, and the key line is the kind's.
func TestEachKindOfListIsDrawnAsApproved(t *testing.T) {
	for _, c := range []struct {
		name  string
		kind  ListKind
		rows  []string
		keys  string
		label int // the label's column
	}{
		{"pick one", PickOne, []string{"  › Issues    open issues", "    Both      the lab takes no issue yet", "    Intents   planned intents"}, pickKeys, 5},
		{"ticks", TickList, []string{"  › ● Issues    open issues", "    ○ Both      the lab takes no issue yet", "    ○ Intents   planned intents"}, tickKeys, 7},
		{"exactly one", ExactlyOne, []string{"  › ● Issues    open issues", "    ○ Both      the lab takes no issue yet", "    ○ Intents   planned intents"}, tickKeys, 7},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := putList(t, Terminal{Mode: term.Ansi16}, List{Kind: c.kind, Title: "What should it build?", Strong: "build", Opts: three(), Chosen: []string{"a"}})
			v := p.shows(append(append([]string{"  What should it build?"}, c.rows...), "", c.keys)...)
			yellow, grey := vttest.Style{FG: 33}, vttest.Style{Dim: true}
			note := c.label + 10
			for _, want := range []struct {
				what     string
				row, col int
				style    vttest.Style
			}{
				{"the title", 1, 3, vttest.Style{Bold: true}},
				{"its deciding word", 1, 18, vttest.Style{Bold: true, FG: 33}},
				{"the rest of it", 1, 23, vttest.Style{Bold: true}},
				{"the pointer", 2, 3, yellow},
				{"the cursor's label", 2, c.label, yellow},
				{"the cursor's note", 2, note, grey},
				{"a blocked row's label", 3, c.label, grey},
				{"a blocked row's note", 3, note, grey},
				{"another label", 4, c.label, vttest.Style{}},
				{"another note", 4, note, grey},
			} {
				if got := v.StyleAt(want.row, want.col); got != want.style {
					t.Errorf("%s is drawn %+v, want %+v", want.what, got, want.style)
				}
			}
			if c.kind != PickOne {
				if got := v.StyleAt(2, 5); got.FG != 32 {
					t.Errorf("the mark of a row chosen is %+v, want green", got)
				}
				if got := v.StyleAt(3, 5); got != grey {
					t.Errorf("the mark of a blocked row is %+v, want grey", got)
				}
			}
			if strings.Contains(p.written(), "\x1b[7m") {
				t.Error("the list is drawn in reverse video")
			}
			p.end(keyEsc)
		})
	}
}

// TestWhatStandsUnderTheTitleIsGrey: the lines under a title are grey, between
// it and the rows, and a list whose every row is blocked goes on at ENTER where
// nothing refuses it.
func TestWhatStandsUnderTheTitleIsGrey(t *testing.T) {
	opts := []MultiOption{{Value: "a", Label: "Issues", Note: "no key", Blocked: true}}
	p := putList(t, Terminal{Mode: term.Ansi16}, List{Kind: ExactlyOne, Title: "What should it build?", Under: []string{"none can", "set one up"}, Opts: opts})
	v := p.shows("  What should it build?", "  none can", "  set one up", "    ○ Issues   no key", "", tickKeys)
	for row := 2; row <= 3; row++ {
		if got := v.StyleAt(row, 3); got != (vttest.Style{Dim: true}) {
			t.Errorf("line %d is drawn %+v, want grey", row, got)
		}
	}
	p.end(keyEnter)
}

// TestABlockedRowIsPassedOver: the arrows pass a row that cannot be chosen, at
// either end and in the middle, the cursor never opens on one, and one
// remembered as chosen is not.
func TestABlockedRowIsPassedOver(t *testing.T) {
	blocked := func(v string) MultiOption { return MultiOption{Value: v, Label: v, Blocked: true} }
	open := func(v string) MultiOption { return MultiOption{Value: v, Label: v} }
	opts := []MultiOption{blocked("a"), open("b"), blocked("c"), blocked("d"), open("e"), blocked("f")}
	for _, kind := range []ListKind{PickOne, TickList, ExactlyOne} {
		p := putList(t, Terminal{}, List{Kind: kind, Title: "Which?", Opts: opts, Chosen: []string{"a", "c"}, At: "d"})
		for _, step := range []struct{ key, at string }{{"", "b"}, {keyUp, "b"}, {keyDown, "e"}, {keyDown, "e"}, {keyUp, "b"}} {
			if step.key != "" {
				p.press(step.key)
			}
			under := ""
			for _, row := range p.replay(p.written()).Rows() {
				if strings.Contains(row, "›") {
					under += strings.TrimLeft(row, " ›○●")
				}
			}
			if under != step.at {
				t.Errorf("kind %d: after %q the cursor is on %q, want %q", kind, step.key, under, step.at)
			}
		}
		p.end(keyEsc)
		if !errors.Is(p.err, ErrBack) || len(p.chosen) != 0 || p.at != "b" {
			t.Errorf("kind %d: ESC gave %v at %q, %v", kind, p.chosen, p.at, p.err)
		}
	}

	// Where no row can be chosen nothing is under the cursor, and SPACE and the
	// arrows act on nothing.
	none := List{Kind: PickOne, Title: "Which?", Opts: []MultiOption{blocked("a"), blocked("b")}}
	p := putList(t, Terminal{}, none)
	p.press(keyDown, keyUp, keyEnter)
	p.shows("  Which?", "    a", "    b", "", pickKeys)
	p.end(keyEsc)
	none.Kind = ExactlyOne
	p = putList(t, Terminal{}, none)
	p.press(keyDown, " ")
	p.end(keyEnter)
	if p.err != nil || len(p.chosen) != 0 {
		t.Errorf("a list with nothing to choose ended on %v, %v; want no answer and no error", p.chosen, p.err)
	}
}

// TestEachKindOfListIsAnswered: ENTER selects at a pick-one; SPACE ticks and
// unticks any number; SPACE moves the one mark; and each opens on its
// remembered answer and hands back what ESC finds on screen.
func TestEachKindOfListIsAnswered(t *testing.T) {
	opts := []MultiOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}, {Value: "c", Label: "C"}}
	for _, c := range []struct {
		name   string
		l      List
		keys   []string
		end    string
		chosen []string
		at     string
	}{
		{"pick one", List{Kind: PickOne}, []string{keyDown}, keyEnter, []string{"b"}, "b"},
		{"pick one, remembered", List{Kind: PickOne, Chosen: []string{"c"}}, nil, keyEnter, []string{"c"}, "c"},
		{"pick one, back", List{Kind: PickOne, Chosen: []string{"c"}}, []string{keyUp}, keyEsc, []string{"c"}, "b"},
		{"pick one, back again", List{Kind: PickOne, Chosen: []string{"c"}, At: "b"}, nil, keyEnter, []string{"b"}, "b"},
		{"ticks", List{}, []string{" ", keyDown, keyDown, " ", keyUp, " ", " "}, keyEnter, []string{"a", "c"}, "b"},
		{"ticks, none", List{}, nil, keyEnter, []string{}, "a"},
		{"ticks, back", List{Chosen: []string{"b", "c"}}, []string{" "}, keyEsc, []string{"c"}, "b"},
		{"exactly one", List{Kind: ExactlyOne, Chosen: []string{"a"}}, []string{keyDown, " ", keyDown, " ", " "}, keyEnter, []string{"c"}, "c"},
		{"exactly one, cursor moved off it", List{Kind: ExactlyOne, Chosen: []string{"b", "c"}}, []string{keyUp}, keyEnter, []string{"b"}, "a"},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.l.Title, c.l.Opts = "Which?", opts
			p := putList(t, Terminal{}, c.l)
			p.press(c.keys...)
			p.end(c.end)
			if !slices.Equal(p.chosen, c.chosen) || p.at != c.at || errors.Is(p.err, ErrBack) != (c.end == keyEsc) || p.err != nil && c.end != keyEsc {
				t.Errorf("answered %v at %q, %v; want %v at %q", p.chosen, p.at, p.err, c.chosen, c.at)
			}
			p.shows() // erased
		})
	}
}

// TestAWrongSubmitDrawsOneRedLine: ENTER on an answer the caller's rule refuses
// draws the rule in red above the title and loses nothing; a red line given to
// open with stands in the same place.
func TestAWrongSubmitDrawsOneRedLine(t *testing.T) {
	two := func(chosen []string) string {
		if len(chosen) < 2 {
			return "select at least two models"
		}
		return ""
	}
	p := putList(t, Terminal{Mode: term.Ansi16}, List{Title: "Which models?", Opts: three(), Red: "Fable is no longer available", Refuse: two})
	p.shows("  ✗ Fable is no longer available", "", "  Which models?", "  › ○ Issues    open issues", "    ○ Both      the lab takes no issue yet", "    ○ Intents   planned intents", "", tickKeys)
	p.press(keyDown, " ", keyEnter, keyEnter)
	v := p.shows("  ✗ select at least two models", "", "  Which models?", "    ○ Issues    open issues", "    ○ Both      the lab takes no issue yet", "  › ● Intents   planned intents", "", tickKeys)
	if got := v.StyleAt(1, 3); got.FG != 31 {
		t.Errorf("the red line is drawn %+v", got)
	}
	p.press(keyUp, " ")
	p.end(keyEnter)
	if p.err != nil || !slices.Equal(p.chosen, []string{"a", "c"}) {
		t.Errorf("then answered %v, %v", p.chosen, p.err)
	}
	p = putList(t, Terminal{ASCII: true}, List{Title: "Which?", Opts: three()[:1], Chosen: []string{"a"}, Red: "gone"})
	p.shows("  x gone", "", "  Which?", "  > [x] Issues   open issues", "", strings.Replace(tickKeys, "↑↓", "UP/DOWN", 1))
	p.end(keyEsc)
}

// TestAKeyWithNoMeaningWritesNothing: at each kind of list, and at a numbered
// one, a key that means nothing there changes no byte on the screen, pressed
// early or late, alone or with others; a key that means something and came too
// early is noted.
func TestAKeyWithNoMeaningWritesNothing(t *testing.T) {
	still := func(t *testing.T, p *put, keys ...string) {
		t.Helper()
		before := p.written()
		for _, k := range keys {
			p.press(k)
			if after := p.written(); after != before {
				t.Errorf("%q wrote %q", k, after[len(before):])
				before = after
			}
		}
	}
	nothing := []string{"x", "?", "7", "é", "\t", "\x7f", "\x1b[C", "\x1b[D", "\x1b[5~", "\x1b[6~", "\x1b[H", "\x1b[F", keyUp}
	for _, kind := range []ListKind{PickOne, TickList, ExactlyOne} {
		p := putList(t, Terminal{}, List{Kind: kind, Title: "Which?", Opts: three()})
		still(t, p, nothing...)
		if kind == PickOne {
			still(t, p, " ")
		}
		before := p.written()
		p.send("xyz")
		p.waitFor(p.idle, "the keys are read")
		p.send("\x1b[99;5u")
		p.waitFor(p.idle, "a key the loop does not know is read")
		if after := p.written(); after != before {
			t.Errorf("kind %d: keys with no meaning typed together wrote %q", kind, after[len(before):])
		}
		p.send("x" + keyEnter)
		p.pty.WaitFor(t, len(before), droppedNote, wait)
		p.waitFor(p.idle, "the note is drawn")
		still(t, p, "x") // the note stays
		p.press(keyDown)
		if strings.Contains(strings.Join(p.replay(p.written()).Rows(), "\n"), droppedNote) {
			t.Errorf("kind %d: the note outlives the next key", kind)
		}
		p.end(keyEsc)
	}

	a := question.Ask{Questions: []question.Question{approval()}}
	p := putAt(t, 80, 24, Terminal{Roots: layered.Roots{Home: t.TempDir()}}, func(tm Terminal) ([]string, string, error) {
		_, err := tm.Put(a)
		return nil, "", err
	})
	still(t, p, "\t", "\x7f", "\x1b[C", "\x1b[D", "\x1b")
	p.end(keyCtrlC)
}

// TestTheCursorIsHiddenWhileAListIsUp: the terminal's cursor is hidden while a
// list takes keys, and shown again after ENTER, ESC, Ctrl-C and a panic, at a
// plain list and at a numbered one. The ways out that end the process are held
// by TestLongListRestoresTerminalOnInterrupt.
func TestTheCursorIsHiddenWhileAListIsUp(t *testing.T) {
	numbered := func(tm Terminal) ([]string, string, error) {
		tm.Back, tm.Roots = true, layered.Roots{Home: t.TempDir()}
		_, err := tm.Put(question.Ask{Questions: []question.Question{approval()}})
		return nil, "", err
	}
	plain := func(kind ListKind) func(Terminal) ([]string, string, error) {
		return func(tm Terminal) ([]string, string, error) {
			return tm.PutList(List{Kind: kind, Title: "Which?", Opts: three()})
		}
	}
	for name, ask := range map[string]func(Terminal) ([]string, string, error){
		"numbered": numbered, "pick one": plain(PickOne), "ticks": plain(TickList), "exactly one": plain(ExactlyOne),
	} {
		for _, c := range []struct {
			key   string
			err   error
			panic bool
		}{{keyEnter, nil, false}, {keyEsc, ErrBack, false}, {keyCtrlC, ErrInterrupted, false}, {"!", nil, true}} {
			p := putAt(t, 80, 24, Terminal{}, ask)
			if !p.replay(p.written()).CursorHidden {
				t.Errorf("%s: the cursor is visible while the list is up", name)
			}
			p.end(c.key)
			if !errors.Is(p.err, c.err) || (p.panicked != nil) != c.panic {
				t.Errorf("%s: %q ended it on %v, panic %v", name, c.key, p.err, p.panicked)
			}
			if p.replay(p.written()).CursorHidden {
				t.Errorf("%s: the cursor is still hidden after %q", name, c.key)
			}
		}
	}
}

// hostile is text that would move the cursor, clear the screen, colour, hide
// and reverse what is drawn, and break the line, were it not masked; masked is
// how it is drawn.
const (
	hostile = "a\x1b[2J\x1b[3A\x1b[31mb\u009b1Ac‮d​e\r\nf"
	masked  = "a?[2J?[3A?[31mb?1Ac?d?e??f"
)

// TestTextFromOutsideIsMaskedAndEveryLineStartsAtTheMargin: an escape
// sequence, a control, a bidirectional or a zero-width character in a label, a
// note, a red line, a title or a step's value is drawn as ?, and the window
// holds the design's lines in the design's columns, while the list is up and
// in what is written once it has ended.
func TestTextFromOutsideIsMaskedAndEveryLineStartsAtTheMargin(t *testing.T) {
	above := []string{
		paintLine(term.Ansi16, run{greyLook, "  ├─ Build  "}, run{blueLook, hostile}),
		paintLine(term.Ansi16, run{greyLook, "  └─ Start  ·"}), "",
	}
	header := []string{"  ├─ Build  " + masked, "  └─ Start  ·", ""}
	opts := []MultiOption{{Value: "a", Label: hostile, Note: hostile}, {Value: "b", Label: "Plain", Note: hostile, Blocked: true}, {Value: "c", Label: "Last"}}
	for _, kind := range []ListKind{PickOne, TickList, ExactlyOne} {
		p := putList(t, Terminal{Mode: term.Ansi16, Above: above}, List{Kind: kind, Title: hostile, Opts: opts, Red: hostile})
		mark, keys := "○ ", tickKeys
		if kind == PickOne {
			mark, keys = "", pickKeys
		}
		pad := strings.Repeat(" ", len(masked)-len("Plain"))
		want := append(slices.Clone(header), "  ✗ "+masked, "", "  "+masked,
			"  › "+mark+masked+"   "+masked, "    "+mark+"Plain"+pad+"   "+masked, "    "+mark+"Last", "", keys)
		p.shows(want...)
		p.press(keyDown)
		want[6], want[8] = "    "+want[6][len("  › "):], "  › "+mark+"Last"
		p.shows(want...)
		p.end(keyEsc)
		if err := writeLines(p.out, "", "  nothing was started", "  Run it again"); err != nil {
			t.Fatal(err)
		}
		p.shows("", "  nothing was started", "  Run it again")
	}
}

// TestALineSeparatorInARowIsMasked: U+2028 and U+2029 end a line in some
// terminals, so a row's label and note show them as a question mark.
func TestALineSeparatorInARowIsMasked(t *testing.T) {
	l := newListState(List{Kind: TickList, Title: "Which?", Opts: []MultiOption{
		{Value: "a", Label: "a\u2028b", Note: "c\u2029d"}, {Value: "b", Label: "Last"}}})
	rows := strings.Join(l.draw(Frame{Width: 80, Mode: term.Ansi16}, 24, 0), "\n")
	if strings.ContainsAny(rows, "\u2028\u2029") || !strings.Contains(rows, "a?b") || !strings.Contains(rows, "c?d") {
		t.Errorf("the row's line separators are not masked:\n%q", rows)
	}
}

// TestAListFitsItsWindow: in a narrow window a note stands under its label and
// the key line breaks between keys, so no line is cut and the redraw finds
// every row; a list taller than the window is drawn round the cursor, with how
// many rows lie beyond.
func TestAListFitsItsWindow(t *testing.T) {
	p := putAt(t, 30, 24, Terminal{}, func(tm Terminal) ([]string, string, error) {
		return tm.PutList(List{Title: "Which of them should it build now?", Opts: three(), Red: "select at least two models"})
	})
	p.press(keyDown)
	p.shows("  ✗ select at", "  least two models", "", "  Which of them should", "  it build now?",
		"    ○ Issues    open issues", "    ○ Both", "      the lab takes", "      no issue yet", "  › ○ Intents", "      planned intents", "",
		"  ESC back   ↑↓ choose", "  SPACE select   ENTER done")
	p.end(keyEsc)

	var opts []MultiOption
	for i := range 20 {
		opts = append(opts, MultiOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Item %d", i), Blocked: i < 2})
	}
	p = putAt(t, 80, 10, Terminal{}, func(tm Terminal) ([]string, string, error) {
		return tm.PutList(List{Kind: PickOne, Title: "Which?", Opts: opts})
	})
	p.shows("  Which?", "    Item 0", "    Item 1", "  › Item 2", "    Item 3", "    16 more below", "", pickKeys)
	p.press(keyDown, keyDown, keyDown)
	p.shows("  Which?", "    2 more above", "    Item 2", "    Item 3", "    Item 4", "  › Item 5", "    14 more below", "", pickKeys)
	p.press(keyUp, keyUp, keyUp)
	p.shows("  Which?", "    Item 0", "    Item 1", "  › Item 2", "    Item 3", "    16 more below", "", pickKeys)
	p.press(keyDown, keyDown, keyDown)
	p.end(keyEnter)
	if !slices.Equal(p.chosen, []string{"5"}) {
		t.Errorf("chose %v", p.chosen)
	}
}

// TestAListInASCIIDrawsNothingElse: where the locale has no UTF-8, every kind
// of list is drawn in ASCII alone, the key line's arrows named UP/DOWN, in a
// window that breaks the key line, cuts a line and hides rows at both ends,
// with a red line and the note of keys not used. Text from outside keeps its
// own characters.
func TestAListInASCIIDrawsNothingElse(t *testing.T) {
	const outside = "é"
	var opts []MultiOption
	for i := range 20 {
		opts = append(opts, MultiOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Item %d", i), Note: outside, Blocked: i == 8})
	}
	plain := func(kind ListKind) func(Terminal) ([]string, string, error) {
		return func(tm Terminal) ([]string, string, error) {
			return tm.PutList(List{Kind: kind, Title: "Which?", Opts: opts, Chosen: []string{"9"}, Red: "gone"})
		}
	}
	for _, c := range []struct {
		name  string
		ask   func(Terminal) ([]string, string, error)
		typed string
		shown []string
	}{
		{"pick one", plain(PickOne), "x" + keyEnter, []string{"keys pressed", "  x gone", "  > Item 9 ", "UP/DOWN choose", "ENTER select"}},
		{"ticks", plain(TickList), "x" + keyEnter, []string{"keys pressed", "  x gone", "  > [x] Item 9 ", "    [ ] Item 8 ", "UP/DOWN choose", "SPACE select", "ENTER done"}},
		{"exactly one", plain(ExactlyOne), "x" + keyEnter, []string{"keys pressed", "  x gone", "  > [x] Item 9 ", "    [ ] Item 8 ", "UP/DOWN choose", "SPACE select", "ENTER done"}},
		{"numbered", func(tm Terminal) ([]string, string, error) {
			tm.Roots = layered.Roots{Home: t.TempDir()}
			a := longList(24)
			q := &a.Questions[0]
			q.List.Choices[9].Meaning, q.Default = outside, q.List.Choices[9].Value
			_, err := tm.Put(a)
			return nil, "", err
		}, keyDown, []string{"> 11. "}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := putAt(t, 30, 16, Terminal{ASCII: true, Mode: term.Ansi16, Above: []string{strings.Repeat("above ", 9)}}, c.ask)
			p.send(c.typed)
			p.waitFor(p.idle, "the keys are read")
			out := p.written()
			for i, r := range out {
				if r > 0x7f && !strings.HasPrefix(out[i:], outside) {
					t.Errorf("%q is drawn in %q", r, out[max(0, i-20):min(len(out), i+20)])
				}
			}
			screen := strings.Join(p.replay(out).Rows(), "\n")
			for _, want := range append(c.shown, "above ab...", "more above", "more below") {
				if !strings.Contains(screen, want) {
					t.Errorf("the screen does not show %q:\n%s", want, screen)
				}
			}
			p.end(keyCtrlC)
		})
	}
}

// TestEveryCallerDrawsTheSameCursor: the tick list the connect command puts and
// the numbered one the setup questions put mark the current row by the same
// yellow pointer and label, the explanation grey, none in reverse video.
func TestEveryCallerDrawsTheSameCursor(t *testing.T) {
	yellow, grey := vttest.Style{FG: 33}, vttest.Style{Dim: true}
	p := putAt(t, 80, 24, Terminal{}, func(tm Terminal) ([]string, string, error) {
		got, err := MultiSelect(tm.In, tm.Out, []string{"  above"}, "What should it do?", []MultiOption{{Value: "r", Label: "Readings", Note: "cold readings"}}, nil, term.Ansi16, false)
		return got, "", err
	})
	v := p.shows("  above", "  What should it do?", "  › ○ Readings   cold readings", "", tickKeys)
	if v.StyleAt(3, 3) != yellow || v.StyleAt(3, 7) != yellow || v.StyleAt(3, 18) != grey {
		t.Errorf("the tick list's row is drawn %+v %+v %+v", v.StyleAt(3, 3), v.StyleAt(3, 7), v.StyleAt(3, 18))
	}
	p.press(" ")
	p.end(keyEnter)
	if !slices.Equal(p.chosen, []string{"r"}) || p.err != nil {
		t.Errorf("answered %v, %v", p.chosen, p.err)
	}

	q := approval()
	q.Options[1].Label = strings.Repeat("no ", 30) + "end"
	q.Options[1].Meaning = "Nothing changes."
	for _, width := range []int{80, 200} {
		labels, meanings := 0, 0
		for _, ln := range Draw(question.Ask{Questions: []question.Question{q}}, Frame{Width: width, Mode: term.Ansi16, Current: 1}) {
			v := vttest.New(t, 210, 2)
			fmt.Fprint(v, ln)
			row := v.Screen()[0]
			if before, _, ok := strings.Cut(row, "no no"); ok {
				labels++
				if got := v.StyleAt(1, len([]rune(before))+1); got != yellow {
					t.Errorf("width %d: the current label is drawn %+v: %q", width, got, ln)
				}
			}
			if before, _, ok := strings.Cut(row, "Nothing"); ok {
				meanings++
				if got := v.StyleAt(1, len([]rune(before))+1); got != grey {
					t.Errorf("width %d: the current answer's meaning is drawn %+v: %q", width, got, ln)
				}
			}
		}
		if want := map[int]int{80: 2, 200: 1}[width]; labels != want || meanings != 1 {
			t.Errorf("width %d: the label is on %d rows, want %d, and the meaning on %d", width, labels, want, meanings)
		}
	}
}

// TestDOpensTheDetailsOfTheRowUnderTheCursor: a pick-one list that offers details
// says so on its key line, d ends it with ErrDetails and the row the cursor was on,
// and a list that does not offer them takes no d.
func TestDOpensTheDetailsOfTheRowUnderTheCursor(t *testing.T) {
	const detailKeys = "  ESC back   ↑↓ choose   d details   ENTER select"
	p := putList(t, Terminal{Mode: term.Ansi16}, List{Kind: PickOne, Title: "Which?", Opts: three(), Details: true})
	p.shows("  Which?", "  › Issues    open issues", "    Both      the lab takes no issue yet", "    Intents   planned intents", "", detailKeys)
	p.press(keyDown)
	p.end("d")
	if !errors.Is(p.err, ErrDetails) || p.at != "c" {
		t.Errorf("d ended the list with %v at %q; want the details of c", p.err, p.at)
	}
	// With no details on offer d is no key, and the key line says no such thing.
	p = putList(t, Terminal{Mode: term.Ansi16}, List{Kind: PickOne, Title: "Which?", Opts: three()})
	p.shows("  Which?", "  › Issues    open issues", "    Both      the lab takes no issue yet", "    Intents   planned intents", "", pickKeys)
	p.press("d")
	p.shows("  Which?", "  › Issues    open issues", "    Both      the lab takes no issue yet", "    Intents   planned intents", "", pickKeys)
	p.end(keyEsc)
	// A tick list takes no d either, whatever is asked.
	p = putList(t, Terminal{Mode: term.Ansi16}, List{Title: "Which?", Opts: three(), Details: true})
	p.press("d")
	p.shows("  Which?", "  › ○ Issues    open issues", "    ○ Both      the lab takes no issue yet", "    ○ Intents   planned intents", "", tickKeys)
	p.end(keyEsc)
}

// TestLinesStandUnderTheHeaderUntilEscape: PutLines draws the lines it is given
// above ESC back, ESC ends it with ErrBack, and every other key writes nothing.
func TestLinesStandUnderTheHeaderUntilEscape(t *testing.T) {
	p := putAt(t, 80, 24, Terminal{Mode: term.Ansi16}, func(tm Terminal) ([]string, string, error) {
		return nil, "", tm.PutLines([]string{"  Run   mx-1", "  Work  itd-2"})
	})
	p.shows("  Run   mx-1", "  Work  itd-2", "", "  ESC back")
	p.press("d", keyDown, keyEnter, " ")
	p.shows("  Run   mx-1", "  Work  itd-2", "", "  ESC back")
	p.end(keyEsc)
	if !errors.Is(p.err, ErrBack) {
		t.Errorf("ESC ended the lines with %v; want ErrBack", p.err)
	}
}
