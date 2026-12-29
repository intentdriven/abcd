package checklist_test

import (
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// read_beside_move_test.go — a read that a move of the list runs beside
// (iss-2612241040232726, iss-2612241552008275).

// TestAReadBesideAMoveGivesNoCommitNeitherStateGives: the move gives x-2 to
// another piece of work and takes out what the tips' file held under it, between
// a read's look at that file and its look at the lists.
func TestAReadBesideAMoveGivesNoCommitNeitherStateGives(t *testing.T) {
	root := unmoved(t, listAt("10", named("x", "Theirs", checklist.Dropped, "")))
	plant(t, abs(root, liveRel), marshal(t, listAt("20", entry("x", "Ours", checklist.Working))))
	plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"x-2":{"feat/held":"`+tipC+`"}}}`+"\n"))
	commit := func(res checklist.Result) string {
		for _, it := range res.Checklist.Items {
			if it.Title == "Theirs" {
				return it.DroppedHeads["feat/held"]
			}
		}
		t.Fatalf("Theirs is not listed: %+v (%s)", res.Checklist.Items, res.Reason)
		return ""
	}
	if got := commit(checklist.Read(root)); got != "" {
		t.Fatalf("before the move Theirs has commit %q", got)
	}
	moved := false
	t.Cleanup(checklist.SetBetweenReadsForTest(func() {
		if moved {
			return
		}
		moved = true
		if err := checklist.Update(root, keepAsItIs); err != nil {
			t.Error(err)
		}
	}))
	during := checklist.Read(root)
	if !moved || !blocked(root) {
		t.Fatal("no move happened inside the read")
	}
	if got := commit(during); got != "" {
		t.Errorf("the read beside the move gives commit %q, which no state holds", got)
	}
	if got := commit(checklist.Read(root)); got != "" {
		t.Errorf("after the move Theirs has commit %q", got)
	}
}
