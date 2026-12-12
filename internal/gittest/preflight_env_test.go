package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// inheritedBase is the variable a drive exports, named here as the script reads it.
const inheritedBase = "ABCD_RECORDS_ONLY_BASE"

// TestEnvCarriesNoInheritedRecordsOnlyBase (iss-2612100549034514): a drive's
// preflight exports ABCD_RECORDS_ONLY_BASE, origin's tip, to every step, and a
// fixture holds no such commit. The environment a fixture's commands run under
// leaves it out, so the classifier a test runs there reads the fixture's own
// origin, and a test that means a base passes its own after Env.
func TestEnvCarriesNoInheritedRecordsOnlyBase(t *testing.T) {
	t.Setenv(inheritedBase, strings.Repeat("deadbeef", 5))
	for _, kv := range Env(t) {
		if strings.HasPrefix(kv, inheritedBase+"=") {
			t.Fatalf("Env carries the inherited %s", kv)
		}
	}
	r := NewRepo(t)
	for _, kv := range r.Env() {
		if strings.HasPrefix(kv, inheritedBase+"=") {
			t.Fatalf("a Repo's Env carries the inherited %s", kv)
		}
	}
	if os.Getenv(inheritedBase) == "" {
		t.Fatal("Env changed the test process's own environment")
	}
	// What a command run under Env sees: the variable unset, not merely empty.
	script := filepath.Join(t.TempDir(), "probe.sh")
	if err := os.WriteFile(script, []byte("echo \"${"+inheritedBase+"-unset}\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Env = Env(t)
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != "unset" {
		t.Fatalf("a command under Env sees %s as %q (%v), want it unset", inheritedBase, out, err)
	}
}
