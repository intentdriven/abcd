package checklist_test

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// held_save_test.go — a save the move of the list took in its hand
// (iss-2612241040232726).

// savedUnder is the base name of a file in the tier, under a name no write
// removes, that holds text, or "".
func savedUnder(t *testing.T, root, text string) string {
	t.Helper()
	for name, data := range tierFiles(t, root) {
		if !strings.HasPrefix(name, ".abcd-tmp-") && strings.Contains(data, text) {
			return path.Base(name)
		}
	}
	return ""
}

// takenRel is where the one file a move has taken from the old name is.
func takenRel(t *testing.T, root string) string {
	t.Helper()
	got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.taken-*.json"))
	if err != nil || len(got) != 1 {
		t.Fatalf("taken from the old name: %q, %v; files: %q", got, err, tierFiles(t, root))
	}
	return checklist.TierRelPath + "/" + filepath.Base(got[0])
}

// savedAsTheMoveTakesIt stops a move whose last look finds a save at the old
// name and cannot put it back, so the save is left in the held file.
func savedAsTheMoveTakesIt(t *testing.T) string {
	t.Helper()
	held := listAt("10", entry("first", "First", checklist.Working))
	root := unmoved(t, held)
	saved := listAt("30", held.Items[0], entry("saved-late", "Saved late", checklist.Working))
	backs := 0
	restore := checklist.SwapStepForTest(func(name string) error {
		switch name {
		case checklist.TakenStepForTest:
			// Written through a handle held since before the file was taken.
			into := abs(root, oldRel)
			if got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.taken-*.json")); err == nil && len(got) == 1 {
				into = got[0]
			}
			plant(t, into, marshal(t, saved))
		case "put-back":
			backs++
			if backs == 1 {
				return errStop
			}
		}
		return nil
	})
	defer restore()
	if err := checklist.Update(root, keepAsItIs); err == nil || !checklist.Wrote(err) {
		t.Fatalf("the move was not left part way: %v", err)
	}
	found := false
	for name, data := range tierFiles(t, root) {
		found = found || name != "checklist.json" && strings.Contains(data, "saved-late")
	}
	if !found {
		t.Fatal("the save is not in the file the move took")
	}
	return root
}

func TestASaveAMoveHeldIsNeverRemovedUnsaid(t *testing.T) {
	for name, next := range map[string]func(t *testing.T, root string) []checklist.Beside{
		"the command run again": func(t *testing.T, root string) []checklist.Beside { return nil },
		"run again a while later": func(t *testing.T, root string) []checklist.Beside {
			long := time.Now().Add(-time.Hour)
			if err := os.Chtimes(abs(root, takenRel(t, root)), long, long); err != nil {
				t.Fatal(err)
			}
			return nil
		},
		"after another save at the old name": func(t *testing.T, root string) []checklist.Beside {
			plant(t, abs(root, oldRel), marshal(t, listAt("40", entry("saved-again", "Saved again", checklist.Working))))
			return nil
		},
		"after another save and a session start": func(t *testing.T, root string) []checklist.Beside {
			plant(t, abs(root, oldRel), marshal(t, listAt("40", entry("saved-again", "Saved again", checklist.Working))))
			beside, err := checklist.Protect(context.Background(), root)
			if err != nil {
				t.Fatal(err)
			}
			return []checklist.Beside{beside}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := savedAsTheMoveTakesIt(t)
			said := next(t, root)
			var beside checklist.Beside
			if err := addEntry(root, "next", &beside); err != nil {
				t.Fatal(err)
			}
			kept := savedUnder(t, root, "saved-late")
			if kept == "" {
				t.Fatalf("the held save is gone: %q", tierFiles(t, root))
			}
			all := beside.Differed()
			for _, b := range said {
				all += " " + b.Differed()
			}
			if !strings.Contains(all, kept) {
				t.Errorf("nothing says %s holds the save: %q", kept, all)
			}
			if res := checklist.Read(root); strings.Contains(strings.Join(idsOf(res.Checklist), " "), "saved-again") == false &&
				strings.HasPrefix(name, "after another") {
				t.Errorf("the later save is not in the list: %v", idsOf(res.Checklist))
			}
		})
	}
}

// TestASaveLandingInTheHeldFileIsKept: a program that opened the old name before
// the move took it writes through that handle after the last look.
func TestASaveLandingInTheHeldFileIsKept(t *testing.T) {
	held := listAt("10", entry("first", "First", checklist.Working))
	root := unmoved(t, held)
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "mkdir" {
			plant(t, abs(root, takenRel(t, root)), marshal(t, listAt("30", held.Items[0], entry("saved-late", "Saved late", checklist.Working))))
		}
		return nil
	})
	defer restore()
	var beside checklist.Beside
	if err := addEntry(root, "next", &beside); err != nil {
		t.Fatal(err)
	}
	kept := savedUnder(t, root, "saved-late")
	if kept == "" || !strings.Contains(beside.Differed(), kept) {
		t.Errorf("the late save is kept as %q, and the write says %q", kept, beside.Differed())
	}
}
