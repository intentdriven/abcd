package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labEmbargo is an embargo store holding one advisory of each state and a
// second waiting one.
func labEmbargo() embargo.StatusResult {
	return embargo.StatusResult{
		Ready: []embargo.ReadyAdvisory{{GHSAID: "GHSA-aaaa-bbbb-cccc", IssueID: "iss-2612010000000001", Release: "v0.19.0",
			FixCommits: []string{"0123456789abcdef0123456789abcdef01234567"}, PublishWith: "abcd embargo publish --release v0.19.0"}},
		Waiting: []embargo.WaitingAdvisory{
			{GHSAID: "GHSA-dddd-eeee-ffff", IssueID: "iss-2612010000000002", Reason: "its fix is in no published release yet"},
			{GHSAID: "GHSA-gggg-hhhh-jjjj", IssueID: "iss-2612010000000003", Reason: "origin's tags could not be read"},
		},
		NoFix: []embargo.HeldAdvisory{{GHSAID: "GHSA-kkkk-mmmm-pppp", IssueID: "iss-2612010000000004"}},
	}
}

// embargoSecrets is every value of the fixture the bare summary must not
// print: the advisory and record ids, the reasons and the fix commit.
var embargoSecrets = []string{"GHSA-", "iss-2612", "no published release", "tags could not", "0123456789abcdef"}

// TestEmbargoSummaryIsTheStyle: bare `abcd embargo` counts the advisories
// held by state, largest first, each with the command that moves it on, and
// runs the publish command; the same at 40 columns, grey commands in colour,
// and no advisory id, record id, reason or commit anywhere in it.
func TestEmbargoSummaryIsTheStyle(t *testing.T) {
	m := embargoSummary(labEmbargo())
	want := []string{
		"",
		"  abcd embargo",
		"",
		"  4 advisories held",
		"     ├─ Waiting on a release      2",
		"     │  abcd embargo --list",
		"     ├─ Ready to publish          1",
		"     │  abcd embargo publish --release v0.19.0",
		"     └─ No fix recorded           1",
		"",
		"  Run abcd embargo publish --release v0.19.0",
		"      When: commands/embargo.md, Publish",
	}
	plain := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "embargo at 52", plain, want)
	sameLines(t, "embargo at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16}); !strings.Contains(c[7], "\x1b[2mabcd embargo publish --release v0.19.0\x1b[0m") {
		t.Errorf("the colour render:\n%q", c)
	}
	for _, l := range plain {
		for _, s := range embargoSecrets {
			if strings.Contains(l, s) {
				t.Errorf("the summary prints %q: %q", s, l)
			}
		}
	}
}

// TestEmbargoSummaryStates: no store says the first intake makes one, bare
// and listed; ready advisories naming two releases send the reader to --list,
// as does an advisory none of which is ready; an empty store counts zero.
func TestEmbargoSummaryStates(t *testing.T) {
	f := summary.Frame{Width: 52, Mode: term.Mono}
	sameLines(t, "no store", summary.Render(embargoSummary(embargo.StatusResult{NoStore: true}), f), []string{
		"",
		"  abcd embargo",
		"",
		"  No embargo store on this machine",
		"  made by the first intake",
	})
	if got := summary.Render(embargoRowsSummary(embargo.StatusResult{NoStore: true}), f); got[1] != "  abcd embargo list" || got[3] != "  No embargo store on this machine" {
		t.Errorf("no store, listed:\n%s", strings.Join(got, "\n"))
	}
	two := labEmbargo()
	two.Ready = append(two.Ready, embargo.ReadyAdvisory{GHSAID: "GHSA-qqqq-rrrr-ssss", IssueID: "iss-2612010000000005", Release: "v0.20.0", PublishWith: "abcd embargo publish --release v0.20.0"})
	if got := summary.Render(embargoSummary(two), f); got[4] != "     ├─ Ready to publish          2" || got[5] != "     │  abcd embargo --list" {
		t.Errorf("two releases:\n%s", strings.Join(got, "\n"))
	}
	nofix := labEmbargo()
	nofix.Ready = nil
	if got := summary.Render(embargoSummary(nofix), f); got[len(got)-1] != "  Run abcd embargo --list" {
		t.Errorf("none ready:\n%s", strings.Join(got, "\n"))
	}
	sameLines(t, "an empty store", summary.Render(embargoSummary(embargo.StatusResult{}), f), []string{
		"",
		"  abcd embargo",
		"",
		"  0 advisories held",
	})
}

// TestEmbargoRowsSummary: --list prints the old listing's ids and facts, each
// advisory's record and advisory id under its state's heading, with its
// publish command or its reason in grey beneath.
func TestEmbargoRowsSummary(t *testing.T) {
	sameLines(t, "--list", summary.Render(embargoRowsSummary(labEmbargo()), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd embargo list",
		"",
		"  Ready to publish",
		"  iss-2612010000000001 · GHSA-aaaa-bbbb-cccc",
		"  abcd embargo publish --release v0.19.0",
		"  When: commands/embargo.md, Publish",
		"",
		"  Waiting on a release",
		"  iss-2612010000000002 · GHSA-dddd-eeee-ffff",
		"  its fix is in no published release yet",
		"  iss-2612010000000003 · GHSA-gggg-hhhh-jjjj",
		"  origin's tags could not be read",
		"",
		"  No fix recorded",
		"  iss-2612010000000004 · GHSA-kkkk-mmmm-pppp",
	})
	for _, l := range summary.Render(embargoRowsSummary(labEmbargo()), summary.Frame{Width: 52, Mode: term.Mono}) {
		if strings.Contains(l, "0123456789abcdef") {
			t.Errorf("--list prints a fix commit the old listing did not: %q", l)
		}
	}
}
