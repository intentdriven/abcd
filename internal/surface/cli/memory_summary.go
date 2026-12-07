package cli

import (
	"cmp"
	"slices"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// memorySummary is bare `abcd memory` in the summary layout: the notes in
// both layers, one count broken down by reach, largest first, and a warning
// for each layer that could not be read, its reason beneath. The notes
// themselves are `abcd memory list`.
func memorySummary(o memoryBareOutput) summary.Model {
	total := o.ThisRepository + o.Everywhere + o.OtherRepositories + o.Project
	groups := []summary.Group{
		{Label: "This repository", Count: o.ThisRepository},
		{Label: "Everywhere", Count: o.Everywhere},
		{Label: "Project file", Count: o.Project},
		{Label: "Other repositories", Count: o.OtherRepositories},
	}
	slices.SortStableFunc(groups, func(a, b summary.Group) int { return cmp.Compare(b.Count, a.Count) })
	m := summary.Model{
		Title: summary.Title{Name: "abcd memory"},
		Facts: []summary.Fact{{Count: total, Noun: nounFor(total, "note", "notes"), Groups: groups}},
	}
	for _, u := range o.Unreadable {
		m.Warnings = append(m.Warnings, summary.Warning{Text: termsafe.Sanitize(u.File) + " unreadable", Sub: termsafe.Sanitize(u.Reason)})
	}
	if total > 0 {
		m.Run.Command = "abcd memory list"
	}
	return m
}
