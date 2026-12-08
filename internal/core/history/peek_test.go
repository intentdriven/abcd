package history

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestPeekStoreCreatesNothing: a repository whose store does not exist yet
// holds nothing, and peeking at it leaves abcd's home as it found it, where
// every Resolve-based reader would have created the store.
func TestPeekStoreCreatesNothing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p, err := PeekStore(t.TempDir(), testRootSHA)
	if err != nil {
		t.Fatal(err)
	}
	if p != (Peek{}) {
		t.Errorf("an absent store peeks as %+v, want nothing", p)
	}
	if _, err := os.Lstat(abcdhome.Path(home)); !os.IsNotExist(err) {
		t.Errorf("peeking created abcd's home (%v)", err)
	}
}

// TestPeekStoreCountsWhatResolveHolds: the peek reads the store Resolve lays
// out, counting the records, the staged transcripts and the quarantined ones.
func TestPeekStoreCountsWhatResolveHolds(t *testing.T) {
	repoRoot, _ := setupStore(t)
	store, err := Resolve(repoRoot, testRootSHA)
	if err != nil {
		t.Fatal(err)
	}
	write := func(p string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(store.Records, "a.md"))
	write(filepath.Join(store.Records, "b.md"))
	write(filepath.Join(store.Records, "notes.txt"))
	write(filepath.Join(store.Staging, "20260101T000000.000000000Z-sess-1"+stagedSuffix))
	write(filepath.Join(store.Base, testRootSHA, "quarantine", "20260101T000000.000000000Z-sess-2"+stagedSuffix))
	p, err := PeekStore(repoRoot, testRootSHA)
	if err != nil {
		t.Fatal(err)
	}
	if p.Stored != 2 || p.Staged != 1 || p.Quarantined != 1 {
		t.Errorf("peek = %+v, want 2 stored, 1 staged, 1 quarantined", p)
	}
}

// TestPeekStoreRefusesASymlinkedLeaf: a symlink where the records leaf goes
// is refused, as Resolve refuses it, rather than read through.
func TestPeekStoreRefusesASymlinkedLeaf(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	lane := abcdhome.Path(home, "transcripts", testRootSHA)
	if err := os.MkdirAll(lane, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(lane, recordsDirName)); err != nil {
		t.Fatal(err)
	}
	if _, err := PeekStore(t.TempDir(), testRootSHA); err == nil {
		t.Error("a symlinked records leaf was read through, not refused")
	}
}
