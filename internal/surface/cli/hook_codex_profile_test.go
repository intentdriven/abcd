package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestGuardHookRefusesAFileToolWritingACodexProfile: the profile the person
// signs Codex in to is the person's and abcd's to write; a file tool writing
// into it is denied, and a launch folder beside it is not
// (itd-2612090324132384).
func TestGuardHookRefusesAFileToolWritingACodexProfile(t *testing.T) {
	root := checklistCheckout(t)
	homeDir := filepath.Join(t.TempDir(), abcdhome.Rel())
	profile := filepath.Join(homeDir, "codex", "profiles", "reviewer")
	if err := os.MkdirAll(profile, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, tool := range fileWriteTools {
		stdout, stderr, code := runGuard(fileToolPayload(t, tool, root, filepath.Join(profile, "config.toml")), "guard", "hook")
		reason := mustDeny(t, stdout, stderr, code)
		for _, want := range []string{tool, "codex profile"} {
			if !strings.Contains(reason, want) {
				t.Errorf("the deny must say %q; reason = %q", want, reason)
			}
		}
	}
	other := filepath.Join(homeDir, "codex", "launches", "a", "answer")
	if stdout, stderr, code := runGuard(fileToolPayload(t, "Write", root, other), "guard", "hook"); code != 0 || strings.Contains(stdout, "codex profile") {
		t.Errorf("a write of %s is not into a profile: exit %d, %q, %q", other, code, stdout, stderr)
	}
}
