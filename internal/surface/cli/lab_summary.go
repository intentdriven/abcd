package cli

// lab_summary.go draws bare `abcd lab` as a summary (the CLI output style of
// 4 Dec 2026): the repository's labs counted by what moves each on, and
// `abcd lab --list` as the next move. A group names no lab verb: the lab
// verbs' own output is not yet drawn through the summary renderer, and a
// summary names only a command whose output is (TestSummaryNamedCommands).
// --list draws each lab, its id, its probe count, its question and the gates
// that hold it halted, then the store; the pin is --json's, and --json is the
// listing, unchanged.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// labWarnings is the registry's unreadable lines, counted, as a warning.
func labWarnings(ls lab.Listing) []summary.Warning {
	if ls.Unparsed == 0 {
		return nil
	}
	return []summary.Warning{{Text: summary.Count(ls.Unparsed) + " registry " + nounFor(ls.Unparsed, "line", "lines") + " unreadable"}}
}

// labSummary is bare `abcd lab`. A lab is counted once: a missing home first,
// then the first gate that holds it halted, then whether it has a probe.
func labSummary(ls lab.Listing) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd lab"}, Warnings: labWarnings(ls)}
	var probed, unprobed, preflight, sweep, missing int
	for _, s := range ls.Labs {
		switch {
		case s.Missing:
			missing++
		case len(s.Halted) > 0 && s.Halted[0] == "sweep":
			sweep++
		case len(s.Halted) > 0:
			preflight++
		case s.Probes > 0:
			probed++
		default:
			unprobed++
		}
	}
	m.Facts = []summary.Fact{{
		Count: len(ls.Labs), Noun: nounFor(len(ls.Labs), "lab", "labs"),
		Groups: largestFirst([]summary.Group{
			{Label: "Probes recorded", Count: probed},
			{Label: "No probe yet", Count: unprobed},
			{Label: "Halted by preflight", Count: preflight},
			{Label: "Halted by sweep", Count: sweep},
			{Label: "Home missing", Count: missing},
		}),
	}}
	if len(ls.Labs) > 0 {
		m.Run.Command = "abcd lab --list"
	}
	return m
}

// labRowsSummary is `abcd lab --list`: for each lab its id and its probe
// count (or its home missing), its question beneath, and the gates holding it
// halted in grey under that; then the store the labs live in, whole.
func labRowsSummary(ls lab.Listing) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd lab", Mode: "list"}, Warnings: labWarnings(ls)}
	for _, s := range ls.Labs {
		state := countOf(s.Probes, "probe")
		if s.Missing {
			state = "home missing"
		}
		q := summary.Line{Text: termsafe.Sanitize(s.Question)}
		if len(s.Halted) > 0 {
			q.Sub = "halted by its " + strings.Join(s.Halted, " and ")
		}
		m.Body = append(m.Body, summary.Line{Lead: s.ID, Text: state}, q)
	}
	if len(ls.Labs) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "labs"}}
		return m
	}
	m.Body = append(m.Body, summary.Line{}, summary.Line{Lead: "Store", Text: ls.Store, Whole: true})
	return m
}
