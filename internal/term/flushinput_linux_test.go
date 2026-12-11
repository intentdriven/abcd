//go:build linux

package term

import (
	"syscall"
	"unsafe"
)

// inputPending is how many bytes fd's terminal holds unread (TIOCINQ).
func inputPending(fd int) (int, error) {
	var n int32
	err := termIoctl(fd, syscall.TIOCINQ, unsafe.Pointer(&n))
	return int(n), err
}
