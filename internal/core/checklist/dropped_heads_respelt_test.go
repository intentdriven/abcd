package checklist_test

import (
	"reflect"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// dropped_heads_respelt_test.go — one branch under two spellings, where one of
// them already has a tip.

func TestADropUnderARespeltNameRecordsItsTip(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	presentTip(t, tipB)
	// set --state dropped --clear-owner-refs --owner-ref branch:feat/Held
	if err := checklist.Update(root, asSet(true, "branch:feat/Held")); err != nil {
		t.Fatalf("the drop was refused: %v", err)
	}
	want := map[string]map[string]string{"superseded": {"feat/Held": tipB}}
	if got := headsOnDisk(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("tips file = %v, want %v", got, want)
	}
}

// TestTheFilesTipOutranksTheListsUnderAnotherSpelling: v0.19.2 writes a tip
// into the list without a drop. It must neither retire the branch beside the
// file's tip nor have a later change refused.
func TestTheFilesTipOutranksTheListsUnderAnotherSpelling(t *testing.T) {
	root := newRepo(t)
	c := droppedList(checklist.Dropped, "")
	c.Items[0].OwnerRefs = []string{"branch:feat/held", "branch:feat/Held"}
	c.Items[0].DroppedHeads = map[string]string{"feat/Held": tipB}
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, c))
	plantHeads(t, root, tipA)
	presentTip(t, tipB)
	if got, want := checklist.Read(root).Checklist.Items[0].DroppedHeads, (map[string]string{"feat/held": tipA}); !reflect.DeepEqual(got, want) {
		t.Errorf("the reader answers %v, want the file's %v alone", got, want)
	}
	// set --clear-owner-refs --owner-ref branch:feat/Held
	if err := checklist.Update(root, asSet(false, "branch:feat/Held")); err != nil {
		t.Fatalf("a legitimate change was refused: %v", err)
	}
	want := map[string]map[string]string{"superseded": {"feat/held": tipA}}
	if got := headsOnDisk(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("tips file = %v, want %v", got, want)
	}
	if got := checklist.Read(root).Checklist.Items[0].DroppedHeads; len(got) != 0 {
		t.Errorf("the respelt branch reads with a tip no drop recorded: %v", got)
	}
}

// TestADropUnderARespeltNameKilledBetweenTheTwoFilesCountsAsOwed: the one write
// that takes an entry out while the list still names its branch. The list's own
// tip for it must not then stand in.
func TestADropUnderARespeltNameKilledBetweenTheTwoFilesCountsAsOwed(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
	plantHeads(t, root, tipA)
	next := droppedList(checklist.Dropped, "")
	next.Items[0].OwnerRefs = []string{"branch:feat/Held"}
	next.Items[0].DroppedHeads = map[string]string{"feat/Held": tipB}
	killedWriting(t, root, next)
	if got := tipRead(t, root); got != "" {
		t.Errorf("after the kill the branch holds tip %q, want none, which counts as owed", got)
	}
}

// TestAKilledWriteOverAnotherReleasesRespellingLeavesTheBranchOwed: v0.19.2
// had respelt a dropped item's branch and put a tip for the new spelling in the
// list. Only the file's entry stops that tip from counting, so an interrupted
// write has to leave the entry in place.
func TestAKilledWriteOverAnotherReleasesRespellingLeavesTheBranchOwed(t *testing.T) {
	root := newRepo(t)
	c := droppedList(checklist.Dropped, "")
	c.Items[0].OwnerRefs = []string{"branch:feat/Held"}
	c.Items[0].DroppedHeads = map[string]string{"feat/Held": tipB}
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, c))
	plantHeads(t, root, tipA)
	owed := func(when string) {
		t.Helper()
		if got := checklist.Read(root).Checklist.Items[0].DroppedHeads; len(got) != 0 {
			t.Errorf("%s the branch reads with a tip no drop recorded: %v", when, got)
		}
	}
	owed("before the write")
	next := c
	next.Items = []checklist.Item{c.Items[0]}
	next.Items[0].DroppedHeads = nil
	killedWriting(t, root, next)
	owed("after the kill")
}

// TestACutOffDropOverARespeltListAppliesItsOwnCommit: an earlier change wrote
// the other capitalisation into checklist.json, on an item that stays dropped.
// What a drop records then holds even if it dies between the two files.
func TestACutOffDropOverARespeltListAppliesItsOwnCommit(t *testing.T) {
	root := newRepo(t)
	c := droppedList(checklist.Dropped, "")
	c.Items[0].OwnerRefs = []string{"branch:feat/Held"}
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, c))
	plantHeads(t, root, tipA)
	next := c
	next.Items = []checklist.Item{c.Items[0]}
	next.Items[0].DroppedHeads = map[string]string{"feat/Held": tipB}
	killedWriting(t, root, next)
	want := map[string]string{"feat/Held": tipB}
	if got := checklist.Read(root).Checklist.Items[0].DroppedHeads; !reflect.DeepEqual(got, want) {
		t.Errorf("after the kill the item reads commits %v, want %v", got, want)
	}
	if got := headsOnDisk(t, root)["superseded"]; !reflect.DeepEqual(got, want) {
		t.Errorf("after the kill the tips file holds %v, want %v", got, want)
	}
}

// TestARespeltBranchKeepsItsEntry: the entry counts for nothing under the
// other spelling, counts again once the recorded name is put back, and stays
// when the list names neither.
func TestARespeltBranchKeepsItsEntry(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	presentTip(t, tipB)
	kept := map[string]map[string]string{"superseded": {"feat/held": tipA}}
	for _, step := range []struct {
		name   string
		change func(checklist.Result) (checklist.Checklist, error)
		want   map[string]map[string]string
		read   string // the tip read for feat/held, "" for none at all
	}{
		{"the respelling", asSet(false, "branch:feat/Held"), kept, ""},
		{"a later write", keepAsItIs, kept, ""},
		{"the recorded name put back", asSet(false, "branch:feat/held"), kept, tipA},
		{"the references cleared", asSet(false), kept, ""},
		{"the write after", keepAsItIs, kept, ""},
	} {
		if err := checklist.Update(root, step.change); err != nil {
			t.Fatal(err)
		}
		if got := headsOnDisk(t, root); !reflect.DeepEqual(got, step.want) {
			t.Errorf("after %s the tips file holds %v, want %v", step.name, got, step.want)
		}
		got := checklist.Read(root).Checklist.Items[0].DroppedHeads
		if step.read == "" && len(got) != 0 || got["feat/held"] != step.read {
			t.Errorf("after %s the item reads tips %v, want feat/held at %q alone", step.name, got, step.read)
		}
	}
}
