package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAnIngestRefusedOverItsDryRunIsNotBlamedOnTheVerdict: a passing re-audit
// whose ledger move has no dry run read whole is refused under the preview
// gate's code, with a next step that applies to an ingest
// (iss-2611281623098395).
func TestAnIngestRefusedOverItsDryRunIsNotBlamedOnTheVerdict(t *testing.T) {
	root, vp := conditionedRepo(t)
	raw, err := os.ReadFile(vp)
	if err != nil {
		t.Fatal(err)
	}
	// An undecided audit first, so an issue carries the owed check.
	undecided := writeVerdict(t, strings.NewReplacer(
		`"verdict": "MET"`, `"verdict": "INCONCLUSIVE"`,
		`{"MET": 1, "MET_WITH_CONCERNS": 0, "NOT_MET": 0, "INCONCLUSIVE": 0}`,
		`{"MET": 0, "MET_WITH_CONCERNS": 0, "NOT_MET": 0, "INCONCLUSIVE": 1}`).Replace(string(raw)))
	runCLI(t, "intent", "audit", "ingest", "--verdict-json", undecided)

	locked := filepath.Join(root, "docs", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	code, env, out := codedRefusal(t, "intent", "audit", "ingest", "--verdict-json", vp)
	if code != 2 || env.Code != "dry-run/required" {
		t.Fatalf("exit %d code %q, want 2 and dry-run/required:\n%s", code, env.Code, out)
	}
	if env.Next != "abcd intent audit ingest <same-arguments>" {
		t.Fatalf("the next step is the ingest again, which draws afresh: %q", env.Next)
	}
}
