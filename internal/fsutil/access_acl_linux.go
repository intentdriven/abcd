package fsutil

import "syscall"

// probeAccessACL reports whether path may carry an access ACL beyond its mode
// bits (accessACLFromProbe), from the type of the filesystem holding it
// (statfsType) and a read of its system.posix_acl_access attribute.
func probeAccessACL(path string) bool {
	return accessACLFromProbe(path, statfsType, readAccessACLAttr)
}

// statfsType is the f_type magic number statfs(2) gives for the filesystem
// holding path. A var so a Linux test can stand a type in; production never
// reassigns it.
var statfsType = func(path string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return int64(st.Type), nil
}

// readAccessACLAttr reads path's system.posix_acl_access attribute, which the
// kernel keeps only for an ACL with named entries and a mask, and returns the
// read's error.
func readAccessACLAttr(path string) error {
	_, err := syscall.Getxattr(path, "system.posix_acl_access", nil)
	return err
}
