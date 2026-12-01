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
	// Every statement of the zero score, whatever its letter case, follows the
	// condition that confines it, so an unconditional one fails however it is
	// capitalised.
	lower := strings.ToLower(long)
	const zero = "a part whose section is absent reads zero, and the reason says the spec carries no footprint."
	const confined = "in a checkout without origin, " + zero
	if n := strings.Count(lower, zero); n == 0 || n != strings.Count(lower, confined) {
		t.Errorf("abcd build next's help does not confine every statement of the zero score to a checkout without origin (%d stated, %d confined):\n%s",
			n, strings.Count(lower, confined), long)
	}
}

// TestBuildHelpIssueLaneNamesTheEarlierReceipt: the receipt of the lane
// `abcd build <iss-N>` opens is refused unless resolves names the issue, its
// own or an earlier verified receipt's of the lane (resolvesIssue), so the
// help does not say this receipt must name it.
func TestBuildHelpIssueLaneNamesTheEarlierReceipt(t *testing.T) {
	var asJSON bool
	long := helpProse(newBuildCommand(&asJSON).Long)
	const want = "the implementer's receipt must name the issue in `resolves` unless an earlier verified receipt of the lane did, and the landing resolves it with the commit named there."
	if !strings.Contains(long, want) {
		t.Errorf("abcd build's help does not say %q:\n%s", want, long)
	}
}

// TestImplementReceiptHelpNamesTheIssueRunRules: on an issue run without
// members the implementer's receipt is refused unless resolves, its own or an
// earlier verified receipt's of the lane, names the lane's issue
// (resolvesIssue), and a receipt carrying handback instead ends the lane; in a
// run with members a top-level handback is refused and the lane ends when every
// issue is in handbacks (bundleReceiptGaps, takeBundleHandBack). So the help
// does not call resolves optional without saying so (iss-2610252211466719).
func TestImplementReceiptHelpNamesTheIssueRunRules(t *testing.T) {
	var asJSON bool
	long := helpProse(newImplementReceiptCommand(&asJSON).Long)
	for _, want := range []string{
		"On an issue run (`abcd build <iss-N>`, or a lane of `abcd drain`) without members, the receipt is refused unless resolves names the lane's issue, or an earlier verified receipt of the lane did;",
		"In a run without members, a receipt carrying handback (its kind, its reason and, for design-finding and second-package, its home) in place of resolves ends the lane:",
		"in a run with members a top-level handback is refused, and the lane ends when every issue it still holds is in handbacks.",
	} {
		if !strings.Contains(long, want) {
			t.Errorf("abcd implement receipt's help does not say %q:\n%s", want, long)
		}
	}
}
