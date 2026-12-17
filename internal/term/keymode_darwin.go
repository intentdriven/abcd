//go:build darwin

package term

import (
	"syscall"
	"unsafe"
)

// termAttrs are a terminal's attributes, struct termios.
type termAttrs = syscall.Termios

// getAttrs reads fd's attributes, as tcgetattr(3) does (TIOCGETA).
func getAttrs(fd int) (termAttrs, error) {
	var a termAttrs
	return a, termIoctl(fd, syscall.TIOCGETA, unsafe.Pointer(&a))
}

// setAttrs writes fd's attributes, as tcsetattr(3) with TCSANOW does
// (TIOCSETA), the request golang.org/x/term's Restore makes.
func setAttrs(fd int, a termAttrs) error {
	return termIoctl(fd, syscall.TIOCSETA, unsafe.Pointer(&a))
}

// foregroundGroup is fd's foreground process group, as tcgetpgrp(3) reads
// it (TIOCGPGRP); a terminal that is not this process's controlling
// terminal answers ENOTTY.
func foregroundGroup(fd int) (int, error) {
	var g int32
	err := termIoctl(fd, syscall.TIOCGPGRP, unsafe.Pointer(&g))
	return int(g), err
}

// vdisable is _POSIX_VDISABLE: a control character set to it matches no key.
const vdisable = 0xff

// keyAttrs is key mode made from a: line buffering and echo cleared, and a
// read returning at the first byte with no timer. With controls, output flow
// control (IXON) and the extended input characters (IEXTEN: C-v, C-o and the
// delayed suspend C-y) are cleared too. With NoSuspend, the suspend
// character (VSUSP, and VDSUSP on macOS) is switched off, so Ctrl-Z is a key and
// no signal. Nothing else changes.
func keyAttrs(a termAttrs, opts KeyOption) termAttrs {
	a.Lflag &^= syscall.ICANON | syscall.ECHO
	if opts&PassControls != 0 {
		a.Iflag &^= syscall.IXON
		a.Lflag &^= syscall.IEXTEN
	}
	if opts&NoSuspend != 0 {
		a.Cc[syscall.VSUSP] = vdisable
		a.Cc[syscall.VDSUSP] = vdisable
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

// stopSelf stops this process with SIGSTOP and returns only once it has been
// continued. On macOS kill(2) suffices: the kernel suspends the whole task
// before the call returns to the calling thread, so no code after the stop
// runs until a SIGCONT. (Linux needs the thread-directed signal; see
// keymode_linux.go.)
func stopSelf() { _ = syscall.Kill(syscall.Getpid(), syscall.SIGSTOP) }

// sessionOf is the session pid belongs to (0: this process), as getsid(2).
func sessionOf(pid int) (int, error) { return syscall.Getsid(pid) }

// waitAttrs is a with a read that returns after at most a tenth of a second
// when nothing arrives (VMIN 0, VTIME 1): the escape wait.
func waitAttrs(a termAttrs) termAttrs {
	a.Cc[syscall.VMIN] = 0
	a.Cc[syscall.VTIME] = 1
	return a
}

// flushInput discards what fd's terminal holds that nothing has read yet, as
// tcflush(3) with TCIFLUSH does (TIOCFLUSH with FREAD, 1 in <sys/fcntl.h>).
func flushInput(fd int) error {
	which := int32(1)
	return termIoctl(fd, syscall.TIOCFLUSH, unsafe.Pointer(&which))
}
