package checklist_test

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_said_test.go — a record the reader will not take is said by every read
// until a write has kept it aside (iss-2612241040232726).

func TestARecordThatCannotBeReadIsSaidUntilItIsKeptAside(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.UntoldRelPath), []byte("{ not a record"))
	res := checklist.Read(root)
	if !res.Warn || !strings.Contains(res.Reason, "checklist.untold.json") {
		t.Fatalf("the read passes over it without a word: %q", res.Reason)
	}
	var beside checklist.Beside
	if err := addEntry(root, "next", &beside); err != nil {
		t.Fatal(err)
	}
	kept := savedUnder(t, root, "{ not a record")
	if kept == "" || !strings.Contains(beside.Differed(), kept) {
		t.Fatalf("the write keeps it as %q and says %q", kept, beside.Differed())
	}
	checklist.Told(root, beside)
	if res := checklist.Read(root); res.Warn {
		t.Errorf("still said after it was told: %q", res.Reason)
	}
}
