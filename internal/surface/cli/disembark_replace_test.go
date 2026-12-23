package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDisembarkPackAsksBeforeReplacing: packing again over a lifeboat holding
// later work exits 2 naming it and both ways on; --replace goes on and reports
// what it removed (iss-2611040555097951).
func TestDisembarkPackAsksBeforeReplacing(t *testing.T) {
	repo := probeRepo(t)
	t.Setenv("HOME", t.TempDir())
	dest := filepath.Join(t.TempDir(), "lifeboat")
	runCLI(t, "disembark", "pack", repo, dest)
	runCLI(t, "disembark", "press-release", dest)

	out, err := runCLIErr(t, "disembark", "pack", repo, dest)
	var coded interface{ ExitCode() int }
	if !errors.As(err, &coded) || coded.ExitCode() != 2 {
		t.Fatalf("want exit 2, got %v\n%s", err, out)
	}
	for _, want := range []string{"press-release.json", "press-release.md", "--replace", "another folder"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if _, serr := os.Stat(filepath.Join(dest, "press-release.json")); serr != nil {
		t.Fatalf("the refused pack lost the press release: %v", serr)
	}

	var res struct {
		Removed []string `json:"removed"`
	}
	out = runCLI(t, "disembark", "pack", repo, dest, "--replace", "--json")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("pack --json is not a result: %v\n%s", err, out)
	}
	if got := strings.Join(res.Removed, " "); got != "press-release.json press-release.md" {
		t.Errorf("removed = %q, want the two press-release files", got)
	}
	if _, serr := os.Stat(filepath.Join(dest, "press-release.json")); !os.IsNotExist(serr) {
		t.Errorf("--replace kept the press release: %v", serr)
	}

	runCLI(t, "disembark", "press-release", dest)
	text := string(runCLI(t, "disembark", "pack", repo, dest, "--replace"))
	if !strings.Contains(text, "removed") || !strings.Contains(text, "press-release.md") {
		t.Errorf("the report does not name what it removed:\n%s", text)
	}
}
