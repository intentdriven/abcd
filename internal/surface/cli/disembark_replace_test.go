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

// TestDisembarkPackNamesAFolderMovedAside: a pack stopped while replacing a
// lifeboat leaves it under another name, and the next one says so under its own
// refusal code rather than packing a new one beside it.
func TestDisembarkPackNamesAFolderMovedAside(t *testing.T) {
	repo := probeRepo(t)
	t.Setenv("HOME", t.TempDir())
	// A name the error boundary withholds, so the refusal cannot lean on it.
	dest := filepath.Join(t.TempDir(), "lifeboat2")
	runCLI(t, "disembark", "pack", repo, dest)
	if err := os.Rename(dest, dest+".abcd-prev-1"); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	code := Run([]string{"disembark", "pack", repo, dest, "--json"}, &stdout, &stderr)
	var env errorEnvelope
	if err := json.Unmarshal([]byte(stdout.String()), &env); err != nil || code != 2 {
		t.Fatalf("want a refusal at exit 2, got %d (%v):\n%s%s", code, err, stdout.String(), stderr.String())
	}
	if env.Code != "disembark/moved-aside" {
		t.Errorf("code = %q, want disembark/moved-aside", env.Code)
	}
	for _, want := range []string{"the folder beside <dest> whose name ends in .abcd-prev-1", "rename it to <dest>", "another folder"} {
		if !strings.Contains(env.Error, want) {
			t.Errorf("the refusal does not say %q: %s", want, env.Error)
		}
	}
	// Once the folder is renamed back, a pack with the flag would remove that
	// lifeboat's work, so no next step offers it.
	for where, got := range map[string]string{"error": env.Error, "next": env.Next, "hint": env.Hint} {
		if strings.Contains(got, "--replace") || strings.Contains(got, "not repeated here") {
			t.Errorf("the %s says %q", where, got)
		}
	}
	if env.Next != "abcd disembark pack <repo> <other-folder>" {
		t.Errorf("next = %q", env.Next)
	}
	if _, serr := os.Stat(dest); !os.IsNotExist(serr) {
		t.Errorf("the refused pack wrote the destination: %v", serr)
	}
}
