package cli

import "testing"

// refusal_raisers_experiment_test.go — the probes for the codes of `abcd
// experiment` (TestRaisedByIsWhatTheVerbsRaise): each runs in a subtest of its
// own, in a checkout or outside one, at a terminal or not.

var _ = registerRaiserProbes("experiment", experimentRaiserProbes)

func experimentRaiserProbes(t *testing.T) []raiserProbe {
	outside := func(t *testing.T) { streamsAre(t, true); t.Chdir(t.TempDir()) }
	inside := func(t *testing.T) { streamsAre(t, true); labCheckout(t) }
	return []raiserProbe{
		probe("experiment/agent-session", "experiment").apart(func(t *testing.T) { t.Setenv("ABCD_STAGE_ANYTHING", "1") }),
		probe("experiment/outside-a-terminal", "experiment").apart(func(t *testing.T) { streamsAre(t, false) }),
		probe("experiment/outside-checkout", "experiment").apart(outside),
		probe("experiment/outside-checkout", "experiment", "report").apart(outside),
		probe("experiment/no-check", "experiment").apart(inside),
		probe("experiment/not-started", "experiment").apart(func(t *testing.T) {
			streamsAre(t, true)
			_, repo := labCheckout(t)
			commitCheck(t, repo)
		}),
		probe("experiment/unknown-run", "experiment", "report").apart(inside),
		probe("experiment/agent-session", "experiment", "resume").apart(func(t *testing.T) { t.Setenv("ABCD_STAGE_ANYTHING", "1") }),
		probe("experiment/outside-a-terminal", "experiment", "resume").apart(func(t *testing.T) { streamsAre(t, false) }),
		probe("experiment/outside-checkout", "experiment", "resume").apart(outside),
		probe("experiment/unknown-run", "experiment", "resume").apart(inside),
	}
}
