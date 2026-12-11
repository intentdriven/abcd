//go:build darwin

package term

import "unsafe"

// inputPending is how many bytes fd's terminal holds unread (FIONREAD,
// _IOR('f', 127, int)).
func inputPending(fd int) (int, error) {
	var n int32
	err := termIoctl(fd, 0x4004667f, unsafe.Pointer(&n))
	return int(n), err
}
