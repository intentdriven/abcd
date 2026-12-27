package checklist_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// full_record_test.go — a record at its bound of files still empties once what
// it stood for has been said (iss-2612241040232726).

func TestARecordThatOverflowedIsEmptiedByTelling(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	var entries []keptEntry
	for i := 1; i <= 64; i++ {
		rel := fmt.Sprintf("%s/checklist.unreadable-20260101T000000Z-%d.json", checklist.TierRelPath, i)
		plant(t, abs(root, rel), []byte("{ old"))
		entries = append(entries, keptEntry{kind: "aside", file: rel})
	}
	plant(t, abs(root, checklist.UntoldRelPath), recordOf(t, entries...))
	plant(t, abs(root, mirrorRel), []byte("{ one more"))

	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	checklist.Told(root, beside)
	if res := checklist.Read(root); res.Warn {
		t.Errorf("a read still has something to say: %s", res.Reason)
	}
	if _, err := os.Lstat(abs(root, checklist.UntoldRelPath)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the record stays: %s (%v)", readFile(t, abs(root, checklist.UntoldRelPath)), err)
	}
	var later checklist.Beside
	if err := addEntry(root, "later", &later); err != nil {
		t.Fatal(err)
	}
	if said := later.Differed(); said != "" {
		t.Errorf("a later write still says: %s", said)
	}
}

// The note that more was kept than is named stands in a record with no file
// left to name.
func TestTheNoteOfUnnamedFilesIsClearedByTellingIt(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.UntoldRelPath), []byte(`{"schema":"abcd/checklist-untold/v1","files":[],"older":true}`))
	res := checklist.Read(root)
	if !res.Warn {
		t.Fatalf("the note is not read: %+v", res)
	}
	checklist.Told(root, res.Untold)
	if res := checklist.Read(root); res.Warn {
		t.Errorf("still said after it was told: %s", res.Reason)
	}
}
