package drivescreen

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// The help and the yours windows (spc-2611251808081374 step 5, "The two
// windows"; criteria 6 and 13). A window is a framed panel centred in the
// window at every size, its name in the top border and the keys that dismiss
// it in the bottom one; it never wraps a line, scrolls its body by the
// movement keys where it does not fit, and drops its border last. Its keys act
// on nothing outside it, and every text it did not compose is masked.

// winEnd is the fixture's model at its end, where four issues are the
// person's.
func winEnd(t testing.TB) *Model {
	t.Helper()
	m := &Model{}
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		}
	}
	return m
}

// winKeys is a view's key table, as the bar's builder hands one over.
var winKeys = []Key{
	{"q", "stop"}, {"?", "help"}, {"y", "yours"}, {"f", "full screen"},
	{"a", "look"}, {"C-l", "repaint"}, {"C-z", "suspend"},
}

// winFeatures are terminal features that ended up on.
var winFeatures = []string{"frames as one", "focus events", "bracketed paste"}

// winLooks are the frames each size is drawn in: Unicode in the standard and
// the high-contrast look, and the ASCII set two ways.
func winLooks(cols, rows int) map[string]Frame {
	return map[string]Frame{
		"unicode":        {Cols: cols, Rows: rows, UTF8: true},
		"high-contrast":  {Cols: cols, Rows: rows, UTF8: true, Look: LookHighContrast},
		"ascii-locale":   {Cols: cols, Rows: rows},
		"ambiguous-wide": {Cols: cols, Rows: rows, UTF8: true, AmbiguousWide: true},
	}
}

// winManyEntries are n yours entries, more than a small window holds.
func winManyEntries(n int) []YoursEntry {
	var out []YoursEntry
	for i := range n {
		id := fmt.Sprintf("iss-26112011304%05d", i)
		out = append(out, YoursEntry{
			Mark: MarkYours, ID: id, Title: fmt.Sprintf("Issue number %d", i),
			Ask: "decide what it needs", Command: "abcd " + id,
			Reason: "the issue needs a decision", Sentence: "handed back " + id + ": the issue needs a decision",
		})
	}
	return out
}

// winCase is one window in one state, made afresh.
type winCase struct {
	name string
	make func(t *testing.T) *Window
}

func winCases() []winCase {
	return []winCase{
		{"help", func(*testing.T) *Window { return HelpWindow(winKeys, winFeatures) }},
		{"help-no-features", func(*testing.T) *Window { return HelpWindow(winKeys, nil) }},
		{"yours-list", func(t *testing.T) *Window { return YoursWindow(YoursEntries(winEnd(t))) }},
		{"yours-entry", func(t *testing.T) *Window {
			w := YoursWindow(YoursEntries(winEnd(t)))
			w.Key("down")
			w.Key(drivekeys.RET)
			return w
		}},
		{"yours-none", func(*testing.T) *Window { return YoursWindow(nil) }},
		{"yours-many", func(*testing.T) *Window { return YoursWindow(winManyEntries(12)) }},
	}
}

// winGlyphsOf is the border glyphs f draws, for the tests to look for.
func winGlyphsOf(f Frame) winBorder { return f.winBorder() }

// winRowTexts is each line's text.
func winRowTexts(ls []Line) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.text()
	}
	return out
}

// winBody is a bordered panel's body rows' texts, the border and its blanks
// taken off and the row's trailing blanks trimmed.
func winBody(t *testing.T, f Frame, p WindowPanel) []string {
	t.Helper()
	b := winGlyphsOf(f)
	var out []string
	for _, l := range p.Lines[1 : len(p.Lines)-1] {
		s := l.text()
		if !strings.HasPrefix(s, b.v+" ") || !strings.HasSuffix(s, " "+b.v) {
			t.Fatalf("body row %q is not inside the border", s)
		}
		s = strings.TrimSuffix(strings.TrimPrefix(s, b.v+" "), " "+b.v)
		out = append(out, strings.TrimRight(s, " "))
	}
	return out
}

func TestWindowIsCentredAtEverySizeAndNeverWrapsALine(t *testing.T) {
	for _, c := range winCases() {
		for look, big := range winLooks(1000, 1000) {
			// natural is the panel where everything fits: at each size the
			// margins go first, so the panel is exactly as wide and as tall
			// as fits of it.
			natural, ok := c.make(t).Draw(big)
			if !ok {
				t.Fatalf("%s %s: no panel in a frame of 1000 by 1000", c.name, look)
			}
			w := c.make(t)
			for cols := 20; cols <= 200; cols++ {
				// A value laid into lines takes more of them in a narrower
				// panel, so the panel's whole height is measured at each
				// width, in a window tall enough for all of it.
				tall, ok := c.make(t).Draw(winLooks(cols, 1000)[look])
				if !ok {
					t.Fatalf("%s %s: no panel %d columns wide", c.name, look, cols)
				}
				for rows := 6; rows <= 60; rows++ {
					f := winLooks(cols, rows)[look]
					what := fmt.Sprintf("%s %s %dx%d", c.name, look, cols, rows)
					p, ok := w.Draw(f)
					if !ok {
						t.Fatalf("%s: no panel", what)
					}
					room := f.Room()
					if p.Width != min(natural.Width, room) || len(p.Lines) != min(len(tall.Lines), rows) {
						t.Fatalf("%s: panel %dx%d, want %dx%d", what, p.Width, len(p.Lines),
							min(natural.Width, room), min(len(tall.Lines), rows))
					}
					left, right := p.Col, room-p.Col-p.Width
					top, bottom := p.Row, rows-p.Row-len(p.Lines)
					if left < 0 || right < 0 || left-right > 1 || right-left > 1 {
						t.Fatalf("%s: margins left %d right %d, not centred in the room", what, left, right)
					}
					if top < 0 || bottom < 0 || top-bottom > 1 || bottom-top > 1 {
						t.Fatalf("%s: margins top %d bottom %d, not centred", what, top, bottom)
					}
					b := winGlyphsOf(f)
					first, last := p.Lines[0].text(), p.Lines[len(p.Lines)-1].text()
					if !strings.HasPrefix(first, b.tl) || !strings.HasSuffix(first, b.tr) ||
						!strings.HasPrefix(last, b.bl) || !strings.HasSuffix(last, b.br) {
						t.Fatalf("%s: the border is gone at %d rows:\n%s\n%s", what, rows, first, last)
					}
					if !strings.Contains(first, w.Name()) {
						t.Fatalf("%s: the top border %q does not carry the name", what, first)
					}
					if !strings.Contains(last, "close") {
						t.Fatalf("%s: the bottom border %q does not say what closes it", what, last)
					}
					for i, l := range p.Lines {
						if f.Width(l) != p.Width {
							t.Fatalf("%s: panel line %d is %d columns, want %d: %q", what, i, f.Width(l), p.Width, l.text())
						}
						if strings.ContainsAny(l.text(), "\n\r") {
							t.Fatalf("%s: panel line %d breaks: %q", what, i, l.text())
						}
					}
					screen := w.Screen(f)
					if len(screen) != rows {
						t.Fatalf("%s: the screen is %d lines, want %d", what, len(screen), rows)
					}
					for i, l := range screen {
						if f.Width(l) > room {
							t.Fatalf("%s: screen line %d is %d columns, over the room %d", what, i, f.Width(l), room)
						}
						want := ""
						if i >= p.Row && i < p.Row+len(p.Lines) {
							want = strings.Repeat(" ", p.Col) + p.Lines[i-p.Row].text()
						}
						if l.text() != want {
							t.Fatalf("%s: screen line %d is %q, want %q", what, i, l.text(), want)
						}
					}
				}
			}
		}
	}
}

func TestWindowDropsItsBorderLastAsItShrinks(t *testing.T) {
	for _, c := range winCases() {
		for look, f := range winLooks(60, 3) {
			w := c.make(t)
			b := winGlyphsOf(f)
			p, _ := w.Draw(f)
			if len(p.Lines) != 3 || !strings.HasPrefix(p.Lines[0].text(), b.tl) {
				t.Fatalf("%s %s: at 3 rows the panel is %q, want the border and one body row", c.name, look, winRowTexts(p.Lines))
			}
			for rows := 2; rows >= 1; rows-- {
				f.Rows = rows
				p, ok := w.Draw(f)
				if !ok || len(p.Lines) != rows {
					t.Fatalf("%s %s: at %d rows the panel is %d lines", c.name, look, rows, len(p.Lines))
				}
				for _, l := range p.Lines {
					if s := l.text(); strings.HasPrefix(s, b.tl) || strings.HasPrefix(s, b.bl) || strings.HasPrefix(s, b.v) {
						t.Fatalf("%s %s: at %d rows a border stands: %q", c.name, look, rows, s)
					}
				}
				if foot := p.Lines[len(p.Lines)-1].text(); !strings.Contains(foot, "close") {
					t.Fatalf("%s %s: at %d rows the last line %q does not say what closes it", c.name, look, rows, foot)
				}
			}
		}
	}
}

func TestWindowUnderTheASCIIGlyphsIsDrawnInASCII(t *testing.T) {
	for _, c := range winCases() {
		for _, look := range []string{"ascii-locale", "ambiguous-wide"} {
			f := winLooks(80, 24)[look]
			for i, l := range c.make(t).Screen(f) {
				for _, r := range l.text() {
					if r >= 0x80 {
						t.Fatalf("%s %s: line %d holds %q: %q", c.name, look, i, r, l.text())
					}
				}
			}
		}
		p, _ := c.make(t).Draw(winLooks(80, 24)["unicode"])
		if !strings.HasPrefix(p.Lines[0].text(), "┌─ ") {
			t.Fatalf("%s: the Unicode frame opens %q", c.name, p.Lines[0].text())
		}
	}
}

func TestWindowScrollsItsBodyByTheMovementKeys(t *testing.T) {
	f := Frame{Cols: 60, Rows: 6, UTF8: true}
	tall := Frame{Cols: 60, Rows: 60, UTF8: true}
	whole := func(w *Window) []string {
		p, _ := w.Draw(tall)
		return winBody(t, tall, p)
	}
	for _, c := range []winCase{winCases()[0], winCases()[3]} {
		all := whole(c.make(t))
		page := f.Rows - 2
		if len(all) <= page {
			t.Fatalf("%s: the body has %d rows, too few to scroll in %d", c.name, len(all), page)
		}
		shown := func(w *Window) []string {
			p, _ := w.Draw(f)
			return winBody(t, f, p)
		}
		at := func(from int) []string { return all[from : from+page] }
		w := c.make(t)
		if got := shown(w); !reflect.DeepEqual(got, at(0)) {
			t.Fatalf("%s: the body opens on %q, want %q", c.name, got, at(0))
		}
		last := len(all) - page
		steps := []struct {
			key  string
			want int
		}{
			{"down", 1}, {"C-n", 2}, {"up", 1}, {"C-p", 0}, {"up", 0},
			{"pgdn", min(page, last)}, {"pgup", 0}, {"C-v", min(page, last)}, {"M-v", 0},
			{"end", last}, {"down", last}, {"C-v", last}, {"home", 0}, {"M->", last}, {"M-<", 0},
		}
		for _, s := range steps {
			if r := w.Key(s.key); r != (WindowResult{}) {
				t.Fatalf("%s: %s gave %+v, want the window to stay", c.name, s.key, r)
			}
			if got := shown(w); !reflect.DeepEqual(got, at(s.want)) {
				t.Fatalf("%s: after %s the body is %q, want it from row %d: %q", c.name, s.key, got, s.want, at(s.want))
			}
		}
		for range 100 {
			w.Key("down")
		}
		if got := shown(w); !reflect.DeepEqual(got, at(last)) {
			t.Fatalf("%s: a hundred downs scroll past the end: %q", c.name, got)
		}
	}
}

// winChosen is the id on the panel's reversed rows, which mark the chosen
// entry, and how many rows are reversed.
func winChosen(t *testing.T, p WindowPanel) (string, int) {
	t.Helper()
	id, n := "", 0
	for _, l := range p.Lines {
		rev := false
		for _, s := range l {
			if s.Style.has(reverse) {
				rev = true
			}
		}
		if !rev {
			continue
		}
		n++
		if m := regexp.MustCompile(`iss-\d+`).FindString(l.text()); m != "" && id == "" {
			id = m
		}
	}
	return id, n
}

func TestYoursMovementChoosesAnEntryAndKeepsItInView(t *testing.T) {
	entries := winManyEntries(12)
	f := Frame{Cols: 70, Rows: 12, UTF8: true}
	w := YoursWindow(entries)
	check := func(after string, want int) {
		t.Helper()
		p, _ := w.Draw(f)
		id, n := winChosen(t, p)
		if id != entries[want].ID || n != 3 {
			t.Fatalf("after %s the reversed rows are %d naming %q, want the 3 of %s", after, n, id, entries[want].ID)
		}
		if e, ok := w.Selected(); !ok || e.ID != entries[want].ID {
			t.Fatalf("after %s the chosen entry is %q, want %s", after, e.ID, entries[want].ID)
		}
	}
	check("opening", 0)
	for _, s := range []struct {
		key  string
		want int
	}{
		{"down", 1}, {"C-n", 2}, {"up", 1}, {"C-p", 0}, {"up", 0},
		{"end", 11}, {"down", 11}, {"home", 0}, {"M->", 11}, {"M-<", 0},
	} {
		if r := w.Key(s.key); r != (WindowResult{}) {
			t.Fatalf("%s gave %+v", s.key, r)
		}
		check(s.key, s.want)
	}
	// A page moves by the entries a page of rows holds: a body of ten rows
	// moves three entries of four rows each.
	for _, s := range []struct {
		key  string
		want int
	}{{"pgdn", 3}, {"C-v", 6}, {"pgup", 3}, {"M-v", 0}} {
		w.Key(s.key)
		check(s.key, s.want)
	}
	for i := range 11 {
		w.Key("down")
		check("down", i+1)
	}
}

func TestYoursKeepsTheChoiceOnTheSameIssueAsTheDriveMovesOn(t *testing.T) {
	entries := winManyEntries(5)
	w := YoursWindow(entries[1:])
	w.Key("down")
	w.Key("down")
	if e, _ := w.Selected(); e.ID != entries[3].ID {
		t.Fatalf("chose %s", e.ID)
	}
	w.Key(drivekeys.RET)
	w.SetEntries(entries)
	if e, _ := w.Selected(); e.ID != entries[3].ID || !w.Expanded() {
		t.Fatalf("after a new entry the choice is %s, expanded %v; want %s still open", e.ID, w.Expanded(), entries[3].ID)
	}
	w.SetEntries(entries[:2])
	if e, _ := w.Selected(); e.ID != entries[1].ID || w.Expanded() {
		t.Fatalf("after the chosen entry left, the choice is %s, expanded %v", e.ID, w.Expanded())
	}
	w.SetEntries(nil)
	if _, ok := w.Selected(); ok {
		t.Fatal("an empty list still has a choice")
	}
	p, _ := w.Draw(Frame{Cols: 60, Rows: 20, UTF8: true})
	if !strings.Contains(strings.Join(winRowTexts(p.Lines), "\n"), "nothing is yours") {
		t.Fatalf("an emptied list says %q", winRowTexts(p.Lines))
	}
}

func TestHelpListsExactlyTheViewsKeysTheMarksAndTheTerminal(t *testing.T) {
	f := Frame{Cols: 120, Rows: 60, UTF8: true}
	for _, features := range [][]string{winFeatures, nil} {
		w := HelpWindow(winKeys, features)
		p, _ := w.Draw(f)
		body := winBody(t, f, p)
		section := func(head string) []string {
			for i, s := range body {
				if s == head {
					var out []string
					for _, r := range body[i+1:] {
						if r == "" {
							break
						}
						out = append(out, r)
					}
					return out
				}
			}
			t.Fatalf("no %q section in %q", head, body)
			return nil
		}
		var keys []Key
		for _, r := range section("keys") {
			fs := strings.Fields(r)
			keys = append(keys, Key{fs[0], strings.Join(fs[1:], " ")})
		}
		if !reflect.DeepEqual(keys, winKeys) {
			t.Fatalf("the keys section is %q, want exactly %q", keys, winKeys)
		}
		var marks []string
		for m := Mark(0); m < markCount; m++ {
			marks = append(marks, f.Glyph(m)+" "+m.Word())
		}
		if got := section("marks"); !reflect.DeepEqual(winTrim(got), marks) {
			t.Fatalf("the marks section is %q, want %q", got, marks)
		}
		want := []string{"nothing switched on"}
		if len(features) > 0 {
			want = features
		}
		if got := section("terminal"); !reflect.DeepEqual(winTrim(got), want) {
			t.Fatalf("the terminal section is %q, want %q", got, want)
		}
		// The terminal's lines are dim, and nothing else in the body is.
		inTerminal := false
		for _, l := range p.Lines[1 : len(p.Lines)-1] {
			text := strings.TrimSpace(strings.Trim(l.text(), "│"))
			if text == "terminal" {
				inTerminal = true
			}
			for _, s := range l {
				if strings.TrimSpace(s.Text) == "" || s.Text == "│ " || s.Text == " │" {
					continue
				}
				if s.Style.has(dim) != inTerminal {
					t.Fatalf("%q: span %q dim %v", text, s.Text, s.Style.has(dim))
				}
			}
		}
	}
}

// winTrim is each string with its blanks trimmed.
func winTrim(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strings.TrimSpace(s)
	}
	return out
}

// winStopKeys are the keys that close a window and are then acted on: the
// stop chord, the interrupt as a key, suspend and repaint.
var winStopKeys = []string{drivekeys.StopChord, "C-c", "C-z", "C-l"}

// winAllKeys are every key name: the named ones and the printable ASCII.
func winAllKeys() []string {
	keys := drivekeys.All()
	for c := ' ' + 1; c < 0x7f; c++ {
		keys = append(keys, string(c))
	}
	return keys
}

func TestHelpClosesOnItsKeysAndHandsTheStopKeysBack(t *testing.T) {
	closes := map[string]bool{"?": true, drivekeys.ESC: true, "q": true, "C-g": true, drivekeys.RET: true}
	stops := map[string]bool{}
	for _, k := range winStopKeys {
		stops[k] = true
	}
	for _, k := range winAllKeys() {
		got := HelpWindow(winKeys, nil).Key(k)
		want := WindowResult{}
		switch {
		case closes[k]:
			want = WindowResult{Act: WindowClose}
		case stops[k]:
			want = WindowResult{Act: WindowDismissThen, Then: k}
		}
		if got != want {
			t.Errorf("help: %q gave %+v, want %+v", k, got, want)
		}
	}
}

// winSnapshot is everything of m a key could change, deep enough to compare.
func winSnapshot(m *Model) *Model { return cloneForBars(m) }

func TestYoursKeysActOnNothingButTheWindow(t *testing.T) {
	m := winEnd(t)
	before := winSnapshot(m)
	entries := YoursEntries(m)
	if len(entries) != 4 {
		t.Fatalf("the fixture's end has %d yours entries, want 4", len(entries))
	}
	stops := map[string]bool{}
	for _, k := range winStopKeys {
		stops[k] = true
	}
	for _, expanded := range []bool{false, true} {
		for _, k := range winAllKeys() {
			w := YoursWindow(YoursEntries(m))
			w.Key("down")
			if expanded {
				w.Key(drivekeys.RET)
			}
			got := w.Key(k)
			want, open := WindowResult{}, expanded
			switch {
			case stops[k]:
				want = WindowResult{Act: WindowDismissThen, Then: k}
			case k == "y" || k == "q" || k == "C-g":
				want = WindowResult{Act: WindowClose}
			case k == drivekeys.ESC && !expanded:
				want = WindowResult{Act: WindowClose}
			case k == drivekeys.ESC:
				open = false
			case k == drivekeys.RET:
				open = true
			case k == "w":
				want = WindowResult{Act: WindowCopy, Copy: entries[1].Command}
			}
			if got != want || (got.Act == WindowStay && w.Expanded() != open) {
				t.Errorf("yours (expanded %v): %q gave %+v expanded %v, want %+v expanded %v",
					expanded, k, got, w.Expanded(), want, open)
			}
			switch got.Act {
			case WindowStay, WindowClose, WindowCopy, WindowDismissThen:
			default:
				t.Errorf("%q gave an act outside the window's: %v", k, got.Act)
			}
		}
	}
	if !reflect.DeepEqual(m, before) {
		t.Fatal("a key of the yours window changed the model")
	}
}

func TestYoursListsEveryEntryAndOpensOneWhole(t *testing.T) {
	m := winEnd(t)
	f := Frame{Cols: 200, Rows: 60, UTF8: true}
	w := YoursWindow(YoursEntries(m))
	p, _ := w.Draw(f)
	list := strings.Join(winBody(t, f, p), "\n")
	for _, r := range m.Yours() {
		for _, s := range []string{r.Issue, r.Title, r.Ask, r.Command} {
			if !strings.Contains(list, s) {
				t.Errorf("the list lacks %q of %s:\n%s", s, r.Issue, list)
			}
		}
	}
	for i, r := range m.Yours() {
		w := YoursWindow(YoursEntries(m))
		for range i {
			w.Key("down")
		}
		w.Key(drivekeys.RET)
		p, _ := w.Draw(f)
		whole := strings.Join(strings.Fields(strings.Join(winBody(t, f, p), " ")), " ")
		for _, s := range []string{r.Issue, r.Title, r.Ask, r.Cause, r.Sentence, r.Command} {
			if !strings.Contains(whole, s) {
				t.Errorf("entry %s opened lacks %q:\n%s", r.Issue, s, whole)
			}
		}
		if r := w.Key(drivekeys.ESC); r != (WindowResult{}) || w.Expanded() {
			t.Fatalf("ESC in an entry gave %+v, expanded %v", r, w.Expanded())
		}
		if got := strings.Join(winBody(t, f, mustDraw(t, w, f)), "\n"); got != list {
			t.Fatalf("ESC returned to\n%s\nwant the list\n%s", got, list)
		}
	}
	// A question the lane asked is shown with the entry.
	e := YoursEntries(m)[2]
	e.Question = "Which folder holds the retry file?"
	w = YoursWindow([]YoursEntry{e})
	w.Key(drivekeys.RET)
	if got := strings.Join(winBody(t, f, mustDraw(t, w, f)), "\n"); !strings.Contains(got, "question") || !strings.Contains(got, e.Question) {
		t.Fatalf("the entry does not show its question:\n%s", got)
	}
	// A sentence wider than the window is laid into lines and read whole.
	e.Sentence = strings.Repeat("the lane said a long thing ", 12)
	w = YoursWindow([]YoursEntry{e})
	w.Key(drivekeys.RET)
	small := Frame{Cols: 50, Rows: 60, UTF8: true}
	got := strings.Join(strings.Fields(strings.Join(winBody(t, small, mustDraw(t, w, small)), " ")), " ")
	if !strings.Contains(got, strings.TrimSpace(e.Sentence)) {
		t.Fatalf("the long sentence is not whole:\n%s", got)
	}
}

func mustDraw(t *testing.T, w *Window, f Frame) WindowPanel {
	t.Helper()
	p, ok := w.Draw(f)
	if !ok {
		t.Fatal("no panel")
	}
	return p
}

func TestYoursSaysSoWhenNothingIsThePersons(t *testing.T) {
	w := YoursWindow(YoursEntries(&Model{}))
	f := Frame{Cols: 80, Rows: 24, UTF8: true}
	if got := winBody(t, f, mustDraw(t, w, f)); !reflect.DeepEqual(got, []string{"nothing is yours"}) {
		t.Fatalf("an empty yours window says %q", got)
	}
	if r := w.Key(drivekeys.RET); r != (WindowResult{}) || w.Expanded() {
		t.Fatalf("RET with nothing listed gave %+v, expanded %v", r, w.Expanded())
	}
	if r := w.Key("w"); r != (WindowResult{}) {
		t.Fatalf("w with nothing listed gave %+v", r)
	}
	if got := w.PlainText(Frame{}); !reflect.DeepEqual(got, []string{"yours:", "nothing is yours"}) {
		t.Fatalf("the plain form is %q", got)
	}
}

func TestYoursCopiesTheCommandAndNothingElse(t *testing.T) {
	entries := YoursEntries(winEnd(t))
	w := YoursWindow(entries)
	w.Key("down")
	if r := w.Key("w"); r != (WindowResult{Act: WindowCopy, Copy: entries[1].Command}) {
		t.Fatalf("w in the list gave %+v", r)
	}
	w.Key(drivekeys.RET)
	if r := w.Key("w"); r != (WindowResult{Act: WindowCopy, Copy: entries[1].Command}) {
		t.Fatalf("w in the entry gave %+v", r)
	}
	e := entries[0]
	e.Command = ""
	if r := YoursWindow([]YoursEntry{e}).Key("w"); r != (WindowResult{}) {
		t.Fatalf("w on an entry with no command gave %+v", r)
	}
}

// winHostile is text an issue or an agent wrote that tries to clear the
// screen and turn the line around.
const winHostile = "\x1b[2J\x1b[H\u202e"

// winSGR is a style sequence Paint writes, the only escape a painted line may
// hold.
var winSGR = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestWindowsMaskEveryTextTheDriveDidNotWrite(t *testing.T) {
	at := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{
		At: at, Kind: KindHandedBack, Issue: "iss-2611201130458812",
		Title:    "Rename " + winHostile + " the setting",
		Cause:    "the reason " + winHostile + " given",
		Ask:      "decide " + winHostile + " the name",
		Command:  "abcd iss-2611201130458812" + winHostile,
		Sentence: "handed back " + winHostile + " for a decision",
		Acts:     true,
	})
	entries := YoursEntries(m)
	if len(entries) != 1 {
		t.Fatalf("%d entries", len(entries))
	}
	e := entries[0]
	e.Question = "where " + winHostile + " is it"
	raw := e
	clean := func(what, s string) {
		t.Helper()
		if strings.ContainsAny(winSGR.ReplaceAllString(s, ""), "\x1b\u202e") {
			t.Fatalf("%s holds a control code or an override: %q", what, s)
		}
	}
	for _, s := range []string{e.ID, e.Title, e.Ask, e.Command, e.Reason, e.Sentence} {
		clean("an entry YoursEntries made", s)
	}
	// An entry handed over raw is masked as the window takes it.
	raw.Title = "raw " + winHostile
	for _, f := range []Frame{{Cols: 120, Rows: 40, UTF8: true}, {Cols: 40, Rows: 12, UTF8: true}, {Cols: 80, Rows: 24}} {
		for _, open := range []bool{false, true} {
			w := YoursWindow([]YoursEntry{raw})
			if open {
				w.Key(drivekeys.RET)
			}
			p := mustDraw(t, w, f)
			for i, l := range p.Lines {
				clean(fmt.Sprintf("line %d at %dx%d", i, f.Cols, f.Rows), f.Paint(l))
				if f.Width(l) != p.Width {
					t.Fatalf("line %d is %d columns, want %d: masked after it was measured", i, f.Width(l), p.Width)
				}
			}
			if open && f.Cols == 120 {
				text := strings.Join(winRowTexts(p.Lines), "\n")
				for _, want := range []string{"raw ?[2J?[H?", "decide ?[2J?[H? the name", "where ?[2J?[H? is it", "handed back ?[2J?[H? for a decision"} {
					if !strings.Contains(text, want) {
						t.Fatalf("the entry lacks the masked %q:\n%s", want, text)
					}
				}
			}
			if r := w.Key("w"); r.Act != WindowCopy {
				t.Fatalf("w gave %+v", r)
			} else {
				clean("the copy", r.Copy)
			}
		}
		for _, s := range YoursWindow([]YoursEntry{raw}).PlainText(Frame{}) {
			clean("a plain line", s)
		}
	}
	// The help window's table and features are masked too.
	h := HelpWindow([]Key{{"q" + winHostile, "stop " + winHostile}}, []string{"focus " + winHostile})
	for _, l := range h.Screen(Frame{Cols: 80, Rows: 30, UTF8: true}) {
		clean("a help line", Frame{Cols: 80, UTF8: true}.Paint(l))
	}
	for _, s := range h.PlainText(Frame{}) {
		clean("a plain help line", s)
	}
}

func TestPlainWindowIsItsContentWrittenOnceAsText(t *testing.T) {
	m := winEnd(t)
	for _, f := range []Frame{{}, {Cols: 80, Rows: 24, UTF8: true, Look: LookPlain}} {
		for _, c := range winCases() {
			w := c.make(t)
			if _, ok := w.Draw(f); ok {
				t.Fatalf("%s: plain drew a panel", c.name)
			}
			if s := w.Screen(f); s != nil {
				t.Fatalf("%s: plain drew a screen", c.name)
			}
			lines := w.PlainText(f)
			if lines[0] != w.Name()+":" {
				t.Fatalf("%s: the plain form opens %q", c.name, lines[0])
			}
			for _, s := range lines {
				if strings.ContainsAny(s, "\x1b\n") {
					t.Fatalf("%s: a plain line holds an escape or a break: %q", c.name, s)
				}
				for _, r := range s {
					if r >= 0x80 && !f.UTF8 {
						t.Fatalf("%s: a plain line in an ASCII locale holds %q", c.name, r)
					}
				}
			}
		}
		help := strings.Join(HelpWindow(winKeys, winFeatures).PlainText(f), "\n")
		for _, k := range winKeys {
			if !regexp.MustCompile(`(?m)^  ` + regexp.QuoteMeta(k.Key) + ` +` + regexp.QuoteMeta(k.Does) + `$`).MatchString(help) {
				t.Fatalf("the plain help lacks %q:\n%s", k, help)
			}
		}
		for _, s := range winFeatures {
			if !strings.Contains(help, s) {
				t.Fatalf("the plain help lacks %q", s)
			}
		}
		yours := strings.Join(YoursWindow(YoursEntries(m)).PlainText(f), "\n")
		for _, r := range m.Yours() {
			for _, s := range []string{r.Issue, r.Title, r.Ask, r.Cause, r.Sentence, r.Command} {
				if !strings.Contains(yours, s) {
					t.Fatalf("the plain yours lacks %q whole:\n%s", s, yours)
				}
			}
		}
	}
}
