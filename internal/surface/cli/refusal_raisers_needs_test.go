package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/needs"
)

// refusal_raisers_needs_test.go — the probes for the codes of `abcd needs`
// (TestRaisedByIsWhatTheVerbsRaise): each runs in a subtest of its own, under
// a home of its own, with or without a terminal.

var _ = registerRaiserProbes("needs", needsRaiserProbes)

// needsWorld readies a probe: a fixture home, a terminal or none, and the
// working directory dir makes, "" for a fresh directory outside any checkout.
func needsWorld(terminal bool, dir func(t *testing.T) string) func(t *testing.T) {
	return func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		old := needsTerminal
		needsTerminal = func() bool { return terminal }
		t.Cleanup(func() { needsTerminal = old })
		if dir == nil {
			t.Chdir(t.TempDir())
			return
		}
		t.Chdir(dir(t))
	}
}

// needsProbeRepo is a repository with one commit, and with the list given
// when list is not "".
func needsProbeRepo(list string) func(t *testing.T) string {
	return func(t *testing.T) string {
		repo := filepath.Join(t.TempDir(), "repo")
		gitInitAt(t, repo)
		gitCommitAt(t, repo, "first")
		if list != "" {
			if err := os.MkdirAll(filepath.Join(repo, ".abcd"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, needs.ListPath), []byte(list), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return repo
	}
}

// needsRaiserProbes returns one probe for each of the verb's refusals.
func needsRaiserProbes(t *testing.T) []raiserProbe {
	const listed = `{"schema_version": 1, "tools": [{"name": "make", "reason": "runs the gates"}]}`
	noCommit := func(t *testing.T) string {
		repo := filepath.Join(t.TempDir(), "empty")
		gitInitAt(t, repo)
		return repo
	}
	linkedHome := func(t *testing.T) {
		needsWorld(false, nil)(t)
		home := os.Getenv("HOME")
		p := filepath.Join(home, filepath.FromSlash(needs.HomeRel))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		other := filepath.Join(t.TempDir(), "needs.json")
		if err := os.WriteFile(other, []byte(`{"schema_version":1,"registrations":[],"waivers":[]}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(other, p); err != nil {
			t.Fatal(err)
		}
	}
	return []raiserProbe{
		probe("needs/person-only", "needs", "waive", "make").apart(needsWorld(false, needsProbeRepo(""))),
		probe("needs/outside-checkout", "needs", "waive", "make").apart(needsWorld(true, nil)),
		probe("needs/list-refused", "needs").apart(needsWorld(false, needsProbeRepo(`{"schema_version": 1, "tools": [`))),
		probe("needs/home-refused", "needs").apart(linkedHome),
		probe("needs/invalid-entry", "needs", "register", "bash", "/bin/bash").apart(needsWorld(true, nil)),
		probe("needs/already-listed", "needs", "add", "make", "--why", "runs the gates").apart(needsWorld(true, needsProbeRepo(listed))),
		probe("needs/not-registered", "needs", "add", "jq", "--why", "reads JSON").apart(needsWorld(true, needsProbeRepo(""))),
		probe("needs/refused-copy", "needs", "register", "make", "bin/make").apart(needsWorld(true, nil)),
		probe("needs/missing-root-commit", "needs", "waive", "make").apart(needsWorld(true, noCommit)),
	}
}
