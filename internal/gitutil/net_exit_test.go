package gitutil_test

import (
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestAHookedGitsFailureCarriesItsExit: a git run through the hooked runner
// that fails keeps git's own exit in its error, so a caller reads how git
// ended (an exit status, or the signal that killed it) from the error's type,
// never its text (iss-2612131550010961). Watched failing: the runner formatted
// the exit into its text, and ExitCode read -1.
func TestAHookedGitsFailureCarriesItsExit(t *testing.T) {
	r := gittest.NewRepo(t)
	_, err := gitutil.LocalGit(r.Root(), "rev-parse", "--verify", "--quiet", "refs/heads/no-such-branch")
	if err == nil {
		t.Fatal("premise: the read of a branch that does not exist succeeded")
	}
	if got := gitutil.ExitCode(err); got != 1 {
		t.Fatalf("the exit read from the error: %d, want 1 (%v)", got, err)
	}
}
