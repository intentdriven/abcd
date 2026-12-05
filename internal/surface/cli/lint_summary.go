package cli

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/core/repolint"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The detail flags of `abcd lint`: --list prints every finding as it always
// was, --show <group> the findings of one group.
const (
	lintListFlag = "list"
	lintShowFlag = "show"
)

// lintGroup is one row of the lint summary: the findings one kind of fix
// clears, named by what they are, with the command that shows or clears them.
type lintGroup struct {
	key, label, cmd string
}

// lintGroups is every group a finding can fall in, in the order a tie is
// drawn. The privacy rule's findings are split by what the line carries, since
// each class is cleared its own way; every other rule is one group, cleared by
// the target that checks it alone or by the install that lays what it reads.
var lintGroups = []lintGroup{
	{key: "local-paths", label: "Local paths"},
	{key: "addresses", label: "Network addresses"},
	{key: "hostnames", label: "Host names"},
	{key: "secrets", label: "Secrets"},
	{key: "tool-traces", label: "Session links, footers"},
	{key: "not-scanned", label: "Not scanned"},
	{key: "docs", label: "Docs wording", cmd: "abcd lint docs"},
	{key: "positioning", label: "Positioning", cmd: "abcd lint identity"},
	{key: "site", label: "Site", cmd: "abcd lint site"},
	{key: "layout", label: "Folder layout"},
	{key: "router", label: "Conventions file", cmd: "abcd ahoy install"},
	{key: "decisions", label: "Decision records", cmd: "abcd ahoy install"},
	{key: "other", label: "Other findings"},
}

// lintGroupKeys is every value --show takes.
func lintGroupKeys() []string {
	keys := make([]string, 0, len(lintGroups))
	for _, g := range lintGroups {
		keys = append(keys, g.key)
	}
	return keys
}

// lintGroupOf is the group a finding falls in.
func lintGroupOf(f repolint.Finding) string {
	msg := f.Message
	switch f.RuleID {
	case "privacy-hygiene":
		switch {
		case strings.Contains(msg, "absolute local path"):
			return "local-paths"
		case strings.Contains(msg, "IPv4 address"), strings.Contains(msg, "IPv6 address"), strings.Contains(msg, "MAC address"):
			return "addresses"
		case strings.Contains(msg, "hostname"):
			return "hostnames"
		case strings.Contains(msg, "session URL"), strings.Contains(msg, "attribution footer"):
			return "tool-traces"
		case strings.HasPrefix(msg, "not scanned"), strings.Contains(msg, "did not run"), strings.Contains(msg, "failed, so"),
			strings.Contains(msg, "scanner config is unusable"):
			return "not-scanned"
		}
		return "secrets"
	case "docs-currency":
		return "docs"
	case "identity-positioning":
		return "positioning"
	case "site-gates":
		return "site"
	case "three-tier-layout":
		return "layout"
	case "conventions-router":
		return "router"
	case "decision-durability":
		return "decisions"
	}
	return "other"
}

// lintGroupFor is the group keyed key.
func lintGroupFor(key string) lintGroup {
	for _, g := range lintGroups {
		if g.key == key {
			if g.cmd == "" {
				g.cmd = "abcd lint --" + lintShowFlag + " " + g.key
			}
			return g
		}
	}
	return lintGroup{key: key, label: key}
}

// lintTree is one severity's findings as summary groups, largest first, a tie
// in lintGroups' order.
func lintTree(fs []repolint.Finding, sev repolint.Severity) []summary.Group {
	counts := map[string]int{}
	for _, f := range fs {
		if f.Severity == sev {
			counts[lintGroupOf(f)]++
		}
	}
	keys := slices.Clone(lintGroupKeys())
	keys = slices.DeleteFunc(keys, func(k string) bool { return counts[k] == 0 })
	sort.SliceStable(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })
	var out []summary.Group
	for _, k := range keys {
		g := lintGroupFor(k)
		out = append(out, summary.Group{Label: g.label, Count: counts[k], Sub: g.cmd})
	}
	return out
}

// lintSummary is the bare lint's text: errors and warnings, each broken into
// the groups that clear them, largest first, and the command for the largest
// error group (else warning group) as the one to run. A clean run is one fact.
func lintSummary(res repolint.Result) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd lint"}}
	if len(res.Findings) == 0 {
		m.Facts = []summary.Fact{{Mark: summary.MarkPositive, Count: 0, Noun: "findings", Sub: "Conforms to the conventions"}}
		return m
	}
	errs, warns := lintTree(res.Findings, repolint.SeverityError), lintTree(res.Findings, repolint.SeverityWarn)
	if res.Blockers > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkDanger, Label: "Errors", Count: res.Blockers, Groups: errs})
	}
	if res.Warnings > 0 {
		m.Headlines = append(m.Headlines, summary.Headline{Mark: summary.MarkWarning, Label: "Warnings", Count: res.Warnings, Groups: warns})
	}
	switch {
	case len(errs) > 0:
		m.Run.Command = errs[0].Sub
	case len(warns) > 0:
		m.Run.Command = warns[0].Sub
	}
	return m
}

// renderLintShow lists the findings of one group, one location per line under
// the title block: the location is what is acted on, so it is never cut.
func renderLintShow(w io.Writer, res repolint.Result, key string) {
	g := lintGroupFor(key)
	writeSummary(w, summary.Model{Title: summary.Title{Name: "abcd lint", Mode: strings.ToLower(g.label)}}, false)
	f := summaryFrame(w, false)
	n := 0
	for _, fd := range res.Findings {
		if lintGroupOf(fd) != key {
			continue
		}
		n++
		loc := termsafe.SanitizeLine(fd.File)
		if fd.Line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, fd.Line)
		}
		if loc == "" {
			loc = termsafe.SanitizeLine(fd.Message)
		}
		fmt.Fprintf(w, "  %s\n", summary.AtMargin(loc, f))
	}
	if n == 0 {
		fmt.Fprintln(w, "  none")
	}
}
