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
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
)

const (
	// gateDirPrefix starts a gate directory's name, and gateOwnerLock is the
	// file in it whose lock the serving abcd holds for its life. gateLeftLock is
	// the name that lock is given when the directory could not be removed, so no
	// later sweep walks it again.
	gateDirPrefix = fence.GateFolderPrefix
	gateOwnerLock = fence.GateOwner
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
	// own is the folder being removed, and lock the name of the file in it
	// that goes last; depth is how many folders deep the removal goes.
	own   fs.FileInfo
	lock  string
	depth int
}

func newGateBudget() *gateBudget {
	return &gateBudget{passes: gateRemovePasses, until: time.Now().Add(gateRemoveFor), lock: gateOwnerLock, depth: gateRemoveDepth}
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

// inOwnFolder reports whether listing name lists the gate directory's own
// folder, where the owner lock stands and the walk leaves it to its turn. A
// folder swapped for a link can lead there. The same file under a name anywhere
// else is removed as any other is.
func (b *gateBudget) inOwnFolder(root *os.Root, name string) bool {
	if b.own == nil {
		return false
	}
	info, err := root.Stat(name)
	return err == nil && os.SameFile(info, b.own)
}

// gateSweepBeside starts a sweep that nothing waits for, and gateSweepVetted
// runs between a sweep's vetting of a directory and its open. Tests replace
// both.
var (
	gateSweepBeside = func(tmp string, said *gateLines) {
		go sweepGateDirs(tmp, said)
	}
	gateSweepVetted = func(string) {}
)

// ownGateDir takes dir's owner lock, held until the file is closed or the
// process ends, and writes in it the process serving the directory, whose
// waiters take their orders from it (ReadGateOrder).
func ownGateDir(dir string, server int) (*os.File, error) {
	f, err := fsutil.CreateLockedFile(filepath.Join(dir, gateOwnerLock), 0o600)
	if err != nil {
		return nil, err
	}
	if _, err := f.WriteString(strconv.Itoa(server)); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// gateServedBy reports why the gate directory open as root is not one the
// process server serves: its owner lock names another, or nobody holds it.
func gateServedBy(root *os.Root, server int) error {
	named, err := fsutil.ReadGuardedInRoot(root, gateOwnerLock, 32)
	if err != nil {
		return errors.New("its gate directory has no owner lock abcd wrote")
	}
	if server <= 1 || string(named) != strconv.Itoa(server) {
		return errors.New("the process that started this waiter does not hold its gate directory's owner lock")
	}
	lock, err := root.OpenFile(gateOwnerLock, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer lock.Close()
	if fsutil.TryLockFile(lock) == nil {
		return errors.New("no process holds its gate directory's owner lock")
	}
	return nil
}

// NewGateFolderForTest makes a gate directory in the folder in as a server
// makes one, naming the process server as its server, for a test of the waiter
// it starts. release gives the owner lock up.
func NewGateFolderForTest(in string, server int) (dir string, release func(), err error) {
	if dir, err = os.MkdirTemp(in, gateDirPrefix); err != nil {
		return "", nil, err
	}
	f, err := ownGateDir(dir, server)
	if err != nil {
		return "", nil, err
	}
	return dir, func() { _ = f.Close() }, nil
}

// sweepGateDirs removes the gate directories under tmp whose abcd ended
// without removing them: this account's own, whose owner lock is there and
// free. One with no lock is left: a directory being made. It tells said, as it
// finds each, of this account's that stay for good: one it could not remove,
// and one marked as left, which is not walked again.
func sweepGateDirs(tmp string, said *gateLines) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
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
				said.leftover(dir, err)
			}
		}
	}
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

// removeGateDir removes the gate directory dir, open as root, and marks it as
// left where that fails.
func removeGateDir(root *os.Root, dir string) error {
	err := emptyAndRemove(root, dir, newGateBudget())
	if err != nil {
		markGateLeft(root)
	}
	return err
}

// emptyAndRemove removes the folder dir, open as root, within budget. Its
// content is removed through root alone, so a link put at dir's name is not
// followed. The budget's lock goes after everything else, so a removal cut
// short leaves a directory the next sweep still knows.
func emptyAndRemove(root *os.Root, dir string, budget *gateBudget) error {
	_ = root.Chmod(".", 0o700)
	budget.own, _ = root.Stat(".")
	for {
		if err := budget.pass(); err != nil {
			return err
		}
		names, err := gateNames(root, ".")
		if err != nil {
			return err
		}
		names = slices.DeleteFunc(names, func(n string) bool { return n == budget.lock })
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
	if err := root.Remove(budget.lock); err != nil && !errors.Is(err, fs.ErrNotExist) {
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
		if depth >= budget.depth {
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
			if budget.inOwnFolder(root, name) {
				names = slices.DeleteFunc(names, func(n string) bool { return n == budget.lock })
			}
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
