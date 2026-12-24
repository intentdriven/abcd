package changelog

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/surface"
)

// iss-2611060809192132: only abcd's own tree writes a command snapshot, so a
// repository that never had one is one the surface guard is not armed in, and
// one that had it keeps the guard. The statuses are spelt out here because
// they are what a machine-readable front door emits.

const notArmed = SurfaceGuardStatus("not_armed")

// plainRepo is a released repository that keeps no command snapshot.
func plainRepo(t *testing.T) *fixtureRepo {
	t.Helper()
	r := newFixtureRepo(t)
	r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n## [0.4.0] - 2026-07-01\n\n### Added\n\n- the base.\n")
	r.commit("a release")
	r.git("tag", "v0.4.0")
	r.record(".abcd/work/issues/resolved/iss-1-thing.md", "iss-1", "fix")
	r.commit("resolve an issue")
	return r
}

// unreleasedRepo has never released: no tag, and no dated CHANGELOG heading.
func unreleasedRepo(t *testing.T) *fixtureRepo {
	t.Helper()
	r := newFixtureRepo(t)
	r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n")
	r.record(".abcd/work/issues/resolved/iss-1-thing.md", "iss-1", "fix")
	r.commit("the first work")
	return r
}

func mustGuard(t *testing.T, r *fixtureRepo) SurfaceGuard {
	t.Helper()
	got, err := GuardSurface(r.root, surface.NewSnapshot([]surface.Command{cmdOf("abcd")}, nil))
	if err != nil {
		t.Fatalf("GuardSurface: %v", err)
	}
	return got
}

func TestGuardSurfaceNotArmedWithNoSnapshotAnywhere(t *testing.T) {
	for name, build := range map[string]func(*testing.T) *fixtureRepo{
		"released": plainRepo, "never released": unreleasedRepo,
	} {
		t.Run(name, func(t *testing.T) {
			got := mustGuard(t, build(t))
			if got.Status != notArmed {
				t.Fatalf("Status = %q (%s), want %q", got.Status, got.Reason, notArmed)
			}
			for _, want := range []string{"no command snapshot is kept here", "was not checked", "impact each record declares decides the version"} {
				if !strings.Contains(got.Reason, want) {
					t.Errorf("Reason = %q, want it to say %q", got.Reason, want)
				}
			}
			if strings.Contains(got.Reason, "\n") {
				t.Errorf("Reason = %q, want one line", got.Reason)
			}
		})
	}
}

// A branch's edits reach the guard through HEAD and the working tree alone,
// and no such edit disarms it in a repository that had the snapshot at the
// anchor tag.
func TestGuardSurfaceNoBranchEditDisarmsIt(t *testing.T) {
	snap := surface.NewSnapshot([]surface.Command{cmdOf("abcd")}, nil)
	edits := map[string]func(*fixtureRepo){
		"snapshot removed": func(r *fixtureRepo) { r.remove(surface.SnapshotPath) },
		"snapshot and CHANGELOG headings removed": func(r *fixtureRepo) {
			r.remove(surface.SnapshotPath)
			r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n")
		},
		"snapshot moved aside": func(r *fixtureRepo) {
			r.git("mv", surface.SnapshotPath, surface.SnapshotPath+".old")
		},
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			r := guardRepo(t, snap, snap, "additive")
			edit(r)
			r.commit("edit on a branch")
			r.git("checkout", "-q", "-b", "work")
			if got := mustGuard(t, r); got.Status != SurfaceGuardRefused {
				t.Fatalf("Status = %q (%s), want refused", got.Status, got.Reason)
			}
		})
	}
}

// A release cut without the snapshot does not disarm a repository an earlier
// release kept one in.
func TestGuardSurfaceStaysArmedAfterAReleaseThatLostTheSnapshot(t *testing.T) {
	snap := surface.NewSnapshot([]surface.Command{cmdOf("abcd")}, nil)
	r := guardRepo(t, snap, snap, "additive")
	r.remove(surface.SnapshotPath)
	r.commit("the snapshot is gone")
	r.git("tag", "v0.4.1")

	got := mustGuard(t, r)
	if got.Status != SurfaceGuardRefused {
		t.Fatalf("Status = %q (%s), want refused: v0.4.0 carried the snapshot", got.Status, got.Reason)
	}
}

func TestDeriveFirstRelease(t *testing.T) {
	r := unreleasedRepo(t)
	d, err := Derive(r.root)
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if d.Refused {
		t.Fatalf("refused: %s %s", d.RefusalKind, d.RefusalReason)
	}
	if d.BaseTag != "" || d.NextTag != "v0.0.1" || len(d.Records.Added) != 1 {
		t.Errorf("BaseTag = %q, NextTag = %q, added = %d; want \"\", v0.0.1, 1", d.BaseTag, d.NextTag, len(d.Records.Added))
	}
}

// A checkout with no release tag that may have released keeps the refusal:
// counting from nothing there would publish every record ever written again.
func TestDeriveStillNeedsATagWhereAReleaseMayExist(t *testing.T) {
	cases := map[string]func(*fixtureRepo){
		"the CHANGELOG dates a release": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# Changelog\n\n## [0.3.0] - 2026-07-01\n")
			r.commit("a released history with its tags not fetched")
		},
		"the committed CHANGELOG dates a release, the working one does not": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# Changelog\n\n## [0.3.0] - 2026-07-01\n")
			r.commit("a released history")
			r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n")
		},
		"a tag of another shape": func(r *fixtureRepo) { r.git("tag", "1.2.0") },
		"a release heading spelt another way": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n## 1.2.0\n")
			r.commit("releases recorded without brackets")
		},
		"a release heading a level down": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n### [1.2.0] - 2026-05-01\n")
			r.commit("releases recorded a level down")
		},
		"a release heading a level up": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# 1.2.0\n\n## [Unreleased]\n")
			r.commit("releases recorded a level up")
		},
		"an underlined release heading": func(r *fixtureRepo) {
			r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n1.2.0 (May)\n-----------\n")
			r.commit("releases recorded under a line")
		},
		"a shallow clone": func(r *fixtureRepo) {
			r.write(".git/shallow", strings.TrimSpace(r.git("rev-parse", "HEAD"))+"\n")
		},
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			r := unreleasedRepo(t)
			edit(r)
			d, err := Derive(r.root)
			if err != nil {
				t.Fatalf("Derive: %v", err)
			}
			if !d.Refused || d.RefusalKind != RefusalNoReleaseTag {
				t.Fatalf("Refused = %v kind %q, want %q", d.Refused, d.RefusalKind, RefusalNoReleaseTag)
			}
		})
	}
}

// Before a first release every finding was captured in the cycle being cut,
// and a deferral needs a tag to name, so the refusal offers none.
func TestGuardFindingsBeforeTheFirstRelease(t *testing.T) {
	r := unreleasedRepo(t)
	r.write(".abcd/work/issues/open/iss-2-worse.md", "---\nid: iss-2\nseverity: major\n---\n\nbroken.\n")
	r.commit("capture a major finding")

	g, err := GuardFindings(r.root, "")
	if err != nil {
		t.Fatalf("GuardFindings: %v", err)
	}
	if g.Status == FindingGuardPassed || len(g.Unfixed) != 1 {
		t.Fatalf("Status = %q, unfixed = %v; want the major finding to block", g.Status, g.Unfixed)
	}
	if !strings.Contains(g.UnfixedReason(), "iss-2") || strings.Contains(g.UnfixedReason(), "deferred_after") {
		t.Errorf("reason = %q, want it to name iss-2 and offer no deferral", g.UnfixedReason())
	}
	if !strings.Contains(g.UnfixedReason(), "a first release takes no deferral") {
		t.Errorf("reason = %q, want it to say a first release takes no deferral", g.UnfixedReason())
	}

	// A deferral written anyway names no tag and is answered as such.
	r.write(".abcd/work/issues/open/iss-2-worse.md", "---\nid: iss-2\nseverity: major\n"+
		"deferred_after: v0.0.0\ndeferral_reason: \"later\"\n---\n\nbroken.\n")
	r.commit("try to defer it")
	g, err = GuardFindings(r.root, "")
	if err != nil {
		t.Fatalf("GuardFindings: %v", err)
	}
	reason := g.UnfixedReason()
	if !strings.Contains(reason, "! a first release takes no deferral") || strings.Contains(reason, "anchor") {
		t.Errorf("reason = %q, want the deferral answered as one a first release cannot take", reason)
	}
}

// With no tag of any name and no changelog to write into, the refusal says which
// copy is missing: writing a new file over a committed one, or for a project that
// has released, would talk it into a first release.
func TestDeriveWithNoTagAndNoChangelogAsksForOne(t *testing.T) {
	cases := map[string]struct {
		edit       func(*fixtureRepo)
		want, deny []string
	}{
		"none": {
			edit: func(r *fixtureRepo) {
				r.remove("CHANGELOG.md")
				r.commit("no changelog is kept")
			},
			want: []string{"## [Unreleased]",
				"if this project has released before, fetch its tags or tag that release's commit first"},
		},
		"written and not committed": {
			edit: func(r *fixtureRepo) {
				r.remove("CHANGELOG.md")
				r.commit("no changelog is kept")
				r.write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n")
			},
			want: []string{"written and not committed",
				"if this project has released before, fetch its tags or tag that release's commit first"},
			deny: []string{"there is no CHANGELOG.md"},
		},
		"committed, missing from the working tree": {
			edit: func(r *fixtureRepo) { r.remove("CHANGELOG.md") },
			want: []string{"git restore", " :/CHANGELOG.md"},
			deny: []string{"create it", "there is no CHANGELOG.md"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := unreleasedRepo(t)
			tc.edit(r)
			d, err := Derive(r.root)
			if err != nil {
				t.Fatalf("Derive: %v", err)
			}
			if !d.Refused || d.RefusalKind != RefusalKind("no-changelog") {
				t.Fatalf("Refused = %v kind %q, want no-changelog", d.Refused, d.RefusalKind)
			}
			for _, want := range tc.want {
				if !strings.Contains(d.RefusalReason, want) {
					t.Errorf("reason = %q, want it to say %q", d.RefusalReason, want)
				}
			}
			for _, deny := range append(tc.deny, "tag the commit") {
				if strings.Contains(d.RefusalReason, deny) {
					t.Errorf("reason = %q, want no %q", d.RefusalReason, deny)
				}
			}
		})
	}
	// The command is run from where a person may stand: a folder with a
	// changelog of its own, whose uncommitted words it must leave alone.
	t.Run("the command it names works from a sub-folder", func(t *testing.T) {
		r := unreleasedRepo(t)
		r.write("pkg/CHANGELOG.md", "# pkg\n")
		r.commit("a package with a changelog of its own")
		r.write("pkg/CHANGELOG.md", "# pkg\n\nnot yet committed\n")
		r.remove("CHANGELOG.md")
		d, err := Derive(r.root)
		if err != nil {
			t.Fatalf("Derive: %v", err)
		}
		named := regexp.MustCompile("`git (restore [^`]*)`").FindStringSubmatch(d.RefusalReason)
		if named == nil {
			t.Fatalf("reason = %q, want it to name a git restore", d.RefusalReason)
		}
		r.git(append([]string{"-C", "pkg"}, strings.Fields(named[1])...)...)
		if _, err := os.Stat(filepath.Join(r.root, "CHANGELOG.md")); err != nil {
			t.Errorf("the root changelog is not restored: %v", err)
		}
		got, err := os.ReadFile(filepath.Join(r.root, "pkg", "CHANGELOG.md"))
		if err != nil || !strings.Contains(string(got), "not yet committed") {
			t.Errorf("pkg/CHANGELOG.md = %q (%v), want its uncommitted words kept", got, err)
		}
	})
}
