package dogfood

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// pinStore is a repository's dogfood store under a fresh home, holding builds
// of the commits in order, oldest first, each with a binary.
func pinStore(t *testing.T, order []string) (home, root, store string) {
	t.Helper()
	home = realDir(t)
	root = strings.Repeat("9", 40)
	store = abcdhome.Path(home, "dogfood", root)
	if err := os.MkdirAll(store, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(abcdhome.Path(home, "dogfood"), 0o700); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Hour)
	for i, b := range order {
		dir := filepath.Join(store, b)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, BinaryName), []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		at := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(dir, at, at); err != nil {
			t.Fatal(err)
		}
	}
	return home, root, store
}

func pinSHA(c byte) string { return strings.Repeat(string(c), 40) }

// TestPruneKeepsTheBuildALiveProcessRuns: a drive started from a dogfood build
// ran for hours, and when the reviewed branch moved the builder built the new
// tip and prune removed the drive's build with the others past keepBuilds, so
// the drive's wall check found abcd's binary gone and stopped the drive
// mid-lane (iss-2612091906228672). A build a live process has pinned is never
// pruned; once the pin is released it is capped as before.
func TestPruneKeepsTheBuildALiveProcessRuns(t *testing.T) {
	running := pinSHA('a')
	order := []string{running, pinSHA('5'), pinSHA('6'), pinSHA('7'), pinSHA('f')}
	home, _, store := pinStore(t, order)
	release, note := Pin(home, filepath.Join(store, running, BinaryName), os.Getpid())
	if note != "" {
		t.Fatalf("Pin = %q, want the build pinned", note)
	}
	prune(store, pinSHA('f'))
	if _, err := os.Lstat(filepath.Join(store, running, BinaryName)); err != nil {
		t.Fatalf("the build a live process runs is pruned: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(store, pinSHA('5'))); !os.IsNotExist(err) {
		t.Errorf("the oldest unpinned build past the cap stays: %v", err)
	}
	for _, b := range []string{pinSHA('6'), pinSHA('7'), pinSHA('f')} {
		if _, err := os.Lstat(filepath.Join(store, b)); err != nil {
			t.Errorf("build %s within the cap is pruned: %v", b[:7], err)
		}
	}
	release()
	release()
	prune(store, pinSHA('f'))
	if _, err := os.Lstat(filepath.Join(store, running)); !os.IsNotExist(err) {
		t.Fatalf("a released build past the cap stays: %v", err)
	}
}

// TestPruneDropsThePinOfAProcessThatEnded: a pin whose process is no longer
// running holds nothing, so a drive that was killed without releasing its pin
// leaves no build kept for good; the pin goes with the build.
func TestPruneDropsThePinOfAProcessThatEnded(t *testing.T) {
	ended := pinSHA('a')
	order := []string{ended, pinSHA('5'), pinSHA('6'), pinSHA('f')}
	_, _, store := pinStore(t, order)
	// This process's id with a start a day before it began: a process the
	// kernel gave the same id is not the one that pinned the build.
	rec := pinRecord{Commit: ended, PID: os.Getpid(), StartUnix: time.Now().Add(-24 * time.Hour).Unix(), Pinned: time.Now()}
	body, _ := json.Marshal(rec)
	if err := os.Mkdir(filepath.Join(store, pinsDir), 0o700); err != nil {
		t.Fatal(err)
	}
	pin := filepath.Join(store, pinsDir, pinName(ended, rec.PID))
	if err := os.WriteFile(pin, body, 0o600); err != nil {
		t.Fatal(err)
	}
	junk := filepath.Join(store, pinsDir, "not-a-pin.json")
	if err := os.WriteFile(junk, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	prune(store, pinSHA('f'))
	if _, err := os.Lstat(filepath.Join(store, ended)); !os.IsNotExist(err) {
		t.Fatalf("the build of a process that ended stays past the cap: %v", err)
	}
	for _, p := range []string{pin, junk} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("%s stays: %v", filepath.Base(p), err)
		}
	}
}

// TestAnUnreadableProcessTableKeepsEveryPin: prune that cannot tell whether a
// pin's process runs keeps its build, one round too long rather than removed
// under a running drive.
func TestAnUnreadableProcessTableKeepsEveryPin(t *testing.T) {
	running := pinSHA('a')
	order := []string{running, pinSHA('5'), pinSHA('6'), pinSHA('f')}
	home, _, store := pinStore(t, order)
	if _, note := Pin(home, filepath.Join(store, running, BinaryName), os.Getpid()); note != "" {
		t.Fatalf("Pin = %q", note)
	}
	was := readProcs
	t.Cleanup(func() { readProcs = was })
	readProcs = func() (tab sessionname.Table, err error) { return tab, os.ErrPermission }
	prune(store, pinSHA('f'))
	if _, err := os.Lstat(filepath.Join(store, running)); err != nil {
		t.Fatalf("a pinned build is pruned when the process table cannot be read: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(store, pinsDir)); len(entries) != 1 {
		t.Fatalf("pins after an unreadable table = %d, want the one kept", len(entries))
	}
}

// TestPinOutsideTheStorePinsNothing: the installed release, or any binary not
// in the store, pins nothing and makes no pins folder.
func TestPinOutsideTheStorePinsNothing(t *testing.T) {
	home, root, store := pinStore(t, []string{pinSHA('a')})
	was := readProcs
	t.Cleanup(func() { readProcs = was })
	readProcs = func() (tab sessionname.Table, err error) {
		t.Fatal("a binary outside the store read the process table")
		return tab, nil
	}
	for _, bin := range []string{
		filepath.Join(realDir(t), BinaryName),
		filepath.Join(store, pinSHA('a'), "other"),
		filepath.Join(store, "short", BinaryName),
		abcdhome.Path(home, "dogfood", root, BinaryName),
		"relative/abcd",
	} {
		release, note := Pin(home, bin, os.Getpid())
		release()
		if note != "" {
			t.Errorf("Pin(%s) = %q, want silence", bin, note)
		}
	}
	if _, err := os.Lstat(filepath.Join(store, pinsDir)); !os.IsNotExist(err) {
		t.Fatalf("a pins folder was made: %v", err)
	}
}

// TestARepinnedProcessDropsItsEarlierPin: a drive that re-executes itself on
// another build keeps its process id, and runs the first build no more.
func TestARepinnedProcessDropsItsEarlierPin(t *testing.T) {
	home, _, store := pinStore(t, []string{pinSHA('a'), pinSHA('b')})
	if _, note := Pin(home, filepath.Join(store, pinSHA('a'), BinaryName), os.Getpid()); note != "" {
		t.Fatal(note)
	}
	release, note := Pin(home, filepath.Join(store, pinSHA('b'), BinaryName), os.Getpid())
	if note != "" {
		t.Fatal(note)
	}
	defer release()
	entries, err := os.ReadDir(filepath.Join(store, pinsDir))
	if err != nil || len(entries) != 1 || entries[0].Name() != pinName(pinSHA('b'), os.Getpid()) {
		t.Fatalf("pins = %v (%v), want the second build's alone", entries, err)
	}
}
