//go:build unix

package fsutil

import (
	"errors"
	"syscall"
)

// accessACLPresent judges a read of the system.posix_acl_access attribute by
// its error: ENODATA (no such attribute) and ENOTSUP or EOPNOTSUPP (a
// filesystem that keeps no ACL, such as ext4 mounted noacl or many network
// and FUSE filesystems) read as none; any other answer, success or an
// unreadable attribute, reads as one, so a check that admits on false fails
// closed.
func accessACLPresent(err error) bool {
	return !errors.Is(err, syscall.ENODATA) && !errors.Is(err, syscall.ENOTSUP) && !errors.Is(err, syscall.EOPNOTSUPP)
}
