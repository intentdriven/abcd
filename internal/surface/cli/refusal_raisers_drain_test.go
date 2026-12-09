package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// refusal_raisers_drain_test.go — the probe for drain's code
// (TestRaisedByIsWhatTheVerbsRaise): a drive's start against a checkout whose
// lock a drive paused in another window holds.

var _ = registerRaiserProbes("drain", drainRaiserProbes)

func drainRaiserProbes(t *testing.T) []raiserProbe {
	return []raiserProbe{heldProbe("drain/drive-paused", "drain", "--drive", "--yes").apart(pausedDriveHolds)}
}

// pausedDriveHolds readies a drive world whose checkout's lock is held, until the
// test ends, by a drive whose recorded process, this one, reads as stopped.
func pausedDriveHolds(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	t.Chdir(w.repo)
	p := thisProcess(t)
	storeDriveState(t, w.repo, workingAt(p, time.Now()))
	was := driveProcessStopped
	t.Cleanup(func() { driveProcessStopped = was })
	driveProcessStopped = func(pid int) bool { return pid == p.PID }
	lock := filepath.Join(w.repo, filepath.FromSlash(driveLockRel))
	if err := os.MkdirAll(filepath.Dir(lock), 0o700); err != nil {
		t.Fatal(err)
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- fsutil.WithFileLock(lock, time.Second, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	t.Cleanup(func() {
		close(release)
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
}
