package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lifeboat"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labCoverage is a coverage report holding the disembark lab's real counts
// (Design labs, CLI output, disembark-probe): 24 of 24 sections grounded from
// all three tiers, over 16,378 commits.
func labCoverage() lifeboat.Coverage {
	cov := lifeboat.Coverage{
		Repo:         lifeboat.RepoInfo{Name: "snapshot", Commits: 16378},
		TiersPresent: []lifeboat.Tier{lifeboat.TierGit, lifeboat.TierConventions, lifeboat.TierNative},
		Summary:      lifeboat.Summary{Grounded: 24},
	}
	cov.Sections = make([]lifeboat.SectionCoverage, 24)
	return cov
}

// disembarkLabLines is the lab's report drawn: the approved mock.
var disembarkLabLines = []string{
	"",
	"  abcd disembark probe",
	"",
	"  ✓     24  sections grounded (100%)",
	"         0  partial",
	"         0  blank",
	"    16,378  commits",
	"            From git, conventions and abcd's record",
	"",
	"  Run abcd disembark plan .",
}

// TestDisembarkProbeSummaryIsTheMock: the lab's report is four facts, number
// first, the commits' source grey beneath, and the plan to run; at 40
// columns the source is cut, never wrapped; painted, the mark is green, the
// counts bold, the source grey.
func TestDisembarkProbeSummaryIsTheMock(t *testing.T) {
	m := disembarkProbeSummary(labCoverage(), ".")
	got := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	if strings.Join(got, "\n") != strings.Join(disembarkLabLines, "\n") {
		t.Errorf("the probe summary:\n--- got\n%s\n--- want\n%s", strings.Join(got, "\n"), strings.Join(disembarkLabLines, "\n"))
	}
	narrow := summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono})
	want40 := append([]string{}, disembarkLabLines...)
	want40[7] = "            From git, conventions and a…"
	if strings.Join(narrow, "\n") != strings.Join(want40, "\n") {
		t.Errorf("the probe summary at 40:\n%s", strings.Join(narrow, "\n"))
	}
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[3] != "  \x1b[32m✓\x1b[0m     \x1b[1m24\x1b[0m  sections grounded (100%)" ||
		colour[7] != "            \x1b[2mFrom git, conventions and abcd's record\x1b[0m" {
		t.Errorf("the paint:\n%q\n%q", colour[3], colour[7])
	}
}

// TestDisembarkProbeSummaryGaps: partial and blank sections are marked and
// point at the list; a repository named by path is a placeholder in the Run
// line, and one git tier reads as its own source.
func TestDisembarkProbeSummaryGaps(t *testing.T) {
	cov := labCoverage()
	cov.Summary = lifeboat.Summary{Grounded: 2, Partial: 1, Blank: 21}
	cov.TiersPresent = []lifeboat.Tier{lifeboat.TierGit}
	cov.IncludedIgnored = true
	got := summary.Render(disembarkProbeSummary(cov, "../elsewhere"), summary.Frame{Width: 52, Mode: term.Mono})
	want := []string{
		"",
		"  abcd disembark probe",
		"",
		"  ! Files git ignores were read",
		"",
		"  ✓      2  sections grounded (8%)",
		"  ✗      1  partial",
		"            abcd disembark probe --list",
		"  ✗     21  blank",
		"            abcd disembark probe --list",
		"    16,378  commits",
		"            From git",
		"",
		"  Run abcd disembark plan <repo>",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the probe summary with gaps:\n--- got\n%s\n--- want\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestDisembarkProbeDrawsTheSummary is the front door: the bare probe is the
// summary (no section name, no evidence path), --list is every section, and
// --json is the same report with or without --list.
func TestDisembarkProbeDrawsTheSummary(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	repo := probeRepo(t)
	t.Chdir(repo)
	text := string(runCLI(t, "disembark", "probe"))
	for _, want := range []string{"\n  abcd disembark probe\n\n", "  sections grounded", "  commits\n", "From git\n", "\n  Run abcd disembark plan .\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("the probe summary does not carry %q:\n%s", want, text)
		}
	}
	for _, absent := range []string{"product/press-release", "evidence:", "\x1b"} {
		if strings.Contains(text, absent) {
			t.Errorf("the probe summary carries %q:\n%s", absent, text)
		}
	}
	if listed := string(runCLI(t, "disembark", "probe", "--list")); !strings.Contains(listed, "coverage for ") || !strings.Contains(listed, "product/press-release") {
		t.Errorf("--list is not every section:\n%s", listed)
	}
	if a, b := runCLI(t, "disembark", "probe", "--json"), runCLI(t, "disembark", "probe", "--list", "--json"); string(a) != string(b) {
		t.Errorf("--list changes the report:\n%s\n---\n%s", a, b)
	}
}
