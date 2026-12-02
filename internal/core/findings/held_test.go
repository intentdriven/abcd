package findings

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// held_test.go — step 2 of spc-2611252115253843: the mark of what a session's
// stops were held for, one file for each session, and what a reading needs of
// the store and the records.

// TestTheHeldMarkIsOneFileForEachSession: absent, a mark reads as none and
// makes nothing; written, it is read back as written, one file for each
// session in held/, private to the account.
func TestTheHeldMarkIsOneFileForEachSession(t *testing.T) {
	s, home := newTestStore(t)
	h, err := s.Held("s1")
	if err != nil || len(h.Names) != 0 || h.Chain != 0 {
		t.Fatalf("an absent mark = %+v, %v; want none", h, err)
	}
	if got := filesIn(t, storeDir(home, "")); len(got) != 0 {
		t.Fatalf("reading an absent mark made %q", got)
	}
	want := Held{Names: []string{strings.Repeat("a", 64)}, Chain: 2, At: t0}
	if err := s.MarkHeld(bg, "s1", want); err != nil {
		t.Fatalf("MarkHeld: %v", err)
	}
	if err := s.MarkHeld(bg, "s2", Held{Chain: 1, At: t0}); err != nil {
		t.Fatalf("MarkHeld: %v", err)
	}
	got, err := s.Held("s1")
	if err != nil || !slices.Equal(got.Names, want.Names) || got.Chain != 2 {
		t.Fatalf("the mark read back = %+v, %v; want %+v", got, err, want)
	}
	files := filesIn(t, storeDir(home, "held"))
	if !slices.Equal(files, []string{"s1.json", "s2.json"}) {
		t.Errorf("held/ holds %q; want one file for each session", files)
	}
	fi, err := os.Stat(filepath.Join(storeDir(home, "held"), "s1.json"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the mark's file mode = %v, %v; want 0600", fi.Mode().Perm(), err)
	}
	// A session id the store cannot key a file on is refused, both ways.
	if err := s.MarkHeld(bg, "../x", Held{}); err == nil {
		t.Errorf("a mark for the session ../x was written")
	}
	if _, err := s.Held("a/b"); err == nil {
		t.Errorf("a mark for the session a/b was read")
	}
	// A loose file is refused, never read as a mark.
	if err := os.Chmod(filepath.Join(storeDir(home, "held"), "s2.json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Held("s2"); err == nil {
		t.Errorf("a loose mark was read")
	}
	// A mark names at most the entries the bounds allow.
	big := Held{}
	for range maxOpen + maxPrivate + 1 {
		big.Names = append(big.Names, strings.Repeat("b", 64))
	}
	if err := s.MarkHeld(bg, "s3", big); err == nil {
		t.Errorf("a mark past its bound was written")
	}
}

// TestAWordsEntryKeepsWhereItCameFrom: an entry the words alone made says so
// as stored, and an entry made otherwise does not.
func TestAWordsEntryKeepsWhereItCameFrom(t *testing.T) {
	s, _ := newTestStore(t)
	cheapRedactor(t)
	w := entry(KindLine, "s1", "a flaky test")
	w.Words = true
	mustPut(t, s, w)
	mustPut(t, s, entry(KindUntested, "s1", "the retry"))
	v := mustRead(t, s)
	byText := map[string]bool{}
	for _, e := range v.Open {
		byText[e.Text] = e.Words
	}
	if !byText["a flaky test"] || byText["the retry"] {
		t.Errorf("where each entry came from, as read back: %v", byText)
	}
}

// TestAWordsLineIsPassedByAnOpenRecord: the default branch decides, as for a
// claim: an open issue, an open spec, a draft or planned intent passes a
// line; a resolved issue, a closed spec or a shipped intent does not; a
// record the default branch lacks is looked for in the checkout.
func TestAWordsLineIsPassedByAnOpenRecord(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write(issues+"open/iss-2611250000000001-open.md", "x\n")
	repo.Write(issues+"resolved/iss-2611250000000002-resolved.md", "x\n")
	repo.Write(".abcd/development/specs/open/spc-2611250000000003-open.md", "x\n")
	repo.Write(".abcd/development/specs/closed/spc-2611250000000004-closed.md", "x\n")
	repo.Write(".abcd/development/intents/drafts/itd-2611250000000005-draft.md", "x\n")
	repo.Write(".abcd/development/intents/planned/itd-2611250000000006-planned.md", "x\n")
	repo.Write(".abcd/development/intents/shipped/itd-2611250000000007-shipped.md", "x\n")
	repo.Write(".abcd/work/decisions/dcn-2611250000000008-a-decision.md", "x\n")
	repo.Commit("records on main")
	repo.Git("checkout", "-q", "-b", "lane")
	repo.Write(issues+"open/iss-2611250000000009-open-here.md", "x\n")
	r := NewRecords(context.Background(), repo.Root())
	for id, want := range map[string]bool{
		"iss-2611250000000001": true, "iss-2611250000000002": false,
		"spc-2611250000000003": true, "spc-2611250000000004": false,
		"itd-2611250000000005": true, "itd-2611250000000006": true, "itd-2611250000000007": false,
		"dcn-2611250000000008": false, "iss-2611250000000009": true, "iss-2611250000000010": false,
	} {
		got, err := r.Passes(id)
		if err != nil || got != want {
			t.Errorf("Passes(%s) = %v, %v; want %v", id, got, err, want)
		}
	}
	// What a claim was answered by stays as it was.
	if got, _ := r.Answer(ActSettled, "itd-2611250000000006"); got.Holds || got.State != "an intent" {
		t.Errorf("a settled claim on an intent = %+v; want it refused as an intent", got)
	}
}
