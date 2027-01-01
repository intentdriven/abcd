package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// returns fails the test when f has not returned in ten seconds. pipe is the
// named pipe f must not wait for: its other end is then opened, so that f ends.
func returns(t *testing.T, pipe string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
		return
	case <-time.After(10 * time.Second):
	}
	t.Error("it waited for the other end of a pipe")
	if w, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
		_ = w.Close()
	}
	<-done
}

// A look waits for no pipe where ask/ should be.
func TestAGateLookWaitsForNoPipe(t *testing.T) {
	bin, _ := standInGate(t)
	gateTable(t, func() []machineload.Proc { return nil }, nil)
	s := served(t, bin)
	ask := filepath.Join(s.Dir(), "ask")
	if err := os.Remove(ask); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(ask, 0o700); err != nil {
		t.Fatal(err)
	}
	returns(t, ask, s.look)
}

// Nor does the removal wait for one a folder became after it was vetted.
func TestRemovingTheGateDirectoryWaitsForNoPipe(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	gateVetted = func(_ *os.Root, name string) {
		if name != "sub" {
			return
		}
		if err := os.Remove(sub); err != nil {
			t.Error(err)
		}
		if err := syscall.Mkfifo(sub, 0o700); err != nil {
			t.Error(err)
		}
	}
	returns(t, sub, func() {
		if err := removeUnder(root, "sub", 1, newGateBudget()); err != nil {
			t.Error(err)
		}
	})
}

// Past the names a look can leave behind, every request is answered as shut.
func TestAGateDirectoryFullOfFoldersIsAnsweredShut(t *testing.T) {
	bin, _ := standInGate(t)
	gateTable(t, func() []machineload.Proc { return nil }, nil)
	s := served(t, bin)
	folder := func(i int) {
		if err := os.MkdirAll(filepath.Join(s.Dir(), "ask", fmt.Sprintf("f%03d", i), "x"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for i := range maxGateLeft {
		folder(i)
	}
	id := putRequest(t, s, waitRequest)
	if a := look(t, s, id); !strings.Contains(a.Refused, "no waiter at this gate") {
		t.Errorf("at the bound: %q", a.Refused)
	}
	folder(maxGateLeft)
	s.look()
	id = putRequest(t, s, waitRequest)
	if a := look(t, s, id); !strings.Contains(a.Refused, "names that are not requests") {
		t.Errorf("past the bound: %q", a.Refused)
	}
	s.look()
	if _, err := os.Stat(GateRequestPath(s.Dir(), id)); !os.IsNotExist(err) {
		t.Errorf("the request stayed: %v", err)
	}
}

// Close lets the outer waiters go and returns while a look is held.
func TestAGateIsClosedWhileALookIsHeld(t *testing.T) {
	bin, out := standInGate(t)
	var hold atomic.Bool
	entered, release := make(chan struct{}), make(chan struct{})
	enter := sync.OnceFunc(func() { close(entered) })
	gateTable(t, func() []machineload.Proc {
		if hold.Load() {
			enter()
			<-release
		}
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	}, map[int][]string{7001: {"implement", "load", "--asking=wait", "--ask-id=00000000000000aa"}})
	stopWait := gateStopWait
	t.Cleanup(func() { gateStopWait = stopWait })
	gateStopWait = 100 * time.Millisecond
	s, err := newGateServerIn("", bin, "/lane", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Serve(gateRoot, time.Unix(1000, 0))
	const id = "00000000000000aa"
	if err := os.WriteFile(GateRequestPath(s.Dir(), id), []byte(waitRequest), 0o600); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := ReadGateAnswer(s.Dir(), id); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no answer")
		}
	}
	hold.Store(true)
	putRequest(t, s, waitRequest)
	select {
	case <-entered:
	case <-time.After(30 * time.Second):
		t.Fatal("the second request was not looked at")
	}
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	var got error
	select {
	case got = <-closed:
		if got == nil || !strings.Contains(got.Error(), "still being read") {
			t.Errorf("close: %v", got)
		}
		if _, err := os.Stat(filepath.Join(out, "released-"+id)); err != nil {
			t.Error("the outer waiter kept its place")
		}
		close(release)
	case <-time.After(30 * time.Second):
		t.Error("Close did not return while a look was held")
		close(release)
		<-closed
	}
	<-s.stopped
}

// A look between a request's write and its rename takes nothing from the asker,
// and a request never renamed is not kept for ever.
func TestALookLeavesARequestBeingWritten(t *testing.T) {
	bin, _ := standInGate(t)
	gateTable(t, func() []machineload.Proc { return nil }, nil)
	s := served(t, bin)
	written, grace := gatePartWritten, gatePartGrace
	t.Cleanup(func() { gatePartWritten, gatePartGrace = written, grace })
	gatePartWritten = s.look
	id, err := NewGateID()
	if err != nil {
		t.Fatal(err)
	}
	if err := PutGateRequest(s.Dir(), id, []byte(waitRequest)); err != nil {
		t.Fatalf("the request was not left to be renamed: %v", err)
	}
	if a := look(t, s, id); !strings.Contains(a.Refused, "no waiter at this gate") {
		t.Errorf("answer %q", a.Refused)
	}
	part := filepath.Join(s.Dir(), "ask", "00000000000000aa.part")
	if err := os.WriteFile(part, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	gatePartGrace = 0
	s.look()
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Errorf("an abandoned request stayed: %v", err)
	}
}

// The walk leaves the owner lock to its turn, whatever folder the lock is
// listed in by the time the folder is read.
func TestTheWalkLeavesTheOwnerLockToItsTurn(t *testing.T) {
	dir := gateLeft(t, t.TempDir(), "1")
	// A folder whose name is listed after the lock's.
	after := ""
	for _, name := range strings.Split("abcdefghijklmnopqrstuvwxyz", "") {
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		names, err := f.Readdirnames(-1)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if slices.Index(names, gateOwnerLock) < slices.Index(names, name) {
			after = name
			break
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if after == "" {
		t.Skip("this filesystem lists no name after the lock's")
	}
	lock, err := os.Lstat(filepath.Join(dir, gateOwnerLock))
	if err != nil {
		t.Fatal(err)
	}
	moved := dir + ".moved"
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	swapped := false
	gateVetted = func(_ *os.Root, name string) {
		if name != after || swapped {
			return
		}
		swapped = true
		// The folder is now a link to the one holding the lock, and the
		// directory has left its place, so the removal fails at its end.
		at := filepath.Join(dir, after)
		for _, step := range []func() error{
			func() error { return os.Remove(at) },
			func() error { return os.Symlink(".", at) },
			func() error { return os.Rename(dir, moved) },
		} {
			if err := step(); err != nil {
				t.Error(err)
			}
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := removeGateDir(root, dir); err == nil || !swapped {
		t.Fatalf("removal = %v, swapped %v", err, swapped)
	}
	left, err := os.Lstat(filepath.Join(moved, gateLeftLock))
	if err != nil || !os.SameFile(lock, left) {
		t.Errorf("the mark is not the owner lock: %v", err)
	}
}

// A removal that fails marks the directory as left though the lock is gone.
func TestADirectoryIsMarkedAsLeftWithoutItsLock(t *testing.T) {
	dir := gateLeft(t, t.TempDir(), "1")
	moved := dir + ".moved"
	vetted := gateVetted
	t.Cleanup(func() { gateVetted = vetted })
	gateVetted = func(*os.Root, string) {
		if err := os.Remove(filepath.Join(dir, gateOwnerLock)); err != nil {
			t.Error(err)
		}
		if err := os.Rename(dir, moved); err != nil {
			t.Error(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := removeGateDir(root, dir); err == nil {
		t.Fatal("removed a directory that had left its place")
	}
	if info, err := os.Lstat(filepath.Join(moved, gateLeftLock)); err != nil || !info.Mode().IsRegular() {
		t.Errorf("not marked as left: %v", err)
	}
}
