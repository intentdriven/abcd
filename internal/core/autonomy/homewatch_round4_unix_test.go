//go:build unix

package autonomy

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestAHomeThatIsALinkKeepsTheInodeNumbers: the home folder's device is read
// from the folder the path leads to, so a home reached through a link to
// another volume still records inode numbers and still tells a directory
// made again. The seam gives a link a device of its own, standing in for a
// link that sits on another volume than its target.
func TestAHomeThatIsALinkKeepsTheInodeNumbers(t *testing.T) {
	real := t.TempDir()
	mkdirs(t, real, "a")
	home := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(real, home); err != nil {
		t.Fatal(err)
	}
	prev := homeDevOf
	t.Cleanup(func() { homeDevOf = prev })
	homeDevOf = func(fi fs.FileInfo) (dev, ino uint64, ok bool) {
		dev, ino, ok = prev(fi)
		if fi.Mode()&fs.ModeSymlink != 0 {
			dev++
		}
		return dev, ino, ok
	}
	st := storeAtHome(t, home)
	dirs, _, err := st.listHomeDirs()
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0].Ino == 0 {
		t.Fatalf("a home that is a link: recorded %+v, want a with its inode number", dirs)
	}
	now := time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC)
	dirs[0].Ino++
	rec := &Record{SchemaVersion: SchemaVersion, Start: now.Add(-time.Hour), Until: now.Add(time.Hour), HomeDirs: dirs}
	if got := st.HomeDirsAlarm(rec, now); !strings.Contains(got, `"~/a" (replaced)`) {
		t.Errorf("a home that is a link: alarm %q, want ~/a named as replaced", got)
	}
}
