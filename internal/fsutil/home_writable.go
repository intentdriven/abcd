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

// accessWriteSearch is access(2)'s W_OK|X_OK: what making a name in a
// directory takes.
const accessWriteSearch = 0x2 | 0x1

// HomeScopeWritable says why a writer of files in home/dir, under the lock
// files named locks there, would be refused before it wrote anything, as far
// as what stands there now decides it: a level that is a symlink
// (*HomeScopeLinkError) or no directory, a deepest level that exists and that
// this account cannot write, and a lock that is there and is not a regular
// file (ErrLockPathUnsafe). It creates and changes nothing, so it is what a
// caller asks before work it must not do for a write that will be refused. The
// write keeps its own guards: this is an early answer, never a promise.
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
	if syscall.Access(cur, accessWriteSearch) != nil {
		return fmt.Errorf("%s cannot be written by this account", shown)
	}
	if !whole {
		return nil
	}
	for _, lock := range locks {
		fi, err := os.Lstat(filepath.Join(cur, lock))
		if err == nil && !fi.Mode().IsRegular() {
			return fmt.Errorf("%w: the lock %s/%s is not a regular file (a symlink, or something else); "+
				"remove it, and the next write creates it afresh", ErrLockPathUnsafe, shown, lock)
		}
	}
	return nil
}
