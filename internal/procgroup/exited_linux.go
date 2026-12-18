//go:build linux

package procgroup

import (
	"syscall"
	"unsafe"
)

// awaitExit is waitid on the pid with WNOWAIT, which reports the exit and
// leaves the zombie to its Wait.
func awaitExit(pid int) error {
	var info [128]byte // a siginfo_t
	for {
		_, _, e := syscall.Syscall6(syscall.SYS_WAITID, 1 /* P_PID */, uintptr(pid), uintptr(unsafe.Pointer(&info[0])),
			syscall.WEXITED|syscall.WNOWAIT, 0, 0)
		switch e {
		case 0:
			return nil
		case syscall.EINTR:
		default:
			return e
		}
	}
}
