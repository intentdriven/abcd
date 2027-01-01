package landreview

// reviewdir.go is the folder a role review's project stands in while the
// review runs: in the temporary folder, outside every checkout, and locked by
// the run for as long as it lives, so a later run can remove what a killed one
// left behind and never the folder of a live one.

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// reviewDirPrefix begins the name of every such folder, and reviewLock
	// names the file in it whose lock says its run lives.
	reviewDirPrefix = "abcd-review-"
	reviewLock      = "lock"
)

// makeReviewDir makes such a folder, after removing those left over, and
// returns its removal.
func makeReviewDir() (string, func(), error) {
	removeLeftReviewDirs(os.TempDir())
	nowhere := func(err error) (string, func(), error) {
		return "", func() {}, refuse(2, "the project folder has nowhere to stand (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	dir, err := os.MkdirTemp("", reviewDirPrefix)
	if err != nil {
		return nowhere(err)
	}
	if insideCheckout(fsutil.RealExistingPath(dir)) {
		_ = os.Remove(dir)
		return "", func() {}, refuse(2, "the temporary folder %s is inside a checkout, and the project folder stands outside "+
			"every one; point TMPDIR elsewhere; nothing was sent", shownPath(os.TempDir()))
	}
	lock, err := fsutil.CreateLockedFile(filepath.Join(dir, reviewLock), 0o600)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nowhere(err)
	}
	return dir, func() {
		_ = os.RemoveAll(dir)
		_ = lock.Close()
	}, nil
}

// removeLeftReviewDirs removes the folders of in whose run has ended: those
// whose lock can be taken. One with no lock is not judged, since a run may be
// making it. What cannot be removed now is met again by the next run.
func removeLeftReviewDirs(in string) {
	entries, err := os.ReadDir(in)
	if err != nil {
		return
	}
	for _, e := range entries {
		// A link is no directory here, so none is followed.
		if !e.IsDir() || !strings.HasPrefix(e.Name(), reviewDirPrefix) {
			continue
		}
		dir := filepath.Join(in, e.Name())
		lock, err := os.OpenFile(filepath.Join(dir, reviewLock), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0) // #nosec G304 -- a fixed name in a folder of abcd's prefix
		if err != nil {
			continue
		}
		if fsutil.TryLockFile(lock) == nil {
			_ = os.RemoveAll(dir)
		}
		_ = lock.Close()
	}
}
