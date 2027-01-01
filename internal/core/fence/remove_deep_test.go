//go:build darwin || linux

package fence

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// deepFolder makes a folder with folders one inside another in it, depth of
// them, each with a name of 200 bytes. It goes by open folders, since their
// path is longer than one call takes.
func deepFolder(t *testing.T, depth int) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "folder")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	const flags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC
	fd, err := unix.Open(folder, flags, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = unix.Close(fd) }()
	name := strings.Repeat("d", 200)
	for range depth {
		if err := unix.Mkdirat(fd, name, 0o700); err != nil {
			t.Fatal(err)
		}
		next, err := unix.Openat(fd, name, flags, 0)
		if err != nil {
			t.Fatal(err)
		}
		_ = unix.Close(fd)
		fd = next
	}
	return folder
}

// TestWhatARemovalHoldsGrowsWithTheDepth: on its way down it keeps the names,
// not a path for each folder.
func TestWhatARemovalHoldsGrowsWithTheDepth(t *testing.T) {
	folder := deepFolder(t, mostDeep)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	err := removeAll(folder)
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Errorf("removing: %.200s", err)
	}
	gone(t, folder)
	// The names come to 200 kB in all; a path for each folder, to 100 MB.
	if got := after.TotalAlloc - before.TotalAlloc; got > 30<<20 {
		t.Errorf("removing allocated %d bytes", got)
	}
}

// TestWhatLiesTooDeepIsLeftAndNamed: the rest is removed, and the error cuts
// the long path.
func TestWhatLiesTooDeepIsLeftAndNamed(t *testing.T) {
	folder := deepFolder(t, mostDeep+5)
	beside := filepath.Join(folder, "e")
	if err := os.WriteFile(beside, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := removeAll(folder)
	if err == nil {
		t.Fatal("the whole tree was removed")
	}
	got := err.Error()
	if len(got) > 2*mostShown {
		t.Errorf("the error is %d bytes long", len(got))
	}
	for _, want := range []string{folder + "/ddd", "...", "more than 1000 folders down"} {
		if !strings.Contains(got, want) {
			t.Errorf("the error does not hold %q: %.200s", want, got)
		}
	}
	gone(t, beside)
	if _, err := os.Lstat(folder); err != nil {
		t.Errorf("the folder: %v", err)
	}
}
