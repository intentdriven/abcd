package dogfood

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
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

// thisProcessTable is a process table holding this process alone, started an
// hour ago: fast, and the same at every read, so Pin and prune judge one start.
func thisProcessTable(t *testing.T) {
	t.Helper()
	at := time.Now()
	was := readProcs
	t.Cleanup(func() { readProcs = was })
	readProcs = func() (sessionname.Table, error) {
		return sessionname.Table{Procs: []machineload.Proc{{PID: os.Getpid(), Age: time.Since(at) + time.Hour}}, ReadAt: time.Now()}, nil
	}
}

// pinDuringPrune runs Pin on bin from inside prune, once prune has judged the
// pins and before it removes anything, and waits for it a while: long enough
// for a Pin that takes no lock to finish there. It returns Pin's answer.
func pinDuringPrune(t *testing.T, home, bin, store, keep string) (release func(), note string) {
	t.Helper()
	type answer struct {
		release func()
		note    string
	}
	done := make(chan answer, 1)
	was := pinsJudged
	t.Cleanup(func() { pinsJudged = was })
	pinsJudged = func() {
		pinsJudged = func() {}
		go func() {
			r, n := Pin(home, bin, os.Getpid())
			done <- answer{r, n}
		}()
		select {
		case a := <-done:
			done <- a
		case <-time.After(time.Second):
		}
	}
	prune(store, keep)
	a := <-done
	return a.release, a.note
}

// TestAPinWrittenWhilePruneRunsHoldsItsBuildOrSaysSo: prune read the pins once,
// outside any lock Pin took, so a drive that pinned its build just after that
// read had it removed and was told nothing, and stopped at its next stage on
// the wall. A pin written while prune runs either holds its build or answers
// with the note that it could not.
func TestAPinWrittenWhilePruneRunsHoldsItsBuildOrSaysSo(t *testing.T) {
	thisProcessTable(t)
	late := pinSHA('a')
	order := []string{late, pinSHA('5'), pinSHA('6'), pinSHA('7'), pinSHA('f')}
	home, _, store := pinStore(t, order)
	// A live pin within the cap, so prune has pins to judge.
	if _, note := Pin(home, filepath.Join(store, pinSHA('7'), BinaryName), os.Getpid()); note != "" {
		t.Fatal(note)
	}
	release, note := pinDuringPrune(t, home, filepath.Join(store, late, BinaryName), store, pinSHA('f'))
	defer release()
	_, err := os.Lstat(filepath.Join(store, late, BinaryName))
	switch {
	case err == nil && note != "":
		t.Fatalf("the build stands, but Pin says %q", note)
	case err != nil && !strings.Contains(note, "could not pin it"):
		t.Fatalf("the pinned build was pruned and Pin said %q", note)
	case err != nil:
		if _, perr := os.Lstat(filepath.Join(store, pinsDir, pinName(late, os.Getpid()))); !os.IsNotExist(perr) {
			t.Errorf("a pin of a build that is gone stays: %v", perr)
		}
	}
}

// TestAPinRewrittenWhilePruneRunsIsNotRemoved: prune removed a dead pin by its
// name after it judged it, so a pin a new process with the same id wrote to
// that name in between was removed, and its build left unpinned.
func TestAPinRewrittenWhilePruneRunsIsNotRemoved(t *testing.T) {
	thisProcessTable(t)
	b := pinSHA('a')
	home, _, store := pinStore(t, []string{b, pinSHA('f')})
	rec := pinRecord{Commit: b, PID: os.Getpid(), StartUnix: time.Now().Add(-24 * time.Hour).Unix(), Pinned: time.Now()}
	body, _ := json.Marshal(rec)
	if err := os.Mkdir(filepath.Join(store, pinsDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store, pinsDir, pinName(b, rec.PID)), body, 0o600); err != nil {
		t.Fatal(err)
	}
	release, note := pinDuringPrune(t, home, filepath.Join(store, b, BinaryName), store, pinSHA('f'))
	defer release()
	if note != "" {
		t.Fatalf("Pin = %q, want the build pinned", note)
	}
	got, err := readPin(filepath.Join(store, pinsDir, pinName(b, os.Getpid())))
	if err != nil {
		t.Fatalf("the pin Pin wrote while prune ran is gone: %v", err)
	}
	if got.StartUnix == rec.StartUnix {
		t.Fatalf("the dead pin stands in place of the one Pin wrote")
	}
}

// TestAPinThatFailsSaysWhy: a build that cannot be pinned still runs, and the
// drive says so on stderr, naming the build and the reason, and writes no pin.
func TestAPinThatFailsSaysWhy(t *testing.T) {
	b := pinSHA('a')
	for _, tc := range []struct {
		name, why string
		set       func(t *testing.T, home, root string)
	}{
		{"store not the account's alone", "is not this account's alone", func(t *testing.T, home, root string) {
			p := abcdhome.Path(home, "dogfood", root)
			if err := os.Chmod(p, 0o770); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(p, 0o700) })
		}},
		{"process table unreadable", "the process table could not be read", func(t *testing.T, _, _ string) {
			was := readProcs
			t.Cleanup(func() { readProcs = was })
			readProcs = func() (sessionname.Table, error) { return sessionname.Table{}, os.ErrPermission }
		}},
		{"process not in the table", "the process table does not hold it", func(t *testing.T, _, _ string) {
			was := readProcs
			t.Cleanup(func() { readProcs = was })
			readProcs = func() (sessionname.Table, error) { return sessionname.Table{ReadAt: time.Now()}, nil }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, root, store := pinStore(t, []string{b})
			tc.set(t, home, root)
			release, note := Pin(home, filepath.Join(store, b, BinaryName), os.Getpid())
			release()
			want := "abcd dogfood: this process runs the build of " + b[:12] + " but could not pin it ("
			if !strings.HasPrefix(note, want) || !strings.Contains(note, tc.why) ||
				!strings.HasSuffix(note, "), so a later build may remove it while it runs") {
				t.Fatalf("note = %q, want it to name the build and %q", note, tc.why)
			}
			if entries, _ := os.ReadDir(filepath.Join(store, pinsDir)); len(entries) != 0 {
				t.Fatalf("a failed Pin left %d pins", len(entries))
			}
		})
	}
}

// TestBuildOfNamesTheCommitAndTheBranchOfAStoreBuild: a header names the
// dogfood build that runs by its branch and commit, read from the store alone
// (iss-2612111525367881); a binary outside the store is no build of it.
func TestBuildOfNamesTheCommitAndTheBranchOfAStoreBuild(t *testing.T) {
	running := pinSHA('a')
	home, _, store := pinStore(t, []string{running, pinSHA('b')})
	if err := writeTip(store, tipRecord{Commit: running, URL: "https://forge.example.invalid/clone.git", Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	branch, commit, ok := BuildOf(home, filepath.Join(store, running, BinaryName))
	if !ok || commit != running || branch != "main" {
		t.Fatalf("BuildOf = %q, %q, %v; want main, %s, true", branch, commit, ok, running[:7])
	}
	branch, commit, ok = BuildOf(home, filepath.Join(store, pinSHA('b'), BinaryName))
	if !ok || commit != pinSHA('b') || branch != "" {
		t.Errorf("a build no tip record names: %q, %q, %v", branch, commit, ok)
	}
	if _, _, ok := BuildOf(home, filepath.Join(home, "elsewhere", BinaryName)); ok {
		t.Error("a binary outside the store is taken for a build of it")
	}
}
