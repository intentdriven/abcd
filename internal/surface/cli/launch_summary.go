package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The detail flags of `abcd launch --dry-run`: --list prints the bundle
// report and the cut as they always were, --show <part> one part of them.
const (
	launchListFlag = "list"
	launchShowFlag = "show"
)

// launchShowParts is every value --show takes, in the order the help names
// them: the scan's hits, the other refusals, the stale markers, the warnings
// and the release cut.
var launchShowParts = []string{"scan", "refusals", "markers", "warnings", "blockers", "cut"}

// launchShowCmd is the command that shows one part of the dry run.
func launchShowCmd(part string) string {
	return "abcd launch --dry-run --" + launchShowFlag + " " + part
}

// launchGateWords is a gate row's name as a person reads it.
func launchGateWords(name string) string {
	switch name {
	case "secret+pii-scan":
		return "secret scan"
	case "semantic-receipts":
		return "receipts"
	case "macos-suite":
		return "macOS suite"
	}
	return strings.ReplaceAll(name, "-", " ")
}

// launchScanHits is the scan's hard-fail findings, the ones a cut refuses on.
func launchScanHits(scan scanner.ScanResult) []scanner.Finding {
	var out []scanner.Finding
	for _, f := range scan.Findings {
		if f.Severity == scanner.SeverityHardFail {
			out = append(out, f)
		}
	}
	return out
}

// launchScanRefused reports whether the scan row refuses: a hit, or a scan
// that could not cover the payload.
func launchScanRefused(scan scanner.ScanResult) bool {
	return len(launchScanHits(scan)) > 0 || scan.Unavailable || len(scan.Unscanned) > 0
}

// launchRefusedGate reports whether a refusal names gate name. A refusal opens with
// its gate's name and a colon, after "strict " where a warning was raised to one, and
// some spell the name in words: "installability smoke (deep): why".
func launchRefusedGate(refusals []string, name string) bool {
	hyphened := strings.NewReplacer(" ", "-", "(", "", ")", "")
	for _, r := range refusals {
		opens, _, found := strings.Cut(r, ":")
		if found && strings.TrimPrefix(hyphened.Replace(opens), "strict-") == name {
			return true
		}
	}
	return false
}

// launchUnchecked is what the preview says of its refusals where the cut does not
// run the checks that made them, "" where it runs them all. The rate table's is one
// every cut runs (refuseStaleRates).
func launchUnchecked(rep launch.DryRunReport) string {
	rates := 0
	for _, r := range rep.WouldRefuseOn {
		if strings.HasPrefix(r, "rate-table:") {
			rates++
		}
	}
	switch {
	case rep.GatesRunInCut || rates == len(rep.WouldRefuseOn):
		return ""
	case rates > 0:
		return "the cut checks only the rate table; settle the rest before you cut"
	}
	return "the cut does not check these; settle them before you cut"
}

// launchWarningOf reports whether a warning line is gate name's.
func launchWarningOf(w, name string) bool { return strings.HasPrefix(w, name+":") }

// launchSummary is the dry run's text: short warnings for what was not run or
// not known, then one fact per thing a person acts on, the refusals first, and
// the command for the most pressing as the one to run.
func launchSummary(p launchPreview) summary.Model {
	rep := p.DryRunReport
	m := summary.Model{Title: summary.Title{Name: "abcd launch", Mode: "dry run"}}

	var notRun []string
	macOS, docs := false, false
	for _, g := range rep.Gates {
		switch {
		case g.Status != "ran":
			notRun = append(notRun, launchGateWords(g.Name))
		case g.Name == "macos-suite" && len(g.Findings) > 0 && g.Tier != "hard-fail":
			macOS = true
		case g.Name == "documentation-auditor" && len(g.Findings) > 0:
			docs = true
		}
	}
	if len(notRun) > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Not run: " + strings.Join(notRun, ", ")})
	}
	if macOS {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "macOS suite not confirmed", Sub: "abcd status"})
	}
	if docs {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Docs wording warnings", Sub: "abcd lint docs"})
	}
	other := 0
	for _, w := range rep.Warnings {
		if !launchWarningOf(w, "macos-suite") && !launchWarningOf(w, "documentation-auditor") {
			other++
		}
	}
	if other > 0 {
		m.Warnings = append(m.Warnings, summary.Warning{Text: launchCounted(other, "other warning", "other warnings"), Sub: launchShowCmd("warnings")})
	}
	if rep.ReportPath == "" {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Pre-flight report not written"})
	}
	if p.Blockers == nil && p.BlockersError != "" {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Cut blockers not read", Sub: launchShowCmd("blockers")})
	}
	if p.Cut == nil {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Release cut not read", Sub: launchShowCmd("cut")})
	} else if p.Cut.Guard.Status == changelog.SurfaceGuardNotArmed {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "Command changes not checked", Sub: launchShowCmd("cut")})
	}

	if note := launchUnchecked(rep); note != "" {
		m.Warnings = append(m.Warnings, summary.Warning{Text: "T" + note[1:], Sub: launchShowCmd("refusals")})
	}

	hits := len(launchScanHits(rep.Scan))
	refusals := len(rep.WouldRefuseOn)
	if hits > 0 {
		refusals-- // the scan's hits are one refusal line, counted as hits
		m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkDanger, Count: hits, Noun: "secret or PII hits", Sub: launchShowCmd("scan")})
	}
	if refusals > 0 {
		noun := launchNoun(refusals, "refusal", "refusals")
		if hits > 0 {
			noun = launchNoun(refusals, "other refusal", "other refusals")
		}
		m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkDanger, Count: refusals, Noun: noun, Sub: launchShowCmd("refusals")})
	}
	blockers := 0
	if b := p.Blockers; b != nil {
		blockers = len(b.Unfixed) + len(b.Deleted) + len(b.Uncommitted)
		if blockers > 0 {
			m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkDanger, Count: blockers, Noun: launchNoun(blockers, "cut blocker", "cut blockers"), Sub: launchShowCmd("blockers")})
		} else {
			m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkPositive, Count: 0, Noun: "cut blockers", Sub: "since " + b.since()})
		}
	}
	passed := 0
	for _, g := range rep.Gates {
		if g.Status != "ran" || len(g.Findings) > 0 || launchRefusedGate(rep.WouldRefuseOn, g.Name) ||
			g.Name == "secret+pii-scan" && launchScanRefused(rep.Scan) {
			continue
		}
		passed++
	}
	m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkPositive, Count: passed, Noun: launchNoun(passed, "check passed", "checks passed")})

	markers := 0
	cutRefused := false
	if c := p.Cut; c != nil {
		markers = len(c.References.StaleMarkers)
		if markers > 0 {
			m.Facts = append(m.Facts, summary.Fact{Count: markers, Noun: launchNoun(markers, "stale marker", "stale markers"), Sub: launchShowCmd("markers")})
		}
		if c.Ready {
			sub := c.NextTag
			if c.Impact != "" {
				sub += " · " + string(c.Impact)
			}
			m.Facts = append(m.Facts, summary.Fact{Count: len(c.Added), Noun: launchNoun(len(c.Added), "record in the next cut", "records in the next cut"), Sub: sub})
		} else {
			cutRefused = true
			n := max(len(c.Refusals), 1)
			m.Facts = append(m.Facts, summary.Fact{Mark: summary.MarkDanger, Count: n, Noun: launchNoun(n, "cut refusal", "cut refusals"), Sub: launchShowCmd("cut")})
		}
	}

	switch {
	case hits > 0:
		m.Run.Command = launchShowCmd("scan")
	case refusals > 0:
		m.Run.Command = launchShowCmd("refusals")
	case cutRefused:
		m.Run.Command = launchShowCmd("cut")
	case blockers > 0:
		m.Run.Command = launchShowCmd("blockers")
	case markers > 0:
		m.Run.Command = launchShowCmd("markers")
	case p.Cut != nil:
		m.Run.Command = "abcd launch ship"
	}
	return m
}

// launchNoun is one or many, by n.
func launchNoun(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// launchCounted is n and its noun, one or many ("2 other warnings").
func launchCounted(n int, one, many string) string {
	return summary.Count(n) + " " + launchNoun(n, one, many)
}

// renderLaunchShow lists one part of the dry run under the title block, one
// row per item: a location is never cut, since it is what is acted on.
func renderLaunchShow(w io.Writer, p launchPreview, part string) {
	modes := map[string]string{"scan": "secret or PII hits", "refusals": "refusals", "markers": "stale markers", "warnings": "warnings", "blockers": "cut blockers", "cut": "release cut"}
	writeSummary(w, summary.Model{Title: summary.Title{Name: "abcd launch", Mode: modes[part]}}, false)
	var rows []string
	switch part {
	case "scan":
		for _, f := range launchScanHits(p.Scan) {
			rows = append(rows, fmt.Sprintf("%s:%d %s", termsafe.SanitizeLine(f.File), f.Line, termsafe.SanitizeLine(f.Kind)))
		}
	case "refusals":
		hit := ""
		if len(launchScanHits(p.Scan)) > 0 {
			hit = "secret/PII hard-fail findings:"
		}
		for _, r := range p.WouldRefuseOn {
			if hit != "" && strings.HasPrefix(r, hit) {
				continue
			}
			rows = append(rows, termsafe.SanitizeLine(r))
		}
		if note := launchUnchecked(p.DryRunReport); note != "" {
			rows = append(rows, note)
		}
	case "markers":
		if p.Cut != nil {
			for _, mk := range p.Cut.References.StaleMarkers {
				rows = append(rows, fmt.Sprintf("%s:%d", termsafe.SanitizeLine(mk.File), mk.Line))
			}
		}
	case "warnings":
		for _, wn := range p.Warnings {
			rows = append(rows, termsafe.SanitizeLine(wn))
		}
	case "blockers":
		rows = blockerRows(p.Blockers, p.BlockersError)
	case "cut":
		if p.Cut == nil {
			rows = append(rows, "not read: "+termsafe.SanitizeLine(p.CutError))
			break
		}
		renderCut(w, "abcd launch --dry-run", *p.Cut)
		return
	}
	if len(rows) == 0 {
		rows = []string{"none"}
	}
	f := summaryFrame(w, false)
	for _, r := range rows {
		fmt.Fprintln(w, "  "+summary.AtMargin(r, f))
	}
}

// renderLaunchList is the dry run's whole detail, --list: the bundle report,
// every gate that did not run, the refusals and warnings, then the cut.
func renderLaunchList(w io.Writer, preview launchPreview) {
	f := summaryFrame(w, false)
	rep := preview.DryRunReport
	fmt.Fprintf(w, "abcd launch (dry-run) — version %s\n", wholeField(f, rep.Version))
	fmt.Fprintf(w, "  artefact kind:  %s\n", wholeField(f, string(rep.Kind)))
	fmt.Fprintf(w, "  scanned tree:   %s\n", wholeField(f, rep.ScannedTree))
	fmt.Fprintf(w, "  files bundled:  %d\n", len(rep.Bundle.Included))
	fmt.Fprintf(w, "  scan hardfails: %d\n", rep.Scan.HardFails)
	for _, g := range rep.Gates {
		if g.Name == "citation-baseline" && g.Status == "ran" {
			fmt.Fprintf(w, "  citations:      %s\n", wholeField(f, g.Detail))
		}
		// A passing macOS suite names its run, commit and ages here;
		// a failure or a doubt is among the refusals or warnings below.
		if g.Name == "macos-suite" && g.Status == "ran" && len(g.Findings) == 0 {
			fmt.Fprintf(w, "  macOS suite:    %s\n", wholeField(f, g.Detail))
		}
	}
	// Every row that did not run — host-run, not_armed,
	// not_implemented — is staged here with its status and why: a
	// row only --json shows is invisible to everyone who does not
	// know to ask (iss-2608231226342272, iss-2609251827290265). The
	// semantic-receipt row is among them, and is the one a release
	// fails on most expensively.
	for _, g := range rep.Gates {
		if g.Status != "ran" {
			fmt.Fprintf(w, "  not run:        %s (%s) — %s\n",
				wholeField(f, g.Name), wholeField(f, g.Status), wholeField(f, g.Detail))
		}
	}
	renderDeepSmoke(w, rep.DeepSmoke)
	renderParity(w, rep.Parity)
	// The cut below lists the same targeted intents and says which
	// it moves, so they are listed here only when it was not read.
	if preview.Cut == nil {
		for _, tg := range rep.Targets {
			fmt.Fprintf(w, "  targeted:       %s\n", wholeField(f, targetLine(tg)))
		}
	}
	fmt.Fprintf(w, "  would publish:  %v\n", rep.WouldPublish)
	for _, reason := range rep.WouldRefuseOn {
		// Each reason embeds a raw repo filename (a control-char-rejected
		// path carries the offending bytes), so it is untrusted terminal
		// output and passes through the canonical sanitiser, matching the
		// citation line above.
		fmt.Fprintf(w, "  would refuse on: %s\n", wholeField(f, reason))
	}
	if note := launchUnchecked(rep); note != "" {
		fmt.Fprintf(w, "  note:           %s\n", wholeField(f, note))
	}
	// Warn-tier concerns refuse nothing, so they are printed apart
	// from the refusals — but printed: a warning only --json shows is
	// one nobody reads.
	for _, warning := range rep.Warnings {
		fmt.Fprintf(w, "  warning:        %s\n", wholeField(f, warning))
	}
	if rep.ReportPath != "" {
		fmt.Fprintf(w, "  report:         %s\n", wholeField(f, rep.ReportPath))
	} else {
		fmt.Fprintf(w, "  report:         not written — %s\n", wholeField(f, rep.ReportError))
	}
	fmt.Fprintf(w, "  cut blockers:   %s\n", wholeField(f, blockerLine(preview.Blockers, preview.BlockersError)))
	if preview.Cut == nil {
		fmt.Fprintf(w, "  cut:            not read — %s\n", wholeField(f, preview.CutError))
		return
	}
	fmt.Fprintln(w)
	renderCut(w, "abcd launch --dry-run", *preview.Cut)
}
