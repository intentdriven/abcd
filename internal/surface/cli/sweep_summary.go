package cli

// sweep_summary.go draws `abcd sweep` and `abcd sweep --apply` as a summary
// (internal/surface/cli/summary): what can be cleared (or was), what is kept,
// broken into one row per thing that clears it, largest first, and the one
// command to run next. `--show <group>` lists one group's items, one short row
// each; --json is the whole result.

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/reservesweep"
	"github.com/intentdriven/abcd/internal/core/sweep"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The words --show takes: every row --apply acts on, the local branches not
// merged, and every row of one kind.
const (
	sweepShowClear        = "clear"
	sweepShowUnmerged     = "unmerged"
	sweepShowWorktrees    = "worktrees"
	sweepShowBranches     = "branches"
	sweepShowOrigin       = "origin"
	sweepShowReservations = "reservations"
	sweepShowInbox        = "inbox"
	sweepShowFlag         = "show"
)

// sweepShowKeys is every word --show takes, in the order its help names them.
func sweepShowKeys() []string {
	return []string{sweepShowClear, sweepShowUnmerged, sweepShowWorktrees, sweepShowBranches, sweepShowOrigin, sweepShowReservations, sweepShowInbox}
}

// sweepShowCmd is the command that lists one group's items.
func sweepShowCmd(key string) string { return "abcd sweep --show " + key }

// sweepKept is one row of the kept tree: what clears its items, or the
// detail that names them, and whether that command is one that clears them
// (the Run line names the largest such row first).
type sweepKept struct {
	label   string
	command string
	clears  bool
}

// The kept rows, in the order a tie between counts is broken in.
var (
	sweepKeptUnmerged = sweepKept{label: "Branches not merged", command: sweepShowCmd(sweepShowUnmerged)}
	sweepKeptHandBack = sweepKept{label: "Reserved, record open", command: "abcd drain --dry-run"}
	sweepKeptRecent   = sweepKept{label: "Reserved, touched lately",
		command: fmt.Sprintf("clears after %d days untouched", int(reservesweep.DefaultAge/(24*time.Hour)))}
	sweepKeptOrigin = sweepKept{label: "Origin branches not merged", command: sweepShowCmd(sweepShowOrigin)}
	// sweepKeptOriginAll is the origin row when some branch on it is kept
	// for another cause than not being merged: one command lists both, so
	// they share the row.
	sweepKeptOriginAll = sweepKept{label: "Origin branches kept", command: sweepShowCmd(sweepShowOrigin)}
	sweepKeptBehind    = sweepKept{label: "Merged, local main behind", command: "git pull --ff-only", clears: true}
	// sweepKeptHeadBehind is a merged branch HEAD lacks when HEAD is not the
	// default branch: no pull of the default branch changes what `git branch
	// -d` checks, so the row offers the listing, not a pull.
	sweepKeptHeadBehind   = sweepKept{label: "Merged, HEAD behind", command: sweepShowCmd(sweepShowBranches)}
	sweepKeptWorktrees    = sweepKept{label: "Worktrees kept", command: sweepShowCmd(sweepShowWorktrees)}
	sweepKeptBranches     = sweepKept{label: "Branches kept", command: sweepShowCmd(sweepShowBranches)}
	sweepKeptReservations = sweepKept{label: "Reservations kept", command: sweepShowCmd(sweepShowReservations)}
	sweepKeptInbox        = sweepKept{label: "Inbox reports kept", command: sweepShowCmd(sweepShowInbox)}
	sweepKeptOrder        = []sweepKept{sweepKeptUnmerged, sweepKeptHandBack, sweepKeptRecent, sweepKeptOrigin, sweepKeptOriginAll,
		sweepKeptBehind, sweepKeptHeadBehind, sweepKeptWorktrees, sweepKeptBranches, sweepKeptReservations, sweepKeptInbox}
)

// sweepKeptOf is the kept row r counts under, and false for a branch kept for
// its kind (the default branch, a release or status branch, origin's HEAD),
// which is never cleared and so not counted as left lying around.
func sweepKeptOf(r sweep.Row) (sweepKept, bool) {
	if r.Why == sweep.WhyProtected {
		return sweepKept{}, false
	}
	switch r.Kind {
	case sweep.RowBranch:
		switch r.Why {
		case sweep.WhyUnmerged:
			return sweepKeptUnmerged, true
		case sweep.WhyBehind:
			return sweepKeptBehind, true
		case sweep.WhyHeadBehind:
			return sweepKeptHeadBehind, true
		}
		return sweepKeptBranches, true
	case sweep.RowRemoteBranch:
		if r.Why == sweep.WhyUnmerged {
			return sweepKeptOrigin, true
		}
		return sweepKeptOriginAll, true
	case sweep.RowReservation:
		switch r.Why {
		case sweep.WhyHandBack:
			return sweepKeptHandBack, true
		case sweep.WhyRecent:
			return sweepKeptRecent, true
		}
		return sweepKeptReservations, true
	case sweep.RowInbox:
		return sweepKeptInbox, true
	}
	return sweepKeptWorktrees, true
}

// sweepActs reports whether the result acts on r: in a dry run, whether
// --apply would; applied, whether it did.
func sweepActs(res sweep.Result, r sweep.Row) bool {
	if res.Applied {
		return r.Outcome != sweep.OutcomeKept && r.Outcome != ""
	}
	return r.Action != sweep.ActionKeep && r.Action != ""
}

// sweepClearLabel is the cleared tree's row for r, in a dry run what --apply
// would do and applied what it did.
func sweepClearLabel(r sweep.Row, applied bool) string {
	type pair struct{ dry, done string }
	var p pair
	switch {
	case r.Action == sweep.ActionSavePatch || r.Outcome == sweep.OutcomeSaved:
		p = pair{"Patches to save", "Patches saved"}
	case r.Kind == sweep.RowBranch:
		p = pair{"Branches to delete", "Branches deleted"}
	case r.Kind == sweep.RowRemoteBranch:
		p = pair{"Origin branches to delete", "Origin branches deleted"}
	case r.Kind == sweep.RowReservation:
		p = pair{"Reservations to dispatch", "Reservations dispatched"}
	case r.Kind == sweep.RowInbox:
		p = pair{"Reports to file", "Reports filed"}
	default:
		p = pair{"Worktrees to remove", "Worktrees removed"}
	}
	if applied {
		return p.done
	}
	return p.dry
}

// countedRows is the rows of a tree counted under their labels, largest
// first, a tie broken by the order each label was first met in or, where
// given, by order.
func countedRows(labels []string, subs map[string]string, order func(string) int) []summary.Group {
	counts := map[string]int{}
	var seen []string
	for _, l := range labels {
		if counts[l] == 0 {
			seen = append(seen, l)
		}
		counts[l]++
	}
	if order != nil {
		slices.SortStableFunc(seen, func(a, b string) int { return order(a) - order(b) })
	}
	slices.SortStableFunc(seen, func(a, b string) int { return counts[b] - counts[a] })
	out := make([]summary.Group, len(seen))
	for i, l := range seen {
		out[i] = summary.Group{Label: l, Count: counts[l], Sub: subs[l]}
	}
	return out
}

// sweepSummary is the sweep's plain render as a summary model: what can be
// cleared (applied: what was), what is kept, one row per thing that clears
// it, largest first, the warnings in their short form, and the one command to
// run next. again is the --apply a dry run admits ("" applied).
func sweepSummary(res sweep.Result, again string) summary.Model {
	var cleared, kept []string
	subs := map[string]string{}
	clears := map[string]bool{}
	for _, r := range res.Rows {
		if sweepActs(res, r) {
			cleared = append(cleared, sweepClearLabel(r, res.Applied))
			continue
		}
		if k, ok := sweepKeptOf(r); ok {
			kept = append(kept, k.label)
			subs[k.label], clears[k.label] = k.command, k.clears
		}
	}
	// The branches on origin are one row, by the one command that lists
	// them: named for not being merged only when that is every one's cause.
	if slices.Contains(kept, sweepKeptOriginAll.label) {
		for i, l := range kept {
			if l == sweepKeptOrigin.label {
				kept[i] = sweepKeptOriginAll.label
			}
		}
		subs[sweepKeptOriginAll.label] = sweepKeptOriginAll.command
	}
	order := func(label string) int {
		return slices.IndexFunc(sweepKeptOrder, func(k sweepKept) bool { return k.label == label })
	}
	keptRows := countedRows(kept, subs, order)
	total := len(cleared) + len(kept)
	mode, clearLabel := "dry run", "Can clear"
	if res.Applied {
		mode, clearLabel = "apply", "Cleared"
	}
	run := summary.Run{}
	switch {
	case !res.Applied && len(cleared) > 0 && again != "":
		run = summary.Run{Command: again, Sub: sweepShowCmd(sweepShowClear)}
	default:
		run.Command = sweepRunNext(keptRows, clears)
	}
	return summary.Model{
		Title:    summary.Title{Name: "abcd sweep", Mode: mode},
		Warnings: sweepWarnings(res),
		Headlines: []summary.Headline{
			{Mark: summary.MarkPositive, Label: clearLabel, Count: len(cleared), Sub: sweepShare(len(cleared), total),
				Groups: countedRows(cleared, nil, nil)},
			{Mark: summary.MarkNegative, Label: "Kept", Count: len(kept), Sub: sweepShare(len(kept), total), Groups: keptRows},
		},
		Body: sweepAppliedBody(res),
		Run:  run,
	}
}

// sweepBodyWidth is the columns a body line of the applied sweep is wrapped
// to: the summary's 52 less its margin.
const sweepBodyWidth = 50

// sweepAppliedBody is what an applied run says beneath its counts: the lane
// it swept, whole, and what became of the reservation sweep's workflow (the
// run a dispatch started, or why none was and when its schedule runs it
// next), wrapped at words rather than cut, since the reason is the point.
func sweepAppliedBody(res sweep.Result) []summary.Line {
	if !res.Applied {
		return nil
	}
	var out []summary.Line
	if res.Lane != "" {
		out = append(out, summary.Line{Lead: "Lane", Text: res.Lane, Whole: true})
	}
	if res.Workflow != "" {
		const lead = "Workflow"
		// A continuation starts under the first line's text, past the lead
		// and its " · ", an indent the renderer lays.
		indent := textwidth.Columns(lead + " · ")
		for i, l := range textwidth.Wrap(termsafe.SanitizeLine(res.Workflow), sweepBodyWidth-indent) {
			if i == 0 {
				out = append(out, summary.Line{Lead: lead, Text: l, Whole: true})
				continue
			}
			out = append(out, summary.Line{Text: l, Indent: indent, Whole: true})
		}
	}
	return out
}

// sweepRunNext is the command to run next when nothing is left for --apply:
// the largest kept row whose command clears it, else the largest whose
// command is one to type, else none.
func sweepRunNext(rows []summary.Group, clears map[string]bool) string {
	for _, g := range rows {
		if clears[g.Label] {
			return g.Sub
		}
	}
	for _, g := range rows {
		if strings.HasPrefix(g.Sub, "abcd ") || strings.HasPrefix(g.Sub, "git ") {
			return g.Sub
		}
	}
	return ""
}

// sweepShare is a headline's share of the items counted, the context on the
// grey line under it ("100% of items"); none for a headline counting nothing.
func sweepShare(n, total int) string {
	if n == 0 || total == 0 {
		return ""
	}
	return summary.Share(n, total) + " of items"
}

// sweepWarnings are the run's checks that could not be made, in their short
// form, each with the command that clears it where one does; the whole
// wording of each stays in --json.
func sweepWarnings(res sweep.Result) []summary.Warning {
	var out []summary.Warning
	if res.ForgeNote != "" {
		out = append(out, summary.Warning{Text: "Merged judged from git (public)"})
	}
	if res.ReservationsUnread != "" {
		out = append(out, summary.Warning{Text: "No reservations fetch", Sub: "abcd peers"})
	}
	if res.ProcessCheckUnavailable != "" {
		out = append(out, summary.Warning{Text: "No process check"})
	}
	if res.RunsUnread != "" {
		out = append(out, summary.Warning{Text: "Build runs unread"})
	}
	if res.Refusal != "" {
		out = append(out, summary.Warning{Text: "Part of the sweep refused"})
	}
	return out
}

// sweepInShow reports whether r is one of the items --show key lists.
func sweepInShow(res sweep.Result, r sweep.Row, key string) bool {
	switch key {
	case sweepShowClear:
		return sweepActs(res, r)
	case sweepShowUnmerged:
		return r.Kind == sweep.RowBranch && r.Why == sweep.WhyUnmerged && !sweepActs(res, r)
	case sweepShowWorktrees:
		return r.Kind == sweep.RowWorktree || r.Kind == sweep.RowStray || r.Kind == sweep.RowEmbargoStore
	case sweepShowBranches:
		return r.Kind == sweep.RowBranch
	case sweepShowOrigin:
		return r.Kind == sweep.RowRemoteBranch
	case sweepShowReservations:
		return r.Kind == sweep.RowReservation
	case sweepShowInbox:
		return r.Kind == sweep.RowInbox
	}
	return false
}

// sweepRowWord is one item's short field on a --show row: what --apply would
// do (applied, what it did), or the cause it is kept for.
func sweepRowWord(res sweep.Result, r sweep.Row) string {
	if sweepActs(res, r) {
		if res.Applied {
			return string(r.Outcome)
		}
		return string(r.Action)
	}
	switch r.Why {
	case sweep.WhyProtected:
		return "protected"
	case sweep.WhyUnmerged:
		return "not merged"
	case sweep.WhyBehind:
		return "main behind"
	case sweep.WhyHeadBehind:
		return "HEAD behind"
	case sweep.WhyHandBack:
		return "record open"
	case sweep.WhyRecent:
		return "touched lately"
	}
	return "kept"
}

// renderSweepShow is `--show <key>`: the title block with the key as its
// mode, then one row per item of that group, its name and its short field,
// laid out by shortRows.
func renderSweepShow(w io.Writer, res sweep.Result, key string) {
	f := summaryFrame(w, false)
	for _, l := range summary.Render(summary.Model{Title: summary.Title{Name: "abcd sweep", Mode: key}}, f) {
		fmt.Fprintln(w, l)
	}
	var names, words []string
	for _, r := range res.Rows {
		if sweepInShow(res, r, key) {
			names = append(names, termsafe.SanitizeLine(r.Name))
			words = append(words, sweepRowWord(res, r))
		}
	}
	if len(names) == 0 {
		fmt.Fprintln(w, "  none")
		return
	}
	for _, l := range shortRows(names, words, f) {
		fmt.Fprintln(w, l)
	}
}

// shortRows lays out a list's rows, one per item: its name, which is acted
// on, then its short field after a gap, within the summary's width (52
// columns, a narrower window narrowing it). A name is never cut, since the
// list is what --apply acts on: a name too wide for its column is drawn whole
// on a line of its own, past the width if it must be, with its field on the
// next line in the field's column.
func shortRows(names, words []string, f summary.Frame) []string {
	width := summary.MaxWidth
	if f.Width > 0 {
		width = min(width, f.Width)
	}
	// A name is drawn as the renderer draws text at the margin: quoted when
	// its first word is the Run line's.
	names = slices.Clone(names)
	for i := range names {
		names[i] = summary.AtMargin(names[i], f)
	}
	nameW, wordW := 0, 0
	for i := range names {
		nameW = max(nameW, textwidth.Columns(names[i]))
		wordW = max(wordW, textwidth.Columns(words[i]))
	}
	const margin, gap = "  ", "  "
	nameW = min(nameW, max(width-len(margin)-len(gap)-wordW, 1))
	var out []string
	for i := range names {
		w := textwidth.Columns(names[i])
		switch {
		case words[i] == "":
			out = append(out, margin+names[i])
		case w <= nameW:
			out = append(out, margin+names[i]+strings.Repeat(" ", nameW-w)+gap+words[i])
		default:
			out = append(out, margin+names[i], margin+strings.Repeat(" ", nameW)+gap+words[i])
		}
	}
	return out
}
