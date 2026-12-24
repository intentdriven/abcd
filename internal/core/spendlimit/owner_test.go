package spendlimit

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// The first read of this process's identity starts a process, so no operation
// makes it under the ledger's lock. The test replaces thisProcess, so it must
// not run in parallel with a test that reads it.
func TestThisProcessIsFirstReadWhileTheLedgerIsUnlocked(t *testing.T) {
	l := ratesAt(fixture(t, "", wed), parsed(t), wed)
	me, other := isOwner(os.Getpid()), isOwner(os.Getpid()+1)
	l.table = procs(wed, me, other)
	// Another process's open reservation makes each step ask who this one is.
	if _, err := as(l, other).ReserveCall(keyed("gem", keyA, 0.1)); err != nil {
		t.Fatal(err)
	}
	was := thisProcess
	t.Cleanup(func() { thisProcess = was })
	for _, step := range []struct {
		name string
		do   func() error
	}{
		{"Rate", func() error { _, err := l.Rate("gemini-9-fixed"); return err }},
		{"Record", func() error { return l.Record("gem", 0.01) }},
	} {
		read, free := false, false
		// Read once, as the real one is, so only the first read is judged.
		thisProcess = sync.OnceValue(func() owner {
			read = true
			root, err := os.OpenRoot(spendDir(l))
			if err != nil {
				t.Error(err)
				return me
			}
			defer root.Close()
			free = fsutil.WithFileLockIn(root, lockName, time.Millisecond, func() error { return nil }) == nil
			return me
		})
		if err := step.do(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if !read || !free {
			t.Errorf("%s: this process was read: %v, with the ledger's lock free: %v; want both", step.name, read, free)
		}
	}
}
