package worktree

import (
	"context"
	"os"
	"time"

	"github.com/intentdriven/abcd/internal/gitutil"
)

// SwapFlushForTest replaces the archive's flush for one test, so the test can
// watch what is made durable and when; restore puts the real one back.
func SwapFlushForTest(fn func(*os.File) error) (restore func()) {
	prev := flush
	flush = fn
	return func() { flush = prev }
}

// SwapRemoveForTest replaces prune's removal of a worktree for one test.
func SwapRemoveForTest(fn func(repoRoot, path string) error) (restore func()) {
	prev := removeWorktree
	removeWorktree = fn
	return func() { removeWorktree = prev }
}

// StartForTest reads the start record add kept for the worktree name in l.
func StartForTest(l Lane, name string) (branch, start string, ok bool) {
	rec, ok := readStart(l, name)
	return rec.Branch, rec.Start, ok
}

// SwapOwnerForTest replaces the owner lookup for one test, so a test can stand
// in for a worktree another account owns, which it cannot make without root.
func SwapOwnerForTest(fn func(path string) (uint32, error)) (restore func()) {
	prev := ownerOf
	ownerOf = fn
	return func() { ownerOf = prev }
}

// SwapIgnoredForTest replaces the status read of ignored files for one test,
// so a test can stand in for a git that refuses it.
func SwapIgnoredForTest(fn func(dir string) ([]gitutil.StatusEntry, error)) (restore func()) {
	prev := ignoredStatus
	ignoredStatus = fn
	return func() { ignoredStatus = prev }
}

// SwapOpenCacheRootForTest replaces how the trim opens the cache for one test.
func SwapOpenCacheRootForTest(fn func(string) (*os.Root, error)) (restore func()) {
	prev := openCacheRoot
	openCacheRoot = fn
	return func() { openCacheRoot = prev }
}

// SwapRootOwnerForTest replaces how the trim reads the opened cache's owner for
// one test.
func SwapRootOwnerForTest(fn func(os.FileInfo) (uint32, error)) (restore func()) {
	prev := rootOwnerOf
	rootOwnerOf = fn
	return func() { rootOwnerOf = prev }
}

// SwapAfterWalkForTest has fn run between the trim's walk and its removals, so a
// test can stand in for a build using an entry while the walk ran.
func SwapAfterWalkForTest(fn func()) (restore func()) {
	prev := afterWalk
	afterWalk = fn
	return func() { afterWalk = prev }
}

// TrimForFloorToForTest is TrimForFloor with Go's trim working to limit rather
// than the person's configured one, so a small cache stands over it.
func TrimForFloorToForTest(limit uint64, home, dir string, now time.Time, before func(cache string)) FloorTrim {
	return trimForFloor(home, dir, now, before, []trimStep{goTrimStep(func(dryRun bool, now time.Time) CacheTrim {
		return TrimGoCacheToForTest(limit, dryRun, now)
	})})
}

// SwapSingleTimeForTest replaces, for one test, the time limit Merged gives
// itself. Zero means the limit has passed before anything is read.
func SwapSingleTimeForTest(d time.Duration) (restore func()) {
	prev := singleLimit
	singleLimit = d
	return func() { singleLimit = prev }
}

// SwapListingTimeForTest is SwapSingleTimeForTest for a listing's time.
func SwapListingTimeForTest(d time.Duration) (restore func()) {
	prev := listingLimit
	listingLimit = d
	return func() { listingLimit = prev }
}

// SwapListIndexForTest replaces the read of a worktree's index flags for one
// test, so a test can stand in for a git that fails or is cut short.
func SwapListIndexForTest(fn func(ctx context.Context, dir string, maxBytes int, pathspecs ...string) ([]gitutil.IndexEntry, error)) (restore func()) {
	prev := listIndex
	listIndex = fn
	return func() { listIndex = prev }
}
