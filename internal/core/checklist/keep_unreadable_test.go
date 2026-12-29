package checklist_test

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// keep_unreadable_test.go — a write that builds on the last good copy sets
// the checklist.json it replaces aside, unchanged, as
// checklist.unreadable-<UTC stamp>.json (iss-2612210147010741): whatever that
// file held past the last good copy is never lost without a trace, the name
// is moved rather than the bytes copied, and a file that cannot be set aside
// refuses the write.

// badChecklist is sample() with a key this build does not know, so the reader
// refuses it.
func badChecklist(t *testing.T) []byte {
	t.Helper()
	return bytes.Replace(marshal(t, sample()), []byte("{"), []byte(`{"from_a_newer_abcd": true,`), 1)
}

// keptName is a set-aside name: the tier, the prefix, a stamp, .json.
func keptName(t *testing.T, kept string) {
	t.Helper()
	if path.Dir(kept) != checklist.TierRelPath || !strings.HasPrefix(path.Base(kept), "checklist.unreadable-") || !strings.HasSuffix(kept, ".json") {
		t.Fatalf("kept = %q, want %s/checklist.unreadable-<stamp>.json", kept, checklist.TierRelPath)
	}
}

func TestUpdateOverLastGoodSetsTheUnreadableFileAside(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	bad := badChecklist(t)
	plant(t, abs(root, checklist.FileRelPath), bad)
	before, err := os.Lstat(abs(root, checklist.FileRelPath))
	if err != nil {
		t.Fatal(err)
	}

	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		if res.Source != checklist.FromLastGood {
			t.Fatalf("source = %s (%s), want last-good", res.Source, res.Reason)
		}
		return res.Checklist, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	keptName(t, kept)
	if got := readFile(t, abs(root, kept)); !bytes.Equal(got, bad) {
		t.Errorf("the file set aside holds\n%s\nwant the replaced file\n%s", got, bad)
	}
	fi, err := os.Lstat(abs(root, kept))
	if err != nil {
		t.Fatal(err)
	}
	// The name moved; no copy was made, so no second copy can be left
	// truncated by a full disk.
	if !os.SameFile(before, fi) {
		t.Errorf("the file set aside is a copy, not the replaced file itself")
	}
	if fi.Mode().Perm() != 0o600 || !fi.Mode().IsRegular() {
		t.Errorf("the file set aside has mode %v, want the regular 0600 file it was", fi.Mode())
	}
	if res := checklist.Read(root); res.Source != checklist.FromFile {
		t.Errorf("after the write the list reads from %s (%s), want the file", res.Source, res.Reason)
	}
}

// TestUpdateSetsAsideAFileItCannotOpen: a checklist.json at mode 000 cannot
// be read, but its name can still be moved, so the write builds on the last
// good copy and nothing is lost, where a copy would have refused every write.
func TestUpdateSetsAsideAFileItCannotOpen(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	p := abs(root, checklist.FileRelPath)
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
	if _, err := os.ReadFile(p); err == nil {
		t.Skip("this account reads a mode-000 file (root)")
	}
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil })
	if err != nil {
		t.Fatalf("UpdateKept over a mode-000 checklist.json = %v, want it set aside", err)
	}
	keptName(t, kept)
	fi, err := os.Lstat(abs(root, kept))
	if err != nil || fi.Mode().Perm() != 0 {
		t.Errorf("the file set aside = %v, %v; want the mode-000 file as it was", fi, err)
	}
	_ = os.Chmod(abs(root, kept), 0o600)
}

// TestUpdateThatCannotSetTheFileAsideChangesNothing: a tier this account
// cannot add a name to refuses the write with both files as they were, and
// says how to clear it.
func TestUpdateThatCannotSetTheFileAsideChangesNothing(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	// The lock file is made first, so the write gets as far as the set-aside.
	if err := checklist.Update(root, func(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil }); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.FileRelPath), badChecklist(t))
	file := readFile(t, abs(root, checklist.FileRelPath))
	lastGood := readFile(t, abs(root, checklist.LastGoodRelPath))
	tier := abs(root, checklist.TierRelPath)
	if err := os.Chmod(tier, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(tier, 0o700) })
	if f, err := os.Create(filepath.Join(tier, "probe")); err == nil {
		f.Close()
		t.Skip("this account writes in a read-only directory (root)")
	}
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil })
	if err == nil {
		t.Fatal("a write that could not set checklist.json aside went through")
	}
	for _, want := range []string{"could not be set aside", "the list was not written", "chmod u+w"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if !bytes.Equal(readFile(t, abs(root, checklist.FileRelPath)), file) || !bytes.Equal(readFile(t, abs(root, checklist.LastGoodRelPath)), lastGood) {
		t.Error("a refused write changed the checklist files")
	}
	if got, _ := filepath.Glob(filepath.Join(tier, "checklist.unreadable-*")); len(got) != 0 {
		t.Errorf("a refused write left %v", got)
	}
}

func TestUpdateFromTheFileKeepsNothing(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil })
	if err != nil || kept != "" {
		t.Fatalf("UpdateKept over a clean file = %q, %v; want nothing set aside", kept, err)
	}
}

// TestSettingAsideIsNotRepeated: once checklist.json is set aside, a second
// try (a write that failed after the first) finds nothing to set aside.
func TestSettingAsideIsNotRepeated(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.FileRelPath), []byte("first"))
	now := time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC)
	kept, err := checklist.KeepUnreadableForTest(root, now)
	if err != nil {
		t.Fatal(err)
	}
	keptName(t, kept)
	again, err := checklist.KeepUnreadableForTest(root, now.Add(time.Second))
	if err != nil || again != "" {
		t.Fatalf("a second set-aside = %q, %v; want nothing", again, err)
	}
	if got, _ := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.unreadable-*")); len(got) != 1 {
		t.Errorf("files set aside = %v, want one", got)
	}
}

func TestSettingAsideNeverReplacesANameAlreadyThere(t *testing.T) {
	root := newRepo(t)
	now := time.Date(2026, 12, 22, 23, 0, 0, 0, time.UTC)
	plant(t, abs(root, checklist.FileRelPath), []byte("first"))
	first, err := checklist.KeepUnreadableForTest(root, now)
	if err != nil {
		t.Fatal(err)
	}
	// A link planted at the next name is neither followed nor replaced.
	target := filepath.Join(t.TempDir(), "elsewhere")
	plant(t, target, []byte("theirs"))
	planted := strings.TrimSuffix(abs(root, first), ".json") + "-2.json"
	if err := os.Symlink(target, planted); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.FileRelPath), []byte("second"))
	second, err := checklist.KeepUnreadableForTest(root, now)
	if err != nil {
		t.Fatal(err)
	}
	if second == first || abs(root, second) == planted {
		t.Fatalf("the second set-aside took %q (first %q, planted %q)", second, first, planted)
	}
	if got := readFile(t, abs(root, first)); string(got) != "first" {
		t.Errorf("the first file set aside was replaced: %q", got)
	}
	if got := readFile(t, abs(root, second)); string(got) != "second" {
		t.Errorf("the second file set aside holds %q", got)
	}
	if got := readFile(t, target); string(got) != "theirs" {
		t.Errorf("the planted link's target was written: %q", got)
	}
}

func TestSettingAsideLeavesAnAbsentFileAndTakesAPipe(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		root := newRepo(t)
		kept, err := checklist.KeepUnreadableForTest(root, time.Now())
		if err != nil || kept != "" {
			t.Fatalf("setting an absent file aside = %q, %v; want nothing", kept, err)
		}
	})
	t.Run("a FIFO", func(t *testing.T) {
		root := newRepo(t)
		if err := mkfifo(abs(root, checklist.FileRelPath)); err != nil {
			t.Skipf("no FIFO here: %v", err)
		}
		done := make(chan error, 1)
		go func() {
			kept, err := checklist.KeepUnreadableForTest(root, time.Now())
			if err == nil && kept == "" {
				err = os.ErrNotExist
			}
			done <- err
		}()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("setting a FIFO aside = %v; want it set aside", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("setting a FIFO aside waited on it")
		}
	})
}
