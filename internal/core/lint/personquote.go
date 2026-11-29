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

// personRole is a human role: the product thinker, the technical facilitator or
// the person, with the definite article (a press release's "a product thinker"
// describes a persona), or the abbreviations PT and TF, upper case only.
// The curly apostrophe and quotation marks are spelled as RE2 escapes
// (U+2019, U+201C, U+201D) so the source carries none.
const personRole = `(?:\b(?i:the\s+(?:product\s+thinker|technical\s+facilitator|person))|\b(?:PT|TF))(?:'s|\x{2019}s)?\b`

// personMarker is a quoting word: a verb of saying in the past tense, or a
// marker that the words are kept as given. The present tense is left out: a
// criterion's "Given the person writes "I'm away"" describes a scenario, not
// something anyone said.
const personMarker = `\b(?i:said|wrote|asked|ruled|replied|answered|put\s+it|verbatim|word[\s-]+for[\s-]+word|in\s+(?:their|his|her)\s+(?:own\s+)?words)\b`

// personClearMarker is a marker that says outright the words are kept as
// given: verbatim, word for word, in their own words, as given. Unlike a verb
// of saying it reads as nothing but a quotation, so the role may stand
// anywhere earlier on the line.
const personClearMarker = `\b(?i:verbatim|word[\s-]+for[\s-]+word|in\s+(?:their|his|her)\s+(?:own\s+)?words|as\s+given)\b`

// personQuoted is a quoted span, straight or curly, its opening mark captured.
const personQuoted = `(["\x{201C}])[^"\x{201C}\x{201D}\n]+["\x{201D}]`

// personQuoteTail is what follows a quoting word: nothing but punctuation and
// at most one joining word (that, this, it, as follows, in full), then the
// quoted span. The span must follow the word closely: "ruled that the "Ship"
// label stays" quotes an interface label, not the person.
const personQuoteTail = `[\s:,;—–-]*(?:(?i:that|this|it|as\s+follows|in\s+full)[\s:,;—–-]*)?` + personQuoted

var (
	// personQuoteForward is the role, then within the same sentence and 80
	// characters a quoting word, then the tail.
	personQuoteForward = regexp.MustCompile(`(` + personRole + `)[^.!?"\x{201C}\x{201D}\n]{0,80}?(` + personMarker + `)` +
		personQuoteTail)

	// personQuoteClear is the role anywhere earlier on the line, then a clear
	// marker and the tail: a planning entry that names the role, asks a long
	// question with its options and a quoted phrase, and then gives the answer
	// in their own words is still a quotation of the role.
	personQuoteClear = regexp.MustCompile(`(` + personRole + `)[^\n]*?` + personClearMarker + personQuoteTail)

	// personQuoteBackward is the quoted span, then either the role and a
	// quoting word that ends its clause ("No exceptions," the product thinker
	// ruled.), or the quoting word and then the role ("No exceptions," said
	// the product thinker). The clause end keeps an interface label before
	// the role asking for something ("Ready", the product thinker asked for
	// the queue) clear. A persona's quote is written said Iris, a product
	// thinker, so it never matches.
	personQuoteBackward = regexp.MustCompile(personQuoted + `[\s,;:—–-]*(?:(?:` + personRole + `)\s+` + personMarker +
		`(?:\s*[.,;:!?—–-]|\s*$)|` + personMarker + `\s+(?:` + personRole + `))`)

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

// personQuoteParagraphCap is the most of one paragraph the pattern reads: a
// longer paragraph is judged on its first personQuoteParagraphCap bytes. No
// record or commit paragraph comes near it, and it bounds what one paragraph
// can cost.
const personQuoteParagraphCap = 64 << 10

// personContextWindow is how far before a match the persona and passive checks
// look: room for a persona's name, its comma and spacing ahead of the role, or
// a form of be or get ahead of the quoting word.
const personContextWindow = 64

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
	return out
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
	para := strings.Join(lines, " ")
	if len(para) > personQuoteParagraphCap {
		para = para[:personQuoteParagraphCap]
	}
	para = blankCodeSpans(para)

	cols := map[int]int{}
	opens := func(off int) {
		li := sort.SearchInts(starts, off+1) - 1
		if c, ok := cols[li]; !ok || off-starts[li]+1 < c {
			cols[li] = off - starts[li] + 1
		}
	}
	for _, m := range personQuoteForward.FindAllStringSubmatchIndex(para, -1) {
		// Each context check reads a fixed window ending at the role or the
		// quoting word, never the text ahead of it, so a paragraph of ignored
		// matches costs time in line with its length. The gap between role
		// and quoting word is at most 80 characters, so the qualifier check
		// reads a bounded span too.
		persona := personaAppositive.MatchString(para[max(0, m[2]-personContextWindow):m[2]]) &&
			personaQualifier.MatchString(para[m[3]:m[4]])
		if persona || passiveAhead.MatchString(para[max(m[3], m[4]-personContextWindow):m[4]]) {
			continue
		}
		opens(m[6])
	}
	for _, m := range personQuoteClear.FindAllStringSubmatchIndex(para, -1) {
		opens(m[4])
	}
	for _, m := range personQuoteBackward.FindAllStringSubmatchIndex(para, -1) {
		opens(m[2])
	}

	out := make([]PersonQuote, 0, len(cols))
	for li, c := range cols {
		out = append(out, PersonQuote{Line: li + 1, Column: c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// blankCodeSpans replaces the content of every code span on the line with
// spaces, so columns still point into the line as written. Spans are paired by
// termsafe.PairCodeSpan, the tree's one pairer, walking each backtick run whole.
func blankCodeSpans(line string) string {
	if termsafe.LongestFenceRun(line, termsafe.FenceBacktick) == 0 {
		return line
	}
	isTick := func(i int) bool {
		return termsafe.LongestFenceRun(line[i:i+1], termsafe.FenceBacktick) == 1
	}
	b := []byte(line)
	for i := 0; i < len(line); {
		if !isTick(i) {
			i++
			continue
		}
		if span, ok := termsafe.PairCodeSpan(line, i); ok {
			for j := span.ContentStart; j < span.ContentEnd; j++ {
				b[j] = ' '
			}
			i = span.End
			continue
		}
		for i < len(line) && isTick(i) {
			i++
		}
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
