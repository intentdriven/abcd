package checklist_test

import (
	"errors"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// failed_look_test.go — a look that fails says nothing of whether a file is
// there, so no name is dropped on the strength of one (iss-2612261451484667).

// keptTwoDiffering is a moved working copy with one list kept beside, on record
// and not yet told of, and that file's path.
func keptTwoDiffering(t *testing.T) (root, kept string) {
	t.Helper()
	root = unmoved(t, listAt("10", entry("finish-me", "Finish me", checklist.Working)))
	plant(t, abs(root, liveRel), marshal(t, listAt("05", entry("finish-me", "Finish me", checklist.Done))))
	if err := rewrite(root); err != nil {
		t.Fatal(err)
	}
	for name := range tierFiles(t, root) {
		if strings.HasPrefix(name, "checklist.kept-") {
			return root, path.Join(checklist.TierRelPath, name)
		}
	}
	t.Fatal("the fixture kept nothing beside")
	return "", ""
}

func keptOnRecord(t *testing.T, root, kept string) bool {
	t.Helper()
	return strings.Contains(string(readFile(t, abs(root, checklist.UntoldRelPath))), path.Base(kept))
}

func failLook(rel string) (restore func()) {
	return checklist.SwapLookForTest(func(r *os.Root, name string) (os.FileInfo, error) {
		if name == rel {
			return nil, &os.PathError{Op: "lstat", Path: name, Err: syscall.EIO}
		}
		return r.Lstat(name)
	})
}

// sameTier fails unless the tier holds what before held.
func sameTier(t *testing.T, root string, before map[string]string) {
	t.Helper()
	if after := tierFiles(t, root); !maps.Equal(before, after) {
		t.Errorf("files changed\nbefore: %q\nafter:  %q", slices.Sorted(maps.Keys(before)), slices.Sorted(maps.Keys(after)))
	}
}

// refusedToRunAgain fails unless the write was refused with every file as it
// was, and went through once the fault was gone.
func refusedToRunAgain(t *testing.T, root string, restore func()) {
	t.Helper()
	before := tierFiles(t, root)
	err := addEntry(root, "added")
	restore()
	if !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) {
		t.Errorf("the write = %v, want a refusal to be run again, with nothing written", err)
	}
	sameTier(t, root, before)
	if err := addEntry(root, "once-more"); err != nil {
		t.Fatalf("the next change: %v", err)
	}
}

func TestAFailedLookAtAKeptFileRefusesTheWrite(t *testing.T) {
	root, kept := keptTwoDiffering(t)
	refusedToRunAgain(t, root, failLook(kept))
	if !keptOnRecord(t, root, kept) {
		t.Errorf("%s is off the record", kept)
	}
}

func TestAFailedLookAtAKeptFileLeavesItsNameOnTellingOthers(t *testing.T) {
	root, kept := keptTwoDiffering(t)
	restore := failLook(kept)
	checklist.Told(root, checklist.Beside{Older: true})
	restore()
	if !keptOnRecord(t, root, kept) {
		t.Errorf("%s is off the record, and nobody was told of it", kept)
	}
}

func TestAPassingFaultOnTheRecordRefusesTheWrite(t *testing.T) {
	root, kept := keptTwoDiffering(t)
	refusedToRunAgain(t, root, checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm os.FileMode) (*os.File, error) {
		if rel == checklist.UntoldRelPath {
			return nil, &os.PathError{Op: "open", Path: rel, Err: syscall.EMFILE}
		}
		return r.OpenFile(rel, flag, perm)
	}))
	if !keptOnRecord(t, root, kept) {
		t.Errorf("%s is off the record", kept)
	}
}

func TestARecordReplacedAtEveryLookRefusesTheWrite(t *testing.T) {
	root, kept := keptTwoDiffering(t)
	refusedToRunAgain(t, root, swapAfterOpen(t, root, checklist.UntoldRelPath, -1))
	if !keptOnRecord(t, root, kept) {
		t.Errorf("%s is off the record", kept)
	}
}

func TestAnUnlistedTierUnderAnUnreadableRecordRefusesTheWrite(t *testing.T) {
	root, _ := keptTwoDiffering(t)
	plant(t, abs(root, checklist.TierRelPath+"/checklist.taken-20261226T000000Z.json"),
		marshal(t, listAt("09", entry("only-taken", "Only taken", checklist.Working))))
	plant(t, abs(root, checklist.UntoldRelPath), []byte("{ torn"))
	refusedToRunAgain(t, root, checklist.SwapListForTest(func(*os.Root) ([]os.DirEntry, error) {
		return nil, &os.PathError{Op: "open", Path: checklist.TierRelPath, Err: syscall.EMFILE}
	}))
}

// A .git that cannot be looked at may be there.
func TestAGitEntryThatCannotBeLookedAtCountsAsThere(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root searches any folder")
	}
	closed := t.TempDir()
	if err := os.Chmod(closed, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })
	if !checklist.UnderGitForTest(closed + "/checkout") {
		t.Error("a look that failed was read as no repository")
	}
}
