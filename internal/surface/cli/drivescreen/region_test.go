package drivescreen

import (
	"testing"
	"time"
)

// When the live region is drawn again on its own (region.go).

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
