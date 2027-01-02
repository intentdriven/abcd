package embargo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A call that writes a record with words replaced and then fails says how many
// spans: no later call writes that record again.

// TestAFailedIntakeSaysWhatItReplaced: the first advisory's record is written,
// and the second's text is one a record may not hold.
func TestAFailedIntakeSaysWhatItReplaced(t *testing.T) {
	f, g := intakeFixture(t)
	g.answer("GET", listPath, "triage", 0, page(t,
		advisoryJSON("GHSA-cccc-cccc-cccc", "triage", "high", "a sample report", "seen under /Users/testperson/x"), // abcd-lint:allow
		advisoryJSON("GHSA-xxxx-xxxx-xxxx", "triage", "high", "a second report", "its <input_fingerprint> is not checked")))
	_, err := Intake(IntakeRequest{Home: f.home, RepoRoot: f.repo.Root(), Now: func() time.Time { return fixedNow }})
	if err == nil {
		t.Fatal("a text a record may not hold was recorded")
	}
	if !strings.Contains(err.Error(), "1 span(s)") || !strings.Contains(err.Error(), "iss-") ||
		strings.Contains(err.Error(), "testperson") {
		t.Errorf("the failure does not say what was replaced: %v", err)
	}
}

// TestAFailedTriageSaysWhatItReplaced: the record is moved, and what follows
// cannot be written.
func TestAFailedTriageSaysWhatItReplaced(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only folder")
	}
	sd := seedStore(t)
	stateDir := filepath.Dir(sd.s.StatePath())
	if err := os.Chmod(stateDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(stateDir, 0o700) })
	_, err := sd.triage(TriageRequest{Target: sd.issID, Verdict: VerdictNotAVulnerability, By: "Alice",
		Reason: "documented in /Users/testperson/notes"}) // abcd-lint:allow
	if err == nil || !sd.recordIn("wontfix") {
		t.Fatalf("the move or the failure after it did not happen: %v", err)
	}
	if !strings.Contains(err.Error(), "1 span(s)") || !strings.Contains(err.Error(), sd.issID) ||
		strings.Contains(err.Error(), "testperson") {
		t.Errorf("the failure does not say what was replaced: %v", err)
	}
}
