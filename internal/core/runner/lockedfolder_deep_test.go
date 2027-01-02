package runner

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A project that passes the check before it is laid is removed whole, and one
// a folder deeper is refused, whether the commit or the change holds the file.
func TestAProjectTooDeepToRemoveIsRefusedBeforeItIsLaid(t *testing.T) {
	was := lockedDepth
	t.Cleanup(func() { lockedDepth = was })
	lockedDepth = 8
	most := strings.Repeat("d/", lockedDepth-2) + "f"
	for name, p := range map[string]*Project{
		"of the commit": {files: []codexFile{{path: "d/" + most}}},
		"of the change": {over: []ProjectFile{{Path: "d/" + most}}},
	} {
		if err := p.RemovableOnceLaid(); err == nil {
			t.Errorf("a file %s, a folder too deep, passed", name)
		}
	}
	p := &Project{over: []ProjectFile{{Path: most, Content: "x"}}}
	if err := p.RemovableOnceLaid(); err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	dir := leftFolder(t, tmp, "1", testMark)
	if err := p.Lay(context.Background(), filepath.Join(dir, "laid")); err != nil {
		t.Fatal(err)
	}
	if left := SweepLockedFolders(tmp, testPrefix, "lock", testMark); len(left) != 0 || standing(dir) {
		t.Errorf("the deepest project that passes still stands: %q", left)
	}
}

// A sweep names each folder it set about removing and could not.
func TestASweepNamesWhatItCouldNotRemove(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only folder")
	}
	tmp := t.TempDir()
	dir := leftFolder(t, tmp, "1", testMark)
	if err := os.Chmod(tmp, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(tmp, 0o700) })
	if left := SweepLockedFolders(tmp, testPrefix, "lock", testMark); !slices.Equal(left, []string{dir}) {
		t.Errorf("left %q, want %q", left, dir)
	}
}
