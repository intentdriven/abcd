package cli

import (
	"strings"
	"testing"
)

// TestTheEmbargoTriageDryRunCountsWhatItWouldReplace: the text form of the dry
// run says how many spans the moved record would be written without.
func TestTheEmbargoTriageDryRunCountsWhatItWouldReplace(t *testing.T) {
	embargoSurfaceRepo(t)
	seedEmbargo(t)
	code, out, stderr := runEmbargo(t, "", "embargo", "triage", surfaceGHSA, "not-a-vulnerability", "--by", "Alice",
		"--reason", "documented in /Users/testperson/notes", "--dry-run") // abcd-lint:allow
	if code != 0 {
		t.Fatalf("triage dry run: exit %d, %s%s", code, stderr, out)
	}
	if !strings.Contains(out, "1 span(s) would be redacted") || strings.Contains(out, "testperson") {
		t.Errorf("the dry run does not say what would be replaced:\n%s", out)
	}
}
