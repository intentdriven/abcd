package recordid

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// seedRecords lays out a miniature record tree: the four id-bearing families in
// their canonical homes, each with a bucket level, so the resolver is exercised
// against the shape a real repository has.
func seedRecords(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := []string{
		".abcd/development/intents/drafts/itd-7-a-draft.md",
		".abcd/development/intents/planned/itd-104-the-ideate-gate.md",
		".abcd/development/intents/shipped/itd-88.md",
		".abcd/development/specs/open/spc-18-ideate.md",
		".abcd/development/specs/closed/spc-6-issue-capture.md",
		".abcd/work/issues/open/iss-146-a-guard.md",
		".abcd/work/issues/resolved/iss-32-consolidation.md",
		".abcd/development/decisions/adrs/0001-three-layer-mental-model.md",
		".abcd/development/decisions/adrs/0037-release-workflow.md",
	}
	for _, rel := range files {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("# record\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TestResolverFindsEveryFamily proves one resolver recognises all four cited
// families — including an ADR, whose id lives in the NNNN- filename prefix and
// not in the id grammar the filename uses.
func TestResolverFindsEveryFamily(t *testing.T) {
	root := seedRecords(t)
	r, err := NewResolver(root)
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}
	want := map[string]string{
		"itd-7":   ".abcd/development/intents/drafts/itd-7-a-draft.md",
		"itd-104": ".abcd/development/intents/planned/itd-104-the-ideate-gate.md",
		"itd-88":  ".abcd/development/intents/shipped/itd-88.md",
		"spc-18":  ".abcd/development/specs/open/spc-18-ideate.md",
		"spc-6":   ".abcd/development/specs/closed/spc-6-issue-capture.md",
		"iss-146": ".abcd/work/issues/open/iss-146-a-guard.md",
		"iss-32":  ".abcd/work/issues/resolved/iss-32-consolidation.md",
		"adr-1":   ".abcd/development/decisions/adrs/0001-three-layer-mental-model.md",
		"adr-37":  ".abcd/development/decisions/adrs/0037-release-workflow.md",
	}
	for id, path := range want {
		got, ok, err := r.Lookup(id)
		if err != nil || !ok {
			t.Errorf("Lookup(%q): not resolved (%v)", id, err)
			continue
		}
		if got != path {
			t.Errorf("Lookup(%q) = %q, want %q", id, got, path)
		}
	}
}

// TestResolverRejectsAbsentAndMalformed proves an id that names no record does
// not resolve, and that a well-formed-but-absent id is reported the same way as
// a malformed one — the caller decides what to do with either.
func TestResolverRejectsAbsentAndMalformed(t *testing.T) {
	root := seedRecords(t)
	r, err := NewResolver(root)
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}
	for _, id := range []string{"itd-9999", "adr-2", "spc-1", "iss-1", "itd-0007", "", "itd", "ITD-7", "itd-7-a-draft"} {
		if path, ok, _ := r.Lookup(id); ok {
			t.Errorf("Lookup(%q) resolved to %q; want unresolved", id, path)
		}
	}
}

// TestResolverEmptyRepo proves a repository with no record tree at all is not an
// error: there are simply no ids to resolve.
func TestResolverEmptyRepo(t *testing.T) {
	r, err := NewResolver(t.TempDir())
	if err != nil {
		t.Fatalf("NewResolver over an empty repo: %v", err)
	}
	if n := r.Len(); n != 0 {
		t.Errorf("Len() = %d over an empty repo, want 0", n)
	}
}

// TestResolverReadsPastTwentyThousandRecords: a record that has only grown is
// read whole (iss-2612231845443500). The files are spread over two families,
// because the scan's budget is one for all of them, and every number has five
// digits, so the last id is also the last file read.
func TestResolverReadsPastTwentyThousandRecords(t *testing.T) {
	root := t.TempDir()
	const intents, issues = 10_000, 10_001
	seed := func(relDir, prefix string, n int) {
		t.Helper()
		dir := filepath.Join(root, filepath.FromSlash(relDir))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for i := range n {
			name := prefix + "-" + strconv.Itoa(10_000+i) + "-x.md"
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed(".abcd/development/intents/shipped", "itd", intents)
	seed(IssuesRelDir+"/resolved", "iss", issues)

	r, err := NewResolver(root)
	if err != nil {
		t.Fatalf("NewResolver over %d records: %v", intents+issues, err)
	}
	if n := r.Len(); n != intents+issues {
		t.Errorf("Len() = %d, want %d", n, intents+issues)
	}
	want := IssuesRelDir + "/resolved/iss-20000-x.md"
	if got, ok, err := r.Lookup("iss-20000"); err != nil || !ok || got != want {
		t.Errorf("Lookup(iss-20000) = %q, %v, %v; want %q", got, ok, err, want)
	}
}

// TestResolverRefusesPastItsLimit: each reader refuses a record one entry past
// the limit and reads one exactly at it, and the refusal says that the limit is
// abcd's own, so nobody goes looking for a broken record
// (iss-2612231845443500). The scan can run out in two places, in a family's
// root and in a bucket below it, and the listing in a third.
func TestResolverRefusesPastItsLimit(t *testing.T) {
	scan := func(paths ...string) func(*testing.T, int) (*Resolver, error) {
		return func(t *testing.T, limit int) (*Resolver, error) {
			t.Helper()
			root := t.TempDir()
			for _, rel := range paths {
				abs := filepath.Join(root, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(abs, nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			return newResolver(root, limit)
		}
	}
	for _, tc := range []struct {
		name    string
		entries int // what the reader counts: a scan counts the bucket too
		ids     int
		read    func(*testing.T, int) (*Resolver, error)
	}{
		{"the scan, in a family root", 3, 3, scan(
			DecisionsRelDir+"/dcn-1-a.md", DecisionsRelDir+"/dcn-2-b.md", DecisionsRelDir+"/dcn-3-c.md")},
		{"the scan, in a bucket", 3, 2, scan(
			IssuesRelDir+"/open/iss-1-a.md", IssuesRelDir+"/open/iss-2-b.md")},
		{"the listing", 3, 3, func(_ *testing.T, limit int) (*Resolver, error) {
			return newResolverFromPaths([]string{
				IssuesRelDir + "/open/iss-1-a.md", IssuesRelDir + "/open/iss-2-b.md", DecisionsRelDir + "/dcn-1-a.md"}, limit)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := tc.read(t, tc.entries)
			if err != nil {
				t.Fatalf("at the limit: %v", err)
			}
			if n := r.Len(); n != tc.ids {
				t.Errorf("at the limit: Len() = %d, want %d", n, tc.ids)
			}
			limit := tc.entries - 1
			_, err = tc.read(t, limit)
			if err == nil {
				t.Fatal("one entry past the limit: no refusal")
			}
			for _, want := range []string{
				"more than " + strconv.Itoa(limit) + " record files", "abcd's own limit", "not a fault in a record"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the refusal must say %q: %v", want, err)
				}
			}
		})
	}
}

// TestResolverIgnoresSymlinkedEntries proves the scan never follows a symlink,
// so a planted link cannot make a record appear to exist (nor make the scan walk
// out of the repository).
func TestResolverIgnoresSymlinkedEntries(t *testing.T) {
	root := seedRecords(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "itd-500-planted.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, ".abcd/development/intents/drafts/itd-500-planted.md")
	if err := os.Symlink(filepath.Join(outside, "itd-500-planted.md"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	dirLink := filepath.Join(root, ".abcd/development/intents/elsewhere")
	if err := os.Symlink(outside, dirLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	r, err := NewResolver(root)
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}
	if path, ok, _ := r.Lookup("itd-500"); ok {
		t.Errorf("a symlinked record resolved to %q; want unresolved", path)
	}
}

// TestCitedIDReGrammar pins the cited-id grammar: the five id-bearing families,
// bare decimal N, nothing else.
func TestCitedIDReGrammar(t *testing.T) {
	for _, ok := range []string{"itd-1", "iss-146", "spc-18", "adr-37", "dcn-2610141200001234"} {
		if !CitedIDRe.MatchString(ok) {
			t.Errorf("CitedIDRe rejected %q", ok)
		}
	}
	for _, bad := range []string{"ITD-1", "itd_1", "itd-", "itd-1-slug", "prn-1", "fnd-1", "../itd-1", "itd-1 "} {
		if CitedIDRe.MatchString(bad) {
			t.Errorf("CitedIDRe accepted %q", bad)
		}
	}
}

// TestResolverAdmitsBothADRVintages is the 2026-09-01 ruling at the read side:
// the ADR store now holds two id vintages side by side — the hand-numbered
// ordinals 0001–0058, which keep their ids and filenames, and the minted
// timestamp form — and one resolver answers for both. Nothing here parses the
// filename as anything but a run of digits, so a 4-digit name and a 16-digit
// one are judged on the same axis.
func TestResolverAdmitsBothADRVintages(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{
		".abcd/development/decisions/adrs/0058-a-reading-is-commissioned.md",
		".abcd/development/decisions/adrs/2609012206053814-adrs-mint-timestamp-ids.md",
	} {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("# record\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := NewResolver(root)
	if err != nil {
		t.Fatalf("NewResolver: %v", err)
	}
	for id, want := range map[string]string{
		"adr-58":               ".abcd/development/decisions/adrs/0058-a-reading-is-commissioned.md",
		"adr-2609012206053814": ".abcd/development/decisions/adrs/2609012206053814-adrs-mint-timestamp-ids.md",
	} {
		got, ok, err := r.Lookup(id)
		if err != nil || !ok {
			t.Errorf("%s did not resolve (%v)", id, err)
			continue
		}
		if got != want {
			t.Errorf("%s resolved to %q, want %q", id, got, want)
		}
	}
	// The cited-id grammar every ingest boundary bounds a citation with must
	// admit the minted spelling too, or a cite of a fresh decision is refused
	// before it is ever looked up.
	if !CitedIDRe.MatchString("adr-2609012206053814") {
		t.Error("CitedIDRe refuses a minted ADR id")
	}
}

// TestADRFileIDIsTheOneDerivation pins the shared ADR filename→id derivation:
// the ordinal's padding is trimmed, the stamp is passed through, and a name that
// is not an ADR record yields nothing. It is exported because the mint's
// presence check and the read-side resolver must judge exactly the same files.
func TestADRFileIDIsTheOneDerivation(t *testing.T) {
	cases := map[string]string{
		"0001-three-layer-mental-model.md":            "adr-1",
		"0058-a-reading-is-commissioned.md":           "adr-58",
		"2609012206053814-adrs-mint-timestamp-ids.md": "adr-2609012206053814",
		"README.md":    "",
		"0000-zero.md": "",
		"adr-58-x.md":  "",
		"0058-a-slug":  "",
	}
	for name, want := range cases {
		if got := ADRFileID(name); got != want {
			t.Errorf("ADRFileID(%q) = %q, want %q", name, got, want)
		}
	}
}

// TestLookupOneReadsOnlyTheIdsFamily: resolving one id reads that id's family
// store alone, so a fault in another family's store is not this lookup's
// refusal, while a fault in its own still is.
func TestLookupOneReadsOnlyTheIdsFamily(t *testing.T) {
	root := t.TempDir()
	mk := func(rel string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk(".abcd/development/intents/shipped/itd-7-a-delivery.md")
	mk(".abcd/development/specs/open/spc-3-a-spec.md")
	specs := filepath.Join(root, ".abcd", "development", "specs")
	if err := os.Chmod(specs, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(specs, 0o755) })
	if _, err := os.ReadDir(specs); err == nil {
		t.Skip("the store stays readable at mode 000 (running as root)")
	}
	if _, err := NewResolver(root); err == nil {
		t.Fatal("fixture: the full resolver must fail on the unreadable spec store")
	}
	rel, ok, err := LookupOne(root, "itd-7")
	if err != nil || !ok || rel != ".abcd/development/intents/shipped/itd-7-a-delivery.md" {
		t.Fatalf("LookupOne(itd-7) = %q %v %v", rel, ok, err)
	}
	if _, ok, err := LookupOne(root, "itd-8"); err != nil || ok {
		t.Errorf("an absent intent: ok=%v err=%v", ok, err)
	}
	if _, _, err := LookupOne(root, "spc-3"); err == nil {
		t.Error("a fault in the id's own family store must still refuse")
	}
	for _, id := range []string{"", "itd", "rdi-1", "../x"} {
		if _, ok, err := LookupOne(root, id); ok || err != nil {
			t.Errorf("LookupOne(%q) = %v %v, want an id outside every family to resolve to nothing", id, ok, err)
		}
	}
}

// TestIssuesLedgerRootIsSpelledOnce: the issue ledger's repo-relative root is
// the one constant IssuesRelDir, and no other non-test source under internal/
// spells it as a literal, so a move of the ledger is one edit.
func TestIssuesLedgerRootIsSpelledOnce(t *testing.T) {
	if IssuesRelDir != ".abcd/work/issues" {
		t.Fatalf("IssuesRelDir = %q", IssuesRelDir)
	}
	literal := `"` + IssuesRelDir + `"`
	internalRoot := filepath.Join("..", "..")
	var spelled []string
	err := filepath.WalkDir(internalRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), literal) && filepath.ToSlash(p) != "../../core/recordid/resolve.go" {
			spelled = append(spelled, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(spelled) != 0 {
		t.Errorf("the ledger root is spelled as a literal outside recordid.IssuesRelDir in %v", spelled)
	}
}

// TestLookupRefusesTwoFilesClaimingOneID: when two files in one family answer
// to one id, the lookup that names a file REFUSES, naming both, rather than
// keeping whichever sorts first. First-wins let a second ADR `0037-a.md` settle
// every reader that asked for adr-37 while `0037-x.md` said otherwise. The
// existence question is unaffected: the id does name a record, and the
// duplicate itself is record-lint's uniqueness finding.
func TestLookupRefusesTwoFilesClaimingOneID(t *testing.T) {
	for _, tc := range []struct {
		id    string
		files []string
	}{
		{"adr-37", []string{
			".abcd/development/decisions/adrs/0037-a.md",
			".abcd/development/decisions/adrs/0037-x.md",
		}},
		{"adr-2609012206053814", []string{
			".abcd/development/decisions/adrs/02609012206053814-padded.md",
			".abcd/development/decisions/adrs/2609012206053814-minted.md",
		}},
		{"itd-7", []string{
			".abcd/development/intents/planned/itd-7-a.md",
			".abcd/development/intents/shipped/itd-7-b.md",
		}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			root := t.TempDir()
			for _, rel := range tc.files {
				abs := filepath.Join(root, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(abs, []byte("# record\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			rel, ok, err := LookupOne(root, tc.id)
			if err == nil {
				t.Fatalf("LookupOne(%s) = %q %v, want an ambiguity refusal", tc.id, rel, ok)
			}
			for _, f := range tc.files {
				if !strings.Contains(err.Error(), f) {
					t.Errorf("the refusal must name %s: %v", f, err)
				}
			}
			var amb *AmbiguousIDError
			if !errors.As(err, &amb) || amb.ID != tc.id {
				t.Errorf("the refusal must be an *AmbiguousIDError for %s: %#v", tc.id, err)
			}
			r, err := NewResolver(root)
			if err != nil {
				t.Fatal(err)
			}
			if !r.Has(tc.id) {
				t.Errorf("Has(%s) = false; a duplicated id still names a record", tc.id)
			}
			if _, _, err := r.Lookup(tc.id); !errors.As(err, &amb) {
				t.Errorf("Resolver.Lookup(%s) must refuse as LookupOne does: %v", tc.id, err)
			}
		})
	}
}

// TestCitedFamiliesAreTheGrammar pins that the exported family list and the
// grammar are one list: every family CitedFamilies names is one CitedIDRe
// accepts, the families are exactly the resolver's five, and CitedIDForms
// describes each of them (iss-2610160608389169, iss-2610160608457651).
func TestCitedFamiliesAreTheGrammar(t *testing.T) {
	fams := CitedFamilies()
	if got := strings.Join(fams, " "); got != "itd spc iss adr dcn" {
		t.Errorf("CitedFamilies = %q; want the resolver's five families", got)
	}
	for _, f := range fams {
		if !CitedIDRe.MatchString(f + "-1") {
			t.Errorf("CitedIDRe rejects %s-1, a family CitedFamilies names", f)
		}
	}
	if got, want := CitedIDForms(), "itd-N, spc-N, iss-N, adr-N, or dcn-N"; got != want {
		t.Errorf("CitedIDForms = %q; want %q", got, want)
	}
	fams[0] = "zzz"
	if CitedFamilies()[0] != "itd" {
		t.Error("a caller's change to the returned slice reached the canonical list")
	}
}
