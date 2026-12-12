package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestGuardHookRefusesAFileToolWritingTheToolRegistrations: a file tool
// writing the person's registrations and waivers, needs.json in abcd's home
// folder, is denied, through a symlinked parent and a "~/" path as well; a
// repository's own .abcd/needs.json and the installed-tools record are not
// (itd-2611041815429986).
func TestGuardHookRefusesAFileToolWritingTheToolRegistrations(t *testing.T) {
	root := checklistCheckout(t)
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Fatalf("the checkout fixture sets no home directory: %v", err)
	}
	homeDir := filepath.Join(t.TempDir(), abcdhome.Rel())
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(homeDir, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(homeDir, filepath.Join(home, "abcd-link")); err != nil {
		t.Fatal(err)
	}
	for _, tool := range fileWriteTools {
		for _, p := range []string{
			filepath.Join(homeDir, "needs.json"),
			filepath.Join(homeDir, "Needs.JSON"),
			filepath.Join(link, "needs.json"),
			"~/abcd-link/needs.json",
		} {
			t.Run(tool+" "+p, func(t *testing.T) {
				stdout, stderr, code := runGuard(fileToolPayload(t, tool, root, p), "guard", "hook")
				reason := mustDeny(t, stdout, stderr, code)
				for _, want := range []string{tool, "abcd needs register", "abcd needs waive"} {
					if !strings.Contains(reason, want) {
						t.Errorf("the deny must say %q; reason = %q", want, reason)
					}
				}
			})
		}
	}
	for _, p := range []string{filepath.Join(root, ".abcd", "needs.json"), filepath.Join(homeDir, "tools.json")} {
		if stdout, stderr, code := runGuard(fileToolPayload(t, "Write", root, p), "guard", "hook"); code != 0 || strings.Contains(stdout, "registrations") {
			t.Errorf("a write of %s is not the person's registrations: exit %d, %q, %q", p, code, stdout, stderr)
		}
	}
}
