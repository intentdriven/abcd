package checklist_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// untold_test.go — a write that takes one version of an entry and not another
// names the entry and the file that keeps the other to someone, however the
// write ends (iss-2612241040232726).

// killed is the panic a test stops a write with: nothing after it runs, so
// nothing is put back, as when the process is stopped.
type killed struct{ at string }

// stoppedBefore runs write, stopping it dead before its step number stop.
func stoppedBefore(t *testing.T, stop int, write func() error) (stopped bool) {
	t.Helper()
	// Deferred first, so it is undone after the panic is recovered.
	defer holdCollections()()
	n := 0
	restore := checklist.SwapStepForTest(func(name string) error {
		if n == stop {
			panic(killed{name})
		}
		n++
		return nil
	})
	defer restore()
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(killed); !ok {
				panic(r)
			}
			stopped = true
		}
	}()
	if err := write(); err != nil {
		t.Fatal(err)
	}
	return false
}

// twoLists is a moved list and, at the old name, another that holds the one
// entry in another state, written at the given minutes.
func twoLists(mine, theirs string) func(t *testing.T) string {
	return func(t *testing.T) string {
		return removedBlock(t, listAt(mine, entry("x", "X", checklist.Working)),
			listAt(theirs, entry("x", "X", checklist.Done), entry("y", "Y", checklist.Working)))
	}
}

// keptHolding is the copy kept beside that holds data, or "".
func keptHolding(t *testing.T, root string, data []byte) string {
	t.Helper()
	got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.kept-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range got {
		if bytes.Equal(readFile(t, p), data) {
			return filepath.Base(p)
		}
	}
	return ""
}

func TestAStoppedWriteStillNamesTheVersionItReplaced(t *testing.T) {
	withoutGit(t)
	for name, tc := range map[string]struct {
		lay   func(t *testing.T) string
		loser string
	}{
		"the old name's list wins": {twoLists("10", "20"), liveRel},
		"the new name's list wins": {twoLists("20", "10"), oldRel},
	} {
		t.Run(name, func(t *testing.T) {
			steps := stepsOfAWrite(t, tc.lay(t))
			replaced := 0
			for stop := range steps {
				root := tc.lay(t)
				losing := readFile(t, abs(root, tc.loser))
				if !stoppedBefore(t, stop, func() error { return addEntry(root, "added") }) {
					t.Fatalf("the write was not stopped before %s", steps[stop])
				}
				if now, err := os.ReadFile(abs(root, tc.loser)); err == nil && bytes.Equal(now, losing) {
					continue // the losing version is still at its name
				}
				replaced++
				res := checklist.Read(root)
				kept := keptHolding(t, root, losing)
				if kept == "" {
					t.Fatalf("stopped before %s: no copy holds the replaced version", steps[stop])
				}
				if !res.Warn || !strings.Contains(res.Reason, "differed on x") || !strings.Contains(res.Reason, kept) {
					t.Errorf("stopped before %s: a later read does not name x and %s: %s", steps[stop], kept, res.Reason)
				}
				var beside checklist.Beside
				if err := addEntry(root, "later", &beside); err != nil {
					t.Fatalf("stopped before %s: the next write: %v", steps[stop], err)
				}
				if said := beside.Differed(); !strings.Contains(said, "differed on x") || !strings.Contains(said, kept) {
					t.Errorf("stopped before %s: the next write does not name x and %s: %q", steps[stop], kept, said)
				}
			}
			if replaced == 0 {
				t.Fatalf("no stop replaced the losing version: %v", steps)
			}
		})
	}
}

func TestAFailedCopyWriteNamesTheVersionItReplaced(t *testing.T) {
	root := twoLists("10", "20")(t)
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "write-list-mirror" {
			return errStop
		}
		return nil
	})
	err := addEntry(root, "added")
	restore()
	if err == nil {
		t.Fatal("the write went through")
	}
	for _, want := range []string{"differed on x", "checklist.kept-"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the failure does not say %q: %v", want, err)
		}
	}
}

// TestASessionStartsMoveStoppedStillNamesTheVersion: the move a session start
// makes is stopped with the merged list written and the old file still there,
// or gone.
func TestASessionStartsMoveStoppedStillNamesTheVersion(t *testing.T) {
	for _, at := range []string{"remove-old", "mkdir"} {
		root := twoLists("10", "20")(t)
		losing := readFile(t, abs(root, liveRel))
		func() {
			// Deferred first, so it is undone after the panic is recovered.
			defer holdCollections()()
			defer checklist.SwapStepForTest(func(name string) error {
				if name == at {
					panic(killed{name})
				}
				return nil
			})()
			defer func() {
				if _, ok := recover().(killed); !ok {
					t.Fatalf("not stopped before %s", at)
				}
			}()
			_, _ = checklist.Protect(context.Background(), root)
		}()
		kept := keptHolding(t, root, losing)
		res := checklist.Read(root)
		if kept == "" || !strings.Contains(res.Reason, "differed on x") || !strings.Contains(res.Reason, kept) {
			t.Errorf("stopped before %s: the read does not name x and %q: %s", at, kept, res.Reason)
		}
		beside, err := checklist.Protect(context.Background(), root)
		if err != nil {
			t.Fatal(err)
		}
		if !blocked(root) {
			t.Fatalf("stopped before %s: the old name is open", at)
		}
		// Where the start above had nothing left to move, the read carries it.
		if said := beside.Differed() + checklist.Read(root).Reason; !strings.Contains(said, "differed on x") {
			t.Errorf("stopped before %s: nothing names x after the next start: %q", at, said)
		}
	}
}

// TestOnceToldTheEntriesAreNotSaidAgain: the record stays until whoever said
// them says so, and then goes.
func TestOnceToldTheEntriesAreNotSaidAgain(t *testing.T) {
	root := twoLists("10", "20")(t)
	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if res := checklist.Read(root); !strings.Contains(res.Reason, "differed on x") {
			t.Fatalf("before it was told: %s", res.Reason)
		}
	}
	// Told of another copy only, the record stays.
	checklist.Told(root, checklist.Beside{IDs: beside.IDs, Files: []string{"another"}})
	if res := checklist.Read(root); !strings.Contains(res.Reason, "differed on x") {
		t.Fatalf("after being told of another copy: %s", res.Reason)
	}
	checklist.Told(root, beside)
	if res := checklist.Read(root); res.Warn || strings.Contains(res.Reason, "differed") {
		t.Errorf("after it was told: %+v", res)
	}
}
