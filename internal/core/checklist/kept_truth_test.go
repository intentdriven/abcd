package checklist_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_truth_test.go — what a move says of the files it keeps holds however it
// came to keep them, and its note of them is one a later read accepts.

// takenNames is the files in the tier under the name a move gives what it takes.
func takenNames(t *testing.T, root string) []string {
	t.Helper()
	return slices.DeleteFunc(namesIn(t, root), func(n string) bool { return !strings.HasPrefix(n, "checklist.taken-") })
}

// atRemoval sets up what goes wrong, from the moment a write is about to remove
// what a move took: fault does it, or names a file that can no longer be opened.
func atRemoval(fault func() (unopened string, err error)) (restore func()) {
	unopened := ""
	restoreStep := checklist.SwapStepForTest(func(step string) error {
		if step != checklist.DropTakenStepForTest {
			return nil
		}
		name, err := fault()
		unopened = name
		return err
	})
	restoreOpen := checklist.SwapOpenForTest(func(r *os.Root, name string, flag int, perm os.FileMode) (*os.File, error) {
		if unopened != "" && strings.Contains(name, unopened) {
			return nil, errors.New("busy")
		}
		return r.OpenFile(name, flag, perm)
	})
	return func() {
		restoreOpen()
		restoreStep()
	}
}

// What a move took stays where its removal did not go through, and is spoken of
// only where a look showed that something is not held. Otherwise the question is
// still open, for the next write to settle.
func TestARemovalThatFailedIsSpokenOfOnlyWhereSomethingIsNotHeld(t *testing.T) {
	withoutGit(t)
	cases := map[string]struct {
		fault func(t *testing.T, root string) (string, error)
		held  bool
	}{
		"removing it does not go through": {fault: func(*testing.T, string) (string, error) { return "", errors.New("busy") }},
		"the list cannot be opened": {fault: func(*testing.T, string) (string, error) {
			return "checklist.live.json", nil
		}},
		"the taken file cannot be opened": {fault: func(*testing.T, string) (string, error) {
			return "checklist.taken-", nil
		}},
		"the taken file was written to": {held: true, fault: func(t *testing.T, root string) (string, error) {
			plant(t, abs(root, checklist.TierRelPath+"/"+takenNames(t, root)[0]), marshal(t, listAt("20", open("late", "Late"))))
			return "", nil
		}},
		"the list is gone": {held: true, fault: func(t *testing.T, root string) (string, error) {
			if err := os.Remove(abs(root, liveRel)); err != nil {
				t.Fatal(err)
			}
			return "", nil
		}},
	}
	for what, tc := range cases {
		for _, earlier := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, taken by an earlier move %v", what, earlier), func(t *testing.T) {
				root := unmoved(t, listAt("10", open("first", "First")))
				if earlier {
					killedAt(t, root, checklist.DropTakenStepForTest)
				}
				restore := atRemoval(func() (string, error) { return tc.fault(t, root) })
				var beside checklist.Beside
				err := addEntry(root, "added", &beside)
				restore()
				if err != nil {
					t.Fatal(err)
				}
				taken := takenNames(t, root)
				if len(taken) != 1 {
					t.Fatalf("the taken file is not kept: %v", namesIn(t, root))
				}
				said := beside.Differed()
				if tc.held {
					if !strings.Contains(said, taken[0]) {
						t.Errorf("the write does not name %s: %q", taken[0], said)
					}
					return
				}
				if strings.Contains(said, taken[0]) || len(beside.Held) != 0 {
					t.Errorf("the write speaks of a file nothing showed to be short of: %q", said)
				}
				if res := checklist.Read(root); len(res.Untold.Held) != 0 {
					t.Errorf("a read speaks of it: %s", res.Reason)
				}
				var next checklist.Beside
				if err := addEntry(root, "again", &next); err != nil {
					t.Fatal(err)
				}
				if left := takenNames(t, root); len(left) != 0 || len(next.Held) != 0 {
					t.Errorf("the next write does not judge it: left %v, said %q", left, next.Differed())
				}
			})
		}
	}
}

// A copy of a file as it was that outlives a successful change, its removal
// having failed, is named without any claim about how that change ended.
func TestACopyThatStaysAfterASavedChangeIsNotCalledUnfinished(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	restore := checklist.SwapStepForTest(func(step string) error {
		if step == "drop-held" {
			return errors.New("busy")
		}
		return nil
	})
	var beside checklist.Beside
	err := addEntry(root, "added", &beside)
	restore()
	if err != nil {
		t.Fatal(err)
	}
	wantIDs(t, "the list", checklist.Read(root).Checklist, "first", "added")
	if len(beside.Before) == 0 {
		t.Fatalf("no copy stayed: %v", namesIn(t, root))
	}
	said := beside.Differed()
	for _, rel := range beside.Before {
		if !strings.Contains(said, rel) {
			t.Errorf("%s is not named: %q", rel, said)
		}
	}
	if strings.Contains(said, "did not finish") {
		t.Errorf("a saved change is called unfinished: %q", said)
	}
}

// A note that holds as many taken files as it has room for takes one more and
// is still one a read accepts, with every file on it.
func TestTheNoteOfKeptFilesStaysReadableWithManyTaken(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	var names, entries []string
	for i := range 64 {
		name := fmt.Sprintf("checklist.taken-20260101T000000Z-%d.json", i+2)
		// A mode the reader refuses, so no write judges it.
		rel := checklist.TierRelPath + "/" + name
		plant(t, abs(root, rel), []byte("{}"))
		if err := os.Chmod(abs(root, rel), fs.FileMode(0o644)); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
		entries = append(entries, `{"name":"`+name+`","kind":"taken"}`)
	}
	plant(t, abs(root, checklist.UntoldRelPath),
		[]byte(`{"schema":"abcd/checklist-untold/v1","files":[`+strings.Join(entries, ",")+`]}`+"\n"))

	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	if beside.Older {
		t.Errorf("the write says the note has left files out: %q", beside.Differed())
	}
	if res := checklist.Read(root); res.Untold.Unread != "" {
		t.Errorf("the note is not read: %s", res.Reason)
	}
	note := tierFiles(t, root)["checklist.untold.json"]
	for _, name := range names {
		if !strings.Contains(note, name) {
			t.Errorf("%s is off the note", name)
		}
	}
	var next checklist.Beside
	if err := addEntry(root, "again", &next); err != nil {
		t.Fatal(err)
	}
	if len(next.Records) != 0 {
		t.Errorf("the next write set the note aside: %v", next.Records)
	}
}

// What a write renamed out of the way is not put down to an earlier write where
// that write could then not be taken back whole.
func TestAFileThisWriteSetAsideIsNotCalledAnEarlierOne(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	plant(t, abs(root, liveRel), []byte("{"))
	restore := checklist.SwapStepForTest(func(step string) error {
		if step == "block" {
			// Another program saves at both names, so neither goes back.
			plant(t, abs(root, liveRel), []byte("theirs"))
			return errors.New("no room")
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil {
		t.Fatal("the write was not refused")
	}
	if !strings.Contains(err.Error(), "checklist.unreadable-") {
		t.Errorf("the refusal does not name what was set aside: %v", err)
	}
	if strings.Contains(err.Error(), "An earlier write set aside") {
		t.Errorf("this write's own file is called an earlier one's: %v", err)
	}
}

// What is said of such a file stays true once the secret has been edited out of
// it: nothing looks in it again.
func TestWhatIsSaidOfASecretFileHoldsAfterItIsEdited(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), marshal(t, listAt("30", open("first", token()))))
	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	if len(beside.Secrets) != 1 {
		t.Fatalf("no file is named for its secret: %q", beside.Differed())
	}
	plant(t, abs(root, beside.Secrets[0]), []byte("{}"))
	said := checklist.Read(root).Reason
	for _, want := range []string{"A secret is why " + beside.Secrets[0], "the person's"} {
		if !strings.Contains(said, want) {
			t.Errorf("a later read does not say %q: %s", want, said)
		}
	}
	if strings.Contains(said, "still holds") {
		t.Errorf("a later read says what the file holds now: %s", said)
	}
}
