package drivescreen

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The lane card (spc-2611251805244246 step 6; criteria 2 and 4e): the lane in
// hand as five lines at most, none wider than the window less one, drawn from
// the model of the fixture testdata/drive-ten-runs.json.

// cardFrames are the frames the card is drawn in at every width: the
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

// cardLines is the card's lines without their drops.
func (f Frame) cardLines(m *Model, now time.Time, spin int) []Line {
	var out []Line
	for _, l := range f.Card(m, now, spin) {
		out = append(out, l.Line)
	}
	return out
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

func TestCardAtEveryMomentAndWidthIsFiveLinesAtMostAndFitsTheRoom(t *testing.T) {
	cards := 0
	fixtureAtMoments(t, func(name string, m *Model) {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range cardFrames(cols) {
				ls := f.cardLines(m, m.Last, cols)
				if len(ls) > 5 {
					t.Errorf("%s at %d columns: the card is %d lines", name, cols, len(ls))
				}
				if len(ls) > 0 {
					cards++
				}
				checkLines(t, name, f, ls)
			}
		}
	}, nil)
	if cards == 0 {
		t.Fatal("no moment of the fixture drew a card")
	}
}

// The card is drawn after every step of the fixture, not only at its moments,
// at the widths the goldens of step 10 pin.
func TestCardAfterEveryStepOfTheFixtureFits(t *testing.T) {
	m := &Model{}
	for i, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		}
		for _, cols := range []int{50, 80, 120} {
			for _, f := range cardFrames(cols) {
				ls := f.cardLines(m, m.Last, i)
				if len(ls) > 5 {
					t.Errorf("step %d at %d columns: the card is %d lines", i, cols, len(ls))
				}
				checkLines(t, fmt.Sprintf("step %d", i), f, ls)
			}
		}
	}
}

// drawFixture is the fixture as a terminal in f would leave it: each outcome's
// two lines as the event that gives it is applied, and the card at each named
// moment, as text.
func drawFixture(t testing.TB, f Frame) string {
	t.Helper()
	var b strings.Builder
	fixtureAtMoments(t, func(name string, m *Model) {
		fmt.Fprintf(&b, "-- card at %s\n", name)
		for _, l := range lineTexts(f.cardLines(m, m.Last, 0)) {
			b.WriteString(l + "\n")
		}
		b.WriteString("--\n")
	}, func(r *Run) {
		for _, l := range lineTexts(f.Outcome(r)) {
			b.WriteString(l + "\n")
		}
	})
	return b.String()
}

// The card and the outcomes of the fixture at 50, 80 and 120 columns, in high
// contrast at 80, and under the ASCII glyphs at 50, equal the golden, which
// was read line by line when it was written.
func TestCardAndOutcomesOfTheFixtureEqualTheGolden(t *testing.T) {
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
	const golden = "testdata/card-and-outcomes.txt"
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

// The latest failed round stays on the card while its lane is in hand, with
// the count of the rounds that failed before it, and the card keeps to five
// lines when a stage runs after it.
func TestCardKeepsTheLatestFailedRoundAndCountsTheEarlierOnes(t *testing.T) {
	m := modelAt(t, "second-review-failed")
	f := Frame{Cols: 120, UTF8: true}
	ls := lineTexts(f.cardLines(m, m.Last, 0))
	failed := ""
	for _, l := range ls {
		if strings.HasPrefix(l, "✗ ") {
			failed = l
		}
	}
	if !strings.HasPrefix(failed, "✗ validate round 2 failed, 1 failed before: ") || !strings.Contains(failed, "on a merge") {
		t.Fatalf("the failed line is %q in %q", failed, ls)
	}
	// The rework starts: the failed line stays, and so do the stages done,
	// the running stage and what follows, five lines in all.
	at := m.Last.Add(30 * time.Second)
	m.Apply(Event{At: at, Kind: KindStageStarted, Issue: fxG, Stage: "implement", Round: 3})
	m.Apply(Event{At: at.Add(time.Minute), Kind: KindActivity, Issue: fxG, Stage: "implement", Activity: "edited a file"})
	ls = lineTexts(f.cardLines(m, at.Add(2*time.Minute), 0))
	if len(ls) != 5 || ls[2] != failed || !strings.Contains(ls[3], "implement round 3 2m") || ls[4] != "then validate, land" {
		t.Errorf("with the rework running the card is %q", ls)
	}
	// A run with one failed round counts none before it.
	c := modelAt(t, "review-failed")
	for _, l := range lineTexts(f.cardLines(c, c.Last, 0)) {
		if strings.HasPrefix(l, "✗ ") && (strings.Contains(l, "before") || !strings.HasPrefix(l, "✗ validate round 1 failed: ")) {
			t.Errorf("one failed round reads %q", l)
		}
	}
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

// The running line shows the agent's last activity and its age, turns yellow
// and says quiet after four minutes without one, and leaves the part out
// where there is none.
func TestCardRunningLineShowsTheActivityAndSaysQuietAfterFourMinutes(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	act := start.Add(time.Minute)
	m := cardRun(start, act)
	line := func(now time.Time) Line {
		card := f.cardLines(m, now, 3)
		return nth(t, card, -2)
	}
	l := line(act.Add(QuietAfter - time.Second))
	if got := l.text(); got != spinner[3]+" implement 4m · ran a command, 3m ago" {
		t.Errorf("before four quiet minutes the line is %q", got)
	}
	if sp, _ := spansOf(l, "ran a command"); sp.Style.hue != noHue {
		t.Error("the activity is coloured before four quiet minutes")
	}
	l = line(act.Add(QuietAfter))
	if got := l.text(); got != spinner[3]+" implement 5m · ran a command, 4m ago · quiet" {
		t.Errorf("after four quiet minutes the line is %q", got)
	}
	for _, s := range []string{"ran a command", "quiet"} {
		if sp, ok := spansOf(l, s); !ok || sp.Style.hue != yellow {
			t.Errorf("after four quiet minutes %q is not yellow: %+v", s, sp)
		}
	}
	// No activity, or only one from before the round began: the part is left
	// out.
	for _, m := range []*Model{cardRun(start, time.Time{}), cardRun(start, start.Add(-30*time.Second))} {
		card := f.cardLines(m, start.Add(10*time.Minute), 0)
		if got := nth(t, card, -2).text(); got != spinner[0]+" implement 10m" {
			t.Errorf("with no activity of the round the line is %q", got)
		}
	}
	// High contrast writes the running word beside its spinner, and where the
	// frame does not animate the running mark stands for the spinner.
	hc := Frame{Cols: 80, UTF8: true, Look: LookHighContrast}
	card := hc.cardLines(m, act.Add(time.Minute), 3)
	if got := nth(t, card, -2).text(); !strings.HasPrefix(got, spinner[3]+" running implement 2m · ") {
		t.Errorf("in high contrast the running line is %q", got)
	}
	ascii := Frame{Cols: 80}
	card = ascii.cardLines(m, act.Add(time.Minute), 3)
	if got := nth(t, card, -2).text(); !strings.HasPrefix(got, "> running implement 2m - ") {
		t.Errorf("under the ASCII glyphs the running line is %q", got)
	}
}

// A wait shows the waiting mark, its named end and its reason; one with no
// named end shows its reason.
func TestCardWaitShowsItsMarkItsEndAndItsReason(t *testing.T) {
	f := Frame{Cols: 120, UTF8: true}
	m := modelAt(t, "limit-wait")
	ls := lineTexts(f.cardLines(m, m.Last, 0))
	want := "⋯ implement · resumes about 09:41 · the provider's rate limit resets at a named time"
	if len(ls) < 2 || ls[len(ls)-2] != want || !strings.HasPrefix(ls[0], "⋯ ") {
		t.Errorf("in the limit's wait the card is %q, want a waiting header and %q", ls, want)
	}
	m = modelAt(t, "stalled")
	ls = lineTexts(f.cardLines(m, m.Last, 0))
	want = "⋯ implement · the provider is not answering"
	if len(ls) < 2 || ls[len(ls)-2] != want {
		t.Errorf("in a wait with no named end the card is %q, want %q", ls, want)
	}
	// The end stays when the reason is cut.
	narrow := Frame{Cols: 50, UTF8: true}
	m = modelAt(t, "limit-wait")
	ls = lineTexts(narrow.cardLines(m, m.Last, 0))
	if l := nthText(t, ls, -2); !strings.Contains(l, "resumes about 09:41") || !strings.HasSuffix(l, "…") {
		t.Errorf("at 50 columns the wait reads %q", l)
	}
}

// The title is cut before the lane is dropped: at every width where the lane
// is gone, the title is already as short as a cut leaves it.
func TestCardCutsTheTitleBeforeItDropsTheLane(t *testing.T) {
	m := &Model{}
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	title := "The guard trusts a symlinked home and every write that follows it"
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-2611280000001234", Run: "run-1", Lane: "lane-12", Title: title})
	lastWithLane, firstCut := 0, 0
	for cols := 200; cols >= MinWidth; cols-- {
		f := Frame{Cols: cols, UTF8: true}
		h := nth(t, f.cardLines(m, at.Add(5*time.Minute), 0), 0).text()
		hasLane := strings.Contains(h, "lane-12")
		cut := !strings.Contains(h, title)
		if cut && firstCut == 0 {
			firstCut = cols
		}
		if hasLane {
			lastWithLane = cols
			if !strings.HasSuffix(h, " · lane-12 · 5m") {
				t.Errorf("at %d columns the header %q does not end with the lane and its time", cols, h)
			}
		}
		if !strings.HasPrefix(h, "▸ 1234 ") {
			t.Errorf("at %d columns the header %q does not lead with the mark and the short id", cols, h)
		}
	}
	if firstCut == 0 || lastWithLane == 0 || firstCut <= lastWithLane {
		t.Errorf("the title is first cut at %d columns and the lane last shown at %d: the title is not cut first", firstCut, lastWithLane)
	}
}

// A bundle's lane names its lead and says how many more issues it carries.
func TestCardNamesTheLeadOfABundleAndHowManyMore(t *testing.T) {
	m := &Model{}
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	for i, iss := range []string{"iss-2611280000001111", "iss-2611280000002222", "iss-2611280000003333"} {
		m.Apply(Event{At: at.Add(time.Duration(i) * time.Second), Kind: KindOpened, Issue: iss, Run: "run-1", Lane: "lane-1", Title: "Title " + iss[len(iss)-1:]})
	}
	h := nth(t, (Frame{Cols: 80, UTF8: true}).cardLines(m, at.Add(time.Minute), 0), 0).text()
	if h != "▸ 1111 Title 1 +2 more · lane-1 · 1m" {
		t.Errorf("the bundle's header is %q", h)
	}
}

// Between lanes, and in plain output, there is no card.
func TestCardIsEmptyBetweenLanesAndInPlainOutput(t *testing.T) {
	m := modelAt(t, "first-landed")
	if ls := (Frame{Cols: 80, UTF8: true}).cardLines(m, m.Last, 0); ls != nil {
		t.Errorf("between lanes the card is %q", lineTexts(ls))
	}
	m = modelAt(t, "first-lane-implementing")
	for _, f := range []Frame{{}, {Cols: 80, UTF8: true, Look: LookPlain}, {Cols: MinWidth - 1, UTF8: true}} {
		if ls := f.cardLines(m, m.Last, 0); ls != nil {
			t.Errorf("in %+v the card is %q", f, lineTexts(ls))
		}
	}
	if ls := (Frame{Cols: 80, UTF8: true}).cardLines(m, m.Last, 0); len(ls) == 0 {
		t.Error("a lane in hand drew no card")
	}
	if ls := (Frame{Cols: 80}).cardLines(nil, time.Time{}, 0); ls != nil {
		t.Error("no model drew a card")
	}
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

// A hostile title, reason, activity or wait, and a title of wide runes, draw
// with no control byte and no line over the window.
func TestCardDrawsHostileTextWithNoControlByte(t *testing.T) {
	for _, h := range hostileTitles {
		for _, wait := range []bool{false, true} {
			m := hostileModel(h, wait)
			for cols := MinWidth; cols <= 120; cols++ {
				for _, f := range cardFrames(cols) {
					ls := f.cardLines(m, m.Last.Add(5*time.Minute), 0)
					if len(ls) == 0 || len(ls) > 5 {
						t.Fatalf("%q at %d columns: the card is %d lines", h, cols, len(ls))
					}
					checkLines(t, fmt.Sprintf("%q", h), f, ls)
				}
			}
		}
	}
}

// Each card line carries its drop, so a window too short for the region sheds
// what follows, then the failed round, then the stages done, then the card
// whole, and keeps the key bar and the status bar.
func TestCardShedsInTheRegionInTheOrderTheSpecNames(t *testing.T) {
	m := modelAt(t, "second-review-failed")
	at := m.Last.Add(30 * time.Second)
	m.Apply(Event{At: at, Kind: KindStageStarted, Issue: fxG, Stage: "implement", Round: 3})
	full := Frame{Cols: 80, UTF8: true}
	card := full.Card(m, at.Add(time.Minute), 0)
	want := []Drop{DropWithCard, DropDone, DropFailed, DropWithCard, DropNext}
	if len(card) != len(want) {
		t.Fatalf("the card is %q, want five lines", lineTexts(full.cardLines(m, at.Add(time.Minute), 0)))
	}
	for i, l := range card {
		if l.Drop != want[i] {
			t.Errorf("line %d %q drops at %d, want %d", i+1, l.Line.text(), l.Drop, want[i])
		}
	}
	keys, status := Line{{"C-c stop", Style{}}}, Line{{"status", Reverse}}
	header, done, failed, stage, then := card[0].Line.text(), card[1].Line.text(), card[2].Line.text(), card[3].Line.text(), card[4].Line.text()
	for _, c := range []struct {
		rows int
		want []string
	}{
		{8, []string{header, done, failed, stage, then, "C-c stop", "status"}},
		{7, []string{header, done, failed, stage, "C-c stop", "status"}},
		{6, []string{header, done, stage, "C-c stop", "status"}},
		{5, []string{header, stage, "C-c stop", "status"}},
		{4, []string{"C-c stop", "status"}},
		{2, []string{"status"}},
	} {
		f := full
		f.Rows = c.rows
		var got []string
		for _, l := range f.Region(Region{Card: card, Keys: keys, Status: status}) {
			got = append(got, l.text())
		}
		if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
			t.Errorf("in %d rows the region is %q, want %q", c.rows, got, c.want)
		}
	}
}
