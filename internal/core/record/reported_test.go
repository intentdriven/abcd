package record

import (
	"strings"
	"testing"
)

// A record whose reported_in the address rule refuses says so first, never with
// the value, and offers no next command (dcn-2612251330480581).
func TestDescribeIntentNamesAMalformedReportedIn(t *testing.T) {
	repo := t.TempDir()
	intentFixture(t, repo, "drafts", "itd-1", "bad-report",
		"---\nid: itd-1\nslug: bad-report\nspec_id: null\nkind: null\nreported_in: [\"jane@example.org\"]\n---\n\n# B\n")
	d, err := Describe(repo, "itd-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.NextMoves) == 0 || !strings.Contains(d.NextMoves[0], "reported_in") || !strings.Contains(d.NextMoves[0], "refuse") {
		t.Fatalf("the fault must be the first row: %v", d.NextMoves)
	}
	if d.NextCommand != "" {
		t.Errorf("a record the verbs refuse offers %q as its next command", d.NextCommand)
	}
	if strings.Contains(strings.Join(d.NextMoves, "\n"), "jane") {
		t.Errorf("a move repeats the value: %v", d.NextMoves)
	}
}

// A shipped record's audit is not refused, so a malformed field there names the
// fault and leaves the next command as it was.
func TestDescribeAShippedIntentKeepsItsNextCommandBesideAMalformedReportedIn(t *testing.T) {
	describe := func(extra string) Description {
		repo := t.TempDir()
		intentFixture(t, repo, "shipped", "itd-1", "done",
			"---\nid: itd-1\nslug: done\nspec_id: spc-1\nkind: standalone\nimpact: fix\n"+extra+"---\n\n# D\n\n## Acceptance Criteria\n\n- ok\n")
		d, err := Describe(repo, "itd-1")
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	sound, bad := describe(""), describe("reported_in: [\"jane@example.org\"]\n")
	if sound.NextCommand == "" {
		t.Fatalf("precondition: a shipped record owing an audit offers a command: %+v", sound)
	}
	if bad.NextCommand != sound.NextCommand {
		t.Errorf("NextCommand = %q, want %q", bad.NextCommand, sound.NextCommand)
	}
	first := bad.NextMoves[0]
	if !strings.Contains(first, "reported_in") || strings.Contains(first, "refuse the record") || strings.Contains(first, "jane") {
		t.Errorf("the fault alone is named: %q", first)
	}
}
