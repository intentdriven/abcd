package decisions

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// fields_test.go — the optional fields a decision record may carry
// (spc-2610040741034208, step 6): the door, the risk, the steps that reverse
// it, the files it touched, the run, agent and intent it was taken in, whether
// it was taken on auto and held for the facilitator, and who reviewed it.

// TestReadListingAcceptsTheOlderShape: a record written before the fields
// existed reads as it did, every new field empty, beside one that carries
// them all, which reads each back; a field outside its closed set is read as
// absent rather than refusing the record.
func TestReadListingAcceptsTheOlderShape(t *testing.T) {
	root := sharedTierRepo(t)
	dir := filepath.Join(root, ".abcd", "work", "decisions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	older := "---\nid: dcn-2610110000000001\nslug: an-older-decision\ndate: 2026-10-11\n---\n2026-10-11 — An older decision\n"
	newer := "---\nid: dcn-2612040000000002\nslug: a-newer-decision\ndate: 2026-12-04\n" +
		"door: one-way\nrisk: high\nreverse: \"git revert the change\"\nfiles: [\"internal/a.go\", \"docs/b.md\"]\n" +
		"run: run-2612040000000003\nagent: lane-1\nintent: itd-10\non_auto: true\nheld_for: facilitator\n" +
		"reviewed_by: \"Ada Example\"\nreviewed_at: 2026-12-04T09:00:00Z\n---\n2026-12-04 — A newer decision\n"
	odd := "---\nid: dcn-2612040000000004\nslug: an-odd-decision\ndate: 2026-12-04\ndoor: sideways\nrisk: medium\non_auto: maybe\nheld_for: someone\n---\n2026-12-04 — An odd decision\n"
	for name, body := range map[string]string{
		"dcn-2610110000000001-an-older-decision.md": older,
		"dcn-2612040000000002-a-newer-decision.md":  newer,
		"dcn-2612040000000004-an-odd-decision.md":   odd,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l, err := ReadListing(root)
	if err != nil {
		t.Fatalf("ReadListing: %v", err)
	}
	if len(l.Skipped) != 0 || len(l.Decisions) != 3 {
		t.Fatalf("want three records and none skipped, got %d and skipped %+v", len(l.Decisions), l.Skipped)
	}
	byID := map[string]Decision{}
	for _, d := range l.Decisions {
		byID[d.ID] = d
	}
	o := byID["dcn-2610110000000001"]
	if o.Door != "" || o.Risk != "" || o.Reverse != "" || o.Files != nil || o.Run != "" || o.Agent != "" ||
		o.Intent != "" || o.OnAuto || o.HeldFor != "" || o.ReviewedBy != "" || o.ReviewedAt != "" {
		t.Errorf("the older record read a field it does not carry: %+v", o)
	}
	n := byID["dcn-2612040000000002"]
	if n.Door != "one-way" || n.Risk != "high" || n.Reverse != "git revert the change" ||
		!slices.Equal(n.Files, []string{"internal/a.go", "docs/b.md"}) || n.Run != "run-2612040000000003" ||
		n.Agent != "lane-1" || n.Intent != "itd-10" || !n.OnAuto || n.HeldFor != "facilitator" ||
		n.ReviewedBy != "Ada Example" || n.ReviewedAt != "2026-12-04T09:00:00Z" {
		t.Errorf("the newer record did not read back every field: %+v", n)
	}
	d := byID["dcn-2612040000000004"]
	if d.Door != "" || d.Risk != "" || d.OnAuto || d.HeldFor != "" {
		t.Errorf("a value outside its closed set was read as one: %+v", d)
	}
}

// TestRecordWithWritesTheFieldsItIsGiven: the fields round-trip through the
// writer and the reader, and a record given none is byte for byte what Record
// writes.
func TestRecordWithWritesTheFieldsItIsGiven(t *testing.T) {
	root := sharedTierRepo(t)
	m := Meta{Door: "two-way", Risk: "low", Reverse: "drop the flag\nagain", Files: []string{"a/b.go", "./c//d.md", "a/b.go"},
		Run: "run-2612040000000003", Agent: "lane-1", Intent: "itd-10", OnAuto: true}
	d, err := RecordWith(root, "Keep the parser as it stands", m)
	if err != nil {
		t.Fatalf("RecordWith: %v", err)
	}
	if d.Reverse != "drop the flag again" || !slices.Equal(d.Files, []string{"a/b.go", "c/d.md"}) || !d.OnAuto || d.HeldFor != "" {
		t.Errorf("the record returned is not the one meant: %+v", d)
	}
	l, err := ReadListing(root)
	if err != nil || len(l.Decisions) != 1 {
		t.Fatalf("ReadListing: %v %+v", err, l)
	}
	got := l.Decisions[0]
	if got.Door != "two-way" || got.Risk != "low" || got.Reverse != d.Reverse || !slices.Equal(got.Files, d.Files) ||
		got.Run != m.Run || got.Agent != m.Agent || got.Intent != m.Intent || !got.OnAuto {
		t.Errorf("the fields did not read back: %+v", got)
	}

	plain, err := RecordWith(root, "A plain decision", Meta{})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plain.Path)))
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nid: " + plain.ID + "\nslug: " + plain.Slug + "\ndate: " + plain.Date + "\n---\n" + plain.Text + "\n"
	if string(raw) != want {
		t.Errorf("a record with no fields is not the plain shape:\n%s", raw)
	}
}

// TestValidFileRefusesWhatLeavesTheRepository: a file named on a decision is
// a path relative to the repository's root; an absolute one, one that climbs
// out, and one holding a byte the record cannot carry are refused.
func TestValidFileRefusesWhatLeavesTheRepository(t *testing.T) {
	for _, ok := range []struct{ in, want string }{
		{"internal/a.go", "internal/a.go"},
		{"./docs//b.md", "docs/b.md"},
		{"a/../b.go", "b.go"},
	} {
		got, err := ValidFile(ok.in)
		if err != nil || got != ok.want {
			t.Errorf("ValidFile(%q) = %q, %v; want %q", ok.in, got, err, ok.want)
		}
	}
	for _, bad := range []string{"", filepath.Join(t.TempDir(), "f"), "../outside", "a/../../b", "..", ".", `..\b`, `a\b`, "a,b", `a"b`, "a\x1bb", "a\nb", "x\u202eb"} {
		if got, err := ValidFile(bad); err == nil {
			t.Errorf("ValidFile(%q) = %q, want a refusal", bad, got)
		}
	}
}
