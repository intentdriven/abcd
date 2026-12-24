//go:build unix

package autonomy

import (
	"io/fs"
	"syscall"
)

// dirID is the device and inode number of what fi describes, from the Lstat
// already made; ok is false where the platform gives neither. The device is
// read only to tell whether a directory is on the home folder's own device;
// it is never kept, since a restart may number devices anew.
func dirID(fi fs.FileInfo) (dev, ino uint64, ok bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	// Dev and Ino differ in type between platforms, hence the conversions.
	return uint64(st.Dev), uint64(st.Ino), true
}
