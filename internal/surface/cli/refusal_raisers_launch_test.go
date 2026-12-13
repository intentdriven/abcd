package cli

import "testing"

// refusal_raisers_launch_test.go — the probes for launch pin's code
// (iss-2612040956085416) and launch receipts write's codes
// (iss-2612130843500460), for TestRaisedByIsWhatTheVerbsRaise.

var _ = registerRaiserProbes("launch", launchRaiserProbes)

// launchRaiserProbes builds a repository whose release publishes the plugin
// archive and one whose release workflow requires receipts, and returns the
// probes of launch pin's structural refusal, a --tag that is not a release
// tag, and of the receipt writer's three: a call outside a checkout, a
// return read from stdin, and a return whose judge model floats.
func launchRaiserProbes(t *testing.T) []raiserProbe {
	r := shipArchiveRepo(t)
	rr, _ := receiptsRepo(t)
	dir := t.TempDir()
	docs := writeReturnFile(t, dir, "docs.json", "claude-opus-4-8")
	cross := writeReturnFile(t, dir, "cross.json", "opus")
	write := []string{"launch", "receipts", "write"}
	return []raiserProbe{
		probe("launch/pin-refused", "launch", "pin", "--tag", "not-a-tag").from(inDir(r.Root())),
		probe("launch/outside-checkout", append(write, "--return-json", "docs-currency-reviewer="+docs)...).
			from(inDir(t.TempDir())),
		probe("launch/invalid-return", append(write, "--return-json", "docs-currency-reviewer=-")...).
			from(inDir(rr.Root())),
		probe("launch/receipts-refused", append(write, "--return-json", "docs-currency-reviewer="+docs,
			"--return-json", "iss35-brief-surface-crosscheck="+cross)...).from(inDir(rr.Root())),
	}
}
