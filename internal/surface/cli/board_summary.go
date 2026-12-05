package cli

// board_summary.go draws the facilitator's board (`abcd --view facilitator`,
// text form) as a summary (Design labs, CLI output): what is building, ready
// and parked, the next intent up in grey under ready, the model roles and
// the facilitator mode with where each is set, a count line for each thing
// waiting on someone (peers, worktrees to clear, the inbox, dependency bumps,
// findings owed), each doubt as a short warning, and the build of the next
// intent up as the command to run. The markdown form and --json are as they
// were; the product thinker's view is the board's own render.

import (
	"strings"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/reviews"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// layerWords is where a setting is set, as the board's grey line says it.
var layerWords = map[string]string{
	"repo":    "set by the project",
	"machine": "set on this machine",
	"home":    "set in another account's home",
	"bundled": "abcd's default",
	"flag":    "set by a flag",
}

// tableWords is whose routing table a model role comes from.
var tableWords = map[string]string{
	"repo":    "from the project's table",
	"machine": "from this machine's table",
	"bundled": "from abcd's defaults",
	"flag":    "from a flag",
}

// staleReviews counts the dated review folders past the threshold, and the
// command that re-runs them when every one is a consistency review.
func staleReviews(b *reviews.Board) (int, string) {
	if b == nil {
		return 0, ""
	}
	n, consistency := 0, true
	for _, r := range b.Rows {
		if r.Kind == reviews.KindReceipt || !r.Stale {
			continue
		}
		n++
		consistency = consistency && strings.HasSuffix(r.Scope, "consistency")
	}
	if n > 0 && consistency {
		return n, "abcd intent consistency"
	}
	return n, ""
}

// rolesSource is the grey line under the model roles: whose table the rows
// come from, or that they come from several.
func rolesSource(rows []oracle.BoardRow) string {
	winner := ""
	for i, r := range rows {
		if i > 0 && r.Winner != winner {
			return "from several tables"
		}
		winner = r.Winner
	}
	if w, ok := tableWords[winner]; ok {
		return w
	}
	return ""
}

// facilitatorSummary is the facilitator's board for st and the board's
// members b.
func facilitatorSummary(st core.StatusInfo, b boardOutput) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd", Mode: "facilitator"}}
	warn := func(text, sub string) { m.Warnings = append(m.Warnings, summary.Warning{Text: text, Sub: sub}) }
	switch {
	case !st.IsGitRepo:
		warn("Not a git repository", "")
	case !st.HasRecord:
		warn("No abcd record here", "abcd ahoy install")
	}
	if n, sub := staleReviews(b.Reviews); n > 0 {
		warn(summaryCount(n, "review")+" out of date", sub)
	}
	if f := b.Facilitator; f != nil && f.Error != "" {
		warn("Facilitator mode not read", "")
	}
	if st.HasRecord && b.Status == nil {
		warn("Readiness not read", "")
	}

	if s := b.Status; s != nil {
		building, head, headTitle := 0, "", ""
		for _, r := range s.Now {
			switch {
			case r.Lane != nil:
				building++
			case r.NextUp:
				head, headTitle = r.ID, termsafe.Sanitize(r.Title)
			}
		}
		ready := len(s.Next)
		if head != "" {
			ready++
		}
		next := ""
		if headTitle != "" {
			next = "next: " + headTitle
		}
		m.Facts = append(m.Facts,
			summary.Fact{Mark: summary.MarkActive, Count: building, Noun: "building"},
			summary.Fact{Mark: summary.MarkPositive, Count: ready, Noun: "ready to build", Sub: next},
			summary.Fact{Mark: summary.MarkNegative, Count: len(s.Later), Noun: "parked"},
		)
		// The head's id goes into a command a person runs, so only an id of
		// the intent id's form is offered.
		if recordid.ValidIntentID(head) {
			m.Run.Command = "abcd build " + head
		}
	}
	if len(b.Oracle) > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: len(b.Oracle), Noun: "model roles", Sub: rolesSource(b.Oracle)})
	}
	if f := b.Facilitator; f != nil && f.Mode != "" {
		m.Facts = append(m.Facts, summary.Fact{Value: termsafe.Sanitize(f.Mode), Noun: "facilitator", Sub: layerWords[f.Layer]})
	}
	if p := b.Peers; p != nil && p.IDs > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: p.IDs, Noun: "records differ at peers", Sub: "abcd peers"})
	}
	if w := b.Worktrees; w != nil && w.Reclaimable > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: w.Reclaimable, Noun: "worktrees to clear", Sub: "abcd ahoy worktree prune"})
	}
	if t := b.Inbox; t != nil && t.Reports > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: t.Reports, Noun: "reports in the inbox", Sub: "abcd inbox"})
	}
	if f := b.Bumps; f != nil && len(f.Branches) > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: len(f.Branches), Noun: "dependency bumps wait", Sub: "abcd launch reland"})
	}
	if f := b.Findings; f != nil && f.Open > 0 {
		m.Facts = append(m.Facts, summary.Fact{Count: f.Open, Noun: "findings owed", Sub: "abcd capture owed"})
	}
	return m
}
