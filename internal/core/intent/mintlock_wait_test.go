package intent

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The production wait for the intent store's mint lock outlasts a holder a
// loaded runner keeps for a little over five seconds: four concurrent ingests
// contending for the lock lost a real write at the old 5 s bound
// (iss-2611050840142097). The holder takes the flock directly, as another
// process does, and the writer is observed blocked on it before it is released,
// so the test measures the wait, not the machine.
func TestCreateFromTextWaitsOutAHolderPastFiveSeconds(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, IntentsRelDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := syscall.Flock(int(held.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}

	contended := make(chan struct{})
	var once sync.Once
	onIntentMintLockBusy = func() { once.Do(func() { close(contended) }) }
	t.Cleanup(func() { onIntentMintLockBusy = nil })

	type result struct {
		it  Intent
		err error
	}
	done := make(chan result, 1)
	go func() {
		it, err := CreateFromText(root, "The draft survives a slow peer.", TextOptions{})
		done <- result{it, err}
	}()

	select {
	case <-contended:
	case r := <-done:
		t.Fatalf("CreateFromText returned before contending for the held lock: %+v, %v", r.it, r.err)
	case <-time.After(30 * time.Second):
		t.Fatal("CreateFromText never contended for the held lock")
	}
	time.Sleep(5500 * time.Millisecond)
	if err := syscall.Flock(int(held.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}

	r := <-done
	if r.err != nil {
		t.Fatalf("CreateFromText after a 5.5 s holder: %v; want the draft written", r.err)
	}
	if _, err := os.Stat(filepath.Join(root, r.it.Path)); err != nil {
		t.Errorf("the draft was not written: %v", err)
	}
}
