package autonomy

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// owedread_dropped_test.go — a branch the session's checklist has dropped is
// not owed (iss-2612162309243963). A session that recorded a branch as
// superseded cannot clear it from the owed work by itself, since deleting it
// is the person's act; the checklist item set to dropped is what an agent may
// do, and the stop reads it.

// writeChecklist writes this copy's checklist with one item naming each of
// refs as its owner refs, in state.
func (f *fx) writeChecklist(state checklist.State, refs ...string) {
	f.t.Helper()
	c := checklist.Checklist{
		Schema:    checklist.Schema,
		UpdatedAt: f.now.UTC().Format(time.RFC3339),
		UpdatedBy: sessMe,
		Items: []checklist.Item{{
			ID: "superseded-stack", Title: "the stack a re-cut superseded", State: state, OwnerRefs: refs,
		}},
	}
	if err := checklist.WriteForTest(f.root, c); err != nil {
		f.t.Fatal(err)
	}
}

// TestADroppedChecklistBranchIsNotOwed is the detector of
// iss-2612162309243963: a branch this session made, with commits not pushed,
// whose checklist item is dropped, is neither owed nor counted among the
// owned work; the stop names the session's other owed branch next, and names
// the dropped one once, in the note that says the checklist dropped it. The
// boundary: an item still in work keeps the branch owed.
func TestADroppedChecklistBranchIsNotOwed(t *testing.T) {
	f := newFx(t)
	f.worktreeWith("feat/superseded")
	f.recordCreated("feat/superseded", sessMe)
	f.worktreeWith("feat/live")
	f.recordCreated("feat/live", sessMe)
	reads := 0
	read := func() (Owed, ReadOptions) {
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.SessionID = sessMe
		o.LiveSessions = liveAs(&reads, occupancy.Session{ID: sessMe, Checkout: f.root})
		return f.readWith(o), o
	}

	f.writeDroppedAt(map[string]string{"feat/superseded": f.head("feat/superseded")})
	owed, o := read()
	if has(owed, OwedUnpushed, "feat/superseded") {
		t.Errorf("a branch the checklist dropped is owed: %s", describe(owed))
	}
	if !has(owed, OwedUnpushed, "feat/live") {
		t.Fatalf("the session's other branch must stay owed: %s", describe(owed))
	}
	for _, ref := range owed.Owned {
		if ref.Ref == "branch:feat/superseded" {
			t.Errorf("a branch the checklist dropped is counted as owned work: %+v", owed.Owned)
		}
	}
	v := Judge(o.Record, owed, StopInput{SessionID: sessMe}, SessionState{}, f.now)
	if !v.Block {
		t.Fatalf("the session's other owed branch must block its stop: row %d", v.Row)
	}
	if strings.Contains(v.Reason, "Next: branch feat/superseded") {
		t.Errorf("the stop names a dropped branch as the next item:\n%s", v.Reason)
	}
	if !strings.Contains(v.Reason, "dropped by your checklist") {
		t.Errorf("the stop does not say the checklist dropped the branch:\n%s", v.Reason)
	}
	if n := strings.Count(v.Reason, "feat/superseded"); n != 1 {
		t.Errorf("the stop names the dropped branch %d times; once:\n%s", n, v.Reason)
	}

	f.writeChecklist(checklist.Working, "branch:feat/superseded")
	if owed, _ := read(); !has(owed, OwedUnpushed, "feat/superseded") {
		t.Errorf("an item still in work keeps its branch owed: %s", describe(owed))
	}
}

// TestAnItemInWorkUnderOtherCapitalsKeepsTheBranchOwed: two spellings that
// differ only in capitals may be one branch, so an item in work that names one
// keeps the other owed, though a dropped item recorded its tip.
func TestAnItemInWorkUnderOtherCapitalsKeepsTheBranchOwed(t *testing.T) {
	for _, state := range []checklist.State{checklist.Working, checklist.Waiting} {
		t.Run(string(state), func(t *testing.T) {
			f := newFx(t)
			f.worktreeWith("feat/superseded")
			f.recordCreated("feat/superseded", sessMe)
			item := checklist.Item{ID: "superseded-stack", Title: "the stack a re-cut superseded", State: checklist.Dropped,
				OwnerRefs:    []string{"branch:feat/superseded"},
				DroppedHeads: map[string]string{"feat/superseded": f.head("feat/superseded")}}
			other := checklist.Item{ID: "still-in-work", Title: "the same branch, typed with capitals", State: state,
				OwnerRefs: []string{"branch:Feat/Superseded"}}
			if state == checklist.Waiting {
				other.WaitsOn = "person:facilitator"
			}
			c := checklist.Checklist{Schema: checklist.Schema, UpdatedAt: f.now.UTC().Format(time.RFC3339),
				UpdatedBy: sessMe, Items: []checklist.Item{item, other}}
			if err := checklist.WriteForTest(f.root, c); err != nil {
				t.Fatal(err)
			}
			if owed, _ := f.readAway(); !has(owed, OwedUnpushed, "feat/superseded") {
				t.Errorf("the branch is not owed: %s", describe(owed))
			}
		})
	}
}
