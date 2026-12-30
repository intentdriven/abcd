//go:build darwin

package cli

import (
	"bytes"
	"syscall"
	"unsafe"
)

// openHostPty opens a pseudo-terminal of abcd's own: the controlling end's
// descriptor, which abcd relays from, and the path of the terminal end the
// child takes. grantpt(3), unlockpt(3) and ptsname(3) are the TIOCPTYGRANT,
// TIOCPTYUNLK and TIOCPTYGNAME requests. Both ends are closed on exec.
//
// internal/term/ptytest opens one the same way, for tests alone; nothing in
// production imports it.
func openHostPty() (master int, path string, err error) {
	m, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, "", err
	}
	var name [128]byte
	for _, req := range []struct{ n, arg uintptr }{
		{syscall.TIOCPTYGRANT, 0},
		{syscall.TIOCPTYUNLK, 0},
		{syscall.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))},
	} {
		if err := hostIoctl(m, req.n, req.arg); err != nil {
			_ = syscall.Close(m)
			return -1, "", err
		}
	}
	i := bytes.IndexByte(name[:], 0)
	if i <= 0 {
		_ = syscall.Close(m)
		return -1, "", syscall.EINVAL
	}
	return m, string(name[:i]), nil
}

// sysSelect is select(2) on the read and write sets.
func sysSelect(n int, r, w *syscall.FdSet, tv *syscall.Timeval) error {
	return syscall.Select(n, r, w, nil, tv)
}
