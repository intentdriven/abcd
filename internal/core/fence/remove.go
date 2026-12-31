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
	"strings"

	"golang.org/x/sys/unix"
)

// mostDeep is how many folders down, one inside another, a removal goes: it
// holds each of them open while it removes what is in it. No branch or object
// git stores lies near as deep.
const mostDeep = 1000

// mostShown is about the most bytes of a path an error carries: of a longer one
// it shows the start and the end.
const mostShown = 1024

// removeAll removes p and what is in it, as far as it can. The folder p lies in
// is one no launch writes. Rights taken from a folder are given back, and a mark
// that forbids a change is taken off, where either stands alone. macOS gives no
// rights back to a folder that also has the mark, and a file that may not be read
// does not open to have its mark taken off: each is left, as is what lies more
// than mostDeep folders down, and the error names the first thing left. The
// file that names the folder's owner goes last, and only once all else in the
// folder is gone, so what is left still says whose it is.
func removeAll(p string) error { return (&removal{top: p}).all() }

// RemoveAll is removeAll for the folders a launch was given to write in, as its
// adapter and the launch point remove them.
func RemoveAll(p string) error { return removeAll(p) }

// removal is one removeAll on its way down. It keeps the names from top to where
// it is, and makes a path of them for an error alone.
type removal struct {
	top   string
	below []string
	// err tells of the first thing left.
	err error
	// listed, where a test sets it, is called once a folder has been listed.
	listed func()
}

func (r *removal) all() error {
	in, err := os.Open(filepath.Dir(r.top))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer in.Close()
	r.remove(int(in.Fd()), filepath.Base(r.top))
	return r.err
}

// leave records that what the removal is at stays, and reports that it is not
// gone.
func (r *removal) leave(why error) bool {
	if r.err == nil {
		p := filepath.Join(r.top, filepath.Join(r.below...))
		if len(p) > mostShown {
			p = strings.ToValidUTF8(p[:mostShown/2]+"..."+p[len(p)-mostShown/2:], "")
		}
		r.err = fmt.Errorf("%s was not removed: %w", p, why)
	}
	return false
}

// remove removes name from the folder dir holds open, and reports whether it is
// gone.
func (r *removal) remove(dir int, name string) bool {
	var st unix.Stat_t
	if err := unix.Fstatat(dir, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return true
		}
		return r.leave(err)
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR {
		// A link is removed, never what it names.
		err := unix.Unlinkat(dir, name, 0)
		if err != nil && !errors.Is(err, unix.ENOENT) {
			unmarkFile(dir, name)
			err = unix.Unlinkat(dir, name, 0)
		}
		if err != nil && !errors.Is(err, unix.ENOENT) {
			return r.leave(err)
		}
		return true
	}
	if len(r.below) > mostDeep {
		return r.leave(fmt.Errorf("it lies more than %d folders down", mostDeep))
	}

	open := func() (int, error) {
		return unix.Openat(dir, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	}
	fd, err := open()
	if errors.Is(err, unix.EACCES) {
		if err := giveBack(dir, name); err != nil {
			return r.leave(err)
		}
		fd, err = open()
	}
	if err != nil {
		return r.leave(err)
	}
	held := os.NewFile(uintptr(fd), name)
	defer held.Close()
	// On the open folder, so that what takes its name is not touched. A failure
	// of either shows in what follows.
	unmark(fd)
	_ = unix.Fchmod(fd, 0o700)
	names, err := held.Readdirnames(-1)
	empty := true
	if err != nil {
		empty = r.leave(err)
	}
	if r.listed != nil {
		r.listed()
	}
	slices.Sort(names)
	top := len(r.below) == 0
	if i := slices.Index(names, ownerFile); top && i >= 0 {
		names = append(slices.Delete(names, i, i+1), ownerFile)
	}
	for _, n := range names {
		if top && n == ownerFile && !empty {
			continue
		}
		r.below = append(r.below, n)
		if !r.remove(fd, n) {
			empty = false
		}
		r.below = r.below[:len(r.below)-1]
	}
	if !empty {
		return false
	}
	if err := unix.Unlinkat(dir, name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
		return r.leave(err)
	}
	return true
}
