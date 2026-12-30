package question

import (
	"regexp"
	"strings"
	"unicode"
)

// A code name is a word only a reader of the source knows, which the register
// rule keeps from the product thinker (iss-2611241109321287): a snake_case
// word, a camelCase word with at least two inner capitals, a name written as
// a call, or a source path. Their question names products and files too, so
// what a person writes for those passes: a name with one inner capital
// (iPhone, eBay, GitHub), or ending in OS (macOS), a name opening on i or e
// with a bracket run on after it (iPad), a file name a common camera or phone
// writes (IMG_4032), a web address, a social
// handle, a picture or a document (report.pdf), and whatever stands in
// quotation marks or on a quoted line, which are the words of their own
// product. Where a pattern cannot tell, the word passes: turning away an
// honest question hurts the person more than a code name that gets through.

// sourceEndings are the file endings only source carries.
const sourceEndings = `go|tsx?|jsx|rb|java|kt|swift|cpp|hpp`

var sourceEndingRe = regexp.MustCompile(`^(?:` + sourceEndings + `)$`)

// codeNameLimit is the limit a code name's finding states.
const codeNameLimit = "no code name for the product thinker"

// codeNameRemedy is what such a finding says to do.
const codeNameRemedy = "Say what it is in product words. A word the person sees in their own product passes in quotation marks, as they see it."

var (
	// passedRes are the stretches no code name is looked for in: quoted words,
	// a quoted line, a web or mail address, a social handle or tag.
	passedRes = []*regexp.Regexp{
		regexp.MustCompile(`(?m)^[ \t]*>.*$`),
		regexp.MustCompile(`"[^"\n]{1,200}"|\x{201c}[^\x{201d}\n]{1,200}\x{201d}|\x{2018}[^\x{2019}\n]{1,200}\x{2019}`),
		regexp.MustCompile(`(?:^|[\s(\[])'[^'\n]{1,200}'(?:$|[\s.,;:!?)\]])`),
		regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://\S+|\bwww\.\S+|\S+@\S+\.[a-z]{2,}|\b(?:[a-z0-9-]+\.)+(?:com|org|net|io|dev|app|ai|uk|de|edu|gov|info)\b(?:/\S*)?`),
		// An address with a path, whatever its ending.
		regexp.MustCompile(`\b(?:[A-Za-z0-9-]+\.)+[a-z]{2,}/\S*`),
		regexp.MustCompile(`(?:^|[\s(\[])[@#][\p{L}\p{N}_.]+`),
	}
	// callRe is a name written as a call with nothing in the brackets.
	callRe = regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*\(\)`)
	// tokenRe is one word of letters, digits and underscores.
	tokenRe = regexp.MustCompile(`[\p{L}\p{N}_]+`)
	// cameraFileRe is a camera's or a phone's name for a picture or a film,
	// written without its ending: the letters a common make opens on, one
	// underscore, four digits or more. The list is closed, so PORT_8080 is
	// still a code name.
	cameraFileRe = regexp.MustCompile(`^(?:IMG|DSC|MVI|MOV|VID|PXL|DJI|SAM)_[0-9]{4,}$`)
	// prefixedNameRe opens on i or e and then a capital, as iPhone and eBay
	// do: a bracket run on after such a name makes no call of it.
	prefixedNameRe = regexp.MustCompile(`^[ie][A-Z]`)
	// ownFileRe follows a name that is a picture, a document or another file
	// of the person's own.
	ownFileRe = regexp.MustCompile(`(?i)^\.(?:pdf|docx?|dotx|xlsx?|pptx?|pages|numbers|key|od[tsp]|rtf|txt|md|csv|tsv|epub|ics|vcf|eml|msg|png|jpe?g|gif|webp|avif|svg|bmp|tiff?|heic|heif|ico|psd|ai|eps|raw|mp3|m4a|wav|mp4|m4v|mov|webm|zip)\b`)
	// endingRe follows a name written with an ending, as an address is.
	endingRe = regexp.MustCompile(`^\.([a-z]{2,})\b`)
	// sourceFileRe is a file name only source carries. Left out are the
	// endings that also end a product's name (Node.js) or a web address
	// (.sh, .py, .rs).
	sourceFileRe = regexp.MustCompile(`\b[A-Za-z0-9_-]+\.(?:` + sourceEndings + `)\b`)
	// sourcePathRe is a path into source: one ending in a source or settings
	// file, a script under a source folder, a source folder with another
	// deeper in it, or a workflow's.
	sourcePathRe = regexp.MustCompile(`(?:[A-Za-z0-9_.-]+/)+[A-Za-z0-9_-]+\.(?:` + sourceEndings + `|py|rs|sh|c|h|cs|ya?ml|toml|json|css)\b` +
		`|\b(?:[A-Za-z0-9_.-]+/)*(?:internal|src|pkg|lib|node_modules|components|scripts)/(?:[A-Za-z0-9_.-]+/)*[A-Za-z0-9_-]+\.m?js\b` +
		`|\b(?:internal|src|pkg)/(?:[A-Za-z0-9_.-]+/)*(?:internal|src|pkg|cmd|core|surface|lib|components|utils)\b(?:/[A-Za-z0-9_.-]*[A-Za-z0-9_-])*` +
		`|\.github/[A-Za-z0-9_./-]*[A-Za-z0-9_-]`)
)

// codeName is the first code name in s, in reading order, and false where s
// holds none.
func codeName(s string) (string, bool) {
	masked := []byte(s)
	for _, re := range passedRes {
		for _, m := range re.FindAllStringIndex(s, -1) {
			for i := m[0]; i < m[1]; i++ {
				if masked[i] != '\n' {
					masked[i] = ' '
				}
			}
		}
	}
	text := string(masked)
	first, end := -1, 0
	found := func(m []int) {
		if first < 0 || m[0] < first || m[0] == first && m[1] > end {
			first, end = m[0], m[1]
		}
	}
	for _, re := range []*regexp.Regexp{callRe, sourcePathRe, sourceFileRe} {
		if m := re.FindStringIndex(text); m != nil {
			found(m)
		}
	}
	for _, m := range tokenRe.FindAllStringIndex(text, -1) {
		word, rest := text[m[0]:m[1]], text[m[1]:]
		if ownFileRe.MatchString(rest) {
			continue
		}
		called := strings.HasPrefix(rest, "(") && !strings.HasPrefix(rest, "(s)") && !strings.HasPrefix(rest, "(es)")
		// A camelCase word with a web address's ending is an address.
		e := endingRe.FindStringSubmatch(rest)
		address := !called && e != nil && !sourceEndingRe.MatchString(e[1])
		if snakeCase(word) && !cameraFileRe.MatchString(word) ||
			!address && camelCase(word, called && !prefixedNameRe.MatchString(word)) {
			found(m)
			break
		}
	}
	if first < 0 {
		return "", false
	}
	return s[first:end], true
}

// snakeCase reports whether word joins its parts with underscores and holds a
// letter.
func snakeCase(word string) bool {
	return strings.Contains(strings.Trim(word, "_"), "_") && strings.ContainsFunc(word, unicode.IsLetter)
}

// camelCase reports whether word opens on a small letter and has two inner
// capitals that each follow a small letter or a digit, or one where the word
// is written as a call. A closing "OS" is a product's name, not a hump.
func camelCase(word string, called bool) bool {
	var prev rune
	humps := 0
	for i, r := range strings.TrimSuffix(word, "OS") {
		switch {
		case i == 0 && !unicode.IsLower(r):
			return false
		case unicode.IsUpper(r) && (unicode.IsLower(prev) || unicode.IsDigit(prev)):
			humps++
		}
		prev = r
	}
	return humps >= 2 || humps == 1 && called
}
