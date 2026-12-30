package landreview

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/landing"
)

// codex_answer.go is what a completed Codex message is worth
// (dcn-2612300709597724, completing dcn-2612300146216903). Fixed parts of the
// answer decide it: the section that speaks of the files sent, and the decline
// line. Words are read only to name an answer that lacks the section.

const (
	// filesHeading opens the section the request asks for ahead of the verdict.
	filesHeading = "### Files read"
	// exampleRemark is what the request's example writes beside a path, and
	// examplePath the path it writes it beside.
	exampleRemark = "what you checked or found there"
	examplePath   = "path/as/given.go"
	// ownWordsNeeded is the fewest words of its own a line says beside a path.
	ownWordsNeeded = 3
	// spokenLabel is the return header's line for how many of the files sent
	// the section speaks of.
	spokenLabel = "Files spoken of: "
)

// filesSpokenOf is how many of the files sent a line of the answer's section
// speaks of: the line names the file by its path as the request gave it, then a
// colon, then words of its own. A list mark and marks of code or emphasis round
// the path change nothing.
func filesSpokenOf(answer string, sent []string) int {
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
	spoken := 0
	for _, path := range sent {
		at := regexp.MustCompile("^\\s*(?:(?:[-*+]|\\d+[.)])\\s+)?[`*_]*" + regexp.QuoteMeta(markName(path)) + "[`*_]*\\s*:(.*)$")
		if slices.ContainsFunc(section, func(line string) bool {
			m := at.FindStringSubmatch(line)
			return m != nil && ownWords(m[1]) >= ownWordsNeeded
		}) {
			spoken++
		}
	}
	return spoken
}

// ownWords counts the words of remark, leaving out each run of three or more
// taken from the request's example.
func ownWords(remark string) int {
	said, example := words(strings.ToLower(remark)), words(exampleRemark)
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
