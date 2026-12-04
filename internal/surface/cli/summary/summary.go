// Package summary is the CLI's one summary renderer: a command's plain output
// as a title block, a few short warnings, facts (a count, then its noun),
// headline counts with a tree of groups under them, and the one command to
// run next. The drain dry run is
// its first user (the layout chosen in Design labs, Drain dry-run, R3):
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
// A bare group verb with no state of its own draws its sub-verbs instead
// (Verbs): a tree at the margin, a label and its grey command per row.
//
// The rules it holds every caller to:
//
//   - One number per line, and the number is the key. A fact, a headline and
//     a group row each carry exactly one count (Count); the model has no field
//     for a second, so no line can say two numbers. A fact is drawn count
//     first, "16,378 commits"; the tree and its headlines keep the label left
//     and the count right-aligned, the trees under every headline sharing
//     one count column. Every count is grouped by thousands.
//   - Context goes on its own grey line under the line it qualifies, never
//     beside a value. A fact, a headline, a group row, a warning and the Run line each
//     take one optional sub-line (Sub), a command or context drawn the same
//     way: grey, under the row's text, with the tree's continuation on a row.
//     The title's grey mode ("dry run") is the one thing drawn beside text.
//   - At most 52 columns (maxWidth) whatever the window, a narrower window
//     narrowing it further, and no line wider than the table under it (the
//     facts, the headlines and the tree with their sub-lines): the title, the warnings
//     and the Run line are fitted within the table's width, all but the Run
//     line's command, which is cut only at the whole width: a command cut
//     short does not run. A text too long is cut with an ellipsis, never
//     wrapped, so callers write short text.
//
// It is pure: it takes a typed Model and a Frame (the window's width, the
// colour rung, the locale) and returns lines, so every layout is a golden
// test; the front door reads the Frame (internal/surface/cli summaryFrame).
// Every string from the model passes termsafe before it is measured, and is
// painted through the one palette (term.Role), so a pipe, NO_COLOR and
// TERM=dumb get the same text with no escape byte. Without a UTF-8 locale the
// marks, tree glyphs, middle dot, dashes and ellipsis fall back to ASCII in
// the same columns.
package summary

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// Mark is a headline's glyph and colour role.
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
type Warning struct {
	Text string
	Sub  string
}

// Fact is one number that is the key: drawn as "<count> <noun>", the count
// bold and first ("16,378 commits"), with its optional grey sub-line beneath,
// its source or context ("From git, conventions and abcd's record"). A fact
// may carry a mark (✓ 24 sections grounded); when any fact in the block does,
// every fact is drawn in a marked block: a mark column, the counts
// right-aligned in one column, and each noun and sub-line in the column after
// them.
type Fact struct {
	Mark  Mark
	Count int
	Noun  string
	Sub   string
}

// Group is one row of a headline's tree: its label, its one count, its
// optional grey sub-line (the command that clears it, or context), and rows
// nested under it. A group counting nothing is left out.
type Group struct {
	Label    string
	Count    int
	Sub      string
	Children []Group
}

// Headline is one top-level count: its mark, label and one count, its
// optional grey sub-line, and the groups it breaks into; a headline counting
// nothing draws no tree.
type Headline struct {
	Mark   Mark
	Label  string
	Count  int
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

// Model is what a summary says.
type Model struct {
	// Title opens the output under an empty line, then another empty line;
	// with no Name the output opens with the empty line alone.
	Title Title
	// Warnings are drawn after the title block, at most a few, then an empty
	// line.
	Warnings []Warning
	// Facts are drawn after the warnings, before the headlines, with an empty
	// line between the two when both are set.
	Facts     []Fact
	Headlines []Headline
	// Verbs are drawn last in the table, after an empty line when facts or
	// headlines come before them: a tree at the margin, one label and its
	// grey command per row.
	Verbs []Verb
	Run   Run
}

// Frame is where the summary is drawn.
type Frame struct {
	// Width is the window's columns; zero or less is unknown. A summary is
	// drawn at most maxWidth wide whatever the window.
	Width int
	// Mode is the colour rung; Mono paints nothing.
	Mode term.ColorMode
	// ASCII draws the glyphs without a UTF-8 locale (term.UTF8Locale false).
	ASCII bool
}

// The layout's fixed measures.
const (
	// maxWidth is the widest a summary is drawn: a wider window draws what 52
	// columns do, and a narrower one narrows it.
	maxWidth = 52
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
)

// glyphs is one locale's set of drawn marks.
type glyphs struct {
	pos, neg, warn, branch, last, pipe, ellipsis string
}

var (
	utf8Glyphs  = glyphs{pos: "✓", neg: "✗", warn: "!", branch: "├─", last: "└─", pipe: "│", ellipsis: "…"}
	asciiGlyphs = glyphs{pos: "+", neg: "x", warn: "!", branch: "|-", last: "`-", pipe: "|", ellipsis: "..."}
	// asciiText replaces the punctuation a label or sub-line may carry that a
	// terminal without a UTF-8 locale cannot draw.
	asciiText = strings.NewReplacer("·", "-", "—", "-", "–", "-", "…", "...", "‘", "'", "’", "'", "“", `"`, "”", `"`)
	// sgr matches one colour sequence, the only escape the renderer composes:
	// every string from the model has passed termsafe, which masks ESC.
	sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")
)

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

// fit cuts s to limit columns with the locale's ellipsis.
func (d drawer) fit(s string, limit int) string {
	return textwidth.Fit(s, max(limit, 0), d.g.ellipsis)
}

func (d drawer) paint(r term.Role, s string) string { return d.f.Mode.Paint(r, s) }

// sub is a grey sub-line under a row whose text starts at lead's width: lead
// (the tree's columns, painted as the tree, or blanks) then s fitted to the
// width left.
func (d drawer) sub(lead, s string) string {
	s = d.fit(d.text(s), d.width-textwidth.Columns(lead))
	if s == "" {
		return ""
	}
	bare := strings.TrimRight(lead, " ")
	return d.paint(term.RoleTree, bare) + strings.Repeat(" ", len(lead)-len(bare)) + d.paint(term.RoleCommand, s)
}

// Render draws m in frame f, top to bottom: the title block, the warnings,
// the headlines each with its tree, and the Run line.
func Render(m Model, f Frame) []string {
	d := drawer{f: f, g: utf8Glyphs, width: maxWidth}
	if f.ASCII {
		d.g = asciiGlyphs
	}
	if f.Width > 0 {
		d.width = min(f.Width, maxWidth)
	}
	// The table is laid out first, within the width; every other line is then
	// fitted within the table's own width, so none is wider than the block
	// under it.
	table := d.facts(m.Facts)
	if heads := d.headlines(m.Headlines); len(heads) > 0 {
		if len(table) > 0 {
			table = append(table, "")
		}
		table = append(table, heads...)
	}
	if verbs := d.verbs(m.Verbs); len(verbs) > 0 {
		if len(table) > 0 {
			table = append(table, "")
		}
		table = append(table, verbs...)
	}
	outer := d
	if len(table) > 0 {
		outer.width = min(d.width, blockWidth(table))
	}
	lines := []string{""}
	if name := outer.text(m.Title.Name); name != "" {
		lines = append(lines, outer.title(name, outer.text(m.Title.Mode)), "")
	}
	if len(m.Warnings) > 0 {
		for _, w := range m.Warnings {
			lines = append(lines, outer.warning(w)...)
		}
		lines = append(lines, "")
	}
	lines = append(lines, table...)
	if cmd := outer.text(m.Run.Command); cmd != "" {
		lines = append(lines, "")
		lines = append(lines, outer.run(cmd, m.Run.Sub, d.width)...)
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

// title is the title line: the name, then the mode after one space, the mode
// cut first when the width is short.
func (d drawer) title(name, mode string) string {
	room := d.width - len(margin)
	name = d.fit(name, room)
	line := margin + d.paint(term.RoleTitle, name)
	if rest := room - textwidth.Columns(name) - 1; mode != "" && rest > 0 {
		if mode = d.fit(mode, rest); mode != "" {
			line += " " + d.paint(term.RoleMode, mode)
		}
	}
	return line
}

// warning is one warning's lines: the mark and its text, and its sub-line
// under the text.
func (d drawer) warning(w Warning) []string {
	text := d.fit(d.text(w.Text), d.width-len(subIndent))
	out := []string{margin + d.paint(term.RoleWarningMark, d.g.warn) + " " + d.paint(term.RoleWarning, text)}
	if s := d.sub(subIndent, w.Sub); s != "" {
		out = append(out, s)
	}
	return out
}

// facts draws each fact, its count first and bold, its noun after one space
// (cut to the width), and its sub-line under it; a block where any fact
// carries a mark is drawn by markedFacts.
func (d drawer) facts(fs []Fact) []string {
	for _, f := range fs {
		if f.Mark != MarkNone {
			return d.markedFacts(fs)
		}
	}
	var out []string
	for _, f := range fs {
		n := Count(f.Count)
		line := margin + d.paint(term.RoleCount, n)
		if noun := d.fit(d.text(f.Noun), d.width-len(margin)-len(n)-1); noun != "" {
			line += " " + noun
		}
		out = append(out, line)
		if s := d.sub(margin, f.Sub); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// markedFacts draws a block of facts with a mark column: the mark (or a
// blank), the count right-aligned in one column, two spaces, the noun, and
// each sub-line under its noun.
//
//	✓     24  sections grounded
//	       0  partial
//	  16,378  commits
//	          From git, conventions and abcd's record
func (d drawer) markedFacts(fs []Fact) []string {
	countW := 0
	for _, f := range fs {
		countW = max(countW, len(Count(f.Count)))
	}
	lead := margin + "  " + strings.Repeat(" ", countW) + "  "
	var out []string
	for _, f := range fs {
		mark, role := d.mark(f.Mark)
		n := Count(f.Count)
		line := margin + d.paint(role, mark) + " " + strings.Repeat(" ", countW-len(n)) + d.paint(term.RoleCount, n)
		if noun := d.fit(d.text(f.Noun), d.width-len(lead)); noun != "" {
			line += "  " + noun
		}
		out = append(out, line)
		if s := d.sub(lead, f.Sub); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// mark is a mark's glyph (a blank for none) and the role it is painted in.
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
	}
	return " ", term.RolePlain
}

// headlines draws every headline, its count right-aligned in one column, its
// sub-line under its label, and its tree.
func (d drawer) headlines(hs []Headline) []string {
	labels := make([]string, len(hs))
	labelW, countW := 0, 0
	for i, h := range hs {
		labels[i] = d.text(h.Label)
		labelW = max(labelW, textwidth.Columns(labels[i]))
		countW = max(countW, len(Count(h.Count)))
	}
	// The mark, its space, the gap and the count are never cut; the label is.
	if room := d.width - len(subIndent) - headGap - countW; labelW > room {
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
	l := d.layout(all)
	var out []string
	for i, h := range hs {
		label := d.fit(labels[i], labelW)
		mark, role := d.mark(h.Mark)
		n := Count(h.Count)
		pad := labelW - textwidth.Columns(label) + headGap + countW - len(n)
		out = append(out, margin+d.paint(role, mark+" "+label)+strings.Repeat(" ", pad)+d.paint(term.RoleCount, n))
		if s := d.sub(subIndent, h.Sub); s != "" {
			out = append(out, s)
		}
		out = append(out, d.tree(trees[i], l)...)
	}
	return out
}

// row is one group's place in the drawn tree.
type row struct {
	prefix, glyph, cont string // the ancestors' columns, the branch, the continuation under it
	label, sub          string
	count               int
}

// treeRows is the groups under a headline as drawn rows, depth first, the
// groups that count nothing left out.
func (d drawer) treeRows(groups []Group) []row {
	var rows []row
	var walk func(gs []Group, prefix string)
	walk = func(gs []Group, prefix string) {
		gs = counted(gs)
		for i, g := range gs {
			glyph, cont := d.g.branch, d.g.pipe+"  "
			if i == len(gs)-1 {
				glyph, cont = d.g.last, "   "
			}
			rows = append(rows, row{prefix: prefix, glyph: glyph, cont: cont, label: d.text(g.Label), sub: g.Sub, count: g.Count})
			walk(g.Children, prefix+cont)
		}
	}
	walk(groups, treeIndent)
	return rows
}

// treeLayout is where every tree under one block of headlines puts its labels
// and counts: the labels end by left, the gap follows, then the counts
// right-aligned in countW columns.
type treeLayout struct{ left, gap, countW int }

// rowLead is the columns a row takes before its label.
func rowLead(r row) int { return textwidth.Columns(r.prefix) + textwidth.Columns(r.glyph) + 1 }

// layout fits every row of the block's trees in the width, so the counts of
// all of them sit in one column.
func (d drawer) layout(rows []row) treeLayout {
	left, countW := 0, 0
	for _, r := range rows {
		left = max(left, rowLead(r)+textwidth.Columns(r.label))
		countW = max(countW, len(Count(r.count)))
	}
	gap := treeGap
	if left+gap+countW > d.width {
		gap = minGap
	}
	if left+gap+countW > d.width {
		left = d.width - gap - countW
	}
	return treeLayout{left: left, gap: gap, countW: countW}
}

// tree draws a headline's rows in the block's layout: every count
// right-aligned in one column across the block, each sub-line in grey under
// its row.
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
		if s := d.sub(margin+cont, v.Command); s != "" {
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

// run is the Run line, the word and the command, and its sub-line under the
// command. The command is the one text the table's width does not cut: a
// command cut short is a command that does not run, so it is fitted to the
// whole width (window, at most 52) instead.
func (d drawer) run(cmd, sub string, whole int) []string {
	lead := margin + runLead
	out := []string{margin + d.paint(term.RoleTitle, strings.TrimSpace(runLead)) + " " + d.paint(term.RoleRun, d.fit(cmd, whole-len(lead)))}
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
