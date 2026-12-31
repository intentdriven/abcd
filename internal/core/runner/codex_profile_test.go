package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// TestCodexRefusalsNameTheProfileToProbe: the probe makes and rewrites the
// profile reviewer unless it is told another, so a refusal for another profile
// gives the command with that profile's name, and one for reviewer gives the
// command bare.
func TestCodexRefusalsNameTheProfileToProbe(t *testing.T) {
	for _, tc := range []struct{ profile, command string }{
		{"reviewer", "scripts/probe-codex.sh, in a source checkout of abcd"},
		{"work", "scripts/probe-codex.sh --profile 'work', in a source checkout of abcd"},
	} {
		home := t.TempDir()
		check := func() error {
			return checkCodexProfile(home, tc.profile, codexTestVersion, codexLeftovers)
		}
		refuses := func(why string, err error) {
			t.Helper()
			if err == nil || !strings.Contains(err.Error(), tc.command) {
				t.Errorf("%s, %s: %v, want %q", tc.profile, why, err, tc.command)
			}
		}

		refuses("no profiles folder", check())
		if _, err := renderCodexProfile(home, "another"); err != nil {
			t.Fatal(err)
		}
		refuses("no profile", check())
		dir, err := renderCodexProfile(home, tc.profile)
		if err != nil {
			t.Fatal(err)
		}
		config := filepath.Join(dir, codexConfigName)
		put(t, config, "changed")
		refuses("changed config.toml", check())
		if err := os.Remove(config); err != nil {
			t.Fatal(err)
		}
		refuses("no config.toml", check())

		if _, err := renderCodexProfile(home, tc.profile); err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(dir, codexSignInName), "{}")
		rig := newCodexRig(t, strings.Replace(codexMachine, `"profile":"reviewer"`, `"profile":"`+tc.profile+`"`, 1))
		signed, err := renderCodexProfile(rig.home, tc.profile)
		if err != nil {
			t.Fatal(err)
		}
		put(t, filepath.Join(signed, codexSignInName), "{}")
		rig.codex.computer.logs = fstest.MapFS{}
		if detail := rig.refused(t).Detail; !strings.Contains(detail, tc.command) {
			t.Errorf("%s, no probe log: %q, want %q", tc.profile, detail, tc.command)
		}
	}
}
