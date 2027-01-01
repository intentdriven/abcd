package spendlimit

// priceable.go says whether what a call's answer counted can price it at the
// model that was asked for. A build's connected review and a role's review by
// hand are both charged by it.

import (
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// versionTail is one dated or numbered version after a model's name.
var versionTail = regexp.MustCompile(`^(?:[-@][0-9]{3,}|-[0-9]{2}-[0-9]{2}|-[0-9]{2}-[0-9]{4}|-[0-9]{4}-[0-9]{2}(?:-[0-9]{2})?)$`)

// PricedAs reports whether an answer from reported is priced as asked: that
// name, or that name followed only by a dated or numbered version. It is
// narrower than the comparison that accepts a review, which also folds a
// preview into its model: another name may have another price.
func PricedAs(asked, reported string) bool {
	rest, ok := strings.CutPrefix(reported, asked)
	return ok && (rest == "" || versionTail.MatchString(rest))
}

// Priceable reports whether usage, counted by an answer naming reported, can
// price that answer at the price of asked. A request that was sent had input,
// so a count of none in is no count, and so is a count of none out for an
// answer that holds output.
func Priceable(asked, reported string, usage *modelapi.Usage, output bool) bool {
	if usage == nil || usage.PromptTokens != nil && *usage.PromptTokens == 0 || !PricedAs(asked, reported) {
		return false
	}
	return !output || outputCounted(*usage) > 0
}

// outputCounted is the output u counts beside the model's reasoning: the
// completion, or what the total holds over the input, less the reasoning.
func outputCounted(u modelapi.Usage) int {
	count := func(n *int) int {
		if n == nil {
			return 0
		}
		return *n
	}
	out := count(u.CompletionTokens)
	if u.TotalTokens != nil {
		out = max(out, *u.TotalTokens-count(u.PromptTokens))
	}
	return out - count(u.ReasoningTokens)
}
