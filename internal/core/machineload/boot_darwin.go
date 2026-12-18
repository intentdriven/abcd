//go:build darwin

package machineload

import (
	"regexp"
	"syscall"
)

// bootSessionRe is the shape kern.bootsessionuuid has: an upper-case UUID.
var bootSessionRe = regexp.MustCompile(`^[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)

// BootSessionID names the boot this macOS machine is in, from the
// kern.bootsessionuuid sysctl, which changes at every boot; "" where it does not
// read as one. It names the boot only: a process's start on it is not read.
func BootSessionID() string {
	raw, err := syscall.Sysctl("kern.bootsessionuuid")
	if err != nil || !bootSessionRe.MatchString(raw) {
		return ""
	}
	return raw
}
