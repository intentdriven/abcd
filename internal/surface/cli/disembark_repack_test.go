package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lifeboat"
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

// TestDisembarkPackRefusalShowsEveryFamily holds the printed refusal for a
// lifeboat where one family is large: the press release is still named.
func TestDisembarkPackRefusalShowsEveryFamily(t *testing.T) {
	repo := probeRepo(t)
	adr := filepath.Join(repo, ".abcd", "development", "decisions", "adrs", "0001-example.md")
	if err := os.MkdirAll(filepath.Dir(adr), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(adr, []byte("# 1. Example\n\n## Alternatives Considered\n\nOther things.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	dest := filepath.Join(t.TempDir(), "lifeboat")
	runCLI(t, "disembark", "pack", repo, dest)

	data, err := os.ReadFile(filepath.Join(dest, "graveyard", "abandoned.json"))
	if err != nil {
		t.Fatal(err)
	}
	var abandoned lifeboat.Abandoned
	if err := json.Unmarshal(data, &abandoned); err != nil || len(abandoned.Findings) == 0 {
		t.Fatalf("no finding to cite: %v", err)
	}
	var lessons []string
	for i := range 25 {
		lessons = append(lessons, fmt.Sprintf(`{"id":"les-%02d","lesson":"Not again.","confidence":"low","evidence":[%q]}`,
			i, abandoned.Findings[0].ID))
	}
	inputs := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(inputs, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	runCLI(t, "disembark", "graveyard", dest, "--lessons-json",
		write("lessons.json", `{"schema_version":1,"lessons":[`+strings.Join(lessons, ",")+`]}`))
	runCLI(t, "disembark", "press-release", dest, "--press-release-json",
		write("press.json", `{"schema_version":1,"mode":"delegated","prompt_version":"1.0.0",`+
			`"headline":"Demo","body":"A demo.","evidence":["rescue/spine.md"]}`))

	var stdout, stderr bytes.Buffer
	if code := runPack(t, &stdout, &stderr, "disembark", "pack", repo, dest); code != 2 {
		t.Fatalf("re-pack exit = %d, want 2: %s", code, stderr.String())
	}
	const want = "abcd: disembark pack: pack: the destination lifeboat holds delegated output that a re-pack " +
		"would discard, so nothing was written: press-release.json, press-release.md, " +
		"graveyard/low-confidence/ (25 files); pass --confirm to replace the lifeboat and lose them\n"
	if got := stderr.String(); got != want {
		t.Errorf("refusal\n got: %q\nwant: %q", got, want)
	}
	t.Logf("printed refusal: %s", stderr.String())
}
