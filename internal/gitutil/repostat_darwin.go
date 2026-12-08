package gitutil

import (
	"os"
	"syscall"
)

// statOf is the status repoKey reads from fi: owner, device, inode, size,
// modification and change times.
func statOf(fi os.FileInfo) (fileStat, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fileStat{}, false
	}
	return fileStat{
		uid: st.Uid, dev: uint64(st.Dev), ino: st.Ino, size: st.Size,
		mtime: syscall.TimespecToNsec(st.Mtimespec), ctime: syscall.TimespecToNsec(st.Ctimespec),
	}, true
}

// searchable reports whether this process may search the directory at path,
// as git's own check of a git directory's objects and refs asks (access with
// X_OK).
func searchable(path string) bool { return syscall.Access(path, 0x1) == nil }
