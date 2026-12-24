package ask

import (
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// This file is the levels list, a row for each model with the level it is set to
// (`abcd experiment`'s Thinking step, itd-2612141509467149 step 23): UP and DOWN
// choose a row, LEFT and RIGHT cycle its level, ENTER is done. A row with no level
// to choose is grey, says so, and is passed over by the cursor.

// LevelRow is one row of the levels list: its label, the levels its model takes
// least first (none where it takes no control), and the one it is at now, which
// is the first where it names none of them.
type LevelRow struct {
	Label  string
	Levels []string
	At     string
}

// LevelsList is a levels list as its caller puts it. Its text may come from
// anywhere: the drawing masks it.
type LevelsList struct {
	Title string
	// Strong is the word of the title drawn yellow as well as bold.
	Strong string
	Rows   []LevelRow
	// Cursor is the row the cursor starts on, where it can be; else the first
	// that can be.
	Cursor int
}

// PutLevels asks l on the terminal under Above and erases it once it ends. It
// returns the level of each row, "" for a row with none, and the row the cursor
// was on. ESC is ErrBack with both returned; Ctrl-C is ErrInterrupted.
func (t Terminal) PutLevels(l LevelsList) (levels []string, cursor int, err error) {
	s := newLevelsState(l)
	out, err := t.run(s)
	switch {
	case err != nil:
		return nil, 0, err
	case out == Interrupted:
		return nil, 0, ErrInterrupted
	case out == Back:
		return s.levels(), max(s.cur, 0), ErrBack
	}
	return s.levels(), max(s.cur, 0), nil
}

type levelsState struct {
	LevelsList
	at   []int // each row's level, an index into its Levels, -1 for none
	cur  int
	note string
}

func newLevelsState(l LevelsList) *levelsState {
	s := &levelsState{LevelsList: l, at: make([]int, len(l.Rows)), cur: -1}
	for i, r := range l.Rows {
		s.at[i] = max(slices.Index(r.Levels, r.At), 0)
		if len(r.Levels) == 0 {
			s.at[i] = -1
		}
	}
	if l.Cursor >= 0 && l.Cursor < len(l.Rows) && s.at[l.Cursor] >= 0 {
		s.cur = l.Cursor
	} else {
		s.cur = slices.IndexFunc(s.at, func(n int) bool { return n >= 0 })
	}
	return s
}

func (s *levelsState) levels() []string {
	out := make([]string, len(s.Rows))
	for i, r := range s.Rows {
		if s.at[i] >= 0 {
			out[i] = r.Levels[s.at[i]]
		}
	}
	return out
}

func (s *levelsState) takes() pace { return moves }

// acts reports whether k is a key this list takes; LEFT and RIGHT need a row
// with a level to cycle.
func (s *levelsState) acts(k Key) bool {
	switch k.Kind {
	case KeyUp, KeyDown, KeyEnter, KeyEscape, KeyInterrupt, KeySuspend:
		return true
	case KeyLeft, KeyRight:
		return s.cur >= 0
	}
	return false
}

func (s *levelsState) dropped(keys, acts []Key) {
	count := func(ks []Key) (n int) {
		for _, k := range ks {
			if s.acts(k) {
				n++
			}
		}
		return n
	}
	if count(keys) > count(acts) {
		s.note = droppedNote
	}
}

// Apply takes one key.
func (s *levelsState) Apply(k Key) Outcome {
	if !s.acts(k) {
		return Pending
	}
	s.note = ""
	switch k.Kind {
	case KeyInterrupt:
		return Interrupted
	case KeySuspend:
		return Suspended
	case KeyEscape:
		return Back
	case KeyEnter:
		return Done
	case KeyUp:
		s.move(-1)
	case KeyDown:
		s.move(1)
	case KeyLeft:
		s.cycle(-1)
	case KeyRight:
		s.cycle(1)
	}
	return Pending
}

func (s *levelsState) move(by int) {
	for i := s.cur + by; s.cur >= 0 && i >= 0 && i < len(s.Rows); i += by {
		if s.at[i] >= 0 {
			s.cur = i
			return
		}
	}
}

// cycle sets the cursor's row to its next level, the first after the last.
func (s *levelsState) cycle(by int) {
	n := len(s.Rows[s.cur].Levels)
	s.at[s.cur] = (s.at[s.cur] + by + n) % n
}

func (s *levelsState) leaves(Outcome, Frame) ([]string, bool) { return nil, false }

// draw is the title, the rows, what is said of keys not used and the key line.
func (s *levelsState) draw(f Frame, _, _ int) []string {
	width := max(f.Width-1, 1)
	var out []string
	for _, ln := range wrapWhole(termsafe.Sanitize(s.Title), min(width, proseColumns)-indent) {
		runs := []run{{"", strings.Repeat(" ", indent)}}
		before, after, found := strings.Cut(ln, s.Strong)
		if s.Strong == "" || !found {
			runs = append(runs, run{boldLook, ln})
		} else {
			runs = append(runs, run{boldLook, before}, run{strongLook, s.Strong}, run{boldLook, after})
		}
		out = append(out, paintLine(f.Mode, runs...))
	}
	out = append(out, "")
	pointer, open, shut := "› ", "‹ ", " ›"
	if f.ASCII {
		pointer, open, shut = "> ", "< ", " >"
	}
	const left, between = 2 * indent, 3
	at := left
	column, widest := 0, 0
	for i, r := range s.Rows {
		column = max(column, textwidth.Columns(termsafe.SanitizeLine(r.Label)))
		widest = max(widest, textwidth.Columns(s.shown(i, open, shut)))
	}
	for i, r := range s.Rows {
		lead, labelLook, levelLook := run{"", strings.Repeat(" ", left)}, "", ""
		level := s.shown(i, open, shut)
		switch {
		case s.at[i] < 0:
			labelLook, levelLook = greyLook, greyLook
		case i == s.cur:
			lead, labelLook, levelLook = run{currentColour, strings.Repeat(" ", indent) + pointer}, currentColour, currentColour
		}
		text := termsafe.SanitizeLine(r.Label)
		if at+column+between+widest <= width {
			pad := strings.Repeat(" ", column-textwidth.Columns(text)+between)
			out = append(out, paintLine(f.Mode, lead, run{labelLook, text}, run{"", pad}, run{levelLook, level}))
			continue
		}
		for j, ln := range wrapWhole(text, width-at) {
			runs := []run{lead, {labelLook, ln}}
			if j > 0 {
				runs = []run{{"", strings.Repeat(" ", at)}, {labelLook, ln}}
			}
			out = append(out, paintLine(f.Mode, runs...))
		}
		out = append(out, paintLine(f.Mode, run{"", strings.Repeat(" ", at)}, run{levelLook, level}))
	}
	arrows, levelKeys := "↑↓", "←→"
	if f.ASCII {
		arrows, levelKeys = "UP/DOWN", "LEFT/RIGHT"
	}
	out = append(out, "")
	if s.note != "" {
		out = append(out, "  "+s.note)
	}
	return append(out, keyLines(f.Mode, width, "ESC", "back", arrows, "choose", levelKeys, "level", "ENTER", "done")...)
}

// shown is row i's level as the screen words it: in arrows on the cursor's row,
// bare on another, and "not available" where the row has none.
func (s *levelsState) shown(i int, open, shut string) string {
	switch {
	case s.at[i] < 0:
		return "not available"
	case i == s.cur:
		return open + s.Rows[i].Levels[s.at[i]] + shut
	}
	return s.Rows[i].Levels[s.at[i]]
}
