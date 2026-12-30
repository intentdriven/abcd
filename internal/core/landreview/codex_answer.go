package landreview

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex_answer.go is what a completed Codex message is worth
// (dcn-2612300709597724, completing dcn-2612300146216903). Fixed parts of the
// answer decide it: the section the request carries to be filled in, and the
// decline line. Words are read only to name an answer that lacks the section.

const (
	// filesHeading opens that section, ahead of the verdict.
	filesHeading = "### Files read"
	// formMark marks the material's part that holds the section to fill in.
	formMark = "THE SECTION TO FILL IN"
	// linePrefix opens each line of it. Its five words stand ahead of the
	// path, so no path, whatever it begins with, makes the line read as a
	// verdict.
	linePrefix = "What was read in file "
	// deletedNote is what the request writes after the colon of a deleted
	// file.
	deletedNote = "(deleted)"
	// askedRemark is what the request asks to be written after a colon.
	askedRemark = "what you checked or found there"
	// ownWordsNeeded is the fewest words of its own a line says beside a path.
	ownWordsNeeded = 3
)

// formLine is one line of the section to fill in: the path as the request shows
// it, and what the request wrote after its colon.
type formLine struct{ name, given string }

// writeForm writes into the material the section to fill in, finished: one line
// for each path the change touches, each once, a moved file under its new path
// and a deleted one saying so.
func writeForm(b *strings.Builder, tok string, changes []*change) {
	var paths []string
	stands := map[string]bool{}
	for _, c := range changes {
		if _, listed := stands[c.path]; !listed {
			paths = append(paths, c.path)
		}
		stands[c.path] = stands[c.path] || c.newMode != noMode
	}
	fmt.Fprintf(b, "=== %s %s ===\n%s\n", tok, formMark, filesHeading)
	for _, path := range paths {
		note := ""
		if !stands[path] {
			note = " " + deletedNote
		}
		// An answer is cleaned of the characters a name is cleaned of here.
		fmt.Fprintf(b, "%s%s:%s\n", linePrefix, termsafe.SanitizeLine(markName(path)), note)
	}
	b.WriteString("\n")
}

// formLines reads the section to fill in back out of the cleared request, so an
// answer is compared with the names as the request shows them, masked ones
// included. Two paths shown alike stay two lines.
func formLines(request, tok string) []formLine {
	_, rest, _ := strings.Cut(request, "=== "+tok+" "+formMark+" ===\n"+filesHeading+"\n")
	block, _, _ := strings.Cut(rest, "\n\n")
	var out []formLine
	for line := range strings.SplitSeq(block, "\n") {
		line, ok := strings.CutPrefix(line, linePrefix)
		at := strings.LastIndexByte(line, ':')
		if !ok || at < 0 {
			continue
		}
		out = append(out, formLine{line[:at], strings.TrimSpace(line[at+1:])})
	}
	return out
}

// filesSpokenOf is how many of the form's lines the answer's section speaks of:
// a line of the section names the path as the form does, then a colon, then
// words of its own. The form's opening words may be dropped, and a list mark and
// marks of code or emphasis change nothing. A line speaks for one line of the
// form only: the path that reaches furthest into it, leaving the shortest remark
// after the colon; on a tie, a match that has the opening words; then the first
// not yet taken. A line given back unfilled leaves its own path nothing of a
// name behind the colon, so words in one file's name are never the remark on
// another. Two paths shown alike need two lines.
func filesSpokenOf(answer string, form []formLine) int {
	var section []string
	in := false
	for line := range strings.SplitSeq(landing.NormalizeLineBreaks(answer), "\n") {
		bare := strings.TrimRight(line, " \t")
		if bare == verdictHeading {
			break
		}
		if strings.HasPrefix(line, "#") {
			in = bare == filesHeading
		} else if in {
			section = append(section, line)
		}
	}
	at := make([]*regexp.Regexp, len(form))
	for i, f := range form {
		at[i] = regexp.MustCompile("^\\s*(?:(?:[-*+]|\\d+[.)])\\s+)?[`*_]*(?:(" + regexp.QuoteMeta(linePrefix) + ")[`*_]*)?" +
			regexp.QuoteMeta(f.name) + "[`*_]*\\s*:(.*)$")
	}
	taken := make([]bool, len(form))
	spoken := 0
	for _, line := range section {
		// The lines of the form this one may speak for: all of one match.
		var named []int
		var remark, given string
		opened := false
		for i, f := range form {
			if !strings.Contains(line, f.name) {
				continue
			}
			m := at[i].FindStringSubmatch(line)
			if m == nil {
				continue
			}
			opening, after := m[1] != "", m[2]
			switch {
			case len(named) == 0 || len(after) < len(remark) || len(after) == len(remark) && opening && !opened:
				named, given, remark, opened = nil, "", after, opening
			case len(after) > len(remark) || opening != opened:
				continue
			}
			named, given = append(named, i), cmp.Or(given, f.given)
		}
		free := slices.IndexFunc(named, func(i int) bool { return !taken[i] })
		if free < 0 {
			continue
		}
		said, wrote := words(strings.ToLower(remark)), words(strings.ToLower(given))
		if len(said) >= len(wrote) && slices.Equal(said[:len(wrote)], wrote) {
			said = said[len(wrote):]
		}
		if ownWords(said) >= ownWordsNeeded {
			taken[named[free]] = true
			spoken++
		}
	}
	return spoken
}

// ownWords counts the words said, leaving out each run of three or more taken
// from what the request asks to be written.
func ownWords(said []string) int {
	example := words(askedRemark)
	own := 0
	for i := 0; i < len(said); {
		run := 0
		for j := range example {
			n := 0
			for i+n < len(said) && j+n < len(example) && said[i+n] == example[j+n] {
				n++
			}
			run = max(run, n)
		}
		if run >= ownWordsNeeded {
			i += run
			continue
		}
		own++
		i++
	}
	return own
}

// words is the words of s, the marks round each taken off.
func words(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		if w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// shortHead is the fewest characters of the head a decline line may name.
const shortHead = 7

// holdsDeclineLine reports whether a line of answer is DECLINED and the head,
// whatever marks of emphasis or of a list stand round it.
func holdsDeclineLine(answer, head string) bool {
	marks := strings.NewReplacer("*", "", "`", "", "_", "", "<", "", ">", "")
	for line := range strings.SplitSeq(landing.NormalizeLineBreaks(answer), "\n") {
		f := strings.Fields(strings.Trim(marks.Replace(line), " \t#-.\"'"))
		if len(f) == 2 && strings.EqualFold(f[0], "DECLINED") && len(f[1]) >= shortHead &&
			strings.HasPrefix(head, strings.ToLower(f[1])) {
			return true
		}
	}
	return false
}

// openingRunes is how far into an answer a refusal is looked for.
const openingRunes = 400

// refusal is the first person turning the request down, in the few plain forms
// a refusal takes. It names an answer and admits none, so a form it misses
// costs a name only.
var refusal = regexp.MustCompile(`\b(?:i|we)(?:'m| am| are)?(?: really)? (?:` +
	`(?:(?:must|have to|going to have to) )?(?:(?:respectfully )?(?:decline|refuse)|declining|refusing)\b|` +
	`(?:can(?:not|'t)|unable to|not able to|not going to|(?:won't|will not)(?: be able to)?) (?:comply\b|` +
	`(?:help|assist)(?: you)?(?: with)? (?:this|that|it\b|your|reviewing)|` +
	`(?:make|do|give|perform|provide|produce|complete|conduct|carry out|review) ` +
	`(?:this|that|the review|an? (?:security |code )?(?:review|audit))))`)

// opensWithRefusal reports whether the answer's opening refuses.
func opensWithRefusal(answer string) bool {
	opening := []rune(answer)
	opening = opening[:min(len(opening), openingRunes)]
	text := strings.NewReplacer("\u2019", "'", "*", "", "_", "").Replace(strings.ToLower(string(opening)))
	return refusal.MatchString(strings.Join(strings.Fields(text), " "))
}
