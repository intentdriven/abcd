package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHomeScopeNamesALevelInTildeForm: a level of the home walk that is not a
// real directory is named in the error as the walk names every other refusal,
// relative to the home and in tilde form, never by its full path.
func TestHomeScopeNamesALevelInTildeForm(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "a"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := openHomeScope(home, "a/b", false, 0, vetDeclarationDir)
	if !errors.Is(err, ErrNotRealDir) {
		t.Fatalf("a file standing as a level is refused as not a real directory: %v", err)
	}
	if msg := err.Error(); strings.Contains(msg, home) || !strings.Contains(msg, "~/a") {
		t.Fatalf("the level is named as ~/a and the home is not named: %q", msg)
	}
}

// TestHomeScopeNamesAMissingHomeInTildeForm: a home the walk cannot open is
// named as ~, and the error still reads as not present.
func TestHomeScopeNamesAMissingHomeInTildeForm(t *testing.T) {
	home := filepath.Join(t.TempDir(), "gone")
	_, err := openHomeScope(home, "a", false, 0, vetDeclarationDir)
	if err == nil {
		t.Fatal("a missing home is refused")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a missing home still reads as not present: %v", err)
	}
	if strings.Contains(err.Error(), home) {
		t.Fatalf("the home is not named: %q", err.Error())
	}
}
