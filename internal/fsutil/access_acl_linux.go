package fsutil

import (
	"errors"
	"syscall"
)

// probeAccessACL reports whether path carries a POSIX access ACL beyond its
// mode bits: the system.posix_acl_access attribute, which the kernel keeps
// only for an ACL with named entries and a mask. Only ENODATA (no such
// attribute) reads as none; every other answer, an unsupported or unreadable
// attribute included, reads as one, so a check that admits on false fails
// closed.
func probeAccessACL(path string) bool {
	_, err := syscall.Getxattr(path, "system.posix_acl_access", nil)
	return !errors.Is(err, syscall.ENODATA)
}
