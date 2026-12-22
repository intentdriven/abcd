package checklist_test

import (
	"bytes"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// keep_unreadable_test.go — a write that builds on the last good copy keeps
// the checklist.json it replaces (iss-2612210147010741): whatever that file
// held past the last good copy is never lost without a trace.

// badChecklist is sample() with a key this build does not know, so the reader
// refuses it.
func badChecklist(t *testing.T) []byte {
	t.Helper()
	return bytes.Replace(marshal(t, sample()), []byte("{"), []byte(`{"from_a_newer_abcd": true,`), 1)
}

func TestUpdateOverLastGoodKeepsTheUnreadableFile(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	bad := badChecklist(t)
	plant(t, abs(root, checklist.FileRelPath), bad)

	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		if res.Source != checklist.FromLastGood {
			t.Fatalf("source = %s (%s), want last-good", res.Source, res.Reason)
		}
		return res.Checklist, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if path.Dir(kept) != checklist.TierRelPath || !strings.HasPrefix(path.Base(kept), "checklist.unreadable-") || !strings.HasSuffix(kept, ".json") {
		t.Fatalf("kept = %q, want %s/checklist.unreadable-<stamp>.json", kept, checklist.TierRelPath)
	}
	if got := readFile(t, abs(root, kept)); !bytes.Equal(got, bad) {
		t.Errorf("the kept copy holds\n%s\nwant the replaced file\n%s", got, bad)
	}
	fi, err := os.Lstat(abs(root, kept))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 || !fi.Mode().IsRegular() {
		t.Errorf("the kept copy's mode is %v, want a regular file at 0600", fi.Mode())
	}
	if res := checklist.Read(root); res.Source != checklist.FromFile {
		t.Errorf("after the write the list reads from %s (%s), want the file", res.Source, res.Reason)
	}
}

func TestUpdateFromTheFileKeepsNothing(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil })
	if err != nil || kept != "" {
		t.Fatalf("UpdateKept over a clean file = %q, %v; want no copy", kept, err)
	}
}

func TestKeepingTheUnreadableFileNeverOverwritesACopy(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.FileRelPath), []byte("first"))
	now := time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC)
	first, err := checklist.KeepUnreadableForTest(root, now)
	if err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.FileRelPath), []byte("second"))
	second, err := checklist.KeepUnreadableForTest(root, now)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("both copies were kept as %q", first)
	}
	if got := readFile(t, abs(root, first)); string(got) != "first" {
		t.Errorf("the first copy was overwritten: %q", got)
	}
	if got := readFile(t, abs(root, second)); string(got) != "second" {
		t.Errorf("the second copy holds %q", got)
	}
}

func TestKeepingAnAbsentFileKeepsNothing(t *testing.T) {
	root := newRepo(t)
	kept, err := checklist.KeepUnreadableForTest(root, time.Now())
	if err != nil || kept != "" {
		t.Fatalf("keeping an absent file = %q, %v; want nothing", kept, err)
	}
}
