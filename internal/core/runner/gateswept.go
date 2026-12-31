package runner

// gateswept.go is the gate directory's life. The abcd serving one holds a lock
// in it, so a directory whose abcd was killed is known by its free lock and
// removed by the next abcd that serves one.

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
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

var errGateDeep = errors.New("it holds folders deeper than abcd removes")

// gateSweepBeside starts a sweep that nothing waits for, and gateSweepVetted
// runs between a sweep's vetting of a directory and its open. Tests replace
// both.
var (
	gateSweepBeside = func(tmp string) { go sweepGateDirs(tmp) }
	gateSweepVetted = func(string) {}
)

// ownGateDir takes dir's owner lock, held until the file is closed or the
// process ends. It is taken on a file under another name and moved into place,
// so the name is never seen free while its owner lives.
func ownGateDir(dir string) (*os.File, error) {
	part := filepath.Join(dir, gateOwnerLock+gatePartSuffix)
	f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		err = os.Rename(part, filepath.Join(dir, gateOwnerLock))
	}
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// sweepGateDirs removes the gate directories under tmp whose abcd ended
// without removing them: this account's own, whose owner lock is there and
// free. One with no lock is left: a directory being made, and one that could
// not be removed before.
func sweepGateDirs(tmp string) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), gateDirPrefix) {
			sweepGateDir(filepath.Join(tmp, e.Name()))
		}
	}
}

// sweepGateDir removes dir where it is this account's and its owner lock is
// free. Everything is done through the folder that was vetted, so what is put
// at its name afterwards is not followed.
func sweepGateDir(dir string) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedHere(info) {
		return
	}
	gateSweepVetted(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	if opened, err := root.Stat("."); err != nil || !os.SameFile(info, opened) {
		return
	}
	if held, err := root.Lstat(gateOwnerLock); err != nil || !held.Mode().IsRegular() {
		return
	}
	lock, err := root.OpenFile(gateOwnerLock, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return
	}
	_ = removeGateDir(root, dir)
}

// removeGateDir removes the gate directory dir, open as root. Its content is
// removed through root alone, so a link put at dir's name is not followed. The
// owner lock goes after everything else, so a removal cut short leaves a
// directory the next sweep still knows; one that fails gives the lock the name
// no sweep looks for.
func removeGateDir(root *os.Root, dir string) (err error) {
	defer func() {
		if err != nil {
			_ = root.Rename(gateOwnerLock, gateLeftLock)
		}
	}()
	_ = root.Chmod(".", 0o700)
	for {
		names, err := gateNames(root, ".")
		if err != nil {
			return err
		}
		names = slices.DeleteFunc(names, func(n string) bool { return n == gateOwnerLock })
		if len(names) == 0 {
			break
		}
		for _, n := range names {
			if err := removeUnder(root, n, 1); err != nil {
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

// removeUnder removes what stands at name in root, depth folders down, and all
// it holds, following no link out of root. No folder is held open while
// another is walked, whatever the depth, and each is given back to its owner
// first, so a mode the command set cannot keep it.
func removeUnder(root *os.Root, name string, depth int) error {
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
			// A name that is no longer a folder that opens is left to Remove.
			names, err := gateNames(root, name)
			if err != nil || len(names) == 0 {
				break
			}
			for _, n := range names {
				if err := removeUnder(root, filepath.Join(name, n), depth+1); err != nil {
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
