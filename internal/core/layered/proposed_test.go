package layered

import (
	"strings"
	"testing"
)

// LoadProposed reads the bytes a writer is about to put in the machine's file
// in place of that file, under the same rules on what it holds, beside the
// repository's file as it stands.
func TestLoadProposedReadsTheBytesInPlaceOfTheMachineFile(t *testing.T) {
	f := newFixture(t)
	f.machineFile(Config, `{"pace":{"work_minutes":1}}`)
	f.repoFile(Config, `{"repo":{"kept":true}}`)
	s, err := LoadProposed(Config, f.roots, []byte(`{"pace":{"work_minutes":2}}`))
	if err != nil {
		t.Fatal(err)
	}
	found, err := s.Lookup("pace.work_minutes")
	if err != nil || len(found) != 1 || string(found[0].Raw) != "2" {
		t.Fatalf("the machine layer = %+v, %v; want the proposed bytes", found, err)
	}
	if kept, err := s.Lookup("repo.kept"); err != nil || len(kept) != 1 {
		t.Fatalf("the repository layer = %+v, %v", kept, err)
	}
	for _, tc := range []struct{ body, why string }{
		{`{"pace":1,"pace":2}`, "pace"},
		{`[]`, "not a JSON object"},
		{`{"k":"` + strings.Repeat("a", MaxFileBytes) + `"}`, "larger than"},
	} {
		if _, err := LoadProposed(Config, f.roots, []byte(tc.body)); err == nil || !strings.Contains(err.Error(), tc.why) {
			t.Errorf("a proposed file the read refuses: err = %v, want %q", err, tc.why)
		}
	}
}
