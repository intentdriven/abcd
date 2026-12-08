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
// and reads no key: the interrupt alone. Where keys are read the bar is
// InlineKeys.
func DriveKeys() []Key { return []Key{{"C-c", "stop"}} }

// InlineState is what the inline key bar depends on (spc-2611251808081374,
// "The inline keys and the look").
type InlineState struct {
	// Yours is set while an issue is the person's.
	Yours bool
	// StopAfter is set while a stop after the lane in hand is set.
	StopAfter bool
}

// InlineKeys are the inline view's key bar in s: `q stop` and `? help`
// always, `y yours` while something is the person's, and `n stop now` and
// `k keep going` while a stop after the lane is set. KeyBar sheds from the
// left, so `q stop` stands last and longest, and the two answers to a stop
// that is set outlast `? help` and `y yours`.
func InlineKeys(s InlineState) []Key {
	var keys []Key
	if s.Yours {
		keys = append(keys, Key{"y", "yours"})
	}
	keys = append(keys, Key{"?", "help"})
	if s.StopAfter {
		keys = append(keys, Key{"n", "stop now"}, Key{"k", "keep going"})
	}
	return append(keys, Key{"q", "stop"})
}

// inlineHelp is the inline view's whole key table: the bar's keys, then the
// ones the bar leaves to the help window.
var inlineHelp = []Key{
	{"q", "ask whether to stop: after this issue, now, or not"},
	{"C-x C-c", "ask whether to stop, as q does"},
	{"C-c", "ask whether to stop; twice in two seconds stops now"},
	{"n", "stop now, while a stop after this issue is set"},
	{"k", "keep going, while a stop after this issue is set"},
	{"y", "the issues that are yours, while any is"},
	{"?", "this help"},
	{"f", "the full screen"},
	{"a", "the next look: standard, high contrast, plain"},
	{"C-l", "repaint"},
	{"C-z", "suspend"},
}

// InlineHelpKeys is the inline view's whole key table, for the help window
// to list: every key the bar can offer and the ones it leaves to the help
// window. A key on neither does nothing. The caller has its own copy.
func InlineHelpKeys() []Key { return append([]Key(nil), inlineHelp...) }

// LookShown is how long the status bar names the look after it changes.
const LookShown = 2 * time.Second

// Next is the look the look key moves to after l: standard, high contrast,
// plain, and round again.
func (l Look) Next() Look {
	switch l {
	case LookStandard:
		return LookHighContrast
	case LookHighContrast:
		return LookPlain
	}
	return LookStandard
}

// BarView is what the status bar shows beside the model: the view's own
// state, on the caller's clock.
type BarView struct {
	// LookChanged is when the look last changed, zero for never: for
	// LookShown from then the bar names the frame's look in place of the
	// counts.
	LookChanged time.Time
}

// lookNamed reports whether v has the bar name the look at now.
func (v BarView) lookNamed(now time.Time) bool {
	if v.LookChanged.IsZero() {
		return false
	}
	d := now.Sub(v.LookChanged)
	return d >= 0 && d < LookShown
}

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

// keyCells is the cells as one line, barGap between each; a cell with no
// words is its key alone.
func keyCells(keys []Key) Line {
	var l Line
	for i, k := range keys {
		if i > 0 {
			l = append(l, Span{barGap, Reverse})
		}
		l = append(l, Span{k.Key, Reverse.And(Bold)})
		if k.Does != "" {
			l = append(l, Span{" " + k.Does, Reverse})
		}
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
	return f.StatusBarWith(m, now, BarView{})
}

// StatusBarWith is the status bar for m at now in the view v. While a stop
// after the lane in hand is set (State.StopAfter), the state part goes on
// `stops after <short id>`, naming the lane in hand's issue, or `stops after
// this lane` between lanes. For LookShown after the look changed, the counts
// give their place to `look: <look>`, the frame's look by its flag's name,
// and shed as they do.
func (f Frame) StatusBarWith(m *Model, now time.Time, v BarView) Line {
	if f.Plain() {
		return nil
	}
	s := m.State
	if !m.HasState {
		s = State{Word: "starting"}
	}
	mark := s.Mark()
	head, act := f.statePart(s, now)
	if s.StopAfter != nil {
		head += f.Sep() + "stops after " + f.stopsAfter(m)
	}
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
	if v.lookNamed(now) {
		middle = []string{"look: " + f.Look.String()}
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

// stopsAfter is what the drive stops after: the lane in hand's issue by its
// short id, masked, or this lane where none is in hand.
func (f Frame) stopsAfter(m *Model) string {
	if r := m.Current(); r != nil && r.Issue != "" {
		return f.ShortID(&m.IDs, r.Issue)
	}
	return "this lane"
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
		if s.StopAfter != nil {
			// The bar names the stop after the lane in its own short form
			// (StatusBarWith), so a part of the loop's line naming it goes.
			var kept []string
			for _, p := range strings.Split(line, f.Sep()) {
				if !strings.HasPrefix(p, "stops after ") {
					kept = append(kept, p)
				}
			}
			line = strings.Join(kept, f.Sep())
		}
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
