package checklist_test

import (
	"bytes"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// way_back_test.go — saves that land between a write's look and its change, at
// moments the sweep does not judge: over the folder and note an undo takes
// away, over a link a move sets aside, over the old list as it is about to be
// taken in a run that then stops, and over a file whose set-aside name could not be taken back at the
// first try. Nothing another program saved is moved or removed, and the only name a file has left is not
// taken from it.

func TestUndoingAMoveLeavesASaveAtTheFolderItMade(t *testing.T) {
	note := oldRel + "/the-list-has-moved.txt"
	theirs := []byte("another program's own\n")
	there := func(root, rel string) os.FileInfo {
		fi, err := os.Lstat(abs(root, rel))
		if err != nil {
			return nil
		}
		return fi
	}
	for name, c := range map[string]struct {
		rel string
		// save writes over rel once the way back has reached it, and says
		// whether it has.
		save func(t *testing.T, root string) bool
	}{
		"over the note": {rel: note, save: func(t *testing.T, root string) bool {
			if there(root, note) == nil {
				return false
			}
			plant(t, abs(root, note), theirs)
			return true
		}},
		"in the folder's place": {rel: oldRel, save: func(t *testing.T, root string) bool {
			if fi := there(root, oldRel); fi == nil || !fi.IsDir() || there(root, note) != nil {
				return false
			}
			if err := os.Remove(abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, oldRel), theirs)
			return true
		}},
	} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
			saved := false
			restore := checklist.SwapStepForTest(func(step string) error {
				switch {
				case step == "write-list":
					return errors.New("no room")
				case step == "put-back" && !saved:
					saved = c.save(t, root)
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "added")
			if err == nil || !saved {
				t.Fatalf("the write answered %v, saved over on the way back: %v", err, saved)
			}
			if got, rerr := os.ReadFile(abs(root, c.rel)); rerr != nil || !bytes.Equal(got, theirs) {
				t.Fatalf("what was saved at %s is gone: %q %v\nsaid: %v", c.rel, got, rerr, err)
			}
			if !strings.Contains(err.Error(), path.Base(c.rel)) {
				t.Errorf("the refusal does not name %s: %v", path.Base(c.rel), err)
			}
		})
	}
}

func TestAMoveSetsAsideOnlyTheLinkItJudged(t *testing.T) {
	theirs := []byte("another program's own\n")
	for _, at := range []string{"set-aside", "aside-unlink"} {
		t.Run(at, func(t *testing.T) {
			root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
			elsewhere := filepath.Join(t.TempDir(), "elsewhere")
			plant(t, elsewhere, []byte("not a list\n"))
			if err := os.Remove(abs(root, mirrorRel)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, abs(root, mirrorRel)); err != nil {
				t.Fatal(err)
			}
			saved := false
			restore := checklist.SwapStepForTest(func(step string) error {
				if fi, err := os.Lstat(abs(root, mirrorRel)); step == at && !saved && err == nil && fi.Mode()&os.ModeSymlink != 0 {
					if err := os.Remove(abs(root, mirrorRel)); err != nil {
						t.Fatal(err)
					}
					plant(t, abs(root, mirrorRel), theirs)
					saved = true
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "added")
			if err == nil || !saved {
				t.Fatalf("the write answered %v, saved over as the link was set aside: %v", err, saved)
			}
			if got, rerr := os.ReadFile(abs(root, mirrorRel)); rerr != nil || !bytes.Equal(got, theirs) {
				t.Fatalf("what was saved at %s is gone: %q %v\nsaid: %v", mirrorRel, got, rerr, err)
			}
			if !strings.Contains(err.Error(), path.Base(mirrorRel)) {
				t.Errorf("the refusal does not name %s: %v", path.Base(mirrorRel), err)
			}
		})
	}
}

func TestASetAsideNameStaysOnceItIsTheOnlyOne(t *testing.T) {
	root := newRepo(t)
	unreadable, theirs := []byte("{"), []byte("another program's own\n")
	plant(t, abs(root, liveRel), unreadable)
	tries := 0
	restore := checklist.SwapStepForTest(func(step string) error {
		if step != "aside-unlink" {
			return nil
		}
		tries++
		if tries == 1 {
			return errors.New("not permitted")
		}
		other := filepath.Join(t.TempDir(), "theirs")
		plant(t, other, theirs)
		if err := os.Rename(other, abs(root, liveRel)); err != nil {
			t.Fatal(err)
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil || tries != 2 {
		t.Fatalf("the write answered %v after %d tries at the set-aside name", err, tries)
	}
	if got := readFile(t, abs(root, liveRel)); !bytes.Equal(got, theirs) {
		t.Errorf("what was saved at %s reads %q", liveRel, got)
	}
	for _, data := range tierFiles(t, root) {
		if data == string(unreadable) {
			return
		}
	}
	t.Fatalf("no file holds what was set aside\nsaid: %v", err)
}

// The read of the taken file would put it back, so the run stops there: what
// was not judged must not have left its name by then.
func TestAMoveTakesTheOldListOnlyAsItWasJudged(t *testing.T) {
	theirs := marshal(t, listAt("30", entry("foreign-mark", "Saved by another program", checklist.Working)))
	root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
	saved := false
	restore := checklist.SwapStepForTest(func(step string) error {
		switch step {
		case "remove-old":
			saved = true
			renameOver(t, root, oldRel, theirs)
		case "read-taken":
			panic(killed{step})
		}
		return nil
	})
	defer restore()
	func() {
		// Deferred first, so it is undone after the panic is recovered.
		defer holdCollections()()
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(killed); !ok {
					panic(p)
				}
			}
		}()
		_ = addEntry(root, "added")
	}()
	if !saved {
		t.Fatal("the move did not come to the old list")
	}
	if got, err := os.ReadFile(abs(root, oldRel)); err != nil || !bytes.Equal(got, theirs) {
		t.Errorf("what was saved at the old name is not there: %q %v", got, err)
	}
}

func TestASaveOverTheRecordAsItIsSetAsideGetsNoSecondName(t *testing.T) {
	theirs := []byte("another program's own\n")
	root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
	record := abs(root, checklist.UntoldRelPath)
	plant(t, record, []byte("{"))
	saved := false
	restore := checklist.SwapStepForTest(func(step string) error {
		if step == "set-aside-record" && !saved {
			saved = true
			renameOver(t, root, checklist.UntoldRelPath, theirs)
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil || !saved {
		t.Fatalf("the write answered %v, saved: %v", err, saved)
	}
	for name, data := range tierFiles(t, root) {
		if data == string(theirs) && name != filepath.Base(record) {
			t.Errorf("what was saved over the record is %s as well\nsaid: %v", name, err)
		}
	}
	if got := readFile(t, record); !bytes.Equal(got, theirs) {
		t.Errorf("what was saved over the record reads %q", got)
	}
}

func TestASaveOverTheRecordLeavesTheOneReplacedItsName(t *testing.T) {
	theirs := []byte("another program's own\n")
	root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
	record := abs(root, checklist.UntoldRelPath)
	plant(t, record, []byte("{"))
	saved := false
	restore := checklist.SwapStepForTest(func(step string) error {
		switch step {
		case "write-untold":
			return errors.New("no room")
		case "aside-unlink":
			saved = true
			renameOver(t, root, checklist.UntoldRelPath, theirs)
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil || !saved {
		t.Fatalf("the write answered %v, saved: %v", err, saved)
	}
	kept := ""
	for name, data := range tierFiles(t, root) {
		if data == "{" {
			kept = name
		}
	}
	if kept == "" {
		t.Fatalf("the record the reader refused is in no file\nsaid: %v", err)
	}
	if !strings.Contains(err.Error(), kept) {
		t.Errorf("the refusal does not name %s: %v", kept, err)
	}
	if got := readFile(t, record); !bytes.Equal(got, theirs) {
		t.Errorf("what was saved over the record reads %q", got)
	}
}

// Where the list's name was a link, the write renames it to a kept name, and a
// refusal after that leaves it so: the message names it and claims no
// untouched checkout.
func TestARefusalAfterTheRenameSaysWhereTheLinkAtTheListsNameWent(t *testing.T) {
	root := newRepo(t)
	if err := os.Mkdir(abs(root, oldRel), 0o700); err != nil {
		t.Fatal(err)
	}
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	plant(t, elsewhere, []byte("not a list\n"))
	if err := os.Symlink(elsewhere, abs(root, liveRel)); err != nil {
		t.Fatal(err)
	}
	saveAt(t, root, "write-list-mirror", mirrorRel, saidByAnother(t))
	err := addEntry(root, "added")
	if !errors.Is(err, checklist.ErrChanged) {
		t.Fatalf("the write was not refused as changed: %v", err)
	}
	kept := slices.DeleteFunc(namesIn(t, root), func(n string) bool {
		to, lerr := os.Readlink(abs(root, checklist.TierRelPath+"/"+n))
		return lerr != nil || to != elsewhere
	})
	if len(kept) != 1 {
		t.Fatalf("the link is not kept: %v", namesIn(t, root))
	}
	if !checklist.Wrote(err) || strings.Contains(err.Error(), "nothing was written") {
		t.Errorf("the error claims no change: %v", err)
	}
	if !strings.Contains(err.Error(), kept[0]) {
		t.Errorf("the error does not say where the link went: %v", err)
	}
}
