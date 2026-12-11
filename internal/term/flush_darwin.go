//go:build darwin

package term

import (
	"os"
	"syscall"
	"unsafe"
)

// fread is TIOCFLUSH's argument for the input queue (sys/fcntl.h FREAD).
const fread = 1

// DiscardInput drops every byte f's terminal holds unread, as tcflush(3)
// with TCIFLUSH does (TIOCFLUSH, FREAD): keys typed ahead, during a wait or
// left from the last answer, never answer the question about to be drawn.
// A descriptor that is not a terminal is left alone.
func DiscardInput(f *os.File) error {
	if f == nil || !IsTerminal(f) {
		return nil
	}
	which := int32(fread)
	return withFd(f, func(fd int) error { return termIoctl(fd, syscall.TIOCFLUSH, unsafe.Pointer(&which)) })
}
