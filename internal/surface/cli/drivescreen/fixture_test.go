package drivescreen

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The fixture testdata/drive-ten-runs.json replayed through the model, and
// the outcome lines it gives (spc-2611251805244246 criteria 2 and 4e), with
// the helpers the other tests draw it with.

// cardFrames are the frames a line is drawn in at every width: the
// standard look under Unicode, high contrast, colour off, the ASCII glyphs of
// a locale that is not UTF-8, and a terminal that draws ambiguous runes wide.
func cardFrames(cols int) []Frame {
	return []Frame{
		{Cols: cols, UTF8: true, Color: term.Ansi16},
		{Cols: cols, UTF8: true, Look: LookHighContrast, Color: term.Ansi16},
		{Cols: cols, UTF8: true, Color: term.Mono},
		{Cols: cols, Color: term.Ansi16},
		{Cols: cols, UTF8: true, AmbiguousWide: true, Color: term.Ansi16},
	}
}

// fixtureAtMoments replays the fixture and calls at with the model at each
// named moment, and outcome with each run the moment an event gives it its
// outcome; it fails where the moments are not fixtureMoments' own.
func fixtureAtMoments(t testing.TB, at func(name string, m *Model), outcome func(r *Run)) {
	t.Helper()
	m := &Model{}
	var names []string
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			if ch := m.Apply(*s.Event); ch.Outcome && ch.Run != nil && outcome != nil {
				outcome(ch.Run)
			}
		case s.State != nil:
			m.Set(*s.State)
		default:
			names = append(names, s.Moment)
			if at != nil {
				at(s.Moment, m)
			}
		}
	}
	if len(names) != len(fixtureMoments) {
		t.Fatalf("the fixture names %d moments, the model's table %d", len(names), len(fixtureMoments))
	}
	for i, n := range names {
		if n != fixtureMoments[i].name {
			t.Fatalf("moment %d is %q, the model's table says %q", i, n, fixtureMoments[i].name)
		}
	}
}

// lineTexts is ls as the text each line draws.
func lineTexts(ls []Line) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.text()
	}
	return out
}

// checkLines fails where a line of ls is wider than f's room, a span holds a
// rune a terminal would act on or hide, or the painted line carries an escape
// that is not the painter's own.
func checkLines(t *testing.T, what string, f Frame, ls []Line) {
	t.Helper()
	for i, l := range ls {
		if w := f.Width(l); w > f.Room() {
			t.Errorf("%s at %d columns: line %d is %d columns wide: %q", what, f.Cols, i+1, w, l.text())
		}
		for _, s := range l {
			if r, ok := controlFree(s.Text); !ok {
				t.Errorf("%s at %d columns: line %d draws %U", what, f.Cols, i+1, r)
			}
		}
		p := f.Paint(l)
		if n, sgr := strings.Count(p, "\x1b"), len(sgrRE.FindAllString(p, -1)); n != sgr {
			t.Errorf("%s at %d columns: line %d writes %d escapes, %d of them the painter's", what, f.Cols, i+1, n, sgr)
		}
		if r, ok := controlFree(stripSGR(p)); !ok {
			t.Errorf("%s at %d columns: painted line %d holds %U", what, f.Cols, i+1, r)
		}
	}
}

// drawFixture is the fixture's outcomes as a terminal in f would leave them:
// each outcome's two lines as the event that gives it is applied, as text.
func drawFixture(t testing.TB, f Frame) string {
	t.Helper()
	var b strings.Builder
	fixtureAtMoments(t, nil, func(r *Run) {
		for _, l := range lineTexts(f.Outcome(r)) {
			b.WriteString(l + "\n")
		}
	})
	return b.String()
}

// The outcomes of the fixture at 50, 80 and 120 columns, in high contrast at
// 80, and under the ASCII glyphs at 50, equal the golden, which was read line
// by line when it was written.
func TestOutcomesOfTheFixtureEqualTheGolden(t *testing.T) {
	var b strings.Builder
	for _, c := range []struct {
		name string
		f    Frame
	}{
		{"50 columns", Frame{Cols: 50, UTF8: true}},
		{"80 columns", Frame{Cols: 80, UTF8: true}},
		{"120 columns", Frame{Cols: 120, UTF8: true}},
		{"80 columns, high contrast", Frame{Cols: 80, UTF8: true, Look: LookHighContrast}},
		{"50 columns, ASCII", Frame{Cols: 50}},
	} {
		fmt.Fprintf(&b, "=== %s\n%s", c.name, drawFixture(t, c.f))
	}
	got := b.String()
	const golden = "testdata/outcomes.txt"
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to write it)", err)
	}
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < max(len(gl), len(wl)); i++ {
			g, w := "", ""
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Fatalf("line %d is\n%q\nwant\n%q", i+1, g, w)
			}
		}
	}
}

// modelAt is the fixture's model at the moment named.
func modelAt(t *testing.T, moment string) *Model {
	t.Helper()
	var got *Model
	m := &Model{}
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		case s.Moment == moment:
			got = m
		}
		if got != nil {
			break
		}
	}
	if got == nil {
		t.Fatalf("the fixture names no moment %q", moment)
	}
	return got
}

// cardRun is a model with one lane in hand whose implement round has run since
// start, its last activity at act (none where zero).
func cardRun(start, act time.Time) *Model {
	m := &Model{}
	m.Apply(Event{At: start.Add(-time.Minute), Kind: KindOpened, Issue: "iss-2611280000001234", Run: "run-1", Lane: "lane-1", Title: "A title"})
	m.Apply(Event{At: start, Kind: KindStageStarted, Issue: "iss-2611280000001234", Stage: "implement", Round: 1})
	if !act.IsZero() {
		m.Apply(Event{At: act, Kind: KindActivity, Issue: "iss-2611280000001234", Stage: "implement", Activity: "ran a command"})
	}
	return m
}

// nth is line i of a card, counted from its end where i is negative; it
// fails the test where the card has no such line.
func nth(t *testing.T, card []Line, i int) Line {
	t.Helper()
	if i < 0 {
		i += len(card)
	}
	if i < 0 || i >= len(card) {
		t.Fatalf("the card %q has no line %d", lineTexts(card), i)
	}
	return card[i]
}

// nthText is nth for a card's texts.
func nthText(t *testing.T, ls []string, i int) string {
	t.Helper()
	if i < 0 {
		i += len(ls)
	}
	if i < 0 || i >= len(ls) {
		t.Fatalf("the card %q has no line %d", ls, i)
	}
	return ls[i]
}

// spansOf is the span of l whose text holds s.
func spansOf(l Line, s string) (Span, bool) {
	for _, sp := range l {
		if strings.Contains(sp.Text, s) {
			return sp, true
		}
	}
	return Span{}, false
}

// hostileModel is a lane in hand every text of which is h: its issue, title,
// lane, stage, failed round's reason, activity and wait.
func hostileModel(h string, wait bool) *Model {
	m := &Model{}
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	ev := func(e Event) {
		e.Issue, e.Lane = h, h
		m.Apply(e)
	}
	ev(Event{At: at, Kind: KindOpened, Run: "run-1", Title: h})
	ev(Event{At: at, Kind: KindStageStarted, Stage: "worktree", Round: 1})
	ev(Event{At: at.Add(time.Second), Kind: KindStageDone, Stage: "worktree", Round: 1})
	ev(Event{At: at.Add(time.Second), Kind: KindStageStarted, Stage: h, Round: 1})
	ev(Event{At: at.Add(time.Minute), Kind: KindRoundFailed, Stage: h, Round: 1, Cause: h})
	ev(Event{At: at.Add(time.Minute), Kind: KindStageStarted, Stage: h, Round: 2})
	ev(Event{At: at.Add(2 * time.Minute), Kind: KindActivity, Stage: h, Activity: h})
	if wait {
		ev(Event{At: at.Add(3 * time.Minute), Kind: KindWait, Stage: h, Cause: h, Until: at.Add(time.Hour)})
	}
	return m
}
