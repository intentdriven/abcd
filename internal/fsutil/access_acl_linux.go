package fsutil

import "syscall"

// probeAccessACL reports whether path carries a POSIX access ACL beyond its
// mode bits: the system.posix_acl_access attribute, which the kernel keeps
// only for an ACL with named entries and a mask. accessACLPresent judges the
// answer.
func probeAccessACL(path string) bool {
	_, err := syscall.Getxattr(path, "system.posix_acl_access", nil)
	return accessACLPresent(err)
}
