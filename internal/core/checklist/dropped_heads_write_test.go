package checklist_test

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// dropped_heads_write_test.go — a write whose list does not land leaves the
// commits recorded before it in force (iss-2612241552008275).

// dropAt is a write that records sha as the commit of the first item's drop.
func dropAt(sha string) func(checklist.Result) (checklist.Checklist, error) {
	return func(res checklist.Result) (checklist.Checklist, error) {
		res.Checklist.Items[0].State = checklist.Dropped
		res.Checklist.Items[0].DroppedHeads = map[string]string{"feat/held": sha}
		return res.Checklist, nil
	}
}

// blockTheList puts a folder where the list is, between the write of the tips
// and the write of the list, so the second one returns an error.
func blockTheList(t *testing.T, root string) {
	t.Helper()
	t.Cleanup(checklist.SetAfterDroppedHeadsForTest(func() {
		if err := os.Remove(abs(root, checklist.FileRelPath)); err != nil {
			t.Error(err)
		}
		if err := os.MkdirAll(abs(root, checklist.FileRelPath)+"/in-the-way", 0o700); err != nil {
			t.Error(err)
		}
	}))
}

func TestAFailedListWriteLeavesTheEarlierCommitInForce(t *testing.T) {
	t.Run("a second drop", func(t *testing.T) {
		root := newRepo(t)
		if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
			t.Fatal(err)
		}
		blockTheList(t, root)
		err := checklist.Update(root, dropAt(tipB))
		if err == nil {
			t.Fatal("the write went through over a folder")
		}
		if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
			t.Errorf("after the failed write the file holds %q, want the earlier commit %s", got, tipA)
		}
		if checklist.Wrote(err) {
			t.Errorf("a write that changed nothing is marked as having written: %v", err)
		}
	})
	t.Run("a first drop", func(t *testing.T) {
		root := newRepo(t)
		if err := checklist.WriteForTest(root, droppedList(checklist.Working, "")); err != nil {
			t.Fatal(err)
		}
		blockTheList(t, root)
		if err := checklist.Update(root, dropAt(tipA)); err == nil {
			t.Fatal("the write went through over a folder")
		}
		if _, err := os.Lstat(abs(root, headsRel)); !os.IsNotExist(err) {
			t.Errorf("the failed write left a tips file where there was none: %v", err)
		}
	})
	t.Run("the earlier commit cannot be put back", func(t *testing.T) {
		root := newRepo(t)
		if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
			t.Fatal(err)
		}
		tier := abs(root, checklist.TierRelPath)
		t.Cleanup(func() { _ = os.Chmod(tier, 0o700) })
		t.Cleanup(checklist.SetAfterDroppedHeadsForTest(func() {
			if err := os.Chmod(tier, 0o500); err != nil {
				t.Error(err)
			}
		}))
		err := checklist.Update(root, dropAt(tipB))
		if err == nil || !strings.Contains(err.Error(), "checklist.dropped-heads.json") || !checklist.Wrote(err) {
			t.Errorf("want an error that says the tips file was changed, got %v (marked written %v)", err, checklist.Wrote(err))
		}
	})
}

// TestWritesLandingInsideAReadRetireNothing: the item is dropped with no commit
// recorded, so its branch is owed. A drop that records one and a write that
// takes the item out of dropped both land between the read's two files.
// Neither state retires the branch, so neither may the read.
func TestWritesLandingInsideAReadRetireNothing(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, "")); err != nil {
		t.Fatal(err)
	}
	leave := func(res checklist.Result) (checklist.Checklist, error) {
		res.Checklist.Items[0].State = checklist.Working
		res.Checklist.Items[0].DroppedHeads = nil
		return res.Checklist, nil
	}
	written := false
	t.Cleanup(checklist.SetBetweenReadsForTest(func() {
		// The writes below read too, so the flag is set first.
		if written {
			return
		}
		written = true
		for _, change := range []func(checklist.Result) (checklist.Checklist, error){dropAt(tipA), leave} {
			if err := checklist.Update(root, change); err != nil {
				t.Error(err)
			}
		}
	}))
	res := checklist.Read(root)
	if !written {
		t.Fatal("nothing was written inside the read")
	}
	for _, it := range res.Checklist.Items {
		if it.State == checklist.Dropped && it.DroppedHeads["feat/held"] != "" {
			t.Errorf("the read retires the branch at %s", it.DroppedHeads["feat/held"])
		}
	}
}
