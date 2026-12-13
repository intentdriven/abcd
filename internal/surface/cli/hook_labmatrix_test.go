package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestGuardHookRefusesAFileToolWritingALabsMatrixRecords: a lab matrix run is
// recorded by the person's approval under the lab's state/matrix/ in abcd's
// home, so a file tool writing a record there is denied, through a symlinked
// parent and a "~/" path as well, and told to leave the approval to the
// person. A lab's other files, and a project's own state/matrix/, are not.
func TestGuardHookRefusesAFileToolWritingALabsMatrixRecords(t *testing.T) {
	root := checklistCheckout(t)
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("the checkout fixture sets no home directory: %v", err)
	}
	homeDir := filepath.Join(t.TempDir(), abcdhome.Rel())
	lab := filepath.Join(homeDir, "lab", strings.Repeat("ab", 20), "lab-261210101010-abcdef1")
	if err := os.MkdirAll(filepath.Join(lab, "state", "matrix"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(homeDir, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(homeDir, filepath.Join(home, "abcd-link")); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(homeDir, lab)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range fileWriteTools {
		for _, p := range []string{
			filepath.Join(lab, "state", "matrix", "mx-1", "run.json"),
			filepath.Join(lab, "State", "Matrix", "mx-1", "declaration.json"),
			filepath.Join(link, rel, "state", "matrix", "mx-1", "run.json"),
			"~/abcd-link/" + filepath.ToSlash(rel) + "/state/matrix/mx-1/run.json",
		} {
			t.Run(tool+" "+p, func(t *testing.T) {
				stdout, stderr, code := runGuard(fileToolPayload(t, tool, root, p), "guard", "hook")
				reason := mustDeny(t, stdout, stderr, code)
				for _, want := range []string{tool, "state/matrix/", "--approve"} {
					if !strings.Contains(reason, want) {
						t.Errorf("the deny must say %q; reason = %q", want, reason)
					}
				}
			})
		}
	}
	for _, p := range []string{
		filepath.Join(lab, "findings.md"),
		filepath.Join(root, "state", "matrix", "run.json"),
	} {
		if stdout, stderr, code := runGuard(fileToolPayload(t, "Write", root, p), "guard", "hook"); code != 0 || strings.Contains(stdout, "matrix records") {
			t.Errorf("a write of %s is not into a lab's matrix records: exit %d, %q, %q", p, code, stdout, stderr)
		}
	}
}
