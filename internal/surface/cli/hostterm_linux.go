//go:build linux

package cli

import (
	"strconv"
	"syscall"
	"unsafe"
)

// openHostPty opens a pseudo-terminal of abcd's own: the controlling end's
// descriptor, which abcd relays from, and the path of the terminal end the
// child takes. unlockpt(3) is the TIOCSPTLCK request with zero and
// ptsname(3) is TIOCGPTN. The controlling end is closed on exec.
func openHostPty() (master int, path string, err error) {
	m, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, "", err
	}
	var unlock int32
	var n uint32
	for _, req := range []struct{ n, arg uintptr }{
		{syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))},
		{syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))},
	} {
		if err := hostIoctl(m, req.n, req.arg); err != nil {
			_ = syscall.Close(m)
			return -1, "", err
		}
	}
	return m, "/dev/pts/" + strconv.FormatUint(uint64(n), 10), nil
}

// hostWaitOptions is waitid(2)'s WEXITED, WSTOPPED and WNOWAIT.
const hostWaitOptions = 0x4 | 0x2 | 0x01000000

// hostTtyPath is a path whose opening opens the terminal on fd anew.
func hostTtyPath(fd int) (string, error) {
	return "/proc/self/fd/" + strconv.Itoa(fd), nil
}

// sysSelect is select(2) on the read and write sets.
func sysSelect(n int, r, w *syscall.FdSet, tv *syscall.Timeval) error {
	_, err := syscall.Select(n, r, w, nil, tv)
	return err
}
