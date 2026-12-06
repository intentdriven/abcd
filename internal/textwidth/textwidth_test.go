package textwidth

import (
	"strings"
	"testing"
)

// TestColumnsCountsWideRunesAsTwo pins the measure for text with no marks: East
// Asian wide and fullwidth runes take two columns, every other rune one, the
// ambiguous ones among them. How a mark counts is TestColumnsCountsAMarkAsNone's.
func TestColumnsCountsWideRunesAsTwo(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"Product Q2", 10},
		{"日本", 4},  // two wide runes
		{"ＡＢ", 4},  // two fullwidth runes
		{"é—★", 3}, // narrow and ambiguous runes count one each
		{"a日b", 4},
	}
	for _, c := range cases {
		if got := Columns(c.in); got != c.want {
			t.Errorf("Columns(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestColumnsCountsAMarkAsNone pins the rule of dcn-2612021739058762: a
// nonspacing or enclosing mark is drawn on the letter before it and takes no
// column of its own, so a row padded by a count of one per mark comes up
// short. The first two marks on a letter count none; a third and every one
// after it count one each, and so does a mark with no letter before it, so a
// run of marks is measured and cut like any other text. A combining mark that
// the East Asian table calls ambiguous is a mark first.
func TestColumnsCountsAMarkAsNone(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"é", 1},  // e and a combining acute
		{"é̂", 1}, // two marks on one letter
		{"é̂̃", 2},
		{"a" + strings.Repeat("́", 50), 49}, // one letter, two marks free, 48 counted
		{"1⃝", 1},                           // an enclosing circle
		{"̀", 1},                            // a mark with no letter before it
		{"a\ń", 3},                         // a line start leaves the mark no letter
		{"a\x1b́", 3},                       // so does a control
		{"café au lait", 12},
		{"日́", 2},
		{"é é", 3}, // each letter has its own two
	}
	for _, c := range cases {
		if got := Columns(c.in); got != c.want {
			t.Errorf("Columns(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestTheEmojiSelectorWidensAnEmojiBase: U+FE0F asks for an emoji's picture,
// which a terminal draws two columns wide, so after a base that can be an
// emoji (an Extended_Pictographic rune, or a keycap's digit, # or *) it counts
// the one column the base lacks. After a base already wide, or one that is no
// emoji, it is a mark like any other.
func TestTheEmojiSelectorWidensAnEmojiBase(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"❤️", 2},          // a heavy black heart as an emoji
		{"❤", 1},           // as text
		{"©️", 2},          // the copyright sign as an emoji
		{"1️⃣", 2},         // a keycap: the digit, the selector, the enclosing key
		{"#️", 2},          // a keycap base
		{"a️", 1},          // no emoji: the selector is a mark
		{"\U0001F600️", 2}, // already wide
		{"️", 1},           // no base
		{"❤️́", 2},         // the selector is the first of the two free marks
		{strings.Repeat("❤️", 20), 40},
	}
	for _, c := range cases {
		if got := Columns(c.in); got != c.want {
			t.Errorf("Columns(%q) = %d, want %d", c.in, got, c.want)
		}
	}
	if got := Fit("❤️❤️", 3, "…"); got != "❤️…" {
		t.Errorf("Fit = %q, want one emoji heart and the ellipsis", got)
	}
}

// TestARunOfMarksIsMeasuredAndCut: a title of one letter under 400,000 marks
// is not one column. Every cut in the package stops it at the room.
func TestARunOfMarksIsMeasuredAndCut(t *testing.T) {
	s := "x" + strings.Repeat("́", 400000)
	if got := Columns(s); got != 399999 {
		t.Errorf("Columns = %d, want 399999", got)
	}
	if got := WideColumns(s); got != 399999 {
		t.Errorf("WideColumns = %d, want 399999", got)
	}
	got := Fit(s, 40, "…")
	if Columns(got) > 40 || len(got) > 200 {
		t.Errorf("Fit at 40 gives %d columns in %d bytes", Columns(got), len(got))
	}
	head, cols := Measure{}.Take(s, 40)
	if cols > 40 || Columns(head) != cols || len(head) > 200 {
		t.Errorf("Take at 40 gives %d columns (counted %d) in %d bytes", Columns(head), cols, len(head))
	}
	pieces := Break(s, 40)
	for _, p := range pieces {
		if Columns(p) > 40 {
			t.Fatalf("Break gives a piece of %d columns", Columns(p))
		}
	}
	if len(pieces) < 400000/40 {
		t.Errorf("Break gives %d pieces, want the run laid over many", len(pieces))
	}
}

// TestFitWordsStepsBackToASpace: a title cut inside a word ends at the space
// before it when that space is near, and a clause's punctuation before the
// ellipsis goes with the blank; a cut that lands at a space, or a space too far
// back, cuts where it lands.
func TestFitWordsStepsBackToASpace(t *testing.T) {
	const s = "The renderer panics on an empty list"
	m := Measure{}
	for _, c := range []struct {
		s, ellipsis string
		limit       int
		want        string
	}{
		{s, "\u2026", 26, "The renderer panics on an\u2026"},
		{s, "\u2026", 30, "The renderer panics on an\u2026"}, // inside "empty": back to the space
		{s, "...", 26, "The renderer panics on..."},
		{"stalled, waiting on it", "\u2026", 9, "stalled\u2026"},
		{"supercalifragilistic", "\u2026", 8, "superca\u2026"}, // no space to go back to
		{s, "\u2026", 1, "\u2026"},
		{s, "...", 2, ""},
		{s, "\u2026", 80, s},
	} {
		if got := m.FitWords(c.s, c.limit, c.ellipsis); got != c.want {
			t.Errorf("FitWords(%q, %d, %q) = %q, want %q", c.s, c.limit, c.ellipsis, got, c.want)
		}
	}
}

// TestAWideMeasureCutsAndFillsByItsCount: under a Measure that counts ambiguous
// runes two, Take, Fit, FitWords and Greedy all count them two.
func TestAWideMeasureCutsAndFillsByItsCount(t *testing.T) {
	m := Measure{AmbiguousWide: true}
	if head, cols := m.Take("\u00e9\u00e9\u00e9", 5); head != "\u00e9\u00e9" || cols != 4 {
		t.Errorf("Take = %q, %d", head, cols)
	}
	if got := m.Fit("\u00e9\u00e9\u00e9\u00e9", 6, "..."); got != "\u00e9..." {
		t.Errorf("Fit = %q", got)
	}
	if got := m.FitWords("\u00e9\u00e9\u00e9\u00e9", 6, "..."); got != "\u00e9..." {
		t.Errorf("FitWords = %q", got)
	}
	got := m.Greedy([]string{"\u00e9\u00e9", "\u00e9\u00e9"}, 8)
	if want := []string{"\u00e9\u00e9", "\u00e9\u00e9"}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Greedy = %q, want %q", got, want)
	}
	if got := Greedy([]string{"\u00e9\u00e9", "\u00e9\u00e9"}, 8); len(got) != 1 {
		t.Errorf("the narrow Greedy = %q, want one line", got)
	}
}

// TestFitAndBreakKeepAMarkWithItsLetter: a cut lands after a letter's marks,
// never between the letter and them, since a mark takes no column.
func TestFitAndBreakKeepAMarkWithItsLetter(t *testing.T) {
	if got := Fit("café au lait", 5, "…"); got != "café…" {
		t.Errorf("Fit = %q, want the accent kept on its e", got)
	}
	got := Break("ééé", 2)
	if want := []string{"éé", "é"}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Break = %q, want %q", got, want)
	}
}

// TestThePictographicTableIsSortedAndDisjoint: emojiBase finds a rune by a
// binary search, which answers wrongly over rows out of order or overlapping.
func TestThePictographicTableIsSortedAndDisjoint(t *testing.T) {
	for i, r := range pictographic {
		if r.lo > r.hi {
			t.Errorf("row %d: %#x > %#x", i, r.lo, r.hi)
		}
		if i > 0 && r.lo <= pictographic[i-1].hi+1 {
			t.Errorf("row %d starts at %#x, not past row %d's end %#x and its next rune", i, r.lo, i-1, pictographic[i-1].hi)
		}
	}
	for _, c := range []struct {
		r    rune
		want bool
	}{
		{0x00A9, true}, {0x00AA, false}, {0x2764, true}, {0x1F600, true},
		{0x1FFFD, true}, {0x1FFFE, false}, {'a', false}, {'7', true}, {'#', true},
	} {
		if got := emojiBase(c.r); got != c.want {
			t.Errorf("emojiBase(%#x) = %v, want %v", c.r, got, c.want)
		}
	}
}

// TestWideColumnsCountsAnAmbiguousRuneAsTwo pins the measure for a terminal
// that draws East Asian ambiguous runes wide: such a rune takes two columns,
// a mark still none, and every other rune what Columns gives it.
func TestWideColumnsCountsAnAmbiguousRuneAsTwo(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"…", 2},
		{"·", 2},
		{"–", 2},
		{"é", 2}, // U+00E9 is ambiguous
		{"日本", 4},
		{"é", 1},
		{"̀", 1}, // a mark with no letter before it
		{"✓", 1}, // neutral
		{"❤️", 2},
	}
	for _, c := range cases {
		if got := WideColumns(c.in); got != c.want {
			t.Errorf("WideColumns(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestGreedyFillsEachLine pins the greedy fill the row estimate counts with:
// as many words as fit, a word wider than the limit alone on its line.
func TestGreedyFillsEachLine(t *testing.T) {
	cases := []struct {
		words []string
		limit int
		want  []string
	}{
		{strings.Fields("one two three four"), 14, []string{"one two three", "four"}},
		{strings.Fields("alpha supercalifragilistic beta"), 8, []string{"alpha", "supercalifragilistic", "beta"}},
		{nil, 10, nil},
	}
	for _, c := range cases {
		got := Greedy(c.words, c.limit)
		if strings.Join(got, "|") != strings.Join(c.want, "|") || len(got) != len(c.want) {
			t.Errorf("Greedy(%q, %d) = %q, want %q", c.words, c.limit, got, c.want)
		}
	}
}

// TestWrapIsBalanced pins the balanced wrap: the fewest lines the greedy fill
// needs, then the narrowest measure that keeps that count, so no last word is
// stranded. The banner's TestWrapWords holds the same behaviour at its seam.
func TestWrapIsBalanced(t *testing.T) {
	got := Wrap("one two three four", 14)
	want := []string{"one two", "three four"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Wrap = %q, want %q", got, want)
	}
	if got := Wrap("", 66); got != nil {
		t.Errorf("Wrap of empty text = %q, want nil", got)
	}
}

// TestHangKeepsSpacingAndBreaksAtSpaces pins the hanging wrap the status board
// lays its rows with (iss-2610031207397996): a line that fits comes back
// byte-identical, runs of spaces and a leading indent included; a longer one
// breaks only at a space, its first line at most first columns and every
// later line at most rest, with no blank carried to either side of a break.
func TestHangKeepsSpacingAndBreaksAtSpaces(t *testing.T) {
	cases := []struct {
		in          string
		first, rest int
		want        []string
	}{
		{"  git repo:   yes", 80, 76, []string{"  git repo:   yes"}},
		{"", 80, 76, []string{""}},
		{"      itd-5  The head  [next up]", 22, 16, []string{"      itd-5  The head", "[next up]"}},
		{"    receipts: 25 release receipts — the oldest", 28, 21, []string{"    receipts: 25 release", "receipts — the oldest"}},
		{"a  b", 2, 2, []string{"a", "b"}},
		{"word supercalifragilistic", 10, 6, []string{"word", "supercalifragilistic"}},
		{"日本 日本 日本", 9, 5, []string{"日本 日本", "日本"}},
	}
	for _, c := range cases {
		got := Hang(c.in, c.first, c.rest)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("Hang(%q, %d, %d) = %q, want %q", c.in, c.first, c.rest, got, c.want)
		}
	}
}

// TestFitCutsByDisplayWidth is A7's helper (spc-2610031844142274): a text that
// fits comes back unchanged; a longer one is cut by display width and ends in
// the ellipsis, never splitting a wide rune, the whole within the limit.
func TestFitCutsByDisplayWidth(t *testing.T) {
	cases := []struct {
		in, ellipsis string
		limit        int
		want         string
	}{
		{"short", "…", 10, "short"},
		{"exactly ten", "…", 11, "exactly ten"},
		{"a title that runs past", "…", 10, "a title t…"},
		{"a title that runs past", "...", 10, "a title..."},
		{"日本語の題名", "…", 7, "日本語…"},    // a cut that would split 語's second column keeps it whole
		{"日本語の題名", "…", 8, "日本語…"},    // 日本語 is 6 columns, the ellipsis 1, a fourth wide rune does not fit
		{"日本語の題名", "...", 7, "日本..."}, // 4 + 3
		{"anything", "…", 0, ""},
		{"trailing space before the cut", "…", 10, "trailing…"},
	}
	for _, c := range cases {
		got := Fit(c.in, c.limit, c.ellipsis)
		if got != c.want || Columns(got) > c.limit {
			t.Errorf("Fit(%q, %d, %q) = %q (%d columns), want %q", c.in, c.limit, c.ellipsis, got, Columns(got), c.want)
		}
	}
}

// TestBreakSplitsByDisplayWidth: a run of text wider than a line is split into
// pieces of at most limit columns, never splitting a wide rune.
func TestBreakSplitsByDisplayWidth(t *testing.T) {
	cases := []struct {
		in    string
		limit int
		want  []string
	}{
		{"fits", 10, []string{"fits"}},
		{"abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"日本語の", 5, []string{"日本", "語の"}},
		{"", 4, []string{""}},
	}
	for _, c := range cases {
		if got := Break(c.in, c.limit); strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("Break(%q, %d) = %q, want %q", c.in, c.limit, got, c.want)
		}
	}
}
