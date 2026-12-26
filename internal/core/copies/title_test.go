package copies

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// What a title reports is the abcd actually running (iss-2612230851160720). A
// hook is handed a plugin root no matter which binary answers it, so the binary
// is asked what build it is; the copy marked as answering does not say.

// buildRunning is Sources for a hook answered by a build from source at a
// path of its own, with the user-scope plugin root handed to the hook.
func buildRunning(t *testing.T) (f *fixture, src Sources, build string) {
	t.Helper()
	f = newFixture(t)
	r := f.root("0.19.2")
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [{"scope": "user", "installPath": "` + r + `", "version": "0.19.2"}]}}`)
	build = filepath.Join(f.home, "build", "abcd")
	if err := os.MkdirAll(filepath.Dir(build), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeBinary(t, build, "a build from source")
	src = f.sources()
	src.AnswerRoot, src.Executable, src.RunningVersion = r, build, "dev"
	return f, src, build
}

func TestTheTitleNamesTheBuildRunningBesideAPluginRoot(t *testing.T) {
	const commit = "80eab323c000000080eab323c000000080eab323"
	for _, c := range []struct {
		name string
		set  func(src *Sources, build string)
		want string
	}{
		{"the dogfood build", func(s *Sources, b string) { s.DogfoodBuild, s.DogfoodCommit = b, commit }, " (dev 80eab323c000)"},
		{"the source build", func(s *Sources, b string) { s.SourceBuild, s.SourceCommit = b, commit }, " (dev 80eab323c000)"},
		{"the binary's own revision first", func(s *Sources, b string) {
			s.DogfoodBuild, s.DogfoodCommit = b, commit
			s.RunningRevision = "4360bef39482aaaa4360bef39482aaaa4360bef3"
		}, " (dev 4360bef39482)"},
		{"a build no source names", func(*Sources, string) {}, " (dev)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, src, build := buildRunning(t)
			c.set(&src, build)
			inv := Read(src)
			if got := TitleSuffix(inv); got != c.want {
				t.Fatalf("title suffix = %q, want %q", got, c.want)
			}
			// The plugin the host loaded is still the one answering.
			if a, ok := inv.Answering(); !ok || a.Kind != KindPluginUser {
				t.Fatalf("answering = %+v (found %v), want the user-scope plugin", a, ok)
			}
		})
	}
}

// TestAReadThatKnowsNothingOfTheRunningBinaryNamesTheCopy: with no version, no
// revision and no build matched, the title names the copy answering.
func TestAReadThatKnowsNothingOfTheRunningBinaryNamesTheCopy(t *testing.T) {
	_, src, _ := buildRunning(t)
	src.RunningVersion = ""
	if got := TitleSuffix(Read(src)); got != " (v0.19.2)" {
		t.Fatalf("title suffix = %q, want the answering copy's", got)
	}
}

// The title names the running binary's release (iss-2612230851171675): a
// plugin's binary can be another release than its manifest names.

// releaseRunning is a hook answered by the user-scope root's own binary,
// stamped running, where the root's manifest names manifest and a
// project-scope copy stands at other.
func releaseRunning(t *testing.T, manifest, running, other string) Sources {
	t.Helper()
	f := newFixture(t)
	r, o := f.root(manifest), f.root(other)
	f.record(`{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + r + `", "version": "` + manifest + `"},
 {"scope": "project", "projectPath": "` + f.project + `", "installPath": "` + o + `", "version": "` + other + `"}]}}`)
	bin := filepath.Join(r, "abcd")
	fakeBinary(t, bin, "the root's binary")
	src := f.sources()
	src.AnswerRoot, src.Executable, src.RunningVersion = r, bin, running
	return src
}

func TestTheTitleNamesTheRunningRelease(t *testing.T) {
	for _, c := range []struct {
		name                     string
		manifest, running, other string
		want                     string
	}{
		{"a binary newer than its manifest, held by another copy", "0.19.0", "v0.19.2", "0.19.2", " (v0.19.2)"},
		{"a binary newer than every manifest", "0.19.0", "v0.19.2", "0.19.0", " (v0.19.2)"},
		{"a binary older than the newest copy", "0.19.2", "v0.19.0", "0.19.2", " (v0.19.0, outdated)"},
		{"a binary older than its manifest, the others agreeing", "0.19.0", "v0.18.1", "0.19.0", " (v0.18.1, outdated)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			inv := Read(releaseRunning(t, c.manifest, c.running, c.other))
			if got := TitleSuffix(inv); got != c.want {
				t.Fatalf("title suffix = %q, want %q", got, c.want)
			}
		})
	}
}

func TestTheTitleNamesTheReleaseOfAPluginLoadedFromItsFolder(t *testing.T) {
	f := newFixture(t)
	f.split4Dec()
	byPath := filepath.Join(f.home, "plugin-dir")
	if err := os.MkdirAll(filepath.Join(byPath, ".claude-plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(byPath, ".claude-plugin", "plugin.json"), []byte(`{"name":"abcd","version":"0.19.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	src := f.sources()
	src.AnswerRoot, src.RunningVersion = byPath, "v0.19.2"
	if got := TitleSuffix(Read(src)); got != " (v0.19.2)" {
		t.Fatalf("title suffix = %q, want the running binary's release", got)
	}
}

// TestTheRunningBinaryChangesOnlyTheTitle: the start line is the same for a
// running binary of either release, and the inventory's JSON carries no
// running key.
func TestTheRunningBinaryChangesOnlyTheTitle(t *testing.T) {
	read := func(running string) Inventory {
		return Read(releaseRunning(t, "0.19.0", running, "0.19.2"))
	}
	older, newer := read("v0.19.0"), read("v0.19.2")
	lineA, lineB := StartLine(older, Held{}, time.Time{}), StartLine(newer, Held{}, time.Time{})
	if lineA != lineB || lineA == "" {
		t.Fatalf("start line = %q and %q, want one non-empty line", lineA, lineB)
	}
	raw, err := json.Marshal(newer)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(bytes.ToLower(raw), []byte(`"running":`)) {
		t.Fatalf("the JSON carries the running binary:\n%s", raw)
	}
}
