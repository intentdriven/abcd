package drivescreen

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// An outcome's two lines at a terminal (spc-2611251805244246 step 6; criteria
// 2 and 4e): the mark and the title, then, beneath the title's first letter,
// what became of the issue, each cut at the right.

// outcomeRun is a run of the title given that reached the outcome o after a
// lane open for 31 minutes, with two rounds of implement and one of validate.
func outcomeRun(title string, o Outcome) *Run {
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	return &Run{Issue: "iss-2611280000001234", Title: title, Outcome: o, Opened: at, First: at, Ended: at.Add(31 * time.Minute),
		PR: 1701, Ask: "decide which name the setting keeps", Cause: "another drive holds the lane",
		Stages: []*Stage{
			{Name: "implement", Rounds: []*Round{{N: 1, State: RoundFailed}, {N: 2, State: RoundPassed}}},
			{Name: "validate", Rounds: []*Round{{N: 1, State: RoundPassed}}},
		}}
}

// twoLines is ls, failing the test where an outcome is not two lines.
func twoLines(t *testing.T, ls []Line) []Line {
	t.Helper()
	if len(ls) != 2 {
		t.Fatalf("the outcome is %d lines, want 2: %q", len(ls), lineTexts(ls))
	}
	return ls
}

func TestOutcomeLinesOfEachKind(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true}
	title := "The renderer panics on an empty list"
	for _, c := range []struct {
		o          Outcome
		one, two   string
		dimmedTwo  bool
		retriesOff bool
	}{
		{OutcomeLanded, "↻ " + title, "  PR #1701: landed in 31m, 1 retry", true, false},
		{OutcomeMerged, "↻ " + title, "  PR #1701: landed in 31m, 1 retry", true, false},
		{OutcomeLanded, "✓ " + title, "  PR #1701: landed in 31m", true, true},
		{OutcomeHandedBack, "! " + title, "  handed back: decide which name the setting keeps", false, false},
		{OutcomeHeld, "! " + title, "  held: decide which name the setting keeps", false, false},
		{OutcomeSetAside, "⋯ " + title, "  set aside: another drive holds the lane", true, false},
		{OutcomePassedOver, "◦ " + title, "  passed over: another drive holds the lane", true, false},
	} {
		r := outcomeRun(title, c.o)
		if c.retriesOff {
			r.Stages = r.Stages[1:]
		}
		ls := f.Outcome(r)
		if len(ls) != 2 || ls[0].text() != c.one || ls[1].text() != c.two {
			t.Errorf("%v: %q, want %q and %q", c.o, lineTexts(ls), c.one, c.two)
			continue
		}
		for _, s := range ls[1] {
			if strings.TrimSpace(s.Text) != "" && s.Style.has(dim) != c.dimmedTwo {
				t.Errorf("%v: the second line's %q is dim %v, want %v", c.o, s.Text, s.Style.has(dim), c.dimmedTwo)
			}
		}
	}
	// A hand-back with nothing asked says why, and an issue no event gave a
	// title is named by its whole id.
	r := outcomeRun("", OutcomeHandedBack)
	r.Ask = ""
	if got := lineTexts(twoLines(t, f.Outcome(r))); got[0] != "! iss-2611280000001234" || got[1] != "  handed back: another drive holds the lane" {
		t.Errorf("a hand-back with nothing asked: %q", got)
	}
}

// The second line starts beneath the title's first letter in every look.
func TestOutcomeSecondLineStartsBeneathTheTitle(t *testing.T) {
	for _, f := range []Frame{
		{Cols: 80, UTF8: true},
		{Cols: 80, UTF8: true, Look: LookHighContrast},
		{Cols: 80},
		{Cols: 80, UTF8: true, AmbiguousWide: true},
	} {
		for _, o := range []Outcome{OutcomeLanded, OutcomeHandedBack, OutcomeSetAside, OutcomePassedOver} {
			ls := lineTexts(twoLines(t, f.Outcome(outcomeRun("Title", o))))
			col := strings.Index(ls[0], "Title")
			if col < 0 {
				t.Fatalf("%+v %v: the first line %q holds no title", f, o, ls[0])
			}
			lead := ls[0][:col]
			if f.Columns(lead) != len(ls[1])-len(strings.TrimLeft(ls[1], " ")) {
				t.Errorf("%+v %v: %q over %q", f, o, ls[0], ls[1])
			}
		}
	}
}

// At its widest a landing's second line is the plain one's, and as the
// window narrows it gives up its retry count, then its time, before it is
// cut. High contrast writes the mark's word, so the indent is wide enough for
// the cut to be reached above the narrowest window.
func TestOutcomeShedsTheRetriesThenTheTimeWhenNarrow(t *testing.T) {
	r := outcomeRun("T", OutcomeLanded)
	if got := strings.TrimLeft(twoLines(t, (Frame{Cols: 200, UTF8: true}).Outcome(r))[1].text(), " "); got != outcomeWhat(r) {
		t.Errorf("at its widest the line is %q, the plain line's is %q", got, outcomeWhat(r))
	}
	seen := map[string]int{}
	for cols := 200; cols >= MinWidth; cols-- {
		f := Frame{Cols: cols, UTF8: true, Look: LookHighContrast}
		two := twoLines(t, f.Outcome(r))[1].text()
		if !strings.HasPrefix(two, "          ") {
			t.Errorf("at %d columns the line %q does not start beneath the title", cols, two)
		}
		switch strings.TrimLeft(two, " ") {
		case "PR #1701: landed in 31m, 1 retry":
			seen["retries"] = cols
		case "PR #1701: landed in 31m":
			seen["time"] = cols
		case "PR #1701: landed":
			seen["landed"] = cols
		default:
			if !strings.HasSuffix(two, "…") {
				t.Errorf("at %d columns the line is %q", cols, two)
			}
			seen["cut"] = cols
		}
	}
	if !(seen["retries"] > seen["time"] && seen["time"] > seen["landed"] && seen["landed"] > seen["cut"] && seen["cut"] > 0) {
		t.Errorf("the narrowest width of each form: %v; want the retries shed, then the time, then a cut", seen)
	}
}

// Every outcome of hostile text, or of a title of wide runes, at every width
// draws with no control byte and no line over the window.
func TestOutcomeDrawsHostileTextWithNoControlByte(t *testing.T) {
	for _, h := range hostileTitles {
		for _, o := range []Outcome{OutcomeLanded, OutcomeMerged, OutcomeHandedBack, OutcomeHeld, OutcomeSetAside, OutcomePassedOver} {
			r := outcomeRun(h, o)
			r.Issue, r.Ask, r.Cause = h, h, h
			for cols := MinWidth; cols <= 200; cols++ {
				for _, f := range cardFrames(cols) {
					ls := f.Outcome(r)
					if len(ls) != 2 {
						t.Fatalf("%q %v at %d columns: %d lines", h, o, cols, len(ls))
					}
					checkLines(t, fmt.Sprintf("%q %v", h, o), f, ls)
				}
			}
		}
	}
}

// In plain output the outcome is the plain lines, whole, and painted in the
// plain look it writes no escape byte.
func TestOutcomeInPlainOutputIsThePlainLines(t *testing.T) {
	r := outcomeRun(strings.Repeat("a long title ", 20), OutcomeLanded)
	for _, f := range []Frame{{}, {Cols: 80, UTF8: true, Look: LookPlain, Color: term.Ansi16}} {
		ls := f.Outcome(r)
		want := f.PlainOutcome(r)
		if len(ls) != 2 || ls[0].text() != want[0] || ls[1].text() != want[1] {
			t.Errorf("%+v: %q, want %q", f, lineTexts(ls), want)
		}
		if f.Look == LookPlain {
			for _, l := range ls {
				if p := f.Paint(l); strings.ContainsRune(p, 0x1b) {
					t.Errorf("the plain look painted %q", p)
				}
			}
		}
	}
}

// In high contrast no line of an outcome is dimmed.
func TestOutcomeInHighContrastIsNotDimmed(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true, Look: LookHighContrast, Color: term.Ansi16}
	for _, o := range []Outcome{OutcomeLanded, OutcomeSetAside, OutcomeHandedBack} {
		for _, l := range f.Outcome(outcomeRun("T", o)) {
			for _, p := range sgrParams(f.Paint(l)) {
				if p == 2 {
					t.Errorf("%v: high contrast painted a dim code", o)
				}
			}
		}
	}
}
