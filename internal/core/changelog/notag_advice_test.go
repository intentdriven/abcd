package changelog

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/surface"
)

// iss-2612231314387684: what is finished before the first tag is never listed,
// so the advice printed where a tag is missing must not send a person to the
// commit they are on.
func TestNoTagRefusalSaysWhichCommitToTag(t *testing.T) {
	wants := []string{
		"tag the commit your last release was made from",
		"if nothing has been released yet, tag the commit before your first finished record",
		"v0.0.0",
		"not the commit you are on",
		"never listed",
	}
	untagged := func(t *testing.T) *fixtureRepo {
		r := newFixtureRepo(t)
		r.record(".abcd/development/intents/shipped/itd-1-first.md", "itd-1", "additive")
		r.commit("ship an intent")
		return r
	}
	reasons := map[string]func(*testing.T, *fixtureRepo) string{
		"derivation": func(t *testing.T, r *fixtureRepo) string {
			d, err := Derive(r.root)
			if err != nil {
				t.Fatalf("Derive: %v", err)
			}
			return d.RefusalReason
		},
		"surface guard": func(t *testing.T, r *fixtureRepo) string {
			current := surface.NewSnapshot([]surface.Command{cmdOf("abcd")}, nil)
			writeSurface(r, current)
			r.commit("keep a snapshot")
			g, err := GuardSurface(r.root, current)
			if err != nil {
				t.Fatalf("GuardSurface: %v", err)
			}
			return g.Reason
		},
	}
	for name, reason := range reasons {
		t.Run(name, func(t *testing.T) {
			r := untagged(t)
			got := reason(t, r)
			for _, want := range wants {
				if !strings.Contains(got, want) {
					t.Errorf("reason = %q, want it to say %q", got, want)
				}
			}
			if strings.Contains(got, "start with v") {
				t.Errorf("reason = %q, want no word on tag spelling where no such tag exists", got)
			}
		})
		t.Run(name+" beside tags without a v", func(t *testing.T) {
			r := untagged(t)
			r.git("tag", "1.10.0")
			r.git("tag", "1.4.0")
			r.git("tag", "backup")
			got := reason(t, r)
			for _, want := range []string{"only tags that start with v", "1.10.0"} {
				if !strings.Contains(got, want) {
					t.Errorf("reason = %q, want it to say %q", got, want)
				}
			}
		})
	}
}
