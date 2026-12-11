package embargo

import (
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/core/refusal"
)

// TestTriageRefusesTheTechnicalFacilitatorOffAuto (iss-2612111730242945,
// dcn-2612111730178396): a verdict recorded as the technical facilitator's is
// an agent's, which only facilitator.mode auto lets stand; off auto it is
// refused, waiting on the person (embargo/not-on-auto), and nothing is
// written.
func TestTriageRefusesTheTechnicalFacilitatorOffAuto(t *testing.T) {
	for _, by := range []string{"technical-facilitator", " Technical-Facilitator "} {
		sd := seedStore(t)
		before := sd.snapshot(t)
		_, err := sd.triage(TriageRequest{Target: sd.issID, Verdict: VerdictVulnerability, By: by})
		var r *RefusalError
		if !errors.As(err, &r) {
			t.Fatalf("--by %q off auto: err = %v, want a refusal", by, err)
		}
		if got := refusal.CodeOf(err); got != "embargo/not-on-auto" {
			t.Errorf("--by %q off auto: code %q, want embargo/not-on-auto", by, got)
		}
		if after := sd.snapshot(t); after != before {
			t.Fatalf("--by %q off auto: a refused triage wrote", by)
		}
	}
}

// TestTriageTakesTheTechnicalFacilitatorOnAuto: under auto the same verdict
// is recorded, named as the technical facilitator's, and a person's name is
// taken as before in either mode.
func TestTriageTakesTheTechnicalFacilitatorOnAuto(t *testing.T) {
	sd := seedStore(t)
	res, err := sd.triage(TriageRequest{Target: sd.issID, Verdict: VerdictVulnerability, By: "technical-facilitator", FacilitatorAuto: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.DecidedBy != TechnicalFacilitator {
		t.Errorf("decided by %q, want %q", res.DecidedBy, TechnicalFacilitator)
	}
	if a := sd.state(t); a.DecidedBy == nil || *a.DecidedBy != TechnicalFacilitator {
		t.Errorf("the store does not record the verdict as the technical facilitator's: %v", a.DecidedBy)
	}
	sd2 := seedStore(t)
	if _, err := sd2.triage(TriageRequest{Target: sd2.issID, Verdict: VerdictVulnerability, By: "Alice"}); err != nil {
		t.Errorf("a person's verdict off auto: %v", err)
	}
}
