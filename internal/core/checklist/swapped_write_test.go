package checklist_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// swapped_write_test.go — what another program saves by rename at the list, its
// last good copy or the tips' file, once the write has judged the name, is not
// written over: the write refuses, and every other file is as it was.

// renameOver saves data at rel as another program does, by a rename.
func renameOver(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	theirs := abs(root, rel) + ".theirs"
	if err := os.WriteFile(theirs, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(theirs, abs(root, rel)); err != nil {
		t.Fatal(err)
	}
}

// onDisk is each of the three files, nil for one that is not there.
func onDisk(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath, checklist.DroppedHeadsRelPath} {
		data, err := os.ReadFile(abs(root, rel))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		files[rel] = data
	}
	return files
}

func TestAFileRenamedInBeforeItIsWrittenOverIsKept(t *testing.T) {
	theirList := marshal(t, listAt("30", entry("theirs", "Saved by another program", checklist.Working)))
	theirTips := func(was []byte) []byte { return bytes.ReplaceAll(was, []byte(tipA), []byte(tipB)) }
	for _, c := range []struct {
		name, step, rel string
		// gone is a file removed before the write, so it finds no file there.
		gone string
		// keeps says the list keeps the change: what it was made from is the
		// file saved over.
		keeps bool
	}{
		{name: "the tips' file", step: "write-tips", rel: checklist.DroppedHeadsRelPath},
		{name: "the list", step: "write-list", rel: checklist.FileRelPath},
		{name: "the copy", step: "write-list-mirror", rel: checklist.LastGoodRelPath},
		{name: "a list saved where there was none", step: "write-list", rel: checklist.FileRelPath, gone: checklist.FileRelPath},
		{name: "the copy, with no list before", step: "write-list-mirror", rel: checklist.LastGoodRelPath, gone: checklist.FileRelPath,
			keeps: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := droppedRepo(t)
			if c.gone != "" {
				if err := os.Remove(abs(root, c.gone)); err != nil {
					t.Fatal(err)
				}
			}
			want := onDisk(t, root)
			theirs := theirList
			if c.rel == checklist.DroppedHeadsRelPath {
				theirs = theirTips(want[c.rel])
				if bytes.Equal(theirs, want[c.rel]) {
					t.Fatal("their tips are ours")
				}
			}
			want[c.rel] = theirs
			swapped := false
			restore := checklist.SwapStepForTest(func(name string) error {
				if name == c.step && !swapped {
					swapped = true
					renameOver(t, root, c.rel, theirs)
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "mine")
			if !swapped {
				t.Fatalf("the write never reached %s", c.step)
			}
			if !errors.Is(err, checklist.ErrChanged) {
				t.Fatalf("the write answered %v, want the refusal of a changed file", err)
			}
			says := []string{filepath.Base(c.rel), "nothing was written"}
			if c.keeps {
				says[1] = filepath.Base(checklist.FileRelPath) + " keeps this change"
			}
			for _, say := range says {
				if !strings.Contains(err.Error(), say) {
					t.Errorf("the refusal does not say %q: %v", say, err)
				}
			}
			if checklist.Wrote(err) != c.keeps {
				t.Errorf("the refusal is marked as having written: %v, want %v: %v", !c.keeps, c.keeps, err)
			}
			got := onDisk(t, root)
			if c.keeps {
				if !bytes.Contains(got[checklist.FileRelPath], []byte("superseded")) {
					t.Errorf("the list did not keep what the copy held: %q", got[checklist.FileRelPath])
				}
				delete(got, checklist.FileRelPath)
			}
			for rel, data := range got {
				if !bytes.Equal(data, want[rel]) {
					t.Errorf("%s holds %q, want %q", rel, data, want[rel])
				}
			}
			if left, _ := filepath.Glob(abs(root, checklist.TierRelPath) + "/.abcd-tmp-*"); len(left) != 0 {
				t.Errorf("temporary files are left: %v", left)
			}
		})
	}
}

// The write sets an unusable file aside by renaming it. What was saved over
// that name just ahead is what moves, so it goes back.
func TestAFileRenamedInAsItIsSetAsideGoesBack(t *testing.T) {
	theirs := marshal(t, listAt("30", entry("theirs", "Saved by another program", checklist.Working)))
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		t.Run(filepath.Base(rel), func(t *testing.T) {
			root := droppedRepo(t)
			plant(t, abs(root, rel), []byte("{ all that is left of another list"))
			want := onDisk(t, root)
			want[rel] = theirs
			swapped := false
			restore := checklist.SwapStepForTest(func(name string) error {
				if name == "aside-rename" && !swapped {
					swapped = true
					renameOver(t, root, rel, theirs)
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "mine")
			if !swapped {
				t.Fatal("the write set nothing aside")
			}
			if !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) {
				t.Fatalf("the write answered %v, want the refusal of a changed file with nothing written", err)
			}
			for name, data := range onDisk(t, root) {
				if !bytes.Equal(data, want[name]) {
					t.Errorf("%s holds %q, want %q", name, data, want[name])
				}
			}
			if aside := setAside(t, root); len(aside) != 0 {
				t.Errorf("set aside: %v", aside)
			}
		})
	}
}

// A refused write takes back what it saved and nothing else: a file another
// program saved over it since, one that cannot be judged among them, stays and
// is named.
func TestARefusedWriteTakesBackOnlyWhatItSaved(t *testing.T) {
	theirList := marshal(t, listAt("30", entry("theirs", "Saved by another program", checklist.Working)))
	for _, c := range []struct {
		name string
		// At step, theirs is saved over refuses, which the write then refuses,
		// and over stays, which the write had saved.
		step, refuses, stays string
		// open is their file's mode where the reader will not judge it.
		open bool
		gone string
	}{
		{name: "the list, unjudged", step: "write-list-mirror", refuses: checklist.LastGoodRelPath, stays: checklist.FileRelPath, open: true},
		{name: "the list, readable", step: "write-list-mirror", refuses: checklist.LastGoodRelPath, stays: checklist.FileRelPath},
		{name: "the list, where there was none", step: "write-list-mirror", refuses: checklist.LastGoodRelPath, stays: checklist.FileRelPath, open: true, gone: checklist.FileRelPath},
		{name: "the tips' file, unjudged", step: "write-list", refuses: checklist.FileRelPath, stays: checklist.DroppedHeadsRelPath, open: true},
		{name: "the tips' file, readable", step: "write-list", refuses: checklist.FileRelPath, stays: checklist.DroppedHeadsRelPath},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := droppedRepo(t)
			if c.gone != "" {
				if err := os.Remove(abs(root, c.gone)); err != nil {
					t.Fatal(err)
				}
			}
			theirs := theirList
			if c.stays == checklist.DroppedHeadsRelPath {
				theirs = bytes.ReplaceAll(onDisk(t, root)[c.stays], []byte(tipA), []byte(tipB))
			}
			swapped := false
			restore := checklist.SwapStepForTest(func(name string) error {
				if name == c.step && !swapped {
					swapped = true
					renameOver(t, root, c.stays, theirs)
					if c.open {
						chmod(t, abs(root, c.stays), 0o644)
					}
					renameOver(t, root, c.refuses, theirList)
				}
				return nil
			})
			defer restore()
			err := addEntry(root, "mine")
			if !swapped {
				t.Fatalf("the write never reached %s", c.step)
			}
			if !errors.Is(err, checklist.ErrChanged) || !checklist.Wrote(err) {
				t.Fatalf("the write answered %v, want the refusal of a changed file, marked as having left something", err)
			}
			for _, say := range []string{filepath.Base(c.stays), "stays as it is"} {
				if !strings.Contains(err.Error(), say) {
					t.Errorf("the refusal does not say %q: %v", say, err)
				}
			}
			if strings.Contains(err.Error(), "nothing was written") {
				t.Errorf("the refusal says nothing was written: %v", err)
			}
			got := onDisk(t, root)
			for rel, want := range map[string][]byte{c.stays: theirs, c.refuses: theirList} {
				if !bytes.Equal(got[rel], want) {
					t.Errorf("%s holds %q, want %q", rel, got[rel], want)
				}
			}
		})
	}
}
