package checklist_test

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// dropped_heads_read_test.go — the changes that make abcd ask git for a
// branch's commit: dropping the item, and giving it a branch it lacked. Any
// other change leaves a missing tip missing, so the branch stays owed until
// one of those two reads it.

func TestABranchAlreadyNamedWithNoTipCountsAsOwedUntilDroppedAgain(t *testing.T) {
	twins := []string{"branch:feat/held", "branch:feat/Held"}
	for _, tc := range []struct {
		name    string
		arrange func(t *testing.T, root string)
	}{
		{"after a drop of two spellings of one name", func(t *testing.T, root string) {
			c := droppedList(checklist.Dropped, "")
			c.Items[0].OwnerRefs = twins
			if err := checklist.WriteForTest(root, c); err != nil {
				t.Fatal(err)
			}
			// A change of references while both spellings stand; the change under
			// test is the one that puts the mistake right.
			if err := checklist.Update(root, asSet(false, "branch:feat/held", "branch:feat/Held", "pr:7")); err != nil {
				t.Fatal(err)
			}
		}},
		{"after someone renamed the tips file away", func(t *testing.T, root string) {
			if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(abs(root, headsRel), abs(root, headsRel)+".aside"); err != nil {
				t.Fatal(err)
			}
		}},
		{"after a drop by v0.19.0, which records none", func(t *testing.T, root string) {
			plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, "")))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			presentTip(t, tipB)
			tc.arrange(t, root)
			if err := checklist.Update(root, asSet(false, "branch:feat/held", "pr:9")); err != nil {
				t.Fatal(err)
			}
			if got := tipRead(t, root); got != "" {
				t.Errorf("a change of references gave the branch tip %q with no new drop", got)
			}
			if err := checklist.Update(root, asSet(true, "branch:feat/held", "pr:9")); err != nil {
				t.Fatal(err)
			}
			if got := tipRead(t, root); got != tipB {
				t.Errorf("dropping the item again recorded %q, want the present tip %s", got, tipB)
			}
		})
	}
}

// TestABranchNewlyNamedOnADroppedItemGetsItsPresentTip: the other way a tip is
// read, and it reads that name alone.
func TestABranchNewlyNamedOnADroppedItemGetsItsPresentTip(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, "")))
	presentTip(t, tipB)
	if err := checklist.Update(root, asSet(false, "branch:feat/held", "branch:feat/new")); err != nil {
		t.Fatal(err)
	}
	got := checklist.Read(root).Checklist.Items[0].DroppedHeads
	if len(got) != 1 || got["feat/new"] != tipB {
		t.Errorf("tips = %v, want feat/new at %s alone", got, tipB)
	}
}

// TestABranchNamedAnewOnADroppedItemHasItsCommitNotedAgain: no drop is asked
// for, and the newer commit is the one a list from before is judged against.
func TestABranchNamedAnewOnADroppedItemHasItsCommitNotedAgain(t *testing.T) {
	root := droppedRepo(t)
	before := readFile(t, abs(root, checklist.FileRelPath))
	presentTip(t, tipB)
	for _, change := range []func(checklist.Result) (checklist.Checklist, error){asSet(false), asSet(false, "branch:feat/held")} {
		if err := checklist.Update(root, change); err != nil {
			t.Fatal(err)
		}
	}
	if got := tipRead(t, root); got != tipB {
		t.Errorf("the branch named anew reads commit %q, want %s", got, tipB)
	}
	plant(t, abs(root, checklist.FileRelPath), before)
	if got := tipRead(t, root); got != tipB {
		t.Errorf("the list saved before reads commit %q, want the later %s", got, tipB)
	}
}
