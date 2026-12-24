package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func writeBytes(t *testing.T, n int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, make([]byte, n), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadGuardedPrefixReadsInDoublingPiecesUntilEnough(t *testing.T) {
	p := writeBytes(t, 1<<20)
	var seen []int
	got, err := ReadGuardedPrefix(p, 2<<20, func(read []byte) bool {
		seen = append(seen, len(read))
		return len(seen) == 3
	})
	want := []int{FirstPieceBytes, 3 * FirstPieceBytes, 7 * FirstPieceBytes}
	if err != nil || !slices.Equal(seen, want) || len(got) != want[2] {
		t.Fatalf("read %d bytes over %v, err %v; want the totals %v", len(got), seen, err, want)
	}
}

func TestReadGuardedPrefixReturnsAnUnacceptedFileWhole(t *testing.T) {
	for _, n := range []int{0, 1, FirstPieceBytes, 3 * FirstPieceBytes, 100<<10 + 7} {
		got, err := ReadGuardedPrefix(writeBytes(t, n), int64(n), func([]byte) bool { return false })
		if err != nil || len(got) != n {
			t.Errorf("a file of %d bytes at its own cap: read %d, err %v", n, len(got), err)
		}
	}
}

func TestReadGuardedPrefixRefusals(t *testing.T) {
	never := func([]byte) bool { return false }
	dir := t.TempDir()
	target := writeBytes(t, 10)

	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGuardedPrefix(link, 100, never); !errors.Is(err, syscall.ELOOP) {
		t.Errorf("a link: err = %v, want ELOOP", err)
	}
	pipe := filepath.Join(dir, "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Logf("no named pipes here: %v", err)
	} else if _, err := ReadGuardedPrefix(pipe, 100, never); !errors.Is(err, ErrNotRegular) {
		t.Errorf("a pipe: err = %v, want ErrNotRegular", err)
	}
	if _, err := ReadGuardedPrefix(dir, 100, never); !errors.Is(err, ErrNotRegular) {
		t.Errorf("a directory: err = %v, want ErrNotRegular", err)
	}
	if _, err := ReadGuardedPrefix(filepath.Join(dir, "absent"), 100, never); !os.IsNotExist(err) {
		t.Errorf("an absent file: err = %v, want not-exist", err)
	}
	// Over the cap on the opened file, although the caller would stop early.
	if got, err := ReadGuardedPrefix(writeBytes(t, 101), 100, func([]byte) bool { return true }); !errors.Is(err, ErrTooBig) || got != nil {
		t.Errorf("over the cap: %d bytes, err = %v, want ErrTooBig", len(got), err)
	}
	// Grown past the cap after it was judged.
	grown := writeBytes(t, FirstPieceBytes)
	got, err := ReadGuardedPrefix(grown, FirstPieceBytes, func([]byte) bool {
		f, err := os.OpenFile(grown, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := f.Write([]byte("more")); err != nil {
			t.Fatal(err)
		}
		return false
	})
	if !errors.Is(err, ErrTooBig) || got != nil {
		t.Errorf("grown while read: %d bytes, err = %v, want ErrTooBig", len(got), err)
	}
}
