package fsutil

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

// ErrLockContention and ErrLockPathUnsafe are the file-lock sentinels: the
// exclusive lock could not be acquired within the caller's timeout, and the lock
// path is a symlink or not a regular file.
var (
	ErrLockContention = errors.New("fsutil: lock contention")
	ErrLockPathUnsafe = errors.New("fsutil: lock path unsafe")
)

// WithFileLock acquires an exclusive advisory (flock) lock on lockPath, holds it
// across fn, and releases it when fn returns. The lock file is opened O_NOFOLLOW
// (a symlinked lock path is refused) and verified on the same descriptor to be a
// regular file, both reported as ErrLockPathUnsafe; the exclusive flock is polled
// for up to timeout, after which ErrLockContention is returned. fn's own error is
// returned unwrapped.
//
// It is the single inter-process load-modify-write lock primitive for a lock
// file, as WithDirLock is for a lock on a directory and TryLockFile for a lock
// that marks a live owner: every flock in the tree goes through one of them
// rather than a divergent loop of its own (the one-canonical-primitive
// invariant, iss-129).
// The lock is advisory — every writer of the guarded state must take it — and its
// scope is one lock file; callers that must not deadlock keep their acquisitions
// unnested.
//
// A holder MAY unlink lockPath inside fn, which is how a caller retires a
// per-key lock file once the key has nothing left to guard. That is safe
// because acquisition is revalidated: after the flock is granted, the path must
// still name the inode that was locked. A waiter that opened the file before a
// holder unlinked it would otherwise be granted the flock on the orphaned inode
// while a newcomer holds the fresh file at the same path — two holders of one
// lock. On a mismatch the waiter releases, reopens the current file and waits
// again, all within the one timeout.
func WithFileLock(lockPath string, timeout time.Duration, fn func() error) error {
	deadline := time.Now().Add(timeout)
	for {
		fd, err := openLockFd(lockPath)
		if err != nil {
			return err
		}
		if err := acquireFlock(fd, deadline, timeout); err != nil {
			syscall.Close(fd)
			return err
		}
		current, err := lockStillNamesFd(lockPath, fd)
		if err != nil {
			syscall.Flock(fd, syscall.LOCK_UN)
			syscall.Close(fd)
			return err
		}
		if !current {
			syscall.Flock(fd, syscall.LOCK_UN)
			syscall.Close(fd)
			continue
		}
		defer syscall.Close(fd)
		defer syscall.Flock(fd, syscall.LOCK_UN)
		return fn()
	}
}

// lockStillNamesFd reports whether lockPath still names the inode fd holds. An
// absent path (a holder retired it) is false, not an error; a path that is now
// a symlink is refused as ErrLockPathUnsafe rather than followed.
func lockStillNamesFd(lockPath string, fd int) (bool, error) {
	var held, named syscall.Stat_t
	if err := syscall.Fstat(fd, &held); err != nil {
		return false, err
	}
	if err := syscall.Lstat(lockPath, &named); err != nil {
		if err == syscall.ENOENT {
			return false, nil
		}
		return false, err
	}
	if named.Mode&syscall.S_IFMT == syscall.S_IFLNK {
		return false, fmt.Errorf("%w: lock path is a symlink: %s", ErrLockPathUnsafe, lockPath)
	}
	return held.Dev == named.Dev && held.Ino == named.Ino, nil
}

// lockPerm is the mode a lock file is created at: the owner's alone. flock
// needs no write access — a READ-ONLY descriptor holds LOCK_EX — so a lock any
// other local user can open is one they can hold for as long as they like,
// stalling every writer behind it for its whole wait (iss-2609260958587561).
// Every writer that takes the lock opens it O_RDWR, which a 0644 file already
// admitted to the owner alone, so nothing that could take the lock before loses
// it.
const lockPerm = 0o600

// tightenLock narrows a lock file an earlier version created group- or
// other-readable to lockPerm, on the descriptor already open, so the file the
// guard judged is the file changed. It is best-effort: a lock this uid does not
// own cannot be changed, and refusing the lock over its mode would fail a
// writer that worked before.
func tightenLock(fd int, mode uint32) {
	if mode&0o077 != 0 {
		_ = syscall.Fchmod(fd, lockPerm)
	}
}

// openLockFd opens lockPath with O_CREAT|O_RDWR|O_NOFOLLOW and verifies, on the
// same descriptor, that it is a regular file — refusing a symlinked or
// non-regular lock path with ErrLockPathUnsafe. The file is created, or
// narrowed, to lockPerm. The descriptor is close-on-exec: flock holds until
// every descriptor on the open file closes, so one inherited by a child the
// holder starts would keep the lock held after the holder is gone
// (iss-2609300109005165).
func openLockFd(lockPath string) (int, error) {
	fd, err := syscall.Open(lockPath, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, lockPerm)
	if err != nil {
		if err == syscall.ELOOP {
			return -1, fmt.Errorf("%w: lock path is a symlink: %s", ErrLockPathUnsafe, lockPath)
		}
		return -1, err
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG {
		syscall.Close(fd)
		return -1, fmt.Errorf("%w: lock path is not a regular file: %s", ErrLockPathUnsafe, lockPath)
	}
	tightenLock(fd, uint32(st.Mode))
	return fd, nil
}

// acquireFlock polls for an exclusive flock until deadline, returning
// ErrLockContention on timeout. The error names timeout, the caller's whole
// budget: a revalidation retry spends one deadline across more than one
// acquisition, and the slice left for the last one is not what was asked for.
func acquireFlock(fd int, deadline time.Time, timeout time.Duration) error {
	backoff := lockPollStart
	for {
		err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN {
			return err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("%w: could not acquire lock within %s", ErrLockContention, timeout)
		}
		if backoff > remaining {
			backoff = remaining
		}
		time.Sleep(backoff)
		backoff = nextLockPoll(backoff)
	}
}

// LockPollCeiling is the longest a waiter on a WithFileLock lock sleeps
// between two attempts: the poll starts at lockPollStart and doubles up to it,
// never past it. A caller that frees a lock for a window so that such a waiter
// is sure to find it free — intent's pair acquisition, resting between attempts
// — keeps that window longer than this, so it is derived from it rather than
// restated (iss-2609262257227538).
const LockPollCeiling = 100 * time.Millisecond

// lockPollStart is the first interval of the poll.
const lockPollStart = 5 * time.Millisecond

// nextLockPoll is the interval after b: doubled, and held at LockPollCeiling.
func nextLockPoll(b time.Duration) time.Duration {
	return min(2*b, LockPollCeiling)
}

// WithDirLock acquires an exclusive advisory (flock) lock on the directory dir
// itself, holds it across fn, and releases it when fn returns. It is
// WithFileLock's contract for a store that locks its own directory rather than
// a lock file beside its records, so no lock artefact is left in a committed
// tree: the same poll and the same timeout, ErrLockContention past it naming
// the caller's budget, and fn's own error returned unwrapped.
//
// The directory is opened O_NOFOLLOW|O_DIRECTORY and never created. A symlink
// or anything that is not a directory at dir is ErrLockPathUnsafe; an absent
// dir is the open's own errno, unwrapped as WithFileLock returns its open's
// (errors.Is fs.ErrNotExist), so a caller can tell a store that is not there
// from one it may not lock, and wrap it in words of its own. The descriptor is
// close-on-exec, as openLockFd's is, so a child the holder starts cannot keep
// the lock past the holder.
//
// There is no inode revalidation, unlike WithFileLock: a directory lock is not
// retired by unlinking it, so a holder must not remove dir inside fn, or a
// waiter would be granted the lock on the removed inode.
func WithDirLock(dir string, timeout time.Duration, fn func() error) error {
	fd, err := openDirLockFd(dir)
	if err != nil {
		return err
	}
	defer syscall.Close(fd)
	if err := acquireFlock(fd, time.Now().Add(timeout), timeout); err != nil {
		return err
	}
	defer syscall.Flock(fd, syscall.LOCK_UN)
	return fn()
}

// TryLockFile takes the exclusive lock on the file f holds open without
// waiting, and fails where another descriptor holds it. It lasts until f is
// closed or the process ends, so it says to others that its owner lives.
func TryLockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// CreateLockedFile makes the file at path with its exclusive lock already held
// (TryLockFile), so path is never seen free while its owner lives: the file is
// created and locked at path+".part" and only then given its name, by a hard
// link, which takes no name that is in use. So path must not exist, and its
// folder must be the caller's alone and on a filesystem that makes hard links.
// A failure leaves nothing of the call's behind.
func CreateLockedFile(path string, perm os.FileMode) (*os.File, error) {
	part := path + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return nil, err
	}
	if err = TryLockFile(f); err == nil {
		err = os.Link(part, path)
	}
	// The name the file was made at goes either way.
	_ = os.Remove(part)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// openDirLockFd opens dir read-only as a directory, refusing to follow a
// symlink. flock needs no write access, so a read-only descriptor holds
// LOCK_EX. The two refusals are told apart by Lstat rather than by errno,
// because a symlink under O_NOFOLLOW|O_DIRECTORY is ELOOP on one kernel and
// ENOTDIR on another.
func openDirLockFd(dir string) (int, error) {
	fd, err := syscall.Open(dir, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err == nil {
		return fd, nil
	}
	if err == syscall.ELOOP || err == syscall.ENOTDIR {
		if fi, lerr := os.Lstat(dir); lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
			return -1, fmt.Errorf("%w: lock directory is a symlink: %s", ErrLockPathUnsafe, dir)
		}
		return -1, fmt.Errorf("%w: lock path is not a directory: %s", ErrLockPathUnsafe, dir)
	}
	return -1, err
}

// WithFileLockIn is WithFileLock with the lock file resolved INSIDE root: rel is
// a slash path relative to it, so an ancestor swapped for a symlink cannot carry
// the lock out of the containment scope between a caller's checks and the open.
// The leaf keeps WithFileLock's refusals: a symlink or a non-regular file at rel
// is ErrLockPathUnsafe, judged by Lstat and confirmed on the opened descriptor
// (os.SameFile), because os.Root follows a symlink that stays inside the root.
func WithFileLockIn(root *os.Root, rel string, timeout time.Duration, fn func() error) error {
	f, err := openLockIn(root, rel)
	if err != nil {
		return err
	}
	defer f.Close()
	fd := int(f.Fd())
	if err := acquireFlock(fd, time.Now().Add(timeout), timeout); err != nil {
		return err
	}
	defer syscall.Flock(fd, syscall.LOCK_UN)
	return fn()
}

// openLockIn opens (creating when absent) the lock file at rel inside root and
// proves the descriptor is the regular, non-symlinked file that was checked.
func openLockIn(root *os.Root, rel string) (*os.File, error) {
	pre, lerr := root.Lstat(rel)
	switch {
	case lerr == nil && pre.Mode()&os.ModeSymlink != 0:
		return nil, fmt.Errorf("%w: lock path is a symlink: %s", ErrLockPathUnsafe, rel)
	case lerr == nil && !pre.Mode().IsRegular():
		return nil, fmt.Errorf("%w: lock path is not a regular file: %s", ErrLockPathUnsafe, rel)
	case lerr != nil && !errors.Is(lerr, os.ErrNotExist):
		return nil, lerr
	}
	f, err := openOrCreateIn(root, rel, os.O_RDWR|syscall.O_NOFOLLOW, lockPerm)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !st.Mode().IsRegular() || (lerr == nil && !os.SameFile(pre, st)) {
		f.Close()
		return nil, fmt.Errorf("%w: lock path changed or is not a regular file: %s", ErrLockPathUnsafe, rel)
	}
	tightenLock(int(f.Fd()), uint32(st.Mode().Perm()))
	return f, nil
}

// openOrCreateIn opens rel inside root, creating it at perm when absent, using
// only the two opens that behave when several processes race to create the same
// file: a plain open, and an exclusive create exactly one racer wins. A single
// non-exclusive openat(O_CREAT) relative to a directory descriptor was observed
// on darwin to fail with ENOENT for some of several racers (openAppendIn's note),
// which here would fail a ledger verb on a lock file every racer was creating.
func openOrCreateIn(root *os.Root, rel string, flag int, perm os.FileMode) (*os.File, error) {
	f, err := root.OpenFile(rel, flag, 0)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return f, err
	}
	f, err = root.OpenFile(rel, flag|os.O_CREATE|os.O_EXCL, perm)
	if err == nil || !errors.Is(err, os.ErrExist) {
		return f, err
	}
	return root.OpenFile(rel, flag, 0)
}
