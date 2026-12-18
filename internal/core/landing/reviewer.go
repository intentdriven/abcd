package landing

import (
	"fmt"
	"strings"
)

// The two header lines abcd writes into a review return it had a provider
// produce (abcd land review). They are abcd's words, written under the
// Reviewed head line and ahead of the model's answer, so a pair is judged by
// them: two returns that name the same provider and model are one reviewer.
const (
	ReviewerLabel   = "Reviewer: "
	ModelAskedLabel = "Model asked: "
)

// reviewerOf is the "<reviewer>/<model>" a return's abcd-written header names,
// "" for a return with no such header (an agent's). The header is the block
// of lines directly under the first line and its blank, up to the next blank
// line; a line of the answer further down is never read.
func reviewerOf(text string) string {
	lines := strings.Split(NormalizeLineBreaks(text), "\n")
	if len(lines) < 3 || lines[1] != "" {
		return ""
	}
	var who, model string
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
	}
	if who == "" || model == "" {
		return ""
	}
	return who + "/" + model
}

// refuseOneReviewer is the refusal of a pair whose returns two names the
// header of one reviewer and model, or nil.
func refuseOneReviewer(returns []ReviewReturn) error {
	seen := map[string]string{}
	for _, r := range returns {
		who := reviewerOf(r.Text)
		if who == "" {
			continue
		}
		if first, ok := seen[who]; ok {
			return fmt.Errorf("the returns %s and %s name the same reviewer and model (%s), so they are one reviewer twice, not a pair; ask another model or reviewer",
				clip(first), clip(r.Name), clip(who))
		}
		seen[who] = r.Name
	}
	return nil
}
