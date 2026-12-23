package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDisembarkPackRefusesToDiscardDelegatedOutput holds iss-2611040555097951 at
// the surface: a re-pack over a lifeboat a host payload was ingested into exits
// 2, names what it would lose and the flag that allows it, and writes nothing;
// with the flag it replaces the lifeboat; and a re-pack with nothing of the kind
// needs no flag.
func TestDisembarkPackRefusesToDiscardDelegatedOutput(t *testing.T) {
	repo := probeRepo(t)
	t.Setenv("HOME", t.TempDir())
	dest := filepath.Join(t.TempDir(), "lifeboat")
	runCLI(t, "disembark", "pack", repo, dest)
	runCLI(t, "disembark", "pack", repo, dest) // nothing to lose: no flag

	payload := filepath.Join(t.TempDir(), "press.json")
	if err := os.WriteFile(payload, []byte(`{"schema_version":1,"mode":"delegated","prompt_version":"1.0.0",`+
		`"headline":"Demo","body":"A demo.","evidence":["rescue/spine.md"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runCLI(t, "disembark", "press-release", dest, "--press-release-json", payload)
	before := dirFingerprint(t, filepath.Dir(dest))

	var stdout, stderr bytes.Buffer
	if code := runPack(t, &stdout, &stderr, "disembark", "pack", repo, dest); code != 2 {
		t.Fatalf("re-pack exit = %d, want 2\nstdout: %s\nstderr: %s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{"press-release.json", "press-release.md", "--confirm", "nothing was written"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("refusal does not say %q: %s", want, stderr.String())
		}
	}
	if dirFingerprint(t, filepath.Dir(dest)) != before {
		t.Error("a refused re-pack changed the destination or its parent")
	}

	runCLI(t, "disembark", "pack", repo, dest, "--confirm")
	if _, err := os.Lstat(filepath.Join(dest, "press-release.json")); !os.IsNotExist(err) {
		t.Errorf("the confirmed re-pack did not replace the lifeboat: %v", err)
	}
}
