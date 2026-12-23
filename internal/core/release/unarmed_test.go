package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/surface"
	"github.com/intentdriven/abcd/internal/gittest"
)

// smallRepo is a repository that is not abcd's own: a changelog, two resolved
// issues with an impact, no command snapshot and no brief (iss-2611060809192132).
// A tag of "" is a repository that has never released.
func smallRepo(t *testing.T, tag string) *gittest.Repo {
	t.Helper()
	r := gittest.NewRepo(t)
	log := "# Changelog\n\n## [Unreleased]\n"
	if tag != "" {
		log += "\n## [" + strings.TrimPrefix(tag, "v") + "] - 2026-07-01\n\n### Added\n\n- the base.\n"
	}
	r.Write("CHANGELOG.md", log)
	r.Write("README.md", "# widget\n")
	r.Commit("the base")
	if tag != "" {
		r.Git("tag", tag)
	}
	for _, id := range []string{"iss-1", "iss-2"} {
		r.Write(resolvedDir+id+"-thing.md", "---\nid: "+id+"\nimpact: fix\n---\n\n"+id+" was wrong.\n")
	}
	r.Commit("fix two things")
	return r
}

func TestEmitAndIngestInARepositoryWithNoSnapshot(t *testing.T) {
	for _, tc := range []struct{ name, tag, next string }{
		{"released before", "v0.4.0", "v0.4.1"},
		{"first release", "", "v0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := smallRepo(t, tc.tag)
			cut := emit(t, r)
			if !cut.Ready {
				t.Fatalf("cut refused: %+v", cut.Refusals)
			}
			if cut.NextTag != tc.next || cut.BaseTag != tc.tag {
				t.Errorf("cut %q -> %q, want %q -> %q", cut.BaseTag, cut.NextTag, tc.tag, tc.next)
			}
			if string(cut.Guard.Status) != "not_armed" {
				t.Errorf("guard = %q (%s), want not_armed", cut.Guard.Status, cut.Guard.Reason)
			}
			payload := `{"schema_version":2,"prompt_version":"1.0.0","next_tag":"` + tc.next + `",` +
				`"entries":[{"section":"Fixed","records":["iss-1","iss-2"],"text":"Two things work now."}],"press_release":null}`
			res, err := Ingest(r.Root(), liveSurface(), []byte(payload), time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatalf("Ingest: %v", err)
			}
			if !res.Written {
				t.Fatalf("nothing written: %+v", res.Cut.Refusals)
			}
			data, err := os.ReadFile(filepath.Join(r.Root(), "CHANGELOG.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "## ["+strings.TrimPrefix(tc.next, "v")+"] - 2026-12-23") {
				t.Errorf("the dated heading did not land:\n%s", data)
			}
		})
	}
}

// A snapshot on one side only is something removed or never committed.
func TestEmitRefusesASnapshotOnOneSideOnly(t *testing.T) {
	t.Run("missing at HEAD", func(t *testing.T) {
		r := releasedRepo(t)
		r.Remove(surface.SnapshotPath)
		r.Write(resolvedDir+"iss-1-thing.md", "---\nid: iss-1\nimpact: fix\n---\n\nwrong.\n")
		r.Commit("remove the snapshot")
		cut := emit(t, r)
		if cut.Ready || !contains(refusalKinds(cut), string(RefusalSurfaceGuard)) {
			t.Fatalf("Ready = %v, refusals = %v, want surface-guard", cut.Ready, refusalKinds(cut))
		}
	})
	t.Run("missing at the tag", func(t *testing.T) {
		r := smallRepo(t, "v0.4.0")
		writeSurface(t, r, liveSurface())
		r.Commit("add a snapshot after the release")
		cut := emit(t, r)
		if cut.Ready || !contains(refusalKinds(cut), string(RefusalSurfaceGuard)) {
			t.Fatalf("Ready = %v, refusals = %v, want surface-guard", cut.Ready, refusalKinds(cut))
		}
	})
}

// A cut with no CHANGELOG.md is refused where it is emitted, naming the file to
// write, rather than at the ingest after the prose is composed.
func TestEmitRefusesWithNoChangelogToWrite(t *testing.T) {
	for _, tc := range []struct{ name, tag string }{{"released before", "v0.4.0"}, {"never released", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			r := smallRepo(t, tc.tag)
			r.Remove("CHANGELOG.md")
			r.Commit("drop the changelog")
			cut := emit(t, r)
			if cut.Ready {
				t.Fatal("the cut reads ready with no CHANGELOG.md to write into")
			}
			if len(cut.Refusals) != 1 || string(cut.Refusals[0].Kind) != "no-changelog" ||
				!strings.Contains(cut.Refusals[0].Reason, "## [Unreleased]") {
				t.Errorf("refusals %+v, want one no-changelog naming the line to write", cut.Refusals)
			}
		})
	}
	t.Run("committed, missing from the working tree", func(t *testing.T) {
		r := smallRepo(t, "v0.4.0")
		r.Remove("CHANGELOG.md")
		cut := emit(t, r)
		if len(cut.Refusals) != 1 || !strings.Contains(cut.Refusals[0].Reason, "git restore") ||
			strings.Contains(cut.Refusals[0].Reason, "released before") {
			t.Errorf("refusals %+v, want one that says to restore the file and nothing of earlier releases", cut.Refusals)
		}
	})
}

// Another project's section says what was listed, and nothing of abcd's
// composer, which its readers have never heard of.
func TestAnotherProjectsSectionDoesNotNameTheComposer(t *testing.T) {
	r := smallRepo(t, "v0.4.0")
	payload := `{"schema_version":2,"prompt_version":"1.0.0","next_tag":"v0.4.1",` +
		`"entries":[{"section":"Fixed","records":["iss-1","iss-2"],"text":"Two things work now."}],"press_release":null}`
	res, err := Ingest(r.Root(), liveSurface(), []byte(payload), time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC))
	if err != nil || !res.Written {
		t.Fatalf("Ingest: %v (%+v)", err, res.Cut.Refusals)
	}
	log := readChangelog(t, r.Root())
	if !strings.Contains(log, "what was added and what was fixed") || strings.Contains(log, "composer") {
		t.Errorf("the section's notice:\n%s", log)
	}
}
