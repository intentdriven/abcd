package cli

import (
	"strings"
	"testing"
)

// TestImplementAdoptIsWiredAndRefusesAMissingPullRequest: `implement adopt`
// is wired into the command tree (iss-2610261739363732): a call without --pr
// is refused before any run is read, and one naming a lane the run lacks is
// refused by the loop, exit 2.
func TestImplementAdoptIsWiredAndRefusesAMissingPullRequest(t *testing.T) {
	buildRepo(t)
	mustImplement(t, "build", "itd-10", "--json")
	if code, out, _ := implementCLI(t, "implement", "adopt", "--json"); code != 2 || !strings.Contains(out, "--pr is required") {
		t.Fatalf("an adoption without --pr is refused, exit 2: %d %s", code, out)
	}
	ref := refusalDocs(t, 2, "implement", "adopt", "--pr", "7", "--lane", "lane-9", "--json")
	if reason, _ := ref["reason"].(string); !strings.Contains(reason, "lane-9") {
		t.Fatalf("a lane the run lacks is refused naming it: %v", ref)
	}
}
