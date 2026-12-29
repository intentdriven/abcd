package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
)

// drainGroup is one kind of open issue the dry run counts, keyed by the word
// `--show` takes, with the command that clears it. The dry run draws one row
// per command, so kinds a command shares are one row (Design labs, Drain
// dry-run, R3/CHOSEN.md): under facilitator.mode auto a serious issue is
// built through a reviewed run as a planned one is, so the two share a row.
type drainGroup struct {
	key   string
	label string
	// command clears the kind; "" names none (a live deferral lapses on its
	// own at the next release).
	command string
}

// The kinds, in the order a tie between rows is broken in. canFix is the
// eligible issues, drawn as the first headline rather than as a row.
const (
	drainCanFix   = "can-fix"
	drainNotes    = "notes"
	drainPlanned  = "planned"
	drainSerious  = "serious"
	drainRuling   = "ruling"
	drainDecision = "decision"
	drainNotReady = "not-ready"
	drainDeferred = "deferred"
	drainUnread   = "unreadable"
)

// The commands the rows and the Run line name.
const (
	drainBuildCmd  = "abcd build <id>"
	drainSeriousBy = "abcd capture resolve <id>"
	drainRunNext   = "abcd drain --drive"
)

// The dry run's two detail flags.
const (
	drainListFlag = "list"
	drainShowFlag = "show"
)

// drainGroups returns the kinds under the facilitator mode: under auto
// nothing is by hand, so a serious issue is built (`abcd build`); under a
// person's mode it is fixed by hand and then resolved.
func drainGroups(auto bool) []drainGroup {
	serious := drainSeriousBy
	if auto {
		serious = drainBuildCmd
	}
	return []drainGroup{
		{key: drainNotes, label: "Notes and ideas", command: "abcd capture promote <id>"},
		{key: drainPlanned, label: "Planned", command: drainBuildCmd},
		{key: drainSerious, label: "Serious", command: serious},
		{key: drainRuling, label: "Waiting on a ruling", command: `abcd decide "<ruling>" --no-rule-text`},
		{key: drainDecision, label: "Needs a decision", command: `abcd decide --adr "<title>"`},
		{key: drainNotReady, label: "Not ready yet", command: "abcd capture remedy <id>"},
		{key: drainDeferred, label: "Deferred"},
		{key: drainUnread, label: "Unreadable", command: "abcd lint"},
	}
}

// drainGroupKeys is every word --show takes, can-fix first.
func drainGroupKeys() []string {
	keys := []string{drainCanFix}
	for _, g := range drainGroups(false) {
		keys = append(keys, g.key)
	}
	return keys
}

// drainKindOf is the kind one disposition counts under, read from the rule
// that decided it: the eligible ones can be fixed; a category outside the
// fixable set is a note or an idea; one linked to an intent is planned; a
// severity above the drain's or a security issue is serious; the marker a
// trust-rule hand-back wrote needs a decision record, and a remedy opening
// "Waits on" a ruling; one blocked by another open issue or with no real
// remedy is not ready; a live deferral is deferred; and a record the reader
// refuses, or one not open, is unreadable.
func drainKindOf(v capture.DrainVerdict) string {
	switch {
	case v.Outcome == capture.DrainEligible:
		return drainCanFix
	case v.Rule == capture.RuleCategory:
		return drainNotes
	case v.Rule == capture.RulePromoted:
		return drainPlanned
	case v.Rule == capture.RuleSeverity, v.Rule == capture.RuleSecurity:
		return drainSerious
	case v.Rule == capture.RuleWaitsOnRuling:
		return drainRuling
	case v.Rule == capture.RuleDecisionNeeded:
		return drainDecision
	case v.Rule == capture.RuleBlocked, v.Rule == capture.RuleRemedy:
		return drainNotReady
	case v.Rule == capture.RuleDeferred:
		return drainDeferred
	}
	return drainUnread
}

// drainFacilitatorAuto reports whether facilitator.mode is auto for the
// repository, read as the board reads it (landing.ShownFacilitator); a mode
// that cannot be read is a person's.
func drainFacilitatorAuto(repoRoot string) bool {
	f, err := landing.ShownFacilitator(repoRoot)
	return err == nil && f.Mode == landing.ModeAuto
}

// drainSummary is the dry run's plain render as a summary model: the can-fix
// and cannot-fix headlines, each with its share of the open issues on the grey
// line under it, one row per
// command that clears a kind, largest first, the warnings in their short form,
// and the one command to run next.
func drainSummary(pv loop.DrainPreview, auto bool) summary.Model {
	counts := map[string]int{}
	for _, v := range pv.Dispositions {
		counts[drainKindOf(v)]++
	}
	total := len(pv.Dispositions)
	canFix := counts[drainCanFix]
	type rowAt struct {
		group summary.Group
		order int
	}
	var rows []rowAt
	byCommand := map[string]int{}
	for i, g := range drainGroups(auto) {
		n := counts[g.key]
		if n == 0 {
			continue
		}
		if at, ok := byCommand[g.command]; ok && g.command != "" {
			rows[at].group.Count += n
			rows[at].group.Label += " · " + lowerFirst(g.label)
			continue
		}
		byCommand[g.command] = len(rows)
		rows = append(rows, rowAt{group: summary.Group{Label: g.label, Count: n, Sub: g.command}, order: i})
	}
	slices.SortStableFunc(rows, func(a, b rowAt) int {
		if a.group.Count != b.group.Count {
			return b.group.Count - a.group.Count
		}
		return a.order - b.order
	})
	groups := make([]summary.Group, len(rows))
	for i, r := range rows {
		groups[i] = r.group
	}
	run := ""
	switch {
	case canFix > 0:
		run = drainRunNext
	case len(groups) > 0:
		run = groups[0].Sub
	}
	return summary.Model{
		Title:    summary.Title{Name: "abcd drain", Mode: "dry run"},
		Warnings: drainWarnings(pv),
		Headlines: []summary.Headline{
			{Mark: summary.MarkPositive, Label: "Can fix", Count: canFix, Sub: drainShare(canFix, total)},
			{Mark: summary.MarkNegative, Label: "Cannot fix", Count: total - canFix, Sub: drainShare(total-canFix, total), Groups: groups},
		},
		Run: summary.Run{Command: run},
	}
}

// drainShare is a headline's share of the open issues, the context on the
// grey line under it ("60% of open issues"); none when nothing is open.
func drainShare(n, total int) string {
	if total == 0 {
		return ""
	}
	return summary.Share(n, total) + " of open issues"
}

// lowerFirst is s with its first letter in lower case, as a label joined
// after another reads ("Planned · serious").
func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[n:]
}

// drainWarnings are the dry run's warnings in their short form, each with the
// command that clears it where one does: a release tag this copy lacks or
// holds none of (deferrals cannot be read), a rule loosening abcd's floors, an
// origin that could not be read or a copy behind it, and a bundle cap ignored.
// The whole wording of each stays in --list.
func drainWarnings(pv loop.DrainPreview) []summary.Warning {
	var out []summary.Warning
	switch {
	case pv.AnchorStale != "":
		out = append(out, summary.Warning{Text: "This copy lacks release " + pv.AnchorStale, Sub: "git fetch --tags"})
	case pv.AnchorUnknown:
		out = append(out, summary.Warning{Text: "This copy holds no release tag", Sub: "git fetch --tags"})
	}
	if len(pv.Loosened) > 0 {
		out = append(out, summary.Warning{Text: "The rule loosens " + strings.Join(pv.Loosened, ", ")})
	}
	switch {
	case pv.Origin == nil && pv.OriginUnread != "":
		out = append(out, summary.Warning{Text: "Origin unread: planned from this copy", Sub: "git fetch origin"})
	case pv.Origin != nil && pv.Origin.Behind == 1:
		out = append(out, summary.Warning{Text: "This copy is 1 commit behind " + pv.Origin.Ref})
	case pv.Origin != nil && pv.Origin.Behind > 1:
		out = append(out, summary.Warning{Text: fmt.Sprintf("This copy is %d commits behind %s", pv.Origin.Behind, pv.Origin.Ref)})
	}
	if pv.BundleMaxIgnored != "" {
		out = append(out, summary.Warning{Text: "This repository's bundle cap is ignored"})
	}
	return out
}

// renderDrainShow is `--show <kind>`: the title block, then each open issue of
// that kind on a row within 52 columns, its id whole, its severity and
// category, and its title (or, with none, the reason it is of that kind) cut
// at a word.
func renderDrainShow(w io.Writer, pv loop.DrainPreview, key string, auto bool) {
	label := "Can fix"
	for _, g := range drainGroups(auto) {
		if g.key == key {
			label = g.label
		}
	}
	// The rows are the summary's own: the id whole in its column, the kind in
	// the next, the title cut at a word within 52 columns.
	m := summary.Model{Title: summary.Title{Name: "abcd drain", Mode: strings.ToLower(label)}}
	for _, v := range pv.Dispositions {
		if drainKindOf(v) != key {
			continue
		}
		text := v.Title
		if text == "" {
			text = v.Reason
		}
		m.Rows = append(m.Rows, summary.Row{ID: v.ID, Kind: strings.TrimSpace(string(v.Severity) + " " + string(v.Category)), Text: text})
	}
	for _, l := range summary.Render(m, summaryFrame(w, false)) {
		fmt.Fprintln(w, l)
	}
	if len(m.Rows) == 0 {
		fmt.Fprintln(w, "  none")
	}
}
