package cli

import "testing"

// refusal_raisers_ahoy_test.go — the probes for ahoy connect's codes
// (TestRaisedByIsWhatTheVerbsRaise, iss-2612111654587344): --use off a
// terminal, and a provider name the setup cannot write, each in a hermetic
// home and an empty directory, off a terminal, before any key is read or
// any call made.

var _ = registerRaiserProbes("ahoy", ahoyRaiserProbes)

func ahoyRaiserProbes(t *testing.T) []raiserProbe {
	return []raiserProbe{
		probe("ahoy/use-outside-a-terminal", "ahoy", "connect", "probe", "--use", "readings").apart(hermeticConnect),
		probe("ahoy/connect-refused", "ahoy", "connect", "Not A Name", "--model", "m").apart(hermeticConnect),
	}
}

// hermeticConnect runs a probe of ahoy connect in a hermetic home, from an
// empty directory.
func hermeticConnect(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
}
