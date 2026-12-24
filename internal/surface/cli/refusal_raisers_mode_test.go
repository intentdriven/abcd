package cli

import "testing"

// refusal_raisers_mode_test.go — the probes for the codes of the mode verb
// (TestRaisedByIsWhatTheVerbsRaise, spc-2610301431108175 step 3).

var _ = registerRaiserProbes("mode", modeRaiserProbes)

// modeRaiserProbes builds a checkout abcd manages and returns the probes of
// the mode verb's own codes.
func modeRaiserProbes(t *testing.T) []raiserProbe {
	root := awayCheckout(t)
	return []raiserProbe{
		// The acknowledgement of a record an agent's session closed is the
		// person's (iss-2612222328489228).
		heldProbe("mode/person-only", "mode", "back", "--ack").apart(func(t *testing.T) { t.Chdir(root); asAgent(t) }),
	}
}
