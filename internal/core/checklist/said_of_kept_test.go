package checklist_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// said_of_kept_test.go — what a refusal and a read say of what is kept and of
// what was there.

// savedBeforeTheList has another program save the list as the write is about
// to.
func savedBeforeTheList(t *testing.T, root string) {
	t.Helper()
	foreign, done := saidByAnother(t), false
	t.Cleanup(checklist.SwapStepForTest(func(name string) error {
		if name == "write-list" && !done {
			done = true
			renameOver(t, root, liveRel, foreign)
		}
		return nil
	}))
}

// Where another program saves the list after a write has made a copy, the
// refusal names the copy, and so does not claim an untouched disk.
func TestARefusalThatNamesACopyItMadeSaysNothingElse(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("20", open("fix", "A"))); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, mirrorRel), marshal(t, listAt("10", open("fix", "Another piece of work"))))
	savedBeforeTheList(t, root)
	err := addEntry(root, "added")
	if !errors.Is(err, checklist.ErrChanged) || !checklist.Wrote(err) || !strings.Contains(err.Error(), "checklist.kept-") {
		t.Fatalf("the refusal does not name the copy: %v", err)
	}
	if strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("an untouched disk is claimed of a file the write made: %v", err)
	}
}

// The same of a move taken back only in part.
func TestAMoveTakenBackInPartDoesNotSayNothingWasWritten(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	savedBeforeTheList(t, root)
	err := addEntry(root, "added")
	if !errors.Is(err, checklist.ErrChanged) || !checklist.Wrote(err) {
		t.Fatalf("the move was not taken back in part: %v", err)
	}
	if strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("an untouched disk is claimed: %v", err)
	}
}

// A move taken back in part does not report an earlier taken file the list
// held all of as holding more, and the file stays on record to be judged.
func TestAMoveTakenBackInPartLeavesAHeldTakenFileToGo(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	killedAt(t, root, checklist.DropTakenStepForTest)
	taken := takenName(t, root)
	if err := os.RemoveAll(abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, oldRel), marshal(t, listAt("20", open("first", "First"), open("later", "Later"))))
	full, saved := errors.New("no room"), false
	foreign := saidByAnother(t)
	restore := checklist.SwapStepForTest(func(name string) error {
		switch {
		case name == "write-list":
			return full
		case name == "put-back" && !saved:
			saved = true
			renameOver(t, root, liveRel, foreign)
		}
		return nil
	})
	var beside checklist.Beside
	err := addEntry(root, "added", &beside)
	restore()
	if !errors.Is(err, full) || !saved || !checklist.Wrote(err) {
		t.Fatalf("the move was not taken back in part: %v, saved %v", err, saved)
	}
	if slices.ContainsFunc(beside.Held, func(rel string) bool { return shortName(rel) == taken }) {
		t.Errorf("says of a file the list held: %s", beside.Differed())
	}
	record := tierFiles(t, root)[shortName(untoldRel)]
	if !strings.Contains(record, `{"name":"`+taken+`","kind":"taken"}`) {
		t.Errorf("the record no longer says it is to be judged: %s", record)
	}
}

// A move taken back puts the old name's file back before it takes the list
// away, so a read that missed it there looks again before it says that no list
// was written.
func TestAReadThatMissedTheOldNameLooksAgain(t *testing.T) {
	root := newRepo(t)
	list := marshal(t, listAt("10", open("first", "First")))
	t.Cleanup(checklist.SwapStepForTest(func(name string) error {
		if name == "read-between" {
			plant(t, abs(root, oldRel), list)
		}
		return nil
	}))
	res := checklist.Read(root)
	if res.Source != checklist.FromFile {
		t.Fatalf("the list there during the read is not shown: %s", res.Reason)
	}
	wantTitles(t, "the read", res.Checklist, map[string]string{"first": "First"})
}
