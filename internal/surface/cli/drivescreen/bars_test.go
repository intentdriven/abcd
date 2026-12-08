package drivescreen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
)

// The key bar and the status bar (spc-2611251805244246 step 7, "The card, the
// bars and the region"). The status bar is one reverse-video row: the state's
// mark, word and elapsed time, the counts, the yours count and the wall
// clock, filling the row's room and shedding from the middle when narrow. The
// key bar holds the keys it is handed and sheds from the left.

// barMoments are the fixture's models at each named moment, with the time of
// the latest thing each was handed, which the bars are drawn at.
func barMoments(t testing.TB) (names []string, models []*Model) {
	t.Helper()
	m := &Model{}
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			m.Apply(*s.Event)
		case s.State != nil:
			m.Set(*s.State)
		default:
			names = append(names, s.Moment)
			models = append(models, cloneForBars(m))
		}
	}
	return names, models
}

// cloneForBars is a copy of m deep enough for the bars and the closing
// summary, which read its state, its counts and its runs' outcomes: the next
// steps of the replay change the runs it shares.
func cloneForBars(m *Model) *Model {
	c := *m
	c.Runs = nil
	for _, r := range m.Runs {
		rc := *r
		rc.Stages = nil
		for _, s := range r.Stages {
			sc := *s
			sc.Rounds = nil
			for _, rd := range s.Rounds {
				rdc := *rd
				sc.Rounds = append(sc.Rounds, &rdc)
			}
			rc.Stages = append(rc.Stages, &sc)
		}
		c.Runs = append(c.Runs, &rc)
	}
	return &c
}

// barFrames are the frames a bar is drawn in at a width: the standard look
// under Unicode, high contrast, the ASCII glyphs, and colour off.
func barFrames(cols int) []Frame {
	return []Frame{
		{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16},
		{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16, Look: LookHighContrast},
		{Cols: cols, Rows: 24, Color: term.Ansi16},
		{Cols: cols, Rows: 24, UTF8: true},
	}
}

func TestStatusBarFillsTheRoomAtEveryWidth(t *testing.T) {
	names, models := barMoments(t)
	for i, m := range models {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range barFrames(cols) {
				bar := f.StatusBar(m, m.Last)
				if got := f.Width(bar); got != f.Room() {
					t.Fatalf("%s at %d %+v: the status bar takes %d columns, want %d: %q", names[i], cols, f, got, f.Room(), bar.text())
				}
				if r, ok := controlFree(bar.text()); !ok {
					t.Fatalf("%s at %d: the status bar holds %U", names[i], cols, r)
				}
				for _, s := range bar {
					if !s.Style.has(reverse) {
						t.Fatalf("%s at %d: the span %q is not in reverse video", names[i], cols, s.Text)
					}
				}
			}
		}
	}
}

// barModel is a drive of nine eligible issues 14 minutes into its state: one
// landed, one handed back and one in hand, as the intent draws it.
func barModel(word string, since, until time.Time) *Model {
	at := since.Add(-20 * time.Minute)
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindJudged, Eligible: 9})
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Title: "one"})
	m.Apply(Event{At: at.Add(time.Minute), Kind: KindLanded, Issue: "iss-1", PR: 1811})
	m.Apply(Event{At: at.Add(2 * time.Minute), Kind: KindHandedBack, Issue: "iss-2", Title: "two", Ask: "a decision"})
	m.Apply(Event{At: at.Add(3 * time.Minute), Kind: KindOpened, Issue: "iss-3", Run: "run-3", Lane: "lane-1", Title: "three"})
	m.Set(State{Word: word, Since: since, Until: until, On: "iss-3 implement", Written: since})
	return m
}

// The status bar the intent draws at 50 and at 80 columns.
func TestStatusBarIsTheIntentsAt50And80Columns(t *testing.T) {
	since := time.Date(2026, 12, 2, 9, 29, 0, 0, time.UTC)
	now := since.Add(14 * time.Minute)
	m := barModel("working", since, time.Time{})
	for _, c := range []struct {
		cols int
		want string
	}{
		{50, " ▸ working 14m   3/9   ! 1 yours            09:43"},
		{80, " ▸ working 14m   3/9 · 1 landed · 1 in hand · 6 queued   ! 1 yours        09:43"},
	} {
		f := Frame{Cols: c.cols, Rows: 24, UTF8: true, Color: term.Ansi16}
		if got := f.StatusBar(m, now).text(); got != c.want {
			t.Errorf("at %d columns the status bar is\n%q\nwant\n%q", c.cols, got, c.want)
		}
	}
	// A wait that names its end says when it resumes, beside the state.
	w := barModel("waiting", since.Add(5*time.Minute), time.Date(2026, 12, 2, 10, 14, 0, 0, time.UTC))
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	if got := f.StatusBar(w, since.Add(14*time.Minute)).text(); !strings.HasPrefix(got, " ⋯ waiting 9m · resumes about 10:14   3/9 · ") {
		t.Errorf("a wait's status bar is %q", got)
	}
}

// The state part is the state's word and elapsed time as loop.DriveLine
// composes them (Frame.StateLine), and the act where the state names one.
func TestStatusBarStatePartIsTheStateLine(t *testing.T) {
	since := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	now := since.Add(61 * time.Minute)
	f := Frame{Cols: 200, Rows: 24, UTF8: true, Color: term.Ansi16}
	for _, s := range []State{
		{Word: "working", Since: since},
		{Word: "stalled", Since: since},
		{Word: "stalled", Since: since, Do: "answer the question on iss-1"},
		{Word: "stopped", Since: since, Do: "abcd iss-1"},
		{Word: "stopped", Since: since},
	} {
		m := &Model{}
		m.Set(s)
		bar := f.StatusBar(m, now).text()
		line := f.StateLine(s, now)
		head := strings.SplitN(line, f.Sep(), 2)[0]
		want := " " + f.Glyph(s.Mark()) + " " + head
		if s.Do != "" {
			// With no on part, the line DriveLine composes is the state part
			// whole.
			want = " " + f.Glyph(s.Mark()) + " " + line
		}
		if !strings.HasPrefix(bar, want+"   ") {
			t.Errorf("%+v: the status bar is %q, want it to start %q", s, bar, want)
		}
		if strings.Contains(bar, "nothing to do") || strings.Contains(bar, "needs a look") {
			t.Errorf("%+v: the status bar names an act the state does not: %q", s, bar)
		}
	}
}

func TestStatusBarMarksEachState(t *testing.T) {
	f := Frame{Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16}
	now := time.Unix(3600, 0)
	for _, c := range []struct {
		s    State
		want Mark
	}{
		{State{Word: "working"}, MarkRunning},
		{State{Word: "waiting"}, MarkWaiting},
		{State{Word: "stalled"}, MarkYours},
		{State{Word: "stopped", Do: "abcd iss-1"}, MarkYours},
		{State{Word: "stopped"}, MarkDone},
	} {
		m := &Model{}
		m.Set(c.s)
		bar := f.StatusBar(m, now)
		if got := bar.text(); !strings.HasPrefix(got, " "+f.Glyph(c.want)+" "+c.s.Word) {
			t.Errorf("%s: the status bar is %q, want the %s mark", c.s.Word, got, c.want.Word())
		}
		if bar[1].Style.hue != marks[c.want].hue.hue {
			t.Errorf("%s: the mark is painted in %v", c.s.Word, bar[1].Style)
		}
	}
}

// barPieces are the parts of the status bar in the order it sheds them when
// narrow: the middle from its right, then the clock, then the wait's end.
var barPieces = []string{"queued", "in hand", "landed", "/", ":"}

func TestStatusBarShedsFromTheMiddleAndKeepsTheStateAndTheYoursCountLast(t *testing.T) {
	names, models := barMoments(t)
	for i, m := range models {
		c := m.Counts()
		for cols := MinWidth; cols <= 200; cols++ {
			f := Frame{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16}
			bar := f.StatusBar(m, m.Last).text()
			if !strings.HasPrefix(bar, " "+f.Glyph(m.State.Mark())+" ") {
				t.Fatalf("%s at %d: the status bar lost its mark: %q", names[i], cols, bar)
			}
			if c.Yours > 0 && !strings.Contains(bar, "! "+strconv.Itoa(c.Yours)+" yours") {
				t.Fatalf("%s at %d: the status bar lost the yours count: %q", names[i], cols, bar)
			}
			if c.Yours == 0 && strings.Contains(bar, "yours") {
				t.Fatalf("%s at %d: the status bar counts yours with none: %q", names[i], cols, bar)
			}
			// What sheds later stands wherever what sheds sooner does.
			middle := barMiddle(bar)
			for j, p := range barPieces {
				if !strings.Contains(middle, p) {
					continue
				}
				for _, later := range barPieces[j+1:] {
					if !strings.Contains(middle, later) {
						t.Fatalf("%s at %d: %q stands without %q: %q", names[i], cols, p, later, bar)
					}
				}
			}
			// The state stands whole wherever any of the middle or the clock
			// does.
			head := strings.SplitN(f.StateLine(m.State, m.Last), f.Sep(), 2)[0]
			standing := false
			for _, p := range barPieces {
				standing = standing || strings.Contains(middle, p)
			}
			if standing && !strings.Contains(bar, head) {
				t.Fatalf("%s at %d: the state is cut while %q stands: %q", names[i], cols, middle, bar)
			}
		}
		// At 200 columns nothing is shed.
		bar := Frame{Cols: 200, Rows: 24, UTF8: true}.StatusBar(m, m.Last).text()
		for _, p := range barPieces {
			if !strings.Contains(barMiddle(bar), p) {
				t.Errorf("%s at 200: %q is shed: %q", names[i], p, bar)
			}
		}
	}
}

// barMiddle is the status bar after its state part: the counts and the clock.
func barMiddle(bar string) string {
	_, after, ok := strings.Cut(strings.TrimPrefix(bar, " "), "   ")
	if !ok {
		return ""
	}
	return after
}

// The bars draw nothing in a plain frame, which has no region.
func TestBarsDrawNothingInAPlainFrame(t *testing.T) {
	m := barModel("working", time.Unix(0, 0), time.Time{})
	for _, f := range []Frame{{}, {Cols: 80, UTF8: true, Look: LookPlain}} {
		if l := f.StatusBar(m, time.Unix(60, 0)); l != nil {
			t.Errorf("%+v: a status bar %q", f, l.text())
		}
		if l := f.KeyBar([]Key{{"C-c", "stop"}}); l != nil {
			t.Errorf("%+v: a key bar %q", f, l.text())
		}
	}
}

// A state's words come from the loop and an act may name what an issue
// wrote: each is masked before it is measured.
func TestStatusBarMasksTheState(t *testing.T) {
	for _, h := range hostileTitles {
		m := &Model{}
		m.Set(State{Word: h, On: h, Do: h, Since: time.Unix(0, 0)})
		for _, f := range barFrames(50) {
			bar := f.StatusBar(m, time.Unix(60, 0))
			if r, ok := controlFree(bar.text()); !ok {
				t.Errorf("%q: the status bar holds %U", h, r)
			}
			if f.Width(bar) != f.Room() {
				t.Errorf("%q: the status bar takes %d columns", h, f.Width(bar))
			}
		}
	}
}

func TestKeyBarHoldsOnlyTheCellsItIsGivenAndShedsFromTheLeft(t *testing.T) {
	f := Frame{Cols: 50, Rows: 24, UTF8: true, Color: term.Ansi16}
	bar := f.KeyBar([]Key{{"C-c", "stop"}})
	if got := strings.TrimRight(bar.text(), " "); got != "C-c stop" {
		t.Errorf("the key bar is %q, want C-c stop", got)
	}
	if f.Width(bar) != f.Room() {
		t.Errorf("the key bar takes %d columns, want %d", f.Width(bar), f.Room())
	}
	for _, s := range bar {
		if !s.Style.has(reverse) {
			t.Errorf("the span %q is not in reverse video", s.Text)
		}
	}
	if !bar[0].Style.has(bold) {
		t.Error("the key is not bold")
	}
	if l := f.KeyBar(nil); l != nil {
		t.Errorf("a key bar with no keys is %q", l.text())
	}
	keys := []Key{{"a", "first key"}, {"b", "second key"}, {"q", "stop after this lane"}, {"C-c", "stop"}}
	prev := len(keys)
	for cols := 200; cols >= MinWidth; cols-- {
		f := Frame{Cols: cols, Rows: 24, UTF8: true}
		bar := f.KeyBar(keys)
		if f.Width(bar) != f.Room() {
			t.Fatalf("at %d the key bar takes %d columns", cols, f.Width(bar))
		}
		text := bar.text()
		n := 0
		for _, k := range keys {
			if strings.Contains(text, k.Key+" "+k.Does) {
				n++
			}
		}
		// The cells that stand are the rightmost ones, in order.
		var want []string
		for _, k := range keys[len(keys)-n:] {
			want = append(want, k.Key+" "+k.Does)
		}
		if n > 0 && strings.TrimRight(text, " ") != strings.Join(want, "   ") {
			t.Fatalf("at %d the key bar is %q, want %q", cols, text, strings.Join(want, "   "))
		}
		if n > prev {
			t.Fatalf("at %d a key came back: %q", cols, text)
		}
		prev = n
	}
	if prev != 1 {
		t.Errorf("at the narrowest width %d keys stand, want the last one", prev)
	}
}

// The status bar at each of the fixture's moments at 50, 80 and 120 columns,
// as text, read line by line before it is committed.
func TestStatusBarOfTheFixtureEqualsTheGolden(t *testing.T) {
	names, models := barMoments(t)
	var b strings.Builder
	for _, cols := range []int{50, 80, 120} {
		f := Frame{Cols: cols, Rows: 24, UTF8: true, Color: term.Ansi16}
		for i, m := range models {
			b.WriteString(names[i] + " " + strconv.Itoa(cols) + "\n" + f.StatusBar(m, m.Last).text() + "|\n")
		}
	}
	compareGolden(t, "testdata/bars.txt", b.String())
}

// compareGolden compares got with the golden file, rewriting it under -update.
func compareGolden(t *testing.T, golden, got string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to write it)", err)
	}
	if got == string(want) {
		return
	}
	// ABCD_DRIVE_GOT names a folder that takes what was drawn, to be read
	// before it is put in the golden's place by hand.
	if dir := os.Getenv("ABCD_DRIVE_GOT"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(golden)), []byte(got), 0o600); err != nil {
			t.Errorf("writing what was drawn: %v", err)
		}
	}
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
			t.Fatalf("%s line %d is\n%q\nwant\n%q", golden, i+1, g, w)
		}
	}
}

// TestStatusBarKeepsAManyDigitYoursCountWhole: however many issues are the
// person's, the count's digits stand whole at every width from 20, in every
// frame, the word "yours" given up first where the row cannot hold it.
func TestStatusBarKeepsAManyDigitYoursCountWhole(t *testing.T) {
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	for _, n := range []int{9, 12, 123, 1234} {
		m := &Model{}
		m.Apply(Event{At: at, Kind: KindJudged, Eligible: n})
		for i := 1; i <= n; i++ {
			m.Apply(Event{At: at.Add(time.Duration(i) * time.Second), Kind: KindHandedBack, Issue: "iss-" + strconv.Itoa(i), Ask: "a decision"})
		}
		m.Set(State{Word: "stalled", Since: at, Do: "answer the question the implementer asked about the folder", Written: at})
		digits := f0(n)
		for cols := MinWidth; cols <= 40; cols++ {
			for _, f := range barFrames(cols) {
				bar := f.StatusBar(m, at).text()
				if !strings.Contains(bar, f.Glyph(MarkYours)+" "+digits) {
					t.Fatalf("%d yours at %d %+v: the count is cut: %q", n, cols, f, bar)
				}
				if got := f.Columns(bar); got != f.Room() {
					t.Fatalf("%d yours at %d: the bar takes %d columns: %q", n, cols, got, bar)
				}
			}
		}
	}
}

// f0 is n in digits.
func f0(n int) string { return strconv.Itoa(n) }

// TestStatusBarTakesTheLoopsLineWhereTheSurfaceGivesIt: a state whose line the
// surface composed through the loop (State.Line) has that line as the bar's
// state part under the Unicode glyphs, masked, and StateLine's own under the
// ASCII ones, whose separators the loop's line does not use.
func TestStatusBarTakesTheLoopsLineWhereTheSurfaceGivesIt(t *testing.T) {
	since := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	now := since.Add(5 * time.Minute)
	s := State{Word: "working", Since: since, Written: since,
		Line: func(time.Time) string { return "working 5m · you: answer \x1b[2Jthe loop" }}
	m := &Model{}
	m.Set(s)
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	bar := f.StatusBar(m, now).text()
	if !strings.HasPrefix(bar, " ▸ working 5m   ") || strings.Contains(bar, "\x1b") {
		t.Errorf("the bar does not take the loop's line, masked: %q", bar)
	}
	m.State.Do = "answer the loop"
	if bar := f.StatusBar(m, now).text(); !strings.HasPrefix(bar, " ▸ working 5m · you: answer ?[2Jthe loop") {
		t.Errorf("the bar does not take the loop's act: %q", bar)
	}
	a := Frame{Cols: 120, Rows: 24, Color: term.Ansi16}
	if bar := a.StatusBar(m, now).text(); !strings.HasPrefix(bar, " > working 5m - you: answer ?[2Jthe loop") {
		t.Errorf("under the ASCII glyphs the bar is not the loop's line with the ASCII separator: %q", bar)
	}
}

// The inline keys and the look (spc-2611251808081374 step 4, "The inline keys
// and the look"): the key bar holds `q stop` and `? help` always, `y yours`
// only while something is the person's, and `n stop now` and `k keep going`
// while a stop after the lane in hand is set; the help window's table holds
// those and the rest. The status bar says which issue the drive stops after
// while a stop after the lane is set, and names the look for two seconds
// after it changes.

func keyNames(keys []Key) []string {
	var out []string
	for _, k := range keys {
		out = append(out, k.Key+" "+k.Does)
	}
	return out
}

func TestInlineKeysFollowTheViewsState(t *testing.T) {
	for _, c := range []struct {
		s    InlineState
		want []string
	}{
		{InlineState{}, []string{"? help", "q stop"}},
		{InlineState{Yours: true}, []string{"y yours", "? help", "q stop"}},
		{InlineState{StopAfter: true}, []string{"? help", "n stop now", "k keep going", "q stop"}},
		{InlineState{Yours: true, StopAfter: true}, []string{"y yours", "? help", "n stop now", "k keep going", "q stop"}},
	} {
		if got := keyNames(InlineKeys(c.s)); strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%+v: the inline keys are %q, want %q", c.s, got, c.want)
		}
	}
}

// The inline key bar fills the row's room at every width in every frame,
// keeps `q stop` at the narrowest, and is ASCII under the ASCII glyphs.
func TestInlineKeyBarFitsAndKeepsTheStopKeyAtEveryWidth(t *testing.T) {
	for _, s := range []InlineState{{}, {Yours: true}, {StopAfter: true}, {Yours: true, StopAfter: true}} {
		for cols := MinWidth; cols <= 200; cols++ {
			for _, f := range barFrames(cols) {
				bar := f.KeyBar(InlineKeys(s))
				if got := f.Width(bar); got != f.Room() {
					t.Fatalf("%+v at %d %+v: the key bar takes %d columns, want %d", s, cols, f, got, f.Room())
				}
				text := bar.text()
				if !strings.Contains(text, "q stop") {
					t.Fatalf("%+v at %d: the key bar lost q stop: %q", s, cols, text)
				}
				if f.ASCII() && !isASCII(text) {
					t.Fatalf("%+v at %d: the key bar under the ASCII glyphs is %q", s, cols, text)
				}
			}
		}
	}
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// The help window's table holds every key the bar can offer, the stop chord,
// and the keys the bar leaves to it, once each, all in ASCII.
func TestInlineHelpHoldsTheBarsKeysAndTheRest(t *testing.T) {
	help := InlineHelpKeys()
	seen := map[string]int{}
	for _, k := range help {
		seen[k.Key]++
		if !isASCII(k.Key+k.Does) || strings.TrimSpace(k.Does) == "" {
			t.Errorf("the help entry %q %q is not ASCII words", k.Key, k.Does)
		}
	}
	for _, k := range InlineKeys(InlineState{Yours: true, StopAfter: true}) {
		if seen[k.Key] == 0 {
			t.Errorf("the help table lacks the bar's key %q", k.Key)
		}
	}
	for _, key := range []string{"f", "a", "C-l", "C-z", "C-x C-c"} {
		if seen[key] == 0 {
			t.Errorf("the help table lacks %q", key)
		}
	}
	for key, n := range seen {
		if n > 1 {
			t.Errorf("the help table holds %q %d times", key, n)
		}
	}
	// The table is data: a caller changing what it was handed changes
	// nothing the next caller reads.
	help[0].Does = "changed"
	if InlineHelpKeys()[0].Does == "changed" {
		t.Error("InlineHelpKeys hands out its own table")
	}
}

func TestLookNextMovesThroughTheThree(t *testing.T) {
	for _, c := range []struct{ from, want Look }{
		{LookStandard, LookHighContrast},
		{LookHighContrast, LookPlain},
		{LookPlain, LookStandard},
	} {
		if got := c.from.Next(); got != c.want {
			t.Errorf("after %s comes %s, want %s", c.from, got, c.want)
		}
	}
}

// stopModel is a drive with a lane in hand on an issue whose id is long
// enough to be shortened, and the stop after the lane set where set is.
func stopModel(set bool) *Model {
	at := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{At: at, Kind: KindJudged, Eligible: 4})
	m.Apply(Event{At: at, Kind: KindHandedBack, Issue: "iss-2612050900005555", Title: "theirs", Ask: "a decision"})
	m.Apply(Event{At: at, Kind: KindOpened, Issue: "iss-2612050900001234", Run: "run-2612050900009999", Lane: "lane-1", Title: "in hand"})
	s := State{Word: "working", Since: at, On: "iss-2612050900001234 implement", Written: at}
	if set {
		s.StopAfter = &StopAfter{Source: "keys", At: at.Add(time.Minute)}
	}
	m.Set(s)
	return m
}

func TestStatusBarSaysWhichIssueTheDriveStopsAfter(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16}
	if got := f.StatusBar(stopModel(false), now).text(); strings.Contains(got, "stops after") {
		t.Errorf("with no stop set the status bar is %q", got)
	}
	got := f.StatusBar(stopModel(true), now).text()
	if !strings.HasPrefix(got, " ▸ working 14m · stops after 1234   ") {
		t.Errorf("with a stop after the lane set the status bar is %q", got)
	}
	if !strings.Contains(got, "! 1 yours") {
		t.Errorf("the stop after the lane hid the yours count: %q", got)
	}
	// Between lanes the stop is after the pass in hand: no issue to name.
	m := stopModel(true)
	m.Apply(Event{At: now, Kind: KindLanded, Issue: "iss-2612050900001234", PR: 7})
	if got := f.StatusBar(m, now).text(); !strings.Contains(got, "stops after this lane") {
		t.Errorf("between lanes with a stop set the status bar is %q", got)
	}
	// Under the ASCII glyphs the part is ASCII, with the ASCII separator.
	a := Frame{Cols: 120, Rows: 24, Color: term.Ansi16}
	if got := a.StatusBar(stopModel(true), now).text(); !strings.HasPrefix(got, " > working 14m - stops after 1234   ") || !isASCII(got) {
		t.Errorf("under the ASCII glyphs the status bar is %q", got)
	}
}

// The status bar names the look for two seconds after it changes, on the
// caller's clock, in place of the counts; before the change and from the two
// seconds on, it does not.
func TestStatusBarNamesTheLookForTwoSeconds(t *testing.T) {
	changed := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	m := stopModel(false)
	for _, look := range []Look{LookStandard, LookHighContrast} {
		f := Frame{Cols: 120, Rows: 24, UTF8: true, Color: term.Ansi16, Look: look}
		v := BarView{LookChanged: changed}
		for _, c := range []struct {
			at    time.Duration
			names bool
		}{
			{-time.Millisecond, false},
			{0, true},
			{time.Second, true},
			{LookShown - time.Millisecond, true},
			{LookShown, false},
			{time.Minute, false},
		} {
			got := f.StatusBarWith(m, changed.Add(c.at), v).text()
			names := strings.Contains(got, "look: "+look.String())
			if names != c.names {
				t.Errorf("%s at %s after the change: the status bar is %q, naming the look %v, want %v", look, c.at, got, names, c.names)
			}
			if names && strings.Contains(got, "queued") {
				t.Errorf("%s: the look's name stands beside the counts: %q", look, got)
			}
		}
		if got, want := f.StatusBarWith(m, changed, BarView{}).text(), f.StatusBar(m, changed).text(); got != want {
			t.Errorf("with no change of look the bar is %q, want StatusBar's %q", got, want)
		}
	}
}

// With the stop after the lane set and the look just changed, the status bar
// still fills the room at every width, in every frame, keeps its mark and
// the yours count, and draws nothing a terminal would act on.
func TestStatusBarWithAStopAndALookFillsTheRoomAtEveryWidth(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	m := stopModel(true)
	for cols := MinWidth; cols <= 200; cols++ {
		for _, f := range barFrames(cols) {
			for _, v := range []BarView{{}, {LookChanged: now}} {
				bar := f.StatusBarWith(m, now, v)
				if got := f.Width(bar); got != f.Room() {
					t.Fatalf("at %d %+v: the status bar takes %d columns, want %d: %q", cols, f, got, f.Room(), bar.text())
				}
				text := bar.text()
				if !strings.HasPrefix(text, " "+f.Glyph(MarkRunning)+" ") {
					t.Fatalf("at %d: the status bar lost its mark: %q", cols, text)
				}
				if !strings.Contains(text, f.Glyph(MarkYours)+" 1") {
					t.Fatalf("at %d: the status bar lost the yours count: %q", cols, text)
				}
				if r, ok := controlFree(text); !ok {
					t.Fatalf("at %d: the status bar holds %U", cols, r)
				}
				if f.ASCII() && !isASCII(text) {
					t.Fatalf("at %d: under the ASCII glyphs the status bar is %q", cols, text)
				}
			}
		}
	}
}

// The issue the drive stops after is named by its short id, masked.
func TestStatusBarMasksTheIssueItStopsAfter(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{At: now, Kind: KindOpened, Issue: "iss-\x1b[2J‮1234", Run: "run-1", Lane: "lane-1"})
	m.Set(State{Word: "working", Since: now, StopAfter: &StopAfter{Source: "keys", At: now}})
	for _, f := range barFrames(120) {
		bar := f.StatusBar(m, now)
		checkLines(t, "a hostile issue stopped after", f, []Line{bar})
		if !strings.Contains(bar.text(), "stops after ") {
			t.Errorf("%+v: the status bar is %q", f, bar.text())
		}
	}
}

// The state value carries the stop after the lane under the stored state's
// JSON name, and a state without one reads as none.
func TestStateReadsTheStopAfterTheLane(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"state":"working","stop_after":{"source":"keys","at":"2026-12-05T09:17:00Z"}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.StopAfter == nil || s.StopAfter.Source != "keys" || !s.StopAfter.At.Equal(time.Date(2026, 12, 5, 9, 17, 0, 0, time.UTC)) {
		t.Errorf("the stop after the lane read as %+v", s.StopAfter)
	}
	var none State
	if err := json.Unmarshal([]byte(`{"state":"working"}`), &none); err != nil {
		t.Fatal(err)
	}
	if none.StopAfter != nil {
		t.Errorf("a state with no stop read as %+v", none.StopAfter)
	}
}

// Where the loop's own line carries the stop after the lane (loop.DriveLine
// names it with its source and time), the status bar says it once, in its
// own short form.
func TestStatusBarSaysTheStopOnceBesideTheLoopsLine(t *testing.T) {
	now := time.Date(2026, 12, 5, 9, 14, 0, 0, time.UTC)
	m := stopModel(true)
	s := m.State
	s.Line = func(time.Time) string {
		return "working 14m · stops after this lane, set at the keys 09:17 · you: nothing to do"
	}
	m.Set(s)
	for _, f := range barFrames(160) {
		got := f.StatusBar(m, now).text()
		if n := strings.Count(got, "stops after"); n != 1 || !strings.Contains(got, "stops after 1234") {
			t.Errorf("%+v: the status bar says the stop %d times: %q", f, n, got)
		}
	}
}

// TestBeforeTheFirstLaneTheStatusBarNamesTheStage: with no lane opened the bar
// shows no bare 0/0 and no nought counts, and names the stage: the drain judging
// the issues it counted, while the drive works (iss-2612071558445690).
func TestBeforeTheFirstLaneTheStatusBarNamesTheStage(t *testing.T) {
	since := time.Date(2026, 12, 7, 15, 58, 0, 0, time.UTC)
	m := &Model{}
	m.Apply(Event{At: since, Kind: KindJudged, Eligible: 988})
	m.Set(State{Word: "working", Since: since, Written: since})
	f := Frame{Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16}
	got := f.StatusBar(m, since.Add(2*time.Minute)).text()
	if !strings.Contains(got, "judging 988 issues") || strings.Contains(got, "0/") || strings.Contains(got, "0 landed") {
		t.Errorf("before the first lane the bar reads %q", got)
	}
}

// TestTheStatusBarNamesTheStartsCountUntilAJudgement: before any judgement the bar
// names the count the header named, and with none known, the stage alone; a wait
// before the first lane names no stage it is not in.
func TestTheStatusBarNamesTheStartsCountUntilAJudgement(t *testing.T) {
	since := time.Date(2026, 12, 7, 15, 58, 0, 0, time.UTC)
	f := Frame{Cols: 80, Rows: 24, UTF8: true, Color: term.Ansi16}
	for _, c := range []struct {
		word       string
		candidates int
		want       string
	}{
		{"working", 988, "judging 988 issues"},
		{"working", 1, "judging 1 issue"},
		{"working", 0, "judging the issues"},
		{"waiting", 988, "no lanes yet"},
	} {
		m := &Model{Candidates: c.candidates}
		m.Set(State{Word: c.word, Since: since, Written: since})
		if got := f.StatusBar(m, since.Add(time.Minute)).text(); !strings.Contains(got, c.want) || strings.Contains(got, "0/0") {
			t.Errorf("%s with %d candidates: the bar reads %q, want %q", c.word, c.candidates, got, c.want)
		}
	}
}
