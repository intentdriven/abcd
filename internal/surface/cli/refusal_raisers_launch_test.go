package cli

import "testing"

// refusal_raisers_launch_test.go — the probe for launch pin's code
// (TestRaisedByIsWhatTheVerbsRaise, iss-2612040956085416).

var _ = registerRaiserProbes("launch", launchRaiserProbes)

// launchRaiserProbes builds a repository whose release publishes the plugin
// archive and returns the probe of launch pin's structural refusal: a --tag
// that is not a release tag.
func launchRaiserProbes(t *testing.T) []raiserProbe {
	r := shipArchiveRepo(t)
	return []raiserProbe{
		probe("launch/pin-refused", "launch", "pin", "--tag", "not-a-tag").from(inDir(r.Root())),
	}
}
