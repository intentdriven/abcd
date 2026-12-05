package drivescreen

// commander.go is the drive's full-screen view (spc-2611251808081374 step 6,
// "The full-screen view: the list and the quick view"; criteria 7 and 9). It
// is pure, as every view of this package is: Key takes a key's name, as
// drivekeys names it, and returns what the drive must do; Draw takes the
// model and the window's size and returns the lines. It writes nothing, reads
// no clock and never acts on the drive: no key of the view stops it, and the
// stop chord only asks.
//
// The screen is four bands: a title bar, the panes, the key bar and the
// status bar.
//
//   - The title bar, in reverse: the breadcrumb on the left and, on the right,
//     what reached an outcome since the person last had the view open.
//   - The list: every issue of the drive in five groups (needs you, running,
//     waiting, queued, done), each under a heading with its count and how
//     many are new since the last look. An issue still moving is one row (a
//     dot where it is new, its mark, its short id, its title, and its stage or
//     state with a time at the right); one that is the person's or done is its
//     two outcome lines. The selection is the whole row in reverse.
//   - The quick view of the selected issue: what is asked and the command
//     first where it is the person's, the whole id and the title, the outcome,
//     the stages, and the newest events. TAB moves the focus to it.
//
// From 90 columns both panes show, the list a little under half the width;
// narrower, one pane shows and Enter swaps the list for the quick view; under
// 40 columns or 10 rows only the two bars and a line saying the window is too
// small. A resize is a Draw at the new size: the selection, held by its issue
// id, the level and each pane's scroll survive it.
//
// The view is a stack of levels, the drive's list at its foot. Step 7 adds the
// timeline, a stage and a finding as levels (levelViews, openFromList) and the
// search and filter as a prompt in the key bar's row (promptOpeners, narrow),
// from files of its own, without changing what this file draws.
//
// Every text the drive did not write is drawn through the frame's Fit, Cut,
// Wrap and FitLine, which mask it before it is measured.

import (
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// Action is what a key in the full-screen view asks the drive to do. The view
// does everything else itself.
type Action int

// The actions a key returns.
const (
	// ActNone is a key the view took, or one that does nothing.
	ActNone Action = iota
	// ActLeave returns to the inline view.
	ActLeave
	// ActAskStop opens the stop question; it sets no stop.
	ActAskStop
	// ActHelp opens the help window.
	ActHelp
	// ActYours opens the yours window.
	ActYours
	// ActLook moves to the next look.
	ActLook
	// ActCopy asks the drive to copy Commander.Copied (step 7).
	ActCopy
)

var actionWords = [...]string{"nothing", "leave", "ask-stop", "help", "yours", "look", "copy"}

// String is the action's word, as the spec names it.
func (a Action) String() string {
	if a < 0 || int(a) >= len(actionWords) {
		return "nothing"
	}
	return actionWords[a]
}

// The sizes the view takes.
const (
	// TwoPaneCols is the narrowest window both panes show in.
	TwoPaneCols = 90
	// FullMinCols and FullMinRows are the smallest window the panes show in;
	// below either only the two bars and the too-small line are drawn.
	FullMinCols = 40
	FullMinRows = 10
)

// QueuedIssue is an issue the drain last counted eligible, in the order it
// would take them: the queued group's rows, an estimate, since the ledger
// moves under a drive.
type QueuedIssue struct {
	Issue, Title string
}

// pane is one of the two panes.
type pane int

const (
	paneList pane = iota
	paneDetail
)

// levelKind is a level of the view. The drive's list is the only one this
// file draws; step 7 adds its own kinds after it.
type levelKind int

const levelDrive levelKind = 0

// level is one level of the stack: what it is about, its focus, and each
// pane's scroll. At the drive's list, issue is the selected issue and row its
// place among the rows, kept for when the issue leaves the list.
type level struct {
	kind  levelKind
	issue string
	// stage, round and item name a stage, a round and a finding, for the
	// levels of step 7.
	stage string
	round int
	item  int
	row   int
	focus pane
	top   [2]int
	// detailFor is the issue the quick view's scroll belongs to: a new
	// selection scrolls it back to the top.
	detailFor string
}

// levelView is how a level below the drive's list is drawn and takes keys.
// Step 7 registers its levels here from a file of its own.
type levelView struct {
	// crumb is the level's part of the breadcrumb.
	crumb func(c *Commander, f Frame, l *level) string
	// body is the level's lines in width columns and rows rows.
	body func(c *Commander, f Frame, l *level, width, rows int) []Line
	// key takes a key at the level, and reports whether it did; a key it
	// leaves goes to the common keys (Esc back, f leave, and the rest).
	key func(c *Commander, l *level, name string) (Action, bool)
}

// levelViews are the levels below the drive's list, by kind.
var levelViews = map[levelKind]levelView{}

// openFromList is the level Enter opens on the selected issue, where step 7
// has registered one; nil leaves Enter on the list doing what this file does.
var openFromList func(c *Commander, issue string) (level, bool)

// prompter is a prompt in the key bar's row, the search and the filter of step
// 7. While one is open it takes every key but the stop chord.
type prompter interface {
	// key takes name and reports whether the prompt closed.
	key(c *Commander, name string) (closed bool)
	// line is the prompt as the key bar's row draws it in width columns.
	line(f Frame, width int) Line
}

// promptOpeners are the keys that open a prompt, as step 7 registers them.
var promptOpeners = map[string]func(c *Commander) prompter{}

// Commander is the full-screen view. Its zero value is ready: the drive's
// list, nothing selected, never opened. It is not safe for concurrent use: the
// drive's one writer drives it.
type Commander struct {
	frame Frame
	now   time.Time
	// lastLook is when the view was last open; since is the last look before
	// this opening, which the catch-up and the new marks count from.
	lastLook, since time.Time
	queued          []QueuedIssue
	queuedSet       bool
	levels          []level
	prompt          prompter
	// narrow, where step 7's filter sets it, keeps the list's rows whose shown
	// text it accepts.
	narrow func(shown string) bool
	// filter is the text narrow matches, and copied what the last w copied
	// (step 7).
	filter string
	copied Copy
	// m, cols and rows are the last Draw's, which the keys move through.
	m          *Model
	cols, rows int
}

// NewCommander is a view drawn in f's look, glyphs and colour; Draw gives it
// the window's size.
func NewCommander(f Frame) *Commander { return &Commander{frame: f} }

// SetFrame changes the look, the glyphs or the colour the view draws in, as
// the look key or the terminal's answers change them.
func (c *Commander) SetFrame(f Frame) { c.frame = f }

// SetNow is the time Draw shows the clock and the running times at; zero, the
// default, draws at the model's latest time.
func (c *Commander) SetNow(t time.Time) { c.now = t }

// Open marks the view open at now: the catch-up and the new marks count from
// the look before it, and now becomes the last look.
func (c *Commander) Open(now time.Time) {
	c.since = c.lastLook
	c.lastLook = now
}

// Close marks the view left at now, the last look the next opening counts
// from.
func (c *Commander) Close(now time.Time) { c.lastLook = now }

// LastLook is when the view was last open, zero for never.
func (c *Commander) LastLook() time.Time { return c.lastLook }

// SetQueued gives the queued group its rows: the issues the drain last counted
// eligible, in its order. Those the drive has touched are left out. Until it
// is called the group is headed by the model's count alone.
func (c *Commander) SetQueued(issues []QueuedIssue) {
	c.queued = append([]QueuedIssue(nil), issues...)
	c.queuedSet = true
}

// Selected is the selected issue's whole id, "" for none.
func (c *Commander) Selected() string { return c.base().issue }

// init gives the view its foot level.
func (c *Commander) init() {
	if len(c.levels) == 0 {
		c.levels = []level{{kind: levelDrive}}
	}
}

// base is the drive's level, the stack's foot.
func (c *Commander) base() *level {
	c.init()
	return &c.levels[0]
}

// top is the level shown.
func (c *Commander) top() *level {
	c.init()
	return &c.levels[len(c.levels)-1]
}

// Key takes the key named name and returns what the drive must do. The stop
// chord asks; f leaves from any level; ?, C-h, y and a open the help, open the
// yours window and change the look; Esc, q and C-g go back one level, and at
// the top leave; TAB moves the focus; Enter goes in; the arrows, C-n, C-p, n
// and p move one row, pgup, pgdn, C-v and M-v a page, home, end, M-< and M->
// to the ends. Step 7's levels and prompts add w and M-w (copy), C-s and C-r
// (search) and / (filter). Any other key does nothing.
func (c *Commander) Key(name string) Action {
	c.init()
	if name == drivekeys.StopChord {
		return ActAskStop
	}
	if c.prompt != nil {
		if c.prompt.key(c, name) {
			c.prompt = nil
		}
		return ActNone
	}
	switch name {
	case "f":
		return ActLeave
	case "?", "C-h":
		return ActHelp
	case "y":
		return ActYours
	case "a":
		return ActLook
	}
	l := c.top()
	if v, ok := levelViews[l.kind]; ok && v.key != nil {
		if act, done := v.key(c, l, name); done {
			return act
		}
	}
	switch name {
	case drivekeys.ESC, "q", "C-g":
		return c.back()
	case drivekeys.TAB:
		if l.kind == levelDrive {
			l.focus = 1 - l.focus
		}
	case drivekeys.RET:
		c.in()
	case "up", "C-p", "p":
		c.move(-1)
	case "down", "C-n", "n":
		c.move(1)
	case "pgup", "M-v":
		c.page(-1)
	case "pgdn", "C-v":
		c.page(1)
	case "home", "M-<":
		c.end(-1)
	case "end", "M->":
		c.end(1)
	default:
		if open := promptOpeners[name]; open != nil {
			c.prompt = open(c)
		}
	}
	return ActNone
}

// back goes back one level: a level below the list is left; at the list in
// one pane, the quick view returns to the list; at the top the view is left.
func (c *Commander) back() Action {
	if len(c.levels) > 1 {
		c.levels = c.levels[:len(c.levels)-1]
		return ActNone
	}
	if l := c.base(); !c.twoPanes() && l.focus == paneDetail {
		l.focus = paneList
		return ActNone
	}
	return ActLeave
}

// in is Enter at the list: in one pane it swaps the list for the quick view;
// otherwise, or from the quick view, it opens the level step 7 registers.
func (c *Commander) in() {
	l := c.top()
	if l.kind != levelDrive {
		return
	}
	if !c.twoPanes() && l.focus == paneList {
		l.focus = paneDetail
		return
	}
	if openFromList != nil && l.issue != "" {
		if next, ok := openFromList(c, l.issue); ok {
			c.levels = append(c.levels, next)
		}
	}
}

// twoPanes reports whether the last Draw's window shows both panes.
func (c *Commander) twoPanes() bool { return c.cols >= TwoPaneCols }

// move moves the focused pane by n: the selection by n rows, or the quick
// view's scroll by n lines.
func (c *Commander) move(n int) {
	l := c.top()
	if l.kind != levelDrive {
		return
	}
	lay := c.layout()
	if l.focus == paneDetail {
		l.top[paneDetail] += n
		c.settle(lay)
		return
	}
	if len(lay.items) == 0 {
		return
	}
	c.selectRow(lay, l.row+n)
}

// page moves the focused pane by a page, its rows less one, in the direction
// dir.
func (c *Commander) page(dir int) {
	l := c.top()
	if l.kind != levelDrive {
		return
	}
	lay := c.layout()
	step := max(1, lay.h-1)
	if l.focus == paneDetail {
		l.top[paneDetail] += dir * step
		c.settle(lay)
		return
	}
	if len(lay.items) == 0 {
		return
	}
	cur := lay.items[l.row].start
	to := l.row
	if dir > 0 {
		to = len(lay.items) - 1
		for i := l.row + 1; i < len(lay.items); i++ {
			if lay.items[i].start >= cur+step {
				to = i
				break
			}
		}
	} else {
		to = 0
		for i := l.row - 1; i >= 0; i-- {
			if lay.items[i].start <= cur-step {
				to = i
				break
			}
		}
	}
	c.selectRow(lay, to)
}

// end moves the focused pane to its first (dir < 0) or last end.
func (c *Commander) end(dir int) {
	l := c.top()
	if l.kind != levelDrive {
		return
	}
	lay := c.layout()
	if l.focus == paneDetail {
		if dir < 0 {
			l.top[paneDetail] = 0
		} else {
			l.top[paneDetail] = len(lay.detail)
		}
		c.settle(lay)
		return
	}
	if len(lay.items) == 0 {
		return
	}
	if dir < 0 {
		c.selectRow(lay, 0)
	} else {
		c.selectRow(lay, len(lay.items)-1)
	}
}

// selectRow selects the row i, held within the list, and keeps it in view.
func (c *Commander) selectRow(lay *layout, i int) {
	l := c.base()
	i = min(max(i, 0), len(lay.items)-1)
	l.row, l.issue = i, lay.items[i].issue
	lay.detail = c.quickView(lay)
	c.settle(lay)
}

// group is one of the list's groups, in the order they stand.
type group int

const (
	groupYours group = iota
	groupRunning
	groupWaiting
	groupQueued
	groupDone
	groupCount
)

var groupNames = [groupCount]string{"needs you", "running", "waiting", "queued", "done"}

// runGroup is the group r stands in: the person's; in hand and running; in
// hand in a wait, or set aside, since a lane set aside is tried again; or
// done, which holds a landing, a merge and an issue passed over, each of which
// the drive has finished with.
func runGroup(r *Run) group {
	switch r.Outcome {
	case OutcomeHandedBack, OutcomeHeld:
		return groupYours
	case OutcomeLanded, OutcomeMerged, OutcomePassedOver:
		return groupDone
	case OutcomeSetAside:
		return groupWaiting
	}
	if r.Wait != nil {
		return groupWaiting
	}
	return groupRunning
}

// item is one row of the list: an issue, its run (nil for one queued), and
// where its lines start among the list's lines.
type item struct {
	issue string
	title string
	run   *Run
	group group
	isNew bool
	start int
	lines []Line
	sel   []Line
}

// layout is the screen as the last Draw's window lays it out.
type layout struct {
	f        Frame
	m        *Model
	ids      *IDs
	now      time.Time
	small    bool
	two      bool
	h        int
	listW    int
	detailW  int
	list     []Line
	headings []bool
	items    []item
	detail   []Line
}

// layout lays the screen out for the last Draw's model and window.
func (c *Commander) layout() *layout {
	m := c.m
	if m == nil {
		m = &Model{}
	}
	f := c.frame
	f.Cols, f.Rows = c.cols, c.rows
	lay := &layout{f: f, m: m, now: c.now}
	if lay.now.IsZero() {
		lay.now = m.Last
	}
	room := f.Room()
	lay.small = c.cols < FullMinCols || c.rows < FullMinRows
	lay.two = c.cols >= TwoPaneCols
	lay.h = max(0, c.rows-3)
	if lay.two {
		lay.listW = (room - 1) * 9 / 20
		lay.detailW = room - lay.listW - 1
	} else {
		lay.listW, lay.detailW = room, room
	}
	lay.ids = c.ids(m)
	c.buildList(lay)
	c.anchor(lay)
	lay.detail = c.quickView(lay)
	return lay
}

// ids are the ids the view shows, the model's and the queued group's, so the
// short forms on the list tell every one of them apart.
func (c *Commander) ids(m *Model) *IDs {
	ids := &IDs{}
	for id := range m.IDs.digits {
		ids.Add(id)
	}
	for _, r := range m.Runs {
		if r.Issue != "" {
			ids.Add(r.Issue)
		}
	}
	for _, q := range c.queued {
		ids.Add(q.Issue)
	}
	return ids
}

// queuedItems are the queued group's issues, those the drive has touched left
// out.
func (c *Commander) queuedItems(m *Model) []QueuedIssue {
	var out []QueuedIssue
	seen := map[string]bool{}
	for _, q := range c.queued {
		if q.Issue == "" || seen[q.Issue] || m.Find(q.Issue) != nil {
			continue
		}
		seen[q.Issue] = true
		out = append(out, q)
	}
	return out
}

// buildList lays out the list's groups and rows at the list's width.
func (c *Commander) buildList(lay *layout) {
	f, m, w := lay.f, lay.m, lay.listW
	var groups [groupCount][]item
	for _, r := range m.Runs {
		g := runGroup(r)
		groups[g] = append(groups[g], item{issue: r.Issue, title: r.Name(), run: r, group: g, isNew: c.isNew(r)})
	}
	queued := c.queuedItems(m)
	for _, q := range queued {
		groups[groupQueued] = append(groups[groupQueued], item{issue: q.Issue, title: q.Title, group: groupQueued})
	}
	for g := range groupCount {
		rows := groups[g]
		for i := range rows {
			rows[i].lines = c.rowLines(lay, &rows[i], false)
			rows[i].sel = c.rowLines(lay, &rows[i], true)
		}
		if c.narrow != nil {
			kept := rows[:0]
			for _, it := range rows {
				if c.narrow(linesText(it.lines)) {
					kept = append(kept, it)
				}
			}
			rows = kept
		}
		count := len(rows)
		if g == groupQueued && !c.queuedSet && c.narrow == nil {
			count = m.Counts().Queued
		}
		if count == 0 {
			continue
		}
		lay.list = append(lay.list, f.FitLine(c.heading(f, g, count, rows), w))
		lay.headings = append(lay.headings, true)
		for _, it := range rows {
			it.start = len(lay.list)
			for _, l := range it.lines {
				lay.list = append(lay.list, l)
				lay.headings = append(lay.headings, false)
			}
			lay.items = append(lay.items, it)
		}
	}
}

// heading is a group's heading: its name, its count, and how many of its rows
// are new; the queued group says its count is an estimate.
func (c *Commander) heading(f Frame, g group, count int, rows []item) Line {
	l := Line{{groupNames[g], Bold}}
	if g == groupQueued {
		return append(l, Span{f.Sep() + "about " + strconv.Itoa(count) + " (an estimate)", Style{}})
	}
	l = append(l, Span{f.Sep() + strconv.Itoa(count), Style{}})
	n := 0
	for _, it := range rows {
		if it.isNew {
			n++
		}
	}
	if n > 0 {
		l = append(l, Span{f.Sep() + strconv.Itoa(n) + " new", Bold})
	}
	return l
}

// newDot is the mark of a row new since the last look, and its blank.
func newDot(f Frame) string {
	if f.ASCII() {
		return "*"
	}
	return "•"
}

// rowLines are an item's lines at the list's width: one line for an issue
// still moving, the two outcome lines for one that is the person's or done.
// Selected, every line is in reverse and fills the width.
func (c *Commander) rowLines(lay *layout, it *item, selected bool) []Line {
	f, w := lay.f, lay.listW
	dot := Span{"  ", Style{}}
	if it.isNew {
		dot = Span{newDot(f) + " ", Bold}
	}
	var out []Line
	if r := it.run; r != nil && (it.group == groupYours || it.group == groupDone) {
		sub := f
		sub.Cols = max(0, w-2) + 1
		for i, l := range sub.Outcome(r) {
			lead := Span{"  ", Style{}}
			if i == 0 {
				lead = dot
			}
			out = append(out, f.FitLine(append(Line{lead}, l...), w))
		}
	} else {
		out = []Line{c.movingRow(lay, it, dot)}
	}
	if !selected {
		return out
	}
	for i, l := range out {
		rev := make(Line, len(l))
		for j, s := range l {
			rev[j] = Span{s.Text, s.Style.And(Reverse)}
		}
		out[i] = f.PadLine(rev, w, Reverse)
	}
	return out
}

// movingRow is the one line of an issue still moving: the new dot, its mark,
// its short id and its title, and its stage or state with a time at the
// right, which goes where the title would keep fewer than a few columns.
func (c *Commander) movingRow(lay *layout, it *item, dot Span) Line {
	f, w := lay.f, lay.listW
	mark, right := MarkNotStarted, ""
	if r := it.run; r != nil {
		mark, right = r.Mark(), c.rowState(lay, r)
	}
	lead := append(Line{dot}, f.MarkSpans(mark)...)
	lead = append(lead, Span{" ", Style{}})
	if it.issue != "" {
		lead = append(lead, Span{f.ShortID(lay.ids, it.issue), Bold}, Span{" ", Style{}})
	}
	title := it.title
	if title == "" {
		title = it.issue
	}
	if right != "" {
		rw := f.Columns(f.Mask(right))
		left := w - f.Width(lead) - rw - 1
		if left >= min(cutLeast, f.Columns(f.Mask(title))) {
			l := append(lead, Span{f.Cut(title, left), Style{}})
			l = append(l, Span{strings.Repeat(" ", w-f.Width(l)-rw), Style{}}, Span{right, Style{}})
			return f.FitLine(l, w)
		}
	}
	return f.FitLine(append(lead, Span{title, Style{}}), w)
}

// rowState is a moving issue's stage or state and a time: the stage running
// and how long it has run, the round that failed last while no other has
// started, a wait and its end, or when it was set aside.
func (c *Commander) rowState(lay *layout, r *Run) string {
	f, now := lay.f, lay.now
	if r.Outcome == OutcomeSetAside {
		return "set aside " + f.Clock(r.Ended)
	}
	if w := r.Wait; w != nil {
		if !w.Until.IsZero() {
			return "waiting until " + f.Clock(w.Until)
		}
		return "waiting " + Elapsed(now.Sub(w.At))
	}
	if st, rd := r.Running(); st != nil {
		return stageRound(st.Name, rd.N) + " " + Elapsed(now.Sub(rd.Start))
	}
	if st, rd, _ := r.LatestFailed(); rd != nil && r.Stages[len(r.Stages)-1] == st && st.last() == rd {
		// Between a failed round and the next: the failure is where it
		// stands.
		return stageRound(st.Name, rd.N) + " failed " + Elapsed(now.Sub(rd.End))
	}
	start := r.Opened
	if start.IsZero() {
		start = r.First
	}
	return "starting " + Elapsed(now.Sub(start))
}

// isNew reports whether r reached the group it stands in after the last look.
func (c *Commander) isNew(r *Run) bool {
	return entered(r).After(c.since)
}

// entered is when r reached the group it stands in: its outcome's time once it
// has one, its wait's start in a wait, and otherwise the latest of its first
// event, its lane's opening and the end of a wait.
func entered(r *Run) time.Time {
	if !r.InHand() {
		return r.Ended
	}
	if r.Wait != nil {
		return r.Wait.At
	}
	t := r.First
	if r.Opened.After(t) {
		t = r.Opened
	}
	for _, e := range r.Events {
		if e.Kind == KindResumed && e.At.After(t) {
			t = e.At
		}
	}
	return t
}

// anchor finds the selection among the rows by its issue, so it stays on the
// same issue as the issue changes group; where the issue has left the list,
// the row at its place is selected.
func (c *Commander) anchor(lay *layout) {
	l := c.base()
	if len(lay.items) == 0 {
		l.row = 0
		return
	}
	for i, it := range lay.items {
		if l.issue != "" && it.issue == l.issue {
			l.row = i
			return
		}
	}
	l.row = min(max(l.row, 0), len(lay.items)-1)
	l.issue = lay.items[l.row].issue
}

// settle keeps each pane's scroll within its lines and the selection in view.
// A scroll the selection does not force is kept as it was, so a resize keeps
// it.
func (c *Commander) settle(lay *layout) {
	l := c.base()
	h := lay.h
	if l.detailFor != l.issue {
		l.top[paneDetail], l.detailFor = 0, l.issue
	}
	if len(lay.items) > 0 && h > 0 {
		it := lay.items[l.row]
		start, end := it.start, it.start+len(it.lines)
		if start > 0 && lay.headings[start-1] && end-(start-1) <= h {
			start--
		}
		if start < l.top[paneList] {
			l.top[paneList] = start
		}
		if end > l.top[paneList]+h {
			l.top[paneList] = end - h
		}
	}
	l.top[paneList] = min(max(l.top[paneList], 0), max(0, len(lay.list)-h))
	l.top[paneDetail] = min(max(l.top[paneDetail], 0), max(0, len(lay.detail)-h))
}

// selected is the selected item, nil for none.
func (lay *layout) selected(l *level) *item {
	if l.row < 0 || l.row >= len(lay.items) {
		return nil
	}
	return &lay.items[l.row]
}

// quickView is the quick view of the selected issue at the detail's width.
func (c *Commander) quickView(lay *layout) []Line {
	f, w := lay.f, lay.detailW
	it := lay.selected(c.base())
	if it == nil {
		if c.narrow != nil {
			return []Line{f.FitLine(Line{{"no issue shows what the filter holds", Dim}}, w)}
		}
		return []Line{f.FitLine(Line{{"no issue yet: the drive has touched none", Dim}}, w)}
	}
	var out []Line
	add := func(l Line) { out = append(out, f.FitLine(l, w)) }
	wrap := func(lead Line, text string, style Style) {
		indent := f.Width(lead)
		for i, s := range f.Wrap(text, w-indent) {
			l := lead
			if i > 0 {
				l = Line{{strings.Repeat(" ", indent), Style{}}}
			}
			add(append(append(Line{}, l...), Span{s, style}))
		}
	}
	blank := func() { out = append(out, Line{}) }
	r := it.run
	if r != nil && r.Yours() {
		if r.Ask != "" {
			wrap(append(f.MarkSpans(MarkYours), Span{" asks: ", Bold}), r.Ask, Style{})
		}
		if r.Command != "" {
			wrap(Line{{"run: ", Bold}}, r.Command, Style{})
		}
		blank()
	}
	if it.issue != "" {
		add(Line{{it.issue, Bold}})
	}
	if it.title != "" && it.title != it.issue {
		wrap(nil, it.title, Style{})
	}
	if r == nil {
		wrap(Line{{"queued: ", Bold}}, "the drain last counted it eligible; an estimate, since the ledger moves under a drive", Style{})
		return out
	}
	wrap(append(f.MarkSpans(r.Mark()), Span{" ", Style{}}), c.outcomeText(lay, r), Style{})
	if len(r.Stages) > 0 {
		blank()
		add(Line{{"stages", Bold}})
		for _, s := range r.Stages {
			add(c.stageLine(lay, s))
		}
	}
	if len(r.Events) > 0 {
		blank()
		add(Line{{"newest events", Bold}})
		for i := len(r.Events) - 1; i >= 0 && i >= len(r.Events)-quickEvents; i-- {
			e := r.Events[i]
			wrap(Line{{f.Clock(e.At) + " ", Dim}}, f.shortForm(e), Style{})
		}
	}
	return out
}

// quickEvents is how many of an issue's newest events the quick view shows.
const quickEvents = 8

// outcomeText is what became of r, or where it stands while in hand.
func (c *Commander) outcomeText(lay *layout, r *Run) string {
	f := lay.f
	if !r.InHand() {
		return outcomeWhat(r)
	}
	if w := r.Wait; w != nil {
		s := "waiting"
		if w.Cause != "" {
			s += ": " + w.Cause
		}
		if !w.Until.IsZero() {
			s += "; resumes about " + f.Clock(w.Until)
		}
		return s
	}
	s := "in hand"
	if r.Lane != "" {
		s += " on " + r.Lane
	}
	if !r.Opened.IsZero() {
		s += " since " + f.Clock(r.Opened)
	}
	return s
}

// stageLine is one stage of the quick view: its mark, its name and last round,
// when it started and how long it took, and how often it failed.
func (c *Commander) stageLine(lay *layout, s *Stage) Line {
	f := lay.f
	failed := 0
	for _, rd := range s.Rounds {
		if rd.State == RoundFailed {
			failed++
		}
	}
	last := s.last()
	mark, took := MarkNotStarted, s.Took()
	if last != nil {
		switch last.State {
		case RoundPassed:
			mark = MarkDone
			if failed > 0 {
				mark = MarkRetried
			}
		case RoundRunning:
			mark, took = MarkRunning, took+lay.now.Sub(last.Start)
		case RoundFailed:
			mark = MarkFailed
		case RoundNotRun:
			mark = MarkWaiting
		}
	}
	n := 0
	if last != nil {
		n = last.N
	}
	l := append(Line{{" ", Style{}}}, f.MarkSpans(mark)...)
	l = append(l, Span{" " + stageRound(s.Name, n), Style{}})
	if len(s.Rounds) > 0 && !s.Rounds[0].Start.IsZero() {
		l = append(l, Span{f.Sep() + f.Clock(s.Rounds[0].Start) + " " + Elapsed(took), Style{}})
	}
	if failed > 0 {
		l = append(l, Span{f.Sep() + strconv.Itoa(failed) + " failed", Red})
	}
	return l
}

// linesText is the text of lines, a space between each, as a filter reads a
// row.
func linesText(ls []Line) string {
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = l.text()
	}
	return strings.Join(parts, " ")
}

// crumbSep is the breadcrumb's separator.
func crumbSep(f Frame) string {
	if f.ASCII() {
		return " > "
	}
	return " › "
}

// titleBar is the title bar: the breadcrumb on the left and the catch-up on
// the right, which goes first where both do not fit.
func (c *Commander) titleBar(lay *layout) Line {
	f, room := lay.f, lay.f.Room()
	crumbs := []string{"drive"}
	for i := 1; i < len(c.levels); i++ {
		l := &c.levels[i]
		if v, ok := levelViews[l.kind]; ok && v.crumb != nil {
			crumbs = append(crumbs, v.crumb(c, f, l))
		}
	}
	left := Line{{" " + strings.Join(crumbs, crumbSep(f)), Reverse.And(Bold)}}
	right := c.catchUp(lay) + " "
	if gap := room - f.Width(left) - f.Columns(f.Mask(right)); gap >= len(barGap) {
		return append(left, Span{strings.Repeat(" ", gap), Reverse}, Span{right, Reverse})
	}
	return f.PadLine(left, room, Reverse)
}

// catchUp is what reached an outcome since the last look before this opening:
// `since 09:20: 1 landed, 1 handed back`, or `nothing new`.
func (c *Commander) catchUp(lay *layout) string {
	f, m := lay.f, lay.m
	label := "since the start"
	if !c.since.IsZero() {
		label = "since " + f.Clock(c.since)
	}
	var n [len(outcomeWords)]int
	for _, r := range m.Runs {
		if !r.InHand() && r.Ended.After(c.since) {
			n[r.Outcome]++
		}
	}
	n[OutcomeLanded] += n[OutcomeMerged]
	var parts []string
	for _, o := range []struct {
		o    Outcome
		word string
	}{
		{OutcomeLanded, "landed"},
		{OutcomeHandedBack, "handed back"},
		{OutcomeHeld, "held"},
		{OutcomeSetAside, "set aside"},
		{OutcomePassedOver, "passed over"},
	} {
		if n[o.o] > 0 {
			parts = append(parts, strconv.Itoa(n[o.o])+" "+o.word)
		}
	}
	if len(parts) == 0 {
		return label + ": nothing new"
	}
	return label + ": " + strings.Join(parts, ", ")
}

// keys are the key bar's cells for where the view stands; the last, which a
// narrow bar keeps, is Esc.
func (c *Commander) keys(lay *layout) []Key {
	if lay.small {
		return []Key{{"f", "back"}}
	}
	l := c.top()
	if l.kind != levelDrive {
		return []Key{{"?", "help"}, {drivekeys.ESC, "back"}}
	}
	if !lay.two && l.focus == paneDetail {
		return []Key{{drivekeys.TAB, "list"}, {"?", "help"}, {drivekeys.ESC, "list"}}
	}
	keys := []Key{{drivekeys.TAB, "detail"}}
	if l.focus == paneDetail {
		keys = []Key{{drivekeys.TAB, "list"}}
	}
	if !lay.two && l.focus == paneList {
		keys = append(keys, Key{drivekeys.RET, "detail"})
	} else if openFromList != nil {
		keys = append(keys, Key{drivekeys.RET, "open"})
	}
	back := "back"
	if c.filter != "" {
		back = "unfilter"
	}
	return append(keys, Key{"?", "help"}, Key{drivekeys.ESC, back})
}

// Draw is the view of m in a window of cols by rows: exactly rows lines, none
// wider than one column less than cols. It is also how the view is told of a
// resize: the selection, the level and each pane's scroll survive it.
func (c *Commander) Draw(m *Model, cols, rows int) []Line {
	c.init()
	c.m, c.cols, c.rows = m, cols, rows
	lay := c.layout()
	c.settle(lay)
	f := lay.f
	room := f.Room()
	if rows <= 0 {
		return nil
	}
	bars := []Line{f.KeyBar(c.keys(lay)), f.StatusBar(lay.m, lay.now)}
	if c.prompt != nil && !lay.small {
		bars[0] = f.PadLine(c.prompt.line(f, room), room, Reverse)
	}
	for i, b := range bars {
		bars[i] = f.FitLine(b, room)
	}
	if rows <= 2 {
		return bars[2-rows:]
	}
	out := make([]Line, 0, rows)
	if lay.small {
		out = append(out, f.FitLine(Line{{"window too small: the full view needs " +
			strconv.Itoa(FullMinCols) + " by " + strconv.Itoa(FullMinRows), Bold}}, room))
		for len(out) < rows-2 {
			out = append(out, Line{})
		}
		return append(out, bars...)
	}
	out = append(out, f.FitLine(c.titleBar(lay), room))
	for _, l := range c.body(lay) {
		out = append(out, f.FitLine(l, room))
	}
	return append(out, bars...)
}

// body is the panes' rows: exactly lay.h lines.
func (c *Commander) body(lay *layout) []Line {
	f, h := lay.f, lay.h
	l := c.top()
	if l.kind != levelDrive {
		if v, ok := levelViews[l.kind]; ok && v.body != nil {
			return window(v.body(c, f, l, f.Room(), h), 0, h)
		}
		return window(nil, 0, h)
	}
	list := c.listWindow(lay)
	detail := window(lay.detail, l.top[paneDetail], h)
	switch {
	case !lay.two && l.focus == paneDetail:
		return detail
	case !lay.two:
		return list
	}
	sep := "│"
	if f.ASCII() {
		sep = "|"
	}
	out := make([]Line, h)
	for i := range h {
		row := f.PadLine(list[i], lay.listW, Style{})
		row = append(row, Span{sep, Dim})
		out[i] = append(row, f.FitLine(detail[i], lay.detailW)...)
	}
	return out
}

// listWindow is the list's rows in view, the selected row in reverse.
func (c *Commander) listWindow(lay *layout) []Line {
	l := c.base()
	lines := lay.list
	if it := lay.selected(l); it != nil {
		lines = append([]Line(nil), lay.list...)
		copy(lines[it.start:], it.sel)
	}
	return window(lines, l.top[paneList], lay.h)
}

// window is h lines of ls from top, blank lines past its end.
func window(ls []Line, top, h int) []Line {
	out := make([]Line, h)
	for i := range h {
		if j := top + i; j >= 0 && j < len(ls) {
			out[i] = ls[j]
		}
	}
	return out
}
