package findings

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/recordid"
)

// read.go — the readings of a closing text (step 2 of spc-2611252115253843):
// the fixed block an agent ends its text with, and the words of the text
// around it. Both are crude on purpose: the hold and the landing read the
// list and not these readings, so a better reader replaces this one and
// changes neither. Nothing here touches the store; the caller puts what is
// found.

// The two bounds a reading holds.
const (
	// maxClosingBytes is the most of a closing text read: past it, its last
	// part is read, and one entry says so.
	maxClosingBytes = 256 << 10
	// maxFoundPerText is the most entries one closing text gives, the
	// block's kept ahead of the words'; one more holds the count of the rest.
	maxFoundPerText = 32
	// faultReach is how near a fault word the second set's words must stand,
	// in characters, on the same line.
	faultReach = 40
	// maxWordsLineBytes is the most of one line the words read: its start.
	maxWordsLineBytes = 4 << 10
	// maxIDsPerLine and maxIDsPerText bound the record ids one reading asks
	// the records about: on one words line, and in the whole text, block and
	// words together. Each id is asked once.
	maxIDsPerLine = 8
	maxIDsPerText = 64
)

// BlockInfo is the info string of the fence the block is written in.
const BlockInfo = "abcd-findings"

// Standing answers what a reading asks of the records: a block's captured or
// settled claim (Answer), and whether a words line naming id is passed by it,
// an open issue, an open spec, or a draft or planned intent (Passes).
// *Records is the one production uses.
type Standing interface {
	Answer(act Act, id string) (Answer, error)
	Passes(id string) (bool, error)
}

// ReadInput is one closing text and what judges it.
type ReadInput struct {
	Text string
	// BlockOnly reads the block and not the words: a review role's return,
	// and an answer in a chain of held stops. A text with a Verdict heading
	// is read so whatever this says.
	BlockOnly bool
	// Records answers the block's claims and passes a words line naming an
	// open record. Nil holds no claim and passes no line.
	Records Standing
	// Handles are the list's handles: a words line naming one is passed.
	Handles map[string]bool
}

// Found is one entry a reading made, before it is put: its kind, its text,
// whether the words alone made it, and its index in the reading, the
// position a withheld entry is named by.
type Found struct {
	Kind  Kind
	Text  string
	Words bool
	Index int
}

// Reading is what one closing text gave.
type Reading struct {
	Found []Found
	// Block is true where a block ended the text.
	Block bool
}

// reviewRoles are the review roles whose return is read for the block alone.
var reviewRoles = []string{"ruthless-reviewer", "security-reviewer", "docs-currency-reviewer"}

// isReviewRole reports whether agentType is a review role, with or without a
// plugin's prefix.
func isReviewRole(agentType string) bool {
	if _, rest, ok := strings.Cut(agentType, ":"); ok {
		agentType = rest
	}
	for _, r := range reviewRoles {
		if agentType == r {
			return true
		}
	}
	return false
}

// clearingActs are the acts a session may take to clear an entry of kind, in
// the kind table's order: a receipt is the landing's, never a session's.
func clearingActs(k Kind) []Act {
	var out []Act
	for _, a := range clears[k] {
		if a != ActReceipt {
			out = append(out, a)
		}
	}
	return out
}

// ReadClosingText reads one closing text: the block where one ends it, then,
// unless the text is read for the block alone, the words of every line
// outside fences, quotes and code spans.
func ReadClosingText(in ReadInput) Reading {
	if in.Records != nil {
		in.Records = newAsker(in.Records)
	}
	text := strings.ReplaceAll(in.Text, "\r\n", "\n")
	var out Reading
	var found []Found
	if len(text) > maxClosingBytes {
		text = strings.ToValidUTF8(text[len(text)-maxClosingBytes:], "")
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			text = text[i+1:]
		}
		found = append(found, Found{Kind: KindLine, Words: true,
			Text: fmt.Sprintf("the closing text was past %d KiB, so only its last %d KiB were read", maxClosingBytes>>10, maxClosingBytes>>10)})
	}
	lines := strings.Split(text, "\n")
	body, blockLines, ok := splitBlock(lines)
	if ok {
		out.Block = true
	}
	blockOnly := in.BlockOnly || hasVerdictHeading(body)
	if !blockOnly {
		found = append(found, readWords(body, in)...)
	}
	if ok {
		found = append(found, readBlock(blockLines, in.Records)...)
	}
	if len(found) > maxFoundPerText {
		// The block's entries are kept first, and the words' fill what is
		// left, each in the order read.
		keep := make([]bool, len(found))
		n := 0
		for _, words := range []bool{false, true} {
			for i, f := range found {
				if f.Words == words && n < maxFoundPerText {
					keep[i] = true
					n++
				}
			}
		}
		kept := make([]Found, 0, maxFoundPerText+1)
		rest, words := 0, true
		for i, f := range found {
			if keep[i] {
				kept = append(kept, f)
				continue
			}
			rest++
			words = words && f.Words
		}
		found = append(kept, Found{Kind: KindLine, Words: words,
			Text: fmt.Sprintf("%d more entries this closing text gave were not put", rest)})
	}
	for i := range found {
		found[i].Index = i
	}
	out.Found = found
	return out
}

// fenceRe is a fence line: up to three spaces, then three or more backticks
// or tildes, and the info string.
var fenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})\\s*(.*?)\\s*$")

// isClosingFence reports whether ln closes a fence opened with open.
func isClosingFence(ln, open string) bool {
	m := fenceRe.FindStringSubmatch(ln)
	return m != nil && m[1][0] == open[0] && len(m[1]) >= len(open) && m[2] == ""
}

// splitBlock parts lines into the text before the block and the block's own
// lines. ok is false where no block ends the text: its last line, blank lines
// aside, closes a fence whose info string is BlockInfo, with no fence line
// between them.
func splitBlock(lines []string) (body, blockLines []string, ok bool) {
	end := len(lines) - 1
	for end >= 0 && strings.TrimSpace(lines[end]) == "" {
		end--
	}
	if end < 1 {
		return lines, nil, false
	}
	for i := end - 1; i >= 0; i-- {
		m := fenceRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		if m[2] != BlockInfo || !isClosingFence(lines[end], m[1]) {
			return lines, nil, false
		}
		return lines[:i], lines[i+1 : end], true
	}
	return lines, nil, false
}

// verdictHeadingRe is a Verdict heading, as the loop's and the landing's
// readers of a return find one.
var verdictHeadingRe = regexp.MustCompile(`(?i)^ {0,3}#{1,6}\s+verdict\s*#*\s*$`)

func hasVerdictHeading(lines []string) bool {
	for _, ln := range outsideFences(lines) {
		if verdictHeadingRe.MatchString(ln) {
			return true
		}
	}
	return false
}

// outsideFences is lines with every fenced line, the fences included, blanked.
func outsideFences(lines []string) []string {
	out := make([]string, len(lines))
	open := ""
	for i, ln := range lines {
		if open != "" {
			if isClosingFence(ln, open) {
				open = ""
			}
			continue
		}
		if m := fenceRe.FindStringSubmatch(ln); m != nil {
			open = m[1]
			continue
		}
		out[i] = ln
	}
	return out
}

// The block's lines.
var (
	capturedRe = regexp.MustCompile(`^captured\s+(iss-[0-9]+)\s*:\s*(\S.*)$`)
	settledRe  = regexp.MustCompile(`^settled\s+([a-z]+-[0-9]+)\s*:\s*(\S.*)$`)
	refutedRe  = regexp.MustCompile(`^refuted\s*:\s*(\S.*?)\s*;\s*test\s*:\s*(\S.*)$`)
	stateRe    = regexp.MustCompile(`^(handed-up|untested|doubt)\s*:\s*(\S.*)$`)
)

// readBlock is the entries the block's lines put.
func readBlock(lines []string, records Standing) []Found {
	var out []Found
	for _, raw := range lines {
		ln := strings.TrimSpace(raw)
		// A list marker before a line is read past.
		for _, mark := range []string{"- ", "* "} {
			ln = strings.TrimSpace(strings.TrimPrefix(ln, mark))
		}
		if ln == "" {
			continue
		}
		switch {
		case ln == "none" || ln == "private":
		case refutedRe.MatchString(ln):
		case capturedRe.MatchString(ln):
			m := capturedRe.FindStringSubmatch(ln)
			if f, ok := claim(records, ActCaptured, m[1], ln); ok {
				out = append(out, f)
			}
		case settledRe.MatchString(ln):
			m := settledRe.FindStringSubmatch(ln)
			if f, ok := claim(records, ActSettled, m[1], ln); ok {
				out = append(out, f)
			}
		case stateRe.MatchString(ln):
			m := stateRe.FindStringSubmatch(ln)
			out = append(out, Found{Kind: Kind(m[1]), Text: m[2]})
		default:
			out = append(out, Found{Kind: KindLine, Text: ln})
		}
	}
	return out
}

// claim is the known entry a captured or settled line puts when its record
// does not answer it, naming the state found; ok is false where it holds.
func claim(records Standing, act Act, id, line string) (Found, bool) {
	if records == nil {
		return Found{Kind: KindKnown, Text: fmt.Sprintf("%s (%s could not be checked: no records were read)", line, id)}, true
	}
	ans, err := records.Answer(act, id)
	if err != nil {
		return Found{Kind: KindKnown, Text: fmt.Sprintf("%s (%s could not be checked: %v)", line, id, err)}, true
	}
	if ans.Holds {
		return Found{}, false
	}
	return Found{Kind: KindKnown, Text: fmt.Sprintf("%s (%s is %s on %s, which does not answer %s)", line, id, ans.State, orNowhere(ans.Where), act)}, true
}

// The words. A word's edges are anything but a letter, a digit, an
// underscore or a hyphen, so "non-flaky" and "preexisting" are no match.
const (
	edgeL = `(?:^|[^\p{L}\p{N}_-])`
	edgeR = `(?:$|[^\p{L}\p{N}_-])`
)

func phrases(ps ...string) *regexp.Regexp {
	alt := make([]string, len(ps))
	for i, p := range ps {
		alt[i] = strings.Join(strings.Fields(regexp.QuoteMeta(p)), `\s+`)
	}
	return regexp.MustCompile(`(?i)` + edgeL + `(` + strings.Join(alt, "|") + `)` + edgeR)
}

var (
	// aloneRe is the first set: each lists its line alone.
	aloneRe = phrases("pre-existing", "flaky", "left for later", "tracked by", "carried to a later change")
	// nearRe is the second set: each lists its line only within faultReach
	// characters of a fault word on the same line.
	nearRe  = phrases("known", "skipped", "follow-up", "accepted", "unrelated", "deferred", "out of scope", "worked around")
	faultRe = phrases("failure", "failures", "fault", "faults", "bug", "bugs", "defect", "defects", "error", "errors",
		"finding", "findings", "regression", "regressions", "flake", "flakes", "drift", "drifts")
	// stillFailsRe and testWordRe make a check of a test or a check that
	// still fails: the word test or check, or a Go test's name.
	stillFailsRe = phrases("still fails", "still failing", "still fail")
	testWordRe   = regexp.MustCompile(edgeL + `((?i:tests?|checks?)|Test[A-Z0-9_][\p{L}\p{N}_]*)` + edgeR)
	// citedRe is a record id a line names; handleWordRe a handle.
	citedRe      = regexp.MustCompile(`(?i)\b(?:iss|spc|itd)-[0-9]+\b`)
	handleWordRe = regexp.MustCompile(`\bf-[0-9a-f]{8}\b`)
)

// readWords is the entries the words of lines make, one for each line.
func readWords(lines []string, in ReadInput) []Found {
	var out []Found
	for _, ln := range outsideFences(lines) {
		if strings.HasPrefix(strings.TrimLeft(ln, " "), ">") {
			continue
		}
		plain := withoutCodeSpans(lineStart(ln, maxWordsLineBytes))
		kind := Kind("")
		switch {
		case near(plain, stillFailsRe, testWordRe):
			kind = KindCheck
		case aloneRe.MatchString(plain) || near(plain, nearRe, faultRe):
			kind = KindLine
		default:
			continue
		}
		if passed(plain, in) {
			continue
		}
		out = append(out, Found{Kind: kind, Text: strings.Join(strings.Fields(ln), " "), Words: true})
	}
	return out
}

// near reports whether a match of a and one of b stand within faultReach
// characters of each other on line. Each set's matches are in order and do
// not overlap, so one pass over both finds, for each match of a, the nearest
// of b before it and after it; a gap is judged by its bytes first, and its
// characters counted only where the bytes alone cannot say.
func near(line string, a, b *regexp.Regexp) bool {
	as := a.FindAllStringSubmatchIndex(line, -1)
	if as == nil {
		return false
	}
	bs := b.FindAllStringSubmatchIndex(line, -1)
	j := 0
	for _, x := range as {
		xs, xe := x[2], x[3]
		// bs[j] is the first match of b that does not end by xs.
		for j < len(bs) && bs[j][3] <= xs {
			j++
		}
		if j > 0 && inReach(line[bs[j-1][3]:xs]) {
			return true
		}
		if j < len(bs) {
			if ys := bs[j][2]; ys < xe || inReach(line[xe:ys]) {
				return true
			}
		}
	}
	return false
}

// inReach reports whether gap is faultReach characters or fewer: a character
// is one to four bytes, so most gaps are judged by their length alone.
func inReach(gap string) bool {
	switch {
	case len(gap) <= faultReach:
		return true
	case len(gap) > utf8.UTFMax*faultReach:
		return false
	}
	return utf8.RuneCountInString(gap) <= faultReach
}

// lineStart is ln's first n bytes at most, cut where a character starts.
func lineStart(ln string, n int) string {
	if len(ln) <= n {
		return ln
	}
	for n > 0 && !utf8.RuneStart(ln[n]) {
		n--
	}
	return ln[:n]
}

// withoutCodeSpans is line with each code span, its backticks included,
// taken out; an unmatched run of backticks is left as it stands.
func withoutCodeSpans(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		run := line[i:j]
		end := strings.Index(line[j:], run)
		if end < 0 {
			b.WriteString(run)
			i = j
			continue
		}
		b.WriteByte(' ')
		i = j + end + len(run)
	}
	return b.String()
}

// passed reports whether line names a handle of the list or a record the
// records pass. A question the records cannot answer passes nothing.
func passed(line string, in ReadInput) bool {
	for _, h := range handleWordRe.FindAllString(line, -1) {
		if in.Handles[h] {
			return true
		}
	}
	if in.Records == nil {
		return false
	}
	seen := map[string]bool{}
	for _, id := range citedRe.FindAllString(line, -1) {
		canon := recordid.CanonCitedID(id)
		if canon == "" || seen[canon] {
			continue
		}
		if len(seen) == maxIDsPerLine {
			break
		}
		seen[canon] = true
		if ok, err := in.Records.Passes(canon); err == nil && ok {
			return true
		}
	}
	return false
}

// errTooManyIDs is the answer to a question past a reading's bound.
var errTooManyIDs = fmt.Errorf("more than %d record ids in one closing text were asked about", maxIDsPerText)

// asker is Standing as one reading asks it: each question asked once, and at
// most maxIDsPerText ids asked about; past them every new question is
// errTooManyIDs, which passes no line and holds no claim.
type asker struct {
	s       Standing
	asked   map[string]bool
	answers map[string]askedAnswer
	passes  map[string]askedPass
}

type askedAnswer struct {
	a   Answer
	err error
}

type askedPass struct {
	ok  bool
	err error
}

func newAsker(s Standing) *asker {
	return &asker{s: s, asked: map[string]bool{}, answers: map[string]askedAnswer{}, passes: map[string]askedPass{}}
}

// admit reports whether a new question on id may be asked, counting it.
func (k *asker) admit(id string) bool {
	if !k.asked[id] && len(k.asked) == maxIDsPerText {
		return false
	}
	k.asked[id] = true
	return true
}

func (k *asker) Answer(act Act, id string) (Answer, error) {
	key := string(act) + " " + id
	if got, ok := k.answers[key]; ok {
		return got.a, got.err
	}
	if !k.admit(id) {
		return Answer{}, errTooManyIDs
	}
	a, err := k.s.Answer(act, id)
	k.answers[key] = askedAnswer{a, err}
	return a, err
}

func (k *asker) Passes(id string) (bool, error) {
	if got, ok := k.passes[id]; ok {
		return got.ok, got.err
	}
	if !k.admit(id) {
		return false, errTooManyIDs
	}
	ok, err := k.s.Passes(id)
	k.passes[id] = askedPass{ok, err}
	return ok, err
}
