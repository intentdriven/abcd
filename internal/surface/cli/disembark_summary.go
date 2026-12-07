package cli

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/lifeboat"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// disembarkTierWords is a probe tier as a person reads it.
func disembarkTierWords(t lifeboat.Tier) string {
	if t == lifeboat.TierNative {
		return "abcd's record"
	}
	return string(t)
}

// disembarkSource is where the probe read from, in words: "From git,
// conventions and abcd's record".
func disembarkSource(tiers []lifeboat.Tier) string {
	words := make([]string, 0, len(tiers))
	for _, t := range tiers {
		words = append(words, disembarkTierWords(t))
	}
	switch len(words) {
	case 0:
		return "From no record abcd reads"
	case 1:
		return "From " + words[0]
	}
	return "From " + strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// disembarkProbeSummary is the probe's text: the sections grounded, partial
// and blank, then the repository's commits with where the probe read from,
// and the plan as the command to run. target is the repository as the plan
// is typed: "." for the working directory, otherwise a placeholder, since the
// path typed is never repeated.
func disembarkProbeSummary(cov lifeboat.Coverage, target string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd disembark", Mode: "probe"}}
	if cov.IncludedIgnored {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Files git ignores were read"})
	}
	total := len(cov.Sections)
	grounded := "sections grounded"
	if share := summary.Share(cov.Summary.Grounded, total); share != "" {
		grounded += " (" + share + ")"
	}
	mark := func(n int, m summary.Mark) summary.Mark {
		if n == 0 {
			return summary.MarkNone
		}
		return m
	}
	detail := func(n int) string {
		if n == 0 {
			return ""
		}
		return "abcd disembark probe --list"
	}
	m.Facts = []summary.Fact{
		{Mark: mark(cov.Summary.Grounded, summary.MarkPositive), Count: cov.Summary.Grounded, Noun: grounded},
		{Mark: mark(cov.Summary.Partial, summary.MarkNegative), Count: cov.Summary.Partial, Noun: "partial", Sub: detail(cov.Summary.Partial)},
		{Mark: mark(cov.Summary.Blank, summary.MarkNegative), Count: cov.Summary.Blank, Noun: "blank", Sub: detail(cov.Summary.Blank)},
		{Count: cov.Repo.Commits, Noun: "commits", Sub: disembarkSource(cov.TiersPresent)},
	}
	if target != "." {
		target = "<repo>"
	}
	m.Run.Command = "abcd disembark plan " + target
	return m
}
