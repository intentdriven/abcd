package drivescreen

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The live region (spc-2611251805244246 step 7): the card, the key bar and
// the status bar, as lines for the live writer. It takes lines and knows
// nothing of the card, so each card line comes with how soon it goes when the
// window is short: what follows first, then the failed round, then the stages
// done, then the card whole, then the key bar; the status bar stays.

// regionCard is a card of five lines in the order the card draws them, each
// line's text naming its part.
func regionCard() []RegionLine {
	return []RegionLine{
		{Line{{"header", Style{}}}, DropWithCard},
		{Line{{"done", Style{}}}, DropDone},
		{Line{{"failed", Red}}, DropFailed},
		{Line{{"running", Style{}}}, DropWithCard},
		{Line{{"next", Dim}}, DropNext},
	}
}

func regionTexts(f Frame, lines []Line) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, strings.TrimRight(f.FitLine(l, f.Room()).text(), " "))
	}
	return out
}

func TestRegionIsNeverTallerThanTheWindowLessOneAndShedsInOrder(t *testing.T) {
	r := Region{
		Card:   regionCard(),
		Keys:   Line{{"keys", Reverse}},
		Status: Line{{"status", Reverse}},
	}
	all := []string{"header", "done", "failed", "running", "next", "keys", "status"}
	for rows := 1; rows <= 30; rows++ {
		f := Frame{Cols: 50, Rows: rows, UTF8: true, Color: term.Ansi16}
		got := regionTexts(f, f.Region(r))
		if len(got) > rows-1 {
			t.Fatalf("at %d rows the region is %d lines: %q", rows, len(got), got)
		}
		var want []string
		switch {
		case rows <= 1:
			// No row is left beside the cursor's.
		case rows == 2:
			want = []string{"status"}
		case rows <= 4:
			// The card's header and running line need two rows: the card
			// goes whole before the key bar.
			want = []string{"keys", "status"}
		case rows == 5:
			want = []string{"header", "running", "keys", "status"}
		case rows == 6:
			want = []string{"header", "done", "running", "keys", "status"}
		case rows == 7:
			want = []string{"header", "done", "failed", "running", "keys", "status"}
		default:
			want = all
		}
		if !slices.Equal(got, want) {
			t.Errorf("at %d rows the region is %q, want %q", rows, got, want)
		}
	}
	// A window whose height is not known sheds nothing.
	f := Frame{Cols: 50, UTF8: true}
	if got := regionTexts(f, f.Region(r)); !slices.Equal(got, all) {
		t.Errorf("with no height the region is %q", got)
	}
}

func TestRegionWithNoKeyBarOrNoCard(t *testing.T) {
	f := Frame{Cols: 50, Rows: 24, UTF8: true}
	got := regionTexts(f, f.Region(Region{Status: Line{{"status", Reverse}}}))
	if !slices.Equal(got, []string{"status"}) {
		t.Errorf("between lanes with no keys the region is %q", got)
	}
	got = regionTexts(f, f.Region(Region{Card: regionCard()[:1], Status: Line{{"status", Reverse}}}))
	if !slices.Equal(got, []string{"header", "status"}) {
		t.Errorf("a card of one line with no keys is %q", got)
	}
}

// Every line of the region fits the row's room, and a plain frame has no
// region.
func TestRegionFitsEveryLineAndAPlainFrameHasNone(t *testing.T) {
	long := Line{{strings.Repeat("a long word ", 30), Style{}}}
	r := Region{Card: []RegionLine{{long, DropWithCard}}, Keys: long, Status: long}
	for cols := MinWidth; cols <= 200; cols++ {
		f := Frame{Cols: cols, Rows: 24, UTF8: true}
		for _, l := range f.Region(r) {
			if w := f.Width(l); w > f.Room() {
				t.Fatalf("at %d a region line takes %d columns", cols, w)
			}
		}
	}
	for _, f := range []Frame{{Rows: 24}, {Cols: 80, Rows: 24, UTF8: true, Look: LookPlain}} {
		if got := f.Region(r); got != nil {
			t.Errorf("%+v: a plain frame has a region of %d lines", f, len(got))
		}
	}
}

// The region the fixture's bars make at each moment: a status bar on the
// last line, and the key bar above it naming the interrupt.
func TestRegionOfTheFixtureEndsWithTheKeyBarAndTheStatusBar(t *testing.T) {
	names, models := barMoments(t)
	for i, m := range models {
		for _, cols := range []int{50, 80, 120} {
			f := Frame{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16}
			lines := f.Region(Region{Keys: f.KeyBar(DriveKeys()), Status: f.StatusBar(m, m.Last)})
			if len(lines) != 2 {
				t.Fatalf("%s at %d: %d lines", names[i], cols, len(lines))
			}
			if got := strings.TrimRight(lines[0].text(), " "); got != "C-c stop" {
				t.Errorf("%s at %d: the key bar is %q", names[i], cols, got)
			}
			if lines[1].text() != f.StatusBar(m, m.Last).text() {
				t.Errorf("%s at %d: the last line is not the status bar", names[i], cols)
			}
		}
	}
}

// The spinner turns through its ten frames at five a second, so the region is
// drawn again every 200 ms while a stage runs and the look animates, and once
// a minute otherwise.
func TestRegionRedrawsFiveTimesASecondWhileAStageRuns(t *testing.T) {
	start := time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)
	seen := map[string]bool{}
	for i := 0; i < 10; i++ {
		n := SpinnerFrame(start, start.Add(time.Duration(i)*200*time.Millisecond))
		seen[Frame{Cols: 80, UTF8: true}.Spinner(n)] = true
	}
	if len(seen) != 10 {
		t.Errorf("two seconds of the spinner show %d frames, want ten", len(seen))
	}
	if a, b := SpinnerFrame(start, start.Add(199*time.Millisecond)), SpinnerFrame(start, start); a != b {
		t.Errorf("the spinner turned within 200 ms: %d, %d", a, b)
	}
	if n := SpinnerFrame(start, start.Add(-time.Second)); n != 0 {
		t.Errorf("a time before the stage's start gives frame %d", n)
	}

	running := &Model{}
	running.Apply(Event{At: start, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	running.Apply(Event{At: start, Kind: KindStageStarted, Issue: "iss-1", Stage: "implement", Round: 1})
	anim := Frame{Cols: 80, Rows: 24, UTF8: true}
	if got := anim.RedrawEvery(running); got != 200*time.Millisecond {
		t.Errorf("while a stage runs the region is drawn every %v", got)
	}
	for _, f := range []Frame{{Cols: 80, Rows: 24}, {Cols: 80, Rows: 24, UTF8: true, AmbiguousWide: true}} {
		if got := f.RedrawEvery(running); got != time.Minute {
			t.Errorf("%+v: with no spinner the region is drawn every %v", f, got)
		}
	}
	waiting := &Model{}
	waiting.Apply(Event{At: start, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	waiting.Apply(Event{At: start, Kind: KindStageStarted, Issue: "iss-1", Stage: "implement", Round: 1})
	waiting.Apply(Event{At: start, Kind: KindWait, Issue: "iss-1", Stage: "implement", Wait: time.Hour})
	for name, m := range map[string]*Model{"a wait": waiting, "between lanes": {}} {
		if got := anim.RedrawEvery(m); got != time.Minute {
			t.Errorf("in %s the region is drawn every %v", name, got)
		}
	}
}

// TestNextRedrawEndsOnTheMinute: a region drawn once a minute is drawn again
// when the wall clock's minute turns, never up to a minute late; one whose
// spinner turns is drawn at the spinner's pace.
func TestNextRedrawEndsOnTheMinute(t *testing.T) {
	f := Frame{Cols: 80, Rows: 24, UTF8: true}
	m := &Model{}
	for _, c := range []struct {
		now  time.Time
		want time.Duration
	}{
		{time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC), time.Minute},
		{time.Date(2026, 12, 2, 9, 0, 1, 0, time.UTC), 59 * time.Second},
		{time.Date(2026, 12, 2, 9, 0, 59, 500e6, time.UTC), 500 * time.Millisecond},
	} {
		if got := f.NextRedraw(m, c.now); got != c.want {
			t.Errorf("at %s the next redraw is in %s, want %s", c.now.Format("15:04:05.000"), got, c.want)
		}
	}
	at := time.Date(2026, 12, 2, 9, 0, 1, 0, time.UTC)
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: at, Kind: KindStageStarted, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: "implement", Round: 1})
	if got := f.NextRedraw(m, at); got != SpinnerEvery {
		t.Errorf("a turning spinner's next redraw is in %s", got)
	}
}
