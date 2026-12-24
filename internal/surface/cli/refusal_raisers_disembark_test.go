package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// refusal_raisers_disembark_test.go — the probes for the codes of disembark
// (TestRaisedByIsWhatTheVerbsRaise, iss-2611040555097951): a pack over a
// lifeboat holding later work, and one beside a lifeboat moved aside.

var _ = registerRaiserProbes("disembark", disembarkRaiserProbes)

// disembarkRaiserProbes packs a repository twice: one lifeboat gains a press
// release packing cannot make again, and the other is left under the name a
// stopped pack leaves it.
func disembarkRaiserProbes(t *testing.T) []raiserProbe {
	repo := probeRepo(t)
	t.Setenv("HOME", t.TempDir())
	later := filepath.Join(t.TempDir(), "lifeboat")
	runCLI(t, "disembark", "pack", repo, later)
	runCLI(t, "disembark", "press-release", later)
	aside := filepath.Join(t.TempDir(), "lifeboat")
	runCLI(t, "disembark", "pack", repo, aside)
	if err := os.Rename(aside, aside+".abcd-prev-1"); err != nil {
		t.Fatal(err)
	}
	return []raiserProbe{
		probe("disembark/later-work", "disembark", "pack", repo, later),
		probe("disembark/moved-aside", "disembark", "pack", repo, aside),
	}
}
