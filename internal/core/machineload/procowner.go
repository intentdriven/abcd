//go:build darwin || linux

package machineload

import (
	"io/fs"
	"syscall"
)

// ownerUID is the uid that owns what info describes. ok is false for an info
// that carries no stat of the platform's own, as one a test's file system made
// up does.
func ownerUID(info fs.FileInfo) (uint32, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint32(st.Uid), true
}
