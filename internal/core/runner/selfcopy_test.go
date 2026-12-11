package runner

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// TestADriveRunsFromAPrivateReadOnlyCopyOfTheBinaryItStartedFrom
// (iss-2612111459330396): the copy holds the started file's bytes, is
// read-only, lies in the folder given and is what SelfBinary names from then
// on, so a relink of the started file changes neither what SelfBinary names
// nor the copy's bytes. A copy left by a drive no longer running is removed, a
// running process's is kept, and the release removes the copy and names the
// started file again.
func TestADriveRunsFromAPrivateReadOnlyCopyOfTheBinaryItStartedFrom(t *testing.T) {
	started := filepath.Join(t.TempDir(), "abcd")
	if err := os.WriteFile(started, []byte("the build the drive started from"), 0o755); err != nil {
		t.Fatal(err)
	}
	was := selfStarted
	t.Cleanup(func() { selfStarted = was })
	selfStarted = func() string { return started }

	dir := t.TempDir()
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	dead := filepath.Join(dir, selfCopyPrefix+strconv.Itoa(gone.Process.Pid))
	live := filepath.Join(dir, selfCopyPrefix+strconv.Itoa(os.Getppid()))
	for _, f := range []string{dead, live} {
		if err := os.WriteFile(f, []byte("an earlier drive's copy"), 0o500); err != nil {
			t.Fatal(err)
		}
	}

	path, release, err := RunFromCopy(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir || SelfBinary() != path {
		t.Fatalf("the copy is %s and SelfBinary names %s; want a file in %s named as the running binary", path, SelfBinary(), dir)
	}
	fi, err := os.Stat(path)
	if err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("the copy's mode is %v (%v), want read-only for this account alone", fi, err)
	}
	if fileSum(path) != fileSum(started) {
		t.Fatal("the copy does not hold the bytes of the file the drive started from")
	}
	// A drive gone may have left a stage running whose hooks name its copy:
	// the copy is marked and kept, and goes once the mark is a day old.
	if _, err := os.Stat(dead); err != nil {
		t.Fatalf("the copy of a drive just found gone was removed at once: %v", err)
	}
	if _, err := os.Stat(dead + selfCopyGoneSuffix); err != nil {
		t.Fatalf("the copy of a drive found gone was not marked: %v", err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Fatalf("the copy of a running process was removed: %v", err)
	}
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
	if err := os.Chtimes(stale, dayOld, dayOld); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(dead+selfCopyGoneSuffix, dayOld, dayOld); err != nil {
		t.Fatal(err)
	}
	removeDeadCopies(dir)
	for _, f := range []string{dead, dead + selfCopyGoneSuffix, stale} {
		if _, err := os.Stat(f); err == nil {
			t.Fatalf("%s was left a day after its drive was found gone", filepath.Base(f))
		}
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("a copy being written now was removed: %v", err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Fatalf("the copy of a running process was removed: %v", err)
	}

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

	again, releaseAgain, err := RunFromCopy(dir)
	if err != nil || again != path {
		t.Fatalf("a process already on its copy made another: %s, %v", again, err)
	}
	releaseAgain()
	if SelfBinary() != path {
		t.Fatal("the release of a second call let the copy go")
	}

	release()
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the release left the copy")
	}
	if SelfBinary() != started {
		t.Fatalf("after the release SelfBinary names %s, want %s", SelfBinary(), started)
	}
}
