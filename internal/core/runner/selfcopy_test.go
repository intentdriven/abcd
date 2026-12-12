package runner

import (
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// selfCopyWorld is a file a drive started from, stood in as the process's
// own, and a home whose copy folder is returned with its path.
func selfCopyWorld(t *testing.T) (started, home, dir string) {
	t.Helper()
	started = filepath.Join(t.TempDir(), "abcd")
	if err := os.WriteFile(started, []byte("the build the drive started from"), 0o755); err != nil {
		t.Fatal(err)
	}
	was := selfStarted
	t.Cleanup(func() { selfStarted = was })
	selfStarted = func() string { return started }
	home = t.TempDir()
	dir = filepath.Join(home, filepath.FromSlash(DriveCopyRel))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return started, home, dir
}

// plantHeldCopy writes a copy of body in dir, held by pid.
func plantHeldCopy(t *testing.T, dir, body string, pid int) (copyPath, hold string) {
	t.Helper()
	leaf := selfCopyLeaf(sha256.Sum256([]byte(body)))
	copyPath = filepath.Join(dir, leaf)
	if err := os.WriteFile(copyPath, []byte(body), selfCopyMode); err != nil {
		t.Fatal(err)
	}
	if pid > 0 {
		hold = filepath.Join(dir, selfHoldLeaf(leaf, pid))
		if err := os.WriteFile(hold, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return copyPath, hold
}

// exists fails the test unless path is there, or, with want false, gone.
func exists(t *testing.T, path string, want bool, what string) {
	t.Helper()
	_, err := os.Lstat(path)
	if (err == nil) != want {
		t.Fatalf("%s: present %v, want %v (%v)", what, err == nil, want, err)
	}
}

// TestADriveRunsFromAPrivateReadOnlyCopyOfTheBinaryItStartedFrom
// (iss-2612111459330396): the copy holds the started file's bytes, is
// read-only, is named by its digest in the home's copy folder, which is
// private to the account, is held by the drive, and is what SelfBinary names
// from then on, so a relink of the started file changes neither what
// SelfBinary names nor the copy's bytes. A copy held by a drive gone is kept a
// day, one held by a running process is kept, and one nothing holds goes; the
// release marks the drive's hold ended, which keeps the copy a day, and names
// the started file again.
func TestADriveRunsFromAPrivateReadOnlyCopyOfTheBinaryItStartedFrom(t *testing.T) {
	started, home, dir := selfCopyWorld(t)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	deadCopy, deadHold := plantHeldCopy(t, dir, "a build a killed drive ran", gone.Process.Pid)
	liveCopy, _ := plantHeldCopy(t, dir, "a build a running drive runs", os.Getppid())
	unheld, _ := plantHeldCopy(t, dir, "a build nothing holds", 0)

	path, release, err := RunFromCopy(home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, selfCopyLeaf(fileSum(started)))
	if path != want || SelfBinary() != path {
		t.Fatalf("the copy is %s and SelfBinary names %s; want %s, named by its digest, as the running binary", path, SelfBinary(), want)
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("the copy's mode is %v (%v), want read-only for this account alone", fi, err)
	}
	if di, err := os.Stat(dir); err != nil || di.Mode().Perm() != 0o700 {
		t.Fatalf("the copy folder is %v (%v), want this account's alone", di, err)
	}
	if fileSum(path) != fileSum(started) {
		t.Fatal("the copy does not hold the bytes of the file the drive started from")
	}
	ownHold := filepath.Join(dir, selfHoldLeaf(filepath.Base(path), os.Getpid()))
	exists(t, ownHold, true, "the drive's hold on its copy")
	// A drive gone may have left a stage running whose hooks name its copy:
	// its hold is marked and the copy kept, and both go once the mark is a
	// day old. A copy nothing holds goes at once.
	exists(t, deadCopy, true, "the copy of a drive just found gone")
	exists(t, deadHold+selfCopyGoneSuffix, true, "the mark on the hold of a drive found gone")
	exists(t, liveCopy, true, "the copy a running process holds")
	exists(t, unheld, false, "a copy nothing holds")
	if binaryName(path) != "abcd" {
		t.Fatalf("a refusal names the copy as %q, not the file the drive started from", binaryName(path))
	}

	dayOld := time.Now().Add(-25 * time.Hour)
	stale := filepath.Join(dir, atomicTmpPrefix+"left")
	fresh := filepath.Join(dir, atomicTmpPrefix+"writing")
	for _, f := range []string{stale, fresh} {
		if err := os.WriteFile(f, []byte("part of a copy"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{stale, deadHold + selfCopyGoneSuffix} {
		if err := os.Chtimes(f, dayOld, dayOld); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	removeDeadCopies(root)
	for _, f := range []string{deadCopy, deadHold, deadHold + selfCopyGoneSuffix, stale} {
		exists(t, f, false, filepath.Base(f)+" a day after its drive was found gone")
	}
	exists(t, fresh, true, "a copy being written now")
	exists(t, liveCopy, true, "the copy a running process holds")
	exists(t, path, true, "the drive's own copy")

	// The checkout's build is relinked: a new file renamed over the started one.
	relinked := started + ".new"
	if err := os.WriteFile(relinked, []byte("a newer build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(relinked, started); err != nil {
		t.Fatal(err)
	}
	if SelfBinary() != path {
		t.Fatalf("after a relink SelfBinary names %s, want the copy %s", SelfBinary(), path)
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "the build the drive started from" {
		t.Fatalf("the relink reached the copy: %q, %v", raw, err)
	}

	again, releaseAgain, err := RunFromCopy(home)
	if err != nil || again != path {
		t.Fatalf("a process already on its copy made another: %s, %v", again, err)
	}
	releaseAgain()
	if SelfBinary() != path {
		t.Fatal("the release of a second call let the copy go")
	}

	// A drive's end keeps its copy a day for a stage it started that still
	// runs, and marks its hold ended.
	release()
	exists(t, path, true, "the copy just after its drive ended")
	exists(t, ownHold+selfCopyGoneSuffix, true, "the mark on an ended drive's hold")
	if SelfBinary() != started {
		t.Fatalf("after the release SelfBinary names %s, want %s", SelfBinary(), started)
	}
	if err := os.Chtimes(ownHold+selfCopyGoneSuffix, dayOld, dayOld); err != nil {
		t.Fatal(err)
	}
	removeDeadCopies(root)
	for _, f := range []string{path, ownHold, ownHold + selfCopyGoneSuffix} {
		exists(t, f, false, filepath.Base(f)+" a day after its drive ended")
	}
}

// TestTwoDrivesFromOneBuildRunOneCopyAndAChangedCopyIsMadeAgain: a drive that
// starts from the build another drive already runs holds the same copy, so
// both name one file; a copy whose bytes changed is written again at the next
// start, never held as it stands.
func TestTwoDrivesFromOneBuildRunOneCopyAndAChangedCopyIsMadeAgain(t *testing.T) {
	started, home, dir := selfCopyWorld(t)
	// Another drive, still running, already runs this build's copy.
	other, otherHold := plantHeldCopy(t, dir, "the build the drive started from", os.Getppid())
	path, release, err := RunFromCopy(home)
	if err != nil {
		t.Fatal(err)
	}
	if path != other {
		t.Fatalf("a second drive from one build runs %s, not the copy the first runs, %s", path, other)
	}
	release()
	exists(t, otherHold, true, "the other drive's hold")

	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("not the build"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o500); err != nil {
		t.Fatal(err)
	}
	path, release, err = RunFromCopy(home)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if fileSum(path) != fileSum(started) {
		t.Fatal("a copy whose bytes changed was held as it stood")
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("the copy made again is %v (%v), want mode 0500", fi, err)
	}
	exists(t, filepath.Join(dir, selfHoldLeaf(filepath.Base(path), os.Getpid())+selfCopyGoneSuffix), false, "the mark on a hold taken again")
}

// TestACopyFolderThatIsALinkIsRefused: a link at the copy folder refuses the
// copy, and the drive keeps running from the file it started from.
func TestACopyFolderThatIsALinkIsRefused(t *testing.T) {
	started, home, dir := selfCopyWorld(t)
	elsewhere := t.TempDir()
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, dir); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RunFromCopy(home); err == nil {
		t.Fatal("a copy was made through a linked folder")
	}
	if SelfBinary() != started {
		t.Fatalf("after a refused copy SelfBinary names %s, want %s", SelfBinary(), started)
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Fatalf("the refused copy wrote through the link: %v", entries)
	}
}
