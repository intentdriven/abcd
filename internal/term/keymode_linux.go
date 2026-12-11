//go:build linux

package term

import (
	"syscall"
	"unsafe"
)

// termAttrs are a terminal's attributes, struct termios.
type termAttrs = syscall.Termios

// getAttrs reads fd's attributes, as tcgetattr(3) does (TCGETS).
func getAttrs(fd int) (termAttrs, error) {
	var a termAttrs
	return a, termIoctl(fd, syscall.TCGETS, unsafe.Pointer(&a))
}

// setAttrs writes fd's attributes, as tcsetattr(3) with TCSANOW does
// (TCSETS), the request golang.org/x/term's Restore makes.
func setAttrs(fd int, a termAttrs) error {
	return termIoctl(fd, syscall.TCSETS, unsafe.Pointer(&a))
}

// foregroundGroup is fd's foreground process group, as tcgetpgrp(3) reads
// it (TIOCGPGRP); a terminal that is not this process's controlling
// terminal answers ENOTTY.
func foregroundGroup(fd int) (int, error) {
	var g int32
	err := termIoctl(fd, syscall.TIOCGPGRP, unsafe.Pointer(&g))
	return int(g), err
}

// keyAttrs is key mode made from a: line buffering and echo cleared, and a
// read returning at the first byte with no timer. With controls, output flow
// control (IXON) and the extended input characters (IEXTEN: C-v) are cleared
// too. Nothing else changes.
func keyAttrs(a termAttrs, controls bool) termAttrs {
	a.Lflag &^= syscall.ICANON | syscall.ECHO
	if controls {
		a.Iflag &^= syscall.IXON
		a.Lflag &^= syscall.IEXTEN
	}
	a.Cc[syscall.VMIN] = 1
	a.Cc[syscall.VTIME] = 0
	return a
}

// termIoctl makes one terminal request on fd.
func termIoctl(fd int, req uintptr, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

// sessionOf is the session pid belongs to (0: this process), as getsid(2);
// the syscall package names no wrapper for it on linux.
func sessionOf(pid int) (int, error) {
	sid, _, errno := syscall.RawSyscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return int(sid), nil
}

// tcflsh is the TCFLSH request on the release targets (amd64 and arm64);
// the syscall package names it for arm64 alone.
// 0x540B is right for amd64, 386, arm and arm64; mips, ppc64, sparc and alpha use another.
const tcflsh = 0x540B

// flushInput discards what fd's terminal holds that nothing has read yet, as
// tcflush(3) with TCIFLUSH does (TCFLSH, whose argument is the queue itself).
func flushInput(fd int) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tcflsh, uintptr(syscall.TCIFLUSH)); errno != 0 {
		return errno
	}
	return nil
}
