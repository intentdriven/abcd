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

func TestStopQuestionSpellsOutEachAnswerForTheIssueInHand(t *testing.T) {
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	q := f.StopQuestion(stopModel(false))
	over := q.Over.text()
	for _, want := range []string{"a: ", "1234", "n: ", "k: keep going"} {
		if !strings.Contains(over, want) {
			t.Errorf("the row over the key bar is %q, want it to hold %q", over, want)
		}
	}
	if a, n := strings.Index(over, "a: "), strings.Index(over, "n: "); a < 0 || n < a || strings.Index(over, "k: ") < n {
		t.Errorf("the answers are not in the order a, n, k: %q", over)
	}
	if got := strings.TrimRight(q.Keys.text(), " "); got != "a after this issue   n stop now   k keep going" {
		t.Errorf("the question's key row is %q", got)
	}
	if f.Width(q.Keys) != f.Room() {
		t.Errorf("the question's key row takes %d columns, want %d", f.Width(q.Keys), f.Room())
	}
	for _, s := range q.Keys {
		if !s.Style.has(reverse) {
			t.Errorf("the key row's span %q is not in reverse video", s.Text)
		}
	}
	if !q.Keys[0].Style.has(bold) {
		t.Error("the key row's first key is not bold")
	}
}

// Between lanes there is no issue to name: the stop after the lane stops
// before the next issue.
func TestStopQuestionBetweenLanesNamesNoIssue(t *testing.T) {
	_, models := stopModels()
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	over := f.StopQuestion(models[1]).Over.text()
	if strings.Contains(over, "1234") || !strings.Contains(over, "next issue") {
		t.Errorf("between lanes the row over the key bar is %q", over)
	}
}

// With a stop after the lane already set, the question says it stays set
// unless now is chosen, and its k closes the question rather than going on.
func TestStopQuestionWithAStopSetSaysItStays(t *testing.T) {
	_, models := stopModels()
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	q := f.StopQuestion(models[2])
	over := q.Over.text()
	if !strings.Contains(over, "1234") || !strings.Contains(over, "stays set") {
		t.Errorf("with a stop set the row over the key bar is %q", over)
	}
	if strings.Contains(over, "keep going") {
		t.Errorf("with a stop set the question offers to keep going, which its k does not do: %q", over)
	}
	if got := strings.TrimRight(q.Keys.text(), " "); got != "a after this issue   n stop now   k close" {
		t.Errorf("with a stop set the question's key row is %q", got)
	}
}

// At every width in every frame the two rows fit the room, the key row
// fills it and keeps all three keys, nothing a terminal acts on is drawn, and
// under the ASCII glyphs both are ASCII.
func TestStopQuestionFitsAtEveryWidth(t *testing.T) {
	names, models := stopModels()
	for i, m := range models {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range barFrames(cols) {
				q := f.StopQuestion(m)
				checkLines(t, names[i], f, []Line{q.Over, q.Keys})
				if f.Width(q.Keys) != f.Room() {
					t.Fatalf("%s at %d %+v: the key row takes %d columns, want %d", names[i], cols, f, f.Width(q.Keys), f.Room())
				}
				keys := q.Keys.text()
				for _, k := range []string{"a", "n", "k"} {
					if !strings.HasPrefix(keys, k) && !strings.Contains(keys, "   "+k) {
						t.Fatalf("%s at %d: the key row lost %q: %q", names[i], cols, k, keys)
					}
				}
				if f.ASCII() && !(isASCII(q.Over.text()) && isASCII(keys)) {
					t.Fatalf("%s at %d: under the ASCII glyphs the question is %q / %q", names[i], cols, q.Over.text(), keys)
				}
				if cols >= 80 && i != 1 && !strings.Contains(q.Over.text(), "1234") {
					t.Fatalf("%s at %d: the row over the key bar does not name the issue: %q", names[i], cols, q.Over.text())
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
		if p := (Frame{UTF8: true}).PlainStopQuestion(m); strings.ContainsAny(p, "\x1b\n\r\u009b‮") {
			t.Errorf("the plain question carries a control: %q", p)
		}
	}
}

// A plain frame has no rows to take over: the plain look prints its question.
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

// The plain look's printed forms are whole lines, ASCII, with no escape
// byte, whatever the window: the question naming the whole id and the second
// press, the press asked again, the keys ignored, no full screen, and plain
// asked for.
func TestPlainFormsArePrintedLines(t *testing.T) {
	f := Frame{Cols: 30, Rows: 24, UTF8: true, Look: LookPlain}
	names, models := stopModels()
	for i, m := range models {
		q := f.PlainStopQuestion(m)
		if !strings.Contains(q, "twice") || !strings.Contains(q, "a ") || !strings.Contains(q, "n ") || !strings.Contains(q, "k") {
			t.Errorf("%s: the plain question is %q", names[i], q)
		}
		if i != 1 && !strings.Contains(q, "iss-2612050900001234") {
			t.Errorf("%s: the plain question does not name the whole id: %q", names[i], q)
		}
		checkPlain(t, names[i], q)
	}
	for _, c := range []struct{ key, want string }{
		{"a", "press a again to stop after this issue"},
		{"n", "press n again to stop now"},
		{"k", "press k again to keep going"},
		{"\x1b", "press the key again"},
	} {
		got := f.PlainPressAgain(c.key)
		if got != c.want {
			t.Errorf("the press asked again for %q is %q, want %q", c.key, got, c.want)
		}
		checkPlain(t, "press again", got)
	}
	for _, c := range []struct{ got, want string }{
		{f.PlainKeysIgnored(3), "3 keys"},
		{f.PlainNoFullScreen(), "plain has no full screen"},
		{f.PlainLookAsked(), "plain was asked for"},
		{f.PlainLook(LookPlain), "look: plain"},
	} {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("the plain line is %q, want it to hold %q", c.got, c.want)
		}
		checkPlain(t, c.want, c.got)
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
