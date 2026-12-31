package runner

// gateswept.go is the gate directory's life. The abcd serving one holds a lock
// in it, so a directory whose abcd was killed is known by its free lock and
// removed by the next abcd that serves one.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	// gateDirPrefix starts a gate directory's name, and gateOwnerLock is the
	// file in it whose lock the serving abcd holds for its life.
	gateDirPrefix = "abcd-gate-"
	gateOwnerLock = "owner.lock"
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
// free. One with no lock, a directory being made among them, is left.
func sweepGateDirs(tmp string) {
	entries, err := os.ReadDir(tmp)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), gateDirPrefix) {
			continue
		}
		dir := filepath.Join(tmp, e.Name())
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() || !ownedHere(info) {
			continue
		}
		lock, err := os.OpenFile(filepath.Join(dir, gateOwnerLock), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			if root, err := os.OpenRoot(dir); err == nil {
				_ = removeGateDir(root, dir)
			}
		}
		_ = lock.Close()
	}
}

// removeGateDir removes the gate directory dir, open as root, which it closes.
// The owner lock goes after everything else, so a removal cut short leaves a
// directory the next sweep still knows.
func removeGateDir(root *os.Root, dir string) error {
	openUp(root, ".")
	_ = root.Close()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == gateOwnerLock {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return os.RemoveAll(dir)
}
