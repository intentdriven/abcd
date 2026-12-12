package drivescreen

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The drive's screen as the 11 Dec round redrew it: the title's facts as a
// tree, the lanes list, the stage rows, the folded Last list, the key hints,
// the stop prompt, the help and the log.

// lineStyle is the style of the first span of l that holds text.
func lineStyle(t *testing.T, ls []Line, text string) Style {
	t.Helper()
	for _, l := range ls {
		for _, s := range l {
			if strings.Contains(s.Text, text) {
				return s.Style
			}
		}
	}
	t.Fatalf("no span holds %q in:\n%s", text, boardText(ls))
	return Style{}
}

// The title is `abcd drain` in bold and one grey line per fact under it.
func TestTheTitlesFactsAreATree(t *testing.T) {
	m := boardModel()
	h := boardHead
	h.Lanes, h.Since = 20, time.Date(2026, 12, 7, 22, 7, 0, 0, time.UTC)
	got := boardText(boardFrame(90).BoardLines(m, h, "iss-2610262038041", boardAt, 0))
	want := "  abcd drain\n  ├─ run 8041\n  ├─ started 16:40\n  ├─ 990 eligible\n  └─ 26 lanes since 7 Dec\n\n"
	if !strings.HasPrefix(got, want) {
		t.Fatalf("the title reads:\n%s\nwant it to open:\n%s", got, want)
	}
}

// The lane selected is reversed and marked, even where it is the only lane,
// and with one lane the hint to choose is faint.
func TestTheSelectedLaneIsMarkedEvenAlone(t *testing.T) {
	m := &Model{}
	m.Apply(Event{At: boardAt.Add(-10 * time.Minute), Kind: KindOpened, Issue: "iss-2610262032111048", Run: "run-1", Lane: "lane-1"})
	m.Apply(Event{At: boardAt.Add(-4 * time.Minute), Kind: KindStageStarted, Issue: "iss-2610262032111048", Run: "run-1", Lane: "lane-1", Stage: "implement", Round: 1})
	var b Board
	ls := b.Lines(boardFrame(80), m, boardHead, boardAt, 8)
	row := ls[len(ls)-3]
	if row.text() != "   ▸ ⠇ iss-2610262032111048   10m   implement  " || row[1].Style != Reverse || row[2].Style != Blue.And(Reverse) {
		t.Fatalf("the one lane's row is %q %+v", row.text(), row)
	}
	keys := ls[len(ls)-1]
	if keys.text() != "  ↑↓ choose   ENTER open   l log   s stop   ? help   q stop all" {
		t.Fatalf("the hints read %q", keys.text())
	}
	if keys[1].Style != Faint || keys[3].Style != Faint || lineStyle(t, ls, "ENTER") != KeyStyle {
		t.Fatalf("with one lane choose is not faint and the rest strong: %+v", keys)
	}
}

// A lane that failed shows the time it failed in place of the word, its stage
// red; a stage of several rounds says so; repeats in Last fold into one line.
func TestAFailedStageShowsWhenItFailed(t *testing.T) {
	m := &Model{}
	at := func(min int) time.Time { return boardAt.Add(time.Duration(min) * time.Minute) }
	id, run := "iss-2610262032111048", "run-1"
	ev := func(e Event) { e.Issue, e.Run, e.Lane = id, run, "lane-1"; m.Apply(e) }
	ev(Event{At: at(-30), Kind: KindOpened, Title: "The mental model says a standalone intent ships as one spec"})
	ev(Event{At: at(-29), Kind: KindStageStarted, Stage: "implement", Round: 1})
	ev(Event{At: at(-20), Kind: KindStageDone, Stage: "implement", Round: 1})
	ev(Event{At: at(-20), Kind: KindStageStarted, Stage: "validate", Round: 1})
	ev(Event{At: at(-16), Kind: KindRoundFailed, Stage: "validate", Round: 1})
	ev(Event{At: at(-16), Kind: KindStageStarted, Stage: "implement", Round: 2})
	for i, k := range []string{"edited a file", "ran a command", "ran a command", "ran a command"} {
		ev(Event{At: at(-5 + i), Kind: KindActivity, Stage: "implement", Activity: k})
	}
	f := boardFrame(80)
	ls := f.RunLines(m, boardHead, id, boardAt, RunView{Spin: 8})
	got := boardText(ls)
	for _, want := range []string{
		fmt.Sprintf("  ⠇ %-13s %-10s %s", "implement", "16m", "fix round 2"),
		fmt.Sprintf("  ✗ %-13s %-10s %s", "validate", "08:24", "round 1"),
		"    08:38  ran a command (×3)\n    08:35  edited a file\n",
		"  ESC back   l log   s stop this run   ? help   q stop all",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the lane lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "failed") {
		t.Errorf("the failed stage says the word:\n%s", got)
	}
	if lineStyle(t, ls, "✗ validate") != Red || lineStyle(t, ls, "08:24") != Grey || lineStyle(t, ls, "⠇ implement") != Blue {
		t.Errorf("a stage's mark and name take its colour, its time grey")
	}
}

// While the stop question waits every other key drops to faint and only its
// own keys stand out; it asks to stop all lanes.
func TestTheStopQuestionHushesTheOtherKeys(t *testing.T) {
	m := boardModel()
	var b Board
	b.Key(m, "RET", boardAt)
	b.Key(m, "q", boardAt)
	ls := b.Lines(boardFrame(90), m, boardHead, boardAt, 0)
	n := len(ls)
	if q := ls[n-2].text(); q != "  Stop all lanes? Each lane stops at its next safe point; its worktree is kept." {
		t.Fatalf("the question reads %q", q)
	}
	if k := ls[n-1].text(); k != "  ESC keep going   y stop all" || ls[n-1][1].Style != KeyStyle || ls[n-1][3].Style != Grey {
		t.Fatalf("the question's keys read %q %+v", k, ls[n-1])
	}
	if ls[n-2][1].Style != Bold.And(Yellow) {
		t.Fatalf("the question is not bold amber: %+v", ls[n-2][1])
	}
	footer := ls[n-3]
	if !strings.Contains(footer.text(), "ESC back") {
		t.Fatalf("the view's hints are not over the question: %q", footer.text())
	}
	for _, s := range footer[1:] {
		if strings.TrimSpace(s.Text) != "" && s.Style != Faint {
			t.Fatalf("a hint is not faint while the question waits: %+v", footer)
		}
	}
}

// The painter: grey is the terminal's dark grey, faint dim dark grey, a key
// bold in the default colour and never a fixed white; high contrast has no
// grey and no dim, and no colour writes dim alone.
func TestTheScreensGreysAndKeysPaint(t *testing.T) {
	l := Line{{"10:41", Grey}, {"q", KeyStyle}, {"↑↓", Faint}}
	f := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	if got, want := f.Paint(l), "\x1b[0;90m10:41\x1b[0;1mq\x1b[0;2;90m↑↓\x1b[0m"; got != want {
		t.Errorf("standard: %q, want %q", got, want)
	}
	if got := f.Paint(l); strings.Contains(got, "97") {
		t.Errorf("a key is painted bright white: %q", got)
	}
	hc := f
	hc.Look = LookHighContrast
	if got, want := hc.Paint(l), "10:41\x1b[0;1mq\x1b[0m↑↓"; got != want {
		t.Errorf("high contrast: %q, want %q", got, want)
	}
	mono := f
	mono.Color = term.Mono
	if got, want := mono.Paint(l), "\x1b[0;2m10:41\x1b[0;1mq\x1b[0;2m↑↓\x1b[0m"; got != want {
		t.Errorf("mono: %q, want %q", got, want)
	}
}

// Before the first lane the board is the start-up's steps, the command that
// carries the drive on on two lines that fit 80 columns, and the hints.
func TestTheStartUpTicksOffItsSteps(t *testing.T) {
	m := &Model{Candidates: 984}
	m.Set(State{Word: "working", Since: boardAt, Written: boardAt})
	h := BoardHead{Start: boardAt, Resume: "abcd drain --drive --until 2026-12-14T15:50:27Z --profile drive",
		Login: Step{Done: true, Took: 3 * time.Second, Note: "claude answered on login drive"}, History: Step{Done: true, Took: time.Second, Note: "26 lanes since 7 Dec"}}
	f := boardFrame(80)
	ls := f.BoardLines(m, h, "", boardAt, 8)
	got := boardText(ls)
	want := strings.Join([]string{
		fmt.Sprintf("  ✓ %-13s %-10s %s", "login", "3s", "claude answered on login drive"),
		fmt.Sprintf("  ✓ %-13s %-10s %s", "history", "1s", "26 lanes since 7 Dec"),
		fmt.Sprintf("  ⠇ %-13s %-10s %s", "issues", "", "judging 984 issues"),
		fmt.Sprintf("  · %-13s %-10s %s", "lanes", "", "open when the issues are read"),
		"",
		"  After a reboot, a logout or a crash:",
		"  abcd drain --drive --until 2026-12-14T15:50:27Z --profile drive",
		"",
		"  l log   ? help   q stop all",
	}, "\n") + "\n"
	if got != want {
		t.Fatalf("the start-up reads:\n%s\nwant:\n%s", got, want)
	}
	for _, l := range ls {
		if f.Width(l) >= 80 {
			t.Errorf("a line of %d columns: %q", f.Width(l), l.text())
		}
	}
	if lineStyle(t, ls, "✓ login") != Green || lineStyle(t, ls, "⠇ issues") != Blue || lineStyle(t, ls, "· lanes") != Grey {
		t.Errorf("the steps are not in their states' colours")
	}
}

// ? lists every key, C-c among them as the same as q, and the command that
// carries the drive on.
func TestTheHelpListsEveryKey(t *testing.T) {
	got := boardText(boardFrame(80).HelpLines(BoardHead{Resume: "abcd drain --drive --until 2026-12-14T15:50:27Z"}))
	for _, want := range []string{"C-c        the same as q", "C-c twice  stop all now", "y          what is yours", "e          every lane that ended",
		"a          at the stop question", "k          at the stop question, with a stop after set: withdraw it", "abcd drain --drive --until 2026-12-14T15:50:27Z", "  ESC back   q stop all"} {
		if !strings.Contains(got, want) {
			t.Errorf("the help lacks %q:\n%s", want, got)
		}
	}
}

// l opens the log itself, scrollable, with a position line over its keys, and
// never its file's name.
func TestTheLogScrollsSearchesAndFollows(t *testing.T) {
	m := boardModel()
	var lines []string
	for i := range 214 {
		lines = append(lines, fmt.Sprintf("2026-12-08T%02d:%02d:00Z abcd drain --drive: line %d", 6+i/60, i%60, i+1))
	}
	var b Board
	if b.Key(m, "l", boardAt) != BoardLog {
		t.Fatal("l does not ask for the log")
	}
	b.ShowLog([]string{"run 1048", "lane 1", "iss-2610262032111048"}, lines)
	f := Frame{Cols: 80, Rows: 19, UTF8: true}
	text := func() string { return boardText(b.Lines(f, m, boardHead, boardAt, 0)) }
	got := text()
	for _, want := range []string{"  └─ run 1048 > lane 1 > iss-2610262032111048 > log", "line 1\n", "── 12 of 214 lines · 6% ──",
		"  ESC back   ↑↓ j k scroll   space page   g G top, bottom   / search   f follow"} {
		if !strings.Contains(got, want) {
			t.Errorf("the log lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "abcd drain --drive:") || strings.Contains(got, "2026-12-08T") {
		t.Errorf("the log draws its prefix or its raw stamp:\n%s", got)
	}
	b.Key(m, "j", boardAt)
	b.Key(m, " ", boardAt)
	if got := text(); !strings.Contains(got, "24 of 214 lines") {
		t.Errorf("j and space did not scroll a line and a page:\n%s", got)
	}
	b.Key(m, "G", boardAt)
	if got := text(); !strings.Contains(got, "214 of 214 lines · 100%") {
		t.Errorf("G did not go to the bottom:\n%s", got)
	}
	b.Key(m, "g", boardAt)
	for _, k := range []string{"/", "l", "i", "n", "e", " ", "9", "9", "RET"} {
		b.Key(m, k, boardAt)
	}
	if got := text(); !strings.Contains(got, "line 99\n") || strings.Contains(got, "line 98\n") {
		t.Errorf("the search did not move to its line:\n%s", got)
	}
	b.Key(m, "f", boardAt)
	b.LogLines(append(lines, "2026-12-08T09:59:00Z abcd drain --drive: line 215"))
	if got := text(); !strings.Contains(got, "215 of 215 lines") || !strings.Contains(got, "following") {
		t.Errorf("f did not follow the end:\n%s", got)
	}
	if b.Key(m, "ESC", boardAt) != BoardDraw || b.View() != ViewBoard {
		t.Errorf("ESC did not go back from the log")
	}
}

// In the log, whose hints offer no q, q does nothing: it puts no stop-all
// question up, so a y after it stops nothing, and it is no stop key there. The
// stop chord still asks, as it does in every view.
func TestQInTheLogPutsNoStopQuestionUp(t *testing.T) {
	m := boardModel()
	var b Board
	b.Key(m, "l", boardAt)
	b.ShowLog([]string{"run 1048"}, []string{"2026-12-08T06:00:00Z abcd drain --drive: line 1"})
	if b.StopKey(m, "q") {
		t.Error("q is a stop key in the log")
	}
	if got := b.Key(m, "q", boardAt); got != BoardNone || b.View() != ViewLog {
		t.Fatalf("q in the log did %v and left the view %v", got, b.View())
	}
	if got := b.Key(m, "y", boardAt.Add(time.Second)); got == BoardStopNow {
		t.Fatal("y after q in the log stopped the drive")
	}
	if !b.StopKey(m, stopChord) {
		t.Error("the stop chord is no stop key in the log")
	}
	if got := b.Key(m, stopChord, boardAt.Add(2*time.Second)); got != BoardDraw || !b.asking {
		t.Fatalf("the stop chord in the log did %v and asked %v", got, b.asking)
	}
}
