package landing

import (
	"fmt"
	"regexp"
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
)

// reviewersOf is the models a return's abcd-written header names, as
// normalised ids: the model asked, and the model reported when it has one. It
// is empty for a return with no such header (an agent's). It is the models
// alone, never the block that served them: two blocks of one model are one
// judge twice (dcn-2612181629370348). The header is the block of lines directly
// under the first line and its blank, up to the next blank line; a line of the
// answer further down is never read. A return carries no proof of origin: one
// written by hand without the header is an agent's return.
func reviewersOf(text string) []string {
	lines := strings.Split(NormalizeLineBreaks(text), "\n")
	if len(lines) < 3 || lines[1] != "" {
		return nil
	}
	var who, model, reported string
	for _, ln := range lines[2:] {
		if ln == "" {
			break
		}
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
var versionSuffix = regexp.MustCompile(`([-@]\d{3,}|-\d{4}-\d{2}-\d{2}|-\d{2}-\d{4}|-\d{2}-\d{2}|-latest|-preview|-exp|-experimental|-beta)$`)

// normalModel is a model id with the spellings of one model folded together:
// lower case, no "provider/" prefix, no trailing version suffix (-001, @001, -preview, -exp, a
// date, -latest). Reverse by comparing the id as written (dcn-2612181629370348).
func normalModel(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	for {
		next := versionSuffix.ReplaceAllString(id, "")
		if next == id || next == "" {
			return id
		}
		id = next
	}
}

// refuseOneReviewer is the refusal of a pair whose returns two names the
// header of one model, or nil.
func refuseOneReviewer(returns []ReviewReturn) error {
	seen := map[string]string{}
	for _, r := range returns {
		for _, who := range reviewersOf(r.Text) {
			if first, ok := seen[who]; ok {
				return fmt.Errorf("the returns %s and %s name the same model (%s), so they are one reviewer twice, not a pair, whichever blocks served them; ask another model or reviewer",
					clip(first), clip(r.Name), clip(who))
			}
			seen[who] = r.Name
		}
	}
	return nil
}
