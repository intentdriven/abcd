package cli

import (
	"strings"
	"testing"
)

// helpProse is a command's Long help with its line breaks folded to single
// spaces, so a sentence is matched whatever column it wraps at.
func helpProse(long string) string {
	return strings.Join(strings.Fields(long), " ")
}

// TestBuildNextHelpNamesTheFootprintExclusion: in a checkout with a remote
// named origin, build next excludes an intent whose spec's ## Footprint names
// no packages at the check footprint, before any scoring (candidatesAt), so
// the zero score for a spec with no footprint holds only without origin
// (iss-2610251559107915).
func TestBuildNextHelpNamesTheFootprintExclusion(t *testing.T) {
	var asJSON bool
	long := helpProse(newBuildNextCommand(&asJSON).Long)
	if !strings.Contains(long, "In a checkout with a remote named origin, an intent whose spec's `## Footprint` names no packages is excluded too, at the check footprint, since its start would be refused at the reservation.") {
		t.Errorf("abcd build next's help does not name the footprint exclusion a checkout with origin applies:\n%s", long)
	}
	if strings.Contains(long, "A part whose section is absent reads zero, and the reason says the spec carries no footprint.") {
		t.Errorf("abcd build next's help says unconditionally that a spec with no footprint scores zero, which holds only without origin")
	}
	if !strings.Contains(long, "In a checkout without origin, a part whose section is absent reads zero, and the reason says the spec carries no footprint.") {
		t.Errorf("abcd build next's help does not confine the zero score to a checkout without origin:\n%s", long)
	}
}

// TestImplementReceiptHelpNamesTheIssueRunRules: on an issue run the
// implementer's receipt is refused unless resolves names the lane's issue,
// and a receipt carrying handback instead ends the lane (verifyLaneReceipt), so
// the help does not call resolves optional without saying so
// (iss-2610252211466719).
func TestImplementReceiptHelpNamesTheIssueRunRules(t *testing.T) {
	var asJSON bool
	long := helpProse(newImplementReceiptCommand(&asJSON).Long)
	for _, want := range []string{
		"On an issue run (`abcd build <iss-N>`, or a lane of `abcd drain`) the receipt is refused unless resolves names the lane's issue;",
		"A receipt carrying handback (its kind, its reason and, for design-finding and second-package, its home) in place of resolves ends the lane:",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("abcd implement receipt's help does not say %q:\n%s", want, long)
		}
	}
}
