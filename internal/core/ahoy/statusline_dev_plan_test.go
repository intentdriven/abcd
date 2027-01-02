package ahoy

import (
	"slices"
	"strings"
	"testing"
)

// A --dev run leaves the dev shim at abcd's entry, which the status line is
// never wired to, so neither the plan nor the order of questions counts on it
// (iss-2612301119044112).
func TestADevRunPlansNoStatusLine(t *testing.T) {
	for name, pinnedFirst := range map[string]bool{
		"nothing at the entry yet":     false,
		"a pinned copy to be replaced": true,
	} {
		t.Run(name, func(t *testing.T) {
			setupHermetic(t)
			binOnPath(t)
			harnessFixture(t, harnessSettingsWith(""))
			repo := gitRepo(t)
			if pinnedFirst {
				if _, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil {
					t.Fatal(err)
				}
			}
			opts := planOpts()
			opts.Dev = true
			p := &planPrompter{choice: PlanProceed}
			res, err := Install(repo, opts, p)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.plans) != 1 {
				t.Fatalf("the plan was put %d times (notes %q)", len(p.plans), res.Notes)
			}
			plan := p.plans[0]
			if slices.ContainsFunc(plan.AsksYou, func(l string) bool { return strings.HasPrefix(l, "the status line") }) {
				t.Errorf("the plan announces a status line question: %q", plan.AsksYou)
			}
			if slices.ContainsFunc(plan.Defaults, func(d PlanDefault) bool { return d.Key == elementPromptPrefix+"*" }) {
				t.Errorf("the plan has defaults for the status line's parts: %+v", plan.Defaults)
			}
			if slices.ContainsFunc(p.asked, isStatusLineOfferQuestion) || len(statusLineNotes(res.Notes)) != 0 {
				t.Errorf("the status line was offered or refused: asked %q, notes %q", p.asked, res.Notes)
			}
			if !slices.Contains(p.asked, SessionsPromptKey) {
				t.Errorf("the live brief session question was put off: asked %q, plan %q", p.asked, plan.AsksYou)
			}
		})
	}
}
