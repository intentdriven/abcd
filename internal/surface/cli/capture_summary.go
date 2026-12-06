package cli

// capture_summary.go draws the issue ledger's read-only views as summaries
// (internal/surface/cli/summary, Design labs, CLI output): the bare board,
// `capture list` and `capture mentions`. The bare board and bare mentions are
// a breakdown, a count first over a tree by severity or by where a record is
// named, with the command that lists each branch in grey under it; `capture
// list` with its required filter lists the rows. --json is unchanged by all
// of it.

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/lint"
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
		ws = append(ws, summary.Warning{Text: summaryCount(skipped, "record") + " skipped", Sub: captureSkippedCommand})
	}
	if uncommitted > 0 {
		ws = append(ws, summary.Warning{Text: summaryCount(uncommitted, "record") + " not committed"})
	}
	return ws
}

// captureSkippedCommand lists the records the reader refused, which no count
// or row includes: each one's path, the layer that refused it and the error.
const captureSkippedCommand = "abcd capture list --skipped"

// captureReadingCommand lists the reading items nobody has answered, each
// held item and each tree the walk declined to read.
const captureReadingCommand = "abcd capture --" + captureShowFlag + " " + captureShowReading

// captureShowFlag and its one value, reading, list what the bare board counts
// on its reading line.
const (
	captureShowFlag    = "show"
	captureShowReading = "reading"
)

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
		m.Warnings = append(m.Warnings, summary.Warning{Text: summaryCount(n, "reading tree") + " unread", Sub: captureReadingCommand})
	}
	o := b.Outstanding
	if n := len(o.Undispositioned) + len(o.Unadmitted) + len(o.Contested) + len(o.Cyclic) + len(o.Unreadable); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "reading item unanswered", "reading items unanswered"), Sub: captureReadingCommand})
	}
	// A hold is answered and parked until its exit condition, which the
	// listing names; it is counted apart from the unanswered.
	if n := len(o.OpenHolds); n > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: n, Noun: nounFor(n, "reading item held", "reading items held"), Sub: captureReadingCommand})
	}
	if b.OpenCount > 0 {
		m.Run.Command = captureRunNext
	}
	return m
}

// captureRowsSummary is `capture list` with a state, a severity or both: one
// row per matching issue in the list's derived-priority order (unblocked
// first, then by severity, a row still blocked by an open record demoted
// beneath), each its id, its severity (its state before it under --all), its
// slug cut to the width, its markers whole, and the first line of its body in
// grey under it. An empty list is counted, and the drain's dry run follows
// open rows.
func captureRowsSummary(state capture.State, severities []capture.Severity, res capture.ListResult) summary.Model {
	mode := stateWord(state)
	if len(severities) > 0 {
		words := make([]string, len(severities))
		for i, s := range severities {
			words[i] = string(s)
		}
		mode += " · " + strings.Join(words, ", ")
	}
	m := summary.Model{
		Title:    summary.Title{Name: "abcd capture", Mode: mode},
		Warnings: ledgerWarnings(len(res.Skipped), 0),
	}
	open := false
	for _, iss := range res.Issues {
		kind := string(iss.Severity)
		if state == capture.StateAll {
			kind = string(iss.Status) + " " + kind
		}
		m.Rows = append(m.Rows, summary.Row{ID: iss.ID, Kind: kind, Text: iss.Slug, Tail: issueMarkers(iss), Sub: issueSummary(iss)})
		open = open || iss.Status == capture.StateOpen
	}
	if len(m.Rows) == 0 {
		noun := "issue"
		if state != capture.StateAll {
			noun = stateWord(state) + " issue"
		}
		m.Facts = []summary.Fact{{Count: 0, Noun: noun + "s"}}
	}
	if open {
		m.Run.Command = captureRunNext
	}
	return m
}

// issueSummary is the grey line under a row: the first line of the record's
// body, its markdown marker taken off (summaryNote), which the renderer cuts
// at a word to the width.
func issueSummary(iss capture.Issue) string {
	return strings.TrimSuffix(strings.TrimPrefix(summaryNote(iss.Body), " — "), "…")
}

// issueMarkers is a row's tail: the open records still blocking it, then
// whether git reports its file as not committed, which leaves it in no state
// to any other branch or gate.
func issueMarkers(iss capture.Issue) string {
	var marks []string
	if len(iss.BlockedByOpen) > 0 {
		marks = append(marks, "[blocked-by "+strings.Join(iss.BlockedByOpen, ",")+"]")
	}
	if iss.Uncommitted {
		marks = append(marks, "[uncommitted]")
	}
	return strings.Join(marks, " ")
}

// writeSkippedRecords is `capture list --skipped`: one line per record the
// reader refused, its path, the layer that refused it and the error. Path and
// error echo the file's own name and bytes, so each is written as a field
// (wholeField).
func writeSkippedRecords(w io.Writer, skipped []capture.SkipRecord) {
	if len(skipped) == 0 {
		fmt.Fprintln(w, "no record skipped")
		return
	}
	f := summaryFrame(w, false)
	for _, sk := range skipped {
		layer := "reader"
		if sk.Layer != "" {
			layer = string(sk.Layer) + " layer"
		}
		fmt.Fprintln(w, wholeField(f, sk.Path)+"  refused by the "+wholeField(f, layer)+": "+wholeField(f, sk.Error))
	}
}

// writeReadingItems is `capture --show reading`: one line per reading item
// nobody has answered, each held item with its exit condition, and each tree
// the walk declined to read, each value from a record written as a field
// (wholeField). Its words are the reading_outstanding report's, which
// record-lint also renders.
func writeReadingItems(w io.Writer, o lint.OutstandingReadings) {
	if len(o.Undispositioned)+len(o.Unadmitted)+len(o.Contested)+len(o.Cyclic)+len(o.Unreadable)+len(o.OpenHolds)+len(o.Unsafe) == 0 {
		fmt.Fprintln(w, "no reading item outstanding")
		return
	}
	f := summaryFrame(w, false)
	item := func(id, run, state, path string) {
		fmt.Fprintln(w, wholeField(f, id)+"  "+wholeField(f, state)+"  in run "+wholeField(f, run)+"  "+wholeField(f, path))
	}
	for _, i := range o.Undispositioned {
		item(i.Item, i.Run, "unanswered", i.Path)
	}
	for _, i := range o.Unadmitted {
		item(i.Item, i.Run, "neither admitted nor declined", i.Path)
	}
	for _, c := range o.Contested {
		item(c.Item, c.Run, "contested by "+strings.Join(c.Standing, ", "), c.Path)
	}
	for _, i := range o.Cyclic {
		item(i.Item, i.Run, "answers supersede one another", i.Path)
	}
	for _, u := range o.Unreadable {
		item(u.Item, u.Run, "answer "+u.Disposition+" unreadable", u.Path)
	}
	for _, h := range o.OpenHolds {
		fmt.Fprintln(w, wholeField(f, h.Item)+"  held by "+wholeField(f, h.Disposition)+" until "+wholeField(f, h.ExitCondition)+"  "+wholeField(f, h.Path))
	}
	for _, u := range o.Unsafe {
		fmt.Fprintln(w, wholeField(f, u.Path)+"  not read: "+wholeField(f, u.Reason))
	}
}

// wholeField is s, one value from a record or a remote written whole into a
// line of a listing between the listing's own words: made terminal-safe as
// one line and written as summary.Field writes it, its spaces at both ends
// cut, quoted when it opens with the Run line's word, prepared as text
// drawn whole.
func wholeField(f summary.Frame, s string) string {
	return summary.Field(termsafe.SanitizeLine(s), f)
}

// wholeLines is text of several lines from a record or a remote, made
// terminal-safe as a block and written line by line as fields, each line
// keeping the blanks it opens with as its indent. The carriage return of a
// CRLF line end is dropped, not drawn.
func wholeLines(f summary.Frame, text string) string {
	lines := strings.Split(termsafe.SanitizeBlock(text), "\n")
	for i, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		rest := strings.TrimLeft(l, " ")
		lines[i] = l[:len(l)-len(rest)] + wholeField(f, rest)
	}
	return strings.Join(lines, "\n")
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

// mentionGroups are the kinds of mention, each with the command that lists
// its rows: declared fixed by a commit's Resolves: trailer while the record
// stays open (listed under the count, each with the commit to read), named
// in code (`--code`) and named in a record alone (`--record`).
var mentionGroups = []struct {
	strength, label, sub string
}{
	{capture.StrengthResolves, "Declared fixed", ""},
	{capture.StrengthTree, "Named in code", "abcd capture mentions --code"},
	{capture.StrengthRecord, "Named in a record", "abcd capture mentions --record"},
}

// mentionsSummary is bare `abcd capture mentions`: how many open issues the
// default branch's history names, its walk in grey beneath, broken down by
// how they were named; then each issue a commit declared fixed, its id and
// that commit's subject, with `git show` of that commit beneath; and the first
// of those reads as the next move, under it the caution that a mention is not
// a fix.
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
	for _, r := range res.Rows {
		if r.Strength != capture.StrengthResolves {
			continue
		}
		label := termsafe.SanitizeLine(r.ID)
		show := ""
		if len(r.Evidence) > 0 {
			label += "  " + termsafe.SanitizeLine(r.Evidence[0].Subject)
			show = commitShow(r.Evidence[0].Commit)
		}
		m.Verbs = append(m.Verbs, summary.Verb{Label: label, Command: show})
		if m.Run.Command == "" {
			m.Run.Command = show
		}
	}
	// With no issue declared fixed, the read is of the strongest mention's
	// commit, the first row's.
	if m.Run.Command == "" && len(res.Rows) > 0 && len(res.Rows[0].Evidence) > 0 {
		m.Run.Command = commitShow(res.Rows[0].Evidence[0].Commit)
	}
	if m.Run.Command != "" {
		m.Run.Sub = mentionCaution
	}
	return m
}

// mentionCaution is the line under the mentions summary's Run line: a commit
// that named an issue is a lead to read, not a resolution.
const mentionCaution = "A mention is not a fix"

// commitHash is the form of a commit's object name as git prints it.
var commitHash = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// commitShow is `git show` of commit by its short name, the read step for a
// mention; "" when commit is not a commit's object name.
func commitShow(commit string) string {
	if !commitHash.MatchString(commit) {
		return ""
	}
	return "git show " + commit[:min(len(commit), 12)]
}

// mentionRowsSummary is `capture mentions --code` or `--record`: one row per
// open issue named that way, its id and the subject of the commit that named
// it most strongly.
func mentionRowsSummary(res capture.MentionsResult, strength, word string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd capture", Mode: "mentions · " + word}, Warnings: ledgerWarnings(len(res.Skipped), 0)}
	for _, r := range res.Rows {
		if r.Strength == strength && len(r.Evidence) > 0 {
			m.Rows = append(m.Rows, summary.Row{ID: r.ID, Text: termsafe.Sanitize(r.Evidence[0].Subject)})
			if m.Run.Command == "" {
				m.Run.Command = commitShow(r.Evidence[0].Commit)
			}
		}
	}
	if m.Run.Command != "" {
		m.Run.Sub = mentionCaution
	}
	return m
}
