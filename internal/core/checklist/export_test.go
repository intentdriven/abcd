package checklist

import (
	"context"
	"os"
	"strings"
	"time"
)

// SetLockTimeout shortens UpdateKept's wait for the lock in a test and returns
// the restore.
func SetLockTimeout(d time.Duration) (restore func()) {
	was := lockTimeout
	lockTimeout = d
	return func() { lockTimeout = was }
}

// Update is UpdateKept for a test that does not look at the path set aside.
func Update(repoRoot string, change func(Result) (Checklist, error)) error {
	_, err := UpdateKept(repoRoot, change)
	return err
}

// SwapOwnerForTest substitutes the owner lookup Read applies to each file,
// since a test process can make only its own files, and returns the restore.
func SwapOwnerForTest(fn func(os.FileInfo) (uint32, error)) (restore func()) {
	was := ownerOf
	ownerOf = fn
	return func() { ownerOf = was }
}

// SwapOpenForTest substitutes the open of a tier file, so a test can make one
// fail, or write over the file first, and returns the restore.
func SwapOpenForTest(fn func(*os.Root, string, int, os.FileMode) (*os.File, error)) (restore func()) {
	was := openKept
	openKept = fn
	return func() { openKept = was }
}

// SwapLookForTest substitutes the look at a file kept beside, so a test can
// fail one, and returns the restore.
func SwapLookForTest(fn func(*os.Root, string) (os.FileInfo, error)) (restore func()) {
	was := lookKept
	lookKept = fn
	return func() { lookKept = was }
}

// SwapListForTest substitutes the listing of the tier, so a test can fail it,
// and returns the restore.
func SwapListForTest(fn func(*os.Root) ([]os.DirEntry, error)) (restore func()) {
	was := listKept
	listKept = fn
	return func() { listKept = was }
}

// UnderGitForTest is underGit.
func UnderGitForTest(dir string) bool { return underGit(dir) }

// SwapGitForTest substitutes the git runner the tracked check uses, so a git
// that fails inside a checkout can be provoked, and returns the restore.
func SwapGitForTest(fn func(string, ...string) (string, error)) (restore func()) {
	wasRun, wasList := gitRun, gitList
	gitRun = func(_ context.Context, root string, args ...string) (string, error) { return fn(root, args...) }
	gitList = func(_ context.Context, root string) ([]string, error) {
		out, err := fn(root, "ls-files", "-z")
		if err != nil {
			return nil, err
		}
		return strings.Split(out, "\x00"), nil
	}
	return func() { gitRun, gitList = wasRun, wasList }
}

// SetAfterDroppedHeadsForTest substitutes what a write runs between the drop
// tips and the list, so a test can kill a writer there, and returns the
// restore.
func SetAfterDroppedHeadsForTest(fn func()) (restore func()) {
	was := afterDroppedHeads
	afterDroppedHeads = fn
	return func() { afterDroppedHeads = was }
}

// SetBetweenReadsForTest substitutes what a read runs between the drop tips and
// the list, so a test can write there, and returns the restore.
func SetBetweenReadsForTest(fn func()) (restore func()) {
	was := betweenReads
	betweenReads = fn
	return func() { betweenReads = was }
}

// SetReadCapForTest lowers the read cap, so a file over it can be provoked,
// and returns the restore.
func SetReadCapForTest(n int64) (restore func()) {
	was := maxReadBytes
	maxReadBytes = n
	return func() { maxReadBytes = was }
}

// KeepUnreadableForTest sets the list aside under repoRoot as a write does, at
// a fixed now, so a test can make two copies in one second; it answers "" where
// there is nothing to set aside.
func KeepUnreadableForTest(repoRoot string, now time.Time) (string, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if ok, err := settable(root, FileRelPath); !ok || err != nil {
		return "", err
	}
	rel, err := newNamer(root, now).next(unreadablePrefix)
	if err != nil {
		return "", err
	}
	seen, err := root.Lstat(FileRelPath)
	if err != nil {
		return "", err
	}
	_, err = asideTo(root, source{rel: FileRelPath, seen: seen}, rel)
	return rel, err
}

// Decode is decode, for the schema tests.
var Decode = decode

// SwapSameNameForTest stands in a volume of either kind for the one under the
// test, by its answer for two spellings, and returns the restore.
func SwapSameNameForTest(same func(spelling, name string) bool) (restore func()) {
	was := sameName
	sameName = func(_, _, _, spelling, name string) bool { return same(spelling, name) }
	return func() { sameName = was }
}
