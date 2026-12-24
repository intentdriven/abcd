package autonomy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// owedread_dropkept_test.go: only a working or waiting row keeps a branch
// owed beside a drop at its tip (iss-2612210144375158). A dropped row whose recorded tip is
// missing or stale neither retires the branch nor keeps it, so a later drop at
// the current tip retires it.

// droppedRow is one checklist row for writeRows: a state, the branch it names
// and the tip recorded at its drop ("" for none).
type droppedRow struct {
	id, state, branch, head string
}

// writeRows writes this copy's checklist with one row per entry of rows.
func (f *fx) writeRows(rows ...droppedRow) {
	f.t.Helper()
	var items []any
	for _, r := range rows {
		item := map[string]any{"id": r.id, "title": r.id, "state": r.state, "owner_refs": []string{"branch:" + r.branch}}
		if r.head != "" {
			item["dropped_heads"] = map[string]string{r.branch: r.head}
		}
		items = append(items, item)
	}
	data, err := json.Marshal(map[string]any{
		"schema": checklist.Schema, "updated_at": f.now.UTC().Format(time.RFC3339), "updated_by": sessMe,
		"items": items,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.root, filepath.FromSlash(checklist.FileRelPath)), append(data, '\n'), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// TestDropAtTheCurrentTipRetiresDespiteOlderDroppedRows: an older dropped row
// with no tip, or at a stale tip, keeps nothing, so the drop at the current
// tip retires the branch.
func TestDropAtTheCurrentTipRetiresDespiteOlderDroppedRows(t *testing.T) {
	cases := map[string]string{
		"an older dropped row with no tip":    "",
		"an older dropped row at a stale tip": "0000000000000000000000000000000000000001",
	}
	for name, stale := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			f.worktreeWith("feat/held")
			f.recordCreated("feat/held", sessMe)
			f.writeRows(
				droppedRow{"old", "dropped", "feat/held", stale},
				droppedRow{"new", "dropped", "feat/held", f.head("feat/held")},
			)
			if owed, _ := f.readAway(); has(owed, OwedUnpushed, "feat/held") {
				t.Errorf("%s kept the branch owed past a drop at its current tip: %s", name, describe(owed))
			}
		})
	}
}

// TestADropAtAStaleTipAloneKeepsTheBranchOwed: a dropped row at a stale tip
// retires nothing.
func TestADropAtAStaleTipAloneKeepsTheBranchOwed(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/held")
	f.recordCreated("feat/held", sessMe)
	f.writeRows(droppedRow{"old", "dropped", "feat/held", "0000000000000000000000000000000000000001"})
	if owed, _ := f.readAway(); !has(owed, OwedUnpushed, "feat/held") {
		t.Errorf("a drop at a stale tip retired the branch: %s", describe(owed))
	}
}

// TestALiveRowKeepsABranchDroppedAtItsCurrentTip: a working or waiting row
// naming the branch still keeps it owed beside a drop at the current tip, and
// a done row does not: finished work holds nothing open.
func TestALiveRowKeepsABranchDroppedAtItsCurrentTip(t *testing.T) {
	for _, c := range []struct {
		state string
		owed  bool
	}{{"working", true}, {"waiting", true}, {"done", false}} {
		t.Run(c.state, func(t *testing.T) {
			f := newFx(t)
			f.worktreeWith("feat/held")
			f.recordCreated("feat/held", sessMe)
			f.writeRows(
				droppedRow{"gone", "dropped", "feat/held", f.head("feat/held")},
				droppedRow{"other", c.state, "feat/held", ""},
			)
			if owed, _ := f.readAway(); has(owed, OwedUnpushed, "feat/held") != c.owed {
				t.Errorf("a %s row beside a drop at the current tip: owed %v, want %v: %s", c.state, !c.owed, c.owed, describe(owed))
			}
		})
	}
}
