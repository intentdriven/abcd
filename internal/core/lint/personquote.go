package lint

// The person-quotation rule (person_quote, iss-2611291032489366): no record may
// carry what a human role said as a quotation. Whatever the product thinker,
// the technical facilitator or the person states is rewritten in the writer's
// own plain words, keeping its meaning and naming whose it was. The pattern is
// defined once here and read by both gates that judge it: this rule, over the
// lines a change adds under the record, and `abcd lint outbound`, over a commit
// message or a pull-request body.
//
// It is diff-scoped. The record still holds quotes written before the rule, and
// rewriting them is a sweep of its own, so the rule judges only the lines a
// change adds, against the revision range record-lint is armed with (the
// -agent-diff flag CI and the make target already pass). Unarmed, it judges
// nothing.

import (
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const rulePersonQuote = "person_quote"

// PersonQuoteKind is the kind a finding of the pattern carries on the outbound
// lint's report.
const PersonQuoteKind = "person:quotation"

// PersonQuoteFix is the fix every finding names.
const PersonQuoteFix = "restate what the person said in your own plain words, keeping its meaning and naming whose it was " +
	"(the product thinker ruled that ...), with no quotation marks and no verbatim or word for word marker"

// Every repetition below is bounded, so no match is longer than about 600
// bytes (an 80-character gap is the largest part); personQuoteOverlap rests on
// that bound. The curly apostrophe and quotation marks are spelled as RE2
// escapes (U+2018, U+2019, U+201C, U+201D) so the source carries none.

// personRoleBase is a human role: the product thinker, the technical
// facilitator, the person or the maintainer, with the definite article (a
// press release's "a product thinker" describes a persona), or the
// abbreviations PT and TF, upper case only.
const personRoleBase = `(?:\b(?i:the\s{1,16}(?:product\s{1,16}thinker|technical\s{1,16}facilitator|person|maintainer))|\b(?:PT|TF))`

// personRole is personRoleBase, possessive or not.
const personRole = personRoleBase + `(?:'s|\x{2019}s)?\b`

// personSaying is a quoting word: a verb of saying in the past tense, or a
// marker that the words are kept as given. The present tense is left out: a
// criterion's "Given the person writes "I'm away"" describes a scenario, not
// something anyone said.
const personSaying = `said|wrote|asked|ruled|replied|answered|confirmed|agreed|put\s{1,16}it|verbatim|word[\s-]{1,16}for[\s-]{1,16}word|in\s{1,16}(?:their|his|her|these|those)\s{1,16}(?:own\s{1,16})?words`

// personMarker is personSaying, or a ruling or a request (asked for), which
// quote the role only after it, never before.
const personMarker = `\b(?i:` + personSaying + `|ruling|asked\s{1,16}for)\b`

// personBackwardMarker is personSaying alone: a quote-first line attributes
// the quote with a verb or marker after the role, never with a ruling noun.
const personBackwardMarker = `\b(?i:` + personSaying + `)\b`

// personClearMarker is a marker that says outright the words are kept as
// given: verbatim, word for word, in their own words, as given. Unlike a verb
// of saying it reads as nothing but a quotation, so the role may stand
// anywhere earlier in the paragraph.
const personClearMarker = `\b(?i:verbatim|word[\s-]{1,16}for[\s-]{1,16}word|in\s{1,16}(?:their|his|her)\s{1,16}(?:own\s{1,16})?words|as\s{1,16}given)\b`

// personOpens is a quotation opening and its first character, the opening mark
// captured in one of three groups: a curly opening double quotation mark, or a
// straight double or a single one, straight or curly, after a space or
// punctuation and before a character that is not a space. So the apostrophe
// in it's never opens one, and nor does the closing mark of a quoted phrase
// that ends in a quoting word (to write down what the person said, then the
// closing mark). Its close is not needed: a quotation mark straight after a
// quoting word opens the quote whatever its length.
const personOpens = `(?:(\x{201C})[^"\x{201C}\x{201D}]|[\s:,;—–*_-](")[^"\x{201C}\x{201D}\s]|[\s:,;—–*_-](['\x{2018}])[^'\x{2018}\x{2019}\s])`

// personRoleWideCore is the wider set of roles a label shape names: the
// product thinker, the technical facilitator and the maintainer with or
// without the definite article, the person, the human and the user with it,
// or PT and TF. A label (maintainer: then a quote) often drops the article;
// the person, the human and the user never do, so a field named person or
// user stays clear.
const personRoleWideCore = `(?:\b(?i:(?:the\s{1,16})?(?:product\s{1,16}thinker|technical\s{1,16}facilitator|maintainer)|the\s{1,16}(?:person|human|user))|\b(?:PT|TF))`

// personRepliesLead is a role's replies or answers: the role's replies (or
// reply, answer, answers), or replies (answers) from, of or by the role.
const personRepliesLead = `(?:` + personRoleWideCore + `(?:'s|\x{2019}s)\s{1,16}(?i:(?:own\s{1,16})?(?:repl(?:y|ies)|answers?))` +
	`|(?i:replies|answers)\s{1,16}(?i:from|of|by)\s{1,16}` + personRoleWideCore + `)\b`

// personBareOpens is an opening quotation mark, double or single, straight or
// curly, and a first character that is not a space, for a shape whose
// separator is already matched.
const personBareOpens = `(["'\x{201C}\x{2018}])[^"'\x{201C}\x{201D}\x{2018}\x{2019}\s]`

// personQuoteTail is what follows a quoting word: nothing but punctuation
// (emphasis marks included) and at most one joining word (that, this, it, as
// follows, in full), then the quotation's opening. The quotation must follow
// the word closely: "ruled that the "Ship" label stays" quotes an interface
// label, not the person.
const personQuoteTail = `[\s:,;—–*_-]{0,16}(?:(?i:that|this|it|as\s{1,16}follows|in\s{1,16}full)[\s:,;—–*_-]{0,16})?` + personOpens

var (
	// personQuoteForward is the role, then within the same sentence and 80
	// characters a quoting word, then the tail.
	personQuoteForward = regexp.MustCompile(`(` + personRole + `)[^.!?"\x{201C}\x{201D}]{0,80}?(` + personMarker + `)` +
		personQuoteTail)

	// personQuoteBracketed is the role and a quoting word as above, then
	// within 40 characters of the same clause an opening bracket and a
	// quotation straight inside it: the product thinker confirmed the same
	// day, then the words in brackets. The bracket must open on the quotation,
	// so a bracketed pointer (see the Scope section) stays clear. Its groups
	// are the forward pattern's, the opening mark third.
	personQuoteBracketed = regexp.MustCompile(`(` + personRole + `)[^.!?"\x{201C}\x{201D}]{0,80}?(` + personMarker + `)` +
		`[^.!?"\x{201C}\x{201D}()]{0,40}?\(\s{0,4}` + personBareOpens)

	// personRoleAnywhere finds the first role of a paragraph, and
	// personQuoteClear a clear marker and the tail: a clear marker with the
	// role anywhere earlier in the paragraph is a quotation of the role, as in
	// a planning entry that names the role, asks a long question with its
	// options and a quoted phrase, and then gives the answer in their own
	// words.
	personRoleAnywhere = regexp.MustCompile(personRole)
	personQuoteClear   = regexp.MustCompile(personClearMarker + personQuoteTail)

	// personPossessiveWords is a possessive lead, the role's words or own
	// words and then the tail: In the product thinker's words: "...". The
	// words must belong to the role; the words "Ship it" after a ruling are a
	// label's.
	personPossessiveWords = regexp.MustCompile(`(` + personRoleBase + `(?:'s|\x{2019}s))\s{1,16}(?i:(?:own\s{1,16})?words)\b` +
		personQuoteTail)

	// personOwnWordsLead is a line that opens with their own words (or his,
	// her, in their own words), after any list marker or emphasis, and then a
	// quotation: the lead names whose words follow without naming the role.
	personOwnWordsLead = regexp.MustCompile(`^[\s>*_-]{0,16}(?:\d{1,9}[.)]\s{1,16})?[*_]{0,4}` +
		`(?i:(?:in\s{1,16})?(?:their|his|her)\s{1,16}own\s{1,16}words)\b` + personQuoteTail)

	// personRulingOf is a ruling of a date, then within the same sentence and
	// 80 characters a comma or colon and a double-quoted span: Ruling CY2 of
	// 2026-10-02, relayed by the interviewer, "...". A ruling is a person's,
	// so no role need be named; the comma keeps a ruling that renames a
	// label ("Ship") clear.
	personRulingOf = regexp.MustCompile(`\b(?i:ruling)(?:\s{1,16}[A-Z][A-Za-z0-9-]{0,15})?\s{1,16}of\s{1,16}\d{4}-\d{2}-\d{2}` +
		`[^.!?"\x{201C}\x{201D}]{0,80}?[,:;—–]\s{0,16}(["\x{201C}])[^"\x{201C}\x{201D}\s]`)

	// personRoleLabel is a role used as a label, then a colon, an opening
	// bracket or a dash, then a quotation: (maintainer: "..."), PT — '...'.
	// The caller leaves two kinds of role clear: one after a or an, a
	// persona's description (Iris, a product thinker: "..."), and one after
	// to or a verb of asking or showing, a role shown something rather than
	// speaking (the summary leaves the commit to the person, or the hook asks
	// the person, then the words shown in brackets), so long as no role
	// stands earlier in the sentence: when one role asks or tells another,
	// the words after the second are the first one's.
	personRoleLabel  = regexp.MustCompile(`(` + personRoleWideCore + `)\b\s{0,16}(?:[:(\[—–]|-{1,2})[\s*_]{0,16}` + personBareOpens)
	personPersonaArt = regexp.MustCompile(`(?i)\ban?\s{1,16}$`)
	personShownTo    = regexp.MustCompile(`(?i)\b(?:to|asks?|asked|shows?|showed|shown|prompts?|prompted|tells?|told)\s{1,16}$`)
	personRoleWide   = regexp.MustCompile(personRoleWideCore + `\b`)

	// personReplies is a role's replies or answers and then the tail: The
	// product thinker's replies: "yes", "later". personRepliesEnd is a line
	// that ends with them, which introduces the list items after it, and
	// personReplyItem a list item that opens with a quotation.
	personReplies    = regexp.MustCompile(personRepliesLead + personQuoteTail)
	personRepliesEnd = regexp.MustCompile(personRepliesLead + `[\s:,;—–*_-]{0,16}$`)
	personReplyItem  = regexp.MustCompile(`^(?:[-*+]|\d{1,9}[.)])\s{1,16}[*_]{0,4}` + personBareOpens)
	personListItem   = regexp.MustCompile(`^(?:[-*+]|\d{1,9}[.)])\s`)

	// personQuoteBackward is a quotation's closing mark straight after the
	// quoted text, then either the role and a quoting word ("No exceptions,"
	// the product thinker ruled.), or the quoting word and then the role ("No
	// exceptions," said the product thinker). The one shape left clear is the
	// role asking for something, asked and then a preposition ("Ready", the
	// product thinker asked for the queue): an interface label before a
	// request, not a quotation. A persona's quote is written said Iris, a
	// product thinker, so it never matches. A closing mark is followed by a
	// space or punctuation before the role: a mark followed straight by a
	// letter opens a quotation, as in a call that prints the words the person
	// said.
	personQuoteBackward = regexp.MustCompile(`[^\s"\x{201C}\x{201D}](["\x{201D}])[\s,;:—–-]{1,16}(?:(?:` + personRole + `)\s{1,16}(` +
		personBackwardMarker + `)|(?:` + personBackwardMarker + `)\s{1,16}(?:` + personRole + `))`)
	personAskedFor = regexp.MustCompile(`^(?i:asked)\s{1,16}(?i:for|about|after|to|of|on|over)\b`)

	// personaAppositive and personaQualifier together are a closed appositive,
	// as in Iris, the product thinker at a small studio, said: a capitalised
	// word and a comma directly ahead of the role, and between the role and
	// the quoting word a qualifier that opens with a preposition or who and
	// closes with a comma. Both must hold: a capitalised word and a comma
	// alone (Later, or Acceptance Criteria,) open many a sentence that does
	// quote the role.
	personaAppositive = regexp.MustCompile(`\b[A-Z][a-z]+,\s*$`)
	personaQualifier  = regexp.MustCompile(`^\s+(?i:at|from|of|in|on|with|for|behind|who)\b[^,]*,\s*$`)

	// passiveAhead is a form of be or get directly ahead of the quoting word:
	// the facilitator who is asked "is it working?" is spoken to, not speaking.
	passiveAhead = regexp.MustCompile(`(?i)\b(?:is|are|was|were|be|been|being|gets|got)\s+$`)
)

// personQuoteWindow and personQuoteOverlap bound what a paragraph costs: one
// longer than a window is judged in windows of personQuoteWindow bytes, each
// starting personQuoteOverlap bytes before the last one ends. The overlap is
// several times the longest match the patterns can make, so every match lies
// whole inside some window, and the windows together read a paragraph about
// once, however long it is.
const (
	personQuoteWindow  = 64 << 10
	personQuoteOverlap = 4 << 10
)

// personContextWindow is how far before a match the persona and passive checks
// look: room for a persona's name, its comma and spacing ahead of the role, or
// a form of be or get ahead of the quoting word.
const personContextWindow = 64

// personSentenceWindow is how far before a role used as a label the check
// for a role shown something looks for another role in the same sentence.
const personSentenceWindow = 160

// personLabelNotSpeaking reports whether the text before a role used as a
// label shows the role is not speaking: a or an ends it (a persona), or to or
// a verb of asking or showing does with no other role in its sentence. before
// is at most personSentenceWindow bytes, so the check is bounded.
func personLabelNotSpeaking(before string) bool {
	if personPersonaArt.MatchString(before) {
		return true
	}
	if !personShownTo.MatchString(before) {
		return false
	}
	if i := strings.LastIndexAny(before, ".!?"); i >= 0 {
		before = before[i+1:]
	}
	return !personRoleWide.MatchString(before)
}

// personBlockStart is a line that opens a block of its own however it is
// spaced: a list item, a heading or a table row. A paragraph never runs on
// into it, so a quote never pairs across two list items.
var personBlockStart = regexp.MustCompile(`^(?:[-*+]\s|\d{1,9}[.)]\s|#{1,6}\s|\|)`)

// PersonQuote is one line of a text that attributes a quotation to a person:
// its 1-based line and the 1-based byte column its quotation opens at.
type PersonQuote struct{ Line, Column int }

// PersonQuotes returns each line of text a quotation of a person opens on, at
// most once per line. The text is judged a paragraph at a time, see
// personQuotesInLines.
func PersonQuotes(text string) []PersonQuote {
	return personQuotesInLines(strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n"))
}

// personQuotesInLines judges lines a paragraph at a time: a run of lines up to
// a blank line, joined by a space, so a quote the writer wrapped is judged
// whole. A list item, a heading, a table row and a code fence line each start
// a new paragraph. A line carrying the `abcd-lint:allow` waiver is
// deliberately illustrative: it passes, and it ends the paragraph before it.
// Line numbers are 1-based indexes into lines.
func personQuotesInLines(lines []string) []PersonQuote {
	var out []PersonQuote
	start := -1
	flush := func(end int) {
		if start >= 0 {
			for _, q := range personQuotesInParagraph(lines[start:end]) {
				q.Line += start
				out = append(out, q)
			}
		}
		start = -1
	}
	for i, l := range lines {
		t := strings.TrimLeft(l, " \t")
		switch {
		case strings.TrimSpace(l) == "" || strings.Contains(l, harnessLeakWaiver) || strings.Contains(l, harnessLeakAuditWaiver):
			flush(i)
			continue
		case personBlockStart.MatchString(t) || isFenceLine(t):
			flush(i)
		}
		if start < 0 {
			start = i
		}
	}
	flush(len(lines))
	return mergePersonQuotes(out, personReplyItems(lines))
}

// personReplyItems finds the lists of a role's quoted replies: a line that
// ends with a role's replies or answers introduces the list items after it,
// blank lines and indented continuation lines included, until a line that is
// neither. Each item that opens with a quotation, its code spans blanked, is
// one of the role's replies. A waived line ends the list.
func personReplyItems(lines []string) []PersonQuote {
	var out []PersonQuote
	open := false
	for i, l := range lines {
		if strings.Contains(l, harnessLeakWaiver) || strings.Contains(l, harnessLeakAuditWaiver) {
			open = false
			continue
		}
		if strings.TrimSpace(l) == "" {
			continue
		}
		t := strings.TrimLeft(l, " \t")
		if open {
			if m := personReplyItem.FindStringSubmatchIndex(blankCodeSpans(t)); m != nil {
				out = append(out, PersonQuote{Line: i + 1, Column: len(l) - len(t) + m[2] + 1})
			} else if len(t) == len(l) && !personListItem.MatchString(t) {
				open = false
			}
		}
		if personRepliesEnd.MatchString(blankCodeSpans(l)) {
			open = true
		}
	}
	return out
}

// mergePersonQuotes adds the findings of more to out, one per line at its
// first column, in line order.
func mergePersonQuotes(out, more []PersonQuote) []PersonQuote {
	if len(more) == 0 {
		return out
	}
	cols := map[int]int{}
	for _, q := range append(out, more...) {
		if c, ok := cols[q.Line]; !ok || q.Column < c {
			cols[q.Line] = q.Column
		}
	}
	merged := make([]PersonQuote, 0, len(cols))
	for line, c := range cols {
		merged = append(merged, PersonQuote{Line: line, Column: c})
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].Line < merged[j].Line })
	return merged
}

// isFenceLine reports whether a line, its indent trimmed, opens or closes a
// fenced code block: three backticks or three tildes.
func isFenceLine(t string) bool {
	return termsafe.LongestFenceRun(t[:min(3, len(t))], termsafe.FenceBacktick, termsafe.FenceTilde) == 3
}

// personQuotesInParagraph judges one paragraph, its lines joined by a space,
// and names each line a quotation opens on, once, at its first such column.
// Inline code spans are blanked first: a command or a pattern shown in
// backticks is code, not anyone's words.
func personQuotesInParagraph(lines []string) []PersonQuote {
	starts := make([]int, len(lines))
	for i, off := 1, len(lines[0])+1; i < len(lines); i++ {
		starts[i] = off
		off += len(lines[i]) + 1
	}
	para := blankCodeSpans(strings.Join(lines, " "))

	cols := map[int]int{}
	opens := func(off int) {
		li := sort.SearchInts(starts, off+1) - 1
		if c, ok := cols[li]; !ok || off-starts[li]+1 < c {
			cols[li] = off - starts[li] + 1
		}
	}
	// marks holds every quotation mark, so a quote-first match finds the mark
	// its quotation opened with.
	var marks []int
	for i, r := range para {
		if r == '"' || r == 0x201C || r == 0x201D {
			marks = append(marks, i)
		}
	}
	role := personRoleAnywhere.FindStringIndex(para)

	for _, w := range personWindows(len(para)) {
		text := para[w[0]:w[1]]
		// cut reports a match a window boundary may have made: one starting
		// at the window's first byte or ending at its last, where the
		// neighbouring byte is part of a word. The neighbouring window, which
		// overlaps this one, holds that match whole.
		cut := func(from, to int) bool {
			return (from == 0 && w[0] > 0 && isWordByte(para[w[0]-1])) ||
				(to == len(text) && w[1] < len(para) && isWordByte(para[w[1]]))
		}
		forward := personQuoteForward.FindAllStringSubmatchIndex(text, -1)
		forward = append(forward, personQuoteBracketed.FindAllStringSubmatchIndex(text, -1)...)
		for _, m := range forward {
			if cut(m[0], m[1]) {
				continue
			}
			// Each context check reads a fixed window ending at the role or
			// the quoting word, never the text ahead of it, so a paragraph of
			// ignored matches costs time in line with its length. The gap
			// between role and quoting word is at most 80 characters, so the
			// qualifier check reads a bounded span too.
			roleAt, roleEnd, markerAt := w[0]+m[2], w[0]+m[3], w[0]+m[4]
			persona := personaAppositive.MatchString(para[max(0, roleAt-personContextWindow):roleAt]) &&
				personaQualifier.MatchString(para[roleEnd:markerAt])
			if persona || passiveAhead.MatchString(para[max(roleEnd, markerAt-personContextWindow):markerAt]) {
				continue
			}
			opens(w[0] + openingMark(m, 6))
		}
		for _, m := range personQuoteClear.FindAllStringSubmatchIndex(text, -1) {
			if !cut(m[0], m[1]) && role != nil && role[1] <= w[0]+m[0] {
				opens(w[0] + openingMark(m, 2))
			}
		}
		for _, m := range personPossessiveWords.FindAllStringSubmatchIndex(text, -1) {
			if !cut(m[0], m[1]) {
				opens(w[0] + openingMark(m, 4))
			}
		}
		for _, m := range personRulingOf.FindAllStringSubmatchIndex(text, -1) {
			if !cut(m[0], m[1]) {
				opens(w[0] + m[2])
			}
		}
		for _, m := range personRoleLabel.FindAllStringSubmatchIndex(text, -1) {
			roleAt := w[0] + m[2]
			if !cut(m[0], m[1]) && !personLabelNotSpeaking(para[max(0, roleAt-personSentenceWindow):roleAt]) {
				opens(w[0] + m[4])
			}
		}
		for _, m := range personReplies.FindAllStringSubmatchIndex(text, -1) {
			if !cut(m[0], m[1]) {
				opens(w[0] + openingMark(m, 2))
			}
		}
		for _, m := range personQuoteBackward.FindAllStringSubmatchIndex(text, -1) {
			if cut(m[0], m[1]) {
				continue
			}
			if m[4] >= 0 && personAskedFor.MatchString(para[w[0]+m[4]:]) {
				continue
			}
			closeAt := w[0] + m[2]
			if i := sort.SearchInts(marks, closeAt) - 1; i >= 0 {
				opens(marks[i])
			} else {
				opens(closeAt)
			}
		}
	}
	// A line that leads with their own words: the anchored pattern reads a
	// bounded span from each line's start, never the paragraph after it.
	for _, at := range starts {
		if m := personOwnWordsLead.FindStringSubmatchIndex(para[at:]); m != nil {
			opens(at + openingMark(m, 2))
		}
	}

	out := make([]PersonQuote, 0, len(cols))
	for li, c := range cols {
		out = append(out, PersonQuote{Line: li + 1, Column: c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// openingMark is the offset of a match's opening quotation mark, read from
// personOpens' three groups starting at index i: the first of them that took
// part.
func openingMark(m []int, i int) int {
	if m[i] >= 0 {
		return m[i]
	}
	if m[i+2] >= 0 {
		return m[i+2]
	}
	return m[i+4]
}

// personWindows splits n bytes into the windows a paragraph is judged in: one
// window when it fits, otherwise windows of personQuoteWindow bytes, each
// starting personQuoteOverlap bytes before the one before it ends.
func personWindows(n int) [][2]int {
	if n <= personQuoteWindow {
		return [][2]int{{0, n}}
	}
	var out [][2]int
	for from := 0; ; from += personQuoteWindow - personQuoteOverlap {
		to := min(from+personQuoteWindow, n)
		out = append(out, [2]int{from, to})
		if to == n {
			return out
		}
	}
}

// isWordByte reports whether b is part of a word as \b reads it.
func isWordByte(b byte) bool {
	return b == '_' || '0' <= b && b <= '9' || 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// blankCodeSpans replaces the content of every code span in the text with
// spaces, so columns still point into the text as written. Spans are paired by
// termsafe's CodeSpanPairer, PairCodeSpan's rule over runs it lists once, so a
// paragraph of backtick runs that never close costs time in line with its
// length rather than a scan to its end for every run.
func blankCodeSpans(line string) string {
	if termsafe.LongestFenceRun(line, termsafe.FenceBacktick) == 0 {
		return line
	}
	isTick := func(i int) bool {
		return termsafe.LongestFenceRun(line[i:i+1], termsafe.FenceBacktick) == 1
	}
	pairer := termsafe.NewCodeSpanPairer(line)
	b := []byte(line)
	for i := 0; i < len(line); {
		if !isTick(i) {
			i++
			continue
		}
		end := i
		for end < len(line) && isTick(end) {
			end++
		}
		if span, ok := pairer.Pair(i, end); ok {
			for j := span.ContentStart; j < span.ContentEnd; j++ {
				b[j] = ' '
			}
			i = span.End
			continue
		}
		i = end
	}
	return string(b)
}

// ArmPersonQuoteDiff arms person_quote over a git revision or revision range,
// the one record-lint's -agent-diff flag carries: the question it answers is
// about a change, so the caller that knows the change supplies it.
func ArmPersonQuoteDiff(cfg Config, diffRange string) Config {
	rules := make(map[string]RuleConfig, len(cfg.Rules)+1)
	for k, v := range cfg.Rules {
		rules[k] = v
	}
	rc, ok := rules[rulePersonQuote]
	if !ok {
		return cfg
	}
	rc.DiffRange = diffRange
	rules[rulePersonQuote] = rc
	cfg.Rules = rules
	return cfg
}

// checkPersonQuote judges the markdown lines the armed range adds under the
// record roots and the rule's extra roots.
func checkPersonQuote(repoRoot string, roots []string, cfg RuleConfig) ([]Finding, error) {
	if cfg.DiffRange == "" {
		return nil, nil
	}
	if !agentDiffRangeRe.MatchString(cfg.DiffRange) {
		return nil, &configError{rulePersonQuote + ": diff range " + quote(cfg.DiffRange) +
			" is not a git revision or revision range; a value git would read as an option is refused"}
	}
	if !gitutil.InRepo(repoRoot) {
		return nil, nil
	}
	paths := append(append([]string(nil), roots...), cfg.ExtraRoots...)
	if len(paths) == 0 {
		return nil, nil
	}
	filters, err := gitutil.FilterOverrides(repoRoot)
	if err != nil {
		return nil, &configError{rulePersonQuote + ": reading the diff for " + quote(cfg.DiffRange) + ": " + err.Error()}
	}
	// -M whatever the repository's diff.renames says: a record a verb moves
	// between status folders carries its lines, and a move adds none of them.
	args := append(filters, "-c", "core.quotePath=false", "diff", "-U0", "-M", "--no-color", "--no-ext-diff", "--no-textconv",
		"--ignore-submodules=dirty", "--diff-filter=AMRC", cfg.DiffRange, "--")
	for _, p := range paths {
		args = append(args, filepath.ToSlash(p))
	}
	out, err := gitutil.RunCappedAsStored(repoRoot, maxChangedPathsBytes, args...)
	if err != nil {
		return nil, &configError{rulePersonQuote + ": reading the diff for " + quote(cfg.DiffRange) + ": " + err.Error()}
	}
	var findings []Finding
	for _, run := range addedRuns(addedLines(out)) {
		if !strings.HasSuffix(run[0].file, ".md") {
			continue
		}
		texts := make([]string, len(run))
		for i, a := range run {
			texts[i] = a.text
		}
		for _, q := range personQuotesInLines(texts) {
			a := run[q.Line-1]
			findings = append(findings, Finding{
				File: a.file, Line: a.line, RuleID: rulePersonQuote, Severity: cfg.Severity,
				Message: "this change adds a line that quotes a person (a role given a quoting word and then a quoted span); " +
					"no record carries what the product thinker, the technical facilitator or the person said as a quotation: " +
					PersonQuoteFix + " (add `" + harnessLeakWaiver + "` on the line if it is deliberately illustrative)",
			})
		}
	}
	return findings, nil
}

// addedRuns groups added lines into runs: consecutive lines of one file, each
// directly after the one before. A run is judged a paragraph at a time, so a
// quote a change wraps over its own added lines is judged whole.
func addedRuns(lines []addedLine) [][]addedLine {
	var runs [][]addedLine
	for i, a := range lines {
		if i > 0 && a.file == lines[i-1].file && a.line == lines[i-1].line+1 {
			runs[len(runs)-1] = append(runs[len(runs)-1], a)
			continue
		}
		runs = append(runs, []addedLine{a})
	}
	return runs
}

// addedLine is one line a unified diff adds, at its line in the new side.
type addedLine struct {
	file string
	line int
	text string
}

// addedLines reads the added lines out of a zero-context unified diff: each
// file's new-side path from its +++ header, each hunk's new-side start from its
// @@ header, and every + line after it. A +++ line is a header only between a
// file's diff --git line and its first hunk, so an added line that itself
// opens with ++ is read as the content it is.
func addedLines(diff string) []addedLine {
	var out []addedLine
	file, next, header := "", 0, false
	for _, l := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			file, next, header = "", 0, true
		case header && strings.HasPrefix(l, "+++ "):
			file = diffPath(strings.TrimPrefix(l, "+++ "))
		case strings.HasPrefix(l, "@@ "):
			next, header = hunkNewStart(l), false
		case !header && strings.HasPrefix(l, "+") && file != "" && next > 0:
			out = append(out, addedLine{file: file, line: next, text: l[1:]})
			next++
		}
	}
	return out
}

// diffPath is the repo-relative path a +++ header names, or "" for /dev/null.
// git ends the header with a tab when the path holds a space, quoted or not,
// and writes a path holding a quote mark, a backslash or a control byte in
// its C-quoted form; the tab is dropped first, then the quoting undone.
func diffPath(h string) string {
	h = strings.TrimSuffix(h, "\t")
	if strings.HasPrefix(h, `"`) {
		if u, err := strconv.Unquote(h); err == nil {
			h = u
		}
	}
	if h == "/dev/null" {
		return ""
	}
	return strings.TrimPrefix(h, "b/")
}

// hunkNewStart reads the new side's first line from a hunk header,
// "@@ -a,b +c,d @@", or 0 when it carries none.
func hunkNewStart(h string) int {
	i := strings.Index(h, " +")
	if i < 0 {
		return 0
	}
	rest := h[i+2:]
	if j := strings.IndexAny(rest, ", "); j >= 0 {
		rest = rest[:j]
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		return 0
	}
	return n
}
