package drivescreen

// bars.go is the key bar and the status bar (spc-2611251805244246 step 7,
// "The card, the bars and the region"), the two reverse-video rows at the
// foot of the live region. Each fills the row's room, one column less than the
// window, as every redrawn line does: a row that fills the window leaves some
// terminals' cursor on the next row, and on the window's last row that row
// scrolls (dcn-2612030413193114).
//
// The status bar is the state of itd-2611141610197753 as Frame.StateLine
// composes it, the counts and the wall clock:
//
//	 ▸ working 14m   3/9 · 1 landed · 1 in hand · 6 queued   ! 1 yours        09:43
//
// Before the first lane it names the stage in place of the counts:
//
//	 ▸ working 2m   judging 988 issues                                    15:58
//
// When narrow it sheds from the middle, from its right end, then the clock,
// then the wait's end; the state is cut last and the yours count is never
// shed, so the two things a person reads it for stand at every width.

import (
	"strconv"
	"strings"
	"time"
)

// Key is one cell of the key bar: a key and what pressing it does.
type Key struct {
	Key, Does string
}

// DriveKeys are the keys that do something while the drive draws its region
// and reads no key: the interrupt alone, until spc-2611251808081374 fills the
// bar.
func DriveKeys() []Key { return []Key{{"C-c", "stop"}} }

// barGap is the blank between two groups of a bar.
const barGap = "   "

// KeyBar is the key bar: the cells it is given, the key in bold and what it
// does beside it, filling the row's room in reverse video. Where the cells do
// not fit, they go from the left, so the last cell, the one the drive always
// gives, stays; one cell that does not fit alone is cut. No cells, or a plain
// frame, draw no bar.
func (f Frame) KeyBar(keys []Key) Line {
	if f.Plain() || len(keys) == 0 {
		return nil
	}
	room := f.Room()
	cells := keys
	for len(cells) > 1 && f.Width(keyCells(cells)) > room {
		cells = cells[1:]
	}
	return f.PadLine(keyCells(cells), room, Reverse)
}

// keyCells is the cells as one line, barGap between each.
func keyCells(keys []Key) Line {
	var l Line
	for i, k := range keys {
		if i > 0 {
			l = append(l, Span{barGap, Reverse})
		}
		l = append(l, Span{k.Key, Reverse.And(Bold)}, Span{" " + k.Does, Reverse})
	}
	return l
}

// StatusBar is the status bar for m at now: a blank, the state's mark and its
// part, then the counts, the yours count where any is the person's, and the
// wall clock at the row's right end, in reverse video filling the row's room.
// A plain frame draws no bar.
//
// The state part is the state's word and elapsed time as loop.DriveLine
// composes them (Frame.StateLine), then `resumes about <clock>` in a wait that
// names its end, then `you: <act>` where the state names an act. The mark is
// the glyph alone, since the state's word stands beside it in every look.
func (f Frame) StatusBar(m *Model, now time.Time) Line {
	if f.Plain() {
		return nil
	}
	s := m.State
	if !m.HasState {
		s = State{Word: "starting"}
	}
	mark := s.Mark()
	head, act := f.statePart(s, now)
	resumes := ""
	if s.Word == "waiting" && !s.Until.IsZero() {
		resumes = f.Sep() + "resumes about " + f.Clock(s.Until)
	}
	c := m.Counts()
	middle := []string{
		strconv.Itoa(c.Taken) + "/" + strconv.Itoa(max(c.Eligible, c.Taken)),
		strconv.Itoa(c.Landed) + " landed",
		strconv.Itoa(c.InHand) + " in hand",
		strconv.Itoa(c.Queued) + " queued",
	}
	// Before the first lane the counts are all nought and the fraction names no
	// unit, so the bar names the stage instead: the drain judging, while the drive
	// works, the eligible count where known (iss-2612071558445690).
	if c.Taken == 0 {
		middle = []string{"no lanes yet"}
		if s.Word == "working" {
			middle = []string{"judging the issues"}
			switch n := max(c.Eligible, m.Candidates); {
			case n == 1:
				middle = []string{"judging 1 issue"}
			case n > 1:
				middle = []string{"judging " + strconv.Itoa(n) + " issues"}
			}
		}
	}
	yours, yoursShort := "", ""
	if c.Yours > 0 {
		yoursShort = f.Glyph(MarkYours) + " " + strconv.Itoa(c.Yours)
		yours = yoursShort + " yours"
	}
	clock := f.Clock(now)

	room := f.Room()
	// content is the bar's groups but the clock, unpadded.
	gap := barGap
	content := func(state string, middle []string) Line {
		l := Line{{" ", Reverse}, {f.Glyph(mark), Reverse.And(mark.Style())}, {" " + state, Reverse}}
		if len(middle) > 0 {
			l = append(l, Span{barGap + strings.Join(middle, f.Sep()), Reverse})
		}
		if yours != "" {
			l = append(l, Span{gap, Reverse}, Span{yours, Reverse.And(MarkYours.Style())})
		}
		return l
	}
	// The wait's end stands between the word and its time and the act.
	state := head + resumes + act
	// Shed the middle from its right end, then the clock, then the wait's
	// end, until the bar fits.
	for n := len(middle); n >= 0; n-- {
		l := content(state, middle[:n])
		if gap := room - f.Width(l) - f.Columns(clock); gap >= len(barGap) {
			return append(l, Span{strings.Repeat(" ", gap) + clock, Reverse})
		}
	}
	for _, st := range []string{state, head + act} {
		if l := content(st, nil); f.Width(l) <= room {
			return f.PadLine(l, room, Reverse)
		}
	}
	// Then cut the state, keeping the mark and the yours count whole. Where
	// even the mark and the count do not fit, the count gives up its word,
	// then the gap before it narrows: its digits are never cut.
	if f.Width(content("", nil)) > room && yours != "" {
		yours = yoursShort
	}
	if f.Width(content("", nil)) > room && yours != "" {
		gap = " "
	}
	fixed := f.Width(content("", nil))
	return f.PadLine(content(f.Cut(head+act, max(0, room-fixed)), nil), room, Reverse)
}

// statePart is s's word and elapsed time, and its act with its separator
// where s names one, as Frame.StateLine composes them, the on part left out:
// with an act and no on part the two together are StateLine's line whole.
func (f Frame) statePart(s State, now time.Time) (head, act string) {
	noOn := s
	noOn.On = ""
	line := f.StateLine(noOn, now)
	if s.Line != nil {
		// The loop's own composition, masked as every text here is; under the
		// ASCII glyphs its separator is the ASCII one, so no part of it is
		// masked away.
		l := s.Line(now)
		if f.ASCII() {
			l = strings.ReplaceAll(l, " · ", f.Sep())
		}
		line = f.Mask(l)
	}
	cut := strings.LastIndex(line, f.Sep()+"you: ")
	if cut < 0 {
		return line, ""
	}
	if strings.TrimSpace(f.Mask(s.Do)) == "" {
		return line[:cut], ""
	}
	return line[:cut], line[cut:]
}
