package fence

import (
	"strconv"

	"golang.org/x/sys/unix"
)

// giveBack gives the owner of the folder name, in the folder dir holds open,
// every right over it again. A folder with no permission does not open for
// reading, but it does as a path alone, and the mode goes to what that handle
// holds.
func giveBack(dir int, name string) error {
	fd, err := unix.Openat(dir, name, unix.O_PATH|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	return unix.Chmod("/proc/self/fd/"+strconv.Itoa(fd), 0o700)
}

// unmark and unmarkFile do nothing: here only root marks a file as one nobody
// may change.
func unmark(int) {}

func unmarkFile(int, string) {}
