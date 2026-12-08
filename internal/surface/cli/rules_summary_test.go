package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labRuleDomains is a rule set's domains in name order: two bundled, one the
// repository overrides, one the user scope overrides and leaves dormant, and a
// SHELL whose guard carries most of its rules.
func labRuleDomains() []rules.ResolvedDomain {
	n := func(k int) []string {
		out := make([]string, k)
		for i := range out {
			out[i] = "a rule"
		}
		return out
	}
	return []rules.ResolvedDomain{
		{Name: "COMMITTING", Source: rules.SourceBundled, Domain: rules.Domain{Rules: n(6)}},
		{Name: "CONCURRENCY", Source: rules.SourceRepo, Domain: rules.Domain{Rules: n(9)}},
		{Name: "LEAVING", Source: rules.SourceBundled, Domain: rules.Domain{Rules: n(1)}},
		{Name: "ROADMAP", Source: rules.SourceUser, Domain: rules.Domain{State: rules.StateDormant, Rules: n(2)}},
		{Name: "SHELL", Source: rules.SourceBundled, Domain: rules.Domain{Rules: n(5), Checked: n(78)}},
	}
}

// TestRulesSummaryLayout: bare `abcd rules` at a terminal counts the domains
// active and dormant and the overrides by layer, each active and dormant
// domain a tree row with its rule count, largest first, the same at 52 and
// 40 columns; painted, the active count is the positive headline and the
// plain text is unchanged.
func TestRulesSummaryLayout(t *testing.T) {
	m := rulesSummary(labRuleDomains(), "")
	want := []string{
		"",
		"  abcd rules",
		"",
		"  ✓ Active          4",
		"     ├─ SHELL          83",
		"     ├─ CONCURRENCY     9",
		"     ├─ COMMITTING      6",
		"     └─ LEAVING         1",
		"    Dormant         1",
		"     └─ ROADMAP         2",
		"    Repo overrides  1",
		"    User overrides  1",
		"",
		"  Run abcd rules <DOMAIN>",
	}
	sameLines(t, "rules at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "rules at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if !strings.Contains(colour[3], "\x1b[32m✓ Active\x1b[0m") {
		t.Errorf("the active headline is not painted positive: %q", colour[3])
	}
	for i, l := range colour {
		if sgrEscape.ReplaceAllString(l, "") != want[i] {
			t.Errorf("colour line %d without its escapes is %q, want %q", i, l, want[i])
		}
	}
}

// TestRulesSummaryKillSwitch: with the kill switch set the summary is one
// short warning naming the file that set it, and nothing it would not send.
func TestRulesSummaryKillSwitch(t *testing.T) {
	got := summary.Render(rulesSummary(labRuleDomains(), ".abcd/rules.json"), summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "rules switched off", got, []string{
		"",
		"  abcd rules",
		"",
		"  ! Rules switched off",
		"    Kill switch in .abcd/rules.json",
		"",
	})
}

// TestRulesDomainSummaryLayout: `abcd rules <DOMAIN>` at a terminal counts
// the domain's rules and shows each rule's first line, numbered and cut at a
// word to the width, its bold markers dropped; an override and a dormant
// state are named beside the domain, and --full is the one command to run.
func TestRulesDomainSummaryLayout(t *testing.T) {
	d := rules.ResolvedDomain{Name: "ROADMAP", Source: rules.SourceRepo, Domain: rules.Domain{State: rules.StateDormant, Rules: []string{
		"**Plan first.** Read the roadmap before choosing work.",
		"Keep the roadmap current: a milestone that moves is recorded where it moved, with its reason.\nA second line no summary shows.",
	}}}
	m := rulesDomainSummary(d)
	sameLines(t, "domain at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd rules ROADMAP · dormant · repo override",
		"",
		"  2 rules",
		"",
		"  1  Plan first. Read the roadmap before choosing…",
		"  2  Keep the roadmap current: a milestone that…",
		"",
		"  Run abcd rules ROADMAP --full",
	})
	sameLines(t, "domain at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), []string{
		"",
		"  abcd rules ROADMAP · dormant · repo override",
		"",
		"  2 rules",
		"",
		"  1  Plan first. Read the roadmap…",
		"  2  Keep the roadmap current: a…",
		"",
		"  Run abcd rules ROADMAP --full",
	})
	colour := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if colour[1] != "  \x1b[1mabcd rules\x1b[0m \x1b[2mROADMAP · dormant · repo override\x1b[0m" {
		t.Errorf("the title is not the name and its grey mode: %q", colour[1])
	}
}

// TestRulesDomainSummaryGuardSplit: a domain whose guard carries rules counts
// them apart from those sent ahead, and lists the sent ones first, a guard
// rule's lead and entry id left to the full listing.
func TestRulesDomainSummaryGuardSplit(t *testing.T) {
	d := rules.ResolvedDomain{Name: "SHELL", Source: rules.SourceBundled, Domain: rules.Domain{
		Rules: []string{"A guard judges each command.", "  "}, Checked: []string{"Refused by the guard (git-push-force), on any remote: `git push` with `--force`. It rewrites what others fetched."},
	}}
	sameLines(t, "guard split", summary.Render(rulesDomainSummary(d), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd rules SHELL",
		"",
		"  2 rules",
		"     ├─ Sent ahead                1",
		"     └─ Carried by the guard      1",
		"",
		"  1  A guard judges each command.",
		"  2  `git push` with `--force`. It rewrites what…",
		"",
		"  Run abcd rules SHELL --full",
	})
}
