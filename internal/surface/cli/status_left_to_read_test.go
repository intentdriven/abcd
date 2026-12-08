package cli

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/claim"
)

// TestStatusSaysABranchTheIntakeCapLeftUnread holds branches_left_to_read and
// its text line at the command line (iss-2610161928586752): a status branch
// holding more new commits than one intake takes in is not read to its tip,
// and `abcd status` says so in --json as branches_left_to_read and in text as
// the "not read yet" line. The reader's own behaviour is proved in
// internal/core/claim (TestACapSpentElsewhereLeavesNoLastingDoubt); this test
// proves the surface carries what it counted.
//
// One `abcd status` takes in twice, once after its fetch (FetchStatus) and
// once as it reads (ReadStatus), so with the cap at one commit a branch of
// three new announcements is read two commits in and left one short. Each
// form reads from a clone of its own, because an intake reads on from where
// the last one stopped: a second run in the same clone would take in the
// rest and leave nothing to report.
func TestStatusSaysABranchTheIntakeCapLeftUnread(t *testing.T) {
	t.Cleanup(claim.IntakeCapForTest(1))
	w := newReserveWorld(t)
	octo := w.clone(t, "octo", octoMail)
	for _, item := range []string{"1012", "1013", "1014"} {
		if code, _, stderr := reserveRun(t, octo, "announce", "merging", item); code != 0 {
			t.Fatalf("announce %s: exit %d, %s", item, code, stderr)
		}
	}

	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	code, stdout, stderr := reserveRun(t, pat, "status", "--json")
	if code != 0 {
		t.Fatalf("status --json: exit %d, stderr %q", code, stderr)
	}
	var got struct {
		BranchesLeft *int `json:"branches_left_to_read"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("--json is not one JSON document: %v\n%s", err, stdout)
	}
	if got.BranchesLeft == nil || *got.BranchesLeft != 1 {
		t.Fatalf("status --json branches_left_to_read = %s; want 1, octo's branch left unread past the cap of 1\n%s", leftText(got.BranchesLeft), stdout)
	}

	rae := w.clone(t, "rae", "6+rae@users.noreply.github.com")
	code, stdout, stderr = reserveRun(t, rae, "status", "--list")
	if code != 0 {
		t.Fatalf("status: exit %d, stderr %q", code, stderr)
	}
	want := "\n  " + claim.BranchesLeftLine(1) + "\n"
	if !strings.Contains(stdout, want) {
		t.Fatalf("status:\n%s\nwant it to carry %q", stdout, want)
	}
	if !strings.Contains(want, "1 status branch not read yet: one read takes in at most 1 new commits") {
		t.Fatalf("the line %q does not name one branch and the cap of 1", want)
	}
}

// leftText is the field as read, or "absent" when --json carried none.
func leftText(n *int) string {
	if n == nil {
		return "absent"
	}
	return strconv.Itoa(*n)
}
