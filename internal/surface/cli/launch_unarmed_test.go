package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// iss-2611060809192132: `launch ship` and `launch --dry-run` in a managed
// repository that keeps no command snapshot, released before or not.

func managedRepo(t *testing.T, tag string) *gittest.Repo {
	t.Helper()
	r := newRepo(t)
	log := "# Changelog\n\n## [Unreleased]\n"
	if tag != "" {
		log += "\n## [0.4.0] - 2026-07-01\n\n### Added\n\n- the base.\n"
	}
	r.Write("CHANGELOG.md", log)
	r.Write(".abcd/config/artefact.json", `{"kind": "binary"}`+"\n")
	r.Write("main.go", "package main\n\nfunc main() {}\n")
	r.Commit("the base")
	if tag != "" {
		r.Git("tag", tag)
	}
	for _, id := range []string{"iss-1", "iss-2"} {
		r.Write(".abcd/work/issues/resolved/"+id+"-thing.md", "---\nid: "+id+"\nimpact: fix\n---\n\n"+id+" was wrong.\n")
	}
	r.Commit("fix two things")
	return r
}

func TestLaunchCutsWhereNoCommandSnapshotIsKept(t *testing.T) {
	for _, tc := range []struct{ name, tag, next string }{
		{"released before", "v0.4.0", "v0.4.1"},
		{"first release", "", "v0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := managedRepo(t, tc.tag)
			const line = "no command snapshot is kept here, so a change to a command surface was not checked"
			for _, args := range [][]string{{"launch", "ship"}, {"launch", "--dry-run", "--show", "cut"}} {
				out, err := shipIn(t, r, args...)
				if code := exitCodeOf(err); code != 0 {
					t.Fatalf("%v: exit = %d, want 0\n%s", args, code, out)
				}
				text := strings.Join(strings.Fields(string(out)), " ")
				for _, want := range []string{tc.next, "not armed", line} {
					if !strings.Contains(text, want) {
						t.Errorf("%v does not say %q:\n%s", args, want, out)
					}
				}
			}
			out, err := shipIn(t, r, "launch", "--dry-run")
			if err != nil {
				t.Fatalf("dry run: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), "Command changes not checked") {
				t.Errorf("the dry run's summary does not warn:\n%s", out)
			}
			// The findings are read for a first release too.
			if strings.Contains(string(out), "Cut blockers not read") {
				t.Errorf("the dry run did not read the cut blockers:\n%s", out)
			}

			payload := composedPayload(t, t.TempDir(), tc.next, "iss-1", "iss-2")
			out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload)
			if code := exitCodeOf(err); code != 0 {
				t.Fatalf("ingest: exit = %d, want 0\n%s\n%v", code, out, err)
			}
		})
	}
}
