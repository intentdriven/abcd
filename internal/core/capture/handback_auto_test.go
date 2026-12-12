package capture

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/drainrule"
)

// TestHandBackReasonsNameTheTechnicalFacilitatorOnAuto (iss-2612111730242945,
// dcn-2612111730178396): a hand-back waiting on a decision record or on a
// ruling says who answers it in either mode: the person, or, under
// facilitator.mode auto, the technical facilitator, an agent recording it with
// `abcd decide`. The drain's plan does not read the mode, so the reason names
// both.
func TestHandBackReasonsNameTheTechnicalFacilitatorOnAuto(t *testing.T) {
	for _, iss := range []Issue{
		{ID: "iss-1", Status: StateOpen, Category: "bug", Severity: SeverityMinor, Remedy: "r", DecisionNeeded: "may a guard skip the owner check?"},
		{ID: "iss-2", Status: StateOpen, Category: "bug", Severity: SeverityMinor, Remedy: "Waits on ruling H4: then fix it."},
	} {
		v := eligibility(iss, drainrule.Baseline(), deferralAnchor{})
		if v.Outcome != DrainHandBack {
			t.Fatalf("%s: %+v, want a hand-back", iss.ID, v)
		}
		for _, want := range []string{"facilitator.mode auto", "the technical facilitator's", "abcd decide"} {
			if !strings.Contains(v.Reason, want) {
				t.Errorf("%s (%s): the reason does not say %q: %s", iss.ID, v.Rule, want, v.Reason)
			}
		}
	}
}
