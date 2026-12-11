package drivescreen

// live.go redraws the region in place at a terminal (spc-2611251805244246,
// "Redrawing in place, and a resize"; step 9). It takes lines to paint and a
// frame, never the model: what the region holds is decided before it is
// handed here, and every line is fitted and painted by this package's own
// FitLine and Paint, so each is masked, measured by the one width rule and cut
// to one column less than the window before it is written.
//
// It sends carriage return, line feed, and these escapes and no other: cursor
// up (CSI n A), the cursor to a row's first column (CSI r;1 H), the
// cursor-position question (CSI 6 n), the painter's styles (CSI 0;… m), the
// synchronized update's pair (CSI ? 2026 h and l), the cursor's hide and show
// (CSI ? 25 l and h), an erase to a row's end (CSI K), an erase to the
// screen's foot (CSI J), and, on a resize's repaint alone, delete lines
// (CSI n M). Each frame is one synchronized update written over the rows it
// stands on, never cleared first: a row is ended by an erase to its end,
// except a row as wide as the window, whose erase would take its last
// character in the pending wrap; and the frame's last row begins with an
// erase to the screen's foot, sent from that row's first column, never from
// the region's top, which some terminals save into the scrollback.

import (
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// ResizeSettle is how long a window's size must hold before the region is
// repainted for it, and DrawGap the least time between two writes.
const (
	ResizeSettle = 350 * time.Millisecond
	DrawGap      = 100 * time.Millisecond
)

// keepPrinted is how many printed lines Live remembers to write again after a
// resize: more than a window has rows. Older lines are left as the terminal
// laid them out.
const keepPrinted = 512

// askCursor is the cursor-position question; the terminal answers
// ESC [ row ; col R on the drive's input.
const askCursor = "\x1b[6n"

// afterLost is what the first write after a failed one leads with. Its ESC
// ends an escape the failed write cut, as a terminal's parser takes an ESC
// inside one; the reset ends a colour it left on; and the new row keeps what
// follows off what it left part-way along a row.
const afterLost = "\x1b[0m\r\n"

// ErrPlain is returned for a plain frame, which has no live region: plain
// output is written as plain lines.
var ErrPlain = errors.New("drivescreen: a plain frame has no live region")

// printed is a line standing above the region, as Live remembers it.
type printed struct {
	// paint is the line as written, and text as measured. A blank row has
	// neither.
	paint, text string
	// stale marks rows of an old region left above, which a repaint writes
	// over and does not write again; width is their columns.
	stale bool
	width int
}

// rows is how many rows p takes in f.
func (p printed) rows(f Frame) int {
	if p.stale {
		return max(1, (p.width+f.Cols-1)/max(1, f.Cols))
	}
	return rowsOf(f, p.text)
}

// rowsOf is how many rows text takes in a window of f's columns that lays a
// line out again at its width: the heads the one measure takes, a wide rune
// that does not fit starting the next row, as a terminal starts it.
func rowsOf(f Frame, text string) int {
	if f.Cols < 1 {
		return 1
	}
	m := f.measure()
	n := 0
	for text != "" {
		head, _ := m.Take(text, f.Cols)
		if head == "" {
			_, size := utf8.DecodeRuneInString(text)
			head = text[:size]
		}
		text = text[len(head):]
		n++
	}
	return max(1, n)
}

// Live draws printed lines above a region it redraws in place on w, a
// terminal. After each draw the cursor stands at the first column of the
// region's last line, so the region's top is the rows of its other lines up.
// It is not safe for concurrent use: its one caller serialises every write to
// the terminal through it.
type Live struct {
	w io.Writer
	// f is the frame the standing block was drawn in.
	f Frame
	// block is what stands, top down: pad blank rows, then the region, each
	// painted and as measured. block is nil where nothing stands: before the
	// first draw, after a close, or after a failed write.
	block []printed
	pad   int
	// history is the printed lines above the block, oldest first, at most
	// keepPrinted, to write again after a resize.
	history []printed
	// anchor is the row the cursor answered from, for the first draw.
	anchor int
	// lost is set where the last write failed or was short: the cursor stands
	// where it stopped, part-way along a row or inside an escape.
	lost bool
	// lead is set where the cursor may not stand at a row's first column
	// before the first draw (AnchorAt): the draw starts a fresh row first, so
	// its carriage return and deletion never reach the person's text on the
	// row the cursor stands on.
	lead bool
	// hidden is set while the cursor is hidden: from the first frame until
	// Close or ShowCursor shows it again. It is atomic so the drive's one
	// restoring exit path may show the cursor from any goroutine. released
	// is set by that path (ShowCursor): from then on no frame hides it.
	hidden   atomic.Bool
	released atomic.Bool
}

// The controls a frame is written with: each frame is one synchronized
// update, written over the rows it stands on, never cleared first, each row
// ended by an erase to its end and the frame by an erase to the screen's
// foot, so no frame is seen half-drawn or blank.
const (
	syncBegin  = "\x1b[?2026h"
	syncEnd    = "\x1b[?2026l"
	eraseLine  = "\x1b[K"
	eraseBelow = "\x1b[J"
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// ShowCursor shows the cursor again where a frame hid it, and writes nothing
// otherwise: the restoring path on a panic or a kill, where no Close comes.
// No frame drawn after it hides the cursor again, whichever goroutine draws
// it: the process is about to exit, and the shell must get its cursor.
func (l *Live) ShowCursor() {
	l.released.Store(true)
	if l.hidden.CompareAndSwap(true, false) {
		_, _ = io.WriteString(l.w, showCursor)
	}
}

// NewLive is a Live drawing on w, with nothing standing.
func NewLive(w io.Writer) *Live { return &Live{w: w} }

// Ask writes the cursor-position question. The caller reads the answer from
// the terminal and hands its row to Anchor or Repaint.
func (l *Live) Ask() error { return l.write(askCursor) }

// AnchorAt is the cursor's row and column, from 1, as the terminal answered
// before the first draw, or 0 where it did not answer. The first draw then
// writes blank rows above itself, enough to put the region's last line on
// the window's last row; with no row it draws below the text and follows it
// down. Where the column is not the first, or is not known, the first draw
// starts on a fresh row below the cursor's: a carriage return and a deletion
// from there would erase what stands on the cursor's row (the person's
// typing, a line written without its newline).
func (l *Live) AnchorAt(row, col int) { l.anchor, l.lead = row, col != 1 }

// Forget drops what Live holds to stand, writing nothing: the region and the
// rows above it are no longer where it drew them (a suspend, after which the
// shell wrote below them). The next draw starts afresh at the cursor, on a
// fresh row, as a first draw does with no answer.
func (l *Live) Forget() {
	l.block, l.pad, l.history, l.anchor, l.lead, l.lost = nil, 0, nil, 0, true, false
}

// Standing reports whether a region stands that a draw would go up over:
// false before the first draw, after Close and after a failed write.
func (l *Live) Standing() bool { return l.block != nil || l.lost }

// Draw writes printed, the lines to stand above the region, and region, all
// in one write: it goes up to the region's top, deletes the rows from there
// down, and writes the printed lines and the region. A region shorter than
// the one standing keeps its height with blank rows at its top, so its last
// line stays on its row. With no printed lines, a region equal to the one
// standing in a window of the same size writes nothing. A region taller than
// the window less one row sheds its top lines.
func (l *Live) Draw(f Frame, printedLines, region []Line) error {
	if f.Plain() {
		return ErrPlain
	}
	newP, newR := l.fit(f, printedLines), l.fit(f, shed(region, f))
	var b strings.Builder
	var blanks int
	pad := 0
	switch {
	case l.lost:
		b.WriteString(afterLost)
	case l.block != nil:
		avail := 0
		for _, p := range l.block {
			avail += p.rows(f)
		}
		pad = min(max(0, avail-len(newP)-len(newR)), max(0, f.Rows-1-len(newR)))
		if len(newP) == 0 && pad == l.pad && f.Cols == l.f.Cols && f.Rows == l.f.Rows && samePaint(l.block[l.pad:], newR) {
			return nil
		}
		b.WriteString("\r")
		if up := l.blockRowsAbove(f); up > 0 {
			b.WriteString("\x1b[" + strconv.Itoa(up) + "A")
		}
	default:
		anchor := l.anchor
		if l.lead {
			// A fresh row below the cursor's: on the window's last row the
			// line feed scrolls, and the cursor stays on that row.
			b.WriteString("\r\n")
			if anchor > 0 {
				anchor = min(anchor+1, f.Rows)
			}
		} else {
			b.WriteString("\r")
		}
		if anchor > 0 {
			blanks = max(0, f.Rows-(anchor-1)-len(newP)-len(newR))
		}
	}
	above := append(make([]printed, blanks), newP...)
	return l.finish(f, &b, above, pad, newR)
}

// Repaint draws the region again after the window has changed size and the
// size has held for ResizeSettle. row is the cursor's row, from 1, as the
// terminal answered the question Ask wrote after the change, or 0 where it
// did not answer.
//
// From the answer it finds the region's top at the new width, and writes
// again, by the cursor's address, the printed lines it remembers that are
// still on the screen, then printed and the region, with blank rows above
// them where the window grew, so exactly one region stands and its last line
// is on the window's last row. Where the region's top ran off the screen into
// the scrollback, its part-line up there is joined to whatever row follows
// it, so the region starts one row down, below a blank row, and Live
// remembers the rows up there as stale, to write over when they come back on
// the screen. With no answer it leaves the old region but its last line above
// as stale rows and draws from that line's row. Lines already in the
// scrollback keep the width they were printed at.
func (l *Live) Repaint(f Frame, row int, printedLines, region []Line) error {
	if f.Plain() {
		return ErrPlain
	}
	if l.lost || l.block == nil {
		return l.Draw(f, printedLines, region)
	}
	if row < 1 {
		for _, p := range l.block[:len(l.block)-1] {
			l.history = append(l.history, printed{stale: true, width: f.Columns(p.text)})
		}
		l.block, l.pad, l.anchor = nil, 0, 0
		return l.Draw(f, printedLines, region)
	}
	newP, newR := l.fit(f, printedLines), l.fit(f, shed(region, f))
	var b strings.Builder
	var above []printed
	top := row - l.blockRowsAbove(f)
	start := 1
	if top >= 1 {
		// Walk up the remembered lines while they fit above the top: those
		// are written again, and stale rows among them written over. What is
		// higher stays as the terminal has it.
		acc, i := 0, len(l.history)
		for i > 0 {
			r := l.history[i-1].rows(f)
			if acc+r > top-1 {
				break
			}
			acc += r
			i--
		}
		start = top - acc
		for _, p := range l.history[i:] {
			if !p.stale {
				above = append(above, p)
			}
		}
		l.history = l.history[:i]
	} else {
		// The rows of the block above the screen are stale now.
		over, joined := 1-top, false
		var stale []printed
		for _, p := range l.block {
			if over == 0 {
				break
			}
			if r := p.rows(f); over >= r {
				stale = append(stale, printed{stale: true, width: f.Columns(p.text)})
				over -= r
				continue
			}
			// A part-line: it is joined to the row that follows it on the
			// screen, the blank row written below, which adds nothing to it.
			stale = append(stale, printed{stale: true, width: over * f.Cols})
			over, joined = 0, true
		}
		if f.Rows >= 3 {
			l.history = append(l.history, stale...)
			if !joined {
				l.history = append(l.history, printed{})
			}
			start = 2
		} else {
			// No room for the blank row: nothing above is known.
			l.history = nil
		}
	}
	// From the first row to rewrite, or the window's top where the region ran
	// off it, every row to the foot is deleted and written again.
	addr := start
	if top < 1 {
		addr = 1
	}
	b.WriteString("\x1b[" + strconv.Itoa(addr) + ";1H")
	// A resize reflowed what stood below the anchor at the old width: it is
	// deleted before the region is drawn again at the new one. A tick's frame
	// (Draw) never deletes; it writes over its rows.
	b.WriteString(deleteRows(f))
	if addr < start {
		b.WriteString("\r\n")
	}
	rows := start - 1
	for _, p := range above {
		rows += p.rows(f)
	}
	blanks := max(0, f.Rows-rows-len(newP)-len(newR))
	above = append(append(make([]printed, blanks), above...), newP...)
	return l.finish(f, &b, above, 0, newR)
}

// Close leaves the region standing and moves below it, so the next write
// starts on a row of its own; after a failed write, where what stands is not
// known, it leads as the next draw would and deletes the rows from there
// down. The region then stands as printed lines, and nothing is held to be
// redrawn.
func (l *Live) Close() error {
	switch {
	case l.lost:
		// The cursor may stand anywhere the failed write left it, above old
		// rows: what follows the close gets a clean row of its own.
		if err := l.write(afterLost + eraseBelow + l.shown()); err != nil {
			return err
		}
		l.lost = false
		return nil
	case l.block == nil:
		if show := l.shown(); show != "" {
			return l.write(show)
		}
		return nil
	}
	end := strings.Repeat("\r\n", l.block[len(l.block)-1].rows(l.f))
	l.history = append(l.history, l.block...)
	l.block, l.pad = nil, 0
	l.trim()
	return l.write(end + l.shown())
}

// finish writes above and the region after what b holds, as rows joined by
// line feeds, ending at the first column of the region's last line, and
// records what then stands. above is the lines to stand above the region,
// already in their order; pad the blank rows the region keeps at its top.
func (l *Live) finish(f Frame, b *strings.Builder, above []printed, pad int, region []printed) error {
	if len(region) == 0 {
		pad = 0
	}
	block := append(make([]printed, pad), region...)
	// Each row is written over what stood there and erased to its end, and
	// the frame erases below itself, so nothing is cleared before it is
	// drawn again. A row that ends at the window's last column is not
	// erased after: the cursor stands on that column, and an erase there
	// would take the row's last character.
	ends := func(p printed) string {
		w := p.width
		if !p.stale {
			w = f.Columns(p.text)
		}
		if f.Cols > 0 && w > 0 && w%f.Cols == 0 {
			return ""
		}
		return eraseLine
	}
	lines := append(append([]printed(nil), above...), block...)
	for i, p := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		if len(region) > 0 && i == len(lines)-1 {
			// The region's last row erases below itself before it is
			// written, from its first column, so nothing a taller frame
			// left stands under it and no erase meets its last column.
			b.WriteString(eraseBelow + p.paint)
			continue
		}
		b.WriteString(p.paint + ends(p))
	}
	if len(region) == 0 {
		// Nothing to stand: the printed lines end their row.
		if len(lines) > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(eraseBelow)
		block = nil
	} else {
		b.WriteString("\r")
	}
	frame := syncBegin + b.String() + syncEnd
	hide := len(region) > 0 && !l.hidden.Load() && !l.released.Load()
	if hide {
		// The cursor is hidden while the board shows.
		frame = hideCursor + frame
	}
	if err := l.write(frame); err != nil {
		return err
	}
	if hide {
		// Marked hidden before released is read again, so a ShowCursor
		// that ran during the write either sees it hidden and shows it, or
		// is seen here, and the cursor is shown once either way.
		l.hidden.Store(true)
		if l.released.Load() {
			if show := l.shown(); show != "" {
				_ = l.write(show)
			}
		}
	}
	l.history = append(l.history, above...)
	l.trim()
	l.f, l.block, l.pad, l.anchor, l.lead, l.lost = f, block, pad, 0, false, false
	return nil
}

// write sends s in one write. A write that fails or is short leaves the
// cursor where it stopped, so nothing is held to stand and nothing above is
// trusted, and the next draw or close leads with afterLost.
func (l *Live) write(s string) error {
	n, err := io.WriteString(l.w, s)
	if err == nil && n < len(s) {
		err = io.ErrShortWrite
	}
	if err != nil {
		l.lost, l.block, l.pad, l.history = true, nil, 0, nil
	}
	return err
}

// fit is lines fitted to f's room and painted, each with its text as measured.
func (l *Live) fit(f Frame, lines []Line) []printed {
	out := make([]printed, 0, len(lines))
	for _, line := range lines {
		fitted := f.FitLine(line, f.Room())
		out = append(out, printed{paint: f.Paint(fitted), text: fitted.text()})
	}
	return out
}

// blockRowsAbove is the rows the standing block takes in f above its last
// line, where the cursor stands.
func (l *Live) blockRowsAbove(f Frame) int {
	n := 0
	for _, p := range l.block[:len(l.block)-1] {
		n += p.rows(f)
	}
	return n
}

// trim keeps the newest keepPrinted remembered lines.
func (l *Live) trim() {
	if n := len(l.history) - keepPrinted; n > 0 {
		l.history = slices.Delete(l.history, 0, n)
	}
}

// shed is region no taller than f's window less one row: its top lines go
// first, so its last line, the key line, stays.
func shed(region []Line, f Frame) []Line {
	if keep := max(1, f.Rows-1); f.Rows > 0 && len(region) > keep {
		return region[len(region)-keep:]
	}
	return region
}

// deleteRows deletes the rows from the cursor's to the window's foot.
func deleteRows(f Frame) string {
	return "\x1b[" + strconv.Itoa(max(1, f.Rows)) + "M"
}

// shown is the control that shows the cursor where a frame hid it, marking
// it shown, or "" where it is not hidden.
func (l *Live) shown() string {
	if l.hidden.CompareAndSwap(true, false) {
		return showCursor
	}
	return ""
}

// samePaint reports whether two runs of lines are painted alike.
func samePaint(a, b []printed) bool {
	return slices.EqualFunc(a, b, func(x, y printed) bool { return x.paint == y.paint })
}
