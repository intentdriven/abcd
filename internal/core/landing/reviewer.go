package landing

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The header lines abcd writes into a review return it had a provider
// produce (abcd land review). They are abcd's words, written under the
// Reviewed head line and ahead of the model's answer, so a pair is judged by
// them: two returns that name the same model are one reviewer, whichever
// blocks served them.
const (
	ReviewerLabel   = "Reviewer: "
	ModelAskedLabel = "Model asked: "
	// ReportedLabel is the line for the model the provider said served.
	ReportedLabel = "Model reported: "
	// inPartLabel is the line naming the touched files the reviewer was sent
	// in part, each path quoted. Its words put a path's own too far into the
	// line to read as a verdict.
	inPartLabel = "Files sent to the reviewer in part: "
	// SpokenLabel is the line of a return abcd land review codex writes for how
	// many of the paths the change touches its Files read section speaks of.
	SpokenLabel = "Files spoken of: "
)

// InPartLine is that header line for paths, with its line break.
func InPartLine(paths []string) string {
	if len(paths) == 0 {
		return inPartLabel + "none\n"
	}
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = strconv.Quote(p)
	}
	return inPartLabel + strings.Join(quoted, ", ") + "\n"
}

// inPartOf is the paths a return's abcd-written header names as sent in part,
// nil where it names none.
func inPartOf(text string) []string {
	for _, ln := range headerOf(text) {
		rest, ok := strings.CutPrefix(ln, inPartLabel)
		if !ok {
			continue
		}
		var paths []string
		for {
			q, err := strconv.QuotedPrefix(rest)
			if err != nil {
				return paths
			}
			p, err := strconv.Unquote(q)
			if err != nil {
				return paths
			}
			paths = append(paths, p)
			rest = strings.TrimPrefix(rest[len(q):], ", ")
		}
	}
	return nil
}

// headerOf is a return's header: the block of lines directly under the first
// line and its blank, up to the next blank line.
func headerOf(text string) []string {
	lines := strings.Split(NormalizeLineBreaks(text), "\n")
	if len(lines) < 3 || lines[1] != "" {
		return nil
	}
	if end := slices.Index(lines[2:], ""); end >= 0 {
		return lines[2 : 2+end]
	}
	return lines[2:]
}

// reviewersOf is the models a return's abcd-written header names, as
// normalised ids: the model asked, and the model reported when it has one. It
// is empty for a return with no such header (an agent's). It is the models
// alone, never the block that served them: two blocks of one model are one
// judge twice (dcn-2612181629370348). The header is the block of lines directly
// under the first line and its blank, up to the next blank line; a line of the
// answer further down is never read. A return carries no proof of origin: one
// written by hand without the header is an agent's return.
func reviewersOf(text string) []string {
	var who, model, reported string
	for _, ln := range headerOf(text) {
		if v, ok := strings.CutPrefix(ln, ReviewerLabel); ok && who == "" {
			who = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(ln, ModelAskedLabel); ok && model == "" {
			model = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(ln, ReportedLabel); ok && reported == "" {
			reported = strings.TrimSpace(v)
		}
	}
	if who == "" || model == "" {
		return nil
	}
	out := []string{normalModel(model)}
	if r := normalModel(reported); r != "" && r != out[0] {
		out = append(out, r)
	}
	return out
}

// versionSuffix is one trailing build or date tag of a model id: a number of
// three or more digits, a date (-2024-08-06, -05-06, -09-2025), -latest, and the
// words a provider puts before a date (-preview, -exp, -experimental, -beta).
// normalModel strips them one after another, so -preview-05-06 and -exp-0827
// fold as -001 does.
var versionSuffix = regexp.MustCompile(`([-@]\d{3,}|-\d{4}-\d{2}-\d{2}|-\d{2}-\d{4}|-\d{4}-\d{2}|-\d{2}-\d{2}|-latest|-preview|-exp|-experimental|-beta|-rc\d*|-alpha\d*)$`)

// tagTail is a tag word and whatever tag, number and variant words run on
// after it, to the end: -preview-04-17-thinking, -exp-0827, -rc1-0827.
var tagTail = regexp.MustCompile(`-(?:preview|exp|experimental|beta|rc\d*|alpha\d*)(?:-(?:\d+|preview|exp|experimental|beta|rc\d*|alpha\d*|latest|thinking))*$`)

// localSize is a ':' tag that is a local model's size (:8b, :70b, :1.5b),
// which stays part of the id: two sizes are two models.
var localSize = regexp.MustCompile(`^\d+(?:\.\d+)?b(?:-|$)`)

// normalModel is a model id with the spellings of one model folded together:
// lower case, no "provider/" prefix, no :suffix (a size tag such as :8b
// stays) or @default/@latest, no trailing run of version tags (-001, @001,
// -preview, -exp, -rc, -alpha, a date, -latest) wherever a tag stands in that
// run. The strips repeat until none applies, so ids that differ only in such
// tags fold to one, an experimental id with another number included: the rule
// fails safe, toward calling two returns one reviewer, never toward admitting
// a fake pair. Reverse by comparing the id as written (dcn-2612181629370348).
func normalModel(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	if i := strings.Index(id, ":"); i > 0 {
		if size := id[i+1:]; localSize.MatchString(size) {
			if j := strings.Index(size, "-"); j >= 0 {
				size = size[:j]
			}
			id = id[:i] + ":" + size
		} else {
			id = id[:i]
		}
	}
	id = strings.TrimSuffix(strings.TrimSuffix(id, "@default"), "@latest")
	for {
		before := id
		for _, re := range []*regexp.Regexp{versionSuffix, tagTail} {
			for {
				next := re.ReplaceAllString(id, "")
				if next == id || next == "" {
					break
				}
				id = next
			}
		}
		if id == before {
			return id
		}
	}
}

// refuseOneReviewer is the refusal of a pair whose returns two names the
// header of one model, or nil.
func refuseOneReviewer(returns []ReviewReturn) error {
	seen := map[string]string{}
	for _, r := range returns {
		ids := reviewersOf(r.Text)
		for _, who := range ids {
			for prior, first := range seen {
				if sameModel(prior, who) {
					return fmt.Errorf("the returns %s and %s name the same model (%s), so they are one reviewer twice, not a pair, whichever blocks served them; ask another model or reviewer",
						clip(first), clip(r.Name), clip(who))
				}
			}
		}
		// A return's own ids join the set only after all are checked, so the
		// model it asked and the one it reports never count against each other.
		for _, who := range ids {
			seen[who] = r.Name
		}
	}
	return nil
}

// SameModelName reports whether two ids name one model, the spellings of one
// folded together as the review pair's check folds them (normalModel).
func SameModelName(a, b string) bool { return sameModel(normalModel(a), normalModel(b)) }

// sameModel reports whether two normalised ids are one model: equal, or the
// same family where one has no size tag (llama3.1 and llama3.1:8b), since a
// size-less id names the family's default size. Two sizes stay two models.
func sameModel(a, b string) bool {
	if a == b {
		return true
	}
	fa, sa, _ := strings.Cut(a, ":")
	fb, sb, _ := strings.Cut(b, ":")
	return fa == fb && (sa == "" || sb == "")
}
