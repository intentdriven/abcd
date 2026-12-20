package cli

import "testing"

// refusal_raisers_landreview_test.go — the probe for the code of `abcd land
// review` (TestRaisedByIsWhatTheVerbsRaise): outside a checkout, under a home
// of its own, the review is refused before anything is sent.

var _ = registerRaiserProbes("land-review", landReviewRaiserProbes)

func landReviewRaiserProbes(t *testing.T) []raiserProbe {
	return []raiserProbe{
		probe("land-review/refused", "land", "review", "vertex").apart(func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Chdir(t.TempDir())
		}),
	}
}
