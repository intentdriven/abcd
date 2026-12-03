package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
)

// TestLaunchReceiptsCarryMovesTheUnchangedGatesReceipt is
// iss-2612022218233502 at the front door: after a docs fix on top of the roll,
// the cross-check's receipt is carried to the fix and the docs review's is
// left, naming the page to read again; once that review records its receipt,
// the release job's gate admits the branch.
func TestLaunchReceiptsCarryMovesTheUnchangedGatesReceipt(t *testing.T) {
	r, roll := receiptsRepo(t)
	dir := ".abcd/work/reviews/" + roll + "/"
	r.Write(dir+"docs-currency-reviewer.json", receiptJSON("docs-currency-reviewer", roll, "PROMOTE", "docs-currency-reviewer"))
	r.Write(dir+"iss35-brief-surface-crosscheck.json",
		receiptJSON("iss35-brief-surface-crosscheck", roll, "PROMOTE", "iss35-brief-surface-crosscheck"))
	r.Write("docs/guide.md", "fixed\n")
	r.Git("add", "--", "docs/guide.md")
	r.Git("commit", "-q", "-m", "a docs fix a review asked for")
	head := r.Git("rev-parse", "HEAD")

	out, err := shipIn(t, r, "launch", "receipts", "--carry", roll)
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("exit = %d, want 1 (a gate was left)\n%s", code, out)
	}
	for _, want := range []string{"carried 1 of 2", "iss35-brief-surface-crosscheck: carried to .abcd/work/reviews/" + head,
		"docs-currency-reviewer: left:", "      docs/guide.md"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the carry does not say %q:\n%s", want, out)
		}
	}

	r.Write(".abcd/work/reviews/"+head+"/docs-currency-reviewer.json",
		receiptJSON("docs-currency-reviewer", head, "PROMOTE", "docs-currency-reviewer"))
	r.Remove(dir + "docs-currency-reviewer.json")
	r.Commit("receipts")
	out, err = shipIn(t, r, "launch", "receipts", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0 once every receipt names the fix\n%s", code, out)
	}
	var check lint.ReceiptCheck
	if err := json.Unmarshal(out, &check); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if !check.Pass || check.Commit != head {
		t.Errorf("want a pass keyed to the fix %s, got %+v", head, check)
	}

	if out, err := shipIn(t, r, "launch", "receipts", "--carry", "abc"); exitCodeOf(err) != 2 {
		t.Errorf("a sha that names no commit is exit 2, got %d\n%s", exitCodeOf(err), out)
	}
}
