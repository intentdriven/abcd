package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// iss-2612281624101979: the preview's semantic-receipts row says whether the
// sign-off of a cut may be asked, from the check `launch receipts` runs.

const (
	docsGate  = "docs-currency-reviewer"
	briefGate = "iss35-brief-surface-crosscheck"
)

// signOffRow is the detail of the preview's semantic-receipts row in r.
func signOffRow(t *testing.T, r *gittest.Repo) string {
	t.Helper()
	out, err := shipIn(t, r, "launch", "--dry-run", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("dry run: exit %d, %v\n%s", code, err, out)
	}
	var got struct {
		Gates []struct {
			Name, Status, Detail string
		} `json:"gates"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	for _, g := range got.Gates {
		if g.Name != "semantic-receipts" {
			continue
		}
		if g.Status != "host-run" {
			t.Errorf("status = %q, want host-run: the preview runs no review", g.Status)
		}
		return g.Detail
	}
	t.Fatalf("no semantic-receipts row:\n%s", out)
	return ""
}

// wantSignOff holds the row to one answer: the sign-off may be asked, or it
// waits and names exactly the reviews in owed.
func wantSignOff(t *testing.T, state string, r *gittest.Repo, owed ...string) {
	t.Helper()
	row := signOffRow(t, r)
	if len(owed) == 0 {
		if !strings.Contains(row, "sign-off may be asked") || strings.Contains(row, "waits") {
			t.Errorf("%s: want the sign-off may be asked, got %q", state, row)
		}
		return
	}
	if !strings.Contains(row, "sign-off waits") || strings.Contains(row, "may be asked") {
		t.Errorf("%s: want the sign-off waiting, got %q", state, row)
	}
	for _, gate := range []string{docsGate, briefGate} {
		want := false
		for _, o := range owed {
			want = want || o == gate
		}
		if got := strings.Contains(row, gate); got != want {
			t.Errorf("%s: row names %s = %v, want %v: %q", state, gate, got, want, row)
		}
	}
}

func TestPreviewSaysWhenTheSignOffMayBeAsked(t *testing.T) {
	r, _ := receiptsRepo(t)
	r.Write(".gitignore", ".abcd/.work.local/\n")
	r.Write(".abcd/config/artefact.json", `{"kind": "binary"}`+"\n")
	r.Commit("declare the artefact")
	roll := r.Git("rev-parse", "HEAD")
	receipt := func(commit, gate, verdict string) {
		r.Write(".abcd/work/reviews/"+commit+"/"+gate+".json", receiptJSON(gate, commit, verdict, gate))
	}

	wantSignOff(t, "no receipt", r, docsGate, briefGate)

	receipt(roll, docsGate, "HOLD")
	receipt(roll, briefGate, "PROMOTE")
	r.Commit("receipts, one holding")
	wantSignOff(t, "one receipt not PROMOTE", r, docsGate)

	receipt(roll, docsGate, "PROMOTE")
	r.Commit("receipts")
	wantSignOff(t, "both pass", r)

	// Only the docs-currency reviewer reads docs/.
	r.Write("docs/guide.md", "a correction\n")
	r.Commit("a correction after the reviews")
	fix := r.Git("rev-parse", "HEAD")
	wantSignOff(t, "a later commit changed what one review reads", r, docsGate)

	if out, err := shipIn(t, r, "launch", "receipts", "--carry", roll); exitCodeOf(err) != 1 {
		t.Fatalf("carry: %v\n%s", err, out)
	}
	r.Commit("carry the receipt the fix leaves standing")
	wantSignOff(t, "after a carry, one review still to read", r, docsGate)

	receipt(fix, docsGate, "PROMOTE")
	r.Commit("the fresh read")
	wantSignOff(t, "after a fresh read", r)

	// A tagged version is no roll awaiting a sign-off.
	r.Git("tag", "v1.0.0")
	row := signOffRow(t, r)
	for _, want := range []string{"sign-off waits", "v1.0.0 is already tagged"} {
		if !strings.Contains(row, want) {
			t.Errorf("after the tag: row does not say %q: %q", want, row)
		}
	}
	if strings.Contains(row, "may be asked") {
		t.Errorf("after the tag: %q", row)
	}
}
