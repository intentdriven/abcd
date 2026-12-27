package question

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The auto-facilitator rule (rule 15; iss-2611241109321287,
// dcn-2611241109230165): while facilitator.mode is auto a technical question is
// decided and recorded, not asked. A tab for the technical facilitator is
// admitted only where one line of its question text says why it is still the
// person's.

// OnlyYouPrefix opens that line: "Only you: <class>, <reason>".
const OnlyYouPrefix = "Only you:"

// AskedFor is the line's class for a question the person asked to be asked,
// and Critical its class for a matter too grave to decide without them, which
// the issue's remedy asks for (iss-2611241109321287). Every other class is one
// of the acts reserved to the person (State.Acts).
const (
	AskedFor = "asked-for"
	Critical = "critical"
)

// otherReserved is the act class whose reason names what makes it the
// person's.
const otherReserved = "other-reserved"

// reasonWords is the fewest words that give a reason.
const reasonWords = 3

// namesAuthorityRe matches words naming a command page (a .md path, or the
// word page) or a brief invariant: what a queued other-reserved step must name
// (core/autonomy's checkAct), and so what an other-reserved reason names. A
// test holds the two patterns equal, since this package imports no autonomy.
var namesAuthorityRe = regexp.MustCompile(`(?i)\.md\b|\bpage\b|\binvariants?\b`)

// onlyYouPart is the part a finding names where a line is there but wrong; a
// tab with no line is named by its question text.
const onlyYouPart = "the " + OnlyYouPrefix + " line"

// namesHarmRe matches the word a critical reason names the harm with. The
// check sees that the reason says what the harm is, never whether it is true.
var namesHarmRe = regexp.MustCompile(`(?i)\bharm(s|ed|ful)?\b`)

// decideElse closes the remedy of a line that is wrong, after how to correct
// it.
const decideElse = " Where the act is not the person's, settle the question and record it with `abcd decide`."

// forTechnicalFacilitator reports whether a tab under header is the technical
// facilitator's: an older-form chip of the Tech role, or a number header while
// the mode points at the facilitator. A Setup or Product tab is left out: what
// setup asks about is the person's to choose.
func forTechnicalFacilitator(chip *regexp.Regexp, header string, mode Person) bool {
	m := chip.FindStringSubmatch(header)
	switch {
	case m == nil:
		return false
	case m[1] != "":
		return m[1] == TechRole
	}
	return mode == Facilitator
}

// facilitatorTab reports whether any checked tab is the technical
// facilitator's.
func facilitatorTab(f Fields, l Limits, mode Person) bool {
	chip := chipRe(l)
	return slices.ContainsFunc(checkedTabs(f, l), func(t Tab) bool { return forTechnicalFacilitator(chip, t.Header, mode) })
}

// FacilitatorCouldJudge is whether facilitator.mode matters to f at all: some
// checked tab is the technical facilitator's, or carries a number header while
// whom it is for could not be read (modeUnread). Only then does the surface
// read the mode.
func FacilitatorCouldJudge(f Fields, l Limits, mode Person, modeUnread bool) bool {
	chip := chipRe(l)
	return slices.ContainsFunc(checkedTabs(f, l), func(t Tab) bool {
		if forTechnicalFacilitator(chip, t.Header, mode) {
			return true
		}
		m := chip.FindStringSubmatch(t.Header)
		return modeUnread && m != nil && m[1] == ""
	})
}

// AutoTabs splits the tabs the rule refused among findings: decide holds those
// with no line, whose question is to be decided and recorded, and correct
// those whose line the rule does not take.
func AutoTabs(findings []Finding) (decide, correct []int) {
	for _, f := range findings {
		switch {
		case f.Rule != RuleAutoFacilitator:
		case f.Part == onlyYouPart:
			correct = append(correct, f.Tab)
		default:
			decide = append(decide, f.Tab)
		}
	}
	return decide, correct
}

// onlyYouFinding is the rule's finding on tab n's question text, and false
// where one good line passes it. Each fault has its own remedy: a tab with no
// line is to be decided and recorded, and a line that is wrong is to be
// corrected, which its remedy opens with. The class is read in any letter
// case.
func onlyYouFinding(n int, text string, who Addressee) (Finding, bool) {
	var lines []string
	for _, ln := range strings.Split(text, "\n") {
		if tl := strings.TrimSpace(ln); hasPrefixFold(tl, OnlyYouPrefix) {
			lines = append(lines, tl)
		}
	}
	gloss := who.ActsGloss
	if gloss == "" {
		gloss = strings.Join(who.Acts, ", ")
	}
	named := gloss + ", " + AskedFor + " (the person asked to be asked), or " + Critical +
		" (the reason names the harm, in that word)"
	shape := "`" + OnlyYouPrefix + " <class>, <reason>`"
	refuse := func(part, value, remedy string) (Finding, bool) {
		return Finding{Tab: n, Part: part, Rule: RuleAutoFacilitator, Value: echo(value),
			Limit:  fmt.Sprintf("while facilitator.mode is auto, one line %q with a reason of at least three words", OnlyYouPrefix+" <class>, <reason>"),
			Remedy: remedy}, true
	}
	switch len(lines) {
	case 0:
		return refuse("question text", "no "+OnlyYouPrefix+" line",
			"This tab goes to the technical facilitator, who is on auto: leave it unasked, settle the question yourself and put the choice on record with `abcd decide`. Asking stays open in three cases (an act reserved to the person, their own wish to be asked, a critical matter), and there the question text takes one more line, "+shape+", with at least three words of reason and a class from "+named+".")
	case 1:
	default:
		return refuse(onlyYouPart, fmt.Sprintf("%d %s lines", len(lines), OnlyYouPrefix),
			"Keep one `"+OnlyYouPrefix+"` line, since a tab asks about one act. Where quoted material holds one of them, open that line with > so it no longer begins with those words."+decideElse)
	}
	class, reason, _ := strings.Cut(lines[0][len(OnlyYouPrefix):], ",")
	class = strings.TrimSpace(class)
	classes := append(slices.Clone(who.Acts), AskedFor, Critical)
	i := slices.IndexFunc(classes, func(c string) bool { return strings.EqualFold(c, class) })
	switch {
	case i < 0:
		return refuse(onlyYouPart, class, "Correct the line's class, since that is not a class: it is one of "+named+"."+decideElse)
	case len(strings.Fields(reason)) < reasonWords:
		return refuse(onlyYouPart, lines[0], "Correct the line: after the class and a comma, say why in at least three words, "+shape+"."+decideElse)
	case classes[i] == otherReserved && !namesAuthorityRe.MatchString(reason):
		return refuse(onlyYouPart, reason, "Correct the line's reason: with "+otherReserved+", it points at what keeps the act for the person, a command page or the brief invariant."+decideElse)
	case classes[i] == Critical && !namesHarmRe.MatchString(reason):
		return refuse(onlyYouPart, reason, "Correct the line's reason: a "+Critical+" reason names the harm, as in \"the harm is lost work\"."+decideElse)
	}
	return Finding{}, false
}
