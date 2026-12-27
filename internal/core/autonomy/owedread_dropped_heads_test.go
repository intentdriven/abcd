package autonomy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// owedread_dropped_heads_test.go — the owed reading takes a drop's tip from
// checklist.dropped-heads.json (iss-2612241552008275), and the rule is
// unchanged: the drop covers the branch while it still points at that commit.

// writeHeads writes this copy's drop tips: one item's one branch.
func (f *fx) writeHeads(id, branch, head string) {
	f.t.Helper()
	data := `{"schema":"abcd/checklist-dropped-heads/v1","items":{"` + id + `":{"` + branch + `":"` + head + `"}}}` + "\n"
	rel := filepath.FromSlash(checklist.TierRelPath + "/checklist.dropped-heads.json")
	if err := os.WriteFile(filepath.Join(f.root, rel), []byte(data), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func TestADropKeptBesideTheListHoldsOnlyAtItsTip(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/held")
	f.recordCreated("feat/held", sessMe)
	f.writeRows(droppedRow{"gone", "dropped", "feat/held", ""})
	f.writeHeads("gone", "feat/held", f.head("feat/held"))
	if owed, _ := f.readAway(); has(owed, OwedUnpushed, "feat/held") {
		t.Errorf("a drop at the current tip kept the branch owed: %s", describe(owed))
	}

	f.commitOn("feat/held", "work after the drop", "")
	if owed, _ := f.readAway(); !has(owed, OwedUnpushed, "feat/held") {
		t.Errorf("a commit after the drop is not owed: %s", describe(owed))
	}
}

// TestATipLeftBehindByAnItemMovedOutOfDroppedRetiresNothing: a release with
// no knowledge of the tips' file can change an item's state and leave an entry
// there.
func TestATipLeftBehindByAnItemMovedOutOfDroppedRetiresNothing(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/held")
	f.recordCreated("feat/held", sessMe)
	f.writeRows(droppedRow{"gone", "done", "feat/held", ""})
	f.writeHeads("gone", "feat/held", f.head("feat/held"))
	owed, _ := f.readAway()
	if !has(owed, OwedUnpushed, "feat/held") {
		t.Errorf("a tip whose item is not dropped retired the branch: %s", describe(owed))
	}
	if owed.Checklist == nil || owed.Checklist.Source != checklist.FromFile {
		t.Errorf("the list did not read beside a tip that counts for nothing: %+v", owed.Checklist)
	}
}
