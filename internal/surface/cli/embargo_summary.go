package cli

// embargo_summary.go draws bare `abcd embargo` as a summary (the CLI output
// style of 4 Dec 2026): the advisories held under embargo counted by state,
// ready to publish, waiting on a release and with no fix recorded, each state
// with the command that moves it on. The verb guards private advisories, so
// the summary prints nothing the old listing did not: the counts and the
// publish command it named. The advisory ids, record ids and each waiting
// advisory's reason are --list's, and --json is the status, unchanged. The
// intake and fixed commands are not named: their own output is not yet drawn
// through the summary renderer, and a summary names only a command whose
// output is (TestSummaryNamedCommands).

import (
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// embargoNoStore is the summary of a repository with no embargo store on
// this machine, bare and with --list alike.
func embargoNoStore(mode string) summary.Model {
	return summary.Model{
		Title: summary.Title{Name: "abcd embargo", Mode: mode},
		Body:  []summary.Line{{Text: "No embargo store on this machine", Sub: "made by the first intake"}},
	}
}

// embargoPublishCommand is the one publish command every ready advisory
// shares, or "" when they name more than one release.
func embargoPublishCommand(ready []embargo.ReadyAdvisory) string {
	cmd := ""
	for i, r := range ready {
		if i > 0 && r.PublishWith != cmd {
			return ""
		}
		cmd = r.PublishWith
	}
	return cmd
}

// embargoPlanWhen points a printed publish command at its rule.
const embargoPlanWhen = "When: commands/embargo.md, Publish"

// embargoSummary is bare `abcd embargo`.
func embargoSummary(out embargo.StatusResult) summary.Model {
	if out.NoStore {
		return embargoNoStore("")
	}
	held := len(out.Ready) + len(out.Waiting) + len(out.NoFix)
	publish := embargoPublishCommand(out.Ready)
	if publish == "" {
		publish = "abcd embargo --list"
	}
	m := summary.Model{
		Title: summary.Title{Name: "abcd embargo"},
		Facts: []summary.Fact{{
			Count: held, Noun: nounFor(held, "advisory held", "advisories held"),
			Groups: largestFirst([]summary.Group{
				{Label: "Ready to publish", Count: len(out.Ready), Sub: publish},
				{Label: "Waiting on a release", Count: len(out.Waiting), Sub: "abcd embargo --list"},
				{Label: "No fix recorded", Count: len(out.NoFix)},
			}),
		}},
	}
	switch {
	case len(out.Ready) > 0:
		m.Run.Command, m.Run.Sub = out.Ready[0].PublishWith, embargoPlanWhen
	case held > 0:
		m.Run.Command = "abcd embargo --list"
	}
	return m
}

// embargoRowsSummary is `abcd embargo --list`: the advisories under a heading
// per state, each its record id and advisory id, and in grey beneath the
// command that shows its publication plan or the reason it waits.
func embargoRowsSummary(out embargo.StatusResult) summary.Model {
	if out.NoStore {
		return embargoNoStore("list")
	}
	m := summary.Model{Title: summary.Title{Name: "abcd embargo", Mode: "list"}}
	section := func(heading string, lines []summary.Line) {
		if len(lines) == 0 {
			return
		}
		if len(m.Body) > 0 {
			m.Body = append(m.Body, summary.Line{})
		}
		m.Body = append(append(m.Body, summary.Line{Lead: heading}), lines...)
	}
	var ready, waiting, nofix []summary.Line
	for _, r := range out.Ready {
		ready = append(ready, summary.Line{Lead: r.IssueID, Text: r.GHSAID, Sub: r.PublishWith})
	}
	for _, r := range out.Waiting {
		waiting = append(waiting, summary.Line{Lead: r.IssueID, Text: r.GHSAID, Sub: termsafe.Sanitize(r.Reason)})
	}
	for _, r := range out.NoFix {
		nofix = append(nofix, summary.Line{Lead: r.IssueID, Text: r.GHSAID})
	}
	if len(ready) > 0 {
		ready = append(ready, summary.Line{Lead: embargoPlanWhen})
	}
	section("Ready to publish", ready)
	section("Waiting on a release", waiting)
	section("No fix recorded", nofix)
	if len(m.Body) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "advisories held"}}
	}
	return m
}
