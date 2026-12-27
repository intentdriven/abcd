package checklist_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// unlooked_test.go — a look that fails tells nothing of what is at a name, and a
// move taken back keeps every entry where a read finds it.

// blindTo fails each look at a name fails picks, and returns the restore.
func blindTo(fails func(name string) bool) (restore func()) {
	return checklist.SwapLookForTest(func(r *os.Root, name string) (os.FileInfo, error) {
		if fails(name) {
			return nil, &os.PathError{Op: "lstat", Path: name, Err: syscall.EIO}
		}
		return r.Lstat(name)
	})
}

// takenFile says name is where a move put what it took, and a file is there.
func takenFile(root, name string) bool {
	if !strings.Contains(name, "checklist.taken-") {
		return false
	}
	_, err := os.Lstat(abs(root, name))
	return err == nil
}

// shows checks a read lists an entry of each title.
func shows(t *testing.T, root string, said error, titles ...string) {
	t.Helper()
	res := checklist.Read(root)
	var got []string
	for _, it := range res.Checklist.Items {
		got = append(got, it.Title)
	}
	for _, title := range titles {
		if !slices.Contains(got, title) {
			t.Errorf("a read no longer lists %q, only %q (%s)\nthe write said: %v\nnames: %v",
				title, got, res.Reason, said, namesIn(t, root))
		}
	}
}

// Every look at the taken file fails until the move turns back.
func TestAMoveThatCannotLookAtWhatItTookPutsItBack(t *testing.T) {
	old := listAt("10", open("first", "First"))
	for what, plantCopy := range map[string]func(*testing.T, string){
		"no copy": func(t *testing.T, root string) {
			if err := os.Remove(abs(root, mirrorRel)); err != nil {
				t.Fatal(err)
			}
		},
		"a copy a write behind": func(t *testing.T, root string) {
			plant(t, abs(root, mirrorRel), marshal(t, listAt("05")))
		},
	} {
		t.Run(what, func(t *testing.T) {
			root := unmoved(t, old)
			plantCopy(t, root)
			before := tierFiles(t, root)
			dark := false
			defer blindTo(func(name string) bool { return dark && takenFile(root, name) })()
			defer checklist.SwapStepForTest(func(step string) error {
				switch step {
				case "remove-old":
					dark = true
				case "put-back":
					dark = false
				}
				return nil
			})()
			err := addEntry(root, "added")
			if !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) {
				t.Fatalf("want a refusal to be run again, nothing written: %v", err)
			}
			if strings.Contains(err.Error(), "is not as the change read it") ||
				!strings.Contains(err.Error(), "could not be examined") {
				t.Errorf("the refusal does not say the look failed: %v", err)
			}
			shows(t, root, err, "First")
			after := tierFiles(t, root)
			delete(after, shortName(untoldRel))
			delete(before, shortName(untoldRel))
			for name := range before {
				if after[name] != before[name] {
					t.Errorf("%s is not as it was: %v", name, namesIn(t, root))
				}
			}
			if len(after) != len(before) {
				t.Errorf("names were added: %v", namesIn(t, root))
			}
		})
	}
}

// Only the look straight after the old file is taken fails; the step is still
// reversed when a later one stops the move.
func TestOneFailedLookAfterTheTakingLeavesItReversible(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	before := tierFiles(t, root)
	taking, failed := false, false
	defer blindTo(func(name string) bool {
		if !taking || failed || !takenFile(root, name) {
			return false
		}
		failed = true
		return true
	})()
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "remove-old" {
			taking = true
		}
		if step == "mkdir" {
			return errStop
		}
		return nil
	})()
	err := addEntry(root, "added")
	if !failed {
		t.Fatal("no look was failed")
	}
	if err == nil || !strings.Contains(err.Error(), "; every file is as it was") {
		t.Fatalf("want every file back: %v", err)
	}
	after := tierFiles(t, root)
	delete(after, shortName(untoldRel))
	for name, data := range before {
		if after[name] != data {
			t.Errorf("%s is not as it was: %v", name, namesIn(t, root))
		}
	}
	if len(after) != len(before) {
		t.Errorf("names were added: %v", namesIn(t, root))
	}
}

// The folder cannot be made, and another program has saved where the old file
// was: the list the move wrote stays, so what that file held is still read.
func TestTheListStaysWhereTheOldFileCannotGoBack(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	if err := os.Remove(abs(root, mirrorRel)); err != nil {
		t.Fatal(err)
	}
	theirs := marshal(t, listAt("30", open("theirs", "Theirs")))
	saved := false
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "mkdir" {
			return errStop
		}
		if step == "put-back" && !saved {
			saved = true
			plant(t, abs(root, oldRel), theirs)
		}
		return nil
	})()
	err := addEntry(root, "added")
	if !saved || err == nil {
		t.Fatalf("the move was not taken back: %v", err)
	}
	shows(t, root, err, "First", "Theirs")
}

// Another program saves over the copy as the move is taken back: what only the
// copy held stays where a read finds it.
func TestTheListStaysWhereTheCopyCannotGoBack(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	plant(t, abs(root, liveRel), marshal(t, listAt("20", open("live", "Live"))))
	plant(t, abs(root, mirrorRel), marshal(t, listAt("05", open("copy", "Only the copy"))))
	backs := 0
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "mkdir" {
			return errStop
		}
		if step == "put-back" {
			// The old file goes back first, then the copy.
			if backs++; backs == 2 {
				renameOver(t, root, mirrorRel, marshal(t, listAt("30", open("theirs", "Theirs"))))
			}
		}
		return nil
	})()
	err := addEntry(root, "added")
	if backs < 2 || err == nil {
		t.Fatalf("the move was not taken back: %v", err)
	}
	shows(t, root, err, "First", "Live", "Only the copy")
}

// A move refused because the joined list cannot be saved says once that every
// file is as it was.
func TestAMoveRefusedOverTheJoinSaysSoOnce(t *testing.T) {
	root := newRepo(t)
	one := listAt("20", open("one", strings.Repeat("a", 150)))
	two := listAt("10", open("two", strings.Repeat("b", 150)))
	plant(t, abs(root, liveRel), marshal(t, one))
	plant(t, abs(root, oldRel), marshal(t, two))
	t.Cleanup(checklist.SetReadCapForTest(int64(len(marshal(t, one))) + 60))
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c := res.Checklist
		for i := range c.Items {
			c.Items[i].Title = c.Items[i].ID
		}
		return c, nil
	})
	var unjoined *checklist.JoinError
	if !errors.As(err, &unjoined) {
		t.Fatalf("want the refusal of a join: %v", err)
	}
	if n := strings.Count(strings.ToLower(err.Error()), "every file is as it was"); n != 1 {
		t.Errorf("said %d times: %v", n, err)
	}
}
