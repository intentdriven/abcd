package cli

// drain_drive_copy_test.go is the drive's private copy of the binary it runs
// (iss-2612111459330396).

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// shippedDriveRunFromCopy is driveRunFromCopy as the binary ships it, kept
// before TestMain stands a no-op in.
var shippedDriveRunFromCopy func(string) (func(), error)

// fileDigestOf is a file's content by hash.
func fileDigestOf(t *testing.T, path string) [sha256.Size]byte {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		t.Fatal(err)
	}
	var sum [sha256.Size]byte
	copy(sum[:], h.Sum(nil))
	return sum
}

// TestADriveRunsEveryStageFromAPrivateCopyOfItsBinary: a drive started from a
// source checkout's shared build stopped 4h20m in when a call of
// scripts/abcd.sh relinked that build. The drive now copies the binary it
// started from into its own state as it starts, read-only, and names that copy
// to every stage: the walled hooks and the binaries it pins are the copy's,
// not the started file's, so a relink of that file changes nothing the drive
// holds to. A copy changed under the drive still stops it, and the copy is
// removed as the drive ends.
func TestADriveRunsEveryStageFromAPrivateCopyOfItsBinary(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	was := driveRunFromCopy
	t.Cleanup(func() { driveRunFromCopy = was })
	driveRunFromCopy = shippedDriveRunFromCopy
	started, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var self string
	var p runner.Profile
	driveWalls.static = func(_ context.Context, prof runner.Profile) ([]string, error) {
		self, p = runner.SelfBinary(), prof
		_, err := runner.WriteWallSettings(prof, self)
		return nil, err
	}
	var held, startedHeld bool
	var pinErr, changedErr error
	var trimmer string
	driveTerminal = func(context.Context, string, loop.TerminalOptions) (loop.TerminalResult, error) {
		// A lane's opening starts the cache trim in the drive's own process.
		trimmer, _ = cacheTrimBinary()
		_, held = runner.PinnedBinary(p, self)
		_, startedHeld = runner.PinnedBinary(p, started)
		pinErr = runner.CheckPinnedBinaries(p)
		// The copy itself changed under the drive.
		if err := os.Chmod(self, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(self, []byte("not the binary the drive pinned"), 0o700); err != nil {
			t.Fatal(err)
		}
		changedErr = runner.CheckPinnedBinaries(p)
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("the drive exits %d:\n%s%s", code, out.String(), errb.String())
	}
	// The drive names its checkout as git does, with the temporary folder's links
	// followed, so both sides are read that way.
	dir := filepath.Join(w.repo, filepath.FromSlash(driveCopyRel))
	if d, err := filepath.EvalSymlinks(dir); err == nil {
		dir = d
	}
	ranIn := filepath.Dir(self)
	if d, err := filepath.EvalSymlinks(ranIn); err == nil {
		ranIn = d
	}
	if self == "" || self == started || ranIn != dir {
		t.Fatalf("the drive ran from %q; want a copy in %s, not the file it started from (%s)", self, dir, started)
	}
	if trimmer != self {
		t.Fatalf("a lane's cache trim starts %q, not the drive's copy %q", trimmer, self)
	}
	if !held || startedHeld {
		t.Fatalf("the drive pins the copy %v and the file it started from %v; want the copy alone", held, startedHeld)
	}
	if pinErr != nil {
		t.Fatalf("the copy as made does not hold to its pin: %v", pinErr)
	}
	var wall *runner.WallError
	if !errors.As(changedErr, &wall) {
		t.Fatalf("a copy changed under the drive was not refused: %v", changedErr)
	}
	if _, err := os.Stat(self); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the copy was left after the drive ended: %v", err)
	}
	if runner.SelfBinary() != started {
		t.Fatalf("after the drive SelfBinary names %s, want %s", runner.SelfBinary(), started)
	}
}

// TestADrivesCopyIsReadOnlyAndHoldsTheBytesItStartedFrom: the copy a drive
// runs from is the started file's bytes, read-only, in a folder this account
// alone may enter.
func TestADrivesCopyIsReadOnlyAndHoldsTheBytesItStartedFrom(t *testing.T) {
	w := newDriveWorld(t)
	release, err := shippedDriveRunFromCopy(w.repo)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	self := runner.SelfBinary()
	started, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(self)
	if err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("the copy %s: %v %v; want mode 0500", self, fi, err)
	}
	di, err := os.Stat(filepath.Dir(self))
	if err != nil || di.Mode().Perm() != 0o700 {
		t.Fatalf("the copy's folder: %v %v; want mode 0700", di, err)
	}
	if fileDigestOf(t, self) != fileDigestOf(t, started) {
		t.Fatal("the copy does not hold the bytes the drive started from")
	}
}
