package checklist_test

import (
	"errors"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// half_step_test.go — a way back answers for what the change put somewhere: a
// step that wrote nothing is always undone, and one that wrote stays held to
// what a read can still find.

// threeThatDiffer is a list not yet moved, with drop commits inside an item,
// beside a list and a copy that each hold something else.
func threeThatDiffer(t *testing.T) string {
	t.Helper()
	root := unmoved(t, droppedList(checklist.Dropped, tipA))
	plant(t, abs(root, liveRel), marshal(t, listAt("20", open("live", "Live"))))
	plant(t, abs(root, mirrorRel), marshal(t, listAt("05", open("copy", "Only the copy"))))
	plantHeads(t, root, tipB)
	return root
}

// A write that stops at any of the files it replaces leaves every file as it
// was, the ones it had not yet written among them. At the last one a stop in
// place of the write leaves the list written, so there a look fails instead,
// which refuses it with the copy written once already.
func TestAStoppedWriteOfAnyFileIsUndone(t *testing.T) {
	for _, at := range []string{"write-tips", "write-live", "write-mirror", "write-list", "write-list-mirror"} {
		t.Run(at, func(t *testing.T) {
			root := threeThatDiffer(t)
			before := tierFiles(t, root)
			reached, blinded := false, false
			defer checklist.SwapStepForTest(func(step string) error {
				if step == at {
					reached = true
					if at != "write-list-mirror" {
						return errStop
					}
				}
				return nil
			})()
			defer blindTo(func(name string) bool {
				if !reached || blinded || at != "write-list-mirror" || name != mirrorRel {
					return false
				}
				blinded = true
				return true
			})()
			err := addEntry(root, "added")
			if !reached {
				t.Fatalf("the write never reached %s", at)
			}
			if err == nil || checklist.Wrote(err) {
				t.Fatalf("want nothing written: %v", err)
			}
			after := tierFiles(t, root)
			delete(after, shortName(untoldRel))
			delete(before, shortName(untoldRel))
			if !maps.Equal(before, after) {
				t.Errorf("files changed: %v\n%v", namesIn(t, root), err)
			}
		})
	}
}

// The drop tips the move wrote stay while the list that carried the commit is
// not back at its name. With no last good copy, only the old file carried it.
func TestTheTipsStayWhereTheOldFileCannotGoBack(t *testing.T) {
	root := unmoved(t, droppedList(checklist.Dropped, tipA))
	if err := os.Remove(abs(root, mirrorRel)); err != nil {
		t.Fatal(err)
	}
	saved := false
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "mkdir" {
			return errStop
		}
		if step == "put-back" && !saved {
			saved = true
			plant(t, abs(root, oldRel), marshal(t, listAt("30", open("theirs", "Theirs"))))
		}
		return nil
	})()
	err := addEntry(root, "added")
	if !saved || err == nil {
		t.Fatalf("the move was not taken back: %v", err)
	}
	wantRecorded(t, root)
	shows(t, root, err, "The superseded stack", "Theirs")
}

// A write that left the list's bytes as they were has nothing of its own there,
// so a copy saved over does not make the list keep a change.
func TestAChangeOfNoBytesIsNotSaidToBeKept(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("20", open("one", "One"), open("two", "Two"))); err != nil {
		t.Fatal(err)
	}
	// The copy is a write behind, holding nothing the list lacks.
	plant(t, abs(root, mirrorRel), marshal(t, listAt("10", open("one", "One"))))
	list := tierFiles(t, root)[shortName(liveRel)]
	saved := false
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "write-list-mirror" && !saved {
			saved = true
			renameOver(t, root, mirrorRel, marshal(t, listAt("30", open("theirs", "Theirs"))))
		}
		return nil
	})()
	err := rewrite(root)
	if !saved || !errors.Is(err, checklist.ErrChanged) {
		t.Fatalf("want the refusal of a changed file: %v", err)
	}
	if got := tierFiles(t, root)[shortName(liveRel)]; got != list {
		t.Fatalf("the write changed the list's bytes, so this asks nothing:\n%s\nwas\n%s", got, list)
	}
	if checklist.Wrote(err) || strings.Contains(err.Error(), "keeps this change") {
		t.Errorf("the refusal says the list keeps a change: %v", err)
	}
}

// Another program saves at a name the move has copied and not yet written: its
// file and the copy both stay, and nothing says the write had put anything
// there.
func TestASaveAtANameNotYetWrittenIsSaidTruly(t *testing.T) {
	root := threeThatDiffer(t)
	theirs := marshal(t, listAt("30", open("theirs", "Theirs")))
	saved := false
	defer checklist.SwapStepForTest(func(step string) error {
		if step == "write-live" && !saved {
			saved = true
			renameOver(t, root, liveRel, theirs)
		}
		return nil
	})()
	err := addEntry(root, "added")
	if !saved || !errors.Is(err, checklist.ErrChanged) {
		t.Fatalf("want the refusal of a changed file: %v", err)
	}
	if !strings.Contains(err.Error(), "so left alone: "+shortName(liveRel)) || strings.Contains(err.Error(), "left there") {
		t.Errorf("the refusal speaks of what the write put there: %v", err)
	}
	if got := tierFiles(t, root)[shortName(liveRel)]; got != string(theirs) {
		t.Errorf("their save did not stay: %q", got)
	}
	shows(t, root, err, "Theirs", "The superseded stack")
}
