package runner

// selfcopy.go is the private copy of abcd's binary a drive runs from
// (iss-2612111459330396). A drive started from a source checkout through
// scripts/abcd.sh runs the checkout's shared build, which any later call of
// the script in that checkout relinks; the drive pinned that file's bytes, so
// the relink stopped it at its next check. A drive therefore copies the file
// it started from into a folder of its own state as it starts, read-only, and
// names that copy as the running binary from then on (SelfBinary): the hooks
// a walled launch runs, its approver, a lane's preflight and the binaries the
// drive pins are all the copy's. Whatever then happens to the file the drive
// started from changes nothing the drive runs, and the pin still stops the
// run if the copy itself changes.

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
)

// selfCopyPrefix opens the name of each copy, which ends in the process id
// of the drive that runs it.
const selfCopyPrefix = "abcd-"

// selfCopyMode is a copy's mode: this account may read and run it, and
// nobody may write it.
const selfCopyMode = 0o500

// selfStarted names the file this process started from, read once (selfNamer).
var selfStarted = selfNamer(os.Executable)

// SelfStarted is the absolute path of the file this process started from, ""
// when the system cannot name it: the installed release, a dogfood build or a
// checkout's build, which a drive running from its copy watches for a newer
// abcd (iss-2612111527027414).
func SelfStarted() string { return selfStarted() }

// selfCopy is the copy this process runs from, nil while it runs from the file
// it started from.
var selfCopy atomic.Pointer[string]

// selfBinary is the absolute path of the abcd the process runs and starts, ""
// when the system cannot name it: the private copy a drive made (RunFromCopy),
// else the file the process started from. The approver is that binary, so
// starting it trusts nothing new.
func selfBinary() string {
	if p := selfCopy.Load(); p != nil {
		return *p
	}
	return selfStarted()
}

// RunFromCopy copies the file this process started from into dir, a folder of
// the drive's own state that the caller has made and keeps private to this
// account, as a read-only file named for this process, and names the copy as
// the running binary from then on (SelfBinary). The bytes written are the
// bytes read, by digest, or nothing changes. Copies there of drives no longer
// running are removed first. release removes the copy and names the started
// file again; a process already running from a copy keeps it, and its release
// does nothing.
func RunFromCopy(dir string) (path string, release func(), err error) {
	if p := selfCopy.Load(); p != nil {
		return *p, func() {}, nil
	}
	src := selfStarted()
	if src == "" {
		return "", nil, errors.New("abcd cannot name its own binary, so it could not copy it")
	}
	removeDeadCopies(dir)
	path = filepath.Join(dir, selfCopyPrefix+strconv.Itoa(os.Getpid()))
	if err := copyReadOnly(src, path); err != nil {
		return "", nil, fmt.Errorf("abcd's binary could not be copied to %s: %w", path, err)
	}
	held := &path
	selfCopy.Store(held)
	return path, func() {
		selfCopy.CompareAndSwap(held, nil)
		_ = os.Remove(path)
	}, nil
}

// copyReadOnly writes src's bytes to dst through a temporary name beside it,
// read-only, flushed, checked by digest and only then renamed into place.
func copyReadOnly(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+selfCopyPrefix+"copy-*")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	h := sha256.New()
	if _, err := io.Copy(tmp, io.TeeReader(in, h)); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Chmod(selfCopyMode); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	var read [sha256.Size]byte
	copy(read[:], h.Sum(nil))
	if fileSum(tmp.Name()) != read {
		return errors.New("the copy does not hold the bytes read")
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		return err
	}
	keep = true
	return nil
}

// removeDeadCopies removes the copies in dir whose drive is no longer running:
// a drive that crashed or was killed could not remove its own. A process that
// exists, whoever's, keeps its copy.
func removeDeadCopies(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(strings.TrimPrefix(e.Name(), selfCopyPrefix))
		if !strings.HasPrefix(e.Name(), selfCopyPrefix) || err != nil || pid <= 0 || pid == os.Getpid() || !e.Type().IsRegular() {
			continue
		}
		if processGone(pid) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// processGone reports whether no process has pid, by the null signal, which
// delivers nothing.
func processGone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
