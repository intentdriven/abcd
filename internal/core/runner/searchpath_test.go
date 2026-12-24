package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// A folder of the checkout is left off the search path however it is spelled,
// which on a disk that folds case is more ways than one.
func TestASearchPathFolderOfTheCheckoutSpelledAnotherWayIsLeftOut(t *testing.T) {
	dir := t.TempDir()
	checkout := filepath.Join(dir, "Proj")
	for _, d := range []string{filepath.Join(checkout, "node_modules", ".bin"), filepath.Join(dir, "other", "bin")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	spelled := filepath.Join(dir, "proj")
	own, err := os.Stat(checkout)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := os.Stat(spelled); err != nil || !os.SameFile(own, other) {
		t.Skip("this disk keeps the two spellings apart")
	}
	if at := filepath.Join(spelled, "node_modules", ".bin"); !OutsideSearchPath(at, checkout) {
		t.Errorf("%s stays on the search path of the checkout %s", at, checkout)
	}
	if at := filepath.Join(dir, "other", "bin"); OutsideSearchPath(at, checkout) {
		t.Errorf("%s, outside the checkout, is left off the search path", at)
	}
}
