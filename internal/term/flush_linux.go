//go:build linux

package term

import (
	"os"
	"syscall"
)

// tcflsh and tciflush are the request and argument tcflush(3) with TCIFLUSH
// makes on Linux (asm-generic/ioctls.h, termbits.h).
const (
	tcflsh   = 0x540B
	tciflush = 0
)

// DiscardInput drops every byte f's terminal holds unread, as tcflush(3)
// with TCIFLUSH does: keys typed ahead, during a wait or left from the last
// answer, never answer the question about to be drawn. A descriptor that is
// not a terminal is left alone.
func DiscardInput(f *os.File) error {
	if f == nil || !IsTerminal(f) {
		return nil
	}
	return withFd(f, func(fd int) error {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tcflsh, tciflush); errno != 0 {
			return errno
		}
		return nil
	})
}
