package cli

import (
	"errors"
	"strings"

	"github.com/intentdriven/abcd/internal/core/site"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// siteSummary is bare `abcd site` in the summary layout: a warning for each
// declared input that is missing, then the counts (chapters, the references
// the baseline admits, what the last build left), the two publication
// switches, and the build to run. The release, and a project site, are the
// title's mode. The commit the footer would carry is --json's.
func siteSummary(st site.Status) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd site"}}
	if !st.Manifest {
		m.Body = []summary.Line{{Text: "No site declared", Sub: site.ManifestRelPath}}
		return m
	}
	build := "abcd site build"
	if st.Version != "" {
		m.Title.Mode = "v" + termsafe.Sanitize(st.Version)
	}
	if st.Project {
		m.Title.Mode = strings.TrimSuffix("project · "+m.Title.Mode, " · ")
		build += " --project"
	} else {
		m.Facts = append(m.Facts, summary.Fact{Count: st.Chapters, Noun: nounFor(st.Chapters, "chapter", "chapters")})
		if !st.UIStrings {
			m.Warnings = append(m.Warnings, summary.Warning{Text: "No interface strings", Sub: termsafe.Sanitize(st.UIPath)})
		}
	}
	if st.Baseline {
		m.Facts = append(m.Facts, summary.Fact{Count: st.BaselineN, Noun: nounFor(st.BaselineN, "reference admitted", "references admitted"),
			Sub: termsafe.Sanitize(st.BaselinePath)})
	} else {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "No reference baseline", Sub: termsafe.Sanitize(st.BaselinePath)})
	}
	out := termsafe.Sanitize(st.OutDir)
	switch {
	case st.OutRefused != "":
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Output directory refused", Sub: termsafe.Sanitize(scrubPaths(errors.New(st.OutRefused)))})
	case st.OutExists:
		m.Facts = append(m.Facts, summary.Fact{Count: st.OutFiles, Noun: nounFor(st.OutFiles, "entry built", "entries built"), Sub: out})
	default:
		m.Body = append(m.Body, summary.Line{Text: "Not built", Sub: out})
	}
	m.Body = append(m.Body,
		summary.Line{Text: "Issue ledger", Sub: publishedWord(st.IssueLedge)},
		summary.Line{Text: "Decision log", Sub: publishedWord(st.Decisions)})
	m.Run.Command = build
	return m
}
