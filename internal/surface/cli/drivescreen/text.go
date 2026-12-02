// Package drivescreen draws what `abcd drain --drive` shows a person
// (itd-2611141610192096, spc-2611251805244246). It only draws: its inputs are
// its own small types, a Frame (the window, the look, the locale, the colour
// rung) and a time, and its outputs are lines. It reads no environment, no
// clock and no file descriptor, and it knows nothing of the loop: the surface
// maps the loop's values onto these types and writes the lines.
//
// Text the drive did not write (a title, a reason, a path, a profile's name)
// is masked first, then measured, then cut, since the mask can change a
// text's width. Width is internal/textwidth's one rule
// (dcn-2612021739058762): a wide rune two columns, a mark none, every other
// rune one. A line never wraps, because it is cut to one column less than the
// window before it is written: a line that exactly fills the window leaves
// some terminals' cursor on the next row.
//
// Where a terminal may draw ambiguous runes wide (Frame.ASCII), the drive
// draws its own marks and glyphs in ASCII, each one column under either rule,
// and counts an ambiguous rune of foreign text as two. Where the locale is not
// UTF-8 it also masks every rune of foreign text past ASCII as '?', so no byte
// of it reaches a terminal of 8-bit codes, which reads 0x9B as a control.
//
// The package redacts nothing. The surface hands it every text a record or the
// loop wrote with the home already redacted, as the loop's sentences are
// today; the package masks what it is given and draws it.
package drivescreen

import (
	"fmt"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// MinWidth is the narrowest window lines are fitted to. The intent's scope is
// 50 columns or more; down to this the same cut applies, and below it the
// drive writes plain lines.
const MinWidth = 20

// Frame is the window the drive's lines are drawn for, and how.
type Frame struct {
	// Cols and Rows are the window's size. Cols below MinWidth (0 for output
	// that is no terminal) makes the frame plain: nothing is cut or wrapped
	// and ids are whole.
	Cols, Rows int
	// Look is the accessibility look (--accessible).
	Look Look
	// Color is the colour rung term.ResolveColorMode gave: term.Mono draws no
	// colour code. Whatever the rung, only the sixteen colours are used.
	Color term.ColorMode
	// UTF8 is set where the locale takes UTF-8 (term.UTF8Locale). The zero
	// value, a locale of ASCII alone, is the one that can draw nothing wrong.
	UTF8 bool
	// AmbiguousWide is set where the terminal answered that it draws an East
	// Asian ambiguous rune two columns wide (spc-2611251808081374).
	AmbiguousWide bool
}

// Plain reports whether f is plain output: no window to fit lines to, or the
// plain look, which writes lines as for a pipe.
func (f Frame) Plain() bool { return f.Cols < MinWidth || f.Look == LookPlain }

// ASCII reports whether f draws the ASCII marks and glyphs: where the locale
// is not UTF-8, in the plain look, and where the terminal draws ambiguous runes
// wide.
func (f Frame) ASCII() bool { return !f.UTF8 || f.Look == LookPlain || f.AmbiguousWide }

// Room is the columns one line may take in f: one less than the window.
func (f Frame) Room() int { return f.Cols - 1 }

// Columns is the columns s takes in f: textwidth.Columns, and under the ASCII
// glyphs textwidth.WideColumns, so an ambiguous rune of foreign text counts
// two. Every rune the drive itself writes under those glyphs is ASCII and
// counts one either way.
func (f Frame) Columns(s string) int {
	if f.ASCII() {
		return textwidth.WideColumns(s)
	}
	return textwidth.Columns(s)
}

// Fit is s as one line of f: masked, and cut to the room at a terminal, or
// whole in plain output.
func (f Frame) Fit(s string) string {
	if f.Plain() {
		return f.Mask(s)
	}
	return f.Cut(s, f.Room())
}

// Cut is s masked and cut to at most width columns. A line that fits is left
// alone. A longer one keeps its head and ends with the ellipsis; where the cut
// lands inside a word and a space stands a little before it, the cut moves
// back to the space, so a title is not left on a stub of a word, and a blank
// or a clause's punctuation left before the ellipsis is dropped. A wide rune
// is never split and a mark stays on its letter.
func (f Frame) Cut(s string, width int) string {
	s = f.Mask(s)
	if f.Columns(s) <= width {
		return s
	}
	if width <= 0 {
		return ""
	}
	ell := f.Ellipsis()
	room := width - f.Columns(ell)
	if room <= 0 {
		// Only the ASCII ellipsis can be wider than the room asked for.
		return strings.Repeat(".", width)
	}
	head, cols := f.take(s, room)
	rest := s[len(head):]
	if !strings.HasPrefix(rest, " ") {
		if sp := strings.LastIndexByte(head, ' '); sp > 0 {
			if back := cols - f.Columns(head[:sp]); back <= wordBack && 2*f.Columns(head[:sp]) >= cols {
				head = head[:sp]
			}
		}
	}
	return strings.TrimRight(head, " ,;:") + ell
}

// wordBack is how many columns a cut moves back at most to end on a space.
const wordBack = 10

// take is the longest head of s no wider than width columns, and its width.
func (f Frame) take(s string, width int) (string, int) {
	cols := 0
	for i, r := range s {
		w := f.Columns(string(r))
		if cols+w > width {
			return s[:i], cols
		}
		cols += w
	}
	return s, cols
}

// Wrap is s masked and laid into lines of at most width columns, broken only
// at spaces; a word wider than the width stands on a line of its own, whole.
// A width below one leaves s on one line.
func (f Frame) Wrap(s string, width int) []string {
	s = f.Mask(s)
	if width < 1 {
		return []string{s}
	}
	var lines []string
	line, cols := "", 0
	for _, w := range strings.Split(s, " ") {
		if w == "" {
			continue
		}
		wc := f.Columns(w)
		switch {
		case line == "":
			line, cols = w, wc
		case cols+1+wc <= width:
			line, cols = line+" "+w, cols+1+wc
		default:
			lines = append(lines, line)
			line, cols = w, wc
		}
	}
	if line != "" || len(lines) == 0 {
		lines = append(lines, line)
	}
	return lines
}

// Pad is s with spaces after it to width columns; s wider than that comes back
// as it is. It measures and does not mask: s is a line f already fitted.
func (f Frame) Pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-f.Columns(s)))
}

// Mask is text the drive did not write made safe to measure and draw in f:
// every control code, hidden rune and line separator masked
// (termsafe.SanitizeLine), and, where the locale is not UTF-8, each rune past
// ASCII as '?'.
func (f Frame) Mask(s string) string {
	s = termsafe.SanitizeLine(s)
	if f.UTF8 {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r >= 0x80 {
			return '?'
		}
		return r
	}, s)
}

// Clock is a time as a line shows it: at a terminal the hour and minute on
// this machine's clock, which t carries as its location, since it is read
// against the clock in the room; in plain output the instant in UTC with its
// zone, as the log writes it.
func (f Frame) Clock(t time.Time) string {
	if f.Plain() {
		return t.UTC().Format(time.RFC3339)
	}
	return t.Format("15:04")
}

// Elapsed is a span as every line but the status bar's state writes it:
// 42s, 5m, 2h44m. A negative span reads 0s.
func Elapsed(d time.Duration) string {
	s := int64(max(0, d.Round(time.Second)/time.Second))
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm", s/60)
	}
	return fmt.Sprintf("%dh%02dm", s/3600, s%3600/60)
}

// shortDigits is how many of an id's last digits its short form shows when no
// other id the drive has shown shares them.
const shortDigits = 4

// IDs are the record ids a drive has shown, so that their short forms are told
// apart (dcn-2612021739040334): an id reads as its last four digits, and two
// that share those are each lengthened one digit at a time to the shortest
// ending no other shares, up to the whole id. A short id is only ever shown;
// nothing takes one as input.
type IDs struct {
	digits map[string]string
}

// Add records id as one the drive has shown.
func (ids *IDs) Add(id string) {
	if ids.digits == nil {
		ids.digits = map[string]string{}
	}
	ids.digits[id] = idDigits(id)
}

// short is id's short ending, or id itself where it has no more than four
// digits or no ending of its digits tells it apart (an issue's and a run's id
// with the same digits).
func (ids *IDs) short(id string) string {
	d := idDigits(id)
	if len(d) <= shortDigits {
		return id
	}
	for n := shortDigits; n < len(d); n++ {
		end, shared := d[len(d)-n:], false
		for other, od := range ids.digits {
			if other != id && strings.HasSuffix(od, end) {
				shared = true
				break
			}
		}
		if !shared {
			return end
		}
	}
	return id
}

// ShortID is id as f shows it on the card and in a list: in plain output
// whole; at a terminal the ending that tells it apart from every other id in
// ids. An id is masked like any text the drive did not write.
func (f Frame) ShortID(ids *IDs, id string) string {
	if f.Plain() {
		return f.Mask(id)
	}
	return f.Mask(ids.short(id))
}

// idDigits is the run of digits an id ends with, after its last '-'.
func idDigits(id string) string {
	i := len(id)
	for i > 0 && id[i-1] >= '0' && id[i-1] <= '9' {
		i--
	}
	if i == 0 || id[i-1] != '-' {
		return ""
	}
	return id[i:]
}
