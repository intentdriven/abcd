package landreview

// reviewdir.go is the folder a role review's project stands in while the
// review runs: in the temporary folder, outside every checkout, and locked by
// the run for as long as it lives, so a later run can remove what a killed one
// left behind and never the folder of a live one. The lock's file holds the
// words that say abcd made the folder, and no other folder is removed.

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

const (
	// reviewDirPrefix begins the name of every such folder, reviewLock names
	// the file in it whose lock says its run lives, and reviewMark is what
	// that file holds.
	reviewDirPrefix = "abcd-review-"
	reviewLock      = "lock"
	reviewMark      = "abcd made this folder for one review\n"
)

// makeReviewDir makes such a folder, after removing those left over, and
// returns its removal, which is never nil and gives the folders, this run's and
// left-over ones, that could not be removed.
func makeReviewDir() (string, func() []string, error) {
	var left []string
	done := func() []string { return left }
	nowhere := func(err error) (string, func() []string, error) {
		return "", done, refuse(2, "the project folder has nowhere to stand (%s); nothing was sent",
			termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	// Judged before anything in it is looked at: nothing is made or removed in
	// a temporary folder inside a checkout.
	tmp := fsutil.RealExistingPath(os.TempDir())
	if insideCheckout(tmp) {
		return "", done, refuse(2, "the temporary folder %s is inside a checkout, and the project folder stands outside "+
			"every one; point TMPDIR elsewhere; nothing was sent", shownPath(os.TempDir()))
	}
	left = runner.SweepLockedFolders(tmp, reviewDirPrefix, reviewLock, reviewMark)
	dir, err := os.MkdirTemp(tmp, reviewDirPrefix)
	if err != nil {
		return nowhere(err)
	}
	made, err := os.Lstat(dir)
	if err != nil {
		return nowhere(err)
	}
	lock, err := fsutil.CreateLockedFile(filepath.Join(dir, reviewLock), 0o600)
	if err == nil {
		if _, werr := lock.WriteString(reviewMark); werr != nil {
			err = errors.Join(werr, os.Remove(filepath.Join(dir, reviewLock)), lock.Close())
		}
	}
	if err != nil {
		_ = os.Remove(dir)
		return nowhere(err)
	}
	return dir, func() []string {
		// The removal happens under the lock.
		if err := runner.RemoveLockedFolder(dir, reviewLock, made); err != nil {
			if _, at := os.Lstat(dir); at == nil {
				left = append(left, dir)
			}
		}
		_ = lock.Close()
		return left
	}, nil
}
