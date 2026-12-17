package decisions

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestReviewStoresTheVerdict is iss-2612162232239900: the review answers
// accept or keep, the answer is the mark's third line and reads back; a mark
// written before the verdict existed reads as accepted; Kept returns only the
// kept records among the ids it is given; a verdict outside the set, and a
// second answer, are refused with nothing written.
func TestReviewStoresTheVerdict(t *testing.T) {
	root := sharedTierRepo(t)
	kept, err := Record(root, "Lift the refusal of a runner route")
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := Record(root, "Let a role run on a paid route")
	if err != nil {
		t.Fatal(err)
	}
	older, err := Record(root, "Keep the reader strict")
	if err != nil {
		t.Fatal(err)
	}

	abs := filepath.Join(root, filepath.FromSlash(kept.Path))
	before, _ := os.ReadFile(abs)
	if _, err := Review(root, kept.ID, kept.Text, "Ada Example", "maybe", time.Now()); !errors.Is(err, ErrInvalidField) {
		t.Fatalf("Review with an unknown verdict = %v, want ErrInvalidField", err)
	}
	if after, _ := os.ReadFile(abs); string(after) != string(before) {
		t.Fatalf("a refused verdict wrote the record:\n%s", after)
	}

	k, err := Review(root, kept.ID, kept.Text, "Ada Example", VerdictKept, time.Now())
	if err != nil || k.Verdict != VerdictKept {
		t.Fatalf("Review keep = %+v, %v", k, err)
	}
	raw, _ := os.ReadFile(abs)
	if !strings.Contains(string(raw), "\nverdict: kept\n") {
		t.Errorf("the verdict line is not in the record:\n%s", raw)
	}
	if a, err := Review(root, accepted.ID, accepted.Text, "Ada Example", VerdictAccepted, time.Now()); err != nil || a.Verdict != VerdictAccepted {
		t.Fatalf("Review accepted = %+v, %v, want verdict accepted", a, err)
	}
	if _, err := Review(root, kept.ID, kept.Text, "Ada Example", VerdictAccepted, time.Now()); !errors.Is(err, ErrAlreadyReviewed) {
		t.Fatalf("a second answer = %v, want ErrAlreadyReviewed", err)
	}

	// A mark from before the verdict: two lines, no verdict.
	oabs := filepath.Join(root, filepath.FromSlash(older.Path))
	oraw, _ := os.ReadFile(oabs)
	marked := strings.Replace(string(oraw), "\n---\n", "\nreviewed_by: \"Ada Example\"\nreviewed_at: 2026-12-01T09:00:00Z\n---\n", 1)
	if err := os.WriteFile(oabs, []byte(marked), 0o644); err != nil {
		t.Fatal(err)
	}
	if o, err := Find(root, older.ID); err != nil || o.Verdict != VerdictAccepted {
		t.Fatalf("an older mark = %+v, %v, want it read as accepted", o, err)
	}

	got, err := Kept(root, []string{kept.ID, accepted.ID, older.ID, "dcn-2601010000000001"})
	if err != nil || len(got) != 1 || got[0].ID != kept.ID {
		t.Fatalf("Kept = %+v, %v, want %s alone", got, err, kept.ID)
	}
}

// TestCitedReadsIDsWhole: a cited id is read whole, each once, so a longer id
// never matches a shorter one.
func TestCitedReadsIDsWhole(t *testing.T) {
	got := Cited("see dcn-26121700000001 and dcn-2612170000000001 (kept), dcn-26121700000001 again")
	want := []string{"dcn-26121700000001", "dcn-2612170000000001"}
	if !slices.Equal(got, want) {
		t.Fatalf("Cited = %v, want %v", got, want)
	}
}
