package runner

// lockedfolder.go is a folder a caller outside this package keeps in the
// temporary folder while one run of it lives: a file in it is locked by that
// run, and holds the words that say what made the folder. Several accounts may
// share a temporary folder, so such a folder is removed as a gate directory is
// (gateswept.go): it is this account's, what is removed goes through the folder
// that was vetted, and the lock goes after everything else.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// lockedPasses and lockedDepth bound the removal of such folders. A laid
// project holds up to maxCodexProjectFiles files, which is far more than a gate
// directory holds, and a project deeper than the removal goes is refused before
// it is laid (RemovableOnceLaid). The time a removal or a sweep may take is a
// gate directory's.
const lockedPasses = 1 << 20

// lockedDepth is a variable so that a test can cross it with a few folders.
var lockedDepth = 512

func newLockedBudget(lock string) *gateBudget {
	return &gateBudget{passes: lockedPasses, until: time.Now().Add(gateRemoveFor), lock: lock, depth: lockedDepth}
}

// RemovableOnceLaid refuses p where, laid in a folder of such a folder, it
// would hold folders deeper than its removal goes: the folder it is laid in is
// the first, and every folder of a path one deeper.
func (p *Project) RemovableOnceLaid() error {
	most := lockedDepth - 2
	deep := func(path string) bool { return strings.Count(path, "/") > most }
	if slices.ContainsFunc(p.files, func(f codexFile) bool { return deep(f.path) }) ||
		slices.ContainsFunc(p.over, func(f ProjectFile) bool { return deep(f.Path) }) {
		return fmt.Errorf("the project holds a file more than %d folders deep, which abcd could lay and not remove again", most)
	}
	return nil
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
// next. left is the folders it set about removing and could not.
func SweepLockedFolders(tmp, prefix, lock, mark string) (left []string) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return nil
	}
	budget := newLockedBudget(lock)
	for _, e := range entries {
		if !time.Now().Before(budget.until) {
			break
		}
		// A link is no directory here, so none is followed.
		if !e.IsDir() || !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		dir := filepath.Join(tmp, e.Name())
		if sweepLockedFolder(dir, mark, budget) != nil {
			// One another sweep removed meanwhile is gone, whatever this one met.
			if _, at := os.Lstat(dir); at == nil {
				left = append(left, dir)
			}
		}
	}
	return left
}

// sweepLockedFolder removes dir where it is such a folder and its run has
// ended. The error is a removal's: a folder it leaves alone is none.
func sweepLockedFolder(dir, mark string, budget *gateBudget) error {
	info, root := openOwnFolder(dir)
	if root == nil {
		return nil
	}
	defer root.Close()
	if info.Mode().Perm()&0o022 != 0 {
		return nil
	}
	held, err := root.Lstat(budget.lock)
	if err != nil || !held.Mode().IsRegular() || !ownedHere(held) {
		return nil
	}
	f, err := root.OpenFile(budget.lock, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	// Closed after the removal, so the lock stays held while it runs.
	defer f.Close()
	if opened, err := f.Stat(); err != nil || !os.SameFile(held, opened) || fsutil.TryLockFile(f) != nil {
		return nil
	}
	if got, err := io.ReadAll(io.LimitReader(f, int64(len(mark))+1)); err != nil || string(got) != mark {
		return nil
	}
	return emptyAndRemove(root, dir, budget)
}
