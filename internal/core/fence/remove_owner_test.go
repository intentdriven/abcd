//go:build darwin || linux

package fence

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestAFolderLeftBehindKeepsItsOwner: what cannot be removed leaves the folder
// with the file that names whose it was, so a later sweep knows it; once it can
// be removed, all of it goes.
func TestAFolderLeftBehindKeepsItsOwner(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only root keeps a file from its folder's owner here")
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	temp, err := NewTempFolder(home, "run")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(temp)
	stuck := filepath.Join(temp, "stuck")
	if err := os.WriteFile(stuck, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(stuck, stuck+"-too"); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("chflags", "uchg", stuck).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", dir).Run() })
	if err := RemoveAll(dir); err == nil {
		t.Fatal("the folder was removed")
	}
	if _, err := os.Lstat(filepath.Join(dir, ownerFile)); err != nil {
		t.Errorf("the folder stays with no owner: %v", err)
	}
	if out, err := exec.Command("chflags", "-R", "nouchg", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder is still there: %v", err)
	}
}
