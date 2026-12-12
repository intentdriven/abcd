package loop

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// treeState is every entry under root with its mode, size, time and the
// hash of a file's bytes, so a read that wrote, touched, created or removed
// anything is seen.
func treeState(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		v := info.Mode().String() + " " + info.ModTime().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			v += " " + string(sum[:])
		}
		out[p] = v
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestReadDrainWritesNothing: the drain's exported reader reads the state
// the drive keeps, an older version's included (read as the current one in
// memory alone), and leaves the checkout exactly as it found it: no file
// written, touched, created or removed, and with no drain state no folder
// made.
func TestReadDrainWritesNothing(t *testing.T) {
	root := t.TempDir()
	if st, live, err := ReadDrain(root); err != nil || live || !st.StartedAt.IsZero() {
		t.Fatalf("with no drain state: %+v, live=%v, %v", st, live, err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Fatalf("a read with no drain state made %d entries", len(entries))
	}

	path := writeDrainAt(t, root, writtenDrain(), drainSchemaVersionUnbundled)
	before := treeState(t, root)
	st, live, err := ReadDrain(root)
	if err != nil || !live || len(st.Lanes) != 2 || st.SchemaVersion != DrainSchemaVersion || st.BundleMax == nil {
		t.Fatalf("the older drain read as %+v, live=%v, %v; want its lanes, read as the current version", st, live, err)
	}
	if v := storedDrainVersion(t, path); v != drainSchemaVersionUnbundled {
		t.Errorf("the stored drain is version %d after the read, want %d as written", v, drainSchemaVersionUnbundled)
	}
	after := treeState(t, root)
	if len(after) != len(before) {
		t.Errorf("the read changed the tree's entries: %d before, %d after", len(before), len(after))
	}
	for p, v := range before {
		if after[p] != v {
			t.Errorf("the read changed %s", p)
		}
	}
}
