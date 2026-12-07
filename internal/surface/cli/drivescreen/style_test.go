package drivescreen

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// Looks and colour (spc-2611251805244246, criteria 4b to 4d): each look paints
// each style with the codes it should and no other, colour is a second channel
// and never the only one, and the plain look writes no escape byte.

// sgrRE matches the one escape Paint writes: a select-graphic-rendition code.
var sgrRE = regexp.MustCompile("\x1b\\[([0-9;]*)m")

// stripSGR is s with every SGR code removed.
func stripSGR(s string) string { return sgrRE.ReplaceAllString(s, "") }

// sgrParams are every parameter of every SGR code in s.
func sgrParams(s string) []int {
	var out []int
	for _, m := range sgrRE.FindAllStringSubmatch(s, -1) {
		for _, p := range strings.Split(m[1], ";") {
			n, err := strconv.Atoi(p)
			if err != nil {
				continue
			}
			out = append(out, n)
		}
	}
	return out
}

// allStyles is every hue with every set of attributes.
func allStyles() []Style {
	var out []Style
	for h := noHue; int(h) < len(hueColour); h++ {
		for a := attrs(0); a < 1<<5; a++ {
			out = append(out, Style{hue: h, attrs: a})
		}
	}
	return out
}

func TestParseLookTakesTheThreeWordsAlone(t *testing.T) {
	for _, l := range []Look{LookStandard, LookHighContrast, LookPlain} {
		got, ok := ParseLook(l.String())
		if !ok || got != l {
			t.Errorf("ParseLook(%q) = %v, %v", l.String(), got, ok)
		}
	}
	if got := strings.Join(LookNames(), " "); got != "standard high-contrast plain" {
		t.Errorf("LookNames = %q", got)
	}
	for _, s := range []string{"", "High-Contrast", "high contrast", "plain ", "contrast", "mono"} {
		if _, ok := ParseLook(s); ok {
			t.Errorf("ParseLook(%q) took it", s)
		}
	}
}

func TestEachLookPaintsEachStyleWithItsCodes(t *testing.T) {
	std := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	hc := Frame{Cols: 80, UTF8: true, Color: term.TrueColor, Look: LookHighContrast}
	mono := Frame{Cols: 80, UTF8: true, Color: term.Mono}
	monoHC := Frame{Cols: 80, UTF8: true, Color: term.Mono, Look: LookHighContrast}
	plain := Frame{Cols: 80, UTF8: true, Color: term.Ansi16, Look: LookPlain}
	for _, c := range []struct {
		name  string
		f     Frame
		style Style
		want  string
	}{
		{"std none", std, Style{}, "x"},
		{"std bold", std, Bold, "\x1b[0;1mx\x1b[0m"},
		{"std dim", std, Dim, "\x1b[0;2mx\x1b[0m"},
		{"std bold drops dim", std, Bold.And(Dim), "\x1b[0;1mx\x1b[0m"},
		{"std reverse", std, Reverse, "\x1b[0;7mx\x1b[0m"},
		{"std strong is plain weight", std, Strong, "x"},
		{"std green", std, Green, "\x1b[0;32mx\x1b[0m"},
		{"std red", std, Red, "\x1b[0;31mx\x1b[0m"},
		{"std yellow", std, Yellow, "\x1b[0;33mx\x1b[0m"},
		{"std cyan", std, Cyan, "\x1b[0;36mx\x1b[0m"},
		{"std magenta", std, Magenta, "\x1b[0;35mx\x1b[0m"},
		{"std mark", std, MarkDone.Style(), "\x1b[0;1;32mx\x1b[0m"},
		{"std bar", std, Reverse.And(Bold, Cyan), "\x1b[0;1;7;36mx\x1b[0m"},
		{"the last hue named wins", std, Yellow.And(Cyan), "\x1b[0;36mx\x1b[0m"},
		{"the zero style", std, Style{}, "x"},
		{"hc dim is normal", hc, Dim, "x"},
		{"hc strong is bold", hc, Strong, "\x1b[0;1mx\x1b[0m"},
		{"hc green is bright", hc, Green, "\x1b[0;92mx\x1b[0m"},
		{"hc magenta is bright", hc, Magenta, "\x1b[0;95mx\x1b[0m"},
		{"hc mark", hc, MarkFailed.Style(), "\x1b[0;1;91mx\x1b[0m"},
		{"mono green", mono, Green, "x"},
		{"mono mark", mono, MarkRunning.Style(), "\x1b[0;1mx\x1b[0m"},
		{"mono bar keeps reverse", mono, Reverse.And(Cyan), "\x1b[0;7mx\x1b[0m"},
		{"mono dim", mono, Dim, "\x1b[0;2mx\x1b[0m"},
		{"mono hc mark", monoHC, MarkYours.Style(), "\x1b[0;1mx\x1b[0m"},
		{"plain bar", plain, Reverse.And(Bold, Cyan), "x"},
	} {
		if got := c.f.Paint(Line{{"x", c.style}}); got != c.want {
			t.Errorf("%s: Paint = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestHighContrastWritesNoDimCode(t *testing.T) {
	for _, mode := range []term.ColorMode{term.Mono, term.Ansi16, term.TrueColor} {
		f := Frame{Cols: 80, UTF8: true, Color: mode, Look: LookHighContrast}
		for _, s := range allStyles() {
			for _, p := range sgrParams(f.Paint(Line{{"x", s}})) {
				if p == 2 {
					t.Errorf("colour %v: style %+v paints dim", mode, s)
				}
			}
		}
	}
}

func TestThePlainLookWritesNoEscapeByte(t *testing.T) {
	for _, mode := range []term.ColorMode{term.Mono, term.Ansi16, term.TrueColor} {
		for _, utf8 := range []bool{false, true} {
			f := Frame{Cols: 80, UTF8: utf8, Color: mode, Look: LookPlain}
			for _, s := range allStyles() {
				if got := f.Paint(Line{{"x", s}, {"\x1b[2J", s}, {"y", Style{}}}); strings.ContainsRune(got, 0x1b) {
					t.Errorf("colour %v: style %+v writes an escape: %q", mode, s, got)
				}
			}
		}
	}
}

// TestColourOffWritesNoColourCode (criterion 4b): NO_COLOR resolves the rung to
// term.Mono, and then no look writes a colour code; bold, dim and reverse video
// stay, so a bar is still a bar.
func TestColourOffWritesNoColourCode(t *testing.T) {
	for _, look := range []Look{LookStandard, LookHighContrast, LookPlain} {
		f := Frame{Cols: 80, UTF8: true, Color: term.Mono, Look: look}
		for _, s := range allStyles() {
			for _, p := range sgrParams(f.Paint(Line{{"x", s}})) {
				if (p >= 30 && p <= 37) || (p >= 90 && p <= 97) {
					t.Errorf("look %v: style %+v paints colour %d", look, s, p)
				}
			}
		}
	}
}

func TestPaintResetsAtEachChangeAndAtTheEnd(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	got := f.Paint(Line{{"a", Bold}, {"b", Bold}, {"", Red}, {"c", Style{}}, {"d", Green}})
	if want := "\x1b[0;1mab\x1b[0mc\x1b[0;32md\x1b[0m"; got != want {
		t.Errorf("Paint = %q, want %q", got, want)
	}
}

func TestPaintMasksEverySpan(t *testing.T) {
	f := Frame{Cols: 80, UTF8: true, Color: term.Ansi16}
	for _, s := range hostileTitles {
		got := stripSGR(f.Paint(Line{{s, Bold.And(Red)}, {s, Style{}}}))
		if r, ok := controlFree(got); !ok {
			t.Errorf("Paint(%q) leaves %U once its own codes are taken out: %q", s, r, got)
		}
	}
}

// frames are every look under every glyph set, colour on and off.
func frames() []Frame {
	var out []Frame
	for _, look := range []Look{LookStandard, LookHighContrast, LookPlain} {
		for _, utf8 := range []bool{false, true} {
			for _, wide := range []bool{false, true} {
				for _, mode := range []term.ColorMode{term.Mono, term.Ansi16} {
					out = append(out, Frame{Cols: 80, Look: look, UTF8: utf8, AmbiguousWide: wide, Color: mode})
				}
			}
		}
	}
	return out
}

// TestEveryTwoStatesDifferWithColourStripped (criterion 4d): every state is a
// mark and a word in the same place, so with colour and every attribute
// stripped no two states read alike, and no state is drawn dim.
func TestEveryTwoStatesDifferWithColourStripped(t *testing.T) {
	for _, f := range frames() {
		seen := map[string]Mark{}
		for _, m := range allMarks() {
			drawn := stripSGR(f.Paint(f.MarkSpans(m)))
			if prev, ok := seen[drawn]; ok {
				t.Errorf("%+v: %s and %s both read %q", f, prev.Word(), m.Word(), drawn)
			}
			seen[drawn] = m
			for _, s := range f.MarkSpans(m) {
				if s.Style.has(dim) {
					t.Errorf("%+v: the state %s is drawn dim", f, m.Word())
				}
			}
		}
		for _, a := range allMarks() {
			for _, b := range allMarks() {
				if a >= b {
					continue
				}
				if a.Word() == b.Word() {
					t.Errorf("%s and %s share a word", a.Word(), b.Word())
				}
				if f.Glyph(a) == f.Glyph(b) && !f.Wordy() {
					t.Errorf("%+v: %s and %s share the glyph %q and no word tells them apart", f, a.Word(), b.Word(), f.Glyph(a))
				}
			}
		}
	}
}

func TestHighContrastAndPlainPutAWordBesideEveryMark(t *testing.T) {
	for _, f := range frames() {
		if f.Look == LookStandard {
			continue
		}
		for _, m := range allMarks() {
			if got := f.MarkSpans(m).text(); got != f.Glyph(m)+" "+m.Word() {
				t.Errorf("%+v: %s reads %q", f, m.Word(), got)
			}
		}
	}
	// The standard look under the Unicode glyphs draws the glyph alone.
	if got := uni.MarkSpans(MarkDone).text(); got != "✓" {
		t.Errorf("standard: %q", got)
	}
}

// TestEveryGlyphTheDriveWritesIsOneColumnUnderEitherRule
// (dcn-2612021739058762): under the Unicode glyphs each mark, the ellipsis,
// the separator's dot and each spinner frame is one column as the repository
// counts it; under the ASCII glyphs every one is ASCII, one column however a
// terminal draws ambiguous runes.
func TestEveryGlyphTheDriveWritesIsOneColumnUnderEitherRule(t *testing.T) {
	for _, f := range frames() {
		glyphs := []string{f.Ellipsis(), f.Sep()}
		for _, m := range allMarks() {
			glyphs = append(glyphs, f.Glyph(m))
		}
		for n := 0; n < len(spinner); n++ {
			glyphs = append(glyphs, f.Spinner(n))
		}
		for _, g := range glyphs {
			if f.ASCII() {
				for i := 0; i < len(g); i++ {
					if g[i] >= 0x80 {
						t.Errorf("%+v: the ASCII glyph %q is not ASCII", f, g)
					}
				}
				continue
			}
			for _, r := range g {
				if r != ' ' && textwidth.Columns(string(r)) != 1 {
					t.Errorf("%+v: the glyph %q takes %d columns", f, string(r), textwidth.Columns(string(r)))
				}
			}
		}
	}
}

func TestTheASCIIGlyphsAreTakenWhereTheRulingSays(t *testing.T) {
	for _, c := range []struct {
		f    Frame
		want bool
	}{
		{Frame{Cols: 80, UTF8: true}, false},
		{Frame{Cols: 80, UTF8: true, Look: LookHighContrast}, false},
		{Frame{Cols: 80}, true},
		{Frame{Cols: 80, UTF8: true, Look: LookPlain}, true},
		{Frame{Cols: 80, UTF8: true, AmbiguousWide: true}, true},
	} {
		if got := c.f.ASCII(); got != c.want {
			t.Errorf("%+v: ASCII = %v, want %v", c.f, got, c.want)
		}
	}
	if got := uni.Spinner(0); got == uni.Glyph(MarkRunning) {
		t.Errorf("a Unicode frame at a terminal animates: %q", got)
	}
	if got := uni.Spinner(-1); got == "" {
		t.Errorf("a negative frame draws nothing")
	}
	for _, f := range []Frame{ascii, amb, {UTF8: true}, {Cols: 80, UTF8: true, Look: LookPlain}} {
		if f.Animates() || f.Spinner(3) != f.Glyph(MarkRunning) {
			t.Errorf("%+v: a frame with no spinner draws %q", f, f.Spinner(3))
		}
	}
}

func TestFitLineCutsInTheStyleOfTheSpanItCuts(t *testing.T) {
	l := Line{{"✓", Bold.And(Green)}, {" ", Style{}}, {"The renderer panics on an empty list", Dim}, {" 31m", Yellow}}
	for _, f := range []Frame{uni, ascii, amb} {
		for width := 0; width <= 50; width++ {
			got := f.FitLine(l, width)
			if w := f.Width(got); w > width {
				t.Errorf("%+v: FitLine at %d is %d columns: %q", f, width, w, got.text())
			}
			if width >= f.Width(l) {
				if got.text() != f.Mask(l.text()) {
					t.Errorf("%+v: a line that fits at %d is changed: %q", f, width, got.text())
				}
				continue
			}
			if width > 0 && !strings.HasSuffix(f.Ellipsis(), got[len(got)-1].Text) {
				t.Errorf("%+v: a cut line at %d ends %q", f, width, got[len(got)-1].Text)
			}
			if p := f.PadLine(l, width, Reverse); f.Width(p) != width {
				t.Errorf("%+v: PadLine at %d is %d columns", f, width, f.Width(p))
			}
		}
	}
	got := uni.FitLine(l, 12)
	if want := (Line{{"✓", Bold.And(Green)}, {" ", Style{}}, {"The rende", Dim}, {"…", Dim}}); !equalLines(got, want) {
		t.Errorf("FitLine = %+v, want %+v", got, want)
	}
}

// TestFitLineDropsTheBlankBeforeACutAtASpansStart: where the cut lands at the
// start of a span, the blank ending the span before it does not stand before
// the ellipsis.
func TestFitLineDropsTheBlankBeforeACutAtASpansStart(t *testing.T) {
	got := ascii.FitLine(Line{{"abcd ", Bold}, {"efghij", Red}}, 8)
	want := Line{{"abcd", Bold}, {"...", Red}}
	if !equalLines(got, want) {
		t.Errorf("FitLine = %+v, want %+v", got, want)
	}
	got = ascii.FitLine(Line{{"ab", Bold}, {"  ", Style{}}, {"efghij", Red}}, 7)
	want = Line{{"ab", Bold}, {"...", Red}}
	if !equalLines(got, want) {
		t.Errorf("FitLine over a span of blanks = %+v, want %+v", got, want)
	}
}

func equalLines(a, b Line) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// allMarks are every state the drive draws.
func allMarks() []Mark {
	out := make([]Mark, markCount)
	for i := range out {
		out[i] = Mark(i)
	}
	return out
}
