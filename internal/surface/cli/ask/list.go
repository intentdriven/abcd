package ask

import (
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// This file is the plain list: a title over rows with no numbers, its cursor a
// yellow pointer, its keys on one line beneath. `abcd ahoy connect` puts one
// (MultiSelect) and so does `abcd experiment` (PutList). The line a list opens
// with in red is the experiment's Repeat path's (itd-2612141509467149,
// spc-2612160118357936 step 20).

// ListKind is how a list is answered.
type ListKind int

const (
	// TickList is for things: SPACE ticks or unticks, ENTER is done.
	TickList ListKind = iota
	// PickOne is for a setting: ENTER selects the row under the cursor.
	PickOne
	// ExactlyOne is for one thing: SPACE moves the single mark, ENTER is done.
	ExactlyOne
)

// keys is the kind's key line, the arrows in letters where ascii is set, and
// with the key for the details of a row where the list offers them.
func (k ListKind) keys(ascii, details bool) []string {
	arrows := "↑↓"
	if ascii {
		arrows = "UP/DOWN"
	}
	if k == PickOne && details {
		return []string{"ESC", "back", arrows, "choose", "d", "details", "ENTER", "select"}
	}
	if k == PickOne {
		return []string{"ESC", "back", arrows, "choose", "ENTER", "select"}
	}
	return []string{"ESC", "back", arrows, "choose", "SPACE", "select", "ENTER", "done"}
}

// List is a list as its caller puts it. Its text may come from anywhere: the
// drawing masks it.
type List struct {
	Kind  ListKind
	Title string
	// Strong is the word of the title that says what the step decides, drawn
	// yellow as well as bold.
	Strong string
	// Under is what stands under the title in grey, a line of text each.
	Under []string
	// Below is what stands under the rows in grey, a line of text each: what
	// the rows' reasons have in common.
	Below []string
	Opts  []MultiOption
	// Chosen and At are the answer so far: the values ticked (a pick-one's,
	// the one selected), and the row the cursor was on.
	Chosen []string
	At     string
	// Red is a line to open with in red, above the title: what the step the
	// list asks is to say before anything is typed. A rule the answer breaks
	// takes its place.
	Red string
	// Details offers d, the details of the row under the cursor: the list ends
	// with ErrDetails and the row, a pick-one's only.
	Details bool
	// Refuse is the rule a submit of the values chosen breaks, "" for none. A broken one
	// is the red line, and the question stays as it was.
	Refuse func(chosen []string) string
}

// PutList asks l on the terminal under Above and erases it once it ends. It
// returns the values chosen, in the options' order, and the row the cursor was
// on. ESC is ErrBack, with both returned, so the step asked again keeps them;
// Ctrl-C is ErrInterrupted.
func (t Terminal) PutList(l List) (chosen []string, at string, err error) {
	s := newListState(l)
	out, err := t.run(s)
	switch {
	case err != nil:
		return nil, "", err
	case out == Interrupted:
		return nil, "", ErrInterrupted
	case out == Back:
		return s.values(), s.row(), ErrBack
	case out == Details:
		return s.values(), s.row(), ErrDetails
	}
	return s.values(), s.row(), nil
}

// listState is a list on screen, apart from the terminal.
type listState struct {
	List
	on   []bool // the rows chosen
	cur  int    // the cursor's row, -1 where none can be chosen
	top  int    // the first row drawn
	note string // what is said of keys that were not used
}

// newListState is l with its answer so far: the cursor is on its remembered
// row, else on the first row chosen, else on the first that can be.
func newListState(l List) *listState {
	s := &listState{List: l, on: make([]bool, len(l.Opts)), cur: -1}
	at := func(wanted func(MultiOption) bool) int {
		return slices.IndexFunc(l.Opts, func(o MultiOption) bool { return !o.Blocked && wanted(o) })
	}
	for i, o := range l.Opts {
		one := l.Kind != TickList && slices.Contains(s.on, true)
		s.on[i] = !o.Blocked && !one && slices.Contains(l.Chosen, o.Value)
	}
	for _, i := range []int{
		at(func(o MultiOption) bool { return l.At != "" && o.Value == l.At }),
		slices.Index(s.on, true),
		at(func(MultiOption) bool { return true }),
	} {
		if s.cur < 0 {
			s.cur = i
		}
	}
	return s
}

// values is the values chosen, in the options' order.
func (s *listState) values() []string {
	out := []string{}
	for i, o := range s.Opts {
		if s.on[i] {
			out = append(out, o.Value)
		}
	}
	return out
}

// row is the value of the cursor's row, "" where it is on none.
func (s *listState) row() string {
	if s.cur < 0 {
		return ""
	}
	return s.Opts[s.cur].Value
}

func (s *listState) takes() pace { return moves }

// acts reports whether k is a key this list takes. Any other does nothing, not
// even to the note on screen.
func (s *listState) acts(k Key) bool {
	switch k.Kind {
	case KeyUp, KeyDown, KeyEnter, KeyEscape, KeyInterrupt, KeySuspend:
		return true
	case KeyRune:
		return k.Rune == ' ' && s.Kind != PickOne || k.Rune == 'd' && s.Details && s.Kind == PickOne && s.cur >= 0
	}
	return false
}

// dropped notes that keys the list takes came too early or together.
func (s *listState) dropped(keys, acts []Key) {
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
func (s *listState) Apply(k Key) Outcome {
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
	case KeyUp:
		s.move(-1)
	case KeyDown:
		s.move(1)
	case KeyEnter:
		return s.submit()
	case KeyRune:
		if k.Rune == 'd' {
			return Details
		}
		if s.cur >= 0 {
			was := s.on[s.cur]
			if s.Kind == ExactlyOne {
				clear(s.on)
				was = false
			}
			s.on[s.cur] = !was
		}
	}
	return Pending
}

// move takes the cursor to the next row by that can be chosen, passing every
// other; where there is none it stays.
func (s *listState) move(by int) {
	for i := s.cur + by; s.cur >= 0 && i >= 0 && i < len(s.Opts); i += by {
		if !s.Opts[i].Blocked {
			s.cur = i
			return
		}
	}
}

// submit is ENTER: done, or the rule the answer breaks in red.
func (s *listState) submit() Outcome {
	if s.Kind == PickOne {
		if s.cur < 0 {
			return Pending
		}
		clear(s.on)
		s.on[s.cur] = true
	}
	if s.Refuse != nil {
		if rule := s.Refuse(s.values()); rule != "" {
			s.Red = rule
			return Pending
		}
	}
	return Done
}

// leaves erases the list however it ends: the caller draws what follows where
// it stood.
func (s *listState) leaves(Outcome, Frame) ([]string, bool) { return nil, false }

// draw is the list's lines: the red line, the title in bold, the rows, what is
// said of keys not used, and the key line. A list taller than the window by
// itself is drawn as far as it fits round the cursor, with how many rows lie
// above and below, as the numbered list is.
func (s *listState) draw(f Frame, rows, _ int) []string {
	width := max(f.Width-1, 1)
	cross := "✗ "
	if f.ASCII {
		cross = "x "
	}
	var head []string
	under := func(text string, looks ...string) {
		for _, ln := range wrapWhole(termsafe.Sanitize(text), min(width, proseColumns)-indent) {
			runs := []run{{"", strings.Repeat(" ", indent)}}
			before, after, found := strings.Cut(ln, s.Strong)
			if len(looks) == 1 || s.Strong == "" || !found {
				runs = append(runs, run{looks[0], ln})
			} else {
				runs = append(runs, run{looks[0], before}, run{looks[1], s.Strong}, run{looks[0], after})
			}
			head = append(head, paintLine(f.Mode, runs...))
		}
	}
	if s.Red != "" {
		under(cross+s.Red, redLook)
		head = append(head, "")
	}
	under(s.Title, boldLook, strongLook)
	for _, text := range s.Under {
		under(text, greyLook)
	}

	foot := []string{""}
	if len(s.Below) > 0 {
		for _, text := range s.Below {
			for _, ln := range wrapWhole(termsafe.Sanitize(text), min(width, proseColumns)-indent) {
				foot = append(foot, paintLine(f.Mode, run{"", strings.Repeat(" ", indent)}, run{greyLook, ln}))
			}
		}
		foot = append(foot, "")
	}
	foot = append(foot, keyLines(f.Mode, width, s.Kind.keys(f.ASCII, s.Details)...)...)
	if s.note != "" {
		foot = append([]string{"  " + s.note}, foot...)
	}
	body := s.rowLines(f, width)
	return slices.Concat(head, s.window(body, rows-1-len(head)-len(foot), f.Mode), foot)
}

// rowLines draws each row: the pointer on the cursor's, the mark of a list
// that has marks, the label and the note. The cursor's pointer and label are
// yellow, every note is grey, and a row that cannot be chosen is grey whole,
// its note the reason. Labels share a column; a note with no room beside it
// stands under its label.
func (s *listState) rowLines(f Frame, width int) [][]string {
	pointer, on, off := "› ", "● ", "○ "
	if f.ASCII {
		pointer, on, off = "> ", "[x] ", "[ ] "
	}
	if s.Kind == PickOne {
		on, off = "", ""
	}
	const left, between = 2 * indent, 3
	column := 0
	for _, o := range s.Opts {
		column = max(column, textwidth.Columns(termsafe.SanitizeLine(o.Label)))
	}
	at := left + textwidth.Columns(off)
	out := make([][]string, len(s.Opts))
	for i, o := range s.Opts {
		lead, markLook, labelLook := run{"", strings.Repeat(" ", left)}, "", ""
		mark := off
		if s.on[i] {
			mark, markLook = on, greenLook
		}
		switch {
		case o.Blocked:
			markLook, labelLook = greyLook, greyLook
		case i == s.cur:
			lead, labelLook = run{currentColour, strings.Repeat(" ", indent) + pointer}, currentColour
		}
		text, note := termsafe.SanitizeLine(o.Label), termsafe.SanitizeLine(o.Note)
		if at+column+between+textwidth.Columns(note) <= width {
			pad := strings.Repeat(" ", column-textwidth.Columns(text)+between)
			if note == "" {
				pad = ""
			}
			out[i] = []string{paintLine(f.Mode, lead, run{markLook, mark}, run{labelLook, text}, run{"", pad}, run{greyLook, note})}
			continue
		}
		for j, ln := range wrapWhole(text, width-at) {
			runs := []run{lead, {markLook, mark}, {labelLook, ln}}
			if j > 0 {
				runs = []run{{"", strings.Repeat(" ", at)}, {labelLook, ln}}
			}
			out[i] = append(out[i], paintLine(f.Mode, runs...))
		}
		for _, ln := range wrapWhole(note, width-at) {
			out[i] = append(out[i], paintLine(f.Mode, run{"", strings.Repeat(" ", at)}, run{greyLook, ln}))
		}
	}
	return out
}

// window is the rows drawn in room lines: all of them where they fit, else
// those round the cursor, with the rows beside it that cannot be chosen, which
// no key brings into view by itself.
func (s *listState) window(body [][]string, room int, mode term.ColorMode) []string {
	lines := func(from, to int) (n int) {
		for _, r := range body[from:to] {
			n += len(r)
		}
		return n
	}
	if len(body) == 0 || lines(0, len(body)) <= room {
		s.top = 0
		return slices.Concat(body...)
	}
	room -= 2 // the lines that say how many more
	cur := max(s.cur, 0)
	first, last := cur, cur
	for first > 0 && s.Opts[first-1].Blocked {
		first--
	}
	for last < len(body)-1 && s.Opts[last+1].Blocked {
		last++
	}
	s.top = min(s.top, first)
	for s.top < cur && lines(s.top, last+1) > room {
		s.top++
	}
	end := cur + 1
	for end < len(body) && lines(s.top, end+1) <= room {
		end++
	}
	var out []string
	more := func(n int, where string) {
		if n > 0 {
			out = append(out, paintLine(mode, run{greyLook, fmt.Sprintf("    %d more %s", n, where)}))
		}
	}
	more(s.top, "above")
	out = append(out, slices.Concat(body[s.top:end]...)...)
	more(len(body)-end, "below")
	return out
}

// The looks of a run of text, as the parameters of a colour sequence: the 16
// basic colours, bold and dim, as the palette has them (term.Role).
const (
	boldLook   = "1"
	greyLook   = "2"
	redLook    = "31"
	blueLook   = "34"
	greenLook  = "32"
	strongLook = "1;33"
)

// run is text in one look; "" is the terminal's own.
type run struct{ look, text string }

// paintLine is one line of runs, and the one way text that is not the screen's
// own reaches it: every escape, control, bidirectional and zero-width character
// in a run is masked (termsafe.Sanitize), so only the looks are sequences. A
// caller draws the lines it puts above a list with it, a step's value among
// them.
func paintLine(mode term.ColorMode, runs ...run) string {
	var b strings.Builder
	for _, r := range runs {
		text := termsafe.Sanitize(r.text)
		if r.look == "" || text == "" || mode == term.Mono {
			b.WriteString(text)
			continue
		}
		b.WriteString("\x1b[" + r.look + "m" + text + reset)
	}
	return b.String()
}

// keyLines is KeyLine on as many lines as width needs, broken between keys.
func keyLines(mode term.ColorMode, width int, pairs ...string) []string {
	var out []string
	from := 0
	for to := 2; to <= len(pairs); to += 2 {
		if to-from > 2 && textwidth.Columns(KeyLine(term.Mono, pairs[from:to]...)) > width {
			out = append(out, KeyLine(mode, pairs[from:to-2]...))
			from = to - 2
		}
	}
	return append(out, KeyLine(mode, pairs[from:]...))
}
