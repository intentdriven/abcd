//go:build unix

package autonomy

import (
	"io/fs"
	"reflect"
	"syscall"
	"testing"
	"time"
)

// fakeDir is an Lstat result for a directory on device dev with inode ino.
type fakeDir struct{ dev, ino uint64 }

func (fakeDir) Name() string       { return "d" }
func (fakeDir) Size() int64        { return 0 }
func (fakeDir) Mode() fs.FileMode  { return fs.ModeDir | 0o700 }
func (fakeDir) ModTime() time.Time { return time.Time{} }
func (fakeDir) IsDir() bool        { return true }

// Sys is a Stat_t, whose Dev is a different integer type between platforms.
func (f fakeDir) Sys() any {
	st := &syscall.Stat_t{Ino: f.ino}
	dev := reflect.ValueOf(st).Elem().FieldByName("Dev")
	if dev.CanUint() {
		dev.SetUint(f.dev)
	} else {
		dev.SetInt(int64(f.dev))
	}
	return st
}

// TestHomeDirEntryWatchesAMountPointByName: a top-level directory on another
// device than the home folder's own (a mount point) is recorded by its name
// alone, so mounting or unmounting it is no alarm; one on the home's device
// is recorded with its inode number.
func TestHomeDirEntryWatchesAMountPointByName(t *testing.T) {
	if h := homeDirEntry("mnt", fakeDir{dev: 9, ino: 1}, 7, true); h.Ino != 0 {
		t.Errorf("a mount point: recorded %+v, want its name alone", h)
	}
	if h := homeDirEntry("go", fakeDir{dev: 7, ino: 5}, 7, true); h.Ino != 5 {
		t.Errorf("a directory on the home's device: recorded %+v, want inode 5", h)
	}
}

// TestJudgeHomeDirIgnoresADeviceChange: the inode number alone tells a
// directory made again. A device number that changed, as after a restart
// that numbers the home's volume anew, or a directory now on another device
// than the home's (something mounted over it), is no alarm.
func TestJudgeHomeDirIgnoresADeviceChange(t *testing.T) {
	watched := HomeDir{Name: "go", Ino: 5}
	if st, ok := judgeHomeDir(watched, fakeDir{dev: 8, ino: 5}, nil, 8, true); ok {
		t.Errorf("same inode, the home's device renumbered: %v, want no alarm", st)
	}
	if st, ok := judgeHomeDir(watched, fakeDir{dev: 9, ino: 1}, nil, 7, true); ok {
		t.Errorf("something mounted over the directory: %v, want no alarm", st)
	}
	if st, ok := judgeHomeDir(watched, fakeDir{dev: 7, ino: 6}, nil, 7, true); !ok || st != homeDirReplaced {
		t.Errorf("a new inode on the home's device: %v %v, want replaced", st, ok)
	}
}
