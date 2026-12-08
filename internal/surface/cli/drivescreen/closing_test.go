package drivescreen

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The closing summary (spc-2611251805244246 step 7; criterion 5d): the state
// and how long the drive ran, the counts, every issue as its outcome, then
// every issue that is the person's with its whole id, what is asked, wrapped
// at word breaks and never cut, and its command whole on a line of its own.

// closingFrames are the frames the summary is drawn in: 50, 80 and 120
// columns at a terminal, and plain output.
func closingFrames() map[string]Frame {
	return map[string]Frame{
		"50":    {Cols: 50, Rows: 24, UTF8: true, Color: term.Ansi16},
		"80":    {Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16},
		"120":   {Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16},
		"plain": {UTF8: true},
	}
}

func closingEnd(t testing.TB) *Model {
	t.Helper()
	_, _, m := replayToMoments(loadDriveFixture(t))
	return m
}

func closingTexts(lines []Line) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, l.text())
	}
	return out
}

func TestClosingListsEveryOutcomeAndEveryYoursEntryWhole(t *testing.T) {
	m := closingEnd(t)
	for name, f := range closingFrames() {
		lines := closingTexts(f.Closing(m))
		text := strings.Join(lines, "\n")
		if !strings.Contains(lines[0], "stopped after 3h59m") {
			t.Errorf("%s: the summary opens %q", name, lines[0])
		}
		if lines[1] != "  5 landed, 3 handed back, 1 held, 1 set aside" {
			t.Errorf("%s: the counts read %q", name, lines[1])
		}
		// Every issue's outcome: its mark and its name, then what became of
		// it starting beneath the name.
		pf := f
		if f.Plain() {
			pf = plainFrame(f)
		}
		for _, r := range m.Runs {
			lead := "  " + markText(pf, r.Mark()) + " "
			found := false
			for i, l := range lines[:len(lines)-1] {
				if strings.HasPrefix(l, lead) && strings.HasPrefix(pf.Mask(r.Name()), strings.TrimSuffix(strings.TrimPrefix(l, lead), pf.Ellipsis())) {
					next := lines[i+1]
					if indent := strings.Repeat(" ", pf.Columns(lead)); !strings.HasPrefix(next, indent) || len(next) == len(indent) || next[len(indent)] == ' ' {
						t.Errorf("%s: the outcome of %s does not start beneath its name: %q", name, r.Issue, next)
					}
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: no outcome names %s", name, r.Issue)
			}
		}
		head := strings.Index(text, "yours, to decide or to fix:")
		if head < 0 {
			t.Fatalf("%s: no yours heading:\n%s", name, text)
		}
		yours := text[head:]
		for _, r := range m.Yours() {
			if !strings.Contains(yours, markText(pf, MarkYours)+" "+r.Issue+"\n") {
				t.Errorf("%s: %s is not listed whole with its mark", name, r.Issue)
			}
			if !strings.Contains(yours, "\n"+strings.Repeat(" ", 2+pf.Columns(markText(pf, MarkYours)+" "))+r.Command+"\n") &&
				!strings.HasSuffix(yours, " "+r.Command) {
				t.Errorf("%s: the command %q does not stand whole on a line of its own:\n%s", name, r.Command, yours)
			}
			// What is asked is all there, wrapped at word breaks.
			if !strings.Contains(squeeze(yours), r.Ask) {
				t.Errorf("%s: what is asked of %s is not whole: %q", name, r.Issue, r.Ask)
			}
		}
		if n := strings.Count(yours, "\n  "+markText(pf, MarkYours)+" iss-"); n != len(m.Yours()) {
			t.Errorf("%s: %d yours entries, want %d", name, n, len(m.Yours()))
		}
	}
}

// markText is m's mark as f draws it beside a state: its glyph, and its word
// where f is wordy.
func markText(f Frame, m Mark) string { return f.MarkSpans(m).text() }

// squeeze is s with each run of spaces and line breaks as one space.
func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

// At a terminal no line is wider than the row's room but a yours entry's
// whole id or its command, each of which stands whole on its own line; in
// plain output nothing is cut and nothing is styled.
func TestClosingFitsTheRoomAndCutsNoCommand(t *testing.T) {
	m := closingEnd(t)
	whole := map[string]bool{}
	for _, r := range m.Yours() {
		whole[r.Command] = true
		whole["! "+r.Issue] = true
	}
	for cols := MinWidth; cols <= 200; cols++ {
		f := Frame{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16}
		for _, l := range f.Closing(m) {
			if f.Width(l) <= f.Room() {
				continue
			}
			if !whole[strings.TrimSpace(l.text())] {
				t.Fatalf("at %d the line %q takes %d columns", cols, l.text(), f.Width(l))
			}
		}
	}
	f := Frame{UTF8: true, Color: term.Ansi16}
	var b strings.Builder
	for _, l := range f.Closing(m) {
		b.WriteString(f.Paint(l) + "\n")
	}
	if strings.ContainsRune(b.String(), 0x1b) {
		t.Error("the plain summary writes an escape byte")
	}
	if strings.Contains(b.String(), "…") {
		t.Error("the plain summary cuts a line")
	}
	if !strings.Contains(b.String(), "ok done ") {
		t.Error("the plain summary does not carry the ASCII marks and their words")
	}
}

// A word of what is asked wider than the row is broken across lines with
// nothing lost, and nothing it holds reaches the terminal as a control.
func TestClosingBreaksAWordWiderThanTheRowAndMasksEveryText(t *testing.T) {
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	word := strings.Repeat("x", 70)
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindHandedBack, Issue: "iss-1", Title: "t", Ask: "read " + word + " then", Command: "abcd iss-1"})
	f := Frame{Cols: 50, Rows: 24, UTF8: true}
	lines := closingTexts(f.Closing(m))
	var ask []string
	inYours := false
	for _, l := range lines {
		if w := f.Columns(l); w > f.Room() {
			t.Errorf("the line %q takes %d columns", l, w)
		}
		switch {
		case strings.HasPrefix(l, "yours, "):
			inYours = true
		case inYours && !strings.Contains(l, "!") && strings.TrimSpace(l) != "abcd iss-1":
			ask = append(ask, strings.TrimSpace(l))
		}
	}
	if got := strings.Join(ask, ""); !strings.Contains(got, word) {
		t.Errorf("the long word is not kept whole across its lines: %q", ask)
	}

	for _, h := range hostileTitles {
		m := &Model{}
		m.Apply(Event{At: at, Kind: KindHandedBack, Issue: "iss-1", Title: h, Ask: h, Command: h, Cause: h})
		m.Apply(Event{At: at, Kind: KindSetAside, Issue: "iss-2", Title: h, Cause: h})
		m.Set(State{Word: h, Do: h, Since: at, Written: at})
		for name, f := range closingFrames() {
			for _, l := range f.Closing(m) {
				if r, ok := controlFree(l.text()); !ok {
					t.Errorf("%s with %q: a line holds %U", name, h, r)
				}
			}
		}
	}
}

// A drive that ends with nothing taken says so, and lists no yours heading.
func TestClosingOfADriveThatTookNothing(t *testing.T) {
	m := &Model{}
	at := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	m.Apply(Event{At: at, Kind: KindJudged, Eligible: 0})
	m.Set(State{Word: "stopped", Since: at.Add(time.Minute), Written: at.Add(time.Minute)})
	f := Frame{Cols: 80, Rows: 24, UTF8: true}
	got := closingTexts(f.Closing(m))
	want := []string{"✓ stopped after 1m", "  nothing taken"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the summary is %q, want %q", got, want)
	}
}

// The summary of the fixture at 50, 80 and 120 columns and in plain output,
// as text, read line by line before it is committed.
func TestClosingOfTheFixtureEqualsTheGolden(t *testing.T) {
	m := closingEnd(t)
	var b strings.Builder
	for _, name := range []string{"50", "80", "120", "plain"} {
		f := closingFrames()[name]
		b.WriteString("== " + name + "\n")
		for _, l := range f.Closing(m) {
			b.WriteString(l.text() + "|\n")
		}
	}
	compareGolden(t, "testdata/closing.txt", b.String())
}
