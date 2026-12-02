//go:build unix

package fsutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestDeclarationReadErrorNamesTheFileByItsName: a failed stat or read of a
// declaration already open names the file by its name alone, keeping the error
// it wraps, whatever full path the open file carried.
func TestDeclarationReadErrorNamesTheFileByItsName(t *testing.T) {
	full := filepath.Join(t.TempDir(), "conf", "roots")
	for _, op := range []string{"stat", "read"} {
		err := declarationReadError("roots", &os.PathError{Op: op, Path: full, Err: syscall.EIO})
		if strings.Contains(err.Error(), full) || !strings.Contains(err.Error(), "roots") {
			t.Fatalf("%s: the file is named roots and its full path is not: %q", op, err.Error())
		}
		if !errors.Is(err, syscall.EIO) {
			t.Fatalf("%s: the wrapped error is kept: %v", op, err)
		}
		var pe *fs.PathError
		if !errors.As(err, &pe) || pe.Op != op {
			t.Fatalf("%s: the error is still a path error with its op: %v", op, err)
		}
	}
	plain := errors.New("plain")
	if got := declarationReadError("roots", plain); got != plain {
		t.Fatalf("an error naming no path is returned as it is: %v", got)
	}
}

// TestHomeScopeNamesALevelSwappedForADirectoryInTildeForm: a level replaced by
// another directory between its check and its open is refused as swapped,
// naming the level in tilde form.
func TestHomeScopeNamesALevelSwappedForADirectoryInTildeForm(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "a", "b"), 0o700); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, "a")
	swapped := false
	restore := SwapHomeScopeVettedForTest(func(vetted string) {
		if swapped || vetted != dir {
			return
		}
		swapped = true
		if err := os.Rename(dir, dir+".aside"); err != nil {
			t.Fatalf("swap: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "b"), 0o700); err != nil {
			t.Fatalf("swap: %v", err)
		}
	})
	t.Cleanup(restore)
	_, err := openHomeScope(home, "a/b", false, 0, vetDeclarationDir)
	if !errors.Is(err, ErrHomeScopeSwapped) {
		t.Fatalf("a level swapped for another directory is refused as swapped: %v", err)
	}
	if msg := err.Error(); strings.Contains(msg, home) || !strings.Contains(msg, "~/a") {
		t.Fatalf("the level is named as ~/a and the home is not named: %q", msg)
	}
}

// TestDeclarationAbsenceNamesTheDeclarationInTildeForm: a declaration whose
// path cannot be looked up is refused as absent, naming the declaration in
// tilde form and keeping the error it wraps.
func TestDeclarationAbsenceNamesTheDeclarationInTildeForm(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "conf"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, refusal, err := ReadHomeDeclaration(home, "conf/roots", 1<<16)
	if refusal != DeclarationAbsent || !errors.Is(err, syscall.ENOTDIR) {
		t.Fatalf("a declaration under a file is absent, keeping the error: %v %v", refusal, err)
	}
	if msg := err.Error(); strings.Contains(msg, home) || !strings.Contains(msg, "~/conf/roots") {
		t.Fatalf("the declaration is named as ~/conf/roots and the home is not named: %q", msg)
	}
	_, refusal, err = ReadHomeDeclaration(home, "gone", 1<<16)
	if refusal != DeclarationAbsent || !errors.Is(err, fs.ErrNotExist) || strings.Contains(err.Error(), home) {
		t.Fatalf("a missing declaration is absent, still not present, naming no home: %v %v", refusal, err)
	}
}
