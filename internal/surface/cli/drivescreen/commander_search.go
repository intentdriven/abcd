package drivescreen

// commander_search.go is the full-screen view's search, filter and copy
// (spc-2611251808081374 step 7; criteria 8 and 13).
//
//   - C-s and C-r search the focused pane, forwards and backwards, as the
//     person types, with the prompt in the key bar's row: the list's rows,
//     the quick view's lines, or a level's entries (a finding's lines). A
//     typed character searches on from where the search stands; C-s or C-r
//     again finds the next match in its direction, round the end. Enter keeps
//     the match; Esc, or C-g, puts the selection and the scroll back as they
//     stood at the opening; DEL steps back one step.
//   - / narrows the drive's list to the rows whose shown text holds what is
//     typed. Enter keeps the filter, and Esc, in the prompt or after it,
//     clears it.
//   - w or M-w copies the highlighted issue's whole id, or, where the issue
//     is the person's and the quick view shows the one command the loop
//     composed for it, that command. A copy is a Copy, built from a RecordID
//     or a Command alone, so no title, finding or other text an agent wrote
//     can be in it.
//
// Both search and filter match the text the view shows, after masking, and
// neither resolves an id (dcn-2612021739040334): a search for an id's last
// digits finds the row that shows them because the row shows them, and a
// whole id the list shows only in its short form finds nothing there.
// Matching ignores case. While a prompt is open it takes every key but the
// stop chord, and Paste hands it a bracketed paste's printable characters;
// with none open a paste is dropped whole.

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

func init() {
	promptOpeners["C-s"] = func(c *Commander) prompter { return c.openSearch(1) }
	promptOpeners["C-r"] = func(c *Commander) prompter { return c.openSearch(-1) }
	promptOpeners["/"] = openFilter
	levelViews[levelDrive] = levelView{key: driveKey}
}

// Copy is what w copies: the whole id of the highlighted issue, or the
// command the loop composed where one is shown. It is built only from a
// RecordID or a Command, so it never carries a title, a finding or anything
// an agent wrote. The zero value is nothing to copy.
type Copy struct {
	id  RecordID
	cmd Command
}

// IsZero reports whether there is nothing to copy.
func (p Copy) IsZero() bool { return p.id.s == "" && p.cmd.id.s == "" }

// IsCommand reports whether the copy is a command rather than an id.
func (p Copy) IsCommand() bool { return p.cmd.id.s != "" }

// ID is the id copied, the zero RecordID where the copy is a command.
func (p Copy) ID() RecordID { return p.id }

// Command is the command copied, the zero Command where the copy is an id.
func (p Copy) Command() Command { return p.cmd }

// Text is what is copied: the command, or the whole id; "" for nothing. The
// bar shows it to select where the terminal takes no clipboard string.
func (p Copy) Text() string {
	if p.IsCommand() {
		return p.cmd.String()
	}
	return p.id.String()
}

// Clipboard is the control string that puts the copy on the clipboard
// (control.go's CopyCommand or CopyID), "" for nothing.
func (p Copy) Clipboard() string {
	if p.IsCommand() {
		return CopyCommand(p.cmd)
	}
	return CopyID(p.id)
}

// Copied is what the last w or M-w copied: Key returned ActCopy for it.
func (c *Commander) Copied() Copy { return c.copied }

// Prompting reports whether a search or the filter's prompt is open, which
// takes every key but the stop chord.
func (c *Commander) Prompting() bool { return c.prompt != nil }

// Filter is the text the list is narrowed by, "" for none.
func (c *Commander) Filter() string { return c.filter }

// Paste hands the view a bracketed paste's text: an open prompt takes its
// printable characters as if typed; with none open it is dropped whole, and
// nothing in it acts. It reports whether a prompt took it.
func (c *Commander) Paste(text string) bool {
	if c.prompt == nil {
		return false
	}
	for _, r := range text {
		if !unicode.IsPrint(r) {
			continue
		}
		if c.prompt.key(c, string(r)) {
			c.prompt = nil
			break
		}
	}
	return true
}

// copyKey takes w and M-w at any level: it records the copy and returns
// ActCopy, or ActNone where there is nothing to copy.
func copyKey(c *Commander, name string) (Action, bool) {
	if name != "w" && name != "M-w" {
		return ActNone, false
	}
	c.copied = c.copyNow()
	if c.copied.IsZero() {
		return ActNone, true
	}
	return ActCopy, true
}

// copyNow is what w copies where the view stands: at the drive's list, the
// selected issue's command where it is the person's and the loop composed
// it, else its whole id; below the list, the level's issue's whole id.
func (c *Commander) copyNow() Copy {
	l := c.top()
	issue := l.issue
	if l.kind == levelDrive {
		lay := c.layout()
		it := lay.selected(c.base())
		if it == nil {
			return Copy{}
		}
		if r := it.run; r != nil && r.Yours() {
			if cmd, ok := ParseCommand(r.Command); ok {
				return Copy{cmd: cmd}
			}
		}
		issue = it.issue
	}
	if id, ok := ParseRecordID(issue); ok {
		return Copy{id: id}
	}
	return Copy{}
}

// driveKey takes the keys of the drive's list that this file adds: w and
// M-w copy, and Esc, q and C-g clear a filter before they go back.
func driveKey(c *Commander, _ *level, name string) (Action, bool) {
	if act, ok := copyKey(c, name); ok {
		return act, true
	}
	switch name {
	case drivekeys.ESC, "q", "C-g":
		if c.filter != "" {
			c.setFilter("")
			return ActNone, true
		}
	}
	return ActNone, false
}

// setFilter narrows the list to the rows whose shown text holds q, ignoring
// case; "" shows every row.
func (c *Commander) setFilter(q string) {
	c.filter = q
	if q == "" {
		c.narrow = nil
		return
	}
	want := strings.ToLower(q)
	c.narrow = func(shown string) bool { return strings.Contains(strings.ToLower(shown), want) }
}

// typed is the character a key name types, and whether it types one: a
// single printable character.
func typed(name string) (string, bool) {
	r, n := utf8.DecodeRuneInString(name)
	if n == 0 || n != len(name) || r == utf8.RuneError || !unicode.IsPrint(r) {
		return "", false
	}
	return name, true
}

// promptsFit reports whether the last Draw's window shows the panes, and so
// the key bar's row a prompt is drawn in.
func (c *Commander) promptsFit() bool { return c.cols >= FullMinCols && c.rows >= FullMinRows }

// filterPrompt is the filter's prompt; the text it edits is the view's
// filter, so what is typed narrows the list at once.
type filterPrompt struct{ c *Commander }

// openFilter opens the filter at the drive's list; elsewhere / does nothing.
func openFilter(c *Commander) prompter {
	if c.top().kind != levelDrive || !c.promptsFit() {
		return nil
	}
	return &filterPrompt{c: c}
}

func (p *filterPrompt) key(c *Commander, name string) bool {
	switch name {
	case drivekeys.RET:
		return true
	case drivekeys.ESC, "C-g":
		c.setFilter("")
		return true
	case drivekeys.DEL:
		if q := []rune(c.filter); len(q) > 0 {
			c.setFilter(string(q[:len(q)-1]))
		}
		return false
	}
	if s, ok := typed(name); ok {
		c.setFilter(c.filter + s)
	}
	return false
}

func (p *filterPrompt) line(f Frame, width int) Line {
	return Line{{" filter: ", Reverse.And(Bold)}, {p.c.filter, Reverse}}
}

// searchPrompt is a search in progress: its direction and text, whether its
// text has no match, the level as it stood at the opening, and the steps DEL
// goes back through.
type searchPrompt struct {
	dir     int
	query   string
	failing bool
	start   level
	steps   []searchStep
}

// searchStep is where a search stood before one step.
type searchStep struct {
	dir     int
	query   string
	failing bool
	at      level
}

// openSearch opens a search in the direction dir (1 forwards, -1 back).
func (c *Commander) openSearch(dir int) prompter {
	if !c.promptsFit() {
		return nil
	}
	return &searchPrompt{dir: dir, start: c.top().clone()}
}

// clone is l, its arrays copied by value, for a search to put back.
func (l *level) clone() level { return *l }

func (s *searchPrompt) key(c *Commander, name string) bool {
	switch name {
	case drivekeys.RET:
		return true
	case drivekeys.ESC, "C-g":
		*c.top() = s.start
		return true
	case drivekeys.DEL:
		if n := len(s.steps); n > 0 {
			st := s.steps[n-1]
			s.steps = s.steps[:n-1]
			s.dir, s.query, s.failing = st.dir, st.query, st.failing
			*c.top() = st.at
		}
		return false
	case "C-s", "C-r":
		s.push(c)
		s.dir = 1
		if name == "C-r" {
			s.dir = -1
		}
		if s.query != "" {
			s.find(c, true)
		}
		return false
	}
	if ch, ok := typed(name); ok {
		s.push(c)
		s.query += ch
		s.find(c, false)
	}
	return false
}

// push records where the search stands, for DEL.
func (s *searchPrompt) push(c *Commander) {
	s.steps = append(s.steps, searchStep{dir: s.dir, query: s.query, failing: s.failing, at: c.top().clone()})
}

// find moves the focused pane to the nearest match of the query in the
// search's direction, from where it stands (next: from the one after), round
// the end; where nothing matches it stays and the search is failing.
func (s *searchPrompt) find(c *Commander, next bool) {
	t := c.searchTargets()
	n := len(t.texts)
	want := strings.ToLower(s.query)
	from := t.cur
	if next {
		from += s.dir
	}
	for k := range n {
		i := ((from+s.dir*k)%n + n) % n
		if strings.Contains(strings.ToLower(t.texts[i]), want) {
			t.apply(i)
			s.failing = false
			return
		}
	}
	s.failing = true
}

func (s *searchPrompt) line(f Frame, width int) Line {
	label := " search: "
	if s.dir < 0 {
		label = " search back: "
	}
	if s.failing {
		label = " failing" + label
	}
	return Line{{label, Reverse.And(Bold)}, {s.query, Reverse}}
}

// targets are what a search goes through in the focused pane: each one's
// shown text, the one it stands at, and how it moves to one.
type targets struct {
	texts []string
	cur   int
	apply func(i int)
}

// searchTargets are the focused pane's targets: the list's rows, the quick
// view's lines, a level's entries, or a finding's lines.
func (c *Commander) searchTargets() targets {
	l := c.top()
	if l.kind == levelDrive {
		lay := c.layout()
		c.settle(lay)
		if l.focus == paneDetail {
			texts := make([]string, len(lay.detail))
			for i, ln := range lay.detail {
				texts[i] = ln.text()
			}
			return targets{texts: texts, cur: l.top[paneDetail], apply: func(i int) {
				l.top[paneDetail] = i
				c.settle(lay)
			}}
		}
		texts := make([]string, len(lay.items))
		for i, it := range lay.items {
			texts[i] = linesText(it.lines)
		}
		return targets{texts: texts, cur: l.row, apply: func(i int) { c.selectRow(lay, i) }}
	}
	p, h := c.levelLaidOut(l)
	if len(p.entries) > 0 {
		texts := make([]string, len(p.entries))
		for i, e := range p.entries {
			texts[i] = linesText(e.lines)
		}
		return targets{texts: texts, cur: l.row, apply: func(i int) {
			l.row = i
			settleLevel(l, &p, h)
		}}
	}
	texts := make([]string, len(p.lines))
	for i, ln := range p.lines {
		texts[i] = ln.text()
	}
	return targets{texts: texts, cur: l.top[paneList], apply: func(i int) {
		l.top[paneList] = i
		settleLevel(l, &p, h)
	}}
}
