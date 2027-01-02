package fsutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
)

// access(2)'s bits: what making a name in a directory takes (W_OK|X_OK), and
// what opening a lock takes (R_OK|W_OK).
const (
	accessWriteSearch = 0x2 | 0x1
	accessReadWrite   = 0x4 | 0x2
)

// HomeScopeWritable says why files written into home/dir, under the lock files
// named locks there, would not be written or would not be read back, as far as
// what stands there now decides it: a level that is a symlink
// (*HomeScopeLinkError) or no directory, a level the readers of a declaration
// refuse (OpenHomeDeclarationScope's own judgement), a deepest level that
// exists and that this account cannot write, and a lock that is there and is
// not a regular file (ErrLockPathUnsafe) or cannot be opened by this account.
// It creates and changes nothing, so it is what a caller asks before work it
// must not do for a write that will be refused. The write keeps its own guards:
// this is an early answer, never a promise.
func HomeScopeWritable(home, dir string, locks ...string) error {
	if !ValidRelPath(dir) {
		return &os.PathError{Op: "homescopewritable", Path: dir, Err: os.ErrInvalid}
	}
	if err := HomeScopeLink(home, path.Join(dir, "file")); err != nil {
		return err
	}
	cur, shown, whole := home, "~", true
	for _, part := range strings.Split(dir, "/") {
		next := filepath.Join(cur, part)
		fi, err := os.Lstat(next)
		if errors.Is(err, fs.ErrNotExist) {
			whole = false
			break
		}
		if err != nil {
			return fmt.Errorf("%s/%s could not be examined", shown, part)
		}
		cur, shown = next, shown+"/"+part
		if !fi.IsDir() {
			return fmt.Errorf("%s is not a directory", shown)
		}
	}
	// A level not there yet is made by the write, with nothing to judge.
	switch root, err := OpenHomeDeclarationScope(home, dir); {
	case err == nil:
		_ = root.Close()
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if syscall.Access(cur, accessWriteSearch) != nil {
		return fmt.Errorf("%s cannot be written by this account", shown)
	}
	if !whole {
		return nil
	}
	for _, lock := range locks {
		p := filepath.Join(cur, lock)
		fi, err := os.Lstat(p)
		switch {
		case err != nil:
			// Not there: the write makes it.
		case !fi.Mode().IsRegular():
			return fmt.Errorf("%w: the lock %s/%s is not a regular file (a symlink, or something else); "+
				"remove it, and the next write creates it afresh", ErrLockPathUnsafe, shown, lock)
		case syscall.Access(p, accessReadWrite) != nil:
			return fmt.Errorf("the lock %s/%s cannot be opened by this account; give yourself read and write on it, "+
				"or remove it, and the next write creates it afresh", shown, lock)
		}
	}
	return nil
}
