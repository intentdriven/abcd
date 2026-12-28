package checklist_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// failed_copy_test.go — a last good copy the reader refuses while the list
// reads (iss-2612241040232726): the reason names it and what mends it, a write
// keeps it before writing a new one, and the read cap holds for it too.

func chmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func TestAnUnopenableCopyIsSetAsideSoTheWriteGoesThrough(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode-000 file")
	}
	root := unmoved(t, sample())
	chmod(t, abs(root, mirrorRel), 0)
	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	if beside.Replaced != mirrorRel {
		t.Fatalf("the write names %+v, want the copy set aside", beside)
	}
	got := setAside(t, root)
	if len(got) != 1 {
		t.Fatalf("set aside: %v", got)
	}
	if fi, err := os.Lstat(got[0]); err != nil || fi.Mode().Perm() != 0 {
		t.Errorf("%s = %v, %v; want the file as it was", got[0], fi, err)
	}
	wantIDs(t, "the new copy", releasedRead(t, root), "added", "renew-signing")
}

func TestAFailedCopyIsKeptBeforeAWriteReplacesIt(t *testing.T) {
	root := newRepo(t)
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	damaged := []byte("{ all that is left of another list")
	plant(t, abs(root, mirrorRel), damaged)
	var beside checklist.Beside
	if err := addEntry(root, "second", &beside); err != nil {
		t.Fatal(err)
	}
	got := setAside(t, root)
	if len(got) != 1 || !bytes.Equal(readFile(t, got[0]), damaged) || beside.Replaced != mirrorRel {
		t.Fatalf("the damaged copy was not kept: %v %+v", got, beside)
	}
}

func TestTheReadAndTheSessionStartNameARefusedCopy(t *testing.T) {
	root := unmoved(t, sample())
	chmod(t, abs(root, mirrorRel), 0o644)
	res := checklist.Read(root)
	if res.Source != checklist.FromFile || !res.Warn {
		t.Fatalf("Read = %+v, want the list with a warning", res)
	}
	_, err := checklist.Protect(context.Background(), root)
	if err == nil {
		t.Fatal("Protect left the old name open and said nothing")
	}
	for what, text := range map[string]string{"the read": res.Reason, "the session start": err.Error()} {
		for _, want := range []string{"checklist.last-good.json", "chmod u+r,go-rwx"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q: %s", what, want, text)
			}
		}
	}
	if blocked(root) {
		t.Error("the list was moved past a failed file")
	}
}

// The copy grows past the read cap once the write has judged it, so the move's
// own read of it is what meets the size.
func TestTheMoveReadsNoFilePastTheReadCap(t *testing.T) {
	root := unmoved(t, sample())
	const size = 64<<20 + 1
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "write-live" {
			return os.Truncate(abs(root, mirrorRel), size)
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "added")
	if err == nil || !strings.Contains(err.Error(), "read cap") {
		t.Fatalf("the write = %v, want a refusal at the read cap", err)
	}
	if fi, serr := os.Lstat(abs(root, mirrorRel)); serr != nil || fi.Size() != size {
		t.Errorf("the copy is %v, %v; want it left as it was", fi, serr)
	}
}

func TestARefusedAsideOfTheCopySaysHowToMendIt(t *testing.T) {
	root := newRepo(t)
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	chmod(t, abs(root, mirrorRel), 0o644)
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "set-aside" {
			return errStop
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "second")
	if err == nil || !strings.Contains(err.Error(), "chmod u+r,go-rwx") || !strings.Contains(err.Error(), "checklist.last-good.json") {
		t.Fatalf("the refusal = %v, want the copy and its repair", err)
	}
}

func TestARefusalAfterTwoFilesWereSetAsideNamesBoth(t *testing.T) {
	root := newRepo(t)
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), []byte("{ one"))
	plant(t, abs(root, mirrorRel), []byte("{ two"))
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "write-list" {
			return errStop
		}
		return nil
	})
	defer restore()
	err := addEntry(root, "second")
	got := setAside(t, root)
	if err == nil || len(got) != 2 {
		t.Fatalf("err %v, set aside %v", err, got)
	}
	for _, p := range got {
		if !strings.Contains(err.Error(), filepath.Base(p)) {
			t.Errorf("the refusal does not name %s: %v", filepath.Base(p), err)
		}
	}
}
