package checklist_test

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tierFiles is what every name in the local tier holds, the lock aside.
func tierFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	tier := abs(root, checklist.TierRelPath)
	files := map[string]string{}
	err := filepath.WalkDir(tier, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == tier || d.Name() == "checklist.lock" {
			return err
		}
		name := strings.TrimPrefix(p, tier+string(filepath.Separator))
		switch {
		case d.IsDir():
			files[name] = "a folder"
		case d.Type()&fs.ModeSymlink != 0:
			to, err := os.Readlink(p)
			files[name] = "a link to " + to
			return err
		case d.Type()&fs.ModeNamedPipe != 0:
			// Reading one waits for a writer that never comes.
			files[name] = "a pipe"
		default:
			files[name] = string(readFile(t, p))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// movingFixtures are the states a write moves the list from.
func movingFixtures() map[string]func(*testing.T) string {
	held := listAt("10", entry("finish-me", "Finish me", checklist.Working), entry("done-before", "Done before", checklist.Done))
	other := listAt("05", entry("finish-me", "Another title", checklist.Working), entry("live-only", "Live only", checklist.Waiting))
	return map[string]func(*testing.T) string{
		"a list and its copy": func(t *testing.T) string { return unmoved(t, held) },
		"two lists that differ": func(t *testing.T) string {
			root := unmoved(t, held)
			plant(t, abs(root, liveRel), marshal(t, other))
			return root
		},
		"an old list that cannot be read": func(t *testing.T) string {
			root := unmoved(t, held)
			plant(t, abs(root, liveRel), marshal(t, other))
			plant(t, abs(root, oldRel), []byte("{ torn"))
			return root
		},
		"a new list that cannot be read": func(t *testing.T) string {
			root := unmoved(t, held)
			plant(t, abs(root, liveRel), []byte("{ torn"))
			return root
		},
		"a link at the old name": func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, mirrorRel), marshal(t, held))
			if err := os.Symlink("elsewhere.json", abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
			return root
		},
		"a copy alone": func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, mirrorRel), marshal(t, held))
			return root
		},
	}
}

// stepsOfAWrite names the steps one write of root makes.
func stepsOfAWrite(t *testing.T, root string) []string {
	t.Helper()
	var steps []string
	restore := checklist.SwapStepForTest(func(name string) error { steps = append(steps, name); return nil })
	defer restore()
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	return steps
}

// TestARefusedWriteLeavesEveryFileAsItWas fails each step of a write that moves
// the list, up to the change itself, the folder's making among them.
func TestARefusedWriteLeavesEveryFileAsItWas(t *testing.T) {
	withoutGit(t)
	for what, lay := range movingFixtures() {
		steps := stepsOfAWrite(t, lay(t))
		last := slices.Index(steps, "write-list")
		if last < 0 || !slices.Contains(steps[:last], "mkdir") {
			t.Fatalf("%s: steps = %v", what, steps)
		}
		for stop, name := range steps[:last+1] {
			// A note that cannot be written and a pause in the read fail nothing.
			if name == "note" || name == "read-between" {
				continue
			}
			t.Run(what+"/"+name+"-"+string(rune('a'+stop)), func(t *testing.T) {
				root := lay(t)
				before := tierFiles(t, root)
				n := 0
				restore := checklist.SwapStepForTest(func(string) error {
					n++
					if n == stop+1 {
						return errStop
					}
					return nil
				})
				defer restore()
				err := addEntry(root, "added")
				if err == nil {
					t.Fatalf("the write was not stopped before %s", name)
				}
				if checklist.Wrote(err) {
					t.Errorf("the refusal says something was written: %v", err)
				}
				if after := tierFiles(t, root); !maps.Equal(before, after) {
					t.Errorf("files changed\nbefore: %q\nafter:  %q\nerror: %v", before, after, err)
				}
			})
		}
	}
}

// TestAMoveThatCannotBeTakenBackSaysWhereEverythingIs fails the folder's making
// and then, in turn, each step of putting the files back.
func TestAMoveThatCannotBeTakenBackSaysWhereEverythingIs(t *testing.T) {
	withoutGit(t)
	lay := movingFixtures()["two lists that differ"]
	for stop := 1; ; stop++ {
		root := lay(t)
		backs := 0
		restore := checklist.SwapStepForTest(func(name string) error {
			switch name {
			case "mkdir":
				return errStop
			case "put-back":
				backs++
				if backs == stop {
					return errStop
				}
			}
			return nil
		})
		err := addEntry(root, "added")
		restore()
		if err == nil {
			t.Fatal("the write went through")
		}
		if backs < stop {
			if stop == 1 {
				t.Fatalf("nothing was put back: %v", err)
			}
			return
		}
		msg := err.Error()
		if !checklist.Wrote(err) {
			t.Errorf("put-back %d: the refusal says nothing changed: %v", stop, err)
		}
		for _, part := range []string{"putting the files back failed", "move none by hand", "run the command again",
			"checklist.live.json holds the list"} {
			if !strings.Contains(msg, part) {
				t.Errorf("put-back %d: %q is missing from: %s", stop, part, msg)
			}
		}
		// Each file there now is named, and each name said is there.
		there := tierFiles(t, root)
		for name := range there {
			if !strings.Contains(name, string(filepath.Separator)) && !strings.Contains(msg, name) {
				t.Errorf("put-back %d: %s is there and not named: %s", stop, name, msg)
			}
		}
		if gone := namesGone(t, root, msg); len(gone) > 0 {
			t.Errorf("put-back %d: %v are named and not there: %s", stop, gone, msg)
		}
		if _, ok := there["checklist.json"]; !ok && !strings.Contains(msg, "nothing at checklist.json") {
			t.Errorf("put-back %d: the empty old name is not said: %s", stop, msg)
		}
		if err := addEntry(root, "added"); err != nil {
			t.Fatalf("put-back %d: the command again: %v", stop, err)
		}
		wantIDs(t, "after the command again", checklist.Read(root).Checklist, "finish-me", "finish-me-2", "done-before", "live-only", "added")
		if !blocked(root) {
			t.Errorf("put-back %d: the old name is open", stop)
		}
	}
}

// TestARefusedMoveLeavesEachFilesModeAndNames: "as it was" holds for a file's
// permissions and its names too, not only its bytes.
func TestARefusedMoveLeavesEachFilesModeAndNames(t *testing.T) {
	for name, tc := range map[string]struct {
		mode   fs.FileMode
		second bool
	}{
		"read-only to its owner":  {mode: 0o400},
		"executable by its owner": {mode: 0o700},
		"readable by others":      {mode: 0o644},
		"under a second name":     {mode: 0o600, second: true},
	} {
		t.Run(name, func(t *testing.T) {
			root := movingFixtures()["two lists that differ"](t)
			rels := []string{mirrorRel}
			// A list the reader refuses for its mode refuses the write
			// before any move, so only the copy takes those states.
			if tc.mode&0o077 == 0 && !tc.second {
				rels = append(rels, liveRel)
			}
			for _, rel := range rels {
				if err := os.Chmod(abs(root, rel), tc.mode); err != nil {
					t.Fatal(err)
				}
				if tc.second {
					if err := os.Link(abs(root, rel), abs(root, checklist.TierRelPath+"/another-name")); err != nil {
						t.Fatal(err)
					}
				}
			}
			restore := checklist.SwapStepForTest(func(step string) error {
				if step == "mkdir" {
					return errStop
				}
				return nil
			})
			defer restore()
			before := map[string]fs.FileInfo{}
			for _, rel := range rels {
				fi, err := os.Lstat(abs(root, rel))
				if err != nil {
					t.Fatal(err)
				}
				before[rel] = fi
			}
			if err := addEntry(root, "added"); err == nil {
				t.Fatal("the write went through")
			}
			for rel, was := range before {
				fi, err := os.Lstat(abs(root, rel))
				if err != nil {
					t.Fatal(err)
				}
				if fi.Mode() != was.Mode() {
					t.Errorf("%s is %v, was %v", rel, fi.Mode(), was.Mode())
				}
				if tc.second {
					if other, err := os.Lstat(abs(root, checklist.TierRelPath+"/another-name")); err != nil || !os.SameFile(fi, other) {
						t.Errorf("%s no longer has its second name (%v)", rel, err)
					}
				}
			}
		})
	}
}

// TestAMoveThatSucceedsKeepsNoCopyOfWhatItReplaced: the copies a move holds of
// the files it replaces go once it is done, from the folder and from the
// record, whether a write makes the move or a session start does.
func TestAMoveThatSucceedsKeepsNoCopyOfWhatItReplaced(t *testing.T) {
	states := movingFixtures()
	states["a list to move with drop tips"] = func(t *testing.T) string {
		return unmoved(t, droppedList(checklist.Dropped, tipA))
	}
	for what, lay := range states {
		for _, by := range []string{"a write", "a session start"} {
			t.Run(what+"/"+by, func(t *testing.T) {
				root := lay(t)
				var beside checklist.Beside
				var err error
				if by == "a write" {
					err = addEntry(root, "added", &beside)
				} else {
					beside, err = checklist.Protect(context.Background(), root)
				}
				// A session start moves nothing over a file it cannot use,
				// and these are the states that hold one.
				if by == "a session start" && slices.Contains([]string{"an old list that cannot be read",
					"a new list that cannot be read", "a link at the old name"}, what) {
					var open *checklist.OpenError
					if !errors.As(err, &open) || blocked(root) {
						t.Fatalf("want the move left undone and the file named: %v", err)
					}
					return
				}
				if err != nil || !blocked(root) {
					t.Fatalf("moved %v: %v", blocked(root), err)
				}
				said := append(slices.Clone(beside.Files), beside.TipCopies...)
				for name := range tierFiles(t, root) {
					if strings.HasPrefix(name, "checklist.kept-") && !slices.Contains(said, checklist.TierRelPath+"/"+name) {
						t.Errorf("%s is left and is no copy of a list or tips that differed (%q)", name, said)
					}
				}
				record, err := os.ReadFile(abs(root, checklist.UntoldRelPath))
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				if strings.Contains(string(record), `"kind":"before"`) || len(beside.Before) > 0 {
					t.Errorf("a copy of what was replaced stays on record: %s (notice: %q)", record, beside.Before)
				}
			})
		}
	}
}
