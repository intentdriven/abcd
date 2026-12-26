package cli

import (
	"path/filepath"
	"testing"
)

// refusal_raisers_records_test.go — the probes for the codes of a record git
// would not carry (TestRaisedByIsWhatTheVerbsRaise, iss-2612232149566399).

var _ = registerRaiserProbes("records", recordsRaiserProbes)

// recordsRaiserProbes builds a checkout whose records git ignores and returns
// the probes of the three codes.
func recordsRaiserProbes(t *testing.T) []raiserProbe {
	start := ignoredBuildRepo(t).Root()
	_, wt, f := ignoredRecordsRepo(t, publicIgnore)
	inWorktree := func(t *testing.T) { t.Chdir(wt) }
	return []raiserProbe{
		heldProbe("records/ignored", captureArgs...).from(inWorktree),
		probe("records/ignored-start", "drain").from(inDir(start)),
		probe("records/ignored-start", "build", "itd-10").from(inDir(start)),
		probe("records/ignored-start", "build", "next").from(inDir(start)),
		// A setting git cannot expand, so it cannot say.
		heldProbe("records/ignore-unreadable", captureArgs...).apart(func(t *testing.T) {
			writeRepoFile(t, filepath.Clean(f.home), ".gitconfig", "[core]\n\texcludesFile = ~no-such-account-here/x\n")
			t.Chdir(wt)
		}),
	}
}
