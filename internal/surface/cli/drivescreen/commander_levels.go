package drivescreen

// commander_levels.go is the full-screen view's levels below the drive's list
// (spc-2611251808081374 step 7, "The full-screen view: the timeline, a stage,
// a finding, search, filter and copy"; criteria 7, 8 and 13). Enter on an
// issue opens its timeline, Enter on an event of a stage opens that stage,
// and Enter on a finding opens it whole; Esc, q and C-g go back one level,
// and f leaves from any (commander.go's Key).
//
//   - The timeline: the issue's whole id and title, then every event of the
//     issue in time order with its clock time (each stage's starts, rounds,
//     failures and passes among them), and one divider where the last look
//     before this opening falls. A view never opened before has no last look
//     and draws no divider.
//   - A stage: its rounds in order, each with its mark, its start, how long
//     it took, its state and what its event said; under each failed round
//     its findings, one line each.
//   - A finding: the one finding whole, masked, then wrapped to the width.
//
// Each level is one pane the window's width, with a cursor over its entries
// (an event, a round, a finding) where it has any, and a scroll; both live in
// the level, so a resize keeps them. A finding has no entries and scrolls.
// Every text an issue or an agent wrote is drawn through Wrap, Cut and
// FitLine, which mask it before it is measured.

import (
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// The levels below the drive's list.
const (
	levelTimeline levelKind = iota + 1
	levelStage
	levelFinding
)

// unplaced is a level's cursor before its first drawing, which places it on
// the entry the level opens on.
const unplaced = -1

func init() {
	for _, k := range []levelKind{levelTimeline, levelStage, levelFinding} {
		levelViews[k] = levelView{crumb: levelCrumb, body: levelBody, key: levelKey}
	}
	openFromList = openTimeline
}

// openTimeline is the timeline of issue, the level Enter opens from the list;
// an issue the drive has not touched has none.
func openTimeline(c *Commander, issue string) (level, bool) {
	if c.model().Find(issue) == nil {
		return level{}, false
	}
	return level{kind: levelTimeline, issue: issue, row: unplaced}, true
}

// model is the last Draw's model, an empty one before any.
func (c *Commander) model() *Model {
	if c.m == nil {
		return &Model{}
	}
	return c.m
}

// drawFrame is the frame of the last Draw's window, and the rows the panes
// take in it.
func (c *Commander) drawFrame() (Frame, int) {
	f := c.frame
	f.Cols, f.Rows = c.cols, c.rows
	return f, max(0, c.rows-3)
}

// entry is one entry of a level: where its lines start, its lines, and the
// level Enter opens on it, nil for none.
type entry struct {
	start int
	lines []Line
	to    *level
}

// levelPage is a level laid out in a width: its lines, the entries among
// them (none on a finding), the entry the level opens on, and the line to
// show above it when it does.
type levelPage struct {
	lines   []Line
	entries []entry
	first   int
	lead    int
}

// pageWriter builds a page line by line.
type pageWriter struct {
	f     Frame
	width int
	p     levelPage
}

// add appends a line, fitted to the width, outside any entry.
func (w *pageWriter) add(l Line) { w.p.lines = append(w.p.lines, w.f.FitLine(l, w.width)) }

// blank appends an empty line.
func (w *pageWriter) blank() { w.p.lines = append(w.p.lines, Line{}) }

// wrapped are text's lines after lead, the lines after the first indented to
// lead's width: masked, then wrapped.
func (w *pageWriter) wrapped(lead Line, text string, style Style) []Line {
	indent := w.f.Width(lead)
	var out []Line
	for i, s := range w.f.Wrap(text, w.width-indent) {
		l := lead
		if i > 0 {
			l = Line{{strings.Repeat(" ", indent), Style{}}}
		}
		out = append(out, w.f.FitLine(append(append(Line{}, l...), Span{s, style}), w.width))
	}
	return out
}

// entry appends an entry of lines that opens to, nil for none.
func (w *pageWriter) entry(lines []Line, to *level) {
	w.p.entries = append(w.p.entries, entry{start: len(w.p.lines), lines: lines, to: to})
	w.p.lines = append(w.p.lines, lines...)
}

// levelPage lays the level l out in width columns.
func (c *Commander) levelPage(f Frame, l *level, width int) levelPage {
	w := &pageWriter{f: f, width: width}
	r := c.model().Find(l.issue)
	if r == nil {
		w.add(Line{{"the drive holds no record of " + l.issue, Dim}})
		return w.p
	}
	switch l.kind {
	case levelTimeline:
		c.timelinePage(w, r)
	case levelStage:
		c.stagePage(w, r, l)
	case levelFinding:
		c.findingPage(w, r, l)
	}
	return w.p
}

// timelinePage is r's timeline: its whole id and title, then every event in
// time order with its clock time, and the divider where the last look falls.
// The level opens on the first event after the divider.
func (c *Commander) timelinePage(w *pageWriter, r *Run) {
	f := w.f
	w.add(Line{{r.Issue, Bold}})
	if r.Title != "" {
		for _, l := range w.wrapped(nil, r.Title, Style{}) {
			w.add(l)
		}
	}
	w.blank()
	if len(r.Events) == 0 {
		w.add(Line{{"no events yet", Dim}})
		return
	}
	divided := c.since.IsZero()
	for _, e := range r.Events {
		if !divided && e.At.After(c.since) {
			w.p.first, w.p.lead = len(w.p.entries), 1
			w.add(lookDivider(f, c.since, w.width))
			divided = true
		}
		var to *level
		if e.Stage != "" && r.findStage(e.Stage) != nil {
			to = &level{kind: levelStage, issue: r.Issue, stage: e.Stage, round: e.Round, row: unplaced}
		}
		w.entry(w.wrapped(Line{{f.Clock(e.At) + "  ", Dim}}, f.shortForm(e), Style{}), to)
	}
	if !divided {
		w.p.first, w.p.lead = len(w.p.entries)-1, 0
		w.add(lookDivider(f, c.since, w.width))
	}
}

// lookDivider is the timeline's divider at the last look.
func lookDivider(f Frame, at time.Time, width int) Line {
	h := "─"
	if f.ASCII() {
		h = "-"
	}
	s := h + h + " last look " + f.Clock(at) + " "
	return Line{{s + strings.Repeat(h, max(0, width-f.Columns(s))), Dim}}
}

// roundMark is the mark of a round in its state.
func roundMark(x *Round) Mark {
	switch x.State {
	case RoundRunning:
		return MarkRunning
	case RoundPassed:
		return MarkDone
	case RoundFailed:
		return MarkFailed
	case RoundNotRun:
		return MarkWaiting
	}
	return MarkNotStarted
}

// stagePage is the stage l names: its rounds, each with its mark, start, time
// taken, state and what its event said, and each failed round's findings,
// one line each, which Enter opens whole. The level opens on the round l
// names.
func (c *Commander) stagePage(w *pageWriter, r *Run, l *level) {
	f := w.f
	s := r.findStage(l.stage)
	if s == nil {
		w.add(Line{{"the drive holds no record of the stage " + l.stage, Dim}})
		return
	}
	head := Line{{s.Name, Bold}, {f.Sep() + r.Issue, Style{}}}
	n := len(s.Rounds)
	head = append(head, Span{f.Sep() + strconv.Itoa(n) + " round" + plural(n), Style{}})
	if took := s.Took(); took > 0 {
		head = append(head, Span{f.Sep() + "took " + Elapsed(took), Style{}})
	}
	w.add(head)
	w.blank()
	for _, x := range s.Rounds {
		if x.named(l.round) {
			w.p.first = len(w.p.entries)
		}
		line := append(Line{{" ", Style{}}}, f.MarkSpans(roundMark(x))...)
		line = append(line, Span{" round " + strconv.Itoa(x.N), Bold})
		if !x.Start.IsZero() {
			when := f.Sep() + f.Clock(x.Start)
			if !x.End.IsZero() && x.End.After(x.Start) {
				when += " " + Elapsed(x.End.Sub(x.Start))
			}
			line = append(line, Span{when, Style{}})
		}
		line = append(line, Span{f.Sep() + x.State.String(), Style{}})
		lines := []Line{f.FitLine(line, w.width)}
		said := x.Note
		if x.State != RoundPassed {
			said = x.Reason
		}
		if said != "" {
			lines = append(lines, w.wrapped(Line{{"    ", Style{}}}, said, Style{})...)
		}
		w.entry(lines, nil)
		for i, finding := range x.Findings {
			lead := "    " + strconv.Itoa(i+1) + ". "
			to := &level{kind: levelFinding, issue: r.Issue, stage: s.Name, round: x.N, item: i}
			w.entry([]Line{f.FitLine(Line{{lead, Red}, {f.Cut(finding, w.width-f.Columns(lead)), Style{}}}, w.width)}, to)
		}
	}
}

// plural is "s" for a count other than one.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// findingPage is the finding l names, whole: masked, then wrapped.
func (c *Commander) findingPage(w *pageWriter, r *Run, l *level) {
	f := w.f
	finding, of, ok := l.finding(r)
	if !ok {
		w.add(Line{{"the drive holds no record of this finding", Dim}})
		return
	}
	w.add(Line{{stageRound(l.stage, l.round), Bold}, {f.Sep() + "finding " + strconv.Itoa(l.item+1) + " of " + strconv.Itoa(of), Style{}}})
	w.add(Line{{r.Issue, Style{}}})
	w.blank()
	for _, s := range f.Wrap(finding, w.width) {
		w.p.lines = append(w.p.lines, Line{{s, Style{}}})
	}
}

// finding is the finding the level l names in r, and how many its round has.
func (l *level) finding(r *Run) (string, int, bool) {
	s := r.findStage(l.stage)
	if s == nil {
		return "", 0, false
	}
	for _, x := range s.Rounds {
		if x.N == l.round && l.item >= 0 && l.item < len(x.Findings) {
			return x.Findings[l.item], len(x.Findings), true
		}
	}
	return "", 0, false
}

// levelCrumb is the level's part of the breadcrumb: the issue's short id, the
// stage, then the round and the finding.
func levelCrumb(c *Commander, f Frame, l *level) string {
	switch l.kind {
	case levelTimeline:
		return f.ShortID(c.ids(c.model()), l.issue)
	case levelStage:
		return l.stage
	case levelFinding:
		return "round " + strconv.Itoa(l.round) + ", finding " + strconv.Itoa(l.item+1)
	}
	return ""
}

// settleLevel places l's cursor where it is unplaced, keeps it within the
// entries and in view, and keeps the scroll within the lines.
func settleLevel(l *level, p *levelPage, h int) {
	top := &l.top[paneList]
	if n := len(p.entries); n > 0 {
		if l.row == unplaced {
			l.row = min(max(p.first, 0), n-1)
			*top = p.entries[l.row].start - p.lead
		}
		l.row = min(max(l.row, 0), n-1)
		e := p.entries[l.row]
		if end := e.start + len(e.lines); end > *top+h {
			*top = end - h
		}
		if e.start < *top {
			*top = e.start
		}
	}
	*top = min(max(*top, 0), max(0, len(p.lines)-h))
}

// levelBody is the level's rows in view, the entry under the cursor in
// reverse across the width.
func levelBody(c *Commander, f Frame, l *level, width, rows int) []Line {
	p := c.levelPage(f, l, width)
	settleLevel(l, &p, rows)
	lines := p.lines
	if len(p.entries) > 0 {
		lines = append([]Line(nil), p.lines...)
		e := p.entries[l.row]
		for i, ln := range e.lines {
			rev := make(Line, len(ln))
			for j, s := range ln {
				rev[j] = Span{s.Text, s.Style.And(Reverse)}
			}
			lines[e.start+i] = f.PadLine(rev, width, Reverse)
		}
	}
	return window(lines, l.top[paneList], rows)
}

// levelLaidOut is the level l as the last Draw's window lays it out, settled.
func (c *Commander) levelLaidOut(l *level) (levelPage, int) {
	f, h := c.drawFrame()
	p := c.levelPage(f, l, f.Room())
	settleLevel(l, &p, h)
	return p, h
}

// levelKey takes a key at a level below the list: w copies, the movement
// keys move the cursor or scroll, Enter opens the entry under the cursor,
// and TAB, with one pane, does nothing. The rest go to the common keys.
func levelKey(c *Commander, l *level, name string) (Action, bool) {
	if act, ok := copyKey(c, name); ok {
		return act, true
	}
	switch name {
	case drivekeys.TAB:
		return ActNone, true
	case drivekeys.RET:
		p, _ := c.levelLaidOut(l)
		if len(p.entries) > 0 {
			if to := p.entries[l.row].to; to != nil {
				c.levels = append(c.levels, *to)
			}
		}
		return ActNone, true
	}
	if moved := c.levelMove(l, name); moved {
		return ActNone, true
	}
	return ActNone, false
}

// levelMove moves the cursor, or the scroll where the level has no entries,
// for a movement key, and reports whether name was one.
func (c *Commander) levelMove(l *level, name string) bool {
	p, h := c.levelLaidOut(l)
	step := max(1, h-1)
	n := len(p.entries)
	if n == 0 {
		top := &l.top[paneList]
		switch name {
		case "up", "C-p", "p":
			*top--
		case "down", "C-n", "n":
			*top++
		case "pgup", "M-v":
			*top -= step
		case "pgdn", "C-v":
			*top += step
		case "home", "M-<":
			*top = 0
		case "end", "M->":
			*top = len(p.lines)
		default:
			return false
		}
		settleLevel(l, &p, h)
		return true
	}
	cur := p.entries[l.row].start
	switch name {
	case "up", "C-p", "p":
		l.row--
	case "down", "C-n", "n":
		l.row++
	case "pgup", "M-v":
		to := 0
		for i := l.row - 1; i >= 0; i-- {
			if p.entries[i].start <= cur-step {
				to = i
				break
			}
		}
		l.row = to
	case "pgdn", "C-v":
		to := n - 1
		for i := l.row + 1; i < n; i++ {
			if p.entries[i].start >= cur+step {
				to = i
				break
			}
		}
		l.row = to
	case "home", "M-<":
		l.row = 0
	case "end", "M->":
		l.row = n - 1
	default:
		return false
	}
	settleLevel(l, &p, h)
	return true
}
