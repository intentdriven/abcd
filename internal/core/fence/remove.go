//go:build darwin || linux

package fence

// A launch's folder is removed while a process of the launch may still write in
// it. So nothing here changes or removes anything by a path such a process could
// turn elsewhere: every act is on an open folder or file, or on one name in a
// folder held open, and none follows a link. What cannot be removed so is left,
// and the error says which.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/sys/unix"
)

// removeAll removes p and what is in it. The folder p lies in is one no launch
// writes. A launch may have taken a folder's permissions away, or marked a file
// as one nobody may change: both are given back first.
func removeAll(p string) error {
	in, err := os.Open(filepath.Dir(p))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	return removeAt(int(in.Fd()), filepath.Base(p), p)
}

// removeAt removes name from the folder dir holds open. shown is its path, for
// the error alone.
func removeAt(dir int, name, shown string) error {
	left := func(err error) error { return fmt.Errorf("%s was not removed: %w", shown, err) }
	var st unix.Stat_t
	if err := unix.Fstatat(dir, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return nil
		}
		return left(err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR {
		// A link is removed, never what it names.
		err := unix.Unlinkat(dir, name, 0)
		if err != nil && !errors.Is(err, unix.ENOENT) {
			unmarkFile(dir, name)
			err = unix.Unlinkat(dir, name, 0)
		}
		if err != nil && !errors.Is(err, unix.ENOENT) {
			return left(err)
		}
		return nil
	}

	open := func() (int, error) {
		return unix.Openat(dir, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	}
	fd, err := open()
	if errors.Is(err, unix.EACCES) {
		if err := giveBack(dir, name); err != nil {
			return left(err)
		}
		fd, err = open()
	}
	if err != nil {
		return left(err)
	}
	held := os.NewFile(uintptr(fd), shown)
	defer held.Close()
	// On the open folder, so that what takes its name is not touched. A failure
	// of either shows in what follows.
	unmark(fd)
	_ = unix.Fchmod(fd, 0o700)
	names, first := held.Readdirnames(-1)
	if first != nil {
		first = left(first)
	}
	slices.Sort(names)
	for _, n := range names {
		if err := removeAt(fd, n, filepath.Join(shown, n)); first == nil {
			first = err
		}
	}
	if first != nil {
		return first
	}
	if err := unix.Unlinkat(dir, name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
		return left(err)
	}
	return nil
}
