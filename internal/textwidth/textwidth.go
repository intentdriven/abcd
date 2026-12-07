// Package textwidth is the one display-width measure and word wrap: how many
// terminal columns plain text occupies, and how words are laid into lines of at
// most a given width. The banner wraps its tagline with it, and the question
// limits (internal/core/question) estimate a question's rows with it, so the
// two measure text the same way.
//
// It is a pure leaf: no terminal I/O, no environment, no state. That is what
// lets the transport-agnostic core import it without depending on a package
// that holds raw-mode code (spc-2610030944505997, open question 2, decided (a)).
package textwidth

import (
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

// Columns counts the terminal columns plain text occupies (dcn-2612021739058762):
// East Asian wide and fullwidth runes take two; the first two nonspacing or
// enclosing marks on a rune take none, since they are drawn on it; every other
// rune takes one, the East Asian ambiguous ones among them, as the default of
// UAX 11 has it. A third mark on a rune and each after it take one, and so
// does a mark with no rune before it to be drawn on (at the start, after a
// control or a line break), so a run of marks of any length is measured and
// cut like other text. U+FE0F, the emoji selector, after a rune that can be an
// emoji and is not already wide, takes the column the picture adds. It
// measures plain text only; an escape sequence is counted rune by rune, so
// callers measure text before any styling is applied.
func Columns(s string) int { return Measure{}.Columns(s) }

// WideColumns is Columns for a terminal set to draw East Asian ambiguous runes
// two columns wide: such a rune counts two, a mark as Columns counts it. It is
// the measure for text a program did not write, where it cannot choose its
// runes to be one column under either rule.
func WideColumns(s string) int { return Measure{AmbiguousWide: true}.Columns(s) }

// Measure is the one rule with its one choice: whether East Asian ambiguous
// runes count two. Its methods are the package's measure, cut and fill under
// that choice, so a caller that must count ambiguous runes wide (the drive
// display under its ASCII glyphs) cuts and fills with the same primitives as
// every other caller. The zero Measure is Columns'.
type Measure struct {
	AmbiguousWide bool
}

// Columns is s's columns under m.
func (m Measure) Columns(s string) int {
	mt := meter{ambiguousWide: m.AmbiguousWide}
	n := 0
	for _, r := range s {
		n += mt.next(r)
	}
	return n
}

// Take is the longest head of s no wider than limit columns, and its width: a
// wide rune is never split, a rune's free marks stay with it, and a run of
// marks is stopped at the limit.
func (m Measure) Take(s string, limit int) (string, int) {
	mt := meter{ambiguousWide: m.AmbiguousWide}
	cols := 0
	for i, r := range s {
		w := mt.next(r)
		if cols+w > limit {
			return s[:i], cols
		}
		cols += w
	}
	return s, cols
}

// Fit is the package's Fit under m.
func (m Measure) Fit(s string, limit int, ellipsis string) string {
	if m.Columns(s) <= limit {
		return s
	}
	room := limit - m.Columns(ellipsis)
	if room < 0 {
		return ""
	}
	head, _ := m.Take(s, room)
	return strings.TrimRight(validRunes(head), " ") + ellipsis
}

// wordBack is how many columns FitWords moves a cut back at most to end on a
// space.
const wordBack = 10

// FitWords is Fit for a title: where the cut lands inside a word and a space
// stands no more than ten columns back, in the second half of what is kept,
// the cut moves back to that space, so a title is not left on a stub of a
// word; and a clause's punctuation left before the ellipsis is dropped with
// the blank.
func (m Measure) FitWords(s string, limit int, ellipsis string) string {
	if m.Columns(s) <= limit {
		return s
	}
	room := limit - m.Columns(ellipsis)
	if room < 0 {
		return ""
	}
	head, cols := m.Take(s, room)
	if !strings.HasPrefix(s[len(head):], " ") {
		if sp := strings.LastIndexByte(head, ' '); sp > 0 {
			kept := m.Columns(head[:sp])
			if cols-kept <= wordBack && 2*kept >= cols {
				head = head[:sp]
			}
		}
	}
	return strings.TrimRight(validRunes(head), " ,;:") + ellipsis
}

// Greedy is the package's Greedy under m.
func (m Measure) Greedy(words []string, limit int) []string {
	return m.fill(words, limit, limit)
}

// validRunes is s with each invalid byte written as U+FFFD, as a cut has
// always written it.
func validRunes(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(r)
	}
	return b.String()
}

// freeMarks is how many marks on one rune take no column.
const freeMarks = 2

// meter measures text a rune at a time, keeping what a mark needs: whether a
// rune stands before it to be drawn on, how many marks that rune carries, and
// whether U+FE0F may widen it.
type meter struct {
	ambiguousWide bool
	based         bool // a rune stands for the next mark to be drawn on
	marks         int  // the marks on it so far
	widen         bool // U+FE0F as its first mark adds a column
}

// next is r's columns, given every rune before it.
func (m *meter) next(r rune) int {
	if unicode.In(r, unicode.Mn, unicode.Me) {
		if !m.based {
			return 1
		}
		m.marks++
		if m.marks > freeMarks {
			return 1
		}
		if r == 0xFE0F && m.marks == 1 && m.widen {
			return 1
		}
		return 0
	}
	if r < 0x20 || r >= 0x7f && r <= 0x9f || r == 0x2028 || r == 0x2029 {
		// A control or a line break: a mark after it has nothing to sit on.
		m.based, m.marks, m.widen = false, 0, false
		return 1
	}
	w := 1
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		w = 2
	case width.EastAsianAmbiguous:
		if m.ambiguousWide {
			w = 2
		}
	}
	m.based, m.marks, m.widen = true, 0, w == 1 && emojiBase(r)
	return w
}

// Wrap word-wraps s into lines of at most limit display columns and never
// breaks a word; a word wider than limit stands alone on its line. The wrap is
// balanced: it keeps the fewest lines a greedy wrap at limit needs, then
// narrows the measure while that count holds, so the last line is never a
// stranded word.
func Wrap(s string, limit int) []string {
	words := strings.Fields(s)
	longest := 0
	for _, w := range words {
		longest = max(longest, Columns(w))
	}
	lines := Greedy(words, limit)
	for measure := limit - 1; measure >= longest; measure-- {
		narrower := Greedy(words, measure)
		if len(narrower) > len(lines) {
			break
		}
		lines = narrower
	}
	return lines
}

// Greedy fills each line with as many words as fit within limit display
// columns, one space between words; a word wider than limit stands alone.
func Greedy(words []string, limit int) []string {
	return Measure{}.fill(words, limit, limit)
}

// Hang lays one line of text out for a hanging indent: s comes back unchanged
// when it fits within first columns, its runs of spaces and its leading indent
// included, and otherwise breaks only at a space, the first line at most first
// columns and each later line at most rest, the caller indenting the later
// lines. No blank is carried to either side of a break, and a word wider than
// its line stands alone. The status board lays every row with it
// (iss-2610031207397996).
func Hang(s string, first, rest int) []string {
	return Measure{}.fill(strings.Split(s, " "), first, rest)
}

// fill is the one greedy fill Greedy and Hang share: words joined by one space,
// the first line at most first columns and every later line at most rest. An
// empty word is a second space in a run (Hang splits on single spaces); it is
// kept inside a line and dropped where the line breaks.
func (m Measure) fill(words []string, first, rest int) []string {
	var lines []string
	limit := first
	line, cols, started := "", 0, false
	for _, w := range words {
		wc := m.Columns(w)
		switch {
		case !started:
			if w == "" && len(lines) > 0 {
				continue
			}
			line, cols, started = w, wc, true
		case cols+1+wc <= limit:
			line, cols = line+" "+w, cols+1+wc
		default:
			lines = append(lines, strings.TrimRight(line, " "))
			limit = rest
			line, cols, started = w, wc, w != ""
		}
	}
	if started {
		lines = append(lines, line)
	}
	return lines
}

// Fit returns s whole when it takes at most limit columns, and otherwise s cut
// by display width and ended with ellipsis, the whole within limit: a wide rune
// is never split, and a space left before the cut is dropped. When the limit
// holds the ellipsis and nothing more, the ellipsis alone says a text was cut;
// when it cannot hold even that, nothing is drawn. It is how the
// status board fits a title to one line (spc-2610031844142274).
func Fit(s string, limit int, ellipsis string) string {
	return Measure{}.Fit(s, limit, ellipsis)
}

// Break splits s into pieces of at most limit display columns each, never
// splitting a wide rune: the way a word wider than any line is laid out when it
// must not run past the window. A limit below one leaves s whole. Each piece
// is measured on its own, so a mark that starts one, with no rune before it in
// that piece, counts the column it takes there.
func Break(s string, limit int) []string {
	if limit < 1 || Columns(s) <= limit {
		return []string{s}
	}
	var out []string
	var b strings.Builder
	cols := 0
	var m meter
	for _, r := range s {
		w := m.next(r)
		if cols+w > limit && cols > 0 {
			out = append(out, b.String())
			b.Reset()
			cols, m = 0, meter{}
			w = m.next(r)
		}
		b.WriteRune(r)
		cols += w
	}
	return append(out, b.String())
}
