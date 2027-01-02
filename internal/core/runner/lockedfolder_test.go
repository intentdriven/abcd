package runner

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	testPrefix = "abcd-review-"
	testMark   = "made by this test\n"
)

// leftFolder is a folder of the prefix in tmp as a run leaves one when it is
// killed: its lock holds mark and nobody holds it.
func leftFolder(t *testing.T, tmp, name, mark string) string {
	t.Helper()
	dir := filepath.Join(tmp, testPrefix+name)
	if err := os.MkdirAll(filepath.Join(dir, "project", "deep"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{"lock": mark, "project/a.txt": "a\n", "project/deep/b.txt": "b\n"} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(path)), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func standing(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// lockHeld reports whether the lock of dir is there and held.
func lockHeld(t *testing.T, dir string) bool {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "lock"))
	if err != nil {
		return false
	}
	defer f.Close()
	return fsutil.TryLockFile(f) != nil
}

// watchRemoval calls see at every folder a removal is about to walk, and counts
// them.
func watchRemoval(t *testing.T, see func()) *int {
	t.Helper()
	was := gateVetted
	t.Cleanup(func() { gateVetted = was })
	walked := 0
	gateVetted = func(*os.Root, string) { walked++; see() }
	return &walked
}

// A sweep removes what a killed run left, and nothing else of the prefix: not a
// folder that does not show it was made as one, and not one another account
// could have written into.
func TestASweepRemovesOnlyAFolderMadeAsOne(t *testing.T) {
	tmp := t.TempDir()
	dead := leftFolder(t, tmp, "1", testMark)
	foreign := leftFolder(t, tmp, "notes", "")
	other := leftFolder(t, tmp, "other", "some other text\n")
	longer := leftFolder(t, tmp, "longer", testMark+"and more\n")
	open := leftFolder(t, tmp, "open", testMark)
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	asFolder := filepath.Join(tmp, testPrefix+"folder-lock")
	if err := os.MkdirAll(filepath.Join(asFolder, "lock", "kept"), 0o700); err != nil {
		t.Fatal(err)
	}
	// A lock that is a link to a file holding the words.
	linked := leftFolder(t, tmp, "linked", testMark)
	if err := os.Rename(filepath.Join(linked, "lock"), filepath.Join(linked, "real")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(linked, "lock")); err != nil {
		t.Fatal(err)
	}
	alive := leftFolder(t, tmp, "alive", testMark)
	held, err := os.Open(filepath.Join(alive, "lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := fsutil.TryLockFile(held); err != nil {
		t.Fatal(err)
	}

	SweepLockedFolders(tmp, testPrefix, "lock", testMark)

	if standing(dead) {
		t.Error("the killed run's folder still stands")
	}
	for _, dir := range []string{foreign, other, longer, open, linked, alive} {
		if !standing(filepath.Join(dir, "project", "deep", "b.txt")) {
			t.Errorf("%s was removed", filepath.Base(dir))
		}
	}
	if !standing(filepath.Join(asFolder, "lock", "kept")) {
		t.Error("a folder whose lock is a folder was removed")
	}
}

// Both removals keep the folder's lock for as long as they work and delete the
// lock file after everything else, so a removal that stops half way leaves a
// folder that is still recognised.
func TestTheLockIsTheLastThingToGo(t *testing.T) {
	for name, remove := range map[string]func(t *testing.T, tmp, dir string){
		"the sweep": func(_ *testing.T, tmp, _ string) { SweepLockedFolders(tmp, testPrefix, "lock", testMark) },
		"the run's own": func(t *testing.T, _, dir string) {
			f, err := os.Open(filepath.Join(dir, "lock"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = f.Close() })
			if err := fsutil.TryLockFile(f); err != nil {
				t.Fatal(err)
			}
			made, err := os.Lstat(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := RemoveLockedFolder(dir, "lock", made); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			tmp := t.TempDir()
			dir := leftFolder(t, tmp, "1", testMark)
			walked := watchRemoval(t, func() {
				if !lockHeld(t, dir) {
					t.Error("the folder is being removed with its lock gone or free")
				}
			})
			remove(t, tmp, dir)
			if *walked == 0 || standing(dir) {
				t.Errorf("walked %d folders; the folder stands: %v", *walked, standing(dir))
			}
		})
	}
}

// A run removes only the folder it made: one put in its place is left, and a
// link put there is not followed.
func TestARunLeavesAFolderPutInItsPlace(t *testing.T) {
	tmp := t.TempDir()
	dir := leftFolder(t, tmp, "1", testMark)
	made, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(tmp, "moved")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	other := leftFolder(t, tmp, "1", testMark)
	if err := RemoveLockedFolder(other, "lock", made); err == nil || !standing(filepath.Join(other, "project", "a.txt")) {
		t.Errorf("the folder put in its place: %v", err)
	}
	if err := os.RemoveAll(other); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, dir); err != nil {
		t.Fatal(err)
	}
	if err := RemoveLockedFolder(dir, "lock", made); err == nil || !standing(filepath.Join(moved, "project", "a.txt")) {
		t.Errorf("a link put in its place: %v", err)
	}
}

// A sweep is bounded in time: one whose time is up removes nothing further.
func TestASweepEndsWhenItsTimeIsUp(t *testing.T) {
	tmp := t.TempDir()
	dir := leftFolder(t, tmp, "1", testMark)
	was := gateRemoveFor
	t.Cleanup(func() { gateRemoveFor = was })
	gateRemoveFor = -1
	SweepLockedFolders(tmp, testPrefix, "lock", testMark)
	if !standing(filepath.Join(dir, "project", "a.txt")) {
		t.Error("a sweep with no time left removed a folder's content")
	}
}
