//go:build !linux

package fsutil

// probeAccessACL is false where POSIX access ACLs do not exist. On darwin a
// group's members are not read (accountFileGroupMembers), so the admission it
// guards is never made there.
func probeAccessACL(string) bool { return false }
