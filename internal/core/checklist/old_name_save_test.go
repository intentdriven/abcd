package checklist_test

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// old_name_save_test.go — setting the old name's file aside takes no file away
// that the write has not read (iss-2612241040232726).

func TestASaveLandingAsTheOldFileIsSetAsideStays(t *testing.T) {
	root := movingFixtures()["an old list that cannot be read"](t)
	saved := marshal(t, listAt("30", entry("saved-anew", "Saved anew", checklist.Working)))
	landed := false
	restore := checklist.SwapLinkForTest(func(r *os.Root, from, to string) error {
		err := r.Link(from, to)
		if from == oldRel && err == nil && !landed {
			landed = true
			// A save by a program without the lock: a new file renamed over.
			plant(t, abs(root, oldRel+".new"), saved)
			if err := os.Rename(abs(root, oldRel+".new"), abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
		}
		return err
	})
	defer restore()
	err := addEntry(root, "added")
	if !errors.Is(err, checklist.ErrChanged) {
		t.Errorf("the write = %v, want it refused as changed", err)
	}
	if data, rerr := os.ReadFile(abs(root, oldRel)); rerr != nil || !bytes.Equal(data, saved) {
		t.Errorf("the save is gone from the old name: %v", rerr)
	}
}
