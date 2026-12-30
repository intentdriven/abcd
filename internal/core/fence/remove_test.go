package fence

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestRemovingChangesNothingOutsideWhenAFolderIsSwapped: a process of the
// launch may still write in the folder while it is removed. Here it waits for
// the removal to be busy in an early folder, and puts a link to a folder
// outside in the place of a later one, which the removal has already listed.
func TestRemovingChangesNothingOutsideWhenAFolderIsSwapped(t *testing.T) {
	top := t.TempDir()
	for try := range 5 {
		at := filepath.Join(top, strconv.Itoa(try))
		victim := filepath.Join(at, "victim")
		locked := filepath.Join(victim, "locked")
		folder := filepath.Join(at, "folder")
		early, later := filepath.Join(folder, "aa"), filepath.Join(folder, "zz")
		for _, dir := range []string{filepath.Join(victim, "sub"), early, later} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		for _, dir := range []string{victim, filepath.Join(victim, "sub")} {
			if err := os.Chmod(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		files := []string{locked, filepath.Join(later, "f")}
		for i := range 3000 {
			files = append(files, filepath.Join(early, strconv.Itoa(i)))
		}
		for _, f := range files {
			if err := os.WriteFile(f, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if runtime.GOOS == "darwin" {
			if out, err := exec.Command("chflags", "uchg", locked).CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chflags", "nouchg", locked).Run() })
		}
		// The mode coming back is how the other process sees the removal at work.
		if err := os.Chmod(early, 0o500); err != nil {
			t.Fatal(err)
		}

		swapped := make(chan bool)
		go func() {
			for {
				fi, err := os.Lstat(early)
				if err != nil {
					swapped <- false
					return
				}
				if fi.Mode().Perm() == 0o700 {
					break
				}
			}
			swapped <- os.Rename(later, filepath.Join(at, "aside")) == nil && os.Symlink(victim, later) == nil
		}()
		err := removeAll(folder)
		made := <-swapped

		for _, dir := range []string{victim, filepath.Join(victim, "sub")} {
			fi, serr := os.Stat(dir)
			if serr != nil {
				t.Fatal(serr)
			}
			if fi.Mode().Perm() != 0o755 {
				t.Errorf("%s, outside the folder removed, has mode %o", dir, fi.Mode().Perm())
			}
		}
		if runtime.GOOS == "darwin" {
			if f, err := os.OpenFile(locked, os.O_WRONLY, 0); err == nil {
				f.Close()
				t.Errorf("%s, outside the folder removed, lost the mark that forbids change", locked)
			}
		}
		if made {
			if err != nil {
				t.Errorf("removing: %v", err)
			}
			gone(t, folder)
			return
		}
	}
	t.Fatal("no swap was made in time")
}

// TestGivingAFoldersRightsBackTakesOnlyAFolder: the one act made on a name
// alone, since a folder with no permission opens to nobody. A file or a link
// put in the folder's place keeps its mode, and so does what the link names.
func TestGivingAFoldersRightsBackTakesOnlyAFolder(t *testing.T) {
	top := t.TempDir()
	outside, file := filepath.Join(top, "outside"), filepath.Join(top, "file")
	locked := filepath.Join(top, "locked")
	for _, dir := range []string{outside, locked} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for p, mode := range map[string]os.FileMode{outside: 0o755, locked: 0} {
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(top, "link")); err != nil {
		t.Fatal(err)
	}
	held, err := os.Open(top)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()

	for _, name := range []string{"file", "link"} {
		if err := giveBack(int(held.Fd()), name); err == nil {
			t.Errorf("%s was taken for a folder", name)
		}
	}
	if err := giveBack(int(held.Fd()), "locked"); err != nil {
		t.Errorf("the folder: %v", err)
	}
	for p, want := range map[string]os.FileMode{outside: 0o755, file: 0o600, locked: 0o700} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != want {
			t.Errorf("%s has mode %o, want %o", p, got, want)
		}
	}
}

// TestAFolderThatIsNotRemovedIsNamedSafely: the launch chose the name of what
// stands in the way, so an error shows no byte of it that a terminal obeys.
func TestAFolderThatIsNotRemovedIsNamedSafely(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only root keeps a file from its folder's owner here")
	}
	for _, form := range []string{"a folder with no state", "a folder that waits to be removed"} {
		t.Run(form, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			if form == "a folder with no state" {
				if err := os.Remove(filepath.Join(folder, stateName)); err != nil {
					t.Fatal(err)
				}
			} else {
				w.commit("new.txt", "by the agent\n")
				b := w.bringer()
				b.at = func(at string) error {
					if at == "removing" {
						return os.ErrDeadlineExceeded
					}
					return nil
				}
				if _, err := w.bring(b, folder); err == nil {
					t.Fatal("the removal was not stopped")
				}
			}
			// A second name and the mark that forbids change: abcd leaves both.
			planted := filepath.Join(folder, ".git", "objects", "x\x1b[2J\u202ey")
			w.write(planted, "x\n")
			if err := os.Link(planted, planted+"-too"); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("chflags", "uchg", planted).CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", folder).Run() })

			_, err := w.bring(w.bringer(), folder)
			if err == nil {
				t.Fatal("the folder was removed")
			}
			if got := err.Error(); strings.ContainsAny(got, "\x1b\u202e") || !strings.Contains(got, "x?[2J?y") {
				t.Errorf("the error reads %q", got)
			}
		})
	}
}

// TestARefusalOverALockSaysWhatToDo: a git that was ended while it wrote leaves
// its lock file. abcd cannot tell that no other git holds it, so it leaves it
// and names it.
func TestARefusalOverALockSaysWhatToDo(t *testing.T) {
	for name, lockOf := range map[string]func(w *world) string{
		"the lane's index": func(w *world) string {
			return filepath.Join(w.mainDir, ".git", "worktrees", filepath.Base(w.tree), "index.lock")
		},
		"the branch": func(w *world) string {
			return filepath.Join(w.mainDir, ".git", "refs", "heads", laneBranch+".lock")
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			folder := w.make()
			tip := w.commit("new.txt", "by the agent\n")
			lock := lockOf(w)
			w.write(lock, "")

			_, err := w.bring(w.bringer(), folder)
			if err == nil {
				t.Fatal("the lock was passed")
			}
			if got := err.Error(); !strings.Contains(got, lock+" is there") || !strings.Contains(got, "remove that file and call again") {
				t.Errorf("the error reads %q", got)
			}
			if _, err := os.Lstat(lock); err != nil {
				t.Errorf("the lock: %v", err)
			}

			if err := os.Remove(lock); err != nil {
				t.Fatal(err)
			}
			if _, err := w.bring(w.bringer(), folder); err != nil {
				t.Fatal(err)
			}
			w.clean(tip)
		})
	}
}
