package cli

import (
	"strings"
	"testing"
)

// A branch named review shadows the subcommand in every form that takes a
// branch, not only a bare land; the help says so and names the way round.
func TestLandHelpNamesTheBranchReviewShadowing(t *testing.T) {
	asJSON := false
	long := newLandCommand(&asJSON).Long
	for _, want := range []string{"land --state review", "land --approve review", "check the branch out and run land"} {
		if !strings.Contains(long, want) {
			t.Errorf("land --help does not say %q", want)
		}
	}
}
