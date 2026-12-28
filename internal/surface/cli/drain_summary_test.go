package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labPreview is a preview holding the drain lab's real counts (Design labs,
// Drain dry-run): 971 eligible and 649 not, by the rule that decided each.
func labPreview() loop.DrainPreview {
	var pv loop.DrainPreview
	add := func(n int, o capture.DrainOutcome, r capture.DrainRule) {
		for range n {
			pv.Dispositions = append(pv.Dispositions, capture.DrainVerdict{Outcome: o, Rule: r})
		}
	}
	add(971, capture.DrainEligible, capture.RuleFields)
	add(332, capture.DrainHandBack, capture.RuleCategory)
	add(159, capture.DrainHandBack, capture.RulePromoted)
	add(48, capture.DrainHandBack, capture.RuleSeverity)
	add(25, capture.DrainHandBack, capture.RuleSecurity)
	add(55, capture.DrainHandBack, capture.RuleWaitsOnRuling)
	add(24, capture.DrainHandBack, capture.RuleDecisionNeeded)
	add(5, capture.DrainSkipped, capture.RuleBlocked)
	add(1, capture.DrainIneligible, capture.RuleRemedy)
	return pv
}

// TestDrainSummaryIsTheChosenLayout: under facilitator.mode auto the dry run's
// summary of the lab's counts is the approved layout, under its title block:
// one row per command, planned and serious sharing `abcd build`, largest
// first, and the drive as the command to run.
func TestDrainSummaryIsTheChosenLayout(t *testing.T) {
	got := summary.Render(drainSummary(labPreview(), true), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{
		"",
		"  abcd drain dry run",
		"",
		"  ✓ Can fix     971",
		"    60% of open issues",
		"  ✗ Cannot fix  649",
		"    40% of open issues",
		"     ├─ Notes and ideas        332",
		"     │  abcd capture promote <id>",
		"     ├─ Planned · serious      232",
		"     │  abcd build <id>",
		"     ├─ Waiting on a ruling     55",
		`     │  abcd decide "<ruling>" --no-rule-text`,
		"     ├─ Needs a decision        24",
		`     │  abcd decide --adr "<title>"`,
		"     └─ Not ready yet            6",
		"        abcd capture remedy <id>",
		"",
		"  Run abcd drain --drive",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the auto summary:\n--- got\n%s\n--- want\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestDrainSummaryUnderAPersonFixesSeriousByHand: under a person's mode a
// serious issue is fixed by hand and resolved, so it is a row of its own.
func TestDrainSummaryUnderAPersonFixesSeriousByHand(t *testing.T) {
	m := drainSummary(labPreview(), false)
	var rows []string
	for _, g := range m.Headlines[1].Groups {
		rows = append(rows, g.Label+"|"+g.Sub)
	}
	want := []string{
		"Notes and ideas|abcd capture promote <id>",
		"Planned|abcd build <id>",
		"Serious|abcd capture resolve <id>",
		`Waiting on a ruling|abcd decide "<ruling>" --no-rule-text`,
		`Needs a decision|abcd decide --adr "<title>"`,
		"Not ready yet|abcd capture remedy <id>",
	}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("the rows under a person's mode:\n%s", strings.Join(rows, "\n"))
	}
}

// TestDrainSummaryWithNothingToFix: with no eligible issue the Run line names
// the largest row's command, and the can-fix headline draws no tree.
func TestDrainSummaryWithNothingToFix(t *testing.T) {
	pv := loop.DrainPreview{}
	pv.Dispositions = []capture.DrainVerdict{
		{Outcome: capture.DrainHandBack, Rule: capture.RuleCategory},
		{Outcome: capture.DrainHandBack, Rule: capture.RuleDeferred},
		{Outcome: capture.DrainHandBack, Rule: capture.RuleDeferred},
	}
	m := drainSummary(pv, false)
	if m.Run.Command != "" {
		t.Errorf("the largest row (deferred) names no command, so no Run line: %q", m.Run.Command)
	}
	pv.Dispositions = pv.Dispositions[:1]
	if m := drainSummary(pv, false); m.Run.Command != "abcd capture promote <id>" || m.Headlines[0].Count != 0 {
		t.Errorf("with nothing to fix: %+v", m)
	}
}

// TestDrainSummaryWarnings: each doubt about the count is one short warning,
// with the command that clears it where one does.
func TestDrainSummaryWarnings(t *testing.T) {
	pv := labPreview()
	pv.AnchorStale = "v0.19.0"
	pv.Loosened = []string{"severity major", "security"}
	pv.Origin = &loop.DrainOrigin{Ref: "origin/main", Behind: 3}
	pv.BundleMaxIgnored = "a repository's drain.bundle_max of 4 is above the cap"
	var got []string
	for _, w := range drainWarnings(pv) {
		got = append(got, w.Text+"|"+w.Sub)
	}
	want := []string{
		"This copy lacks release v0.19.0|git fetch --tags",
		"The rule loosens severity major, security|",
		"This copy is 3 commits behind origin/main|",
		"This repository's bundle cap is ignored|",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the warnings:\n%s", strings.Join(got, "\n"))
	}
	pv = labPreview()
	pv.AnchorUnknown = true
	pv.OriginUnread = "this checkout names no default branch on origin"
	got = nil
	for _, w := range drainWarnings(pv) {
		got = append(got, w.Text+"|"+w.Sub)
	}
	want = []string{"This copy holds no release tag|git fetch --tags", "Origin unread: planned from this copy|git fetch origin"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the warnings:\n%s", strings.Join(got, "\n"))
	}
	if len(drainWarnings(labPreview())) != 0 {
		t.Errorf("a preview with nothing in doubt warns")
	}
}

// TestDrainDryRunDrawsTheSummary is the front door: the dry run's text is the
// summary (title block, headlines, rows, Run line, no issue id), --show lists
// the issues of one kind, --list keeps the detail, and --json is the payload
// whichever is asked.
func TestDrainDryRunDrawsTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
	eligible := captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
	bare := captureWithRemedy(t, "a flaky timeout in the parser test", "--category", "bug", "--remedy", "raise the timeout")
	stripRemedyLine(t, repo, bare)
	before := ledgerIssueCount(t, repo)

	// Both streams in one, as a terminal shows them: the summary's title
	// block opens the output, and the line naming the ledger follows it.
	var both bytes.Buffer
	if code := Run([]string{"drain", "--dry-run"}, &both, &both); code != 0 {
		t.Fatalf("the dry run exited %d:\n%s", code, both.String())
	}
	text := both.String()
	if at := strings.Index(text, "abcd drain: ledger of "); at < 0 || at < strings.Index(text, "Run abcd drain --drive") {
		t.Errorf("the line naming the ledger does not follow the summary:\n%s", text)
	}
	for _, want := range []string{"\n  abcd drain dry run\n\n", "  ✓ Can fix     1\n    50% of open issues\n", "  ✗ Cannot fix  1\n    50% of open issues\n",
		"└─ Not ready yet", "        abcd capture remedy <id>\n", "\n  Run abcd drain --drive\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the dry run's summary does not carry %q:\n%s", want, text)
		}
	}
	if !strings.HasPrefix(text, "\n  abcd drain dry run\n") {
		t.Errorf("the summary does not open with an empty line and its title:\n%q", text)
	}
	for _, absent := range []string{eligible, bare, "\x1b", "classified by field"} {
		if strings.Contains(text, absent) {
			t.Errorf("the dry run's summary carries %q:\n%s", absent, text)
		}
	}

	shown := string(runCLI(t, "drain", "--show", "not-ready"))
	if !strings.Contains(shown, "\n  abcd drain not ready yet\n") || !strings.Contains(shown, bare) || strings.Contains(shown, eligible) {
		t.Errorf("--show not-ready:\n%s", shown)
	}
	if shown := string(runCLI(t, "drain", "--show", "can-fix")); !strings.Contains(shown, eligible) || strings.Contains(shown, bare) {
		t.Errorf("--show can-fix:\n%s", shown)
	}
	if listed := string(runCLI(t, "drain", "--list")); !strings.Contains(listed, "classified by field") || !strings.Contains(listed, eligible) {
		t.Errorf("--list is not the detail:\n%s", listed)
	}
	plain, listJSON := runCLI(t, "drain", "--dry-run", "--json"), runCLI(t, "drain", "--list", "--json")
	if !bytes.Equal(plain, listJSON) {
		t.Errorf("--list changes the payload:\n%s\n---\n%s", plain, listJSON)
	}
	if after := ledgerIssueCount(t, repo); after != before {
		t.Fatalf("the summary changed the ledger: %d records before, %d after", before, after)
	}
}

// TestDrainDetailFlagsRefuse: --list with --show, a --show naming no kind,
// --show with --json and --drive with either refuse (exit 2) and write
// nothing.
func TestDrainDetailFlagsRefuse(t *testing.T) {
	drainRuleRepo(t, drainrule.ProposalFrontmatter())
	for _, args := range [][]string{
		{"drain", "--list", "--show", "notes"},
		{"drain", "--show", "bogus-kind"},
		{"drain", "--show", "notes", "--json"},
		{"drain", "--drive", "--list"},
		{"drain", "--drive", "--show", "notes"},
		{"drain", "--list", "--max", "2"},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(args, &stdout, &stderr)
		msg := stdout.String() + stderr.String()
		if code != 2 || !strings.Contains(msg, "nothing written") {
			t.Errorf("%v exited %d, want 2 saying nothing was written:\n%s", args, code, msg)
		}
		if strings.Contains(msg, "bogus-kind") {
			t.Errorf("%v repeats the value given:\n%s", args, msg)
		}
	}
}

// TestDrainShowRowsFitTheSummaryWidth: --show draws each issue of its kind as
// a summary row within 52 columns, the id whole and the title cut at a word.
func TestDrainShowRowsFitTheSummaryWidth(t *testing.T) {
	t.Setenv("COLUMNS", "")
	var pv loop.DrainPreview
	pv.Dispositions = append(pv.Dispositions, capture.DrainVerdict{
		ID: "iss-2612040543305126", Severity: capture.SeverityMinor, Category: capture.Category("bug"),
		Title:   "a title long enough to run well past the fifty-two columns a summary row may take",
		Outcome: capture.DrainEligible, Rule: capture.RuleFields,
	})
	var b bytes.Buffer
	renderDrainShow(&b, pv, "can-fix", true)
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if w := widest(lines); w > 52 {
		t.Errorf("a --show row is %d columns wide:\n%s", w, b.String())
	}
	if !strings.Contains(b.String(), "  iss-2612040543305126  minor bug  a title") || !strings.Contains(b.String(), "…") {
		t.Errorf("the row is not the id whole, its kind and its title cut at a word:\n%s", b.String())
	}
}
