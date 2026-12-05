package drivescreen

// window.go is the help and the yours windows (spc-2611251808081374 step 5,
// "The two windows"; criteria 6 and 13). A window is a framed panel in the
// middle of the screen: its name in the top border, the keys that dismiss it
// in the bottom one, and under the ASCII glyph set a frame of ASCII. It is
// pure, as every view here is: a key name in, a result out; a frame in, lines
// out. It acts on nothing: its key handler returns only what the window itself
// does (stay, close, a copy of a command, or close and then hand a key back),
// never anything that sets or withdraws a stop or touches a record.
//
// The window is centred in the frame's window at every size, and never wraps a
// line: every line is cut to the frame's room, one column less than the
// window. Where the panel does not fit, the margins go first, then the body is
// cut at its right and scrolled by the movement keys, and the border goes
// last, once the window has fewer than three rows. A caller that keeps bars in
// view while a window is open (the status bar keeps changing) hands Draw a
// frame whose rows leave them out.
//
// The screen paints a window in one of two ways, so Draw gives both forms:
// Draw is the panel's lines and where its top-left corner stands, for painting
// on top of the full-screen view, and Screen is the whole window, exactly the
// frame's rows with the panel centred and blanks about it, for the alternate
// screen a window opened from the inline view is drawn on. The plain look has
// no panel: PlainText is the window's content as text lines, written once.
//
// Every text the drive did not write (a title, an ask, a reason, a question, a
// sentence, a command) is masked with termsafe.SanitizeLine as the window
// takes it, whether or not the model already masked it, and every line is
// masked again by Frame as it is measured and cut.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// WindowKind is which window a Window is.
type WindowKind int

const (
	// WindowHelp is the help window (`?`): every key that works in the
	// view, the marks with their words, and what the terminal answered for.
	WindowHelp WindowKind = iota + 1
	// WindowYours is the yours window (`y`): one entry per issue that is the
	// person's.
	WindowYours
)

// WindowAct is what a key did to a window. It is the whole of what a window's
// key can do: none of it touches a stop, a run, a record or the drain.
type WindowAct int

const (
	// WindowStay leaves the window open: the key was the window's own (a
	// movement, an expansion) or did nothing.
	WindowStay WindowAct = iota
	// WindowClose closes the window.
	WindowClose
	// WindowCopy asks the caller to copy WindowResult.Copy, a command the loop
	// composed: to the clipboard where the terminal allows it, otherwise shown
	// in the bar for the person to select. The window stays open.
	WindowCopy
	// WindowDismissThen closes the window and hands WindowResult.Then back to
	// the caller to act on as if no window had been open: suspend, repaint
	// and the stop keys.
	WindowDismissThen
)

// WindowResult is what a key pressed in a window asks of its caller.
type WindowResult struct {
	Act WindowAct
	// Copy is the command to copy, masked, with WindowCopy.
	Copy string
	// Then is the key name to act on once the window is closed, with
	// WindowDismissThen.
	Then string
}

// WindowPanel is a window as Draw lays it out: its lines, each exactly Width
// columns, whose first stands at row Row and column Col of the frame's
// window, both counted from zero.
type WindowPanel struct {
	Row, Col, Width int
	Lines           []Line
}

// YoursEntry is one issue that is the person's, as the yours window shows it.
// Every text is masked as the entry is made.
type YoursEntry struct {
	// Mark is the issue's state mark.
	Mark Mark
	// ID is the whole issue id (the run id where the issue has none).
	ID string
	// Title is the issue's title, "" where no event carried one.
	Title string
	// Ask is what is asked of the person, and Command the one command for it.
	Ask, Command string
	// Reason is why the drive is not working the issue: the clause of the
	// event that made it the person's.
	Reason string
	// Question is the question the lane asked, "" for none. The model holds
	// no such field yet, so YoursEntries leaves it empty and a caller that
	// knows the question sets it.
	Question string
	// Sentence is that event's full sentence.
	Sentence string
}

// masked is e with every text masked.
func (e YoursEntry) masked() YoursEntry {
	for _, s := range []*string{&e.ID, &e.Title, &e.Ask, &e.Command, &e.Reason, &e.Question, &e.Sentence} {
		*s = termsafe.SanitizeLine(*s)
	}
	return e
}

// YoursEntries are the yours window's entries for m, read from it and
// changing nothing: one per run that is the person's, in the model's order.
func YoursEntries(m *Model) []YoursEntry {
	if m == nil {
		return nil
	}
	var out []YoursEntry
	for _, r := range m.Yours() {
		id := r.Issue
		if id == "" {
			id = r.Run
		}
		out = append(out, YoursEntry{
			Mark: r.Mark(), ID: id, Title: r.Title, Ask: r.Ask, Command: r.Command,
			Reason: r.Cause, Sentence: r.Sentence,
		}.masked())
	}
	return out
}

// Window is one open window: what it shows, the entry chosen and how far its
// body is scrolled. Make one with HelpWindow or YoursWindow.
type Window struct {
	kind WindowKind
	// keys and features are the help window's key table and the terminal
	// features that ended up on.
	keys     []Key
	features []string
	// entries are the yours window's entries, sel the chosen one, and open
	// whether it is expanded.
	entries []YoursEntry
	sel     int
	open    bool
	// scroll is the body's first row shown; page and maxScroll are the body
	// rows shown and the furthest scroll at the last Draw (maxScroll -1
	// before any).
	scroll, page, maxScroll int
}

// HelpWindow is the help window over keys, the key table of the view it was
// opened from (each key and what it does), and features, the terminal
// features that ended up on, which it lists dim. The marks come from the
// package's own table.
func HelpWindow(keys []Key, features []string) *Window {
	w := &Window{kind: WindowHelp, maxScroll: -1}
	for _, k := range keys {
		w.keys = append(w.keys, Key{termsafe.SanitizeLine(k.Key), termsafe.SanitizeLine(k.Does)})
	}
	for _, s := range features {
		w.features = append(w.features, termsafe.SanitizeLine(s))
	}
	return w
}

// YoursWindow is the yours window over entries, as YoursEntries makes them
// from the model, the first chosen and none expanded.
func YoursWindow(entries []YoursEntry) *Window {
	w := &Window{kind: WindowYours, maxScroll: -1}
	w.SetEntries(entries)
	return w
}

// SetEntries replaces the yours window's entries, as the drive moves on while
// the window is open: the chosen entry stays on the same id where it is still
// listed, and an expanded entry that left the list closes back to the list.
func (w *Window) SetEntries(entries []YoursEntry) {
	id := ""
	if w.sel < len(w.entries) {
		id = w.entries[w.sel].ID
	}
	w.entries = w.entries[:0:0]
	for _, e := range entries {
		w.entries = append(w.entries, e.masked())
	}
	for i, e := range w.entries {
		if e.ID == id {
			w.sel = i
			return
		}
	}
	w.sel, w.open = min(w.sel, max(0, len(w.entries)-1)), false
}

// Kind is which window w is.
func (w *Window) Kind() WindowKind { return w.kind }

// Name is the window's name, as its top border carries it.
func (w *Window) Name() string {
	if w.kind == WindowYours {
		return "yours"
	}
	return "help"
}

// Expanded reports whether the yours window shows one entry whole.
func (w *Window) Expanded() bool { return w.open }

// Selected is the chosen entry of the yours window, and false where it lists
// none.
func (w *Window) Selected() (YoursEntry, bool) {
	if w.kind != WindowYours || w.sel >= len(w.entries) {
		return YoursEntry{}, false
	}
	return w.entries[w.sel], true
}

// winDismissThen are the keys that close a window and then act as they would
// with none open: the stop chord, the interrupt where it arrives as a key,
// suspend and repaint.
var winDismissThen = map[string]bool{drivekeys.StopChord: true, "C-c": true, "C-z": true, "C-l": true}

// Key is what the key name does in w. Movement scrolls the body, or in the
// yours list chooses an entry; the window's own keys close it, expand an
// entry or ask for a copy; suspend, repaint and the stop keys close it and are
// handed back; every other key does nothing.
func (w *Window) Key(name string) WindowResult {
	if winDismissThen[name] {
		return WindowResult{Act: WindowDismissThen, Then: name}
	}
	if w.kind == WindowHelp {
		switch name {
		case "?", drivekeys.ESC, "q", "C-g", drivekeys.RET:
			return WindowResult{Act: WindowClose}
		}
		w.move(name)
		return WindowResult{}
	}
	switch name {
	case "y", "q", "C-g":
		return WindowResult{Act: WindowClose}
	case drivekeys.ESC:
		// Esc goes back one level: from an entry to the list, from the list
		// out of the window.
		if !w.open {
			return WindowResult{Act: WindowClose}
		}
		w.open, w.scroll = false, 0
		return WindowResult{}
	case drivekeys.RET:
		if !w.open && len(w.entries) > 0 {
			w.open, w.scroll = true, 0
		}
		return WindowResult{}
	case "w":
		if e, ok := w.Selected(); ok && e.Command != "" {
			return WindowResult{Act: WindowCopy, Copy: e.Command}
		}
		return WindowResult{}
	}
	if w.open {
		w.move(name)
	} else {
		w.choose(name)
	}
	return WindowResult{}
}

// move scrolls the body for a movement key, held inside the body as the last
// Draw measured it.
func (w *Window) move(name string) {
	page := max(1, w.page)
	switch name {
	case "up", "C-p":
		w.scroll--
	case "down", "C-n":
		w.scroll++
	case "pgup", "M-v":
		w.scroll -= page
	case "pgdn", "C-v":
		w.scroll += page
	case "home", "M-<":
		w.scroll = 0
	case "end", "M->":
		w.scroll = max(0, w.maxScroll)
		if w.maxScroll < 0 {
			w.scroll = 1 << 30
		}
	default:
		return
	}
	if w.maxScroll >= 0 {
		w.scroll = min(w.scroll, w.maxScroll)
	}
	w.scroll = max(0, w.scroll)
}

// choose moves the yours list's choice for a movement key: one entry, a page
// of entries' rows, or to an end. Draw then scrolls the choice into view.
func (w *Window) choose(name string) {
	n := len(w.entries)
	if n == 0 {
		return
	}
	page := max(1, w.page)
	// stride is how many entries a page moves from the choice, by their rows.
	stride := func(step int) int {
		i, rows := w.sel, 0
		for i+step >= 0 && i+step < n && rows < page {
			rows += winListRows(w.entries[i])
			i += step
		}
		return max(1, winAbs(i-w.sel))
	}
	switch name {
	case "up", "C-p":
		w.sel--
	case "down", "C-n":
		w.sel++
	case "pgup", "M-v":
		w.sel -= stride(-1)
	case "pgdn", "C-v":
		w.sel += stride(1)
	case "home", "M-<":
		w.sel = 0
	case "end", "M->":
		w.sel = n - 1
	}
	w.sel = max(0, min(w.sel, n-1))
}

func winAbs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// winListRows is the rows e takes in the yours list: its head, its ask and its
// command where it has them, and the blank after it.
func winListRows(e YoursEntry) int {
	n := 2
	if e.Ask != "" {
		n++
	}
	if e.Command != "" {
		n++
	}
	return n
}

// winItem is one item of a window's body: a line, or a label with a value laid
// into lines beside it.
type winItem struct {
	lead Line
	// value is laid into lines beside lead where wrap is set.
	value string
	style Style
	wrap  bool
	// sel marks the chosen entry's rows.
	sel bool
}

// winRow is one row of a laid-out body.
type winRow struct {
	line Line
	sel  bool
}

// winWrapCap is the widest a value laid into lines makes a window on its own:
// a sentence is read whole, not across the width of a wide terminal.
const winWrapCap = 64

// items is w's body in f.
func (w *Window) items(f Frame) []winItem {
	if w.kind == WindowHelp {
		return w.helpItems(f)
	}
	if len(w.entries) == 0 {
		return []winItem{{lead: Line{{"nothing is yours", Style{}}}}}
	}
	if w.open {
		return w.entryItems(f, w.entries[w.sel])
	}
	var out []winItem
	for i, e := range w.entries {
		sel := i == w.sel
		head := append(f.MarkSpans(e.Mark), Span{" " + e.ID, Bold})
		if e.Title != "" {
			head = append(head, Span{" " + e.Title, Style{}})
		}
		out = append(out, winItem{lead: head, sel: sel})
		indent := strings.Repeat(" ", f.Width(f.MarkSpans(e.Mark))+1)
		if e.Ask != "" {
			out = append(out, winItem{lead: Line{{indent + e.Ask, Style{}}}, sel: sel})
		}
		if e.Command != "" {
			out = append(out, winItem{lead: Line{{indent + e.Command, Bold}}, sel: sel})
		}
		if i < len(w.entries)-1 {
			out = append(out, winItem{})
		}
	}
	return out
}

// entryItems are e whole: its mark and id, then each of its texts beside its
// label, laid into lines.
func (w *Window) entryItems(f Frame, e YoursEntry) []winItem {
	out := []winItem{{lead: append(f.MarkSpans(e.Mark), Span{" " + e.ID, Bold})}}
	fields := []struct{ label, value string }{
		{"title", e.Title}, {"asks", e.Ask}, {"reason", e.Reason},
		{"question", e.Question}, {"said", e.Sentence}, {"command", e.Command},
	}
	labelW := 0
	for _, fl := range fields {
		labelW = max(labelW, len(fl.label))
	}
	for _, fl := range fields {
		if fl.value == "" {
			continue
		}
		style := Style{}
		if fl.label == "command" {
			style = Bold
		}
		lead := Line{{fl.label + strings.Repeat(" ", labelW-len(fl.label)+2), Dim}}
		out = append(out, winItem{lead: lead, value: fl.value, style: style, wrap: true})
	}
	return out
}

// helpItems are the key table, the marks with their words and, dim, the
// terminal features that ended up on.
func (w *Window) helpItems(f Frame) []winItem {
	var out []winItem
	heading := func(s string) { out = append(out, winItem{lead: Line{{s, Bold}}}) }
	heading("keys")
	keyW := 0
	for _, k := range w.keys {
		keyW = max(keyW, f.Columns(f.Mask(k.Key)))
	}
	for _, k := range w.keys {
		out = append(out, winItem{lead: Line{{"  ", Style{}}, {f.Pad(k.Key, keyW), Bold}, {"  " + k.Does, Style{}}}})
	}
	out = append(out, winItem{})
	heading("marks")
	for m := Mark(0); m < markCount; m++ {
		out = append(out, winItem{lead: Line{{"  ", Style{}}, {f.Glyph(m), m.Style()}, {" " + m.Word(), Style{}}}})
	}
	out = append(out, winItem{})
	out = append(out, winItem{lead: Line{{"terminal", Dim}}})
	if len(w.features) == 0 {
		out = append(out, winItem{lead: Line{{"  nothing switched on", Dim}}})
	}
	for _, s := range w.features {
		out = append(out, winItem{lead: Line{{"  " + s, Dim}}})
	}
	return out
}

// winNatural is the width the items ask for: each line whole, a value laid into
// lines at most winWrapCap wide.
func winNatural(f Frame, items []winItem) int {
	n := 0
	for _, it := range items {
		wd := f.Width(it.lead)
		if it.wrap {
			wd += min(f.Columns(f.Mask(it.value)), winWrapCap)
		}
		n = max(n, wd)
	}
	return n
}

// winLayout is items as rows of at most inner columns: a value laid into lines
// beside its label, every row cut to the width.
func winLayout(f Frame, items []winItem, inner int) []winRow {
	var out []winRow
	for _, it := range items {
		if !it.wrap {
			out = append(out, winRow{f.FitLine(it.lead, inner), it.sel})
			continue
		}
		lw := f.Width(it.lead)
		indent := Line{{strings.Repeat(" ", lw), Style{}}}
		for i, s := range f.Wrap(it.value, inner-lw) {
			lead := indent
			if i == 0 {
				lead = it.lead
			}
			out = append(out, winRow{f.FitLine(append(append(Line{}, lead...), Span{s, it.style}), inner), it.sel})
		}
	}
	return out
}

// foot is the cells of the window's bottom row: what dismisses it, and the
// yours window's own keys before that.
func (w *Window) foot() []Key {
	switch {
	case w.kind == WindowHelp:
		return []Key{{"? ESC q C-g RET", "close"}}
	case w.open:
		return []Key{{"ESC", "back"}, {"w", "copy"}, {"y q C-g", "close"}}
	case len(w.entries) > 0:
		return []Key{{"RET", "open"}, {"w", "copy"}, {"ESC y q C-g", "close"}}
	}
	return []Key{{"ESC y q C-g", "close"}}
}

// winFoot is the foot's cells in at most width columns: they go from the
// left, so the cell that closes the window stays; then that cell's keys go
// from the left, so what it does is still said; one key alone is cut.
func (f Frame) winFoot(keys []Key, width int) Line {
	cells := keys
	for len(cells) > 1 && f.Width(winCells(cells)) > width {
		cells = cells[1:]
	}
	last := cells[len(cells)-1]
	for names := strings.Fields(last.Key); len(names) > 1 && f.Width(winCells(cells)) > width; {
		names = names[1:]
		cells = []Key{{strings.Join(names, " "), last.Does}}
	}
	return f.FitLine(winCells(cells), width)
}

// winCells is the cells as one line, the key bold.
func winCells(keys []Key) Line {
	var l Line
	for i, k := range keys {
		if i > 0 {
			l = append(l, Span{"  ", Style{}})
		}
		l = append(l, Span{k.Key, Bold}, Span{" " + k.Does, Style{}})
	}
	return l
}

// winBorder is the frame's glyphs: the box-drawing set, or ASCII.
type winBorder struct{ h, v, tl, tr, bl, br string }

func (f Frame) winBorder() winBorder {
	if f.ASCII() {
		return winBorder{"-", "|", "+", "+", "+", "+"}
	}
	return winBorder{"─", "│", "┌", "┐", "└", "┘"}
}

// winEdge is a border row of width columns: the corner, a rule, the label's
// spans with a blank each side, the rule to the far corner.
func (f Frame) winEdge(left, right, h string, label Line, width int) Line {
	inner := width - 2
	l := Line{{left, Style{}}}
	if inner >= 4 && len(label) > 0 {
		l = append(l, Span{h + " ", Style{}})
		lab := f.FitLine(label, inner-3)
		l = append(l, lab...)
		l = append(l, Span{" ", Style{}})
	}
	return append(l, Span{strings.Repeat(h, max(0, width-1-f.Width(l))), Style{}}, Span{right, Style{}})
}

// Draw is w laid out in f, centred, and false where f is plain, which has no
// panel. It keeps the scroll inside the body at f's size, and the yours list's
// choice in view.
func (w *Window) Draw(f Frame) (WindowPanel, bool) {
	if f.Plain() || f.Rows < 1 {
		return WindowPanel{}, false
	}
	room := f.Room()
	items := w.items(f)
	foot := w.foot()
	name := Line{{w.Name(), Bold}}
	bordered := f.Rows >= 3
	// pad is the columns the border and its blanks take beside the body, and
	// chrome those a border row takes beside its label: the corners, a rule
	// and a blank each side of the label.
	pad, chrome := 0, 0
	if bordered {
		pad, chrome = 4, 6
	}
	want := max(winNatural(f, items)+pad, f.Width(winCells(foot))+chrome, f.Width(name)+chrome)
	width := min(want, room)
	inner := width - pad
	rows := winLayout(f, items, inner)

	// The body's room: the rows less the top and the bottom one, which carry
	// the name and the foot with a border or without; with fewer than three
	// rows, no name, and the foot alone in one.
	bodyRoom := max(0, f.Rows-2)
	if !bordered {
		bodyRoom = max(0, f.Rows-1)
	}
	page := min(len(rows), bodyRoom)
	w.page, w.maxScroll = page, len(rows)-page
	w.scroll = max(0, min(w.scroll, w.maxScroll))
	if w.kind == WindowYours && !w.open {
		first, last := -1, -1
		for i, r := range rows {
			if r.sel {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		if first >= 0 {
			if last >= w.scroll+page {
				w.scroll = last - page + 1
			}
			if first < w.scroll {
				w.scroll = first
			}
		}
	}

	var lines []Line
	b := f.winBorder()
	if bordered {
		lines = append(lines, f.winEdge(b.tl, b.tr, b.h, name, width))
	}
	for _, r := range rows[w.scroll : w.scroll+page] {
		line, padStyle := r.line, Style{}
		if r.sel {
			padStyle = Reverse
			rev := make(Line, len(line))
			for i, s := range line {
				rev[i] = Span{s.Text, s.Style.And(Reverse)}
			}
			line = rev
		}
		line = f.PadLine(line, inner, padStyle)
		if bordered {
			line = append(append(Line{{b.v + " ", Style{}}}, line...), Span{" " + b.v, Style{}})
		}
		lines = append(lines, line)
	}
	if bordered {
		lines = append(lines, f.winEdge(b.bl, b.br, b.h, f.winFoot(foot, max(0, width-5)), width))
	} else {
		lines = append(lines, f.PadLine(f.winFoot(foot, width), width, Style{}))
	}
	return WindowPanel{
		Row:   (f.Rows - len(lines)) / 2,
		Col:   (room - width) / 2,
		Width: width,
		Lines: lines,
	}, true
}

// Screen is w drawn over the whole of f's window: exactly f.Rows lines, the
// panel's centred among blank ones, none wider than f's room. Plain f draws
// nothing.
func (w *Window) Screen(f Frame) []Line {
	p, ok := w.Draw(f)
	if !ok {
		return nil
	}
	out := make([]Line, f.Rows)
	for i, l := range p.Lines {
		out[p.Row+i] = append(Line{{strings.Repeat(" ", p.Col), Style{}}}, l...)
	}
	for i := range out {
		if out[i] == nil {
			out[i] = Line{}
		}
	}
	return out
}

// PlainText is w's content as the plain look writes it once: text lines,
// masked and whole, with no escape byte. The yours window gives every entry
// whole, since there is no entry to open.
func (w *Window) PlainText(f Frame) []string {
	var items []winItem
	switch {
	case w.kind == WindowHelp:
		items = w.helpItems(f)
	case len(w.entries) == 0:
		items = w.items(f)
	default:
		for i, e := range w.entries {
			if i > 0 {
				items = append(items, winItem{})
			}
			items = append(items, w.entryItems(f, e)...)
		}
	}
	out := []string{w.Name() + ":"}
	for _, it := range items {
		s := it.lead.text()
		if it.wrap {
			s += it.value
		}
		out = append(out, strings.TrimRight(f.Mask(s), " "))
	}
	return out
}
