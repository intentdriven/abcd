package cli

// capture_summary.go draws the issue ledger's read-only views as summaries
// (internal/surface/cli/summary, Design labs, CLI output): the bare board,
// `capture list` and `capture mentions`. The default is a breakdown, a count
// first over a tree by severity or by where a record is named, with the
// command that lists each branch in grey under it; the rows come only behind
// a filter (`--major`, `--code`, …). --json is unchanged by all of it.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// captureSeverities are the severities a list filters on, most urgent first:
// the order the breakdown's rows and the filtered rows are drawn in.
var captureSeverities = []capture.Severity{capture.SeverityCritical, capture.SeverityMajor, capture.SeverityMinor, capture.SeverityNitpick}

// captureRunNext is the command a ledger with open issues is most often taken
// to next: the drain's dry run, which says what can be fixed unattended.
const captureRunNext = "abcd drain --dry-run"

// stateWord is a state as the summary words it: its folder's name, "all" for
// every state.
func stateWord(s capture.State) string {
	if s == capture.StateAll || s == "" {
		return "all"
	}
	return string(s)
}

// severityGroups is issues broken down by severity, most urgent first, each
// with the command that lists its rows: `abcd capture list --<severity>` for
// the open ledger (a severity alone lists the open issues), the state's flag
// before it for any other. A severity outside the four is counted under its
// own name with no command.
func severityGroups(issues []capture.Issue, state capture.State) []summary.Group {
	counts := map[capture.Severity]int{}
	var other []capture.Severity
	for _, iss := range issues {
		if counts[iss.Severity] == 0 && !isListSeverity(iss.Severity) {
			other = append(other, iss.Severity)
		}
		counts[iss.Severity]++
	}
	prefix := "abcd capture list "
	if state != capture.StateOpen {
		prefix += "--" + stateWord(state) + " "
	}
	var groups []summary.Group
	for _, s := range captureSeverities {
		groups = append(groups, summary.Group{Label: titleWord(string(s)), Count: counts[s], Sub: prefix + "--" + string(s)})
	}
	for _, s := range other {
		groups = append(groups, summary.Group{Label: titleWord(termsafe.Sanitize(string(s))), Count: counts[s]})
	}
	return groups
}

// nounFor is noun for one, nouns for any other count.
func nounFor(n int, noun, nouns string) string {
	if n == 1 {
		return noun
	}
	return nouns
}

// summaryCount is n grouped by thousands and its noun, plural unless n is one
// ("12,990 commits"): a count inside a summary's text.
func summaryCount(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return summary.Count(n) + " " + noun + "s"
}

// isListSeverity reports whether s is one of the four a list filters on.
func isListSeverity(s capture.Severity) bool {
	for _, c := range captureSeverities {
		if s == c {
			return true
		}
	}
	return false
}

// titleWord is s with its first letter upper-cased ("major" → "Major").
func titleWord(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// ledgerWarnings are the doubts about a ledger's counts: records the reader
// refused, which no count includes, and records not committed, which no other
// branch or gate reads yet.
func ledgerWarnings(skipped, uncommitted int) []summary.Warning {
	var ws []summary.Warning
	if skipped > 0 {
		ws = append(ws, summary.Warning{Text: summaryCount(skipped, "record") + " unreadable", Sub: "abcd lint"})
	}
	if uncommitted > 0 {
		ws = append(ws, summary.Warning{Text: summaryCount(uncommitted, "record") + " not committed"})
	}
	return ws
}

// captureListSummary is `abcd capture list --<state>` with no severity: the
// state's count over its tree by severity, and for --all the other two states
// counted beneath it. open is the open issues, every listed issue for one
// state; resolved and wontfix are counted only for --all.
func captureListSummary(state capture.State, res capture.ListResult) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd capture", Mode: stateWord(state)}, Warnings: ledgerWarnings(len(res.Skipped), 0)}
	byState := map[capture.State][]capture.Issue{}
	for _, iss := range res.Issues {
		byState[capture.State(iss.Status)] = append(byState[capture.State(iss.Status)], iss)
	}
	if state != capture.StateAll {
		m.Facts = []summary.Fact{{Count: len(res.Issues), Noun: nounFor(len(res.Issues), stateWord(state)+" issue", stateWord(state)+" issues"), Groups: severityGroups(res.Issues, state)}}
		if state == capture.StateOpen && len(res.Issues) > 0 {
			m.Run.Command = captureRunNext
		}
		return m
	}
	open := byState[capture.StateOpen]
	m.Facts = ledgerFacts(len(open), severityGroups(open, capture.StateOpen), len(byState[capture.StateResolved]), len(byState[capture.StateWontfix]))
	if len(open) > 0 {
		m.Run.Command = captureRunNext
	}
	return m
}

// ledgerFacts are the ledger's three counts: the open issues over their tree,
// then the resolved and the wontfix, each with the command that lists them.
func ledgerFacts(open int, groups []summary.Group, resolved, wontfix int) []summary.Fact {
	return []summary.Fact{
		{Count: open, Noun: nounFor(open, "open issue", "open issues"), Groups: groups},
		{Count: resolved, Noun: "resolved", Sub: "abcd capture list --resolved"},
		{Count: wontfix, Noun: "wontfix", Sub: "abcd capture list --wontfix"},
	}
}

// captureBoardSummary is bare `abcd capture`: the ledger's three counts, the
// open issues broken down by severity, the reading items nobody has answered
// counted on a line of their own, and the drain's dry run as the next move.
// open is the open issues as listed; the board's counts are the status's.
func captureBoardSummary(b captureBoard, open []capture.Issue) summary.Model {
	m := summary.Model{
		Title:    summary.Title{Name: "abcd capture"},
		Warnings: ledgerWarnings(b.SkippedCount, b.UncommittedCount),
		Facts:    ledgerFacts(b.OpenCount, severityGroups(open, capture.StateOpen), b.ResolvedCount, b.WontfixCount),
	}
	if n := len(b.Outstanding.Unsafe); n > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: summaryCount(n, "reading tree") + " unread", Sub: "abcd lint"})
	}
	o := b.Outstanding
	if n := len(o.Undispositioned) + len(o.Unadmitted) + len(o.Contested) + len(o.Cyclic) + len(o.Unreadable); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "reading item unanswered", "reading items unanswered"), Sub: "abcd lint"})
	}
	// A hold is answered and parked until its exit condition, which --json
	// carries; it is counted apart from the unanswered.
	if n := len(o.OpenHolds); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "reading item held", "reading items held")})
	}
	if b.OpenCount > 0 {
		m.Run.Command = captureRunNext
	}
	return m
}

// captureRowsSummary is `capture list` with a severity filter: one short row
// per issue in the list's order, the id and its text, under the title block.
func captureRowsSummary(state capture.State, severities []capture.Severity, res capture.ListResult) summary.Model {
	words := make([]string, len(severities))
	for i, s := range severities {
		words[i] = string(s)
	}
	m := summary.Model{
		Title:    summary.Title{Name: "abcd capture", Mode: stateWord(state) + " · " + strings.Join(words, ", ")},
		Warnings: ledgerWarnings(len(res.Skipped), 0),
	}
	// The list's own order: unblocked first, then by severity, a row still
	// blocked by an open record demoted beneath.
	for _, iss := range res.Issues {
		m.Rows = append(m.Rows, summary.Row{ID: iss.ID, Text: issueText(iss)})
	}
	return m
}

// issueText is the short field an issue's row shows: the first line of its
// body, its markdown marker taken off, or its slug when the body is empty.
func issueText(iss capture.Issue) string {
	if s := strings.TrimPrefix(summaryNote(iss.Body), " — "); s != "" {
		return strings.TrimSuffix(s, "…")
	}
	return termsafe.Sanitize(iss.Slug)
}

// filterSeverities is issues with one of severities, in the order listed.
func filterSeverities(issues []capture.Issue, severities []capture.Severity) []capture.Issue {
	var out []capture.Issue
	for _, iss := range issues {
		for _, s := range severities {
			if iss.Severity == s {
				out = append(out, iss)
				break
			}
		}
	}
	return out
}

// mentionGroups are the kinds of mention, each with the command that clears
// or lists its rows: named in code (`--code`), named in a record alone
// (`--record`), and declared fixed by a commit's Resolves: trailer while the
// record stays open, which the resolve clears.
var mentionGroups = []struct {
	strength, label, sub string
}{
	{capture.StrengthResolves, "Declared fixed", "abcd capture resolve <id>"},
	{capture.StrengthTree, "Named in code", "abcd capture mentions --code"},
	{capture.StrengthRecord, "Named in a record", "abcd capture mentions --record"},
}

// mentionsSummary is bare `abcd capture mentions`: how many open issues the
// default branch's history names, its walk in grey beneath, broken down by
// how they were named, and the resolve as the next move.
func mentionsSummary(res capture.MentionsResult) summary.Model {
	counts := map[string]int{}
	for _, r := range res.Rows {
		counts[r.Strength]++
	}
	f := summary.Fact{Count: len(res.Rows), Noun: "maybe fixed", Sub: "from " + summaryCount(res.Commits, "commit") + " on " + termsafe.Sanitize(res.Ref)}
	for _, g := range mentionGroups {
		f.Groups = append(f.Groups, summary.Group{Label: g.label, Count: counts[g.strength], Sub: g.sub})
	}
	m := summary.Model{Title: summary.Title{Name: "abcd capture", Mode: "mentions"}, Warnings: ledgerWarnings(len(res.Skipped), 0), Facts: []summary.Fact{f}}
	if len(res.Rows) > 0 {
		m.Run.Command = "abcd capture resolve <id>"
	}
	return m
}

// mentionRowsSummary is `capture mentions --code` or `--record`: one row per
// open issue named that way, its id and the subject of the commit that named
// it most strongly.
func mentionRowsSummary(res capture.MentionsResult, strength, word string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd capture", Mode: "mentions · " + word}, Warnings: ledgerWarnings(len(res.Skipped), 0)}
	for _, r := range res.Rows {
		if r.Strength == strength && len(r.Evidence) > 0 {
			m.Rows = append(m.Rows, summary.Row{ID: r.ID, Text: termsafe.Sanitize(r.Evidence[0].Subject)})
		}
	}
	if len(m.Rows) > 0 {
		m.Run.Command = "abcd capture resolve <id>"
	}
	return m
}
