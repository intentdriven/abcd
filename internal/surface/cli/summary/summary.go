// Package summary is the CLI's one summary renderer: a command's plain output
// as a title block, a few short warnings, facts (a count, then its noun),
// headline counts with a tree of groups under them, and the one command to
// run next. The drain dry run below shows the layout (chosen in Design labs,
// Drain dry-run, R3):
//
//	(empty line)
//	  abcd drain dry run
//	(empty line)
//	  ! This copy lacks release v0.19.0
//	    git fetch --tags
//	(empty line)
//	  ✓ Can fix     971
//	    60% of open issues
//	  ✗ Cannot fix  649
//	    40% of open issues
//	     ├─ Notes and ideas        332
//	     │  abcd capture promote <id>
//	     └─ Not ready yet            6
//	        abcd capture remedy <id>
//	(empty line)
//	  Run abcd drain --drive
//
// The table under the title and the warnings is drawn in one order, each
// block after an empty line when one comes before it: the facts (each with
// its tree), the headlines (each with its tree), the rows of a list, and a
// bare group verb's sub-verbs (Verbs: a tree at the margin, a label and its
// grey command per row). The body, text that is not a count (a record's text
// and its link, a state), follows the table and fits within it, or is the
// table when nothing counts. The Run line is last.
//
// The rules it holds every caller to:
//
//   - One number per line, and the number is the key. A fact, a headline and
//     a group row each carry exactly one count (Count); the model has no field
//     for a second, so no line can say two numbers. A fact is drawn count
//     first, "16,378 commits"; the tree and its headlines keep the label left
//     and the count right-aligned, the trees under every headline sharing
//     one count column. A headline's share ("(13%)") is the count's, drawn
//     grey beside it, not a second number. Every count is grouped by
//     thousands.
//   - Context goes on its own grey line under the line it qualifies, never
//     beside a value. A fact, a headline, a group row, a warning, a body line
//     and the Run line each take one optional sub-line (Sub), a command or
//     context drawn the same way: grey, under the row's text, with the tree's
//     continuation on a row. The title's grey mode ("dry run") is the one
//     thing drawn beside text.
//   - At most 52 columns (MaxWidth) whatever the window, a narrower window
//     narrowing it further, and no line wider than the table under it (the
//     facts, the headlines, the rows and the trees with their sub-lines): the
//     body and the Run line's sub-line are fitted within the table's width. A
//     text too long is cut with an ellipsis, never wrapped, so callers write
//     short text.
//   - The title line (its name and grey mode) and each warning (its "!" text
//     and its grey line) are drawn whole, past the width if they must be: a
//     summary that cannot say what it is, or what it could not check, says
//     nothing. Callers keep both a few words long.
//   - Only the Run line opens with its word at the margin: any other text
//     drawn there whose first word is that word (a record's title, a
//     decision, a value) is drawn in quotes, so it never reads as the command
//     to run next.
//   - A command is never cut, since a command cut short does not run: the Run
//     line's command, a sub-verb's command, and a sub-line that is a command
//     (its first word is a program the summaries name: abcd, git, make, gh or
//     go) are drawn whole, past the width if they must be. So are a link's
//     URL on its grey line and a body line marked Whole (a path): either cut
//     short leads nowhere.
//
// It is pure: it takes a typed Model and a Frame (the window's width, the
// colour rung, the locale, whether links are drawn) and returns lines, so
// every layout is a golden test; the front door reads the Frame
// (internal/surface/cli summaryFrame). Every string from the model passes
// termsafe before it is measured, and is painted through the one palette
// (term.Role), so a pipe, NO_COLOR and TERM=dumb get the same text with no
// escape byte. Without a UTF-8 locale the marks, tree glyphs, middle dot,
// dashes and ellipsis fall back to ASCII in the same columns.
package summary

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// Mark is a headline's or a fact's glyph and colour role.
type Mark int

const (
	// MarkNone draws a blank in the mark's column, the label unpainted.
	MarkNone Mark = iota
	// MarkPositive is ✓ (ASCII +) in the positive role: what can go ahead.
	MarkPositive
	// MarkNegative is ✗ (ASCII x) in the negative role: what is blocked.
	MarkNegative
	// MarkDanger is ✗ (ASCII x) in the danger role: what a gate refuses.
	MarkDanger
	// MarkWarning is ! in the warning role: what is advisory.
	MarkWarning
	// MarkActive is ● (ASCII *) in the positive role: what is in progress.
	MarkActive
)

// Title is the line every adopting command opens with: its name ("abcd
// drain") in the title role and, when set, its mode or sub-verb ("dry run")
// after it in the mode role.
type Title struct {
	Name string
	Mode string
}

// Warning is one short warning, a few words ("This copy lacks release
// v0.19.0"), and its optional grey sub-line, the command that clears it.
// Context are grey lines between the two that qualify the warning; Notes are
// grey lines after the command, each a few words.
type Warning struct {
	Text    string
	Context []string
	Sub     string
	Notes   []string
}

// Fact is one number that is the key: drawn as "<count> <noun>", the count
// bold and first ("16,378 commits"), with its optional grey sub-line beneath,
// its source or context ("From git, conventions and abcd's record"), and the
// groups it breaks into, drawn as a tree under it ("1,617 open issues" over
// its severities).
//
// When any fact in a model carries a Mark, the facts are drawn as columns: a
// mark column, the counts right-aligned in one column, two spaces, the noun,
// and each sub-line under its noun ("  ✓   40  ready to build"). Value, when
// set, is drawn in the count's place: a word that is the key ("auto
// facilitator"), for a fact whose value is not a number.
type Fact struct {
	Mark   Mark
	Count  int
	Value  string
	Noun   string
	Sub    string
	Groups []Group
}

// Group is one row of a headline's or a fact's tree: its label, its one
// count, and its optional grey sub-line (the command that clears it, or
// context). A group counting nothing is left out.
type Group struct {
	Label string
	Count int
	Sub   string
}

// Headline is one top-level count: its mark, label and one count, its
// optional grey sub-line, and the groups it breaks into; a headline counting
// nothing draws no tree.
//
// Share, when set, is the count's share of a total ("13%"), drawn in grey
// beside the count in brackets: it is the count's, not a second number.
type Headline struct {
	Mark   Mark
	Label  string
	Count  int
	Share  string
	Sub    string
	Groups []Group
}

// Run is the last line, the one command to run next, with an optional grey
// sub-line under the command ("details: abcd drain --list"); an empty Command
// draws no Run line.
type Run struct {
	Command string
	Sub     string
}

// Verb is one row of a bare group verb's sub-verb tree, for a group with no
// state of its own to show: a short label saying what the sub-verb does, and
// the one command that does it, drawn grey beneath. It counts nothing.
type Verb struct {
	Label   string
	Command string
}

// Row is one record in a list: its id, which is acted on, an optional short
// kind in a column of its own ("major"), one short field cut at a word with
// an ellipsis to the width, and an optional tail after it, markers the field
// is cut to make room for ("[blocked-by iss-1] [uncommitted]"); a tail too
// wide even alone takes the field's place and is cut itself. An optional Sub
// is the record's own text under the field, cut at a word to the width and
// painted in the record-text role, never as a command, whatever it says.
type Row struct {
	ID   string
	Kind string
	Text string
	Tail string
	Sub  string
}

// Line is one line of a body: Text, cut at a word with an ellipsis to the
// width, after Lead in bold (" · " between them when both are set: a state
// and its qualifier, "Open · minor"), and its optional grey sub-line beneath.
// A Line with neither Lead nor Text is an empty line.
//
// Link, when set, makes Text a hyperlink to that URL, drawn underlined: an
// OSC 8 terminal hyperlink when the frame draws links (stdout is a terminal
// painted in colour), and otherwise the words alone with the URL whole on the
// grey line beneath, unless Sub already holds a line of its own. Whole draws
// Text uncut, for a path: cut short, it leads nowhere.
type Line struct {
	Lead string
	Text string
	Link string
	Sub  string
	// Indent is how many columns past the margin the line starts, for a
	// continuation that sits under an earlier line's text. The renderer lays
	// it, so the caller's text carries no leading blanks.
	Indent int
	Whole  bool
}

// Model is what a summary says. The table is Facts, Headlines, Rows and
// Verbs, drawn in that order with an empty line between two blocks that are
// both set; Body follows it and Run closes.
type Model struct {
	// Title opens the output under an empty line, then another empty line;
	// with no Name the output opens with the empty line alone.
	Title Title
	// Warnings are drawn after the title block, at most a few, then an empty
	// line.
	Warnings []Warning
	// Facts open the table.
	Facts []Fact
	// Headlines follow the facts, each with its tree.
	Headlines []Headline
	// Rows are a list of records, one short row each (a filter or --list
	// asked for them): drawn after the headlines, the ids in one column.
	Rows []Row
	// Verbs are drawn last in the table: a tree at the margin, one label and
	// its grey command per row.
	Verbs []Verb
	// Body is text that is not a count, drawn after the table with an empty
	// line between: a record's text and its link, a state, the newest entry.
	// With no table above it, the body is the table the other lines fit in.
	Body []Line
	Run  Run
}

// Frame is where the summary is drawn.
type Frame struct {
	// Width is the window's columns; zero or less is unknown. A summary is
	// drawn at most MaxWidth wide whatever the window.
	Width int
	// Mode is the colour rung; Mono paints nothing.
	Mode term.ColorMode
	// ASCII draws the glyphs without a UTF-8 locale (term.UTF8Locale false).
	ASCII bool
	// Links draws a Line's Link as an OSC 8 hyperlink: set only when stdout is
	// a terminal, which may follow it, and even then drawn only in a frame
	// that paints (Mode not Mono); a pipe or a mono terminal gets the URL as
	// text.
	Links bool
}

// The layout's fixed measures.
const (
	// MaxWidth is the widest a summary is drawn: a wider window draws what 52
	// columns do, and a narrower one narrows it. A listing drawn beside a
	// summary keeps to it as well.
	MaxWidth = 52
	margin   = "  "
	// subIndent is where a headline's or a warning's sub-line starts: under
	// its text, past the mark and its space.
	subIndent = "    "
	// treeIndent is where a tree's glyphs start: under the headline label's
	// second column.
	treeIndent = "     "
	// runLead is the Run line's word and space, which its sub-line sits past.
	runLead = "Run "
	// headGap separates the headline labels from their counts; treeGap the
	// tree's labels from its counts, narrowed to minGap before a label is cut.
	headGap = 2
	treeGap = 4
	minGap  = 2
	// factTreeEdge is the column a fact's tree ends its counts at, at least:
	// the list form's breakdown (Design labs, CLI output), whose short labels
	// would otherwise draw their counts hard against them.
	factTreeEdge = 35
)

// glyphs is one locale's set of drawn marks.
type glyphs struct {
	pos, neg, active, warn, branch, last, pipe, ellipsis, open, close string
}

var (
	utf8Glyphs  = glyphs{pos: "✓", neg: "✗", active: "●", warn: "!", branch: "├─", last: "└─", pipe: "│", ellipsis: "…", open: "\u201c", close: "\u201d"}
	asciiGlyphs = glyphs{pos: "+", neg: "x", active: "*", warn: "!", branch: "|-", last: "`-", pipe: "|", ellipsis: "...", open: `"`, close: `"`}
	// asciiText replaces the punctuation a label or sub-line may carry that a
	// terminal without a UTF-8 locale cannot draw.
	asciiText = strings.NewReplacer("·", "-", "—", "-", "–", "-", "…", "...", "\u2018", "'", "\u2019", "'", "\u201c", `"`, "\u201d", `"`, "↗", "^")
	// sgr matches one colour sequence or one OSC 8 hyperlink sequence, the
	// only escapes the renderer composes: every string from the model has
	// passed termsafe, which masks ESC, and a link's URL is masked by linkSafe.
	sgr = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;;[^\x1b]*\x1b\\\\")
	// commandWords are the programs a summary's sub-lines name: a sub-line
	// whose first word is one of them is a command, drawn whole.
	commandWords = []string{"abcd", "git", "make", "gh", "go"}
)

// isCommand reports whether s, a sub-line, is a command: its first word is
// one of commandWords and something follows it.
func isCommand(s string) bool {
	first, rest, ok := strings.Cut(s, " ")
	return ok && rest != "" && slices.Contains(commandWords, first)
}

// drawer holds one render's frame and the width it draws within.
type drawer struct {
	f     Frame
	g     glyphs
	width int
}

// text is s made safe to draw: masked by termsafe, and in ASCII the
// punctuation replaced.
func (d drawer) text(s string) string {
	s = termsafe.SanitizeLine(s)
	if d.f.ASCII {
		s = asciiText.Replace(s)
	}
	return s
}

// atMargin is s, text that opens a line at the margin, quoted when its first
// word is the Run line's: only the Run line itself starts there with that
// word, so a record's title, a decision or any other text drawn at the margin
// never reads as the command to run next.
func (d drawer) atMargin(s string) string {
	if !opensWithRunWord(s) {
		return s
	}
	return d.g.open + s + d.g.close
}

// wholeAtMargin is s, text drawn whole that opens a line at the margin,
// prepared as text drawn whole and quoted as atMargin quotes it. The quotes
// are decided on s as given, before a rune between the word's letters is
// drawn as a mark.
func (d drawer) wholeAtMargin(s string) string {
	if !opensWithRunWord(s) {
		return drawnWhole(s)
	}
	return d.g.open + drawnWhole(s) + d.g.close
}

// AtMargin is s, already termsafe, as a listing drawn outside a model (a
// --show location, a name to act on) writes it after the two-space margin:
// quoted when its first word is the Run line's, as Render quotes such text,
// so no listing line reads as the command to run next.
func AtMargin(s string, f Frame) string {
	d := drawer{f: f, g: utf8Glyphs}
	if f.ASCII {
		d.g = asciiGlyphs
	}
	return d.wholeAtMargin(s)
}

// Field is s, one value from a record that a caller writes whole into a line
// outside a model, between words of its own: its ASCII spaces at both ends
// cut, so it never adds a blank to a blank its caller wrote, quoted when its
// first word is the Run line's, and prepared as the renderer prepares text it
// draws whole. Wherever a terminal wraps the line, no row opens with blank
// cells and that word.
func Field(s string, f Frame) string {
	d := drawer{f: f, g: utf8Glyphs}
	if f.ASCII {
		d.g = asciiGlyphs
	}
	return d.wholeAtMargin(strings.Trim(s, " "))
}

// drawnWhole is s, text drawn whole, with every rune that could open a
// wrapped row with blank cells drawn as a question mark, as termsafe draws a
// rune it masks. Text drawn whole may run past the window, where the
// terminal wraps it, so in it only an ASCII space draws as a blank, and
// never two in a row:
//   - a rune that draws as a blank other than the ASCII space (any other
//     separator, the braille blank, a Hangul filler, the musical null
//     notehead, an Egyptian hieroglyph blank) is always a mark, and so are a private-use rune and an
//     unassigned one, which leave a space after them one that follows a
//     space if they follow one;
//   - a space that follows a space is a mark;
//   - a rune that draws nothing (a nonspacing or enclosing mark, a format
//     rune, a variation selector) that follows a space is a mark, and a space
//     after it is still one that follows a space.
//
// A single space between words is kept.
func drawnWhole(s string) string {
	var b strings.Builder
	afterSpace, changed := false, false
	for _, r := range s {
		switch {
		case r != ' ' && drawsBlank(r):
			b.WriteByte('?')
			changed, afterSpace = true, false
		case r == ' ' && afterSpace, afterSpace && drawsNothing(r), unicode.Is(unicode.Co, r), unassigned(r):
			b.WriteByte('?')
			changed = true
		case r == ' ':
			b.WriteByte(' ')
			afterSpace = true
		default:
			b.WriteRune(r)
			afterSpace = false
		}
	}
	if !changed {
		return s
	}
	return b.String()
}

// drawsBlank reports whether r draws as a blank cell: an ASCII space, a
// Unicode separator, the braille blank, a Hangul filler, the musical null
// notehead or an Egyptian hieroglyph blank.
func drawsBlank(r rune) bool {
	switch r {
	case ' ', '\u2800', '\u3164', '\u115f', '\u1160', '\uffa0', '\U0001d159', '\U00013441', '\U00013442':
		return true
	}
	return unicode.Is(unicode.Z, r)
}

// drawsNothing reports whether r may draw as nothing at all: a nonspacing or
// enclosing mark, a format rune, a variation selector, or a Hangul vowel or
// final jamo, which joins the syllable before it (U+1160, the vowel filler,
// draws a blank and is drawsBlank's).
func drawsNothing(r rune) bool {
	switch {
	case r >= 0xfe00 && r <= 0xfe0f, r >= 0xe0100 && r <= 0xe01ef, r >= 0x180b && r <= 0x180f:
		return true
	case r >= 0x1161 && r <= 0x11ff, r >= 0xd7b0 && r <= 0xd7ff:
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf)
}

// unassigned reports whether no Unicode category assigns r. Go's table for
// the other category C holds the unassigned runes too, so its assigned
// subcategories are named one by one.
func unassigned(r rune) bool {
	return !unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S, unicode.Z,
		unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs)
}

// atMarginFit is atMargin for text cut to limit columns by fit: the text is
// cut to leave room for the quotes, so the closing quote is never cut.
func (d drawer) atMarginFit(s string, limit int, fit func(string, int) string) string {
	if !opensWithRunWord(s) {
		return fit(s, limit)
	}
	return d.quotedFit(s, limit, fit)
}

// quotedFit is s cut to limit columns by fit inside the quotes.
func (d drawer) quotedFit(s string, limit int, fit func(string, int) string) string {
	quotes := textwidth.Columns(d.g.open + d.g.close)
	// With no room for a rune between the quotes, the cut leaves at most an
	// ellipsis, which cannot spell the word.
	if limit <= quotes {
		return fit(s, limit)
	}
	return d.g.open + fit(s, limit-quotes) + d.g.close
}

// opensWithRunWord reports whether s, past any leading runes that are not
// ASCII letters or digits, opens with the Run line's word in any ASCII case,
// with any runes outside ASCII between its letters stepped over, standing as
// a word: the rune after it is absent or not an ASCII letter or digit.
// The rule is positive, so no rune that draws as a blank cell, a space of
// any kind included, hides the word, and quoting a harmless "Run-" costs
// only two quote marks. It is the one place the summary decides whether
// text opens with that word. Look-alike letters (Cyrillic, Greek) are out
// of scope: they draw visibly, and colour paints the real Run line in its
// own roles.
func opensWithRunWord(s string) bool {
	word := strings.TrimSpace(runLead)
	i := strings.IndexFunc(s, isASCIIAlnum)
	if i < 0 {
		return false
	}
	rest := s[i:]
	for j := 0; j < len(word); j++ {
		if j > 0 {
			rest = pastNonASCII(rest)
		}
		if rest == "" || asciiLower(rest[0]) != asciiLower(word[j]) {
			return false
		}
		rest = rest[1:]
	}
	return rest == "" || !isASCIIAlnum(rune(rest[0]))
}

// OpensAsRunLine reports whether s draws in the shape of the summary's Run
// line: blank cells, two at least, then the Run line's word, its first
// letter the first rune past the blanks. A rune that draws nothing adds no
// cell. It is for text a caller keeps as written, such as a unified diff
// that must still apply, where only a line in that shape is drawn as
// AtMargin draws it.
func OpensAsRunLine(s string) bool {
	cells := 0
	for i, r := range s {
		switch {
		case drawsNothing(r):
		case drawsBlank(r):
			cells += textwidth.Columns(string(r))
		default:
			return cells >= 2 && isASCIIAlnum(r) && opensWithRunWord(s[i:])
		}
	}
	return false
}

// pastNonASCII is s past its leading runes outside ASCII, an invalid byte
// counted as one: between the word's letters opensWithRunWord steps over
// them, since any rune that can draw as nothing lies outside ASCII.
func pastNonASCII(s string) string {
	for s != "" && s[0] >= utf8.RuneSelf {
		_, n := utf8.DecodeRuneInString(s)
		s = s[n:]
	}
	return s
}

// isASCIIAlnum reports whether r is an ASCII letter or digit.
func isASCIIAlnum(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// asciiLower is b in lower case when it is an ASCII capital, else b.
func asciiLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

// fit cuts s to limit columns with the locale's ellipsis.
func (d drawer) fit(s string, limit int) string {
	return textwidth.Fit(s, max(limit, 0), d.g.ellipsis)
}

func (d drawer) paint(r term.Role, s string) string { return d.f.Mode.Paint(r, s) }

// sub is a grey sub-line under a row whose text starts at lead's width: lead
// (the tree's columns, painted as the tree, or blanks) then s fitted to the
// width left, or whole when s is a command.
func (d drawer) sub(lead, s string) string {
	// Prepared before it is fitted, so the fit measures what is drawn; the
	// quotes are decided on the text as given.
	raw := d.text(s)
	switch s = drawnWhole(raw); {
	case lead == margin && opensWithRunWord(raw):
		s = d.quotedFit(s, d.width-textwidth.Columns(lead), d.fit)
	case !isCommand(s):
		s = d.fit(s, d.width-textwidth.Columns(lead))
	}
	return d.grey(lead, s)
}

// grey is s, already fitted or deliberately whole, as a grey line past lead;
// whole, it is prepared as text drawn whole is.
func (d drawer) grey(lead, s string) string {
	if s = drawnWhole(s); s == "" {
		return ""
	}
	bare := strings.TrimRight(lead, " ")
	return d.paint(term.RoleTree, bare) + strings.Repeat(" ", len(lead)-len(bare)) + d.paint(term.RoleCommand, s)
}

// Render draws m in frame f, top to bottom: the title block, the warnings,
// the table (facts, headlines, rows, verbs), the body, and the Run line.
func Render(m Model, f Frame) []string {
	d := drawer{f: f, g: utf8Glyphs, width: MaxWidth}
	if f.ASCII {
		d.g = asciiGlyphs
	}
	if f.Width > 0 {
		d.width = min(f.Width, MaxWidth)
	}
	// The table is laid out first, within the width; every other line is then
	// fitted within the table's own width, so none is wider than the block
	// under it.
	var table []string
	for _, block := range [][]string{d.facts(m.Facts), d.headlines(m.Headlines), d.rows(m.Rows), d.verbs(m.Verbs)} {
		if len(block) == 0 {
			continue
		}
		if len(table) > 0 {
			table = append(table, "")
		}
		table = append(table, block...)
	}
	// A body under a table fits within it, as a footer does; a body with no
	// table above it is the table.
	if len(table) > 0 {
		if body := (drawer{f: f, g: d.g, width: min(d.width, blockWidth(table))}).body(m.Body); len(body) > 0 {
			table = append(append(table, ""), body...)
		}
	} else {
		table = d.body(m.Body)
	}
	outer := d
	if len(table) > 0 {
		outer.width = min(d.width, blockWidth(table))
	}
	lines := []string{""}
	if name := outer.wholeAtMargin(outer.text(m.Title.Name)); name != "" {
		lines = append(lines, outer.title(name, outer.text(m.Title.Mode)), "")
	}
	// A warning is drawn whole, like the title: cut, it would hide the very
	// thing the run could not check.
	if len(m.Warnings) > 0 {
		for _, w := range m.Warnings {
			lines = append(lines, d.warning(w)...)
		}
		lines = append(lines, "")
	}
	lines = append(lines, table...)
	if cmd := outer.text(m.Run.Command); cmd != "" {
		lines = append(lines, "")
		lines = append(lines, outer.run(cmd, m.Run.Sub)...)
	}
	return lines
}

// blockWidth is the columns the widest of lines takes once drawn.
func blockWidth(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, textwidth.Columns(sgr.ReplaceAllString(l, "")))
	}
	return w
}

// title is the title line: the name, then the mode after one space, both
// whole whatever the width.
func (d drawer) title(name, mode string) string {
	line := margin + d.paint(term.RoleTitle, name)
	if mode = drawnWhole(mode); mode != "" {
		line += " " + d.paint(term.RoleMode, mode)
	}
	return line
}

// warning is one warning's lines: the mark and its text, and its grey line
// under the text, both whole whatever the width.
func (d drawer) warning(w Warning) []string {
	out := []string{margin + d.paint(term.RoleWarningMark, d.g.warn) + " " + d.paint(term.RoleWarning, drawnWhole(d.text(w.Text)))}
	lines := append(append(append([]string{}, w.Context...), w.Sub), w.Notes...)
	for _, l := range lines {
		if s := d.grey(subIndent, d.text(l)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// facts draws each fact, its count first and bold, its noun after one space
// (cut to the width), its sub-line under it, and its tree; when any fact
// carries a mark, in columns (factColumns).
func (d drawer) facts(fs []Fact) []string {
	if slices.ContainsFunc(fs, func(f Fact) bool { return f.Mark != MarkNone }) {
		return d.factColumns(fs)
	}
	var out []string
	for _, f := range fs {
		n := d.factKey(f, d.width-len(margin))
		line := margin + d.paint(term.RoleCount, n)
		if noun := d.fit(d.text(f.Noun), d.width-len(margin)-textwidth.Columns(n)-1); noun != "" {
			line += " " + noun
		}
		out = append(out, line)
		if s := d.sub(margin, f.Sub); s != "" {
			out = append(out, s)
		}
		out = append(out, d.factTree(f.Groups)...)
	}
	return out
}

// factKey is what a fact is keyed by, cut to limit columns: its Value when
// set, else its count.
func (d drawer) factKey(f Fact, limit int) string {
	if v := d.text(f.Value); v != "" {
		return d.atMarginFit(v, limit, d.fit)
	}
	return d.fit(Count(f.Count), limit)
}

// factColumns draws the facts as columns: the mark (or a blank), the keys
// right-aligned in one column, two spaces, the noun, each sub-line under its
// noun, and each fact's tree.
//
//	✓     24  sections grounded
//	       0  partial
//	  16,378  commits
//	          From git, conventions and abcd's record
func (d drawer) factColumns(fs []Fact) []string {
	keys := make([]string, len(fs))
	keyW := 0
	for i, f := range fs {
		keys[i] = d.factKey(f, d.width-len(subIndent)-headGap)
		keyW = max(keyW, textwidth.Columns(keys[i]))
	}
	lead := strings.Repeat(" ", len(subIndent)+keyW+headGap)
	var out []string
	for i, f := range fs {
		mark, role := d.mark(f.Mark)
		pad := strings.Repeat(" ", keyW-textwidth.Columns(keys[i]))
		line := margin + d.paint(role, mark) + " " + pad + d.paint(term.RoleCount, keys[i])
		if noun := d.fit(d.text(f.Noun), d.width-len(lead)); noun != "" {
			line += strings.Repeat(" ", headGap) + noun
		}
		out = append(out, line)
		if s := d.sub(lead, f.Sub); s != "" {
			out = append(out, s)
		}
		out = append(out, d.factTree(f.Groups)...)
	}
	return out
}

// factTree is one fact's tree, laid out on its own with its counts ending at
// factTreeEdge at least.
func (d drawer) factTree(groups []Group) []string {
	rows := d.treeRows(groups)
	return d.tree(rows, d.layout(rows, factTreeEdge))
}

// mark is a mark's glyph and colour role; MarkNone is a blank, unpainted.
func (d drawer) mark(m Mark) (string, term.Role) {
	switch m {
	case MarkPositive:
		return d.g.pos, term.RolePositive
	case MarkNegative:
		return d.g.neg, term.RoleNegative
	case MarkDanger:
		return d.g.neg, term.RoleDanger
	case MarkWarning:
		return d.g.warn, term.RoleWarning
	case MarkActive:
		return d.g.active, term.RolePositive
	}
	return " ", term.RolePlain
}

// headlines draws every headline, its count right-aligned in one column and
// its share grey beside it, its sub-line under its label, and its tree.
func (d drawer) headlines(hs []Headline) []string {
	labels := make([]string, len(hs))
	labelW, countW, shareW := 0, 0, 0
	for i, h := range hs {
		labels[i] = d.text(h.Label)
		labelW = max(labelW, textwidth.Columns(labels[i]))
		countW = max(countW, len(Count(h.Count)))
		if sh := d.text(h.Share); sh != "" {
			shareW = max(shareW, textwidth.Columns(sh)+3)
		}
	}
	// The mark, its space, the gap, the count and its share are never cut;
	// the label is.
	if room := d.width - len(subIndent) - headGap - countW - shareW; labelW > room {
		labelW = max(room, 0)
	}
	// Every tree in the block shares one layout, so the counts under one
	// headline line up with those under the next.
	trees := make([][]row, len(hs))
	var all []row
	for i, h := range hs {
		if h.Count > 0 {
			trees[i] = d.treeRows(h.Groups)
			all = append(all, trees[i]...)
		}
	}
	l := d.layout(all, 0)
	var out []string
	for i, h := range hs {
		label := d.fit(labels[i], labelW)
		mark, role := d.mark(h.Mark)
		n := Count(h.Count)
		pad := labelW - textwidth.Columns(label) + headGap + countW - len(n)
		line := margin + d.paint(role, mark+" "+label) + strings.Repeat(" ", pad) + d.paint(term.RoleCount, n)
		if sh := d.text(h.Share); sh != "" {
			line += " " + d.paint(term.RoleHint, "("+sh+")")
		}
		out = append(out, line)
		if s := d.sub(subIndent, h.Sub); s != "" {
			out = append(out, s)
		}
		out = append(out, d.tree(trees[i], l)...)
	}
	return out
}

// row is one group's place in the drawn tree.
type row struct {
	prefix, glyph, cont string // the tree's indent, the branch, the continuation under it
	label, sub          string
	count               int
}

// treeRows is the groups under a headline or a fact as drawn rows, the groups
// that count nothing left out.
func (d drawer) treeRows(groups []Group) []row {
	var rows []row
	gs := counted(groups)
	for i, g := range gs {
		glyph, cont := d.g.branch, d.g.pipe+"  "
		if i == len(gs)-1 {
			glyph, cont = d.g.last, "   "
		}
		rows = append(rows, row{prefix: treeIndent, glyph: glyph, cont: cont, label: d.text(g.Label), sub: g.Sub, count: g.Count})
	}
	return rows
}

// treeLayout is where the trees it is laid out for put their labels and
// counts: the labels end by left, the gap follows, then the counts
// right-aligned in countW columns.
type treeLayout struct{ left, gap, countW int }

// rowLead is the columns a row takes before its label.
func rowLead(r row) int { return textwidth.Columns(r.prefix) + textwidth.Columns(r.glyph) + 1 }

// layout fits rows in the width, so their counts sit in one column ending at
// edge at least (within the width): every tree under one block of headlines
// together, edge 0, or one fact's tree alone, edge factTreeEdge.
func (d drawer) layout(rows []row, edge int) treeLayout {
	left, countW := 0, 0
	for _, r := range rows {
		left = max(left, rowLead(r)+textwidth.Columns(r.label))
		countW = max(countW, len(Count(r.count)))
	}
	gap := max(treeGap, min(edge, d.width)-left-countW)
	if left+gap+countW > d.width {
		gap = treeGap
	}
	if left+gap+countW > d.width {
		gap = minGap
	}
	if left+gap+countW > d.width {
		left = d.width - gap - countW
	}
	return treeLayout{left: left, gap: gap, countW: countW}
}

// tree draws rows in their layout: every count right-aligned in the layout's
// one column, each sub-line in grey under its row.
func (d drawer) tree(rows []row, l treeLayout) []string {
	left, gap, countW := l.left, l.gap, l.countW
	var out []string
	for _, r := range rows {
		label := d.fit(r.label, left-rowLead(r))
		n := Count(r.count)
		pad := left - rowLead(r) - textwidth.Columns(label) + gap + countW - len(n)
		out = append(out, d.paint(term.RoleTree, r.prefix+r.glyph)+" "+label+strings.Repeat(" ", max(pad, 1))+d.paint(term.RoleCount, n))
		if s := d.sub(r.prefix+r.cont, r.sub); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// counted is gs without the groups that count nothing.
func counted(gs []Group) []Group {
	var out []Group
	for _, g := range gs {
		if g.Count > 0 {
			out = append(out, g)
		}
	}
	return out
}

// rows draws a list of records: the ids in one column, the kinds in the next
// when any row has one, two spaces between, then each row's text cut at a word
// to leave room for its tail, which follows it whole.
func (d drawer) rows(rs []Row) []string {
	idW, kindW := 0, 0
	for _, r := range rs {
		idW = max(idW, textwidth.Columns(d.atMargin(d.text(r.ID))))
		kindW = max(kindW, textwidth.Columns(d.text(r.Kind)))
	}
	idW = max(min(idW, d.width-len(margin)), 0)
	var out []string
	for _, r := range rs {
		id := d.atMarginFit(d.text(r.ID), idW, d.fit)
		cells := []string{id + strings.Repeat(" ", idW-textwidth.Columns(id))}
		room := d.width - len(margin) - idW - headGap
		if kindW > 0 {
			kind := d.fit(d.text(r.Kind), kindW)
			cells = append(cells, kind+strings.Repeat(" ", kindW-textwidth.Columns(kind)))
			room -= kindW + headGap
		}
		text, tail := d.text(r.Text), d.text(r.Tail)
		switch {
		case tail == "":
			text = d.fitWords(text, room)
		case text != "" && room-textwidth.Columns(tail)-1 > textwidth.Columns(d.g.ellipsis):
			text = d.fitWords(text, room-textwidth.Columns(tail)-1) + " " + tail
		default:
			text = d.fit(tail, room)
		}
		if text != "" {
			cells = append(cells, text)
		}
		out = append(out, strings.TrimRight(margin+strings.Join(cells, strings.Repeat(" ", headGap)), " "))
		// The sub-line is the record's own text, never a command: it is
		// painted in the record-text role and cut at a word whatever it says.
		if sub := d.fitWords(d.text(r.Sub), room); sub != "" && room > 0 {
			out = append(out, strings.Repeat(" ", d.width-room)+d.paint(term.RoleText, sub))
		}
	}
	return out
}

// verbs draws the sub-verb tree at the margin: each label after its branch,
// and its command in grey under it, past the tree's continuation.
func (d drawer) verbs(vs []Verb) []string {
	var out []string
	for i, v := range vs {
		glyph, cont := d.g.branch, d.g.pipe+"  "
		if i == len(vs)-1 {
			glyph, cont = d.g.last, "   "
		}
		lead := margin + glyph + " "
		out = append(out, d.paint(term.RoleTree, margin+glyph)+" "+d.fit(d.text(v.Label), d.width-textwidth.Columns(lead)))
		if s := d.grey(margin+cont, d.text(v.Command)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// body draws the body's lines: each line's bold lead and its text cut at a
// word, a link underlined (an OSC 8 hyperlink when the frame draws links,
// else its URL on the grey line beneath), and each sub-line in grey.
func (d drawer) body(ls []Line) []string {
	var out []string
	room := d.width - len(margin)
	for _, l := range ls {
		lead, text := d.text(l.Lead), d.text(l.Text)
		if lead == "" && text == "" {
			out = append(out, "")
			continue
		}
		if l.Whole && lead != "" {
			text = drawnWhole(text)
		}
		// The indent is the renderer's, laid after the text is prepared.
		line := margin + strings.Repeat(" ", max(l.Indent, 0))
		if lead != "" {
			lead = d.atMarginFit(lead, room, d.fit)
			line += d.paint(term.RoleTitle, lead)
			if text != "" {
				text = " · " + text
				if d.f.ASCII {
					text = asciiText.Replace(text)
				}
			}
		}
		switch {
		case lead == "" && l.Whole:
			text = d.wholeAtMargin(text)
		case lead == "":
			text = d.atMarginFit(text, room, d.fitWords)
		case !l.Whole:
			text = d.fitWords(text, room-textwidth.Columns(lead))
		}
		url := linkSafe(l.Link)
		sub := d.sub(margin, l.Sub)
		switch {
		case url != "" && d.links():
			line += "\x1b]8;;" + url + "\x1b\\" + d.paint(term.RoleLink, text) + "\x1b]8;;\x1b\\"
		case url != "":
			line += d.paint(term.RoleLink, text)
			if l.Sub == "" {
				// The URL is drawn whole: cut short, it leads nowhere.
				sub = d.grey(margin, d.atMargin(url))
			}
		default:
			line += text
		}
		out = append(out, line)
		if sub != "" {
			out = append(out, sub)
		}
	}
	return out
}

// links reports whether a link is drawn as an OSC 8 hyperlink: only when the
// frame says stdout is a terminal and it is painted at all. A mono frame
// (TERM=dumb, NO_COLOR, --no-color, a pipe) gets no escape byte, a
// hyperlink's included.
func (d drawer) links() bool { return d.f.Links && d.f.Mode != term.Mono }

// linkSafe is a link's URL as the hyperlink sequence carries it: "" when it
// holds a byte outside printable ASCII (a control byte would end or forge the
// sequence), so such a link is drawn as words alone.
func linkSafe(url string) string {
	for i := 0; i < len(url); i++ {
		if url[i] < 0x21 || url[i] > 0x7e {
			return ""
		}
	}
	return url
}

// fitWords cuts s to limit columns at a word, with the locale's ellipsis;
// a first word too long for the limit is cut where it reaches it.
func (d drawer) fitWords(s string, limit int) string {
	if textwidth.Columns(s) <= limit {
		return s
	}
	room := limit - textwidth.Columns(d.g.ellipsis)
	cut := ""
	for i, r := range s {
		if r == ' ' && i > 0 {
			if head := strings.TrimRight(s[:i], " ,;:—-"); textwidth.Columns(head) <= room {
				cut = head
				continue
			}
			break
		}
	}
	if cut == "" {
		return d.fit(s, limit)
	}
	return cut + d.g.ellipsis
}

// run is the Run line, the word and the command, and its sub-line under the
// command. The command is drawn whole, never cut or shortened, past the width
// if it must be: a command cut short is a command that does not run.
func (d drawer) run(cmd, sub string) []string {
	lead := margin + runLead
	out := []string{margin + d.paint(term.RoleTitle, strings.TrimSpace(runLead)) + " " + d.paint(term.RoleRun, drawnWhole(cmd))}
	if s := d.sub(strings.Repeat(" ", len(lead)), sub); s != "" {
		out = append(out, s)
	}
	return out
}

// Count is n as the summary draws a count: grouped by thousands with a
// comma ("16,378"), a minus sign before a negative.
func Count(n int) string {
	digits := strconv.Itoa(n)
	sign := ""
	if n < 0 {
		sign, digits = "-", digits[1:]
	}
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return sign + b.String()
}

// Share is count as a whole percent of total, rounded half up, for a caller
// to word as context on a sub-line ("60% of open issues"); it never claims
// none or all of a total it is not: "<1%" for a count above zero that rounds
// to 0, ">99%" for one short of the total that rounds to 100. A total of zero
// or less has no share, "".
func Share(count, total int) string {
	switch {
	case total <= 0:
		return ""
	case count <= 0:
		return "0%"
	case count >= total:
		return "100%"
	}
	pct := (count*200 + total) / (2 * total)
	switch pct {
	case 0:
		return "<1%"
	case 100:
		return ">99%"
	}
	return fmt.Sprintf("%d%%", pct)
}
