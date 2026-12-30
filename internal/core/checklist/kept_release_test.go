package checklist_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_release_test.go — the temporary files an earlier release clears as it
// writes (iss-2612241040232726).

// releasedCleanup is what each v0.19 release does in the tier on its way to the
// rename of a save: it removes temporary files that have stood a minute.
func releasedCleanup(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(abs(root, checklist.TierRelPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".abcd-tmp-") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) <= time.Minute {
			continue
		}
		if err := os.Remove(abs(root, checklist.TierRelPath+"/"+e.Name())); err != nil {
			t.Fatal(err)
		}
	}
}

// anHourOn ages every temporary file in the tier, as time passing does: a
// rename keeps a file's time, so a save's age is counted from the save.
func anHourOn(t *testing.T, root string) {
	t.Helper()
	long := time.Now().Add(-time.Hour)
	for name := range tierFiles(t, root) {
		if strings.HasPrefix(name, ".abcd-tmp-") {
			if err := os.Chtimes(abs(root, checklist.TierRelPath+"/"+name), long, long); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAnEarlierReleasesWriteLeavesASaveAStoppedMoveTook(t *testing.T) {
	root := savedAsTheMoveTakesIt(t)
	anHourOn(t, root)
	// The release's save stops at the folder or lands at the open name; its
	// cleanup has run either way.
	_ = releasedWrite(t, root, listAt("50", entry("theirs", "Theirs", checklist.Working)))
	var beside checklist.Beside
	if err := addEntry(root, "next", &beside); err != nil {
		t.Fatal(err)
	}
	if savedUnder(t, root, "saved-late") == "" {
		t.Fatalf("the save is gone after an earlier release's write: %q", tierFiles(t, root))
	}
}
