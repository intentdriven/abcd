package drivescreen

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// Measuring, cutting and wrapping (spc-2611251805244246, "Measuring, looks and
// ids"; dcn-2612021739058762): a line never wraps because the drive cuts it
// before it is written, and text the drive did not write is masked before it
// is measured.

// The frames a line is drawn in: Unicode glyphs; a locale of ASCII alone; a
// UTF-8 locale on a terminal that draws ambiguous runes wide.
var (
	uni   = Frame{Cols: 80, UTF8: true}
	ascii = Frame{Cols: 80}
	amb   = Frame{Cols: 80, UTF8: true, AmbiguousWide: true}
)

func TestColumnsIsTheOneWidthRule(t *testing.T) {
	for _, c := range []struct {
		f    Frame
		s    string
		want int
	}{
		{uni, "", 0},
		{uni, "abc", 3},
		{uni, "…", 1},
		{uni, "·", 1},
		{uni, "é", 1},
		{uni, "é", 1},
		{uni, "日本", 4},
		{uni, "✓ ✗ ↻ ⋯ ▸ ! ◦ –", 15},
		// Under the ASCII glyphs an ambiguous rune counts two.
		{amb, "…", 2},
		{amb, "é", 2},
		{amb, "é", 1},
		{amb, "日本", 4},
		{ascii, "·", 2},
	} {
		if got := c.f.Columns(c.s); got != c.want {
			t.Errorf("%+v: Columns(%q) = %d, want %d", c.f, c.s, got, c.want)
		}
	}
	// Under the Unicode glyphs the frame measures exactly as the repository's
	// one rule does.
	for _, s := range cutSamples {
		if uni.Columns(s) != textwidth.Columns(s) {
			t.Errorf("Columns(%q) = %d, textwidth says %d", s, uni.Columns(s), textwidth.Columns(s))
		}
	}
}

// cutSamples are lines a drive cuts: its own words, a title of wide runes, a
// mix of both, accents written as marks, and a line with spaces where the cut
// may land.
var cutSamples = []string{
	"wait 30s: the implementer of 0103 did not run",
	"The renderer panics on an empty list",
	"描画器が空のリストでパニックする描画器が空のリスト",
	"a 日本 b 語 c 描画 d",
	"stalled 2h44m · on outage: 0101 did not move",
	"café déjà vu, résumé · naı̈ve",
	"x",
}

func TestCutNeverReturnsALineWiderThanAsked(t *testing.T) {
	for _, f := range []Frame{uni, ascii, amb} {
		for _, s := range cutSamples {
			for width := 0; width <= 60; width++ {
				if got := f.Cut(s, width); f.Columns(got) > width {
					t.Errorf("%+v: Cut(%q, %d) = %q, %d columns", f, s, width, got, f.Columns(got))
				}
			}
		}
	}
}

func TestCutEndsACutLineWithTheEllipsis(t *testing.T) {
	const s = "The renderer panics on an empty list"
	for _, c := range []struct {
		f     Frame
		width int
		want  string
	}{
		{uni, 26, "The renderer panics on an…"},
		{ascii, 26, "The renderer panics on..."},
		// The cut lands inside "empty": it moves back to the space before it.
		{uni, 30, "The renderer panics on an…"},
		{uni, 2, "T…"},
		{ascii, 2, ".."},
		{ascii, 1, "."},
		{uni, 1, "…"}, // the Unicode ellipsis fits one column alone
	} {
		if got := c.f.Cut(s, c.width); got != c.want {
			t.Errorf("%+v: Cut(%q, %d) = %q, want %q", c.f, s, c.width, got, c.want)
		}
	}
	for _, f := range []Frame{uni, ascii, amb} {
		for _, s := range cutSamples {
			for width := 3; width < f.Columns(f.Mask(s)); width++ {
				if got := f.Cut(s, width); !strings.HasSuffix(got, f.Ellipsis()) {
					t.Errorf("%+v: Cut(%q, %d) = %q does not end with %q", f, s, width, got, f.Ellipsis())
				}
			}
		}
	}
}

func TestCutLeavesALineThatFitsAlone(t *testing.T) {
	for _, s := range cutSamples {
		if got := uni.Cut(s, uni.Columns(s)); got != s {
			t.Errorf("Cut(%q, its own width) = %q", s, got)
		}
		if got := uni.Cut(s, uni.Columns(s)+10); got != s {
			t.Errorf("Cut(%q, more than its width) = %q", s, got)
		}
	}
}

func TestACutKeepsAMarkOnItsLetter(t *testing.T) {
	if got := uni.Cut("résumé of the run", 8); got != "résumé…" {
		t.Errorf("Cut = %q, want the accents kept on their letters", got)
	}
}

// hostileTitles are titles an issue may carry: an erase-screen code, a cursor
// move, a zero-width run, a bidirectional override, a C1 control, a title of
// wide runes and a line break.
var hostileTitles = []string{
	"\x1b[2J\x1b[Hthe screen is gone",
	"up\x1b[5A\rover the region",
	"zero​​​​width⁠joined",
	"‮esrever ni daer",
	"a C1 \u009b31m control",
	"描画器が空のリストでパニックする描画器が空のリストでパニックする",
	"line\nbreak and separator",
}

// controlFree reports the first rune of s a terminal would act on or hide: one
// below 0x20, DEL, a C1 control, a bidirectional override, a zero-width rune
// or a line separator.
func controlFree(s string) (rune, bool) {
	for _, r := range s {
		switch {
		case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f:
			return r, false
		case r == 0x200b, r == 0x2060, r == 0x202e, r == 0x2028:
			return r, false
		}
	}
	return 0, true
}

func TestAHostileTitleIsMaskedBeforeItIsMeasured(t *testing.T) {
	for _, width := range []int{20, 50, 80, 120} {
		for _, f := range []Frame{{Cols: width, UTF8: true}, {Cols: width}, {Cols: width, UTF8: true, AmbiguousWide: true}} {
			for _, s := range hostileTitles {
				got := f.Fit(s)
				if r, ok := controlFree(got); !ok {
					t.Errorf("%+v: Fit(%q) = %q carries %U", f, s, got, r)
				}
				if f.Columns(got) >= width {
					t.Errorf("%+v: Fit(%q) = %q takes %d columns", f, s, got, f.Columns(got))
				}
				if r, ok := controlFree(f.Cut(s, width/2)); !ok {
					t.Errorf("%+v: Cut(%q) carries %U", f, s, r)
				}
			}
		}
	}
	// Measured raw, the four zero-width runes would count and push the title
	// past the room or be drawn as nothing; masked first, each is one '?' and
	// the title fits whole.
	title := "abcdefghijklmno" + strings.Repeat("​", 4)
	if got := (Frame{Cols: 20, UTF8: true}).Fit(title); got != "abcdefghijklmno????" {
		t.Errorf("the title is measured after it is masked: %q", got)
	}
	// Plain output is never cut, and still masked.
	if got := (Frame{}).Fit(hostileTitles[0]); got != "?[2J?[Hthe screen is gone" {
		t.Errorf("plain output masks and does not cut: %q", got)
	}
}

func TestAFewMarksOnALetterTakeNoColumn(t *testing.T) {
	letter := "a\u0301\u0302"
	if got := uni.Columns(letter); got != 1 {
		t.Errorf("Columns = %d, want 1", got)
	}
	title := letter + " title"
	if got := (Frame{Cols: 20, UTF8: true}).Fit(title); got != title {
		t.Errorf("a title of seven columns is cut: %q", got)
	}
}

// TestARunOfMarksIsCutAtTheRoom: a title of one letter under 400,000 marks is
// measured, so every cut stops it at the room in a handful of bytes, on every
// glyph set (dcn-2612021739058762).
func TestARunOfMarksIsCutAtTheRoom(t *testing.T) {
	s := "x" + strings.Repeat("\u0301", 400000)
	for _, f := range []Frame{{Cols: 50, UTF8: true}, {Cols: 50, UTF8: true, AmbiguousWide: true}} {
		for _, c := range []struct {
			got   string
			width int
		}{{f.Cut(s, 40), 40}, {f.Fit(s), f.Room()}} {
			if n := f.Columns(c.got); n > c.width || len(c.got) > 200 {
				t.Errorf("%+v: a cut to %d takes %d columns in %d bytes", f, c.width, n, len(c.got))
			}
		}
		head, cols := f.take(s, 40)
		if cols > 40 || len(head) > 200 {
			t.Errorf("%+v: take gives %d columns in %d bytes", f, cols, len(head))
		}
		line := f.FitLine(Line{{"x", Bold}, {s, Style{}}}, 40)
		if f.Width(line) > 40 || len(line.text()) > 200 {
			t.Errorf("%+v: FitLine gives %d columns in %d bytes", f, f.Width(line), len(line.text()))
		}
	}
	// A title that starts with a mark has no letter to draw it on, so the mark
	// takes a column of its own.
	if got := uni.Columns("\u20dd title"); got != 7 {
		t.Errorf("a leading mark counts %d columns with its title, want 7", got)
	}
}

func TestAnAmbiguousRuneOfForeignTextCountsTwoUnderTheASCIIGlyphs(t *testing.T) {
	// A UTF-8 locale on a terminal that draws ambiguous runes wide keeps the
	// runes and counts each as two.
	if got := amb.Cut("éééé", 6); got != "é..." {
		t.Errorf("amb: Cut = %q, want one two-column é and the ASCII ellipsis", got)
	}
	if got := uni.Cut("éééé", 6); got != "éééé" {
		t.Errorf("uni: Cut = %q, want the four one-column é whole", got)
	}
	// A locale of ASCII alone draws each rune past ASCII as '?'.
	if got := ascii.Cut("éééé", 6); got != "????" {
		t.Errorf("ascii: Cut = %q, want each é masked", got)
	}
}

func TestTheWrapBreaksOnlyAtSpaces(t *testing.T) {
	const s = "a reboot, a logout or a crash ends the drive, and nothing starts it again"
	for width := 8; width <= 80; width++ {
		lines := uni.Wrap(s, width)
		for _, l := range lines {
			if uni.Columns(l) > width {
				t.Errorf("width %d: a line of %d columns: %q", width, uni.Columns(l), l)
			}
			if l != strings.TrimSpace(l) || l == "" {
				t.Errorf("width %d: a line with a blank at an end: %q", width, l)
			}
		}
		if got := strings.Join(lines, " "); got != s {
			t.Errorf("width %d: the words are not the text's, unsplit:\n%q\n%q", width, got, s)
		}
	}
}

func TestAWordLongerThanTheRoomStandsOnALineOfItsOwn(t *testing.T) {
	got := uni.Wrap("to carry on, type abcd-drain--drive--until-2026-12-09T14:30:00Z now", 12)
	want := []string{"to carry on,", "type", "abcd-drain--drive--until-2026-12-09T14:30:00Z", "now"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Wrap = %q, want %q", got, want)
	}
}

func TestTheWrapMasksWhatItIsGiven(t *testing.T) {
	for _, l := range uni.Wrap("a title \x1b[2J with ​ codes", 10) {
		if r, ok := controlFree(l); !ok {
			t.Errorf("a wrapped line carries %U: %q", r, l)
		}
	}
}

func TestPadFillsToTheWidth(t *testing.T) {
	for _, c := range []struct {
		s     string
		width int
		want  string
	}{
		{"ab", 5, "ab   "},
		{"日本", 5, "日本 "},
		{"abcdef", 3, "abcdef"},
	} {
		if got := uni.Pad(c.s, c.width); got != c.want {
			t.Errorf("Pad(%q, %d) = %q, want %q", c.s, c.width, got, c.want)
		}
	}
}

func TestTwoIdsSharingTheirLastFourDigitsGetShortFormsThatDiffer(t *testing.T) {
	const a, b, c = "iss-2609300000000103", "iss-2611180712440103", "iss-2609300000000101"
	var ids IDs
	ids.Add(a)
	if got := uni.ShortID(&ids, a); got != "0103" {
		t.Errorf("an id alone reads as its last four digits: %q", got)
	}
	ids.Add(b)
	ids.Add(c)
	ids.Add(a)
	sa, sb, sc := uni.ShortID(&ids, a), uni.ShortID(&ids, b), uni.ShortID(&ids, c)
	if sa == sb {
		t.Fatalf("two ids sharing 0103 read the same: %q", sa)
	}
	if sa != "00103" || sb != "40103" || sc != "0101" {
		t.Errorf("each is lengthened to the shortest ending that differs: %q %q %q", sa, sb, sc)
	}
	// A run's id and an issue's with the same digits have no ending that
	// tells them apart, so both read whole.
	const run = "run-2609300000000103"
	ids.Add(run)
	if got := uni.ShortID(&ids, run); got != run {
		t.Errorf("a run's id sharing an issue's digits reads whole: %q", got)
	}
	if got := (Frame{}).ShortID(&ids, c); got != c {
		t.Errorf("plain output keeps an id whole: %q", got)
	}
	if got := uni.ShortID(&ids, "itd-50"); got != "itd-50" {
		t.Errorf("an id of four digits or fewer is not shortened: %q", got)
	}
}

func TestThreeIdsSharingFiveDigitsGetSix(t *testing.T) {
	all := []string{"iss-2611180712510103", "iss-2611180712610103", "iss-2611180712710103"}
	var ids IDs
	for _, id := range all {
		ids.Add(id)
	}
	for i, want := range []string{"510103", "610103", "710103"} {
		if got := uni.ShortID(&ids, all[i]); got != want {
			t.Errorf("ShortID(%s) = %q, want %q", all[i], got, want)
		}
	}
}

func TestElapsedReadsSecondsMinutesOrHoursAndMinutes(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{-time.Minute, "0s"},
		{0, "0s"},
		{42 * time.Second, "42s"},
		{59*time.Second + 600*time.Millisecond, "1m"},
		{5*time.Minute + 59*time.Second, "5m"},
		{time.Hour, "1h00m"},
		{2*time.Hour + 44*time.Minute + 10*time.Second, "2h44m"},
	} {
		if got := Elapsed(c.d); got != c.want {
			t.Errorf("Elapsed(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestAClockIsLocalAtATerminalAndUTCInPlainOutput(t *testing.T) {
	zone := time.FixedZone("here", 2*3600)
	at := time.Date(2026, 12, 2, 9, 30, 0, 0, zone)
	if got := uni.Clock(at); got != "09:30" {
		t.Errorf("at a terminal: %q", got)
	}
	if got := (Frame{}).Clock(at); got != "2026-12-02T07:30:00Z" {
		t.Errorf("in plain output: %q", got)
	}
}

// TestAnASCIILocaleWritesNoByteAboveASCII: where the locale is not UTF-8,
// text the drive did not write reaches the terminal with each rune past ASCII
// as '?', so a terminal of 8-bit codes reads no byte of it as a control (0x9B
// is one), and every glyph the drive writes is ASCII, so Columns counts each
// line exactly.
func TestAnASCIILocaleWritesNoByteAboveASCII(t *testing.T) {
	const issue = "iss-2609300000000101"
	foreign := "é 日本 \u009b2J é … █ · é"
	var ids IDs
	ids.Add(issue)
	for _, cols := range []int{80, 30, 10, 0} {
		for _, look := range []Look{LookStandard, LookHighContrast, LookPlain} {
			f := Frame{Cols: cols, Look: look, Color: term.Ansi16}
			lines := []string{f.Fit(foreign), f.Cut(foreign, 12), f.ShortID(&ids, issue), f.Pad(f.Fit(foreign), 40)}
			lines = append(lines, f.Wrap(foreign, 6)...)
			l := Line{{f.Spinner(3), Bold}, {f.Sep(), Dim}, {foreign, Style{}}, {f.Ellipsis(), Style{}}}
			for _, m := range allMarks() {
				l = append(l, f.MarkSpans(m)...)
			}
			lines = append(lines, f.Paint(l), f.Paint(f.FitLine(l, 20)))
			for _, s := range lines {
				for i := 0; i < len(s); i++ {
					if s[i] >= 0x80 {
						t.Errorf("%+v: a byte %#x past ASCII in %q", f, s[i], s)
						break
					}
				}
				if plain := stripSGR(s); f.Columns(plain) != len(plain) {
					t.Errorf("%+v: Columns counts %d for %d ASCII columns: %q", f, f.Columns(plain), len(plain), plain)
				}
			}
		}
	}
}
