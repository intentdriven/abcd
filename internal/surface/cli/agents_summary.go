package cli

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// agentsSummary is bare `abcd agents` in the summary layout: the launches
// broken down by how they ended, the money spent per key, the estimate, the
// tokens and the API time, each one number, and a warning for each thing the
// read could not settle. The rows are behind --list (agentsRowsSummary), and
// every field behind --json.
func agentsSummary(o agentsOutput, current bool) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd agents", Mode: agentsMode(o.Scope, current)}}
	m.Warnings = agentsWarnings(o, agentsCommand(o.Scope, current)+" --list")
	t := o.Totals
	m.Facts = []summary.Fact{{Count: t.Launches, Noun: nounFor(t.Launches, "launch", "launches"), Groups: agentsOutcomes(t)}}
	if t.Launches == 0 && len(o.Unreadable) == 0 {
		return m
	}
	for _, key := range slices.Sorted(maps.Keys(t.SpendByKey)) {
		m.Facts = append(m.Facts, summary.Fact{Value: agentsUSD(t.SpendByKey[key]), Noun: "spent", Sub: "key " + termsafe.Sanitize(key)})
	}
	if t.EstimateUSD > 0 {
		m.Facts = append(m.Facts, summary.Fact{Value: agentsUSD(t.EstimateUSD), Noun: "estimated", Sub: "may still be billed"})
	}
	m.Facts = append(m.Facts,
		summary.Fact{Count: int(t.Tokens), Noun: nounFor(int(t.Tokens), "token", "tokens"), Sub: agentsTokenBasis},
		summary.Fact{Value: agentsDuration(t.APIMillis), Noun: "API time"})
	if len(t.SpendByKey) > 0 || t.EstimateUSD > 0 {
		m.Body = agentsCostNote
	}
	m.Run.Command = agentsCommand(o.Scope, current) + " --list"
	return m
}

// agentsTokenBasis is runner.TokenBasis short enough for a sub-line; the
// whole sentence is --json's token_basis.
const agentsTokenBasis = "prompt, completion and cache"

// agentsCostNote is the head of runner.CostNote as two short lines, said
// wherever a cost is shown; the whole note is --json's cost_note.
var agentsCostNote = []summary.Line{{Text: "Costs are the harness's estimates", Sub: "the provider's invoice is final"}}

// agentsOutcomes is the launches by how they ended, largest first; an
// outcome counting nothing is left out by the renderer.
func agentsOutcomes(t runner.LedgerTotals) []summary.Group {
	gs := []summary.Group{
		{Label: "Finished", Count: t.Finished},
		{Label: "Running", Count: t.Running},
		{Label: "Failed", Count: t.Failed},
		{Label: "Stopped", Count: t.Stopped},
		{Label: "Lost", Count: t.Lost},
		{Label: "Handed to the host", Count: t.Handed},
	}
	slices.SortStableFunc(gs, func(a, b summary.Group) int { return cmp.Compare(b.Count, a.Count) })
	return gs
}

// agentsWarnings is one short warning per thing the read could not settle:
// an entry it could not read, one a newer abcd wrote, an await launched
// twice, and a process table it could not read; list, when set, is the
// command beneath that shows the entries.
func agentsWarnings(o agentsOutput, list string) []summary.Warning {
	var ws []summary.Warning
	if n := len(o.Unreadable); n > 0 {
		ws = append(ws, summary.Warning{Text: countOf(n, "entry") + " unreadable", Sub: list})
	}
	if n := len(o.Newer); n > 0 {
		ws = append(ws, summary.Warning{Text: countOf(n, "entry") + " from a newer abcd", Sub: list})
	}
	if n := len(o.Repeats); n > 0 {
		ws = append(ws, summary.Warning{Text: "Two launches for one await", Sub: list})
	}
	if o.LivenessUnread {
		ws = append(ws, summary.Warning{Text: "Process table unread"})
	}
	return ws
}

// agentsMode is the title's grey mode: whose launches the listing holds.
func agentsMode(s agentsScope, current bool) string {
	switch {
	case s.All:
		return "every launch"
	case s.Run != "":
		return "run " + termsafe.Sanitize(s.Run)
	case current && s.Name != "":
		return "session " + termsafe.Sanitize(s.Name)
	case current:
		return "this session"
	case s.Session != "":
		return "session " + termsafe.Sanitize(s.Session)
	}
	return ""
}

// agentsCommand is the call that lists the same scope again.
func agentsCommand(s agentsScope, current bool) string {
	switch {
	case s.All:
		return "abcd agents --all"
	case s.Run != "":
		return "abcd agents --run " + termsafe.Sanitize(s.Run)
	case s.Session != "" && !current:
		return "abcd agents --session " + termsafe.Sanitize(s.Session)
	}
	return "abcd agents"
}

// agentsRowsSummary is `abcd agents --list`: one block per launch, how it
// ended and its work, its id beneath, then its route and model, its tokens,
// cost and API time, and its reason; then each await launched twice, each
// entry a newer abcd wrote and each it could not read, and what the costs
// are. A launch's id is too long for a row's id column, so each launch is a
// few short lines instead.
func agentsRowsSummary(o agentsOutput, current bool) summary.Model {
	safe := termsafe.Sanitize
	m := summary.Model{Title: summary.Title{Name: "abcd agents", Mode: "list"}, Warnings: agentsWarnings(o, "")}
	if mode := agentsMode(o.Scope, current); mode != "" {
		m.Title.Mode = mode + " · list"
	}
	if len(o.Entries) == 0 {
		m.Facts = []summary.Fact{{Count: 0, Noun: "launches"}}
	}
	var body []summary.Line
	gap := func() {
		if len(body) > 0 {
			body = append(body, summary.Line{})
		}
	}
	for _, e := range o.Entries {
		gap()
		work := cmp.Or(e.Orchestrator.Name, e.Orchestrator.ID)
		for _, p := range []string{e.Role, e.Lane, e.Run} {
			if p != "" {
				work += " " + p
			}
		}
		body = append(body,
			summary.Line{Lead: safe(e.Outcome), Text: safe(work), Sub: safe(e.ID)},
			summary.Line{Text: safe(agentsRoute(e) + " · " + cmp.Or(e.Model, e.ModelAsked, "model not reported")), Indent: 2})
		if f := agentsFigures(e); f != "" {
			body = append(body, summary.Line{Text: safe(f), Indent: 2})
		}
		if e.Reason != "" {
			body = append(body, summary.Line{Text: safe(e.Reason), Indent: 2})
		}
		if e.RouteWhy != "" {
			body = append(body, summary.Line{Text: "route unknown: " + safe(e.RouteWhy), Indent: 2})
		}
	}
	for _, r := range o.Repeats {
		gap()
		body = append(body, summary.Line{Text: "Two launches for one await", Sub: safe("await " + r.Await + " · " + r.Run + " " + r.Lane)})
		for _, id := range r.Launches {
			body = append(body, summary.Line{Text: safe(id), Indent: 2})
		}
	}
	for _, id := range o.Newer {
		gap()
		body = append(body, summary.Line{Text: "From a newer abcd", Sub: safe(id)})
	}
	for _, u := range o.Unreadable {
		gap()
		body = append(body, summary.Line{Text: "Unreadable: " + safe(u.File), Sub: safe(u.Why)})
	}
	if len(o.Entries) > 0 {
		gap()
		body = append(body, agentsCostNote...)
	}
	m.Body = body
	return m
}

// agentsFigures is one launch's tokens, cost and API time, each left out
// when the harness reported none.
func agentsFigures(e runner.LedgerEntry) string {
	var parts []string
	if u := e.Usage; u != nil {
		parts = append(parts, strconv.Itoa(u.PromptTokens+u.CompletionTokens+u.CacheReadTokens+u.CacheWriteTokens)+" tokens")
	}
	if c := e.Cost; c != nil {
		text := strconv.FormatFloat(c.Amount, 'f', -1, 64) + " " + c.Unit
		if c.Unit == "usd" {
			text = agentsUSD(c.Amount)
		}
		parts = append(parts, text)
	}
	if e.APIMillis != nil {
		parts = append(parts, agentsDuration(*e.APIMillis)+" API")
	}
	return strings.Join(parts, " · ")
}
