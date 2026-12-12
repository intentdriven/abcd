package vttest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// recordTB is a testing.TB that keeps what was reported, to test the
// terminal's own refusals.
type recordTB struct {
	testing.TB
	errs []string
}

func (r *recordTB) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// screen is the window's rows with the blank ones at its foot dropped.
func screen(v *Terminal) []string {
	s := v.Screen()
	for len(s) > 0 && s[len(s)-1] == "" {
		s = s[:len(s)-1]
	}
	return s
}

func want(t *testing.T, what string, got, wanted []string) {
	t.Helper()
	if !slices.Equal(got, wanted) {
		t.Fatalf("%s:\n got %q\nwant %q", what, got, wanted)
	}
}

func TestTerminalWritesLinesAndWrapsAtItsWidth(t *testing.T) {
	v := New(t, 10, 6)
	fmt.Fprint(v, "one\ntwo\nthree")
	want(t, "plain lines", screen(v), []string{"one", "two", "three"})
	if v.Wrapped() != 0 {
		t.Fatalf("%d rows wrapped, want none", v.Wrapped())
	}
	fmt.Fprint(v, "\n0123456789")
	if v.Wrapped() != 1 {
		t.Fatalf("a row that reaches the width is a wrapped row: %d", v.Wrapped())
	}
	fmt.Fprint(v, "abc\n")
	want(t, "a line past the width", screen(v), []string{"one", "two", "three", "0123456789", "abc"})
	want(t, "the line, as written", v.Lines(), []string{"one", "two", "three", "0123456789abc"})
	if v.Wrapped() != 1 {
		t.Fatalf("a soft wrap is one wrapped row: %d", v.Wrapped())
	}
	if v.Writes() != 3 {
		t.Fatalf("%d writes counted, want 3", v.Writes())
	}
}

func TestTerminalDrawsWideRunesInTwoColumns(t *testing.T) {
	v := New(t, 10, 4)
	fmt.Fprint(v, "宽宽宽宽宽\n")
	if v.Wrapped() != 1 {
		t.Fatalf("five wide runes fill ten columns: %d wrapped", v.Wrapped())
	}
	v = New(t, 9, 4)
	fmt.Fprint(v, "宽宽宽宽宽")
	want(t, "a wide rune at the edge starts the next row", screen(v), []string{"宽宽宽宽", "宽"})
	want(t, "one line", v.Lines(), []string{"宽宽宽宽宽"})
	// A mark is drawn on its rune; the third on one rune takes a column, as
	// internal/textwidth counts it.
	v = New(t, 4, 4)
	fmt.Fprint(v, "e\u0301\u0301\u0301xy")
	want(t, "marks", screen(v), []string{"e\u0301\u0301\u0301xy"})
	if v.Wrapped() != 1 {
		t.Fatalf("a rune with two free marks, a third, and two letters fill four columns: %d", v.Wrapped())
	}
	// Drawn as most terminals draw: a rune past ASCII in one column, a mark in none.
	v = New(t, 4, 4)
	v.Narrow = true
	fmt.Fprint(v, "é…█\né́x")
	want(t, "narrow glyphs", screen(v), []string{"é…█", "é́x"})
	if v.Wrapped() != 0 {
		t.Fatalf("narrow glyphs: %d wrapped", v.Wrapped())
	}
}

func TestTerminalReflowsItsLinesOnAResize(t *testing.T) {
	v := New(t, 20, 6)
	fmt.Fprint(v, "0123456789abcdef\nnext line here")
	v.Resize(10, 6)
	want(t, "re-wrapped on a narrower window", screen(v), []string{"0123456789", "abcdef", "next line ", "here"})
	if r, c := v.Cursor(); r != 4 || c != 5 {
		t.Fatalf("the cursor moved with its text to row 4 column 5: at %d,%d", r, c)
	}
	v.Resize(30, 6)
	want(t, "joined again on a wider one", screen(v), []string{"0123456789abcdef", "next line here"})
	// A window too short for the lines keeps the cursor's row on its last
	// row, and the rows above go to the scrollback; lengthened again, they
	// come back down.
	v.Resize(10, 3)
	want(t, "the screen when shortened", v.Screen(), []string{"abcdef", "next line ", "here"})
	want(t, "the scrollback", v.Scrollback(), []string{"0123456789"})
	v.Resize(10, 6)
	want(t, "the screen when lengthened", screen(v), []string{"0123456789", "abcdef", "next line ", "here"})
	if len(v.Scrollback()) != 0 {
		t.Fatalf("a lengthened window takes its rows back from the scrollback: %q", v.Scrollback())
	}
}

func TestTerminalThatDoesNotReflowKeepsItsRows(t *testing.T) {
	v := New(t, 20, 6)
	v.NoReflow = true
	fmt.Fprint(v, "0123456789abcdef\nmid\nnext line here")
	v.Resize(10, 6)
	want(t, "kept rows on a narrower window", screen(v), []string{"0123456789", "mid", "next line "})
	v.Resize(20, 6)
	want(t, "and on a wider one", screen(v), []string{"0123456789", "mid", "next line "})
}

func TestTerminalScrollsIntoItsScrollback(t *testing.T) {
	v := New(t, 10, 3)
	fmt.Fprint(v, "a\nb\nc\nd\ne")
	want(t, "the screen", v.Screen(), []string{"c", "d", "e"})
	want(t, "the scrollback", v.Scrollback(), []string{"a", "b"})
	want(t, "every row", v.Rows(), []string{"a", "b", "c", "d", "e"})
	// Up goes no higher than the screen's top row.
	fmt.Fprint(v, "\x1b[9A\rX")
	want(t, "up stops at the top row", v.Screen(), []string{"X", "d", "e"})
	want(t, "the scrollback is untouched", v.Scrollback(), []string{"a", "b"})
}

func TestTerminalDeletesLinesAndAddressesTheCursor(t *testing.T) {
	v := New(t, 10, 5)
	fmt.Fprint(v, "a\nb\nc\nd\ne")
	fmt.Fprint(v, "\x1b[2;1H\x1b[2M")
	want(t, "two rows deleted from row 2", v.Screen(), []string{"a", "d", "e", "", ""})
	if r, c := v.Cursor(); r != 2 || c != 1 {
		t.Fatalf("the cursor stays on the row deleted from, column 1: %d,%d", r, c)
	}
	fmt.Fprint(v, "\x1b[2M")
	want(t, "the rest", v.Screen(), []string{"a", "", "", "", ""})
	fmt.Fprint(v, "\x1b[4;3HZ\x1b[H\x1b[MY")
	want(t, "addressed", v.Screen(), []string{"Y", "", "  Z", "", ""})
	fmt.Fprint(v, "\x1b[3;1H\x1b[9M")
	want(t, "a delete past the foot stops there", v.Screen(), []string{"Y", "", "", "", ""})
	if len(v.Scrollback()) != 0 {
		t.Fatalf("nothing deleted goes to the scrollback: %q", v.Scrollback())
	}
}

// TestTerminalKeepsASoftWrapOverADeletedRow: a row deleted from the middle of
// a wrapped line leaves the row above it marked as wrapped, as a terminal
// does, so whatever is next written there is joined to it when the window
// widens. The live writer must never leave its region in that place.
func TestTerminalKeepsASoftWrapOverADeletedRow(t *testing.T) {
	v := New(t, 5, 4)
	fmt.Fprint(v, "abcdefgh")
	fmt.Fprint(v, "\r\x1b[MXY")
	want(t, "the screen", screen(v), []string{"abcde", "XY"})
	want(t, "joined to the row above", v.Lines(), []string{"abcdeXY"})
}

func TestTerminalAnswersWhereItsCursorIs(t *testing.T) {
	v := New(t, 10, 5)
	fmt.Fprint(v, "ab\ncd\x1b[6n")
	b := make([]byte, 16)
	n, err := v.Read(b)
	if err != nil || string(b[:n]) != "\x1b[2;3R" {
		t.Fatalf("the answer: %q, %v", b[:n], err)
	}
	if row, col, ok := CursorReport(b[:n]); !ok || row != 2 || col != 3 {
		t.Fatalf("the answer read back: %d,%d %v", row, col, ok)
	}
	if n, err := v.Read(b); n != 0 || err == nil {
		t.Fatalf("a terminal with nothing to say: %d, %v", n, err)
	}
	for _, bad := range []string{"", "\x1b[2;3", "\x1b[;3R", "\x1b[2;3r", "x\x1b[2;3R", "\x1b[2;3Rx", "\x1b[0;1R"} {
		if _, _, ok := CursorReport([]byte(bad)); ok {
			t.Errorf("%q read as a cursor report", bad)
		}
	}
	v = New(t, 10, 5)
	v.Silent = true
	fmt.Fprint(v, "\x1b[6n")
	if n, _ := v.Read(b); n != 0 {
		t.Fatalf("a silent terminal answered %q", b[:n])
	}
}

func TestTerminalKeepsEachCellsColour(t *testing.T) {
	v := New(t, 20, 3)
	fmt.Fprint(v, "\x1b[0;1;31mred\x1b[0m \x1b[0;2;7;96mbar\x1b[0m")
	want(t, "the text", screen(v), []string{"red bar"})
	if s := v.StyleAt(1, 1); s != (Style{Bold: true, FG: 31}) {
		t.Fatalf("red: %+v", s)
	}
	if s := v.StyleAt(1, 4); s != (Style{}) {
		t.Fatalf("after the reset: %+v", s)
	}
	if s := v.StyleAt(1, 5); s != (Style{Dim: true, Reverse: true, FG: 96}) {
		t.Fatalf("bar: %+v", s)
	}
	if s := v.StyleAt(1, 7); s != (Style{Dim: true, Reverse: true, FG: 96}) {
		t.Fatalf("the bar's last cell: %+v", s)
	}
	if s := v.StyleAt(1, 12); s != (Style{}) {
		t.Fatalf("past the text: %+v", s)
	}
	fmt.Fprint(v, "\r\n\x1b[4m_\x1b[22;24;27;39m_\x1b[m")
	if s := v.StyleAt(2, 1); s != (Style{Underline: true}) {
		t.Fatalf("underline: %+v", s)
	}
	if s := v.StyleAt(2, 2); s != (Style{}) {
		t.Fatalf("each attribute turned off: %+v", s)
	}
}

func TestTerminalHoldsWhatIsCutBetweenTwoWrites(t *testing.T) {
	v := New(t, 20, 8)
	fmt.Fprint(v, "one\ntwo\nthree\x1b[")
	fmt.Fprint(v, "M\rsecond")
	want(t, "an escape across two writes", screen(v), []string{"one", "two", "second"})
	// An ESC inside an escape cancels it and starts its own, as a terminal's
	// parser takes it.
	fmt.Fprint(v, "\x1b[1")
	fmt.Fprint(v, "\x1b[0m\r\nthird")
	want(t, "an escape cancelled by the next", screen(v), []string{"one", "two", "second", "third"})
	fmt.Fprint(v, "\x1b")
	fmt.Fprint(v, "\x1b[0m\r\nfourth")
	want(t, "a lone ESC cancelled by the next", screen(v), []string{"one", "two", "second", "third", "fourth"})
	fmt.Fprint(v, "\r\n\xc3")
	fmt.Fprint(v, "\xa9!")
	want(t, "a rune across two writes", screen(v)[5:], []string{"é!"})
}

func TestTerminalRefusesEveryOtherEscape(t *testing.T) {
	for _, bad := range []string{
		"\x1b[1J", "\x1b[2J", "\x1b[1K", "\x1b[2K", "\x1b[?1049h", "\x1b[?25x", "\x1b[1;2A", "\x1b[5n", "\x1b[38;5;1m",
		"\x1b[3B", "\x1b[s", "\x1bc", "\x1b]0;t\x07", "\t", "\x07", "\x08", "\x7f", "\u009b2J", "\u0085",
	} {
		rec := &recordTB{TB: t}
		fmt.Fprint(New(rec, 20, 4), bad)
		if len(rec.errs) == 0 {
			t.Errorf("the terminal took %q", bad)
		}
	}
	rec := &recordTB{TB: t}
	fmt.Fprint(New(rec, 20, 4), "\x1b[3A\x1b[2M\x1b[1;1H\x1b[H\x1b[6n\x1b[0;1;2;4;7;31;91m\x1b[0m\x1b[K\x1b[J\x1b[?2026h\x1b[?2026l\x1b[?25l\x1b[?25h\r\nok")
	if len(rec.errs) != 0 {
		t.Fatalf("the terminal refused what it takes: %s", strings.Join(rec.errs, "; "))
	}
}

// TestATerminalThatTakesThePaletteTakesItsDepths: with Palette set, the
// colours a palette paints at every depth are taken, foreground and
// background, and the text after them is drawn; a malformed one is still
// refused, and once Palette is cleared the depth codes are refused again.
func TestATerminalThatTakesThePaletteTakesItsDepths(t *testing.T) {
	rec := &recordTB{TB: t}
	v := New(rec, 20, 4)
	v.Palette = true
	fmt.Fprint(v, "\x1b[38;5;255;48;5;24ma\x1b[38;2;232;20;1;48;2;1;2;3mb\x1b[44;104;49mc\x1b[0m")
	if len(rec.errs) != 0 {
		t.Fatalf("the terminal refused a palette's colours: %s", strings.Join(rec.errs, "; "))
	}
	want(t, "the text after the colours", screen(v), []string{"abc"})
	for _, bad := range []string{"\x1b[38;5m", "\x1b[38;2;1;2m", "\x1b[38;9;1m", "\x1b[38;5;256m"} {
		rec := &recordTB{TB: t}
		v := New(rec, 20, 4)
		v.Palette = true
		fmt.Fprint(v, bad)
		if len(rec.errs) == 0 {
			t.Errorf("the terminal took %q", bad)
		}
	}
	v.Palette = false
	fmt.Fprint(v, "\x1b[38;5;1m")
	if len(rec.errs) == 0 {
		t.Fatal("the terminal took a depth code with Palette cleared")
	}
}

// An erase to the line's end blanks the cursor's row from the cursor on, and
// one to the screen's foot that and every row below; the synchronized
// update's bracket and the cursor's hiding are kept.
func TestTerminalErasesAndKeepsTheUpdateAndCursorState(t *testing.T) {
	w := New(t, 20, 4)
	fmt.Fprint(w, "first row\r\nsecond row\r\nthird row\x1b[1A\rsec\x1b[K")
	want(t, "an erase to the line's end", w.Screen()[:3], []string{"first row", "sec", "third row"})
	fmt.Fprint(w, "\x1b[1A\rfi\x1b[J")
	want(t, "an erase to the foot", w.Screen()[:3], []string{"fi", "", ""})
	fmt.Fprint(w, "\x1b[?2026h\x1b[?25l")
	if !w.Synced || !w.CursorHidden {
		t.Fatalf("the update's bracket or the hidden cursor was not kept: %v %v", w.Synced, w.CursorHidden)
	}
	fmt.Fprint(w, "\x1b[?2026l\x1b[?25h")
	if w.Synced || w.CursorHidden {
		t.Fatalf("the bracket's end or the shown cursor was not kept: %v %v", w.Synced, w.CursorHidden)
	}
}
