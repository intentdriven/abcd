package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

const resweepLane = "0123456789abcdef0123456789abcdef01234567"

// resweepHome is a fresh home holding one transcript record and one idea
// verdict that carry the home path, with the working directory outside any
// checkout.
func resweepHome(t *testing.T) (home, record string) {
	t.Helper()
	home = filepath.Join(t.TempDir(), "dev-me")
	t.Setenv("HOME", home)
	t.Setenv(abcdhome.PersonHomeEnv, "")
	t.Setenv(abcdhome.StageHomeEnv, "")
	record = abcdhome.Path(home, "transcripts", resweepLane, "records", "20261101T000000.000000000Z-s1.md")
	for _, p := range []string{record, abcdhome.Path(home, "ideas", resweepLane, "2026-11-01-ideate-x.md")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("cd "+home+"/proj\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
	return home, record
}

// TestHistoryResweepNamesNoHome holds every form of the verb's output, the
// practice run and the rewrite, text and JSON, to tilde and store-relative
// names: the home it masks is never printed.
func TestHistoryResweepNamesNoHome(t *testing.T) {
	home, record := resweepHome(t)
	for _, args := range [][]string{
		{"history", "resweep"},
		{"history", "resweep", "--dry-run"},
		{"history", "resweep", "--json"},
		{"--json", "history", "resweep", "--dry-run"},
	} {
		stdout, stderr, err := runRecovery("", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s%s", args, err, stdout, stderr)
		}
		for _, sp := range fsutil.HomeSpellings(home) {
			if strings.Contains(stdout+stderr, sp) {
				t.Errorf("%v prints the home %q:\n%s%s", args, sp, stdout, stderr)
			}
		}
		if !strings.Contains(stdout, resweepLane+"/records/20261101T000000.000000000Z-s1.md") {
			t.Errorf("%v does not name the record it would rewrite:\n%s", args, stdout)
		}
	}
	if got, _ := os.ReadFile(record); !strings.Contains(string(got), home) {
		t.Fatalf("a practice run rewrote the record: %q", got)
	}
	stdout, stderr, err := runRecovery("", "history", "resweep", "--apply")
	if err != nil {
		t.Fatalf("--apply: %v\n%s%s", err, stdout, stderr)
	}
	for _, sp := range fsutil.HomeSpellings(home) {
		if strings.Contains(stdout+stderr, sp) {
			t.Errorf("--apply prints the home %q:\n%s%s", sp, stdout, stderr)
		}
	}
	if got, _ := os.ReadFile(record); strings.Contains(string(got), home) || !strings.Contains(string(got), "~/proj") {
		t.Errorf("--apply left the record %q", got)
	}
}

// TestHistoryResweepRefusesBothModes holds the two modes apart.
func TestHistoryResweepRefusesBothModes(t *testing.T) {
	_, record := resweepHome(t)
	before, _ := os.ReadFile(record)
	_, _, err := runRecovery("", "history", "resweep", "--dry-run", "--apply")
	if err == nil {
		t.Fatal("--dry-run with --apply was accepted")
	}
	if after, _ := os.ReadFile(record); string(after) != string(before) {
		t.Errorf("the refused call rewrote the record")
	}
}
