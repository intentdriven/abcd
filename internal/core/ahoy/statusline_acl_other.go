//go:build !darwin

package ahoy

// readACL reads no list off macOS: on Linux a POSIX access ACL's mask shows as
// the group bits, which the check reads.
func readACL(string) (entry int, granted bool, err error) { return 0, false, nil }
