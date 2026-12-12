package runner

// selfcopy.go is the private copy of abcd's binary a drive runs from
// (iss-2612111459330396). A drive started from a source checkout through
// scripts/abcd.sh runs the checkout's shared build, which any later call of
// the script in that checkout relinks; the drive pinned that file's bytes, so
// the relink stopped it at its next check. A drive therefore copies the file
// it started from into one folder of the account's abcd home as it starts,
// read-only, and names that copy as the running binary from then on
// (SelfBinary): the hooks a walled launch runs, its approver, a lane's
// preflight and the binaries the drive pins are all the copy's. Whatever then
// happens to the file the drive started from changes nothing the drive runs,
// and the pin still stops the run if the copy itself changes.
//
// The copy is named by its content, not by its drive: the profile's settings
// name the binary the hooks run, and every drive on a profile compares them
// with what it wrote, so two drives on one profile from one build must name
// the same file, or the second's start ends the first (dcn-2612120719577712).
// Each drive that runs a copy holds it with a file of its own beside it; a
// copy goes once nothing holds it, and a hold outlives its drive by a day,
// whether the drive ended normally or was killed, since a stage it started may
// still run hooks that name the copy.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// DriveCopyRel is the folder of the account's abcd home, relative to the
// person's home, that holds the copies of abcd its drives run from
// (RunFromCopy).
var DriveCopyRel = abcdhome.Rel("run", "drive-bin")

// selfCopyPrefix opens the name of each copy, which ends in the hex digest of
// the bytes it holds.
const selfCopyPrefix = "abcd-"

// selfCopyMode is a copy's mode: this account may read and run it, and
// nobody may write it.
const selfCopyMode = 0o500

// selfCopyDirMode is the folder's mode: this account alone may enter it.
const selfCopyDirMode = 0o700

// selfHoldInfix joins a copy's name to the process id of a drive holding it:
// abcd-<digest>.held-<pid>.
const selfHoldInfix = ".held-"

// selfCopyGoneSuffix marks a hold whose drive has ended or was first found
// gone; the mark's age is how long it has been known so.
const selfCopyGoneSuffix = ".gone"

// selfCopyLock is the lock every change to the folder is made under, so a
// start never reclaims a copy another start is about to hold.
const selfCopyLock = ".lock"

// selfCopyLockWait bounds the wait for that lock.
const selfCopyLockWait = 30 * time.Second

// selfCopyKeep is how long a hold outlives its drive: a stage's harness can
// outlast the drive that started it, whose hooks name the copy, and nothing
// cheap tells such a stage apart, so the hold stays a day after its drive
// ended or was first found gone, longer than any stage runs.
const selfCopyKeep = 24 * time.Hour

// atomicTmpPrefix opens the temporary name fsutil.WriteFileAtomicInRoot
// writes a copy under before its rename.
const atomicTmpPrefix = ".abcd-tmp-"

// selfCopyTmpKeep is how old a temporary file a start killed part way through
// its copy left must be before a later start removes it: a start copying now
// has written its own within moments.
const selfCopyTmpKeep = time.Hour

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
// (abcd-<digest>) the person never typed, and the file's own name otherwise.
func binaryName(path string) string {
	if p := selfCopy.Load(); p != nil && *p == path {
		if started := selfStarted(); started != "" {
			return filepath.Base(started)
		}
	}
	return filepath.Base(path)
}

// selfCopyLeaf is the name of the copy holding bytes whose digest is sum.
func selfCopyLeaf(sum [sha256.Size]byte) string {
	return selfCopyPrefix + hex.EncodeToString(sum[:])
}

// selfHoldLeaf is the name of the hold pid keeps on the copy named leaf.
func selfHoldLeaf(leaf string, pid int) string {
	return leaf + selfHoldInfix + strconv.Itoa(pid)
}

// RunFromCopy copies the file this process started from into the account's
// copy folder under home (DriveCopyRel), made or proven a real folder at every
// level and private to this account, as a read-only file named by its digest,
// holds it for this process, and names it as the running binary from then on
// (SelfBinary). A copy already there holding those bytes is held as it
// stands; otherwise the bytes written are the bytes read, by digest, or
// nothing changes. Copies nothing holds any longer are removed first. release
// marks this process's hold ended, which keeps the copy a day for any stage
// still running, and names the started file again; a process already running
// from a copy keeps it, and its release does nothing.
func RunFromCopy(home string) (path string, release func(), err error) {
	if p := selfCopy.Load(); p != nil {
		return *p, func() {}, nil
	}
	src := selfStarted()
	if src == "" {
		return "", nil, errors.New("abcd cannot name its own binary, so it could not copy it")
	}
	if home == "" {
		return "", nil, errors.New("abcd cannot name the home folder its copy of itself goes in")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", nil, fmt.Errorf("abcd's binary could not be read to copy it: %w", err)
	}
	sum := sha256.Sum256(data)
	leaf := selfCopyLeaf(sum)
	hold := selfHoldLeaf(leaf, os.Getpid())
	path = filepath.Join(home, filepath.FromSlash(DriveCopyRel), leaf)
	err = withSelfCopyFolder(home, true, func(root *os.Root) error {
		removeDeadCopies(root)
		_ = root.Remove(hold + selfCopyGoneSuffix)
		if err := fsutil.WriteFileAtomicInRoot(root, hold, nil, abcdhome.FileMode); err != nil {
			return err
		}
		if copyHolds(root, leaf, hex.EncodeToString(sum[:])) {
			return nil
		}
		if err := fsutil.WriteFileAtomicInRoot(root, leaf, data, selfCopyMode); err != nil {
			_ = root.Remove(hold)
			return err
		}
		if !copyHolds(root, leaf, hex.EncodeToString(sum[:])) {
			_ = root.Remove(leaf)
			_ = root.Remove(hold)
			return errors.New("the copy does not hold the bytes read")
		}
		return nil
	})
	if err != nil {
		return "", nil, fmt.Errorf("abcd's binary could not be copied to %s: %w", abcdhome.Display("run", "drive-bin", leaf), err)
	}
	held := &path
	selfCopy.Store(held)
	return path, func() {
		selfCopy.CompareAndSwap(held, nil)
		_ = withSelfCopyFolder(home, false, func(root *os.Root) error {
			if _, err := root.Lstat(hold); err != nil {
				return nil
			}
			return fsutil.WriteFileAtomicInRoot(root, hold+selfCopyGoneSuffix, nil, abcdhome.FileMode)
		})
	}, nil
}

// withSelfCopyFolder runs fn on the account's copy folder under home, held
// under its lock: made where create is set and it is absent, every level
// refused that is a link, a non-folder or open to another account, and the
// folder itself set to this account alone.
func withSelfCopyFolder(home string, create bool, fn func(*os.Root) error) error {
	var root *os.Root
	var err error
	if create {
		root, err = fsutil.EnsureHomeDeclarationScope(home, DriveCopyRel, abcdhome.DirMode)
	} else {
		root, err = fsutil.OpenHomeDeclarationScope(home, DriveCopyRel)
	}
	if err != nil {
		return err
	}
	defer root.Close()
	st, err := root.Stat(".")
	if err != nil {
		return err
	}
	if st.Mode().Perm() != selfCopyDirMode {
		if err := root.Chmod(".", selfCopyDirMode); err != nil {
			return err
		}
	}
	return fsutil.WithFileLockIn(root, selfCopyLock, selfCopyLockWait, func() error { return fn(root) })
}

// copyHolds reports whether leaf in root is a regular, read-only file of this
// account's holding the bytes whose hex digest is sum, judged on the
// descriptor it reads, which is the file the no-follow look found.
func copyHolds(root *os.Root, leaf, sum string) bool {
	fi, err := root.Lstat(leaf)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != selfCopyMode || fi.Size() > maxDriveCopyBytes {
		return false
	}
	f, err := root.OpenFile(leaf, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !os.SameFile(fi, st) {
		return false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxDriveCopyBytes+1))
	return err == nil && n <= maxDriveCopyBytes && hex.EncodeToString(h.Sum(nil)) == sum
}

// validDigest reports whether s is a hex sha256 digest, the only text a copy's
// name is made from.
func validDigest(s string) bool {
	if len(s) != 2*sha256.Size {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && strings.ToLower(s) == s
}

// removeDeadCopies reclaims, in the copy folder root, the copies nothing
// holds any longer. A hold whose drive ended or is first found gone is
// marked, and removed with its mark once the mark is selfCopyKeep old; a
// process that exists, whoever's, keeps an unmarked hold, and a mark whose
// hold is gone goes. A copy with no hold left goes. A temporary file a killed
// copy left goes once it is selfCopyTmpKeep old.
func removeDeadCopies(root *os.Root) {
	dir, err := root.Open(".")
	if err != nil {
		return
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return
	}
	now := time.Now()
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	held := map[string]bool{}
	var copies []string
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() {
			continue
		}
		switch {
		case strings.HasPrefix(name, atomicTmpPrefix):
			if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > selfCopyTmpKeep {
				_ = root.Remove(name)
			}
		case strings.HasSuffix(name, selfCopyGoneSuffix):
			if !names[strings.TrimSuffix(name, selfCopyGoneSuffix)] {
				_ = root.Remove(name)
			}
		case strings.Contains(name, selfHoldInfix):
			leaf, pidText, _ := strings.Cut(name, selfHoldInfix)
			pid, err := strconv.Atoi(pidText)
			if err != nil || pid <= 0 {
				continue
			}
			if !holdEnded(root, name, pid, names[name+selfCopyGoneSuffix], now) {
				held[leaf] = true
			}
		case strings.HasPrefix(name, selfCopyPrefix) && validDigest(strings.TrimPrefix(name, selfCopyPrefix)):
			copies = append(copies, name)
		}
	}
	for _, leaf := range copies {
		if !held[leaf] {
			_ = root.Remove(leaf)
		}
	}
}

// holdEnded reports whether the hold named name, of pid, no longer keeps its
// copy, removing it and its mark when so: a hold stands while its process
// lives unmarked, and for selfCopyKeep after its mark.
func holdEnded(root *os.Root, name string, pid int, marked bool, now time.Time) bool {
	mark := name + selfCopyGoneSuffix
	if !marked {
		if pid == os.Getpid() || !processGone(pid) {
			return false
		}
		_ = fsutil.WriteFileAtomicInRoot(root, mark, nil, abcdhome.FileMode)
		return false
	}
	fi, err := root.Lstat(mark)
	if err != nil || !fi.Mode().IsRegular() || now.Sub(fi.ModTime()) <= selfCopyKeep {
		return false
	}
	_ = root.Remove(name)
	_ = root.Remove(mark)
	return true
}

// processGone reports whether no process has pid, by the null signal, which
// delivers nothing.
func processGone(pid int) bool {
	return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
