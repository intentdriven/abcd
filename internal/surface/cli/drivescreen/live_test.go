package drivescreen

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/term/vttest"
)

// The live writer (spc-2611251805244246, "Redrawing in place, and a resize";
// step 9), checked through the test terminal, which fails a test on any escape
// it does not take.

// liveFrame is a frame of cols by rows in the standard look, with colour.
func liveFrame(cols, rows int) Frame {
	return Frame{Cols: cols, Rows: rows, UTF8: true, Color: term.Ansi16}
}

// testRegion is a region of n lines for f: card lines, the key bar and the
// status bar, the last, in reverse video the width of the room. Each line's
// text is its own, so a copy of one on the screen can be counted.
func testRegion(f Frame, n int) []Line {
	bar := f.PadLine(Line{{"⋯ working 12m · 3/10 · 2 landed · 1 in hand · 12:00", Reverse}}, f.Room(), Reverse)
	keys := Line{{"C-c stop", Dim}}
	if n <= 1 {
		return []Line{bar}
	}
	var card []Line
	for i := 0; i < n-2; i++ {
		card = append(card, Line{
			{"▸ ", Cyan}, {fmt.Sprintf("card line %d of the lane in hand, long enough to wrap when the window narrows", i+1), Style{}},
		})
	}
	return append(card, keys, bar)
}

// shedTo is region as a window of rows shows it: no taller than the window less
// one row, the top lines shed first.
func shedTo(region []Line, rows int) []Line {
	if keep := max(1, rows-1); len(region) > keep {
		return region[len(region)-keep:]
	}
	return region
}

// texts is lines as f fits them, unstyled: the text the terminal shows.
func texts(f Frame, lines []Line) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, f.FitLine(l, f.Room()).text())
	}
	return out
}

// outcome is the two lines of a finished issue, printed above the region.
func outcome(i int) []Line {
	return []Line{
		{{"✓ ", Green.And(Strong)}, {fmt.Sprintf("issue %d of the drive, which landed", i), Style{}}},
		{{fmt.Sprintf("  PR #%d: landed in %dm", 100+i, i), Dim}},
	}
}

// ask is the row the terminal answers the cursor-position question with, or
// 0 where it does not answer.
func ask(t *testing.T, live *Live, v *vttest.Terminal) int {
	t.Helper()
	if err := live.Ask(); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 32)
	n, _ := v.Read(b)
	if n == 0 {
		return 0
	}
	row, _, ok := vttest.CursorReport(b[:n])
	if !ok {
		t.Fatalf("the answer %q is no cursor report", b[:n])
	}
	return row
}

// stands checks that the region stands once at the foot of what is written:
// its lines are the last lines, each on the screen once and nowhere else on
// it, and the printed lines are whole above it, in order.
func stands(t *testing.T, what string, v *vttest.Terminal, region, printed []string) {
	t.Helper()
	lines := v.Lines()
	dump := func() string {
		return "screen:\n" + strings.Join(v.Screen(), "|\n") + "|\nscrollback:\n" + strings.Join(v.Scrollback(), "|\n")
	}
	if len(lines) < len(region) || !slices.Equal(lines[len(lines)-len(region):], region) {
		t.Fatalf("%s: the last lines are not the region %q\n%s", what, region, dump())
	}
	for _, r := range region {
		n := 0
		for _, row := range v.Screen() {
			if row == r {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("%s: the region line %q stands %d times on the screen\n%s", what, r, n, dump())
		}
	}
	above, i := lines[:len(lines)-len(region)], 0
	for _, l := range above {
		if i < len(printed) && l == printed[i] {
			i++
		}
	}
	if i < len(printed) {
		t.Fatalf("%s: the printed line %q is not whole above the region\n%s", what, printed[i], dump())
	}
}

// onlyPrinted checks that every row of the scrollback is blank or a row of a
// line in keep: no draw put a region line there.
func onlyPrinted(t *testing.T, what string, v *vttest.Terminal, keep []string) {
	t.Helper()
	for _, row := range v.Scrollback() {
		if row != "" && !slices.Contains(keep, row) {
			t.Fatalf("%s: the scrollback holds %q, which no printed line is", what, row)
		}
	}
}

func TestLiveDrawsAFrameInOneWriteAndAnUnchangedOneInNone(t *testing.T) {
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	live := NewLive(v)
	region := testRegion(f, 4)
	if err := live.Draw(f, nil, region); err != nil {
		t.Fatal(err)
	}
	if v.Writes() != 1 {
		t.Fatalf("the first draw took %d writes", v.Writes())
	}
	if err := live.Draw(f, nil, region); err != nil || v.Writes() != 1 {
		t.Fatalf("a frame equal to the one standing wrote: %d writes, %v", v.Writes(), err)
	}
	if err := live.Draw(f, outcome(1), region); err != nil || v.Writes() != 2 {
		t.Fatalf("a draw with printed lines: %d writes, %v", v.Writes(), err)
	}
	other := testRegion(f, 3)
	if err := live.Draw(f, nil, other); err != nil || v.Writes() != 3 {
		t.Fatalf("a changed region: %d writes, %v", v.Writes(), err)
	}
	stands(t, "after three draws", v, texts(f, other), texts(f, outcome(1)))
	if v.Wrapped() != 0 {
		t.Fatalf("%d rows wrapped", v.Wrapped())
	}
}

func TestLivePrintsLinesAboveTheRegionAndOnlyThoseScroll(t *testing.T) {
	f := liveFrame(50, 10)
	v := vttest.New(t, 50, 10)
	fmt.Fprint(v, "abcd drain --drive · 12 issues · started 09:00\r\n")
	live := NewLive(v)
	region := testRegion(f, 5)
	if err := live.Draw(f, nil, region); err != nil {
		t.Fatal(err)
	}
	keep := []string{"abcd drain --drive · 12 issues · started 09:00"}
	for i := 1; i <= 12; i++ {
		if err := live.Draw(f, outcome(i), region); err != nil {
			t.Fatal(err)
		}
		keep = append(keep, texts(f, outcome(i))...)
		stands(t, fmt.Sprintf("after outcome %d", i), v, texts(f, region), keep)
		onlyPrinted(t, fmt.Sprintf("after outcome %d", i), v, keep)
	}
	if got := v.Lines(); !slices.Equal(got, append(slices.Clone(keep), texts(f, region)...)) {
		t.Fatalf("the lines written are not the header, the outcomes and the region:\n%s", strings.Join(got, "\n"))
	}
	if v.Wrapped() != 0 {
		t.Fatalf("%d rows wrapped", v.Wrapped())
	}
}

func TestLiveFirstDrawPutsTheStatusBarOnTheLastRow(t *testing.T) {
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	fmt.Fprint(v, "$ abcd drain --drive\r\nheader\r\n")
	live := NewLive(v)
	live.Anchor(ask(t, live, v))
	if err := live.Draw(f, nil, testRegion(f, 5)); err != nil {
		t.Fatal(err)
	}
	bar := texts(f, testRegion(f, 1))[0]
	if s := v.Screen(); s[11] != bar || s[2] != "" {
		t.Fatalf("the status bar is not on the last row, with blank rows above the region:\n%s", strings.Join(s, "\n"))
	}
	// The blank rows are printed lines: printed lines push them up, and a
	// region that shrinks keeps its height, so the bar stays on the last row.
	keep := []string{"$ abcd drain --drive", "header"}
	for i := 1; i <= 3; i++ {
		if err := live.Draw(f, outcome(i), testRegion(f, 5)); err != nil {
			t.Fatal(err)
		}
		keep = append(keep, texts(f, outcome(i))...)
		if s := v.Screen(); s[11] != bar {
			t.Fatalf("after outcome %d the bar left the last row:\n%s", i, strings.Join(s, "\n"))
		}
		onlyPrinted(t, fmt.Sprintf("after outcome %d", i), v, keep)
	}
	if err := live.Draw(f, nil, testRegion(f, 2)); err != nil {
		t.Fatal(err)
	}
	if s := v.Screen(); s[11] != bar {
		t.Fatalf("a shorter region moved the bar:\n%s", strings.Join(s, "\n"))
	}
	stands(t, "after the region shrank", v, texts(f, testRegion(f, 2)), append([]string{"$ abcd drain --drive", "header"}, texts(f, outcome(3))...))

	// A terminal that does not answer gets no blank rows: the region is drawn
	// below the text.
	v = vttest.New(t, 60, 12)
	v.Silent = true
	fmt.Fprint(v, "header\r\n")
	live = NewLive(v)
	live.Anchor(ask(t, live, v))
	if err := live.Draw(f, nil, testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	if got := v.Rows(); !slices.Equal(got, append([]string{"header"}, texts(f, testRegion(f, 3))...)) {
		t.Fatalf("with no answer the region is not below the text:\n%s", strings.Join(got, "\n"))
	}
}

func TestLiveDrawsARegionOfAnyLengthAsCleanlyAsOneOfThree(t *testing.T) {
	for n := 1; n <= 20; n++ {
		f := liveFrame(60, 12)
		v := vttest.New(t, 60, 12)
		live := NewLive(v)
		var keep []string
		for i := 1; i <= 8; i++ {
			if err := live.Draw(f, outcome(i), testRegion(f, n)); err != nil {
				t.Fatal(err)
			}
			keep = append(keep, texts(f, outcome(i))...)
			what := fmt.Sprintf("a region of %d lines, after outcome %d", n, i)
			stands(t, what, v, texts(f, shedTo(testRegion(f, n), 12)), keep)
			onlyPrinted(t, what, v, keep)
		}
		if v.Wrapped() != 0 {
			t.Fatalf("a region of %d lines: %d rows wrapped", n, v.Wrapped())
		}
	}
}

// TestLiveRepaintsOneRegionAfterEveryResize narrows, widens, shortens and
// lengthens the window between frames, from every size from 20 by 6 to 120 by
// 40 to a window of 80 by 24 and back, and draws on after each.
func TestLiveRepaintsOneRegionAfterEveryResize(t *testing.T) {
	for cols := 20; cols <= 120; cols++ {
		for rows := 6; rows <= 40; rows++ {
			base := liveFrame(80, 24)
			v := vttest.New(t, 80, 24)
			fmt.Fprint(v, "header\r\n")
			live := NewLive(v)
			live.Anchor(ask(t, live, v))
			keep := []string{"header"}
			for i := 1; i <= 4; i++ {
				if err := live.Draw(base, outcome(i), testRegion(base, 7)); err != nil {
					t.Fatal(err)
				}
				keep = append(keep, texts(base, outcome(i))...)
			}
			for step, f := range []Frame{liveFrame(cols, rows), base} {
				what := fmt.Sprintf("%dx%d, step %d", cols, rows, step)
				v.Resize(f.Cols, f.Rows)
				region := shedTo(testRegion(f, 7), f.Rows)
				if err := live.Repaint(f, ask(t, live, v), nil, region); err != nil {
					t.Fatal(err)
				}
				stands(t, what, v, texts(f, region), keep)
				n := 5 + step
				if err := live.Draw(f, outcome(n), region); err != nil {
					t.Fatal(err)
				}
				keep = append(keep, texts(f, outcome(n))...)
				stands(t, what+", drawn on", v, texts(f, region), keep)
			}
		}
	}
}

// TestLiveStartsARegionThatRanOffTheTopOneRowDown: where the narrowed window
// pushed the top of the region into the scrollback, its part-line up there is
// joined to the row below it, so the region starts one row down, below a
// blank row, and no line of it is joined to the fragment when the window
// widens again; lengthened, the fragment comes back on the screen and is
// written over.
func TestLiveStartsARegionThatRanOffTheTopOneRowDown(t *testing.T) {
	f := liveFrame(80, 8)
	v := vttest.New(t, 80, 8)
	live := NewLive(v)
	if err := live.Draw(f, outcome(1), testRegion(f, 7)); err != nil {
		t.Fatal(err)
	}
	keep := texts(f, outcome(1))
	narrow := liveFrame(20, 8)
	v.Resize(20, 8)
	region := testRegion(narrow, 7)
	if err := live.Repaint(narrow, ask(t, live, v), nil, region); err != nil {
		t.Fatal(err)
	}
	if s := v.Screen(); s[0] != "" || s[1] != texts(narrow, region)[0] {
		t.Fatalf("the region does not start one row down:\n%s", strings.Join(s, "|\n"))
	}
	stands(t, "narrowed", v, texts(narrow, region), keep)
	v.Resize(80, 8)
	if err := live.Repaint(f, ask(t, live, v), nil, testRegion(f, 7)); err != nil {
		t.Fatal(err)
	}
	stands(t, "widened again", v, texts(f, testRegion(f, 7)), keep)
	tall := liveFrame(80, 60)
	v.Resize(80, 60)
	if err := live.Repaint(tall, ask(t, live, v), nil, testRegion(tall, 7)); err != nil {
		t.Fatal(err)
	}
	stands(t, "lengthened", v, texts(tall, testRegion(tall, 7)), keep)
	bar := texts(tall, testRegion(tall, 1))[0]
	if s := v.Screen(); s[59] != bar {
		t.Fatalf("the bar is not on the last row of the lengthened window:\n%s", strings.Join(s, "|\n"))
	}
	for _, row := range v.Screen() {
		if strings.HasPrefix(row, "▸ card line") && !slices.Contains(texts(tall, testRegion(tall, 7)), row) {
			t.Fatalf("a fragment of an old region stands on the screen: %q\n%s", row, strings.Join(v.Screen(), "|\n"))
		}
	}
}

// failingWriter passes the first keep bytes of a write to w and fails it,
// with an error or, short, with none, as a terminal that goes away part-way
// through a draw; while fail is unset it passes every write whole.
type failingWriter struct {
	w     io.Writer
	fail  bool
	short bool
	keep  int
}

func (f *failingWriter) Write(p []byte) (int, error) {
	if !f.fail {
		return f.w.Write(p)
	}
	n, _ := f.w.Write(p[:min(f.keep, len(p))])
	if f.short {
		return n, nil
	}
	return n, errors.New("the terminal went away")
}

// TestLiveHoldsNoRegionAfterAFailedWrite: a write that fails or is short,
// wherever it stops (part-way along a row, inside an escape, inside a rune or
// a colour), leaves nothing held to stand. The next draw goes up over nothing:
// the region is whole as the last lines, on rows of their own, and after a
// close what follows starts on a row of its own.
func TestLiveHoldsNoRegionAfterAFailedWrite(t *testing.T) {
	f := liveFrame(60, 12)
	region := testRegion(f, 4)
	// The bytes of the draw that fails, to cut at every one of them.
	var rec strings.Builder
	probe := NewLive(&rec)
	if err := probe.Draw(f, nil, region); err != nil {
		t.Fatal(err)
	}
	rec.Reset()
	if err := probe.Draw(f, outcome(1), region); err != nil {
		t.Fatal(err)
	}
	failed := rec.Len()
	for _, short := range []bool{false, true} {
		for keep := 0; keep < failed; keep++ {
			for _, then := range []string{"draw", "close"} {
				what := fmt.Sprintf("short %v, cut at %d, then a %s", short, keep, then)
				v := vttest.New(t, 60, 12)
				w := &failingWriter{w: v, short: short, keep: keep}
				live := NewLive(w)
				if err := live.Draw(f, nil, region); err != nil {
					t.Fatal(err)
				}
				w.fail = true
				if err := live.Draw(f, outcome(1), region); err == nil {
					t.Fatalf("%s: the failed write was not reported", what)
				}
				w.fail = false
				if then == "draw" {
					if err := live.Draw(f, nil, region); err != nil {
						t.Fatal(err)
					}
					lines := v.Lines()
					if len(lines) < len(region) || !slices.Equal(lines[len(lines)-len(region):], texts(f, region)) {
						t.Fatalf("%s: the region is not whole at the foot:\n%s", what, strings.Join(v.Screen(), "|\n"))
					}
					continue
				}
				if err := live.Close(); err != nil {
					t.Fatal(err)
				}
				fmt.Fprint(v, "the drive stopped\r\n")
				if lines := v.Lines(); lines[len(lines)-1] != "the drive stopped" {
					t.Fatalf("%s: what follows a close is not on a row of its own:\n%s", what, strings.Join(v.Screen(), "|\n"))
				}
			}
		}
	}
}

func TestLiveCloseLeavesTheRegionAndMovesBelowIt(t *testing.T) {
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	live := NewLive(v)
	if err := live.Draw(f, outcome(1), testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(v, "the drive stopped\r\n")
	want := append(append(texts(f, outcome(1)), texts(f, testRegion(f, 3))...), "the drive stopped")
	if got := v.Lines(); !slices.Equal(got, want) {
		t.Fatalf("after a close:\n%s", strings.Join(got, "\n"))
	}
	if err := live.Close(); err != nil || v.Writes() != 3 {
		t.Fatalf("a second close wrote: %d writes, %v", v.Writes(), err)
	}
}

// liveEscape is every escape the live writer is meant to send: cursor up, delete
// lines, the cursor to a row's first column, the cursor-position question,
// and the painter's resets and styles.
var liveEscape = regexp.MustCompile(`^\x1b\[(?:[1-9][0-9]*A|[1-9][0-9]*M|[1-9][0-9]*;1H|6n|0m|0;[0-9;]+m)`)

// TestLiveSendsNoEscapeItIsNotMeantTo: text the drive did not write, carrying
// control codes, reaches the terminal masked, and every escape in what the
// writer sends is one of its own.
func TestLiveSendsNoEscapeItIsNotMeantTo(t *testing.T) {
	hostile := "\x1b[2J\x1b]0;title\x07evil\u009b31m‮text\x1b[6n"
	var sent strings.Builder
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	live := NewLive(io.MultiWriter(v, &sent))
	live.Anchor(ask(t, live, v))
	region := []Line{{{hostile, Red}}, {{"C-c stop", Dim}}, f.PadLine(Line{{hostile, Reverse}}, f.Room(), Reverse)}
	for i := 0; i < 3; i++ {
		if err := live.Draw(f, []Line{{{hostile, Style{}}}}, region); err != nil {
			t.Fatal(err)
		}
	}
	v.Resize(40, 10)
	small := liveFrame(40, 10)
	if err := live.Repaint(small, ask(t, live, v), []Line{{{hostile, Style{}}}}, region); err != nil {
		t.Fatal(err)
	}
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}
	s := sent.String()
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == 0x1b:
			m := liveEscape.FindString(s[i:])
			if m == "" {
				t.Fatalf("the writer sent an escape it is not meant to: %q", s[i:min(len(s), i+12)])
			}
			i += len(m) - 1
		case c == '\r' || c == '\n':
		case c < 0x20 || c == 0x7f:
			t.Fatalf("the writer sent the control byte %#x", c)
		}
	}
	if strings.ContainsRune(s, 0x9b) || strings.ContainsRune(s, 0x202e) || strings.Count(s, "\x1b[6n") != 2 {
		t.Fatalf("the hostile text reached the terminal unmasked: %q", s)
	}
	if !strings.Contains(strings.Join(v.Rows(), "\n"), "evil") {
		t.Fatalf("the text is gone, not masked:\n%s", strings.Join(v.Rows(), "\n"))
	}
}

func TestLiveRefusesAPlainFrame(t *testing.T) {
	var sent strings.Builder
	live := NewLive(&sent)
	for _, f := range []Frame{{Cols: 80, Rows: 24, Look: LookPlain}, {Cols: 0}, {Cols: 19, Rows: 24}} {
		if err := live.Draw(f, nil, testRegion(liveFrame(80, 24), 3)); !errors.Is(err, ErrPlain) {
			t.Errorf("%+v: drew a plain frame: %v", f, err)
		}
		if err := live.Repaint(f, 3, nil, testRegion(liveFrame(80, 24), 3)); !errors.Is(err, ErrPlain) {
			t.Errorf("%+v: repainted a plain frame: %v", f, err)
		}
	}
	if sent.Len() != 0 {
		t.Fatalf("a plain frame wrote %q", sent.String())
	}
}

// TestLivePaceHoldsAResizeAndSpacesTheWrites: nothing is drawn until a resize
// has held for 350 milliseconds, and no two writes come closer than 100.
func TestLivePaceHoldsAResizeAndSpacesTheWrites(t *testing.T) {
	t0 := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	ms := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }
	var p Pace
	if wait, repaint := p.Wait(t0); wait != 0 || repaint {
		t.Fatalf("a first draw waits %v (repaint %v)", wait, repaint)
	}
	p.Drew(t0, false)
	if wait, _ := p.Wait(ms(40)); wait != 60*time.Millisecond {
		t.Fatalf("a draw 40ms after the last waits %v, want 60ms", wait)
	}
	p.Resized(ms(200))
	if wait, repaint := p.Wait(ms(300)); wait != 250*time.Millisecond || !repaint {
		t.Fatalf("100ms into a resize: wait %v, repaint %v", wait, repaint)
	}
	p.Resized(ms(400))
	if wait, repaint := p.Wait(ms(550)); wait != 200*time.Millisecond || !repaint {
		t.Fatalf("a second change restarts the wait: %v, %v", wait, repaint)
	}
	if wait, repaint := p.Wait(ms(750)); wait != 0 || !repaint {
		t.Fatalf("settled: %v, %v", wait, repaint)
	}
	// A change that lands while the repaint is written keeps the next one owed.
	p.Resized(ms(760))
	p.Drew(ms(760), true)
	if _, repaint := p.Wait(ms(800)); !repaint {
		t.Fatal("a change during the repaint was forgotten")
	}
	p.Drew(ms(1110), true)
	if wait, repaint := p.Wait(ms(1150)); wait != 60*time.Millisecond || repaint {
		t.Fatalf("after the settled repaint: %v, %v", wait, repaint)
	}
}

// TestLiveRepaintsWithNoAnswerBelowTheOldRegion: after a resize the terminal
// does not answer where its cursor is, so the writer goes up over nothing that
// might be a printed line: the old region but its last line stays above as
// stale rows, and the printed lines are whole. A later repaint with an answer
// writes the stale rows over, so one region stands.
func TestLiveRepaintsWithNoAnswerBelowTheOldRegion(t *testing.T) {
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	live := NewLive(v)
	keep := []string{}
	for i := 1; i <= 2; i++ {
		if err := live.Draw(f, outcome(i), testRegion(f, 4)); err != nil {
			t.Fatal(err)
		}
		keep = append(keep, texts(f, outcome(i))...)
	}
	narrow := liveFrame(40, 12)
	v.Resize(40, 12)
	v.Silent = true
	if err := live.Repaint(narrow, ask(t, live, v), nil, testRegion(narrow, 4)); err != nil {
		t.Fatal(err)
	}
	// The stale rows include a key bar like the new one, so only the foot and
	// the printed lines are checked here.
	lines := v.Lines()
	if region := texts(narrow, testRegion(narrow, 4)); !slices.Equal(lines[len(lines)-len(region):], region) {
		t.Fatalf("with no answer the region is not at the foot:\n%s", strings.Join(v.Screen(), "|\n"))
	}
	for _, p := range keep {
		if !slices.Contains(lines, p) {
			t.Fatalf("with no answer the printed line %q is gone:\n%s", p, strings.Join(lines, "\n"))
		}
	}
	v.Silent = false
	v.Resize(60, 12)
	if err := live.Repaint(f, ask(t, live, v), nil, testRegion(f, 4)); err != nil {
		t.Fatal(err)
	}
	stands(t, "answered later", v, texts(f, testRegion(f, 4)), keep)
	for _, row := range v.Screen() {
		if strings.HasPrefix(row, "▸ card line") && !slices.Contains(texts(f, testRegion(f, 4)), row) {
			t.Fatalf("a stale row stands on the screen: %q\n%s", row, strings.Join(v.Screen(), "|\n"))
		}
	}
}

// TestLiveCloseAfterAFailedWriteClearsTheRowsBelow: a close after a write that
// failed part-way leaves the cursor on a row of its own, and every row below
// it blank, so the closing summary written next lands on clean rows and no
// half-drawn region stands under it.
func TestLiveCloseAfterAFailedWriteClearsTheRowsBelow(t *testing.T) {
	f := liveFrame(60, 12)
	region := testRegion(f, 4)
	var rec strings.Builder
	probe := NewLive(&rec)
	if err := probe.Draw(f, nil, region); err != nil {
		t.Fatal(err)
	}
	rec.Reset()
	if err := probe.Draw(f, outcome(1), region); err != nil {
		t.Fatal(err)
	}
	failed := rec.Len()
	for keep := 0; keep < failed; keep += 7 {
		what := fmt.Sprintf("cut at %d", keep)
		v := vttest.New(t, 60, 12)
		w := &failingWriter{w: v, keep: keep}
		live := NewLive(w)
		if err := live.Draw(f, outcome(0), region); err != nil {
			t.Fatal(err)
		}
		w.fail = true
		if err := live.Draw(f, outcome(1), region); err == nil {
			t.Fatalf("%s: the failed write was not reported", what)
		}
		w.fail = false
		if err := live.Close(); err != nil {
			t.Fatal(err)
		}
		row, col := v.Cursor()
		if col != 1 {
			t.Fatalf("%s: after the close the cursor stands at column %d", what, col)
		}
		for i, r := range v.Screen()[row-1:] {
			if r != "" {
				t.Fatalf("%s: row %d below the cursor holds %q after the close\n%s", what, row+i, r, strings.Join(v.Screen(), "|\n"))
			}
		}
		if live.Standing() {
			t.Fatalf("%s: a region is held to stand after the close", what)
		}
	}
}

// TestLiveRepaintsOneRegionWithoutReflow: on a terminal that does not lay its
// lines out again on a resize, a repaint still leaves exactly one region at
// the foot, every one of its lines once, and none wrapped.
func TestLiveRepaintsOneRegionWithoutReflow(t *testing.T) {
	for _, size := range [][2]int{{40, 12}, {80, 12}, {60, 8}, {60, 20}, {30, 6}} {
		what := fmt.Sprintf("to %dx%d", size[0], size[1])
		f := liveFrame(60, 12)
		v := vttest.New(t, 60, 12)
		v.NoReflow = true
		live := NewLive(v)
		for i := 1; i <= 3; i++ {
			if err := live.Draw(f, outcome(i), testRegion(f, 4)); err != nil {
				t.Fatal(err)
			}
		}
		g := liveFrame(size[0], size[1])
		v.Resize(size[0], size[1])
		if err := live.Repaint(g, ask(t, live, v), nil, testRegion(g, 4)); err != nil {
			t.Fatal(err)
		}
		region := texts(g, shedTo(testRegion(g, 4), size[1]))
		lines := v.Lines()
		if len(lines) < len(region) || !slices.Equal(lines[len(lines)-len(region):], region) {
			t.Fatalf("%s: the region is not at the foot\n%s", what, strings.Join(v.Screen(), "|\n"))
		}
		for _, r := range region {
			n := 0
			for _, row := range v.Screen() {
				if row == r {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("%s: %q stands %d times\n%s", what, r, n, strings.Join(v.Screen(), "|\n"))
			}
		}
		// A terminal that does not reflow cuts the rows written at the old
		// width to the new one, and the test terminal counts a cut row that
		// reaches the width as wrapped; so a narrowing is judged on what the
		// repaint wrote, and a widening on every row.
		if size[0] >= 60 {
			if w := v.Wrapped(); w != 0 {
				t.Fatalf("%s: %d rows were wrapped", what, w)
			}
		}
		for _, r := range region {
			if g.Columns(r) >= size[0] {
				t.Fatalf("%s: the region's row %q reaches the width", what, r)
			}
		}
	}
}

// TestLiveFirstDrawOffTheFirstColumnStartsAFreshRow: where the cursor answered
// a column past the first, or no column, the first draw leaves the row the
// cursor stood on as it was, and the region starts below it.
func TestLiveFirstDrawOffTheFirstColumnStartsAFreshRow(t *testing.T) {
	f := liveFrame(60, 12)
	for _, c := range []struct {
		name     string
		row, col int
	}{{"answered column 9", 0, 9}, {"no answer", 0, 0}, {"answered row 3 column 9", 3, 9}} {
		v := vttest.New(t, 60, 12)
		fmt.Fprint(v, "typed ahead")
		live := NewLive(v)
		row, col := c.row, c.col
		if row > 0 {
			row, _ = v.Cursor()
		}
		live.AnchorAt(row, col)
		if err := live.Draw(f, nil, testRegion(f, 3)); err != nil {
			t.Fatal(err)
		}
		if lines := v.Lines(); len(lines) == 0 || lines[0] != "typed ahead" {
			t.Fatalf("%s: the person's text is gone: %q", c.name, lines)
		}
		stands(t, c.name, v, texts(f, testRegion(f, 3)), nil)
	}
	// At the first column the draw starts on the cursor's row, as before.
	v := vttest.New(t, 60, 12)
	live := NewLive(v)
	live.AnchorAt(0, 1)
	if err := live.Draw(f, nil, testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	if got := v.Lines(); !slices.Equal(got, texts(f, testRegion(f, 3))) {
		t.Fatalf("at the first column the region does not start on the cursor's row: %q", got)
	}
}

// TestLiveForgetDrawsAfreshBelowWhatTheShellWrote: after a suspend the shell
// writes below the region; Forget writes nothing, and the next draw stands
// below the shell's lines, leaving them and the old region as they were.
func TestLiveForgetDrawsAfreshBelowWhatTheShellWrote(t *testing.T) {
	f := liveFrame(60, 12)
	v := vttest.New(t, 60, 12)
	live := NewLive(v)
	if err := live.Draw(f, outcome(1), testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	writes := v.Writes()
	live.Forget()
	if v.Writes() != writes {
		t.Fatal("Forget wrote")
	}
	fmt.Fprint(v, "\r\n[1]+ Stopped  abcd drain --drive\r\n$ fg\r\n")
	if err := live.Draw(f, nil, testRegion(f, 3)); err != nil {
		t.Fatal(err)
	}
	lines := v.Lines()
	if !slices.Contains(lines, "$ fg") || !slices.Contains(lines, "[1]+ Stopped  abcd drain --drive") {
		t.Fatalf("the shell's lines are gone:\n%s", strings.Join(lines, "\n"))
	}
	region := texts(f, testRegion(f, 3))
	if !slices.Equal(lines[len(lines)-len(region):], region) {
		t.Fatalf("the region is not drawn afresh at the foot:\n%s", strings.Join(lines, "\n"))
	}
}
