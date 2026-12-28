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
		"pushing the tag starts a release only where the tagged commit carries a release workflow that a pushed tag starts and that does not refuse it",
	}
	untagged := func(t *testing.T) *fixtureRepo {
		r := newFixtureRepo(t)
		r.write("CHANGELOG.md", "# Changelog\n\n## [0.3.0] - 2026-07-01\n")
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
			// The guard reads its baseline from the tag, so the tagged commit
			// has to hold one.
			if name == "surface guard" && !strings.Contains(got, "must hold "+surface.SnapshotPath) {
				t.Errorf("reason = %q, want it to say the tagged commit must hold the snapshot", got)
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

// A shallow clone may not hold the tag that exists, so it is told to fetch, not
// to make one.
func TestNoTagRefusalInAShallowCloneSaysToFetch(t *testing.T) {
	r := unreleasedRepo(t)
	r.write(".git/shallow", strings.TrimSpace(r.git("rev-parse", "HEAD"))+"\n")
	d, err := Derive(r.root)
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if !strings.Contains(d.RefusalReason, "git fetch --unshallow --tags") || strings.Contains(d.RefusalReason, "tag the commit") {
		t.Errorf("reason = %q, want it to say to fetch and nothing of tagging", d.RefusalReason)
	}
}
