package copies

import (
	"os"
	"path/filepath"
	"testing"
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
