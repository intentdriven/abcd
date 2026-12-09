package drivescreen

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The live drive screen (the 8 Dec ruling): the board with one row per run,
// a run opened, what is yours grouped, the plain feed, and the paused lines.

// boardAt is the board fixture's clock: 08:40 on 8 Dec.
var boardAt = time.Date(2026, 12, 8, 8, 40, 0, 0, time.UTC)

// boardModel is a drive with three runs in hand, three that ended within the
// hour, one that ended before it, and hand-backs of three kinds.
func boardModel() *Model {
	m := &Model{}
	at := func(min int) time.Time { return boardAt.Add(time.Duration(min) * time.Minute) }
	ev := func(e Event) { m.Apply(e) }
	ev(Event{At: at(-600), Kind: KindJudged, Eligible: 990})
	// Ended long ago: landed at 06:12, off the board, on the ended list.
	ev(Event{At: at(-160), Kind: KindOpened, Issue: "iss-2610262030820824", Run: "run-2612080600000001", Lane: "lane-1", Title: "Guard chapter: one launch"})
	ev(Event{At: at(-148), Kind: KindLanded, Issue: "iss-2610262030820824", Run: "run-2612080600000001", PR: 2027})
	// Ended within the hour.
	ev(Event{At: at(-70), Kind: KindOpened, Issue: "iss-2610262030817817", Run: "run-2612080700000002", Lane: "lane-1", Title: "Memory promotion wording"})
	ev(Event{At: at(-58), Kind: KindSetAside, Issue: "iss-2610262030817817", Run: "run-2612080700000002", Cause: "reviewer failed 3 times"})
	ev(Event{At: at(-50), Kind: KindOpened, Issue: "iss-2610262030813059", Run: "run-2612080700000003", Lane: "lane-1", Title: "Out-of-scope list holds itd-85"})
	ev(Event{At: at(-31), Kind: KindLanded, Issue: "iss-2610262030813059", Run: "run-2612080700000003", PR: 2030})
	// In hand.
	ev(Event{At: at(-20), Kind: KindOpened, Issue: "iss-2610262030813173", Run: "run-2612080800000004", Lane: "lane-1", Title: "Disciplines idiom"})
	ev(Event{At: at(-19), Kind: KindStageStarted, Issue: "iss-2610262030813173", Run: "run-2612080800000004", Lane: "lane-1", Stage: "land", Round: 1})
	ev(Event{At: at(-10), Kind: KindOpened, Issue: "iss-2610262030815351", Run: "run-2612080800000005", Lane: "lane-1", Title: "Worktree verb: ahoy or top"})
	ev(Event{At: at(-6), Kind: KindStageStarted, Issue: "iss-2610262030815351", Run: "run-2612080800000005", Lane: "lane-1", Stage: "validate", Round: 1})
	ev(Event{At: at(-2), Kind: KindOpened, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1",
		Title: "05-intent names the phase plan as the canonical build order; 08-abcd orders by build next's picks."})
	for _, s := range []string{"worktree", "brief"} {
		ev(Event{At: at(-2), Kind: KindStageStarted, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1", Stage: s, Round: 1})
		ev(Event{At: at(-2), Kind: KindStageDone, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1", Stage: s, Round: 1})
	}
	ev(Event{At: at(-1), Kind: KindStageStarted, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1", Stage: "implement", Round: 1})
	for i := range 5 {
		ev(Event{At: at(-1).Add(time.Duration(i) * time.Second), Kind: KindAgentCall, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1", Quiet: true})
	}
	for i, k := range []string{"read a file", "edited a file", "ran a command", "ran a command"} {
		ev(Event{At: at(-1).Add(time.Duration(i*10) * time.Second), Kind: KindActivity, Issue: "iss-2610262038041", Run: "run-2612080800000006", Lane: "lane-1", Stage: "implement", Activity: k})
	}
	// Hand-backs: no rows of the board.
	for i, k := range []string{"trust-rule", "trust-rule", "user-visible", "stuck"} {
		id := "iss-26102620409" + string(rune('0'+i)) + "0001"
		ev(Event{At: at(-40 + i), Kind: KindHandedBack, Issue: id, Title: "Handed back " + k, Cause: "handed back from the judgement (" + k + ")",
			Command: "abcd " + id, Acts: true})
	}
	return m
}

// boardHead is the fixture drive's header: started 16 hours before, until 14 Dec.
var boardHead = BoardHead{Start: boardAt.Add(-16 * time.Hour), Until: time.Date(2026, 12, 14, 15, 50, 0, 0, time.UTC)}

func boardFrame(cols int) Frame { return Frame{Cols: cols, Rows: 30, UTF8: true, Color: term.Ansi16} }

func boardText(ls []Line) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(strings.TrimRight(l.text(), " ") + "\n")
	}
	return b.String()
}

// The board, the opened run, yours and the ended list at 60 and 90 columns
// equal the golden, read line by line before it is committed.
func TestTheBoardsViewsEqualTheGolden(t *testing.T) {
	m := boardModel()
	var b strings.Builder
	for _, cols := range []int{60, 90} {
		f := boardFrame(cols)
		var bd Board
		b.WriteString("== board " + itoa(cols) + "\n" + boardText(bd.Lines(f, m, boardHead, boardAt, 9)))
		bd.Key(m, "RET", boardAt)
		b.WriteString("== run " + itoa(cols) + "\n" + boardText(bd.Lines(f, m, boardHead, boardAt, 9)))
		bd.Key(m, "ESC", boardAt)
		bd.Key(m, "y", boardAt)
		b.WriteString("== yours " + itoa(cols) + "\n" + boardText(bd.Lines(f, m, boardHead, boardAt, 9)))
		bd.Key(m, "ESC", boardAt)
		bd.Key(m, "e", boardAt)
		b.WriteString("== ended " + itoa(cols) + "\n" + boardText(bd.Lines(f, m, boardHead, boardAt, 9)))
	}
	b.WriteString("== feed\n")
	for _, r := range m.Runs {
		b.WriteString(boardText(Frame{UTF8: true}.FeedLines(r)))
	}
	b.WriteString("== paused\n" + boardText(boardFrame(60).PausedLines(m)))
	b.WriteString("== again\n" + boardText([]Line{boardFrame(60).RunningAgainLine(9*time.Minute + 20*time.Second)}))
	compareGolden(t, "testdata/board.txt", b.String())
}

func itoa(n int) string { return strconv.Itoa(n) }

// A hand-back is no row of the board: the yours count holds it.
func TestAHandBackIsNoRowOfTheBoard(t *testing.T) {
	m := boardModel()
	got := boardText(boardFrame(90).BoardLines(m, boardHead, "", boardAt))
	if strings.Contains(got, "Handed back") {
		t.Fatalf("a hand-back is a row of the board:\n%s", got)
	}
	if !strings.Contains(got, "! Yours 4") {
		t.Fatalf("the yours count does not hold the hand-backs:\n%s", got)
	}
}

// The board keeps ended runs from the last hour; `e` lists every one.
func TestTheBoardKeepsEndedRunsFromTheLastHour(t *testing.T) {
	m := boardModel()
	got := boardText(boardFrame(90).BoardLines(m, boardHead, "", boardAt))
	if strings.Contains(got, "Guard chapter") || !strings.Contains(got, "Memory promotion") {
		t.Fatalf("the board's ended rows are not the last hour's:\n%s", got)
	}
	if got := boardText(boardFrame(90).EndedLines(m, "", boardAt)); !strings.Contains(got, "Guard chapter") {
		t.Fatalf("the ended list leaves out a run:\n%s", got)
	}
}

// Every part of the header, the counts and a run's detail line is joined by `>`.
func TestTheHeaderAndCountsAreOneLineJoinedByTheSeparator(t *testing.T) {
	m := boardModel()
	f := boardFrame(90)
	if got := f.BoardHeader(boardHead, boardAt).text(); got != "  abcd drain  drive > until Mon 14 Dec 15:50 > 16h in" {
		t.Fatalf("the header reads %q", got)
	}
	if got := f.CountsLine(m).text(); got != "  ✓ Landed 2 > ! Yours 4 > ◦ Queued 980" {
		t.Fatalf("the counts read %q", got)
	}
}

// Colour carries weight: titles and counts bright, landed green, yours yellow,
// running blue, stopped red, labels, separators, times and keys grey.
func TestTheBoardsColoursFollowTheRoles(t *testing.T) {
	m := boardModel()
	f := boardFrame(90)
	style := func(l Line, text string) (Style, bool) {
		for _, s := range l {
			if strings.Contains(s.Text, text) {
				return s.Style, true
			}
		}
		return Style{}, false
	}
	lines := f.BoardLines(m, boardHead, "", boardAt)
	find := func(text string) Style {
		for _, l := range lines {
			if s, ok := style(l, text); ok {
				return s
			}
		}
		t.Fatalf("no span holds %q", text)
		return Style{}
	}
	for _, c := range []struct {
		text string
		want Style
	}{
		{"Landed", Green}, {"Yours", Yellow}, {"Queued", Dim}, {" > ", Dim},
		{"05-intent", Bold}, {"implement", Blue}, {"landed", Green}, {"stopped", Red},
		{"Running", Dim}, {"select", Dim}, {"08:09", Dim},
	} {
		if got := find(c.text); got != c.want {
			t.Errorf("%q is painted %+v, want %+v", c.text, got, c.want)
		}
	}
	// Colour is painted only where colour is allowed.
	mono := f
	mono.Color = term.Mono
	if p := mono.Paint(lines[2]); strings.Contains(p, ";32m") || strings.Contains(p, ";33m") {
		t.Fatalf("a colour painted under NO_COLOR: %q", p)
	}
	if p := (Frame{Look: LookPlain}).Paint(lines[2]); strings.Contains(p, "\x1b") {
		t.Fatalf("an escape painted in the plain look: %q", p)
	}
}

// The keys: up and down move the selection, RET opens the run, ESC goes back,
// s then y stops the opened run, any other key keeps it.
func TestTheBoardsKeysSelectOpenAndStopOneRun(t *testing.T) {
	m := boardModel()
	var b Board
	if got := b.Selected(m, boardAt); got != "iss-2610262038041" {
		t.Fatalf("the first selected is %q", got)
	}
	if b.Key(m, "down", boardAt) != BoardDraw || b.Selected(m, boardAt) != "iss-2610262030815351" {
		t.Fatalf("down did not move the selection: %q", b.Selected(m, boardAt))
	}
	if b.Key(m, "RET", boardAt) != BoardDraw || b.View() != ViewRun || b.Opened() != "iss-2610262030815351" {
		t.Fatalf("RET did not open the run: %v %q", b.View(), b.Opened())
	}
	if b.Key(m, "s", boardAt) != BoardDraw || !b.RunView(0).Confirming {
		t.Fatal("s did not ask to confirm")
	}
	if b.Key(m, "n", boardAt) != BoardDraw || b.RunView(0).Confirming || b.RunView(0).Stopping {
		t.Fatal("a key other than y did not keep the run")
	}
	b.Key(m, "s", boardAt)
	if got := b.Key(m, "y", boardAt); got != BoardStopRun || !b.RunView(0).Stopping {
		t.Fatalf("y did not stop the run: %v", got)
	}
	if got := boardText(boardFrame(90).RunLines(m, b.Opened(), boardAt, b.RunView(0))); !strings.Contains(got, "stopping run 5351") {
		t.Fatalf("the opened run does not say it is stopping:\n%s", got)
	}
	if b.Key(m, "s", boardAt) != BoardNone {
		t.Fatal("a run whose stop was asked is asked to stop again")
	}
	if b.Key(m, "l", boardAt) != BoardRunLog {
		t.Fatal("l in a run does not ask for its log")
	}
	if b.Key(m, "ESC", boardAt) != BoardDraw || b.View() != ViewBoard {
		t.Fatal("ESC did not go back to the board")
	}
	if b.Key(m, "l", boardAt) != BoardLog {
		t.Fatal("l on the board does not ask for the log")
	}
	// A run that ended cannot be stopped.
	b = Board{sel: "iss-2610262030813059"}
	b.Key(m, "RET", boardAt)
	if b.Key(m, "s", boardAt) != BoardNone {
		t.Fatal("an ended run was asked to stop")
	}
}

// The opened run lists its stages with the spinner and the agent calls of the
// one running, and its last three actions.
func TestAnOpenedRunCountsItsAgentCallsAndListsItsLastThreeActions(t *testing.T) {
	m := boardModel()
	got := boardText(boardFrame(90).RunLines(m, "iss-2610262038041", boardAt, RunView{Spin: 9}))
	for _, want := range []string{"⠏ implement  1m   5 agent calls", "✓ worktree   0s", "· land", "iss-2610262038041 > lane 1 > 2m", "Last"} {
		if !strings.Contains(got, want) {
			t.Errorf("the opened run lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "read a file") || strings.Count(got, "ran a command") != 2 {
		t.Errorf("the opened run does not list the last three actions:\n%s", got)
	}
}

// The plain feed: one line per ended run or hand-back, the title under it,
// indented and grey.
func TestThePlainFeedPutsTheTitleUnderTheOutcome(t *testing.T) {
	m := boardModel()
	r := m.Find("iss-2610262030813059")
	ls := Frame{UTF8: true}.FeedLines(r)
	if len(ls) != 2 || ls[0].text() != "08:09 ✓ landed  iss-…3059 > #2030" || ls[1].text() != "      Out-of-scope list holds itd-85" {
		t.Fatalf("the feed reads %q", boardText(ls))
	}
	if ls[1][1].Style != Dim {
		t.Fatalf("the title is not grey: %+v", ls[1])
	}
	if got := (Frame{}).FeedLines(r)[0].text(); got != "08:09 ok landed  iss-...3059 > #2030" {
		t.Fatalf("the ASCII feed reads %q", got)
	}
	if ls := (Frame{UTF8: true}).FeedLines(m.Find("iss-2610262030813173")); ls != nil {
		t.Fatalf("a run in hand has feed lines: %q", boardText(ls))
	}
}

// The plain feed of the ten-run fixture equals the golden: a line and a title
// per run that ended or was handed back, and the notes that are not quiet; in
// a UTF-8 locale with its glyphs, and in the plain look with ASCII alone.
func TestThePlainFeedOfTheFixtureEqualsTheGolden(t *testing.T) {
	for golden, f := range map[string]Frame{
		"testdata/feed.txt":       {UTF8: true},
		"testdata/feed-ascii.txt": {UTF8: true, Look: LookPlain},
	} {
		p := Feed{Frame: f, Model: &Model{}}
		var b strings.Builder
		for _, s := range loadDriveFixture(t) {
			if s.Event != nil {
				b.WriteString(boardText(p.Apply(*s.Event)))
			}
		}
		got := b.String()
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
			t.Fatalf("the feed in %s is\n%s\nwant\n%s", golden, got, want)
		}
	}
}

// A window too narrow for every key sheds the keys before the last, so the
// stop is always on the key line whole.
func TestANarrowKeyLineKeepsTheStop(t *testing.T) {
	m := boardModel()
	for _, cols := range []int{40, 50} {
		ls := boardFrame(cols).BoardLines(m, boardHead, "", boardAt)
		last := ls[len(ls)-1].text()
		if !strings.HasSuffix(strings.TrimRight(last, " "), "C-c stop") {
			t.Fatalf("%d columns: the key line is %q", cols, last)
		}
	}
}

// A window too narrow for the whole header drops the drive's end and keeps
// how long it has run whole.
func TestANarrowHeaderKeepsTheAge(t *testing.T) {
	got := boardFrame(40).BoardHeader(boardHead, boardAt).text()
	if strings.TrimSpace(got) != "abcd drain  drive > 16h in" {
		t.Fatalf("the header at 40 columns is %q", got)
	}
	if got := boardFrame(90).BoardHeader(boardHead, boardAt).text(); !strings.Contains(got, "until Mon 14 Dec 15:50") {
		t.Fatalf("the header at 90 columns is %q", got)
	}
}
