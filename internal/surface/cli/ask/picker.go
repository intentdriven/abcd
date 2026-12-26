package ask

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Outcome is what a key leaves the list waiting on.
type Outcome int

const (
	// Pending: the list waits for more keys.
	Pending Outcome = iota
	// Done: every part of the Ask is answered.
	Done
	// Interrupted: Ctrl-C. Nothing is recorded for the Ask.
	Interrupted
	// Suspended: Ctrl-Z. The loop stops the process and redraws on return.
	Suspended
	// Explain: ? typed as the first key, on a list that offers the full
	// explanation (AllowExplain). Nothing is recorded; the front door shows
	// the explanation and asks again.
	Explain
	// Back: ESC with nothing typed, on a list that allows it (AllowBack).
	// Nothing is recorded; the front door goes back a step.
	Back
	// Details: d on a plain list that offers the details of the row under the
	// cursor (List.Details). Nothing is recorded; the front door shows them and
	// asks again with the cursor where it was.
	Details
)

func (o Outcome) String() string {
	switch o {
	case Pending:
		return "Pending"
	case Done:
		return "Done"
	case Interrupted:
		return "Interrupted"
	case Suspended:
		return "Suspended"
	case Explain:
		return "Explain"
	case Back:
		return "Back"
	case Details:
		return "Details"
	}
	return fmt.Sprintf("Outcome(%d)", int(o))
}

// Answer is one part's answer: the question's id and the value chosen, as the
// question carried them, with the label drawn for it.
type Answer struct {
	ID    string
	Value string
	Label string
	// Later is true when the way to decide later was chosen.
	Later bool
	// Typed is true when the answer is text typed for the question's typed
	// part: Value is then the text as typed, trimmed.
	Typed bool
}

// defaultWindow is the list's window before the loop sizes it to the rows.
const defaultWindow = 10

// minWindow is the fewest entries the arrow-key list shows at once
// (spc-2610030911534855, "at least five").
const minWindow = 5

// Picker is the arrow-key list's state (spc-2610030911534855, "The answer
// loop: Arrow keys first, typing to narrow"): a pure function of key events,
// with no terminal, so every behaviour is a test of keys in and state out.
//
// Up and Down move the current entry; Page Up and Page Down move a window;
// Home and End go to the ends, Later being the last. A printable character
// narrows: the typed text is matched by question.Matches against each
// answer's label and value, a plain choice's labels by how they start first
// (narrow), and Backspace widens, Escape clears. Text that is all digits is a
// number instead: it narrows nothing, and Enter chooses the entry with that
// number, which is the entry's place in the full list, so a
// number read off a narrowed list chooses what it names. Enter otherwise
// chooses the current entry, except that on a question with a typed part,
// Enter on text no answer matches answers with the text. An approval (a few
// options, question.Question.Choice not set) has no narrowing: a letter moves
// nothing and a note says so. A number typed there moves the highlight to its
// entry, so the number and the highlight are one answer; one no entry has, or
// one cleared, returns it to where the list opened, and a key that moves the
// highlight drops the number. Left, Right and Tab
// move between the parts of a
// tabbed Ask, and the Ask is done when every part is answered. Later is never
// narrowed away: when nothing matches, it is the current entry.
type Picker struct {
	orig   question.Ask // as the caller gave it: what an answer records
	ask    question.Ask // sanitised: what is drawn and narrowed
	parts  []*part
	tab    int
	window int
	// explain is AllowExplain: ? as the first key asks for the explanation.
	explain bool
	back    bool
	// withhold is Terminal.Withhold.
	withhold func(typed string) bool
	// resting is set once the question has ended or while it is paused: a
	// typed value withhold refuses is then not drawn.
	resting bool
}

// refused reports whether what is typed in pt is a value withhold refuses.
func (p *Picker) refused(pt *part) bool {
	return p.withhold != nil && pt.typed != "" && p.withhold(strings.TrimSpace(pt.typed))
}

// forget drops from pt a typed value withhold refuses, once ENTER on it has
// not been taken.
func (p *Picker) forget(pt *part) {
	if p.refused(pt) {
		note := pt.note
		pt.typed = ""
		pt.refilter(false)
		pt.note = note
	}
}

// AllowExplain makes ? typed as the first key of a part, or at any time at an
// approval, ask for the full explanation (Explain), rather than narrow the list
// by it.
func (p *Picker) AllowExplain() { p.explain = true }

// AllowBack lets ESC with nothing typed answer Back; with text typed it
// clears the text as before.
func (p *Picker) AllowBack() { p.back = true }

// part is one question's list state.
type part struct {
	all    []question.Option // the answers, Later excluded
	typed  string
	shown  []int // indices into all the filter keeps
	cur    int   // index into shown; len(shown) is Later
	top    int   // the first shown entry in the window
	chosen int   // -1 unanswered; an index into all, len(all) for Later, typedChoice(all) for the typed text
	note   string
	// takesTyped is the question's typed part: Enter on text no option
	// matches answers with the text.
	takesTyped bool
	// approval is a question whose letters do nothing (paceOf's oneKey).
	approval bool
	q        question.Question // as drawn, which narrow reads
	// start is the entry the list opened on.
	start int
}

// lettersNote is what an approval says of a letter typed at it.
const lettersNote = "letters do not answer here; use the arrow keys or a number, then ENTER"

// typedChoice is part.chosen for an answer typed for the typed part.
func (pt *part) typedChoice() int { return len(pt.all) + 1 }

// NewPicker is the list for a, its first part shown, each part's default
// entry current (its first, where the question names no default), nothing
// typed.
func NewPicker(a question.Ask) *Picker {
	p := &Picker{orig: a, ask: Safe(a), window: defaultWindow}
	for i, q := range p.ask.Questions {
		all := entries(q)
		all = all[:len(all)-1]
		pt := &part{all: all, chosen: -1, takesTyped: q.Typed != "", approval: paceOf(q) == oneKey, q: q}
		pt.shown = span(len(all))
		pt.start = defaultEntry(a.Questions[i])
		pt.cur = pt.start
		pt.scroll(p.window)
		p.parts = append(p.parts, pt)
	}
	return p
}

// defaultEntry is the index, among q's drawn entries (Later last), of the one
// whose value is q's Default, else 0. It reads the question as given, as the
// answers do: the values are what is recorded.
func defaultEntry(q question.Question) int {
	if q.Default == "" {
		return 0
	}
	for i, o := range entries(q) {
		if o.Value == q.Default {
			return i
		}
	}
	return 0
}

// SetWindow sets how many entries the list shows at once, at least five.
func (p *Picker) SetWindow(n int) {
	p.window = max(n, minWindow)
	for _, pt := range p.parts {
		pt.scroll(p.window)
	}
}

// Tab is the part shown, counted from zero.
func (p *Picker) Tab() int { return p.tab }

// Typed is the text typed into the part shown.
func (p *Picker) Typed() string { return p.cur().typed }

// Shown is the answers the filter keeps, as indices into the part's options
// (a long list's choices); Later is never among them and always offered.
func (p *Picker) Shown() []int { return append([]int(nil), p.cur().shown...) }

// Current is the current entry, as an index into the part's options; the
// number of options is Later.
func (p *Picker) Current() int { return p.cur().current() }

// Above and Below are how many kept answers lie above and below the window.
func (p *Picker) Above() int { return p.cur().top }
func (p *Picker) Below() int {
	pt := p.cur()
	return max(0, len(pt.shown)-(pt.top+p.window))
}

func (p *Picker) cur() *part {
	if len(p.parts) == 0 {
		return &part{chosen: -1}
	}
	return p.parts[p.tab]
}

// Apply takes one key and returns what the list then waits on.
func (p *Picker) Apply(k Key) Outcome {
	if len(p.parts) == 0 {
		return Done
	}
	pt := p.cur()
	pt.note = ""
	switch k.Kind {
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown, KeyHome, KeyEnd:
		if pt.approval {
			pt.typed = ""
		}
	}
	switch k.Kind {
	case KeyInterrupt:
		return Interrupted
	case KeySuspend:
		return Suspended
	case KeyLeft:
		p.tab = (p.tab + len(p.parts) - 1) % len(p.parts)
	case KeyRight, KeyTab:
		p.tab = (p.tab + 1) % len(p.parts)
	case KeyUp:
		pt.cur = max(0, pt.cur-1)
	case KeyDown:
		pt.cur = min(len(pt.shown), pt.cur+1)
	case KeyPageUp:
		pt.cur = max(0, pt.cur-p.window)
	case KeyPageDown:
		pt.cur = min(len(pt.shown), pt.cur+p.window)
	case KeyHome:
		pt.cur = 0
	case KeyEnd:
		pt.cur = len(pt.shown)
	case KeyRune:
		if p.explain && k.Rune == '?' && (pt.typed == "" || pt.approval) {
			return Explain
		}
		if pt.approval && !isNumber(string(k.Rune)) {
			pt.note = lettersNote
			break
		}
		pt.typed += string(k.Rune)
		pt.refilter(!isNumber(pt.typed))
	case KeyBackspace:
		if pt.typed != "" {
			r := []rune(pt.typed)
			pt.typed = string(r[:len(r)-1])
			pt.refilter(false)
		}
	case KeyEscape:
		if p.back && pt.typed == "" {
			return Back
		}
		pt.typed = ""
		pt.refilter(false)
	case KeyEnter:
		return p.enter(pt)
	}
	pt.scroll(p.window)
	return Pending
}

// noSuchNumber is the note for a typed number that is not on a list of n;
// withhold is Terminal.Withhold.
func noSuchNumber(withhold func(string) bool, typed string, n int) string {
	which := "number " + typed
	if withhold != nil && withhold(typed) {
		which = "such number"
	}
	return fmt.Sprintf("there is no %s; the numbers run 1 to %d", which, n)
}

// enter chooses for the part shown: the typed number's entry, or the current
// one. A number out of range chooses nothing and says so.
func (p *Picker) enter(pt *part) Outcome {
	choice := pt.current()
	if isNumber(pt.typed) {
		n, ok := pt.number()
		if !ok {
			pt.note = noSuchNumber(p.withhold, pt.typed, len(pt.all)+1)
			p.forget(pt)
			return Pending
		}
		choice = n - 1
	} else if pt.takesTyped && len(pt.shown) == 0 && strings.TrimSpace(pt.typed) != "" {
		// Text no option matches is the typed answer.
		choice = pt.typedChoice()
	}
	pt.chosen = choice
	pt.note = ""
	for i := 1; i <= len(p.parts); i++ {
		next := (p.tab + i) % len(p.parts)
		if p.parts[next].chosen < 0 {
			p.tab = next
			return Pending
		}
	}
	return Done
}

// Answers is every answered part's answer, in the Ask's order.
func (p *Picker) Answers() []Answer {
	var out []Answer
	for i, pt := range p.parts {
		if pt.chosen < 0 {
			continue
		}
		q, safe := p.orig.Questions[i], p.ask.Questions[i]
		if pt.chosen == pt.typedChoice() {
			text := strings.TrimSpace(pt.typed)
			out = append(out, Answer{ID: q.ID, Value: text, Label: termsafe.Sanitize(text), Typed: true})
			continue
		}
		all, safeAll := entries(q), entries(safe)
		out = append(out, Answer{
			ID:    q.ID,
			Value: all[pt.chosen].Value,
			Label: safeAll[pt.chosen].Label,
			Later: pt.chosen == len(pt.all),
		})
	}
	return out
}

// number is the number typed, where an entry has it.
func (pt *part) number() (n int, ok bool) {
	n, err := strconv.Atoi(pt.typed)
	return n, isNumber(pt.typed) && err == nil && n >= 1 && n <= len(pt.all)+1
}

// current is the current entry as an index into all; len(all) is Later.
func (pt *part) current() int {
	if pt.cur >= len(pt.shown) {
		return len(pt.all)
	}
	return pt.shown[pt.cur]
}

// refilter recomputes what the typed text keeps. Narrowing makes the first
// match current; widening, clearing and a number keep the current entry where
// it is still kept. At an approval nothing narrows: a number some entry has
// makes that entry current, and no such number the one the list opened on.
func (pt *part) refilter(narrowing bool) {
	if pt.approval {
		pt.cur = pt.start
		if n, ok := pt.number(); ok {
			pt.cur = n - 1
		}
		pt.note = ""
		return
	}
	prev := pt.current()
	filter := pt.typed
	if isNumber(filter) {
		filter = ""
	}
	pt.shown = narrow(filter, pt.all, pt.q)
	pt.note = ""
	pt.top = 0
	if narrowing {
		pt.cur = 0
		return
	}
	pt.cur = len(pt.shown)
	if prev == len(pt.all) {
		return
	}
	pt.cur = 0
	for i, idx := range pt.shown {
		if idx == prev {
			pt.cur = i
			break
		}
	}
}

// scroll keeps the current entry inside the window of size w.
func (pt *part) scroll(w int) {
	if pt.cur < len(pt.shown) {
		if pt.cur < pt.top {
			pt.top = pt.cur
		}
		if pt.cur >= pt.top+w {
			pt.top = pt.cur - w + 1
		}
	}
	pt.top = max(0, min(pt.top, len(pt.shown)-w))
}

// narrow returns the indices of the options filter keeps, in order, by the
// one narrowing rule, question.Matches, which guided connect's session shares.
// At a plain choice of q's few answers, where a label starts with the text,
// Later's included, only the labels that do are kept: typing n never keeps a
// yes that holds an n.
func narrow(filter string, opts []question.Option, q question.Question) []int {
	held, starts := make([]int, 0, len(opts)), []int(nil)
	for i, o := range opts {
		if !question.Matches(filter, o) {
			continue
		}
		held = append(held, i)
		if startsWith(o, filter) {
			starts = append(starts, i)
		}
	}
	if len(starts) > 0 && paceOf(q) == moves || namesLater(filter, q) {
		return starts
	}
	return held
}

// startsWith reports whether o's label starts with text, in any letter case.
func startsWith(o question.Option, text string) bool {
	return strings.HasPrefix(strings.ToLower(o.Label), strings.ToLower(text))
}

// namesLater reports whether filter, typed at a plain choice, is the start of
// Later's label, so the list is not said to match nothing.
func namesLater(filter string, q question.Question) bool {
	return filter != "" && paceOf(q) == moves && startsWith(q.Later, filter)
}

// isNumber reports whether s is a number to choose by: one or more digits.
func isNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Lines draws the list in the frame f: head is the part above the answers
// (the chip line, the material and the ask, then a blank line), drawn once
// per part; live is the rest, redrawn as keys arrive: the filter line, the
// window of kept answers with how many lie above and below, Later, and the
// Now: and Change later: lines. f's Tab and Current are the picker's.
func (p *Picker) Lines(f Frame) (head, live []string) {
	if len(p.parts) == 0 {
		return nil, nil
	}
	f.Tab, f.Current = p.tab, p.Current()
	d := newDrawer(f)
	q, pt := p.ask.Questions[p.tab], p.cur()
	head = append(d.head(p.ask, p.tab), "")

	all := entries(q)
	pad := strings.Repeat(" ", indent)
	typed := pt.typed
	if p.resting && p.refused(pt) {
		typed = ""
	}
	switch {
	case isNumber(typed):
		live = append(live, pad+"number: "+typed)
	case typed != "":
		live = append(live, pad+"filter: "+termsafe.Sanitize(typed))
	}
	if pt.note != "" {
		live = append(live, pad+pt.note)
	}
	if len(pt.shown) == 0 && typed == pt.typed && !namesLater(pt.typed, q) {
		live = append(live, pad+fmt.Sprintf("nothing matches %q", termsafe.Sanitize(pt.typed)))
	}
	if pt.top > 0 {
		live = append(live, pad+fmt.Sprintf("%d more above", pt.top))
	}
	end := min(len(pt.shown), pt.top+p.window)
	live = append(live, d.optionLines(all, pt.shown[pt.top:end], f.Current)...)
	if below := len(pt.shown) - end; below > 0 {
		live = append(live, pad+fmt.Sprintf("%d more below", below))
	}
	live = append(live, d.optionLines(all, []int{len(all) - 1}, f.Current)...)
	live = append(live, d.typed(q)...)
	if state := d.state(q); len(state) > 0 {
		live = append(live, "")
		live = append(live, state...)
	}
	return head, live
}

// takes is the pace of the part shown (paceOf).
func (p *Picker) takes() pace { return paceOf(p.ask.Questions[p.tab]) }

// dropped notes that keys of a read were not used.
func (p *Picker) dropped(keys, acts []Key) {
	p.cur().note = droppedNote
	enter := func(k Key) bool { return k.Kind == KeyEnter }
	if slices.ContainsFunc(keys, enter) && !slices.ContainsFunc(acts, enter) {
		p.forget(p.cur())
	}
}

// draw is the list's lines in a window of rows rows: the window of entries is
// the rows left beneath the head and what is above it, less the filter, note,
// more-above, more-below and Later lines, and at least five.
func (p *Picker) draw(f Frame, rows, above int) []string {
	head, _ := p.Lines(f)
	stateLines := 0
	if s := newDrawer(f).state(p.ask.Questions[p.tab]); len(s) > 0 {
		stateLines = len(s) + 1
	}
	p.SetWindow(rows - 1 - above - len(head) - 5 - stateLines)
	head, live := p.Lines(f)
	return append(head, live...)
}

// leaves is the one-line record of an answer; an interrupt leaves the question
// as it was, and any other way out nothing.
func (p *Picker) leaves(out Outcome, f Frame) (lines []string, keep bool) {
	if out == Done {
		return p.Collapsed(f), false
	}
	return nil, out == Interrupted
}

// Collapsed is what stays on screen once the Ask is answered: one plain line
// per part, "› <chip>: <label>".
func (p *Picker) Collapsed(f Frame) []string {
	d := newDrawer(f)
	var out []string
	for i, pt := range p.parts {
		if pt.chosen < 0 {
			continue
		}
		q := p.ask.Questions[i]
		label := termsafe.Sanitize(strings.TrimSpace(pt.typed))
		if pt.chosen != pt.typedChoice() {
			label = entries(q)[pt.chosen].Label
		} else if p.refused(pt) {
			continue
		}
		out = append(out, d.glyph+" "+q.Chip+": "+label)
	}
	return out
}
