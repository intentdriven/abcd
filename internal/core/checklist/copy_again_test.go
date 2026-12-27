package checklist_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// copy_again_test.go — a write that copies a losing file and then fails says
// where the copy is, and the next try uses that copy (iss-2612241040232726).

func TestAFailedWriteNamesItsCopyAndATryAgainMakesNoOther(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("10", entry("x", "X", checklist.Working))); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, mirrorRel), marshal(t, listAt("05", entry("x", "Another title", checklist.Working))))
	copies := func() []string {
		got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.kept-*.json"))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "write-list" {
			return errStop
		}
		return nil
	})
	defer restore()
	for try := 1; try <= 3; try++ {
		err := addEntry(root, "added")
		if err == nil {
			t.Fatal("the write went through")
		}
		got := copies()
		if len(got) != 1 {
			t.Fatalf("try %d leaves %d copies: %v", try, len(got), got)
		}
		if !strings.Contains(err.Error(), filepath.Base(got[0])) {
			t.Errorf("try %d does not name %s: %v", try, filepath.Base(got[0]), err)
		}
	}
	restore()
	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	if got := copies(); len(got) != 1 || !strings.Contains(beside.Differed(), filepath.Base(got[0])) {
		t.Errorf("the write that goes through: copies %v, said %q", got, beside.Differed())
	}
}
