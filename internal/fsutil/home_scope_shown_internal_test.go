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

// swapLevelForFileOnce installs the vetting hook so that, the first time the
// level at dir has been judged, it is moved aside and a regular file stands in
// its place before the walk opens it.
func swapLevelForFileOnce(t *testing.T, dir string) {
	t.Helper()
	swapped := false
	restore := SwapHomeScopeVettedForTest(func(vetted string) {
		if swapped || vetted != dir {
			return
		}
		swapped = true
		if err := os.Rename(dir, dir+".aside"); err != nil {
			t.Fatalf("swap: %v", err)
		}
		if err := os.WriteFile(dir, nil, 0o600); err != nil {
			t.Fatalf("swap: %v", err)
		}
	})
	t.Cleanup(restore)
}

// TestHomeScopeNamesALevelSwappedForAFileInTildeForm: a level replaced by a
// regular file between its check and its open is refused naming the level in
// tilde form, never by its full path.
func TestHomeScopeNamesALevelSwappedForAFileInTildeForm(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "a", "b"), 0o700); err != nil {
		t.Fatal(err)
	}
	swapLevelForFileOnce(t, filepath.Join(home, "a"))
	_, err := openHomeScope(home, "a/b", false, 0, vetDeclarationDir)
	if err == nil {
		t.Fatal("a level swapped for a file is refused")
	}
	if msg := err.Error(); strings.Contains(msg, home) || !strings.Contains(msg, "~/a") {
		t.Fatalf("the level is named as ~/a and the home is not named: %q", msg)
	}
}

// TestHomeDeclarationNoteNamesNoHome: the reason a declaration lookup gives
// for a declaration it could not read names no part of the home by its full
// path, whatever the read's own error carried.
func TestHomeDeclarationNoteNamesNoHome(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".abcd")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeDeclaration(t, dir, "roots", "/real\n")
	swapLevelForFileOnce(t, dir)
	declared, ignored := HomeDeclarationNames(home, ".abcd/roots", 1<<16, "/real", false)
	if declared || ignored == "" {
		t.Fatalf("a declaration behind a swapped level is not honoured, and says why: declared=%v ignored=%q", declared, ignored)
	}
	if strings.Contains(ignored, home) {
		t.Fatalf("the reason names no full home path: %q", ignored)
	}
}
