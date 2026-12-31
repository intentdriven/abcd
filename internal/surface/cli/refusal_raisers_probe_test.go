package cli

import (
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/writewall"
)

// refusal_raisers_probe_test.go — the probes for the codes of `abcd guard
// probe` (TestRaisedByIsWhatTheVerbsRaise): no line of theirs starts.

var _ = registerRaiserProbes("guard-probe", guardProbeRaiserProbes)

// guardProbeRaiserProbes returns one probe for each of the verb's refusals.
func guardProbeRaiserProbes(t *testing.T) []raiserProbe {
	dir := t.TempDir()
	input := filepath.Join(dir, "lines")
	writeFile(t, input, "echo a\n")
	// noSandbox readies a system abcd has no sandbox on.
	noSandbox := func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		prevWall, prevHomes := probeWall, probeHomes
		probeWall = func() writewall.Wall { return nil }
		probeHomes = func() ([]string, error) { return []string{home}, nil }
		t.Cleanup(func() { probeWall, probeHomes = prevWall, prevHomes })
		t.Chdir(dir)
	}
	return []raiserProbe{
		probe("guard/probe-not-read", "guard", "probe", filepath.Join(dir, "none")),
		probe("guard/probe-unproven", "guard", "probe", input).from(noSandbox),
	}
}
