package cli

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labLaunchPreview is a preview holding the launch lab's real shape (Design
// labs, CLI output, launch-dry-run): 513 scan hits, the merge hold and the
// receipts not run, the macOS suite unknown, two docs warnings, 31 stale
// markers and a fix cut of two records.
func labLaunchPreview() launchPreview {
	rep := launch.DryRunReport{GatesRunInCut: true}
	for i := range 513 {
		rep.Scan.Findings = append(rep.Scan.Findings, scanner.Finding{File: "commands/abcd.md", Line: i + 1, Kind: "local_username", Severity: scanner.SeverityHardFail})
	}
	rep.Scan.HardFails = 513
	rep.WouldRefuseOn = []string{"secret/PII hard-fail findings: 513"}
	rep.Gates = []launch.GateSummary{
		{Name: "secret+pii-scan", Status: "ran"},
		{Name: "installability-smoke", Status: "ran"},
		{Name: "marker-block", Status: "ran", Tier: "hard-fail"},
		{Name: "change-narration", Status: "ran", Tier: "hard-fail"},
		{Name: "dirty-tree", Status: "ran", Tier: "hard-fail"},
		{Name: "merge-hold", Status: "not_armed"},
		{Name: "macos-suite", Status: "ran", Tier: "warn", Findings: []launch.GateFinding{{Detail: "no macOS verdict can be read"}}},
		{Name: "documentation-auditor", Status: "ran", Tier: "warn", Findings: []launch.GateFinding{{Detail: "a"}, {Detail: "b"}}},
		{Name: "citation-baseline", Status: "ran"},
		{Name: "semantic-receipts", Status: "host-run"},
	}
	rep.Warnings = []string{"macos-suite: no macOS verdict can be read", "documentation-auditor: a", "documentation-auditor: b"}
	rep.ReportPath = ".abcd/.work.local/logs/launch/x"
	cut := release.Cut{Ready: true, BaseTag: "v0.18.1", NextTag: "v0.18.2", Impact: "fix", Added: []release.Entry{{}, {}}}
	for i := range 31 {
		cut.References.StaleMarkers = append(cut.References.StaleMarkers, lint.StaleMarker{File: "a.md", Line: i + 1, IDs: []string{"itd-1"}})
	}
	return launchPreview{DryRunReport: rep, Cut: &cut}
}

// launchLabLines is the lab's preview drawn at 52 columns: the approved mock
// with the real gate count, the cut as a count of its records.
var launchLabLines = []string{
	"",
	"  abcd launch dry run",
	"",
	"  ! Not run: merge hold, receipts",
	"  ! macOS suite not confirmed",
	"    abcd status",
	"  ! Docs wording warnings",
	"    abcd lint docs",
	"",
	"  ✗ 513  secret or PII hits",
	"         abcd launch --dry-run --show scan",
	"  ✓   5  checks passed",
	"     31  stale markers",
	"         abcd launch --dry-run --show markers",
	"      2  records in the next cut",
	"         v0.18.2 · fix",
	"",
	"  Run abcd launch --dry-run --show scan",
}

// TestLaunchSummaryIsTheMock: the lab's preview is its warnings and facts,
// the hits first in red, the scan's detail as the command to run; at 40
// columns a command is drawn whole, never cut or wrapped; painted, the text is
// the plain one.
func TestLaunchSummaryIsTheMock(t *testing.T) {
	m := launchSummary(labLaunchPreview())
	got := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	if strings.Join(got, "\n") != strings.Join(launchLabLines, "\n") {
		t.Errorf("the launch summary:\n--- got\n%s\n--- want\n%s", strings.Join(got, "\n"), strings.Join(launchLabLines, "\n"))
	}
	narrow := summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono})
	want40 := []string{
		"",
		"  abcd launch dry run",
		"",
		"  ! Not run: merge hold, receipts",
		"  ! macOS suite not confirmed",
		"    abcd status",
		"  ! Docs wording warnings",
		"    abcd lint docs",
		"",
		"  ✗ 513  secret or PII hits",
		"         abcd launch --dry-run --show scan",
		"  ✓   5  checks passed",
		"     31  stale markers",
		"         abcd launch --dry-run --show markers",
		"      2  records in the next cut",
		"         v0.18.2 · fix",
		"",
		"  Run abcd launch --dry-run --show scan",
	}
	if strings.Join(narrow, "\n") != strings.Join(want40, "\n") {
		t.Errorf("the launch summary at 40:\n--- got\n%s\n--- want\n%s", strings.Join(narrow, "\n"), strings.Join(want40, "\n"))
	}
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[9] != "  \x1b[31m✗\x1b[0m \x1b[1m513\x1b[0m  secret or PII hits" || colour[3] != "  \x1b[1;33m!\x1b[0m \x1b[33mNot run: merge hold, receipts\x1b[0m" {
		t.Errorf("the hits are not red or the warning not yellow:\n%q\n%q", colour[9], colour[3])
	}
	for i, l := range colour {
		if sgrEscape.ReplaceAllString(l, "") != launchLabLines[i] {
			t.Errorf("colour line %d without its escapes is %q, want %q", i, l, launchLabLines[i])
		}
	}
}

// TestLaunchSummaryWithoutHits: with no hits, a refusal of another gate is the
// danger line and the command to run, its gate not counted as passed; a
// refused cut is a danger line of its own; with nothing refused and no
// marker the ship is the command to run.
func TestLaunchSummaryWithoutHits(t *testing.T) {
	p := labLaunchPreview()
	p.Scan = scanner.ScanResult{}
	p.WouldRefuseOn = []string{"dirty-tree: 8 uncommitted change(s) in the working tree"}
	p.Cut.Ready = false
	p.Cut.Refusals = []release.Refusal{{Kind: "surface-guard", Reason: "x"}}
	m := launchSummary(p)
	var facts []string
	for _, f := range m.Facts {
		facts = append(facts, summary.Count(f.Count)+" "+f.Noun+"|"+f.Sub)
	}
	want := []string{
		"1 refusal|abcd launch --dry-run --show refusals",
		"5 checks passed|",
		"31 stale markers|abcd launch --dry-run --show markers",
		"1 cut refusal|abcd launch --dry-run --show cut",
	}
	if strings.Join(facts, "\n") != strings.Join(want, "\n") || m.Run.Command != "abcd launch --dry-run --show refusals" {
		t.Errorf("the facts:\n%s\nrun %q", strings.Join(facts, "\n"), m.Run.Command)
	}
	p = labLaunchPreview()
	p.Scan, p.WouldRefuseOn, p.Cut.References = scanner.ScanResult{}, nil, lint.ReferenceAudit{}
	if m := launchSummary(p); m.Run.Command != "abcd launch ship" || m.Facts[0].Noun != "checks passed" || m.Facts[0].Count != 6 {
		t.Errorf("a preview with nothing refused: %+v", m)
	}
}

// TestLaunchShowParts: --show lists one part's rows under the title block,
// the scan's hits by location and kind, the markers by location, and the cut
// as its detail.
func TestLaunchShowParts(t *testing.T) {
	t.Setenv("COLUMNS", "")
	p := labLaunchPreview()
	var buf bytes.Buffer
	renderLaunchShow(&buf, p, "scan")
	if out := buf.String(); !strings.HasPrefix(out, "\n  abcd launch secret or PII hits\n\n  commands/abcd.md:1 local_username\n") || strings.Count(out, "local_username") != 513 {
		t.Errorf("--show scan:\n%.300s", out)
	}
	buf.Reset()
	renderLaunchShow(&buf, p, "markers")
	if out := buf.String(); !strings.Contains(out, "\n  a.md:31\n") {
		t.Errorf("--show markers:\n%.300s", out)
	}
	buf.Reset()
	renderLaunchShow(&buf, p, "refusals")
	if out := buf.String(); !strings.HasSuffix(out, "\n  none\n") {
		t.Errorf("--show refusals counts the hits again:\n%s", out)
	}
	buf.Reset()
	renderLaunchShow(&buf, p, "cut")
	if out := buf.String(); !strings.Contains(out, "abcd launch --dry-run — v0.18.1 -> v0.18.2 (fix)") {
		t.Errorf("--show cut:\n%.300s", out)
	}
}

// TestLaunchDetailFlagsRefuse: --list with --show, a --show naming no part and
// --show with --json refuse with exit 2, never repeating the value given.
func TestLaunchDetailFlagsRefuse(t *testing.T) {
	for _, args := range [][]string{
		{"launch", "--dry-run", "--list", "--show", "scan"},
		{"launch", "--dry-run", "--show", "bogus-part"},
		{"launch", "--dry-run", "--show", "scan", "--json"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 {
			t.Errorf("%v exited %d, want 2:\n%s", args, code, msg)
		}
		if strings.Contains(msg, "bogus-part") {
			t.Errorf("%v repeats the value given:\n%s", args, msg)
		}
	}
}

// TestLaunchDryRunDrawsTheSummary is the front door: the bare dry run is the
// summary (title block, the cut as a count of its records, no bundle report
// line, no record id), --show cut is the cut's detail, and --json is the same
// payload with or without --list.
func TestLaunchDryRunDrawsTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	r := previewFixture(t)
	r.Write(".abcd/development/intents/shipped/itd-73-derived-versioning.md",
		"---\nid: itd-73\nimpact: additive\n---\n\n# A Version Is A Fact\n\nthe version is derived.\n")
	r.Commit("ship an intent")

	out, err := shipIn(t, r, "launch", "--dry-run")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0\n%s\n%v", code, out, err)
	}
	text := string(out)
	if !strings.HasPrefix(text, "\n  abcd launch dry run\n\n") {
		t.Errorf("the summary does not open with its title block:\n%s", text)
	}
	for _, want := range []string{"checks passed\n", "  record in the next cut\n", "v0.4.1 · additive\n", "\n  Run "} {
		if !strings.Contains(text, want) {
			t.Errorf("the summary does not carry %q:\n%s", want, text)
		}
	}
	for _, absent := range []string{"itd-73", "artefact kind:", "would publish:", "\x1b"} {
		if strings.Contains(text, absent) {
			t.Errorf("the summary carries %q:\n%s", absent, text)
		}
	}
	shown, err := shipIn(t, r, "launch", "--dry-run", "--show", "cut")
	if exitCodeOf(err) != 0 || !strings.Contains(string(shown), cutHeader+"v0.4.0 -> v0.4.1 (additive)") {
		t.Errorf("--show cut:\n%s", shown)
	}
	plain, _ := shipIn(t, r, "launch", "--dry-run", "--json")
	listed, _ := shipIn(t, r, "launch", "--dry-run", "--list", "--json")
	if len(plain) == 0 || !bytes.Equal(dropReportPath(plain), dropReportPath(listed)) {
		t.Errorf("--list changes the payload:\n%s\n---\n%s", plain, listed)
	}
}

// launchReportPathRE matches the payload's report directory, named for the
// second it was written.
var launchReportPathRE = regexp.MustCompile(`"report_path": "[^"]*"`)

// dropReportPath is a dry run's payload without its report directory, so two
// runs compare equal.
func dropReportPath(b []byte) []byte { return launchReportPathRE.ReplaceAll(b, nil) }

// The cut reads the rate table whatever else it checks, so the preview never says it
// does not check a refusal the table makes (itd-2612232132490271).
func TestThePreviewSaysTheCutChecksTheRateTable(t *testing.T) {
	const stale, dirty = "rate-table: gemini-9-fixed is old", "dirty-tree: scratch.txt"
	const none, only = "the cut does not check these", "the cut checks only the rate table"
	passed := func(rep launch.DryRunReport) (n int) {
		for _, f := range launchSummary(launchPreview{DryRunReport: rep}).Facts {
			if strings.HasPrefix(f.Noun, "check") {
				n = f.Count
			}
		}
		return n
	}
	for gate, refusal := range map[string]string{
		"rate-table":                stale,
		"citation-baseline":         "citation baseline: absent",
		"installability-smoke":      "installability smoke: a page did not load",
		"installability-smoke-deep": "installability smoke (deep): a page did not load",
		"change-narration":          "strict change-narration: a line",
	} {
		gates := []launch.GateSummary{{Name: gate, Status: "ran"}}
		if fresh, refused := passed(launch.DryRunReport{Gates: gates}), passed(launch.DryRunReport{Gates: gates, WouldRefuseOn: []string{refusal}}); fresh != 1 || refused != 0 {
			t.Errorf("%s counts as %d and %d checks passed, want 1 and none where it refuses", gate, fresh, refused)
		}
	}
	for _, tc := range []struct {
		name    string
		refuses []string
		inCut   bool
		want    string
	}{
		{"stale prices alone", []string{stale}, false, ""},
		{"stale prices and a dirty tree", []string{dirty, stale}, false, only},
		{"a dirty tree alone", []string{dirty}, false, none},
		{"a cut that checks everything", []string{dirty, stale}, true, ""},
		{"nothing refused", nil, false, ""},
	} {
		rep := launch.DryRunReport{GatesRunInCut: tc.inCut, WouldRefuseOn: tc.refuses}
		var list, show bytes.Buffer
		renderLaunchList(&list, launchPreview{DryRunReport: rep})
		renderLaunchShow(&show, launchPreview{DryRunReport: rep}, "refusals")
		screens := map[string]string{
			"--list":          list.String(),
			"the summary":     fmt.Sprint(launchSummary(launchPreview{DryRunReport: rep}).Warnings),
			"--show refusals": show.String(),
		}
		for screen, text := range screens {
			for _, line := range []string{none, only} {
				if got := strings.Contains(strings.ToLower(text), line); got != (line == tc.want) {
					t.Errorf("%s, %s: says %q is %v\n%s", tc.name, screen, line, got, text)
				}
			}
		}
	}
}
