package cli

import "testing"

// refusal_raisers_checklist_test.go — the probes for the checklist verbs' code
// (TestRaisedByIsWhatTheVerbsRaise, iss-2612210147010741): a write over
// checklist files that exist and cannot be read refuses with
// checklist/unreadable.

var _ = registerRaiserProbes("checklist", checklistRaiserProbes)

// unreadableWorld readies a probe: a checkout whose two checklist files hold
// a key this build does not know.
func unreadableWorld(t *testing.T) {
	root := checklistCheckout(t)
	unreadableChecklist(t, root, true)
}

// checklistRaiserProbes returns one probe for each of the verbs' refusals.
func checklistRaiserProbes(t *testing.T) []raiserProbe {
	return []raiserProbe{
		probe("checklist/unreadable", "checklist", "add", "A third item").apart(unreadableWorld),
		probe("checklist/unreadable", "checklist", "set", "build-the-verbs", "--state", "done").apart(unreadableWorld),
	}
}
