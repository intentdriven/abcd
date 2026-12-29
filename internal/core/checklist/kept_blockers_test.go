package checklist_test

import (
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// kept_blockers_test.go — whatever stands at a name a write uses, the write
// goes on, or its refusal tells how to get it out of the way
// (iss-2612241040232726).

// filledFolderAt stands a folder holding a file at rel.
func filledFolderAt(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.MkdirAll(abs(root, rel), 0o700); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, rel+"/theirs"), []byte("theirs"))
}

func keptNames(t *testing.T, root string) []string {
	t.Helper()
	var names []string
	for name := range tierFiles(t, root) {
		if strings.HasPrefix(name, "checklist.kept-") || strings.HasPrefix(name, "checklist.unreadable-") ||
			strings.HasPrefix(name, "checklist.taken-") {
			names = append(names, name)
		}
	}
	return names
}

func TestAFolderAtATemporaryNameBlocksNoMove(t *testing.T) {
	for _, held := range []string{"held-checklist", "held-list", "held-last-good", "held-drop-tips"} {
		t.Run(held, func(t *testing.T) {
			root := movingFixtures()["two lists that differ"](t)
			plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{}}`))
			rel := checklist.TierRelPath + "/.abcd-tmp-" + held
			filledFolderAt(t, root, rel)
			if err := addEntry(root, "added"); err != nil {
				t.Fatalf("the write is blocked: %v", err)
			}
			if string(readFile(t, abs(root, rel+"/theirs"))) != "theirs" {
				t.Error("the folder's file changed")
			}
		})
	}
}

func TestAFolderAtTheRecordStopsTheWriteAndNamesTheRemedy(t *testing.T) {
	root := stopFixtures()["a list and a copy that differ beside the folder"](t)
	filledFolderAt(t, root, checklist.UntoldRelPath)
	for range 2 {
		err := addEntry(root, "added")
		if err == nil || !strings.Contains(err.Error(), "move that folder away") {
			t.Fatalf("folder at the record: the write's error does not ask for the folder to be moved: %v", err)
		}
		if got := keptNames(t, root); len(got) != 0 {
			t.Fatalf("a refused write left copies: %q", got)
		}
	}
}

func noHardLinks(t *testing.T) {
	t.Helper()
	t.Cleanup(checklist.SwapLinkForTest(func(*os.Root, string, string) error { return syscall.ENOTSUP }))
}

func TestWhereNoSecondNameCanBeGiven(t *testing.T) {
	t.Run("what a stopped move took", func(t *testing.T) {
		root := savedAsTheMoveTakesIt(t)
		noHardLinks(t)
		if err := addEntry(root, "next"); err != nil {
			t.Fatalf("the write is blocked: %v", err)
		}
		if savedUnder(t, root, "saved-late") == "" {
			t.Error("the save is gone")
		}
	})
	t.Run("a list to be set aside", func(t *testing.T) {
		root := movingFixtures()["a new list that cannot be read"](t)
		noHardLinks(t)
		err := addEntry(root, "next")
		if err == nil || !strings.Contains(err.Error(), "move it away") {
			t.Fatalf("no second names on this volume: the write's error does not ask for the list to be moved: %v", err)
		}
		if got := keptNames(t, root); len(got) != 0 {
			t.Errorf("a refused write left copies: %q", got)
		}
	})
}
