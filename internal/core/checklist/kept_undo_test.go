package checklist_test

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_undo_test.go — taking a move back spares whatever another program put at
// the old name (iss-2612241040232726).

func TestTakingAMoveBackLeavesAFileAnotherSavedAtTheOldName(t *testing.T) {
	root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
	saved := marshal(t, listAt("30", entry("saved-anew", "Saved anew", checklist.Working)))
	backs := 0
	restore := checklist.SwapStepForTest(func(name string) error {
		switch name {
		case "remove-old":
			// An editor renames the file out of the way ...
			if err := os.Rename(abs(root, oldRel), abs(root, oldRel+".bak")); err != nil {
				t.Fatal(err)
			}
		case "put-back":
			// ... and writes it anew while the move is being taken back.
			if backs++; backs == 1 {
				plant(t, abs(root, oldRel), saved)
			}
		}
		return nil
	})
	defer restore()
	if err := addEntry(root, "added"); err == nil {
		t.Fatal("the write went through")
	}
	if data, err := os.ReadFile(abs(root, oldRel)); err != nil || string(data) != string(saved) {
		t.Errorf("the editor's save is gone from the old name: %v", err)
	}
}

// TestPuttingASetAsideFileBackReplacesNoNewerSave: the old name's list could
// not be read and was set aside, and a file was saved there before the move
// was refused.
func TestPuttingASetAsideFileBackReplacesNoNewerSave(t *testing.T) {
	root := movingFixtures()["an old list that cannot be read"](t)
	saved := marshal(t, listAt("30", entry("saved-anew", "Saved anew", checklist.Working)))
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "mkdir" {
			plant(t, abs(root, oldRel), saved)
			return errStop
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil || !checklist.Wrote(err) {
		t.Fatalf("the refusal does not say a file stays changed: %v", err)
	}
	if data, rerr := os.ReadFile(abs(root, oldRel)); rerr != nil || string(data) != string(saved) {
		t.Errorf("the newer save is gone from the old name: %v", rerr)
	}
	if gone := namesGone(t, root, err.Error()); len(gone) > 0 {
		t.Errorf("the refusal names %v, which are not there: %v", gone, err)
	}
}
