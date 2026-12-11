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
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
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

// binaryName is how a refusal names the binary at path: the name of the file
// the process started from where path is its private copy, whose own name
// (abcd-<pid>) the person never typed, and the file's own name otherwise.
func binaryName(path string) string {
	if p := selfCopy.Load(); p != nil && *p == path {
		if started := selfStarted(); started != "" {
			return filepath.Base(started)
		}
	}
	return filepath.Base(path)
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

// copyReadOnly writes src's bytes to dst read-only, through the one atomic
// writer (fsutil.WriteFileAtomic: a temporary name beside it, flushed, then
// renamed into place), and holds what landed to the digest of what was read.
func copyReadOnly(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(dst, data, selfCopyMode); err != nil {
		return err
	}
	if fileSum(dst) != sha256.Sum256(data) {
		_ = os.Remove(dst)
		return errors.New("the copy does not hold the bytes read")
	}
	return nil
}

// selfCopyGoneSuffix marks a copy whose drive was first found gone; the mark's
// age is how long it has been known gone.
const selfCopyGoneSuffix = ".gone"

// selfCopyKeep is how long a copy outlives its drive: a driver killed outright
// can leave a stage's harness running, whose hooks name the copy, and nothing
// cheap tells such a stage apart, so the copy stays a day after its drive is
// first found gone, longer than any stage runs.
const selfCopyKeep = 24 * time.Hour

// atomicTmpPrefix opens the temporary name fsutil.WriteFileAtomic writes a
// copy under before its rename.
const atomicTmpPrefix = ".abcd-tmp-"

// selfCopyTmpKeep is how old a temporary file a start killed part way through
// its copy left must be before a later start removes it: a start copying now
// has written its own within moments.
const selfCopyTmpKeep = time.Hour

// removeDeadCopies reclaims the copies in dir whose drive is no longer running:
// a drive that crashed or was killed could not remove its own. A copy whose
// drive is first found gone is marked, and removed with its mark once the mark
// is selfCopyKeep old; a process that exists, whoever's, keeps its copy, and a
// mark whose copy is gone goes. A temporary file a killed copy left goes once
// it is selfCopyTmpKeep old.
func removeDeadCopies(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	now := time.Now()
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() {
			continue
		}
		if strings.HasPrefix(name, atomicTmpPrefix) {
			if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > selfCopyTmpKeep {
				_ = os.Remove(filepath.Join(dir, name))
			}
			continue
		}
		if copyName, marked := strings.CutSuffix(name, selfCopyGoneSuffix); marked {
			if !names[copyName] {
				_ = os.Remove(filepath.Join(dir, name))
			}
			continue
		}
		pid, err := strconv.Atoi(strings.TrimPrefix(name, selfCopyPrefix))
		if !strings.HasPrefix(name, selfCopyPrefix) || err != nil || pid <= 0 || pid == os.Getpid() || !processGone(pid) {
			continue
		}
		mark := filepath.Join(dir, name+selfCopyGoneSuffix)
		fi, err := os.Lstat(mark)
		switch {
		case err != nil:
			_ = fsutil.WriteFileAtomic(mark, nil, 0o600)
		case fi.Mode().IsRegular() && now.Sub(fi.ModTime()) > selfCopyKeep:
			_ = os.Remove(filepath.Join(dir, name))
			_ = os.Remove(mark)
		}
	}
}

// processGone reports whether no process has pid, by the null signal, which
// delivers nothing.
func processGone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
