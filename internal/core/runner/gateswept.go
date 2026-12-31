package runner

// gateswept.go is the gate directory's life. The abcd serving one holds a lock
// in it, so a directory whose abcd was killed is known by its free lock and
// removed by the next abcd that serves one.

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

const (
	// gateDirPrefix starts a gate directory's name, and gateOwnerLock is the
	// file in it whose lock the serving abcd holds for its life. gateLeftLock is
	// the name that lock is given when the directory could not be removed, so no
	// later sweep walks it again.
	gateDirPrefix = "abcd-gate-"
	gateOwnerLock = "owner.lock"
	gateLeftLock  = "owner.left"
	// gateRemoveDepth is how many folders deep a removal goes. abcd's own files
	// lie a few deep; a deeper tree is left.
	gateRemoveDepth = 32
)

// gateRemovePasses is how many times one removal lists a folder, and
// gateRemoveFor how long it goes on. abcd's own files need a small part of
// either; a directory that needs more is left. Tests replace both.
var (
	gateRemovePasses = 4096
	gateRemoveFor    = time.Minute
)

var (
	errGateDeep = errors.New("it holds folders deeper than abcd removes")
	errGateMuch = errors.New("it holds more than abcd removes")
	errGateSlow = errors.New("removing it took longer than abcd gives one directory")
	errGateLeft = errors.New("an earlier abcd could not remove it")
)

// gateBudget is what is left of one removal's passes and time.
type gateBudget struct {
	passes int
	until  time.Time
	// lock is the owner lock of the directory being removed.
	lock fs.FileInfo
}

func newGateBudget() *gateBudget {
	return &gateBudget{passes: gateRemovePasses, until: time.Now().Add(gateRemoveFor)}
}

// pass takes one listing of a folder out of the budget.
func (b *gateBudget) pass() error {
	if b.passes <= 0 {
		return errGateMuch
	}
	if !time.Now().Before(b.until) {
		return errGateSlow
	}
	b.passes--
	return nil
}

// ownerLock reports whether path leads to the removal's owner lock, which the
// walk leaves to its turn whatever folder it was listed in.
func (b *gateBudget) ownerLock(root *os.Root, path string) bool {
	if b.lock == nil || filepath.Base(path) != gateOwnerLock {
		return false
	}
	info, err := root.Lstat(path)
	return err == nil && os.SameFile(info, b.lock)
}

// gateSweepBeside starts a sweep that nothing waits for, and gateSweepVetted
// runs between a sweep's vetting of a directory and its open. Tests replace
// both.
var (
	gateSweepBeside = func(tmp string, say func(string)) {
		go func() {
			for _, line := range sweepGateDirs(tmp) {
				say(line)
			}
		}()
	}
	gateSweepVetted = func(string) {}
)

// ownGateDir takes dir's owner lock, held until the file is closed or the
// process ends.
func ownGateDir(dir string) (*os.File, error) {
	return fsutil.CreateLockedFile(filepath.Join(dir, gateOwnerLock), 0o600)
}

// sweepGateDirs removes the gate directories under tmp whose abcd ended
// without removing them: this account's own, whose owner lock is there and
// free. One with no lock is left: a directory being made, and one that could
// not be removed before. It gives a line for each directory of this account's
// that stays for good: one it could not remove, and one marked as left, which
// is not walked again.
func sweepGateDirs(tmp string) (stay []string) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), gateDirPrefix) {
			dir := filepath.Join(tmp, e.Name())
			err := sweepGateDir(dir)
			if err == nil {
				continue
			}
			// One another sweep removed meanwhile is gone, whatever this one met.
			if _, at := os.Lstat(dir); at == nil {
				stay = append(stay, fmt.Sprintf("abcd: the gate directory %s stays until it is removed by hand: %v",
					fsutil.RedactHome(dir), err))
			}
		}
	}
	return stay
}

// sweepGateDir removes dir where it is this account's and its owner lock is
// free. Everything is done through the folder that was vetted, so what is put
// at its name afterwards is not followed. The error is why dir stays for good.
func sweepGateDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedHere(info) {
		return nil
	}
	gateSweepVetted(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil
	}
	defer root.Close()
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		return nil
	}
	if marked, err := root.Lstat(gateLeftLock); err == nil && marked.Mode().IsRegular() {
		return errGateLeft
	}
	if held, err := root.Lstat(gateOwnerLock); err != nil || !held.Mode().IsRegular() {
		return nil
	}
	lock, err := root.OpenFile(gateOwnerLock, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer lock.Close()
	if fsutil.TryLockFile(lock) != nil {
		return nil
	}
	return removeGateDir(root, dir)
}

// removeGateDir removes the gate directory dir, open as root. Its content is
// removed through root alone, so a link put at dir's name is not followed. The
// owner lock goes after everything else, so a removal cut short leaves a
// directory the next sweep still knows; one that fails marks it as left.
func removeGateDir(root *os.Root, dir string) (err error) {
	defer func() {
		if err != nil {
			markGateLeft(root)
		}
	}()
	_ = root.Chmod(".", 0o700)
	budget := newGateBudget()
	budget.lock, _ = root.Lstat(gateOwnerLock)
	for {
		if err := budget.pass(); err != nil {
			return err
		}
		names, err := gateNames(root, ".")
		if err != nil {
			return err
		}
		names = slices.DeleteFunc(names, func(n string) bool { return n == gateOwnerLock })
		if len(names) == 0 {
			break
		}
		for _, n := range names {
			if err := removeUnder(root, n, 1, budget); err != nil {
				return err
			}
		}
	}
	// The directory's own name goes only while it still names what was emptied.
	held, err := root.Stat(".")
	if err != nil {
		return err
	}
	if at, err := os.Lstat(dir); err != nil || !os.SameFile(held, at) {
		return errors.New("it is no longer where abcd made it")
	}
	if err := root.Remove(gateOwnerLock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Remove(dir)
}

// markGateLeft marks the directory open as root as one no sweep walks again:
// the owner lock takes the name gateLeftLock, or a file of that name is made
// where the lock is gone.
func markGateLeft(root *os.Root) {
	if root.Rename(gateOwnerLock, gateLeftLock) == nil {
		return
	}
	if f, err := root.OpenFile(gateLeftLock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		_ = f.Close()
	}
}

// removeUnder removes what stands at name in root, depth folders down, and all
// it holds, following no link out of root. No folder is held open while
// another is walked, whatever the depth, and each is given back to its owner
// first, so a mode the command set cannot keep it. Each listing comes out of
// the removal's budget.
func removeUnder(root *os.Root, name string, depth int, budget *gateBudget) error {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		if depth >= gateRemoveDepth {
			return errGateDeep
		}
		_ = root.Chmod(name, 0o700)
		gateVetted(root, name)
		for {
			if err := budget.pass(); err != nil {
				return err
			}
			// A name that is no longer a folder that opens is left to Remove.
			names, err := gateNames(root, name)
			names = slices.DeleteFunc(names, func(n string) bool { return budget.ownerLock(root, filepath.Join(name, n)) })
			if err != nil || len(names) == 0 {
				break
			}
			for _, n := range names {
				if err := removeUnder(root, filepath.Join(name, n), depth+1, budget); err != nil {
					return err
				}
			}
		}
	}
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// gateNames is some of the names in the folder name of root, up to 256, the
// folder closed again before any of them is walked.
func gateNames(root *os.Root, name string) ([]string, error) {
	d, err := openGateDir(root, name)
	if err != nil {
		return nil, err
	}
	defer d.Close()
	names, err := d.Readdirnames(256)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return names, err
}
