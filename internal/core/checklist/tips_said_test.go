package checklist_test

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tips_said_test.go — what is said of a commit taken out of the drop tips' file
// (iss-2612241552008275).

// TestWhatWasTakenFromTheTipsFileIsToldAsThat.
func TestWhatWasTakenFromTheTipsFileIsToldAsThat(t *testing.T) {
	orphan := []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"x":{"feat/held":"` + tipA + `"}}}` + "\n")
	// The list here is absent, so the tips' file knows x by the copy, and the
	// join gives x to the old name's entry. No two files differ on an entry.
	lay := func(t *testing.T) string {
		root := newRepo(t)
		plant(t, abs(root, oldRel), marshal(t, listAt("20", open("x", "Ours"), open("x-2", "Theirs"))))
		plant(t, abs(root, mirrorRel), marshal(t, listAt("10", open("x", "Theirs"))))
		plant(t, abs(root, headsRel), orphan)
		return root
	}
	t.Run("a write", func(t *testing.T) {
		var beside checklist.Beside
		if _, err := checklist.UpdateKept(lay(t), keepAsItIs, &beside); err != nil {
			t.Fatal(err)
		}
		said := beside.Differed()
		if !strings.Contains(said, "checklist.dropped-heads.json") || strings.Contains(said, "checklist files differed") {
			t.Errorf("the write says %q", said)
		}
	})
	t.Run("a move that cannot be taken back", func(t *testing.T) {
		root := lay(t)
		restore := checklist.SwapStepForTest(func(name string) error {
			if name == "mkdir" || name == "put-back" {
				return errStop
			}
			return nil
		})
		defer restore()
		err := checklist.Update(root, keepAsItIs)
		if err == nil || !strings.Contains(err.Error(), "checklist.kept-") {
			t.Fatalf("the copy is not named: %v", err)
		}
		if strings.Contains(err.Error(), "copy of a list") || strings.Contains(err.Error(), "checklist files differed") {
			t.Errorf("the kept drop-tips file is reported with the wording for a list copy: %v", err)
		}
	})
}
