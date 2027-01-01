//go:build darwin || linux

package srt

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestALaunchsFolderWithItsRightsTakenIsRemoved: a launch may take the rights
// from what it wrote, and its folders are removed all the same.
func TestALaunchsFolderWithItsRightsTakenIsRemoved(t *testing.T) {
	temp, err := fence.NewTempFolder(shortDir(t), "")
	if err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(temp, "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if err := discard(fence.Policy{Temp: temp}); err != nil {
		t.Error(err)
	}
	if _, err := os.Lstat(filepath.Dir(temp)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the launch's folder stays: %v", err)
	}
}
