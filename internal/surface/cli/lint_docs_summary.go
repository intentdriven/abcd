package cli

// lint_docs_summary.go draws `abcd lint docs` as a summary (Design labs, CLI
// output) for a person at a terminal, as bare `abcd lint` is drawn
// (lint_summary.go): the findings counted by severity, each broken into a tree
// by rule family, largest first, with the command that lists a family's
// locations under it, and that command for the largest family as the one to
// run. The rows the summary replaces, one `path:line: [SEVERITY rule] message`
// per finding and the count last, are what the docs gate prints in CI and in
// make's logs, where its output is not a terminal; so off a terminal, and on
// one with --list, the verb prints them byte for byte, as it always has.
// --json is unchanged either way.

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// docsFamily is the rule family a docs finding's rule id falls in: the part
// before its first slash ("present_tense" for "present_tense/no-longer"), or
// the whole id where it has none.
func docsFamily(ruleID string) string {
	family, _, _ := strings.Cut(ruleID, "/")
	return family
}

// docsPlainFamily is the shape of a family the summary names in a row and in
// a command. A rule id comes from .abcd/docs-lint.json, which the loader does
// not shape-check, so a family outside this shape is never pasted into a
// command a person might copy: its findings are counted under
// docsOtherFamily, whose command is --list.
var docsPlainFamily = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// docsOtherFamily is the key the findings of every family outside
// docsPlainFamily are counted under; no plain family can be empty.
const docsOtherFamily = ""

// docsSummaryFamily is the family a finding is counted under in the summary:
// its own when plain, docsOtherFamily otherwise.
func docsSummaryFamily(ruleID string) string {
	if fam := docsFamily(ruleID); docsPlainFamily.MatchString(fam) {
		return fam
	}
	return docsOtherFamily
}

// docsFamilyLabel is a family as a tree row names it: its words spaced and
// the first capitalised ("Present tense").
func docsFamilyLabel(family string) string {
	s := strings.NewReplacer("_", " ", "-", " ").Replace(family)
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// docsSeverity is one severity's headline: its label and mark.
type docsSeverity struct {
	key   string
	label string
	mark  summary.Mark
}

// docsSeverities are the headlines in the order they are drawn; a severity
// the configuration names outside them is counted under Other.
var docsSeverities = []docsSeverity{
	{key: "blocker", label: "Blockers", mark: summary.MarkDanger},
	{key: "warn", label: "Warnings", mark: summary.MarkWarning},
	{key: "info", label: "Notes"},
	{key: "", label: "Other"},
}

// docsSeverityOf is the headline key of a finding's severity.
func docsSeverityOf(sev string) string {
	for _, s := range docsSeverities {
		if s.key == sev {
			return sev
		}
	}
	return ""
}

// docsLintSummary is `abcd lint docs` at a terminal. ref names the
// configuration the lint read.
func docsLintSummary(res docsLintResult, ref string) summary.Model {
	m := summary.Model{Title: summary.Title{Name: "abcd lint docs"}}
	if res.Checks == 0 {
		m.Warnings = []summary.Warning{{Text: "Nothing checked", Sub: "No rules in " + ref}}
		return m
	}
	if res.NothingChecked {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Nothing checked", Sub: "No documents under the roots"})
	}
	if n := len(res.Pruned); n > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{
			Text: fmt.Sprintf("%s gitignored %s skipped", summary.Count(n), nounFor(n, "path", "paths")),
			Sub:  "abcd lint docs --" + lintListFlag,
		})
	}
	if len(res.Findings) == 0 {
		m.Facts = []summary.Fact{{Mark: summary.MarkPositive, Count: 0, Noun: "findings",
			Sub: summary.Count(res.Documents) + " " + nounFor(res.Documents, "document", "documents") + " read"}}
		return m
	}
	counts := map[string]map[string]int{}
	totals := map[string]int{}
	for _, f := range res.Findings {
		sev := docsSeverityOf(f.Severity)
		if counts[sev] == nil {
			counts[sev] = map[string]int{}
		}
		counts[sev][docsSummaryFamily(f.RuleID)]++
		totals[sev]++
	}
	for _, s := range docsSeverities {
		if totals[s.key] == 0 {
			continue
		}
		families := make([]string, 0, len(counts[s.key]))
		for fam := range counts[s.key] {
			families = append(families, fam)
		}
		sort.Strings(families)
		sort.SliceStable(families, func(i, j int) bool { return counts[s.key][families[i]] > counts[s.key][families[j]] })
		h := summary.Headline{Mark: s.mark, Label: s.label, Count: totals[s.key]}
		for _, fam := range families {
			label := "Other rules"
			if fam != docsOtherFamily {
				label = docsFamilyLabel(fam)
			}
			h.Groups = append(h.Groups, summary.Group{Label: label, Count: counts[s.key][fam], Sub: docsShowCommand(fam)})
		}
		if m.Run.Command == "" {
			m.Run.Command = docsShowCommand(families[0])
		}
		m.Headlines = append(m.Headlines, h)
	}
	return m
}

// docsShowCommand is the command that lists one family's locations, or, for
// docsOtherFamily or any family outside docsPlainFamily, the one that lists
// every finding.
func docsShowCommand(family string) string {
	if family == docsOtherFamily || !docsPlainFamily.MatchString(family) {
		return "abcd lint docs --" + lintListFlag
	}
	return "abcd lint docs --" + lintShowFlag + " " + family
}

// renderDocsLintShow lists the locations of one family's findings, one per
// line under the title block: the location is what is acted on, so it is
// never cut.
func renderDocsLintShow(w io.Writer, res docsLintResult, family string) {
	writeSummary(w, summary.Model{Title: summary.Title{Name: "abcd lint docs", Mode: docsFamilyLabel(family)}}, false)
	f := summaryFrame(w, false)
	n := 0
	for _, fd := range res.Findings {
		if docsFamily(fd.RuleID) != family {
			continue
		}
		n++
		loc := termsafe.SanitizeLine(fd.File)
		if fd.Line > 0 {
			loc = fmt.Sprintf("%s:%d", loc, fd.Line)
		}
		fmt.Fprintf(w, "  %s\n", summary.AtMargin(loc, f))
	}
	if n == 0 {
		fmt.Fprintln(w, "  none")
	}
}

// renderDocsLintRows is the docs gate's own text, unchanged: one row per
// finding, then the count, or the line saying nothing was checked.
func renderDocsLintRows(w io.Writer, res docsLintResult, ref string) {
	wf := summaryFrame(w, false)
	for _, f := range res.Findings {
		// Every non-numeric field embeds untrusted repo content: File and
		// Message carry paths and link targets, and Severity/RuleID come
		// verbatim from the committed config (LoadConfig validates rule
		// severities, but a banned token's id is free text), so all four
		// are sanitised.
		fmt.Fprintf(w, "%s:%d: [%s %s] %s\n",
			wholeField(wf, f.File), f.Line, wholeField(wf, strings.ToUpper(f.Severity)), wholeField(wf, f.RuleID), wholeField(wf, f.Message))
	}
	// A config that armed nothing ran nothing: "0 finding(s)" would
	// manufacture a false green (loud-staging, iss-2609150805167646).
	if res.Checks == 0 {
		fmt.Fprintf(w, "abcd lint docs — no rules configured in %s: nothing was checked\n", wholeField(wf, ref))
		return
	}
	if len(res.Pruned) > 0 {
		fmt.Fprintf(w, "abcd lint docs — skipped %d gitignored path(s) under the roots: %s\n",
			len(res.Pruned), wholeField(wf, strings.Join(res.Pruned, ", ")))
	}
	fmt.Fprintf(w, "abcd lint docs — %d finding(s), %d blocker(s)\n", len(res.Findings), res.Blockers)
}
