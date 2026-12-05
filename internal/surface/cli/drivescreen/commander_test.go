package drivescreen

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/term"
)

// The full-screen view (spc-2611251808081374 step 6; criteria 7 and 9): the
// list of the drive's issues in their groups and the quick view of the one
// selected, drawn from the fixture testdata/drive-ten-runs.json at every size
// from 20 by 6 to 200 by 60.

// fullFrame is the frame the view is drawn in: the standard look under
// Unicode with the sixteen colours. Draw gives it the window's size.
func fullFrame() Frame { return Frame{UTF8: true, Color: term.Ansi16} }

// fixtureQueue is the drain's eligible list as the fixture's drive counted
// it: its ten issues in the order the drive took them, each with the first
// title an event carried for it.
func fixtureQueue(t testing.TB) []QueuedIssue {
	t.Helper()
	var out []QueuedIssue
	at := map[string]int{}
	for _, s := range loadDriveFixture(t) {
		e := s.Event
		if e == nil || e.Issue == "" {
			continue
		}
		i, ok := at[e.Issue]
		if !ok {
			i = len(out)
			at[e.Issue] = i
			out = append(out, QueuedIssue{Issue: e.Issue})
		}
		if out[i].Title == "" {
			out[i].Title = e.Title
		}
	}
	return out
}

// liveFixture replays the fixture into one model, as a drive hands its events
// over, and calls at with that model at each named moment; at returns false
// to stop the replay.
func liveFixture(t testing.TB, at func(name string, m *Model) bool) {
	t.Helper()
	m := &Model{}
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		default:
			if !at(s.Moment, m) {
				return
			}
		}
	}
}

// reversed reports whether every span of l that draws text is in reverse.
func reversed(l Line) bool {
	drawn := false
	for _, s := range l {
		if s.Text == "" {
			continue
		}
		if !s.Style.has(reverse) {
			return false
		}
		drawn = true
	}
	return drawn
}

// screenText is a screen as a golden file holds it: each line's text ended by
// a bar, after a '#' where the whole line is in reverse, a '>' where part of
// it is (the selection beside the quick view), and a blank where none is.
func screenText(ls []Line) string {
	var b strings.Builder
	for _, l := range ls {
		switch {
		case reversed(l):
			b.WriteString("#")
		case partReversed(l):
			b.WriteString(">")
		default:
			b.WriteString(" ")
		}
		b.WriteString(l.text() + "|\n")
	}
	return b.String()
}

// partReversed reports whether some span of l that draws text is in reverse.
func partReversed(l Line) bool {
	for _, s := range l {
		if s.Text != "" && s.Style.has(reverse) {
			return true
		}
	}
	return false
}

// press presses each key in turn and returns the last action.
func press(c *Commander, keys ...string) Action {
	act := ActNone
	for _, k := range keys {
		act = c.Key(k)
	}
	return act
}

// selectIssue moves the selection down until it is on issue.
func selectIssue(t *testing.T, c *Commander, issue string) {
	t.Helper()
	press(c, "home")
	for range 40 {
		if c.Selected() == issue {
			return
		}
		c.Key("down")
	}
	t.Fatalf("the selection never reached %s", issue)
}

// listRows are the list pane's rows of the body as the last Draw laid them
// out, the selected row in reverse.
func listRows(c *Commander) []Line { return c.listWindow(c.layout()) }

// headingTexts are the list's group headings as the last Draw laid them out.
func headingTexts(c *Commander) []string {
	lay := c.layout()
	var out []string
	for i, l := range lay.list {
		if lay.headings[i] {
			out = append(out, l.text())
		}
	}
	return out
}

// checkScreen fails where the screen is not rows lines or a line is wider
// than one column less than cols.
func checkScreen(t *testing.T, what string, f Frame, ls []Line, cols, rows int) {
	t.Helper()
	if len(ls) != rows {
		t.Fatalf("%s at %dx%d: %d lines", what, cols, rows, len(ls))
	}
	f.Cols, f.Rows = cols, rows
	for i, l := range ls {
		if w := f.Width(l); w > cols-1 {
			t.Fatalf("%s at %dx%d: line %d is %d columns: %q", what, cols, rows, i+1, w, l.text())
		}
	}
}

func TestCommanderDrawFillsEveryWindowFrom20By6To200By60(t *testing.T) {
	queue := fixtureQueue(t)
	type state struct {
		name  string
		model *Model
		keys  []string
	}
	states := []state{
		{"empty", &Model{}, nil},
		{"end, list", modelAt(t, "end"), []string{"down", "down", "down"}},
		{"stalled, detail scrolled", modelAt(t, "stalled"), []string{"end", drivekeys.TAB, "down", "down"}},
	}
	for _, st := range states {
		c := NewCommander(fullFrame())
		c.SetQueued(queue)
		c.Draw(st.model, 120, 30)
		press(c, st.keys...)
		for cols := 20; cols <= 200; cols++ {
			for rows := 6; rows <= 60; rows++ {
				checkScreen(t, st.name, fullFrame(), c.Draw(st.model, cols, rows), cols, rows)
			}
		}
	}
	// Every frame, the escapes each line paints included, on a coarser grid.
	m := modelAt(t, "second-review-failed")
	for cols := 20; cols <= 200; cols += 9 {
		for _, f := range cardFrames(cols) {
			c := NewCommander(f)
			c.SetQueued(queue)
			for rows := 6; rows <= 60; rows += 7 {
				ls := c.Draw(m, cols, rows)
				checkScreen(t, "every frame", f, ls, cols, rows)
				f.Cols, f.Rows = cols, rows
				checkLines(t, "every frame", f, ls)
			}
		}
	}
}

func TestCommanderGroupsStandInOrderWithTheirCountsAndNewCounts(t *testing.T) {
	queue := fixtureQueue(t)
	c := NewCommander(fullFrame())
	c.SetQueued(queue)
	liveFixture(t, func(name string, m *Model) bool {
		switch name {
		case "first-landed":
			c.Open(m.Last)
			c.Close(m.Last)
		case "held":
			c.Open(m.Last)
			return false
		}
		return true
	})
	m := modelAt(t, "held")
	c.Draw(m, 120, 60)
	heads := headingTexts(c)
	// Since the first landing: three of the four issues that are the
	// person's, and four of the five done, reached their group later; the
	// tenth issue is still queued.
	want := []string{
		"needs you · 4 · 3 new",
		"queued · about 1 (an estimate)",
		"done · 5 · 4 new",
	}
	if strings.Join(heads, "\n") != strings.Join(want, "\n") {
		t.Fatalf("headings are\n%s\nwant\n%s", strings.Join(heads, "\n"), strings.Join(want, "\n"))
	}

	// All five groups, in the order named, where the drive has an issue in
	// each.
	m = modelAt(t, "stalled")
	m.Apply(Event{At: m.Last, Kind: KindOpened, Issue: "iss-2611290000000001", Run: "run-2611290000000001", Lane: "lane-9", Title: "A second lane"})
	c = NewCommander(fullFrame())
	c.SetQueued(queue)
	c.Open(m.Last)
	c.Draw(m, 120, 60)
	heads = nil
	for _, h := range headingTexts(c) {
		heads = append(heads, strings.SplitN(h, " · ", 2)[0])
	}
	if got := strings.Join(heads, ","); got != "needs you,running,waiting,queued,done" {
		t.Fatalf("the groups stand as %s", got)
	}
}

func TestCommanderAnIssueThatIsThePersonsOrDoneIsItsTwoOutcomeLines(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 60)
	lay := c.layout()
	sub := lay.f
	sub.Cols = lay.listW - 2 + 1
	seen := 0
	for _, it := range lay.items {
		if it.group != groupYours && it.group != groupDone {
			if len(it.lines) != 1 {
				t.Errorf("%s, still moving, is %d lines", it.issue, len(it.lines))
			}
			continue
		}
		seen++
		want := sub.Outcome(it.run)
		if len(it.lines) != 2 || len(want) != 2 {
			t.Fatalf("%s is %d lines, its outcome %d", it.issue, len(it.lines), len(want))
		}
		for i := range 2 {
			if got := strings.TrimLeft(it.lines[i].text(), "• "); got != strings.TrimLeft(want[i].text(), " ") {
				t.Errorf("%s line %d is %q, its outcome line %q", it.issue, i+1, got, want[i].text())
			}
		}
	}
	if seen != 9 {
		t.Fatalf("%d issues drawn as outcomes, want the four yours and five done", seen)
	}
}

func TestCommanderTheSelectionIsOneFullWidthReverseRowAndMoves(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 60)
	lay := c.layout()
	order := make([]string, len(lay.items))
	for i, it := range lay.items {
		order[i] = it.issue
	}
	check := func(step string, want int) {
		t.Helper()
		if got := c.Selected(); got != order[want] {
			t.Fatalf("after %s the selection is %s, want %s", step, got, order[want])
		}
		lay := c.layout()
		it := lay.items[want]
		var rev []int
		for i, l := range listRows(c) {
			if reversed(l) {
				rev = append(rev, i)
				if w := lay.f.Width(l); w != lay.listW {
					t.Errorf("after %s the selected line is %d columns, the list %d", step, w, lay.listW)
				}
			}
		}
		top := c.base().top[paneList]
		if len(rev) != len(it.lines) || rev[0] != it.start-top || rev[len(rev)-1] != it.start-top+len(it.lines)-1 {
			t.Fatalf("after %s the reverse lines are %v, want the %d lines of row %d", step, rev, len(it.lines), want)
		}
	}
	check("nothing", 0)
	for _, k := range []string{"down", "C-n", "n"} {
		c.Key(k)
	}
	check("three downs", 3)
	for _, k := range []string{"up", "C-p", "p"} {
		c.Key(k)
	}
	check("three ups", 0)
	c.Key("up")
	check("up at the top", 0)
	c.Key("end")
	check("end", len(order)-1)
	c.Key("down")
	check("down at the end", len(order)-1)
	c.Key("home")
	check("home", 0)
	c.Key("M->")
	check("M->", len(order)-1)
	c.Key("M-<")
	check("M-<", 0)

	// A page moves by the pane's rows less one.
	c.Draw(m, 120, 12)
	h := c.layout().h
	for _, k := range []string{"pgdn", "C-v"} {
		press(c, "home")
		start := c.layout().items[0].start
		c.Key(k)
		lay := c.layout()
		it := lay.items[c.base().row]
		if it.start < start+h-1 || c.base().row == 0 {
			t.Fatalf("%s moved the selection to the row at line %d, from %d with a page of %d", k, it.start, start, h-1)
		}
		before := c.base().row
		c.Key(map[string]string{"pgdn": "pgup", "C-v": "M-v"}[k])
		if c.base().row >= before {
			t.Fatalf("the page back from %s stayed at row %d", k, c.base().row)
		}
	}
}

func TestCommanderTheQuickViewFollowsTheSelectionAskAndCommandFirst(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 40)
	for _, it := range c.layout().items {
		selectIssue(t, c, it.issue)
		detail := c.layout().detail
		var texts []string
		for _, l := range detail {
			texts = append(texts, l.text())
		}
		idAt := -1
		for i, s := range texts {
			if s == it.issue {
				idAt = i
				break
			}
		}
		if idAt < 0 {
			t.Fatalf("the quick view of %s holds no line of its whole id:\n%s", it.issue, strings.Join(texts, "\n"))
		}
		if it.run.Yours() {
			if !strings.HasPrefix(texts[0], "! asks: "+it.run.Ask[:10]) {
				t.Errorf("the quick view of %s opens with %q, not the ask", it.issue, texts[0])
			}
			runAt := -1
			for i, s := range texts {
				if strings.HasPrefix(s, "run: ") {
					runAt = i
					break
				}
			}
			if runAt < 0 || runAt > idAt {
				t.Errorf("the quick view of %s gives the command at line %d, the id at %d", it.issue, runAt, idAt)
			}
		} else if idAt != 0 {
			t.Errorf("the quick view of %s, not the person's, opens with %q", it.issue, texts[0])
		}
	}
}

func TestCommanderTabMovesTheFocusAndTheFocusedPaneScrolls(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 14)
	selectIssue(t, c, "iss-2611250918330417")
	c.Draw(m, 120, 14)
	detail := c.layout().detail
	if len(detail) <= c.layout().h {
		t.Fatalf("the quick view of the fixture's second review is %d lines, too short to scroll", len(detail))
	}
	c.Key(drivekeys.TAB)
	if c.base().focus != paneDetail {
		t.Fatal("TAB did not move the focus to the quick view")
	}
	sel := c.Selected()
	press(c, "down", "down")
	if c.Selected() != sel {
		t.Fatalf("a down in the quick view moved the selection to %s", c.Selected())
	}
	ls := c.Draw(m, 120, 14)
	lay := c.layout()
	if got, want := ls[1].text(), detail[2].text(); !strings.Contains(got, "│"+want) {
		t.Fatalf("scrolled two lines, the first row is %q, want the quick view from %q", got, want)
	}
	if c.base().top[paneDetail] != 2 {
		t.Fatalf("the quick view scrolled to %d, want 2", c.base().top[paneDetail])
	}
	c.Key("end")
	if top := c.base().top[paneDetail]; top != len(detail)-lay.h {
		t.Fatalf("end in the quick view scrolled to %d, want %d", top, len(detail)-lay.h)
	}
	c.Key(drivekeys.TAB)
	c.Key("up")
	if c.Selected() == sel {
		t.Fatal("after TAB back, up did not move the selection")
	}
	if c.base().top[paneDetail] != 0 {
		t.Fatalf("a new selection left the quick view scrolled to %d", c.base().top[paneDetail])
	}
}

func TestCommanderKeysReturnTheirActions(t *testing.T) {
	c := NewCommander(fullFrame())
	c.Draw(modelAt(t, "end"), 120, 40)
	for key, want := range map[string]Action{
		"a":                 ActLook,
		"?":                 ActHelp,
		"C-h":               ActHelp,
		"y":                 ActYours,
		"f":                 ActLeave,
		drivekeys.ESC:       ActLeave,
		"q":                 ActLeave,
		"C-g":               ActLeave,
		drivekeys.StopChord: ActAskStop,
	} {
		if got := c.Key(key); got != want {
			t.Errorf("%s returned %s, want %s", key, got, want)
		}
	}
	for _, key := range append(drivekeys.All(), "k", "x", "1", " ") {
		if key == drivekeys.StopChord {
			continue
		}
		if got := c.Key(key); got == ActAskStop {
			t.Errorf("%s returned ask-stop", key)
		}
	}
	if ActLook.String() != "look" || ActAskStop.String() != "ask-stop" || ActNone.String() != "nothing" {
		t.Fatal("the actions are not named as the spec names them")
	}
}

func TestCommanderTwoPanesFrom90ColumnsAndOneBelow(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	body := func(ls []Line) []string {
		var out []string
		for _, l := range ls[1 : len(ls)-2] {
			out = append(out, l.text())
		}
		return out
	}
	for _, s := range body(c.Draw(m, 90, 24)) {
		if !strings.Contains(s, "│") {
			t.Fatalf("at 90 columns a row has no divider: %q", s)
		}
	}
	if lay := c.layout(); lay.listW >= lay.detailW || lay.listW < (lay.f.Room()*2)/5 {
		t.Fatalf("at 90 columns the list is %d columns and the quick view %d", lay.listW, lay.detailW)
	}
	rows := body(c.Draw(m, 89, 24))
	for _, s := range rows {
		if strings.Contains(s, "│") {
			t.Fatalf("at 89 columns a row has a divider: %q", s)
		}
	}
	if !strings.HasPrefix(rows[0], "needs you") {
		t.Fatalf("at 89 columns the first row is %q, not the list", rows[0])
	}
	if act := c.Key(drivekeys.RET); act != ActNone {
		t.Fatalf("Enter in one pane returned %s", act)
	}
	rows = body(c.Draw(m, 89, 24))
	if !strings.HasPrefix(rows[0], "! asks: ") {
		t.Fatalf("after Enter the first row is %q, not the quick view", rows[0])
	}
	if act := c.Key(drivekeys.ESC); act != ActNone {
		t.Fatalf("Esc from the quick view in one pane returned %s", act)
	}
	if rows = body(c.Draw(m, 89, 24)); !strings.HasPrefix(rows[0], "needs you") {
		t.Fatalf("after Esc the first row is %q, not the list", rows[0])
	}
	if act := c.Key(drivekeys.ESC); act != ActLeave {
		t.Fatalf("Esc at the list returned %s", act)
	}
}

func TestCommanderBelow40By10OnlyTheBarsAndTheTooSmallLine(t *testing.T) {
	m := modelAt(t, "end")
	for _, size := range [][2]int{{39, 24}, {120, 9}, {20, 6}, {39, 9}} {
		cols, rows := size[0], size[1]
		c := NewCommander(fullFrame())
		ls := c.Draw(m, cols, rows)
		f := fullFrame()
		f.Cols, f.Rows = cols, rows
		if !strings.HasPrefix(ls[0].text(), "window too small") {
			t.Errorf("at %dx%d the first line is %q", cols, rows, ls[0].text())
		}
		for i := 1; i < rows-2; i++ {
			if ls[i].text() != "" {
				t.Errorf("at %dx%d line %d is %q", cols, rows, i+1, ls[i].text())
			}
		}
		if got, want := ls[rows-2].text(), f.KeyBar([]Key{{"f", "back"}}).text(); got != want {
			t.Errorf("at %dx%d the key bar is %q, want %q", cols, rows, got, want)
		}
		if got, want := ls[rows-1].text(), f.StatusBar(m, m.Last).text(); got != want {
			t.Errorf("at %dx%d the status bar is %q, want %q", cols, rows, got, want)
		}
	}
	c := NewCommander(fullFrame())
	if ls := c.Draw(m, 40, 10); strings.HasPrefix(ls[0].text(), "window too small") {
		t.Fatal("at 40 by 10 the window is called too small")
	}
}

func TestCommanderTheSelectionStaysOnItsIssueAsTheDriveMovesIt(t *testing.T) {
	const lane1 = "iss-2611261007224410"
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	var groups []group
	liveFixture(t, func(name string, m *Model) bool {
		c.Draw(m, 120, 24)
		switch name {
		case "handed-back-at-judgement":
			selectIssue(t, c, lane1)
		case "first-lane-implementing", "first-landed", "round-did-not-run", "end":
		default:
			return true
		}
		if c.Selected() != lane1 {
			t.Fatalf("at %s the selection is %s", name, c.Selected())
		}
		lay := c.layout()
		groups = append(groups, lay.items[c.base().row].group)
		return true
	})
	want := []group{groupQueued, groupRunning, groupDone, groupDone, groupDone}
	for i := range want {
		if i >= len(groups) || groups[i] != want[i] {
			t.Fatalf("the selected issue stood in groups %v, want %v", groups, want)
		}
	}
}

func TestCommanderAResizeKeepsTheSelectionTheLevelAndTheScroll(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 12)
	press(c, "end", "up", "up")
	c.Draw(m, 120, 12)
	sel, top := c.Selected(), c.base().top[paneList]
	if top == 0 {
		t.Fatal("the list did not scroll")
	}
	for _, cols := range []int{100, 200, 60, 40, 120} {
		c.Draw(m, cols, 12)
		if c.Selected() != sel || c.base().top[paneList] != top {
			t.Fatalf("at %d columns the selection is %s at scroll %d, was %s at %d", cols, c.Selected(), c.base().top[paneList], sel, top)
		}
	}
	// A taller window shows more and a shorter one keeps the selection in
	// view.
	c.Draw(m, 120, 40)
	c.Draw(m, 120, 10)
	lay := c.layout()
	it := lay.items[c.base().row]
	if c.Selected() != sel || it.start < c.base().top[paneList] || it.start+len(it.lines) > c.base().top[paneList]+lay.h {
		t.Fatalf("after a change of height the selection is %s at line %d, the scroll %d", c.Selected(), it.start, c.base().top[paneList])
	}
	// The quick view's scroll and the one-pane depth survive too.
	selectIssue(t, c, "iss-2611250918330417")
	c.Draw(m, 60, 14)
	press(c, drivekeys.RET, "down", "down", "down")
	c.Draw(m, 60, 14)
	if c.base().focus != paneDetail || c.base().top[paneDetail] != 3 {
		t.Fatalf("the quick view stands at focus %d scroll %d", c.base().focus, c.base().top[paneDetail])
	}
	c.Draw(m, 70, 14)
	if c.base().focus != paneDetail || c.base().top[paneDetail] != 3 || c.Selected() != "iss-2611250918330417" {
		t.Fatalf("after a resize the quick view stands at focus %d scroll %d on %s", c.base().focus, c.base().top[paneDetail], c.Selected())
	}
}

func TestCommanderTheTitleBarCountsWhatChangedSinceTheLastLook(t *testing.T) {
	c := NewCommander(fullFrame())
	f := fullFrame()
	var first, held string
	liveFixture(t, func(name string, m *Model) bool {
		switch name {
		case "first-landed":
			c.Open(m.Last)
			first = c.Draw(m, 120, 24)[0].text()
			c.Close(m.Last)
			if !c.LastLook().Equal(m.Last) {
				t.Fatal("leaving did not set the last look")
			}
			f.Cols = 120
			held = "since " + f.Clock(m.Last) + ": 4 landed, 2 handed back, 1 held "
		case "held":
			c.Open(m.Last)
			if !c.LastLook().Equal(m.Last) {
				t.Fatal("entering did not set the last look")
			}
			got := c.Draw(m, 120, 24)[0].text()
			if !strings.HasSuffix(got, held) || !strings.HasPrefix(got, " drive ") {
				t.Fatalf("the title bar is %q, want it to end %q", got, held)
			}
			c.Close(m.Last)
			c.Open(m.Last)
			if got := c.Draw(m, 120, 24)[0].text(); !strings.HasSuffix(got, ": nothing new ") {
				t.Fatalf("opened again at once, the title bar is %q", got)
			}
			return false
		}
		return true
	})
	if want := "since the start: 1 landed, 1 handed back "; !strings.HasSuffix(first, want) {
		t.Fatalf("the first opening's title bar is %q, want it to end %q", first, want)
	}
}

func TestCommanderAtThreeSizesEqualsTheGoldens(t *testing.T) {
	queue := fixtureQueue(t)
	at := func(moment string, sinceMoment string) (*Commander, *Model) {
		c := NewCommander(fullFrame())
		c.SetQueued(queue)
		var m *Model
		liveFixture(t, func(name string, mm *Model) bool {
			if name == sinceMoment {
				c.Open(mm.Last)
				c.Close(mm.Last)
			}
			if name == moment {
				m = mm
				return false
			}
			return true
		})
		c.Open(m.Last)
		return c, m
	}
	c, m := at("second-review-failed", "first-landed")
	c.Draw(m, 90, 24)
	selectIssue(t, c, "iss-2611250918330417")
	screens := map[string]string{
		"testdata/full-90x24.txt":  screenText(c.Draw(m, 90, 24)),
		"testdata/full-120x40.txt": screenText(c.Draw(m, 120, 40)),
	}
	c, m = at("limit-wait", "")
	screens["testdata/full-60x20.txt"] = screenText(c.Draw(m, 60, 20))
	// Each golden is its own subtest, so one that differs hides no other.
	for golden, got := range screens {
		t.Run(golden, func(t *testing.T) { compareGolden(t, golden, got) })
	}
}

// The levels below the list (spc-2611251808081374 step 7): an issue's
// timeline, a stage and a finding, which Enter opens and Esc, q and C-g
// leave one at a time.

// crumbOf is the breadcrumb of a screen: its title bar up to the gap before
// the catch-up.
func crumbOf(ls []Line) string {
	return strings.TrimSpace(strings.SplitN(ls[0].text(), barGap, 2)[0])
}

// levelNow is the level shown, laid out as the last Draw's window lays it.
func levelNow(c *Commander) levelPage {
	p, _ := c.levelLaidOut(c.top())
	return p
}

// cursorTo moves a level's cursor down from its first entry until it is on
// an entry ok accepts.
func cursorTo(t *testing.T, c *Commander, what string, ok func(e entry) bool) {
	t.Helper()
	press(c, "home")
	for range 400 {
		p := levelNow(c)
		if len(p.entries) > 0 && ok(p.entries[c.top().row]) {
			return
		}
		c.Key("down")
	}
	t.Fatalf("the cursor never reached %s", what)
}

// opensStage and opensFinding accept an entry that opens the stage named, or
// the finding of the round and item named.
func opensStage(name string) func(entry) bool {
	return func(e entry) bool { return e.to != nil && e.to.kind == levelStage && e.to.stage == name }
}

func opensFinding(round, item int) func(entry) bool {
	return func(e entry) bool {
		return e.to != nil && e.to.kind == levelFinding && e.to.round == round && e.to.item == item
	}
}

// firstFinding is the first failed round with findings in m, with its run and
// stage.
func firstFinding(t *testing.T, m *Model) (*Run, *Stage, *Round) {
	t.Helper()
	for _, r := range m.Runs {
		for _, s := range r.Stages {
			for _, x := range s.Rounds {
				if x.State == RoundFailed && len(x.Findings) > 0 {
					return r, s, x
				}
			}
		}
	}
	t.Fatal("the fixture holds no failed round with findings")
	return nil, nil, nil
}

// pageText is every line of a level's page, one string a line.
func pageText(p levelPage) string {
	var b strings.Builder
	for _, l := range p.lines {
		b.WriteString(l.text() + "\n")
	}
	return b.String()
}

func TestCommanderEnterGoesToTheTimelineAStageAndAFindingAndBackOneLevel(t *testing.T) {
	m := modelAt(t, "end")
	r, s, x := firstFinding(t, m)
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 40)
	selectIssue(t, c, r.Issue)
	f := fullFrame()
	f.Cols, f.Rows = 120, 40
	short := f.ShortID(c.ids(m), r.Issue)

	if act := c.Key(drivekeys.RET); act != ActNone || len(c.levels) != 2 {
		t.Fatalf("Enter on a row returned %s and left the view %d levels deep", act, len(c.levels))
	}
	ls := c.Draw(m, 120, 40)
	if got, want := crumbOf(ls), "drive › "+short; got != want {
		t.Fatalf("the timeline's breadcrumb is %q, want %q", got, want)
	}
	if c.top().kind != levelTimeline || c.top().issue != r.Issue {
		t.Fatalf("Enter opened level %d on %s", c.top().kind, c.top().issue)
	}

	cursorTo(t, c, "an event of the stage "+s.Name, opensStage(s.Name))
	c.Key(drivekeys.RET)
	ls = c.Draw(m, 120, 40)
	if got, want := crumbOf(ls), "drive › "+short+" › "+s.Name; got != want || len(c.levels) != 3 {
		t.Fatalf("the stage's breadcrumb is %q at depth %d, want %q", got, len(c.levels), want)
	}
	if !strings.Contains(pageText(levelNow(c)), "round "+strconv.Itoa(x.N)) {
		t.Fatalf("the stage does not list round %d:\n%s", x.N, pageText(levelNow(c)))
	}

	cursorTo(t, c, "the round's first finding", opensFinding(x.N, 0))
	c.Key(drivekeys.RET)
	ls = c.Draw(m, 120, 40)
	want := "drive › " + short + " › " + s.Name + " › round " + strconv.Itoa(x.N) + ", finding 1"
	if got := crumbOf(ls); got != want || len(c.levels) != 4 {
		t.Fatalf("the finding's breadcrumb is %q at depth %d, want %q", got, len(c.levels), want)
	}
	if !strings.Contains(strings.Join(strings.Fields(pageText(levelNow(c))), " "), strings.Join(strings.Fields(x.Findings[0]), " ")) {
		t.Fatalf("the finding level does not hold the finding whole:\n%s", pageText(levelNow(c)))
	}

	// A resize keeps the depth.
	c.Draw(m, 60, 20)
	c.Draw(m, 120, 40)
	if len(c.levels) != 4 || c.top().kind != levelFinding {
		t.Fatalf("after a resize the view is %d levels deep", len(c.levels))
	}

	// Esc, q and C-g each go back one level, and at the top leave.
	for i, k := range []string{drivekeys.ESC, "q", "C-g"} {
		if act := c.Key(k); act != ActNone || len(c.levels) != 3-i {
			t.Fatalf("%s returned %s and left the view %d levels deep, want %d", k, act, len(c.levels), 3-i)
		}
	}
	if got := crumbOf(c.Draw(m, 120, 40)); got != "drive" {
		t.Fatalf("back at the list the breadcrumb is %q", got)
	}
	if c.Selected() != r.Issue {
		t.Fatalf("back at the list the selection is %s, was %s", c.Selected(), r.Issue)
	}
	if act := c.Key(drivekeys.ESC); act != ActLeave {
		t.Fatalf("Esc at the top returned %s", act)
	}

	// f leaves from every level.
	for depth := 1; depth <= 4; depth++ {
		c := NewCommander(fullFrame())
		c.Draw(m, 120, 40)
		selectIssue(t, c, r.Issue)
		steps := []func(){
			func() { c.Key(drivekeys.RET) },
			func() { cursorTo(t, c, "the stage", opensStage(s.Name)); c.Key(drivekeys.RET) },
			func() { cursorTo(t, c, "the finding", opensFinding(x.N, 0)); c.Key(drivekeys.RET) },
		}
		for _, step := range steps[:depth-1] {
			step()
		}
		if len(c.levels) != depth {
			t.Fatalf("the view is %d levels deep, want %d", len(c.levels), depth)
		}
		if act := c.Key("f"); act != ActLeave {
			t.Fatalf("f at depth %d returned %s", depth, act)
		}
	}
}

func TestCommanderTheTimelineHoldsEveryStageRoundAndEventAndOneDividerAtTheLastLook(t *testing.T) {
	m := modelAt(t, "end")
	var r *Run
	for _, x := range m.Runs {
		if r == nil || len(x.Events) > len(r.Events) {
			r = x
		}
	}
	look := r.Events[len(r.Events)/2].At
	c := NewCommander(fullFrame())
	c.Open(look)
	c.Close(look)
	c.Open(m.Last)
	c.Draw(m, 120, 40)
	selectIssue(t, c, r.Issue)
	c.Key(drivekeys.RET)
	c.Draw(m, 120, 40)
	p := levelNow(c)
	f := fullFrame()
	f.Cols, f.Rows = 120, 40

	if len(p.entries) != len(r.Events) {
		t.Fatalf("the timeline has %d entries for the issue's %d events:\n%s", len(p.entries), len(r.Events), pageText(p))
	}
	for i, e := range r.Events {
		got := strings.Fields(linesText(p.entries[i].lines))
		want := strings.Fields(f.Clock(e.At) + " " + f.Mask(f.shortForm(e)))
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("entry %d is %q, want %q", i+1, strings.Join(got, " "), strings.Join(want, " "))
		}
	}
	// Every stage and every round: an entry that opens the stage at the time
	// each of its rounds started or ended.
	for _, s := range r.Stages {
		for _, x := range s.Rounds {
			at := x.Start
			if at.IsZero() {
				at = x.End
			}
			found := false
			for _, e := range p.entries {
				if e.to != nil && e.to.stage == s.Name && strings.HasPrefix(e.lines[0].text(), f.Clock(at)+"  ") {
					found = true
				}
			}
			if !found {
				t.Errorf("no entry of the timeline opens %s round %d at %s", s.Name, x.N, f.Clock(at))
			}
		}
	}
	// One divider, where the last look falls.
	div := -1
	for i, l := range p.lines {
		if strings.Contains(l.text(), "last look "+f.Clock(look)) {
			if div >= 0 {
				t.Fatalf("a second divider at line %d", i+1)
			}
			div = i
		}
	}
	if div < 0 {
		t.Fatalf("the timeline has no divider at the last look %s:\n%s", f.Clock(look), pageText(p))
	}
	for i, e := range p.entries {
		if before := e.start < div; before == r.Events[i].At.After(look) {
			t.Errorf("entry %d at %s stands on the wrong side of the divider", i+1, r.Events[i].At)
		}
	}
	// The cursor opens on the first event after the last look.
	if row := c.top().row; row < 0 || p.entries[row].start != div+1 {
		t.Fatalf("the timeline opened on entry %d, not the one after the divider", row)
	}

	// A view never opened before has no last look and draws no divider.
	c = NewCommander(fullFrame())
	c.Draw(m, 120, 40)
	selectIssue(t, c, r.Issue)
	c.Key(drivekeys.RET)
	c.Draw(m, 120, 40)
	if strings.Contains(pageText(levelNow(c)), "last look") {
		t.Fatal("a first opening drew a divider")
	}
}

// findingModel is a drive of one issue whose review failed once with two
// findings, the first holding control bytes and running long, and then
// passed.
func findingModel(evil string) *Model {
	t0 := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	const issue, run = "iss-2612050900000001", "run-2612050900000001"
	m := &Model{}
	for _, e := range []Event{
		{At: t0, Kind: KindOpened, Issue: issue, Run: run, Lane: "lane-1", Title: "The counter resets twice"},
		{At: t0.Add(time.Minute), Kind: KindStageStarted, Issue: issue, Run: run, Stage: "review", Round: 1},
		{At: t0.Add(5 * time.Minute), Kind: KindRoundFailed, Issue: issue, Run: run, Stage: "review", Round: 1,
			Cause: "two findings", Findings: []string{evil, "the second finding"}},
		{At: t0.Add(6 * time.Minute), Kind: KindStageStarted, Issue: issue, Run: run, Stage: "review", Round: 2},
		{At: t0.Add(9 * time.Minute), Kind: KindStageDone, Issue: issue, Run: run, Stage: "review", Round: 2, Cause: "clean"},
	} {
		m.Apply(e)
	}
	return m
}

func TestCommanderAStageListsItsRoundsAndAFindingIsWrappedAfterMasking(t *testing.T) {
	evil := "the \x1b[31mreset\x1b[0m path " + strings.Repeat("loses a count under load ", 8) + "\x07end"
	m := findingModel(evil)
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 30)
	c.Key(drivekeys.RET)
	cursorTo(t, c, "the review", opensStage("review"))
	c.Key(drivekeys.RET)
	c.Draw(m, 120, 30)
	p := levelNow(c)
	text := pageText(p)
	if strings.ContainsAny(text, "\x1b\x07") {
		t.Fatalf("the stage draws a control byte:\n%q", text)
	}
	at := func(s string) int {
		for i, l := range p.lines {
			if strings.Contains(l.text(), s) {
				return i
			}
		}
		t.Fatalf("the stage holds no line with %q:\n%s", s, text)
		return -1
	}
	r1, f1, f2, r2 := at("round 1"), at("1. the "), at("2. the second finding"), at("round 2")
	if !(r1 < f1 && f1 < f2 && f2 < r2) {
		t.Fatalf("the stage stands round 1 at %d, its findings at %d and %d, round 2 at %d:\n%s", r1, f1, f2, r2, text)
	}
	if !strings.Contains(p.lines[r1].text(), "failed") || !strings.Contains(p.lines[r2].text(), "passed") {
		t.Fatalf("the rounds do not say how they ended:\n%s", text)
	}
	if f2 != f1+1 {
		t.Fatalf("the long finding takes lines %d to %d of the stage, not one:\n%s", f1, f2-1, text)
	}

	cursorTo(t, c, "the first finding", opensFinding(1, 0))
	c.Key(drivekeys.RET)
	const cols = 60
	ls := c.Draw(m, cols, 30)
	checkScreen(t, "the finding", fullFrame(), ls, cols, 30)
	p = levelNow(c)
	f := fullFrame()
	f.Cols, f.Rows = cols, 30
	body := p.lines[3:]
	if len(body) < 2 {
		t.Fatalf("the long finding is %d lines at %d columns, not wrapped:\n%s", len(body), cols, pageText(p))
	}
	var words []string
	for _, l := range body {
		if w := f.Width(l); w > f.Room() {
			t.Fatalf("a line of the finding is %d columns: %q", w, l.text())
		}
		if strings.ContainsAny(l.text(), "\x1b\x07") {
			t.Fatalf("the finding draws a control byte: %q", l.text())
		}
		words = append(words, strings.Fields(l.text())...)
	}
	if got, want := strings.Join(words, " "), strings.Join(strings.Fields(f.Mask(evil)), " "); got != want {
		t.Fatalf("the finding reads\n%q\nwant it masked whole\n%q", got, want)
	}
}
