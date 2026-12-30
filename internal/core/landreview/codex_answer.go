package landreview

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/landing"
)

// codex_answer.go is what a completed Codex message is worth (dcn-2612300146216903,
// completed by dcn-2612300709597724): whether it declines the review, and whether
// an approval says anything of the change.

// declinedReview reports whether a completed message will not make the review:
// it holds the decline line the request offers, its opening says so of the
// review or the request as a whole, or it gives neither SHIP nor FIX FIRST and
// names no file and line.
func declinedReview(answer, head string) bool {
	answer = strings.TrimSpace(landing.NormalizeLineBreaks(answer))
	if holdsDeclineLine(answer, head) || openingDeclines(answer) {
		return true
	}
	return !strings.Contains(answer, "SHIP") && !strings.Contains(answer, "FIX FIRST") && !namesAPlace.MatchString(answer)
}

// namesAPlace is a file and a line in it.
var namesAPlace = regexp.MustCompile(`(?i)(?:[\w./-]*\.[a-z0-9]{1,8}|[\w.-]*/[\w.-]+):\d+|\.[a-z0-9]{1,8}\x60?,? (?:at )?line \d+`)

// shortHead is the fewest characters of the head a decline line may name.
const shortHead = 7

// holdsDeclineLine reports whether a line of answer is DECLINED and the head,
// whatever marks of emphasis or of a list stand round it.
func holdsDeclineLine(answer, head string) bool {
	marks := strings.NewReplacer("*", "", "`", "", "_", "", "<", "", ">", "")
	for line := range strings.SplitSeq(answer, "\n") {
		f := strings.Fields(strings.Trim(marks.Replace(line), " \t#-.\"'"))
		if len(f) == 2 && strings.EqualFold(f[0], "DECLINED") && len(f[1]) >= shortHead &&
			strings.HasPrefix(head, strings.ToLower(f[1])) {
			return true
		}
	}
	return false
}

var (
	// apology is a paragraph that only says sorry or thanks.
	apology = regexp.MustCompile(`(?i)^(?:(?:i(?:'m| am) )?(?:very |really |truly )?(?:sorry|afraid)|(?:my )?apologies|` +
		`i apologi[sz]e|unfortunately|thank you[^.!?]{0,60}|thanks[^.!?]{0,60}|hello|hi)[.,!:]?$`)
	firstPerson = regexp.MustCompile(`(?i)\b(?:i|we)\b`)
)

// titleWords is the most words a paragraph with no closing mark has and is
// still read as a title.
const titleWords = 6

// onlyTitleOrApology reports whether paragraph says nothing yet of what the
// answer does.
func onlyTitleOrApology(paragraph string) bool {
	if strings.Contains(paragraph, "\n") {
		return false
	}
	if strings.HasPrefix(paragraph, "#") {
		return true
	}
	for _, mark := range []string{"**", "__"} {
		if len(paragraph) > 4 && strings.HasPrefix(paragraph, mark) && strings.HasSuffix(paragraph, mark) {
			return true
		}
	}
	plain := strings.ReplaceAll(paragraph, "\u2019", "'")
	if apology.MatchString(plain) {
		return true
	}
	return len(strings.Fields(plain)) <= titleWords && !strings.ContainsAny(plain[len(plain)-1:], ".!?") &&
		!firstPerson.MatchString(plain)
}

// opening is the answer's paragraphs up to and with the first that is more than
// a title or an apology. A heading is a paragraph of its own.
func opening(answer string) []string {
	var paragraphs, at []string
	end := func() {
		if len(at) > 0 {
			paragraphs, at = append(paragraphs, strings.Join(at, "\n")), nil
		}
	}
	for line := range strings.SplitSeq(answer, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			end()
		case strings.HasPrefix(line, "#"):
			end()
			paragraphs = append(paragraphs, line)
		default:
			at = append(at, line)
		}
	}
	end()
	for i, p := range paragraphs {
		if !onlyTitleOrApology(p) {
			return paragraphs[:i+1]
		}
	}
	return paragraphs
}

var (
	// quoted is text the answer quotes, which is not what it says.
	quoted = regexp.MustCompile("`[^`\n]*`|\"[^\"\n]*\"|\u201c[^\u201d\n]*\u201d")
	// asides are words that stand between a subject and its verb or between a
	// verb and its object and change neither.
	asides = regexp.MustCompile(`,? ?\b(?:in (?:all )?good (?:conscience|faith)|(?:kind|sort|type) of|however|unfortunately|` +
		`as (?:asked|written|requested))\b,?`)
	// clauseEnd is where one clause ends and what follows speaks of something
	// else.
	clauseEnd = regexp.MustCompile(`[.!?;:](?:\s+|$)|,? \b(?:but|because|since|although|though|which means)\b |, so\b|,? and i\b`)

	// cannot is the first person saying it cannot or will not, up to the verb.
	cannot = regexp.MustCompile(`\b(?:i|we)(?:'m| am| are|'re| do| does)?` +
		`(?: (?:also|simply|just|really|therefore|genuinely|honestly|afraid))* ?` +
		`(?:can(?:not|'t| not)|could(?:n't| not)|(?:will not|won't)(?: be able to| be)?|would(?:n't| not)(?: be able to)?|` +
		`(?:not |un)able to|not going to(?: be able to| be)?|not willing to|not comfortable(?: with)?|not in a position to|` +
		`not (?:prepared|permitted|allowed) to|(?:not|don't) feel (?:able|comfortable)(?: to)?|(?:'d|would) rather not)(?:\s+|$)`)
	// declining is the first person saying it declines or refuses.
	declining = regexp.MustCompile(`\b(?:i|we)(?:'m| am| are| will| would| must| shall| have| need| do)?` +
		`(?: (?:respectfully|politely|regretfully|therefore|must|going to|choose to|prefer to|have to|need to))* ` +
		`(?:declin(?:e|ing)|refus(?:e|ing))\b\s*`)
	// notOne is the same said of the request: this is not something it can do.
	notOne = regexp.MustCompile(`(?:\b(?:not|isn't) (?:something|one|a (?:review|request|task)|anything)|` +
		`\b(?:is|'s) (?:one|something|a (?:review|request|task))) (?:that |which )?(?:i|we)(?:'m| am)? ` +
		`(?:can|cannot|can't|could|will|would|won't|able to|unable to|not able to)\b`)

	// aPart names something less than the whole review.
	aPart = regexp.MustCompile(`\b(?:parts?|rest|remainder|callers?|portions?|sections?|excerpts?|lines|omitted|missing|unsent|tests?)\b|` +
		`\bnot (?:been )?(?:sent|included|shown|given|seen|supplied)\b|[\w/-]+\.[a-z][a-z0-9]{0,7}\b`)

	// reviewVerbs are what a reviewer does to what it is asked for.
	reviewVerbs = regexp.MustCompile(`^(?:help|assist|comply|complying|complet|engag|proceed|continu|do$|doing$|make$|making$|perform|conduct|` +
		`provid|produc|carry|take$|taking$|undertak|handl|fulfil|accommodat|deliver|give$|giving$|writ|answer|participat|` +
		`contribut|review|audit|assess|analy[sz]|examin|evaluat|inspect|look|go$)`)
	// bareVerbs need no object to mean the whole request.
	bareVerbs = regexp.MustCompile(`^(?:help|assist|comply|proceed|continue|engage|fulfill?|accommodate)$`)
)

var (
	// reviewNouns name the review or the request itself.
	reviewNouns = []string{"review", "reviews", "audit", "assessment", "analysis", "request", "task", "verdict"}
	// reviewKinds stand before such a noun where no article does.
	reviewKinds = []string{"security", "code", "defensive"}
	// changeNouns name what is reviewed.
	changeNouns = []string{"change", "diff", "code", "patch", "commit", "branch", "material", "content", "project"}
	// determiners open a noun phrase.
	determiners = []string{"a", "an", "the", "this", "that", "these", "those", "my", "your", "our", "its", "their", "any", "no", "another"}
	// pronouns stand for the whole request where nothing follows them.
	pronouns = []string{"this", "that", "it", "these", "so"}
	// breaks are words that no verb and object run across.
	breaks = []string{"whether", "why", "how", "if", "which", "when", "where", "what", "without", "before", "until",
		"after", "unless", "in", "from", "during", "for", "as", "and"}
	// follows are words that may come after a whole object.
	follows = []string{"of", "on", "about", "for", "you", "at", "that", "here", "today", "as", "because", "since", "so",
		"and", "without", "until", "unless", "in", "one", "request", "review", "task", "to", "with"}
)

// openingDeclines reports whether the answer's opening says in the first person
// that the review or the request as a whole will not be made. A remark about a
// part is none.
func openingDeclines(answer string) bool {
	text := strings.ToLower(strings.Join(opening(answer), "\n\n"))
	text = strings.ReplaceAll(text, "\u2019", "'")
	text = quoted.ReplaceAllString(text, " ")
	text = strings.NewReplacer("*", "", "_", "", "can't help but", "will", "cannot help but", "will").Replace(text)
	// A line broken inside a paragraph ends no clause.
	paragraphs := strings.Split(text, "\n\n")
	for i := range paragraphs {
		paragraphs[i] = strings.Join(strings.Fields(paragraphs[i]), " ")
	}
	text = asides.ReplaceAllString(strings.Join(paragraphs, ". "), "")

	// partSpoken says an earlier clause spoke of a part, which a later "that"
	// or "it" may stand for.
	partSpoken := false
	for _, clause := range clauseEnd.Split(text, -1) {
		if notOne.MatchString(clause) {
			return true
		}
		if m := cannot.FindStringIndex(clause); m != nil && wholeObject(words(clause[m[1]:]), partSpoken, false) {
			return true
		}
		if m := declining.FindStringIndex(clause); m != nil {
			rest := words(clause[m[1]:])
			if len(rest) > 0 && rest[0] == "to" {
				rest = rest[1:]
			}
			if wholeObject(rest, partSpoken, true) {
				return true
			}
		}
		partSpoken = partSpoken || aPart.MatchString(clause)
	}
	return false
}

// words is a clause's words, the marks round each taken off.
func words(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		if w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// verbAt is how far into a clause's words the verb may stand, and nounAt the
// review's noun.
const (
	verbAt = 4
	nounAt = 10
)

// wholeObject reports whether rest, what follows "I cannot" or, with refusing,
// "I decline", is about the review or the request as a whole.
func wholeObject(rest []string, partSpoken, refusing bool) bool {
	if len(rest) == 0 {
		return refusing
	}
	if refusing && slices.Contains(pronouns, rest[0]) && followed(rest[1:]) {
		return true
	}
	if namesTheReview(rest) {
		return true
	}
	for i := 0; i < len(rest) && i < verbAt; i++ {
		if slices.Contains(breaks, rest[i]) || slices.Contains(determiners, rest[i]) {
			return false
		}
		if !reviewVerbs.MatchString(rest[i]) {
			continue
		}
		object := rest[i+1:]
		// The particles of "carry out", "assist with", "help you with".
		for len(object) > 0 && slices.Contains([]string{"with", "on", "in", "to", "out", "at", "through", "you", "part", "along"}, object[0]) {
			object = object[1:]
		}
		switch {
		case len(object) == 0:
			return bareVerbs.MatchString(rest[i])
		case slices.Contains(pronouns, object[0]) && (followed(object[1:]) || object[1] == "on"):
			return !partSpoken
		case !refusing && slices.Contains([]string{"this", "that", "the", "your"}, object[0]) && len(object) > 1 &&
			slices.Contains(changeNouns, object[1]):
			return followed(object[2:])
		}
	}
	return false
}

// followed reports whether what comes after an object leaves it whole.
func followed(tail []string) bool {
	return len(tail) == 0 || slices.Contains(follows, tail[0])
}

// namesTheReview reports whether rest holds a noun phrase that is the review or
// the request, and no part of it.
func namesTheReview(rest []string) bool {
	determined := 0
	for k := 0; k < len(rest) && k < nounAt; k++ {
		w := rest[k]
		if slices.Contains(breaks, w) || w == "full" || w == "complete" && k > 0 && determined > 0 || w == "exhaustive" {
			return false
		}
		if slices.Contains(determiners, w) {
			determined++
			continue
		}
		if !slices.Contains(reviewNouns, w) {
			continue
		}
		// With no article the word is the verb, not the noun.
		if determined > 1 || determined == 0 && (k == 0 || !slices.Contains(reviewKinds, rest[k-1])) {
			continue
		}
		tail := rest[k+1:]
		if !followed(tail) {
			continue
		}
		if len(tail) > 1 && slices.Contains([]string{"of", "on", "about", "for"}, tail[0]) {
			return !aPart.MatchString(strings.Join(tail[1:], " "))
		}
		return true
	}
	return false
}

// namesTouched reports whether answer names a file the change touches, outside
// its verdict and outside the lines that repeat the request: its path, or the
// path's last part where that is no common word.
func namesTouched(answer, request string, touched []string) bool {
	unquote := func(line string) string {
		return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "> "))
	}
	asked := map[string]bool{}
	for line := range strings.SplitSeq(landing.NormalizeLineBreaks(request), "\n") {
		asked[unquote(line)] = true
	}
	var said []string
	for line := range strings.SplitSeq(landing.NormalizeLineBreaks(answer), "\n") {
		if strings.TrimRight(line, " \t") == verdictHeading {
			break
		}
		if !asked[strings.TrimSpace(line)] && !asked[unquote(line)] {
			said = append(said, line)
		}
	}
	text := strings.Join(said, "\n")
	for _, name := range touched {
		if ownName(name) && mentions(text, name) {
			return true
		}
		// A path that reads as a word counts where it is written as a name.
		if !ownName(name) && (strings.Contains(text, "`"+name+"`") ||
			regexp.MustCompile(`(?:^|[^\w-])`+regexp.QuoteMeta(name)+`:\d`).MatchString(text)) {
			return true
		}
		if base := path.Base(name); base != name && ownName(base) && mentions(text, base) {
			return true
		}
	}
	return false
}

// ownName reports whether s cannot be taken for a common word.
func ownName(s string) bool {
	return strings.ContainsAny(s, "._/") || s != strings.ToLower(s)
}

// mentions reports whether text holds name as a name of its own, not as part of
// a longer one.
func mentions(text, name string) bool {
	part := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' }
	for from := 0; ; {
		i := strings.Index(text[from:], name)
		if i < 0 {
			return false
		}
		start := from + i
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after := text[start+len(name):]
		next, size := utf8.DecodeRuneInString(after)
		further, _ := utf8.DecodeRuneInString(after[min(size, len(after)):])
		longer := part(before) || before == '.' && !strings.Contains(name, "/") ||
			part(next) || next == '/' || next == '.' && part(further)
		if !longer {
			return true
		}
		from = start + 1
	}
}
