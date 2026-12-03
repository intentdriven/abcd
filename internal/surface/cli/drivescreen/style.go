package drivescreen

import (
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
)

// Look is how the drive draws for the person reading it (--accessible).
type Look int

const (
	// LookStandard is the sixteen colours, dim for secondary text.
	LookStandard Look = iota
	// LookHighContrast is no dim anywhere, bright colours, bold marks and a
	// word beside every mark.
	LookHighContrast
	// LookPlain is plain lines, as for a pipe: no escape byte at all.
	LookPlain
)

// looks is each look's name as --accessible takes it, in the order a person
// would step through them.
var looks = [...]string{
	LookStandard:     "standard",
	LookHighContrast: "high-contrast",
	LookPlain:        "plain",
}

// String is l's name as --accessible takes it.
func (l Look) String() string {
	if l < 0 || int(l) >= len(looks) {
		return "standard"
	}
	return looks[l]
}

// ParseLook is the look --accessible names, and false for any other word.
func ParseLook(s string) (Look, bool) {
	for l, name := range looks {
		if s == name {
			return Look(l), true
		}
	}
	return LookStandard, false
}

// LookNames are the words --accessible takes, for its help and its refusal.
func LookNames() []string { return append([]string(nil), looks[:]...) }

// Style is how a span of a line is painted: at most one hue and any of the
// attributes. A hue is a second channel and never the only one: every state
// is also a mark and a word in the same place. Its fields are unexported, so
// the only styles there are the ones below and their combinations by And: no
// hue the painter does not know can be written. The zero Style is unstyled.
type Style struct {
	hue   hue
	attrs attrs
}

// hue is one of the five colours, or none.
type hue uint8

const (
	noHue hue = iota
	green
	red
	yellow
	cyan
	magenta
)

// attrs are the attributes as bits.
type attrs uint8

const (
	bold attrs = 1 << iota
	dim
	underline
	reverse
	strong
)

// The hues, one per kind of state (F-5 of lab-261121165511-eb3da77), and the
// attributes. They are never assigned.
var (
	// Green is done.
	Green = Style{hue: green}
	// Red is failed.
	Red = Style{hue: red}
	// Yellow is waiting or retried.
	Yellow = Style{hue: yellow}
	// Cyan is running.
	Cyan = Style{hue: cyan}
	// Magenta is the person's.
	Magenta = Style{hue: magenta}

	// Bold is bold in every look but plain.
	Bold = Style{attrs: bold}
	// Dim is secondary text: dim in the standard look and normal in high
	// contrast. It is never set on a state or on what a person must read to
	// act.
	Dim = Style{attrs: dim}
	// Underline underlines.
	Underline = Style{attrs: underline}
	// Reverse is reverse video: a bar or a selection.
	Reverse = Style{attrs: reverse}
	// Strong is a mark: bold in high contrast and normal in the standard look.
	Strong = Style{attrs: strong}
)

// And is s with every attribute of more added, and the hue of the last of
// more that has one.
func (s Style) And(more ...Style) Style {
	for _, m := range more {
		s.attrs |= m.attrs
		if m.hue != noHue {
			s.hue = m.hue
		}
	}
	return s
}

// has reports whether s carries the attribute a.
func (s Style) has(a attrs) bool { return s.attrs&a != 0 }

// Span is a run of a line in one style.
type Span struct {
	Text  string
	Style Style
}

// Line is a line as spans. Its text is the drive's own or already fitted:
// Paint masks every span again, so nothing it is handed can reach the
// terminal as a control code, but it cuts nothing.
type Line []Span

// text is l's text with no style and no mask, for measuring and for tests; it
// is never written: Paint is the one way a line reaches the terminal.
func (l Line) text() string {
	var b strings.Builder
	for _, s := range l {
		b.WriteString(s.Text)
	}
	return b.String()
}

// Width is the columns l takes in f, measured as Paint draws it, masked.
func (f Frame) Width(l Line) int {
	n := 0
	for _, s := range l {
		n += f.Columns(f.Mask(s.Text))
	}
	return n
}

// FitLine is l masked and cut to at most width columns: the spans that fit
// whole, the head of the span the cut lands in, a blank before the cut
// dropped, and the ellipsis in that span's style. A line that fits is left
// whole.
func (f Frame) FitLine(l Line, width int) Line {
	out := make(Line, 0, len(l))
	if f.Width(l) <= width {
		for _, s := range l {
			out = append(out, Span{f.Mask(s.Text), s.Style})
		}
		return out
	}
	if width <= 0 {
		return out
	}
	ell := f.Ellipsis()
	room := width - f.Columns(ell)
	used := 0
	for _, s := range l {
		t := f.Mask(s.Text)
		if w := f.Columns(t); used+w <= room {
			out = append(out, Span{t, s.Style})
			used += w
			continue
		}
		keep, _ := f.take(t, max(0, room-used))
		keep = strings.TrimRight(keep, " ")
		if keep != "" {
			out = append(out, Span{keep, s.Style})
		} else {
			// The cut lands at this span's start: a blank ending the spans
			// before it would stand before the ellipsis, so it goes too.
			for len(out) > 0 {
				last := &out[len(out)-1]
				last.Text = strings.TrimRight(last.Text, " ")
				if last.Text != "" {
					break
				}
				out = out[:len(out)-1]
			}
		}
		used = f.Width(out)
		if e, _ := f.take(ell, width-used); e != "" {
			out = append(out, Span{e, s.Style})
		}
		break
	}
	return out
}

// PadLine is l fitted to width and filled with spaces in the style pad to
// exactly width columns: a bar's row.
func (f Frame) PadLine(l Line, width int, pad Style) Line {
	l = f.FitLine(l, width)
	if w := f.Width(l); w < width {
		l = append(l, Span{strings.Repeat(" ", width-w), pad})
	}
	return l
}

// sgr is the parameters f paints s with, in a fixed order, or "" for none.
func (f Frame) sgr(s Style) string {
	if f.Look == LookPlain {
		return ""
	}
	hc := f.Look == LookHighContrast
	var codes []string
	if s.has(bold) || (hc && s.has(strong)) {
		codes = append(codes, "1")
	}
	if !hc && s.has(dim) && !s.has(bold) {
		codes = append(codes, "2")
	}
	if s.has(underline) {
		codes = append(codes, "4")
	}
	if s.has(reverse) {
		codes = append(codes, "7")
	}
	if s.hue != noHue && f.Color != term.Mono {
		base := 30
		if hc {
			base = 90
		}
		codes = append(codes, strconv.Itoa(base+hueColour[s.hue]))
	}
	return strings.Join(codes, ";")
}

// hueColour is each hue's offset among the eight ANSI colours, one entry for
// every value the hue type has.
var hueColour = [...]int{noHue: 0, green: 2, red: 1, yellow: 3, cyan: 6, magenta: 5}

// Paint is l as f writes it. Each change of style opens with a full reset
// (CSI 0;…m) and a styled line ends with one, so no style leaks into the next
// line. The plain look writes the text alone, with no escape byte, and a frame
// with colour off writes no colour code but keeps bold, dim and reverse
// video, so a bar is still a bar (criterion 4b). Every span is masked first.
func (f Frame) Paint(l Line) string {
	var b strings.Builder
	cur := ""
	for _, s := range l {
		if s.Text == "" {
			continue
		}
		if codes := f.sgr(s.Style); codes != cur {
			if codes == "" {
				b.WriteString("\x1b[0m")
			} else {
				b.WriteString("\x1b[0;" + codes + "m")
			}
			cur = codes
		}
		b.WriteString(f.Mask(s.Text))
	}
	if cur != "" {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// Mark is the state an outcome, a card line or the status bar shows.
type Mark int

const (
	// MarkDone is a landed or merged issue.
	MarkDone Mark = iota
	// MarkFailed is a round that failed.
	MarkFailed
	// MarkRetried is an issue done after a failed round.
	MarkRetried
	// MarkWaiting is a wait, or a retry pending.
	MarkWaiting
	// MarkRunning is the stage or the drive at work.
	MarkRunning
	// MarkYours is a hand-back, a hold or a question: the person's.
	MarkYours
	// MarkNotStarted is an issue the drive has not reached.
	MarkNotStarted
	// MarkKept is an issue the person kept to do themselves.
	MarkKept

	markCount
)

// marks are each state's glyph under the Unicode and the ASCII set, its word
// and its hue. No state is dim, and the ASCII glyphs that are alike (- for
// not started and kept) are told apart by the word, which every look but the
// standard one under Unicode writes beside the mark.
var marks = [markCount]struct {
	unicode, ascii, word string
	hue                  Style
}{
	MarkDone:       {"✓", "ok", "done", Green},
	MarkFailed:     {"✗", "x", "failed", Red},
	MarkRetried:    {"↻", "r", "retried", Yellow},
	MarkWaiting:    {"⋯", "..", "waiting", Yellow},
	MarkRunning:    {"▸", ">", "running", Cyan},
	MarkYours:      {"!", "!", "yours", Magenta},
	MarkNotStarted: {"◦", "-", "not started", Style{}},
	MarkKept:       {"–", "-", "kept", Style{}},
}

// Marks are every state, for a legend and for tests.
func Marks() []Mark {
	out := make([]Mark, markCount)
	for i := range out {
		out[i] = Mark(i)
	}
	return out
}

// Glyph is m's glyph in f.
func (f Frame) Glyph(m Mark) string {
	if f.ASCII() {
		return marks[m].ascii
	}
	return marks[m].unicode
}

// Word is m's word: what its glyph says.
func (m Mark) Word() string { return marks[m].word }

// Style is the style m's glyph is painted in: bold, a mark's weight, and its
// hue.
func (m Mark) Style() Style { return Bold.And(Strong, marks[m].hue) }

// Wordy reports whether f writes a word beside every mark: in high contrast,
// in plain, and wherever the ASCII glyphs are drawn, whose two dashes would
// otherwise read alike.
func (f Frame) Wordy() bool { return f.Look != LookStandard || f.ASCII() }

// MarkSpans are m as f draws it where a state is shown: its glyph, and where
// f is wordy the word beside it in the mark's hue.
func (f Frame) MarkSpans(m Mark) Line {
	l := Line{{f.Glyph(m), m.Style()}}
	if f.Wordy() {
		l = append(l, Span{" " + m.Word(), marks[m].hue})
	}
	return l
}

// Ellipsis is the glyph that ends a cut line.
func (f Frame) Ellipsis() string {
	if f.ASCII() {
		return "..."
	}
	return "…"
}

// Sep is the separator between the parts of a line, a space each side.
func (f Frame) Sep() string {
	if f.ASCII() {
		return " - "
	}
	return " · "
}

// spinner is the running stage's spinner, drawn at five frames a second.
var spinner = [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner is the running mark at frame n: a turning glyph where f animates,
// and the running glyph where it does not (the ASCII set and plain output have
// no spinner).
func (f Frame) Spinner(n int) string {
	if !f.Animates() {
		return f.Glyph(MarkRunning)
	}
	return spinner[(n%len(spinner)+len(spinner))%len(spinner)]
}

// Animates reports whether f draws a spinner: at a terminal, under the
// Unicode glyphs, in a look that is not plain.
func (f Frame) Animates() bool { return !f.Plain() && !f.ASCII() }
