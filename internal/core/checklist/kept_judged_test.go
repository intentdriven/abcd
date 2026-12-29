package checklist_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_judged_test.go — a move replaces only the files it judged
// (iss-2612241040232726).

// TestAFileSavedSinceItWasJudgedIsNotReplaced: the move copies each file it
// writes over under a temporary name, which an earlier release may clear, so
// only a file that still reads as judged is replaced.
func TestAFileSavedSinceItWasJudgedIsNotReplaced(t *testing.T) {
	for _, rel := range []string{liveRel, mirrorRel} {
		t.Run(rel, func(t *testing.T) {
			root := movingFixtures()["two lists that differ"](t)
			saved := marshal(t, listAt("45", entry("saved-meanwhile", "Saved meanwhile", checklist.Working)))
			restore := checklist.SwapStepForTest(func(name string) error {
				if name == "block" {
					plant(t, abs(root, rel), saved)
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "added")
			if !errors.Is(err, checklist.ErrChanged) {
				t.Errorf("the write = %v, want it refused as changed", err)
			}
			if got := readFile(t, abs(root, rel)); !bytes.Equal(got, saved) {
				t.Errorf("the save was replaced")
			}
		})
	}
}
