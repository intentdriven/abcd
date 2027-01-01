package runner

// lockedfolder.go is a folder a caller outside this package keeps in the
// temporary folder while one run of it lives: a file in it is locked by that
// run, and holds the words that say what made the folder. Several accounts may
// share a temporary folder, so such a folder is removed as a gate directory is
// (gateswept.go): it is this account's, what is removed goes through the folder
// that was vetted, and the lock goes after everything else.

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// lockedPasses and lockedDepth bound the removal of such folders. A laid
// project holds up to maxCodexProjectFiles files, as deep as a path's length
// allows, which is far more than a gate directory holds. The time a removal or
// a sweep may take is a gate directory's.
const (
	lockedPasses = 1 << 20
	lockedDepth  = 512
)

func newLockedBudget(lock string) *gateBudget {
	return &gateBudget{passes: lockedPasses, until: time.Now().Add(gateRemoveFor), lock: lock, depth: lockedDepth}
}

// openOwnFolder opens dir where it is a folder of this account's, as the same
// folder that was looked at. root is nil where it is not.
func openOwnFolder(dir string) (fs.FileInfo, *os.Root) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedHere(info) {
		return nil, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil
	}
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		_ = root.Close()
		return nil, nil
	}
	return info, root
}

// RemoveLockedFolder removes the folder dir, which made describes as it stood
// when it was made and whose file lock the caller holds. Anything else that
// stands at dir by now is left.
func RemoveLockedFolder(dir, lock string, made fs.FileInfo) error {
	info, root := openOwnFolder(dir)
	if root == nil {
		return errors.New("the folder is not there as it was made")
	}
	defer root.Close()
	if !os.SameFile(made, info) {
		return errors.New("another folder stands where this one was made")
	}
	return emptyAndRemove(root, dir, newLockedBudget(lock))
}

// SweepLockedFolders removes the folders of tmp, named from prefix, whose run
// has ended. Only one that was made as such a folder is touched: this
// account's, writable by no other, with a regular file lock of this account's
// that holds mark and that nobody has locked. One time and one number of
// listings bound the whole sweep, and what is left over is met again by the
// next.
func SweepLockedFolders(tmp, prefix, lock, mark string) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	budget := newLockedBudget(lock)
	for _, e := range entries {
		if !time.Now().Before(budget.until) {
			return
		}
		// A link is no directory here, so none is followed.
		if e.IsDir() && strings.HasPrefix(e.Name(), prefix) {
			sweepLockedFolder(filepath.Join(tmp, e.Name()), mark, budget)
		}
	}
}

func sweepLockedFolder(dir, mark string, budget *gateBudget) {
	info, root := openOwnFolder(dir)
	if root == nil {
		return
	}
	defer root.Close()
	if info.Mode().Perm()&0o022 != 0 {
		return
	}
	held, err := root.Lstat(budget.lock)
	if err != nil || !held.Mode().IsRegular() || !ownedHere(held) {
		return
	}
	f, err := root.OpenFile(budget.lock, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return
	}
	// Closed after the removal, so the lock stays held while it runs.
	defer f.Close()
	if opened, err := f.Stat(); err != nil || !os.SameFile(held, opened) || fsutil.TryLockFile(f) != nil {
		return
	}
	if got, err := io.ReadAll(io.LimitReader(f, int64(len(mark))+1)); err != nil || string(got) != mark {
		return
	}
	_ = emptyAndRemove(root, dir, budget)
}
