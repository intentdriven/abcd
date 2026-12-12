package drivescreen

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The stop question (spc-2611251808081374 step 4, "The interrupt, and the one
// way a stop is applied"): `q`, the stop chord or an interrupt opens it, it
// takes over the key bar's row, and the row over it spells out what each
// answer means for the issue in hand: `a` after this issue, `n` now, `k` keep
// going. A stop's key that was not taken asks for itself again in one line,
// and a read of several keys says they were ignored. The plain look prints
// the question, asks for a second press, and says what plain cannot do.

// stopModels are a drive with a lane in hand, one between lanes, and one
// with a stop after the lane already set, each named.
func stopModels() (names []string, models []*Model) {
	between := stopModel(false)
	between.Apply(Event{At: between.Last, Kind: KindLanded, Issue: "iss-2612050900001234", PR: 7})
	return []string{"in hand", "between lanes", "stop set"},
		[]*Model{stopModel(false), between, stopModel(true)}
}

// The stop question asks to stop all lanes, in bold amber with a grey note,
// and its own two keys stand out: y stops all, n keeps going (the 11 Dec
// round of the live drive screen).
func TestStopQuestionAsksToStopAllLanes(t *testing.T) {
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	q := f.StopQuestion(stopModel(false))
	if got := q.Over.text(); got != "  Stop all lanes? Each lane stops at its next safe point; its worktree is kept." {
		t.Errorf("the question reads %q", got)
	}
	if q.Over[1].Style != Bold.And(Yellow) || q.Over[3].Style != Grey {
		t.Errorf("the question's styles are %+v", q.Over)
	}
	if got := q.Keys.text(); got != "  ESC keep going   y stop all" {
		t.Errorf("the question's keys read %q", got)
	}
	if q.Keys[1].Style != KeyStyle || q.Keys[3].Style != Grey {
		t.Errorf("the question's keys are not strong with grey words: %+v", q.Keys)
	}
}

// Between lanes the question is the same: there is no lane to name.
func TestStopQuestionBetweenLanesNamesNoIssue(t *testing.T) {
	_, models := stopModels()
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	if over := f.StopQuestion(models[1]).Over.text(); strings.Contains(over, "1234") || !strings.Contains(over, "Stop all lanes?") {
		t.Errorf("between lanes the question reads %q", over)
	}
}

// With a stop after the lanes already set, the note says y makes it now, ESC
// goes back with it still set, and k, the one key that withdraws it, keeps
// going.
func TestStopQuestionWithAStopSetSaysItStays(t *testing.T) {
	_, models := stopModels()
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	q := f.StopQuestion(models[2])
	if over := q.Over.text(); !strings.Contains(over, "A stop after the lanes in hand is set") {
		t.Errorf("with a stop set the question reads %q", over)
	}
	if got := q.Keys.text(); got != "  ESC back   y stop all   k keep going" {
		t.Errorf("with a stop set the question's keys read %q", got)
	}
}

// At every width in every frame the two rows fit the room and keep both
// keys, nothing a terminal acts on is drawn, and under the ASCII glyphs both
// are ASCII.
func TestStopQuestionFitsAtEveryWidth(t *testing.T) {
	names, models := stopModels()
	for i, m := range models {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range barFrames(cols) {
				q := f.StopQuestion(m)
				checkLines(t, names[i], f, []Line{q.Over, q.Keys})
				keys := q.Keys.text()
				want := []string{"ESC", "y"}
				if m.State.StopAfter != nil {
					want = append(want, "k")
				}
				for _, k := range want {
					if !strings.HasPrefix(keys, "  "+k) && !strings.Contains(keys, "   "+k) {
						t.Fatalf("%s at %d: the key row lost %q: %q", names[i], cols, k, keys)
					}
				}
				if f.ASCII() && !(isASCII(q.Over.text()) && isASCII(keys)) {
					t.Fatalf("%s at %d: under the ASCII glyphs the question is %q / %q", names[i], cols, q.Over.text(), keys)
				}
				if cols >= 90 && !strings.Contains(q.Over.text(), "Stop all lanes?") {
					t.Fatalf("%s at %d: the question is %q", names[i], cols, q.Over.text())
				}
			}
		}
	}
}

// The issue's id is masked before it is drawn.
func TestStopQuestionMasksTheIssue(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	for _, h := range hostileTitles {
		m := &Model{}
		m.Apply(Event{At: now, Kind: KindOpened, Issue: "iss-" + h, Run: "run-1", Lane: "lane-1", Title: h})
		for _, f := range barFrames(80) {
			q := f.StopQuestion(m)
			checkLines(t, "a hostile issue in hand", f, []Line{q.Over, q.Keys})
		}
	}
}

// A plain frame has no rows to take over: the plain look reads no key and asks
// nothing.
func TestStopQuestionDrawsNoRowsInAPlainFrame(t *testing.T) {
	m := stopModel(false)
	for _, f := range []Frame{{}, {Cols: 80, UTF8: true, Look: LookPlain}} {
		if q := f.StopQuestion(m); q.Over != nil || q.Keys != nil {
			t.Errorf("%+v: the question drew %q / %q", f, q.Over.text(), q.Keys.text())
		}
	}
}

// A stop's key not taken asks for itself again in one line; a key outside
// the closed list is never echoed.
func TestKeyAgainAsksForTheKeyInOneLine(t *testing.T) {
	for _, key := range []string{"a", "n", "k", "q", "C-x C-c"} {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range barFrames(cols) {
				l := f.KeyAgain(key)
				checkLines(t, "the line asking again", f, []Line{l})
				if f.ASCII() && !isASCII(l.text()) {
					t.Fatalf("at %d: under the ASCII glyphs the line is %q", cols, l.text())
				}
				if cols >= 50 && !strings.Contains(l.text(), "press "+key+" again") {
					t.Fatalf("at %d: the line asking for %q again is %q", cols, key, l.text())
				}
			}
		}
	}
	f := Frame{Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16}
	if got := f.KeyAgain("\x1b[2J").text(); strings.Contains(got, "\x1b") || !strings.Contains(got, "press the key again") {
		t.Errorf("for a key outside the list the line is %q", got)
	}
}

// A read of several keys says they were ignored, with how many, in one line.
func TestKeysIgnoredSaysSoInOneLine(t *testing.T) {
	for cols := MinWidth; cols <= 200; cols++ {
		for _, f := range barFrames(cols) {
			l := f.KeysIgnored(3)
			checkLines(t, "the keys ignored", f, []Line{l})
			if !strings.Contains(l.text(), "ignored") {
				t.Fatalf("at %d: the line is %q", cols, l.text())
			}
			if cols >= 50 && !strings.Contains(l.text(), "3 keys") {
				t.Fatalf("at %d: the line does not count the keys: %q", cols, l.text())
			}
		}
	}
}

// checkPlain fails where a printed line holds a byte outside printable ASCII.
func checkPlain(t *testing.T, what, s string) {
	t.Helper()
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] >= 0x7f {
			t.Errorf("%s: the printed line %q holds byte %#x", what, s, s[i])
			return
		}
	}
}
