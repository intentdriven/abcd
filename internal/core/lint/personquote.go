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

// personQuoted is a quoted span, straight or curly.
const personQuoted = `["\x{201C}][^"\x{201C}\x{201D}\n]+["\x{201D}]`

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

// personQuoteLineCap is the most of one line the pattern reads: a longer line
// is judged on its first personQuoteLineCap bytes. No record or commit line
// comes near it, and it bounds what one line can cost.
const personQuoteLineCap = 64 << 10

// personContextWindow is how far before a match the persona and passive checks
// look: room for a persona's name, its comma and spacing ahead of the role, or
// a form of be or get ahead of the quoting word.
const personContextWindow = 64

// PersonQuote is one line of a text that attributes a quotation to a person:
// its 1-based line and the 1-based byte column the attribution starts at.
type PersonQuote struct{ Line, Column int }

// PersonQuotes returns each line of text that attributes a quotation to a
// person, at most once per line. A line carrying the `abcd-lint:allow` waiver
// is deliberately illustrative and passes.
func PersonQuotes(text string) []PersonQuote {
	var out []PersonQuote
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if col, ok := personQuoteOnLine(line); ok {
			out = append(out, PersonQuote{Line: i + 1, Column: col})
		}
	}
	return out
}

// personQuoteOnLine reports the column the first quotation of a person on line
// starts at. Inline code spans are blanked first: a command or a pattern shown
// in backticks is code, not anyone's words.
func personQuoteOnLine(line string) (int, bool) {
	if strings.Contains(line, harnessLeakWaiver) || strings.Contains(line, harnessLeakAuditWaiver) {
		return 0, false
	}
	if len(line) > personQuoteLineCap {
		line = line[:personQuoteLineCap]
	}
	line = blankCodeSpans(line)
	for _, m := range personQuoteForward.FindAllStringSubmatchIndex(line, -1) {
		// Each context check reads a fixed window ending at the role or the
		// quoting word, never the line ahead of it, so a line of ignored
		// matches costs time in line with its length.
		// The gap between role and quoting word is at most 80 characters,
		// so the qualifier check reads a bounded span too.
		persona := personaAppositive.MatchString(line[max(0, m[2]-personContextWindow):m[2]]) &&
			personaQualifier.MatchString(line[m[3]:m[4]])
		if persona || passiveAhead.MatchString(line[max(m[3], m[4]-personContextWindow):m[4]]) {
			continue
		}
		return m[2] + 1, true
	}
	if m := personQuoteClear.FindStringSubmatchIndex(line); m != nil {
		return m[2] + 1, true
	}
	if m := personQuoteBackward.FindStringIndex(line); m != nil {
		return m[0] + 1, true
	}
	return 0, false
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
	for _, a := range addedLines(out) {
		if !strings.HasSuffix(a.file, ".md") {
			continue
		}
		if _, ok := personQuoteOnLine(a.text); ok {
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
