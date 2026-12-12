package cli

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// refusal_raisers_autoscope_test.go — the probes for the codes of what the
// technical facilitator's auto covers (iss-2612111730242945,
// dcn-2612111730178396): a run-time limit moved past the person's value or
// not movable at all, a settings change that is the person's, and a triage
// verdict named as the technical facilitator's off auto
// (TestRaisedByIsWhatTheVerbsRaise).

var _ = registerRaiserProbes("autoscope", autoscopeRaiserProbes)

// autoscopeRaiserProbes builds a managed checkout whose origin's default
// branch holds facilitator.mode human, with a stricter settings change in the
// working tree, under a home whose person's config.json sets load.preflights
// to 3, and returns the probes of implement load limit, guard settings and
// embargo triage.
func autoscopeRaiserProbes(t *testing.T) []raiserProbe {
	root := originCheckout(t, humanSettings)
	writeSettings(t, root, `{"facilitator": {"mode": "human"}, "outbound": {"forge": true, "hook": true}}`)
	t.Setenv("ABCD_LOAD_PREFLIGHTS", "")
	home := os.Getenv("HOME")
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(`{"load": {"preflights": 3}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return []raiserProbe{
		probe("implement/limit-past-person", "implement", "load", "limit", "load.preflights", "4").from(inDir(root)),
		probe("implement/limit-not-movable", "implement", "load", "limit", "facilitator.mode", "auto").from(inDir(root)),
		// Both wait on the person, so both leave with exit 3.
		heldProbe("guard/settings-person", "guard", "settings").from(inDir(root)),
		heldProbe("embargo/not-on-auto", "embargo", "triage", surfaceGHSA, "vulnerability", "--by", "technical-facilitator", "--dry-run").from(inDir(root)),
	}
}
