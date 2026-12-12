// Package vttest is a terminal for tests: it takes what a program writes to a
// window and keeps the window's rows, its scrollback and its cursor, so a test
// can read the screen a person would see (spc-2611251805244246, step 9). It is
// a test helper beside ptytest: no production package imports it.
//
// It takes the few controls the drive display is meant to send, and fails the
// test on any other: carriage return; line feed, which it takes as a terminal
// with output processing on does, to the start of the next row; cursor up
// (CSI n A), which stops at the screen's top row; cursor position (CSI r;c H);
// delete lines (CSI n M); erase to the line's end (CSI K) and to the screen's
// foot (CSI J); the synchronized update's bracket (CSI ? 2026 h and l) and
// the cursor's hiding and showing (CSI ? 25 l and h), which it keeps as
// Synced and CursorHidden; the cursor-position question (CSI 6 n), which it
// answers on Read; and the colour and attribute codes the drive paints with
// (CSI … m). Every other escape, control byte or C1 control rune is reported
// through the test, so a writer that sends one fails the test that drew it.
//
// A row that a line ran past is marked as wrapped, as a terminal marks it, and
// a resize lays the lines out again at the new width (a terminal that
// reflows), keeping the cursor with its text and the foot of the text on the
// window's last row; NoReflow keeps each row, cut, instead. Rune widths are
// internal/textwidth's rule, the one the drive measures by; Narrow draws as
// most terminals do instead.
package vttest

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/textwidth"
)

// Style is the attributes and colour a cell was written in.
type Style struct {
	Bold, Dim, Underline, Reverse bool
	// FG is the foreground's SGR code (30 to 37, 90 to 97), 38 for a palette
	// colour a Palette terminal took, 0 for the default.
	FG int
}

// cell is one rune with the marks drawn on it, in one or two columns.
type cell struct {
	text  string
	width int
	style Style
}

// row is one row of the window or the scrollback. wrapped is set where the
// text ran past the row's end onto the next row, as a terminal marks it, so a
// reflow joins the two.
type row struct {
	cells   []cell
	wrapped bool
}

// columns is how many columns r's cells take.
func (r row) columns() int {
	n := 0
	for _, c := range r.cells {
		n += c.width
	}
	return n
}

func (r row) String() string {
	var b strings.Builder
	for _, c := range r.cells {
		b.WriteString(c.text)
	}
	return b.String()
}

// Terminal is a window of cols by rows with a scrollback above it. Set its
// options before the first write.
type Terminal struct {
	// Narrow draws a rune past ASCII in one column and a mark in none, as
	// most terminals do, in place of internal/textwidth's rule.
	Narrow bool
	// AmbiguousWide draws an East Asian ambiguous rune in two columns.
	AmbiguousWide bool
	// NoReflow keeps each row on a resize, cut at a narrower width, as a
	// terminal that does not reflow does.
	NoReflow bool
	// Silent answers no question.
	Silent bool
	// Palette takes the colours a palette paints at each depth: 38;5;n and
	// 38;2;r;g;b for the foreground, which read as FG 38, and the background
	// codes (40 to 49, 100 to 107, 48;5;n, 48;2;r;g;b), which no cell keeps.
	// Art drawn at the terminal's depth paints with them; a writer whose
	// painting is held to the 16 foreground codes leaves it clear.
	Palette bool

	t          testing.TB
	cols, rows int
	// all is the scrollback and the screen; the screen is all[top:], at most
	// rows long, and the rows past its end are blank.
	all []row
	top int
	// The cursor is on all[cy] at column cx. pending is set where the last
	// rune filled the row's last column: the cursor stands past it until the
	// next rune wraps or a control moves it.
	cy, cx  int
	pending bool
	style   Style
	// partial is an escape or a rune a write ended inside of, held for the
	// next, as a terminal holds it.
	partial []byte
	answers []byte
	writes  int
	// Synced is true inside a synchronized update's bracket, and
	// CursorHidden while the cursor is hidden.
	Synced, CursorHidden bool
}

// New is a terminal of cols by rows, blank, with the cursor at its top left.
func New(t testing.TB, cols, rows int) *Terminal {
	return &Terminal{t: t, cols: max(1, cols), rows: max(1, rows), all: []row{{}}}
}

// Size is the window's columns and rows.
func (v *Terminal) Size() (cols, rows int) { return v.cols, v.rows }

// Writes is how many writes the terminal was sent.
func (v *Terminal) Writes() int { return v.writes }

// Cursor is the cursor's row and column on the screen, from 1.
func (v *Terminal) Cursor() (row, col int) { return v.cy - v.top + 1, v.cx + 1 }

// Read is the terminal's answers to the questions it was sent, and io.EOF
// when it has none.
func (v *Terminal) Read(p []byte) (int, error) {
	if len(v.answers) == 0 {
		return 0, io.EOF
	}
	n := copy(p, v.answers)
	v.answers = v.answers[n:]
	return n, nil
}

// CursorReport reads a whole answer to the cursor-position question,
// ESC [ row ; col R, rows and columns from 1.
func CursorReport(b []byte) (row, col int, ok bool) {
	s, found := strings.CutPrefix(string(b), "\x1b[")
	if !found {
		return 0, 0, false
	}
	s, found = strings.CutSuffix(s, "R")
	if !found {
		return 0, 0, false
	}
	r, c, found := strings.Cut(s, ";")
	if !found {
		return 0, 0, false
	}
	row, err1 := strconv.Atoi(r)
	col, err2 := strconv.Atoi(c)
	if err1 != nil || err2 != nil || row < 1 || col < 1 || strings.ContainsAny(r+c, "+-") {
		return 0, 0, false
	}
	return row, col, true
}

// Write takes what a program writes to the window.
func (v *Terminal) Write(p []byte) (int, error) {
	v.writes++
	b := append(v.partial, p...)
	v.partial = nil
	for len(b) > 0 {
		switch c := b[0]; {
		case c == '\n':
			v.lineFeed()
			b = b[1:]
		case c == '\r':
			v.cx, v.pending = 0, false
			b = b[1:]
		case c == 0x1b:
			n, ok, more := v.escape(b)
			if more {
				v.partial = append([]byte(nil), b...)
				return len(p), nil
			}
			if !ok {
				v.t.Errorf("the terminal was sent an escape it does not take: %q", b[:min(len(b), 12)])
				return len(p), nil
			}
			b = b[n:]
		case c < 0x20 || c == 0x7f:
			v.t.Errorf("the terminal was sent the control byte %#x", c)
			b = b[1:]
		default:
			if !utf8.FullRune(b) {
				v.partial = append([]byte(nil), b...)
				return len(p), nil
			}
			r, n := utf8.DecodeRune(b)
			if r >= 0x80 && r < 0xa0 {
				v.t.Errorf("the terminal was sent the control rune %U", r)
			} else {
				v.put(r)
			}
			b = b[n:]
		}
	}
	return len(p), nil
}

// escape reads the escape at the head of b and does it. more reports an
// escape b ends inside of. An ESC inside one cancels it and starts its own, as
// a terminal's parser takes it, so what was read of the first is dropped.
func (v *Terminal) escape(b []byte) (n int, ok, more bool) {
	if len(b) < 2 {
		return 0, false, true
	}
	switch b[1] {
	case 0x1b:
		return 1, true, false
	case '[':
	default:
		return 0, false, false
	}
	i := 2
	private := i < len(b) && b[i] == '?'
	if private {
		i++
	}
	for i < len(b) && (b[i] >= '0' && b[i] <= '9' || b[i] == ';') {
		i++
	}
	if i == len(b) {
		return 0, false, true
	}
	if b[i] == 0x1b {
		return i, true, false
	}
	params := string(b[2:i])
	if private {
		params = params[1:]
		on := b[i] == 'h'
		switch {
		case b[i] != 'h' && b[i] != 'l':
			return 0, false, false
		case params == "2026":
			v.Synced = on
		case params == "25":
			v.CursorHidden = !on
		default:
			return 0, false, false
		}
		return i + 1, true, false
	}
	switch b[i] {
	case 'K':
		if params != "" && params != "0" {
			return 0, false, false
		}
		v.eraseLine()
	case 'J':
		if params != "" && params != "0" {
			return 0, false, false
		}
		v.eraseLine()
		for y := v.cy + 1; y < len(v.all); y++ {
			v.all[y] = row{}
		}
	case 'A':
		n, ok := count(params)
		if !ok {
			return 0, false, false
		}
		v.cy, v.pending = max(v.top, v.cy-n), false
	case 'M':
		n, ok := count(params)
		if !ok {
			return 0, false, false
		}
		v.deleteLines(n)
	case 'H':
		r, c, _ := strings.Cut(params, ";")
		rn, ok1 := count(r)
		cn, ok2 := count(c)
		if !ok1 || !ok2 || strings.Count(params, ";") > 1 {
			return 0, false, false
		}
		v.cy, v.cx, v.pending = v.top+min(rn, v.rows)-1, min(cn, v.cols)-1, false
		v.ensure(v.cy)
	case 'n':
		if params != "6" {
			return 0, false, false
		}
		if !v.Silent {
			v.answers = fmt.Appendf(v.answers, "\x1b[%d;%dR", v.cy-v.top+1, v.cx+1)
		}
	case 'm':
		if !v.sgr(params) {
			return 0, false, false
		}
	default:
		return 0, false, false
	}
	return i + 1, true, false
}

// count is a parameter that counts, 1 where it is empty or 0.
func count(s string) (int, bool) {
	if s == "" {
		return 1, true
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return max(1, n), true
}

// sgr sets the style from the parameters of CSI … m, and reports false for a
// parameter the drive does not paint with.
func (v *Terminal) sgr(params string) bool {
	if params == "" {
		params = "0"
	}
	s := v.style
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		n, err := strconv.Atoi(ps[i])
		switch {
		case err != nil:
			return false
		case v.Palette && (n == 38 || n == 48):
			k := depth(ps[i+1:])
			if k == 0 {
				return false
			}
			if n == 38 {
				s.FG = 38
			}
			i += k
		case v.Palette && (n >= 40 && n <= 47 || n == 49 || n >= 100 && n <= 107):
		case n == 0:
			s = Style{}
		case n == 1:
			s.Bold = true
		case n == 2:
			s.Dim = true
		case n == 4:
			s.Underline = true
		case n == 7:
			s.Reverse = true
		case n == 22:
			s.Bold, s.Dim = false, false
		case n == 24:
			s.Underline = false
		case n == 27:
			s.Reverse = false
		case n >= 30 && n <= 37 || n >= 90 && n <= 97:
			s.FG = n
		case n == 39:
			s.FG = 0
		default:
			return false
		}
	}
	v.style = s
	return true
}

// depth is how many parameters an extended colour's tail takes: 5;n is two
// and 2;r;g;b is four, each value 0 to 255; 0 where the tail is neither.
func depth(tail []string) int {
	k := 0
	switch {
	case len(tail) >= 2 && tail[0] == "5":
		k = 2
	case len(tail) >= 4 && tail[0] == "2":
		k = 4
	default:
		return 0
	}
	for _, p := range tail[1:k] {
		if n, err := strconv.Atoi(p); err != nil || n < 0 || n > 255 {
			return 0
		}
	}
	return k
}

// eraseLine blanks the cursor's row from the cursor to its end.
func (v *Terminal) eraseLine() {
	r := &v.all[v.cy]
	var keep []cell
	col := 0
	for _, c := range r.cells {
		if col+c.width > v.cx {
			break
		}
		keep, col = append(keep, c), col+c.width
	}
	r.cells, r.wrapped, v.pending = keep, false, false
}

// ensure makes rows of all up to index y.
func (v *Terminal) ensure(y int) {
	for len(v.all) <= y {
		v.all = append(v.all, row{})
	}
}

// lineFeed moves the cursor to the start of the next row, scrolling the
// screen's top row into the scrollback from its last.
func (v *Terminal) lineFeed() {
	v.cy, v.cx, v.pending = v.cy+1, 0, false
	v.ensure(v.cy)
	if v.cy >= v.top+v.rows {
		v.top = v.cy - v.rows + 1
	}
}

// deleteLines deletes n rows from the cursor's down, no further than the
// screen's foot; the rows below move up and blank rows come in at the foot,
// and nothing goes to the scrollback. The row above keeps its wrapped mark, as
// a terminal's does. The cursor goes to the row's first column.
func (v *Terminal) deleteLines(n int) {
	end := min(v.cy+n, v.top+v.rows, len(v.all))
	if v.cy < end {
		v.all = append(v.all[:v.cy], v.all[end:]...)
	}
	v.ensure(v.cy)
	v.cx, v.pending = 0, false
}

// width is the columns r takes written after the cells of the cursor's row
// before it, and whether it is drawn on the cell before it, as a mark is.
func (v *Terminal) width(r rune, before *cell) (int, bool) {
	mark := unicode.In(r, unicode.Mn, unicode.Me)
	if v.Narrow {
		if mark && before != nil {
			return 0, true
		}
		return 1, false
	}
	m := textwidth.Measure{AmbiguousWide: v.AmbiguousWide}
	if !mark || before == nil {
		return m.Columns(string(r)), false
	}
	// A mark: its columns as the one rule counts it after the rune it would
	// be drawn on. None is drawn on it; the emoji selector widens a narrow
	// picture to two; a third mark stands in a column of its own.
	switch d := m.Columns(before.text+string(r)) - m.Columns(before.text); {
	case d == 0:
		return 0, true
	case r == 0xFE0F && utf8.RuneCountInString(before.text) == 1:
		return 1, true
	default:
		return d, false
	}
}

// put writes r at the cursor, over what is there.
func (v *Terminal) put(r rune) {
	var before *cell
	cur := &v.all[v.cy]
	if i := v.cellBefore(*cur); i >= 0 {
		before = &cur.cells[i]
	}
	w, onto := v.width(r, before)
	if onto {
		before.text += string(r)
		before.width += w
		return
	}
	if v.pending || v.cx+w > v.cols && v.cx > 0 {
		v.all[v.cy].wrapped = true
		v.lineFeed()
	}
	v.set(v.cy, v.cx, cell{text: string(r), width: w, style: v.style})
	v.cx += w
	if v.cx >= v.cols {
		v.cx, v.pending = v.cols-1, true
	}
}

// cellBefore is the index of the cell that ends where the cursor stands, the
// one a mark is drawn on, or -1.
func (v *Terminal) cellBefore(r row) int {
	at := v.cx
	if v.pending {
		at = v.cols
	}
	col := 0
	for i, c := range r.cells {
		col += c.width
		if col == at {
			return i
		}
		if col > at {
			break
		}
	}
	return -1
}

// set writes c at column x of row y: a row shorter than x is filled with
// blanks to it, and a wide cell c overwrites half of is blanked.
func (v *Terminal) set(y, x int, c cell) {
	r := &v.all[y]
	for r.columns() < x {
		r.cells = append(r.cells, cell{text: " ", width: 1})
	}
	// Split into the cells before x, those c covers, and those after it.
	var head, tail []cell
	col := 0
	for _, old := range r.cells {
		end := col + old.width
		switch {
		case end <= x:
			head = append(head, old)
		case col >= x+c.width:
			tail = append(tail, old)
		default:
			// Overlapped: what of it lies outside c is blanked.
			for k := col; k < end; k++ {
				switch {
				case k < x:
					head = append(head, cell{text: " ", width: 1})
				case k >= x+c.width:
					tail = append(tail, cell{text: " ", width: 1})
				}
			}
		}
		col = end
	}
	r.cells = append(append(head, c), tail...)
}

// Resize makes the window cols by rows. A terminal that reflows lays its lines
// out again at the new width, the cursor staying with its text, and keeps the
// foot of the text on the window's last row, taking rows back from the
// scrollback where the window grew; one that does not keeps each row, cut.
func (v *Terminal) Resize(cols, rows int) {
	cols, rows = max(1, cols), max(1, rows)
	v.trim()
	if v.NoReflow {
		for i := range v.all {
			r := &v.all[i]
			col := 0
			for j, c := range r.cells {
				if col+c.width > cols {
					r.cells = r.cells[:j]
					break
				}
				col += c.width
			}
			r.wrapped = false
		}
		v.cols, v.rows = cols, rows
		v.cx = min(v.cx, cols-1)
		if v.cy-v.top >= rows {
			v.top = v.cy - rows + 1
		}
		return
	}
	// Join the rows into lines, noting the cursor as a cell of its line and
	// any columns past the line's end.
	type line struct{ cells []cell }
	var lines []line
	curLine, curCell, extra := 0, 0, 0
	for i, r := range v.all {
		if i == 0 || !v.all[i-1].wrapped {
			lines = append(lines, line{})
		}
		l := &lines[len(lines)-1]
		if i == v.cy {
			curLine = len(lines) - 1
			at := v.cx
			if v.pending {
				at = v.cols
			}
			col, k := 0, 0
			for k < len(r.cells) && col+r.cells[k].width <= at {
				col += r.cells[k].width
				k++
			}
			curCell = len(l.cells) + k
			if k == len(r.cells) {
				extra = at - col
			}
		}
		l.cells = append(l.cells, r.cells...)
	}
	var all []row
	cy, cx, pending := 0, 0, false
	for li, l := range lines {
		cur := row{}
		col := 0
		for k, c := range l.cells {
			if col+c.width > cols && col > 0 {
				cur.wrapped = true
				all = append(all, cur)
				cur, col = row{}, 0
			}
			if li == curLine && k == curCell {
				cy, cx = len(all), col
			}
			cur.cells = append(cur.cells, c)
			col += c.width
		}
		if li == curLine && curCell >= len(l.cells) {
			cy, cx = len(all), col+extra
			if cx >= cols {
				cx, pending = cols-1, true
			}
		}
		all = append(all, cur)
	}
	v.all, v.cy, v.cx, v.pending = all, cy, cx, pending
	v.cols, v.rows = cols, rows
	v.top = max(0, len(v.all)-rows)
}

// trim drops the blank rows past both the cursor's row and the last row
// written.
func (v *Terminal) trim() {
	n := len(v.all)
	for n > v.cy+1 && len(v.all[n-1].cells) == 0 && !v.all[n-2].wrapped {
		n--
	}
	v.all = v.all[:n]
}

// Screen is the window's rows, rows of them, a blank row as "".
func (v *Terminal) Screen() []string {
	out := make([]string, v.rows)
	for i := range out {
		if y := v.top + i; y < len(v.all) {
			out[i] = v.all[y].String()
		}
	}
	return out
}

// Scrollback is the rows above the window, oldest first.
func (v *Terminal) Scrollback() []string {
	out := make([]string, 0, v.top)
	for _, r := range v.all[:v.top] {
		out = append(out, r.String())
	}
	return out
}

// Rows is the scrollback's rows and the window's, with the blank rows at the
// foot dropped.
func (v *Terminal) Rows() []string {
	var out []string
	for _, r := range v.all {
		out = append(out, r.String())
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// Lines is the scrollback's and the window's lines as written: each row a
// line ran past joined to the next, with the blank lines at the foot dropped.
func (v *Terminal) Lines() []string {
	var out []string
	var b strings.Builder
	for _, r := range v.all {
		b.WriteString(r.String())
		if !r.wrapped {
			out = append(out, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// Wrapped is how many rows were made by wrapping: each row a line ran past,
// and each other row that reaches the width, since some terminals move the
// cursor to the next row then.
func (v *Terminal) Wrapped() int {
	n := 0
	for _, r := range v.all {
		if r.wrapped || r.columns() >= v.cols {
			n++
		}
	}
	return n
}

// StyleAt is the style of the cell at the screen's row and column, from 1,
// and the zero Style where nothing was written.
func (v *Terminal) StyleAt(row, col int) Style {
	y := v.top + row - 1
	if y < 0 || y >= len(v.all) {
		return Style{}
	}
	c := 0
	for _, cl := range v.all[y].cells {
		if col-1 < c+cl.width {
			return cl.style
		}
		c += cl.width
	}
	return Style{}
}
