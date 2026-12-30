package checklist_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// said_truly_test.go — a refusal tells of nothing that cannot happen, and tells
// nothing twice (iss-2612241040232726).

// ofAWrite opens the part of a remedy that concerns the next write.
const ofAWrite = "A write made before that renames it"

// TestNoRemedyTellsOfAWriteThatIsRefused: where no copy of the list opens,
// nothing gets written, so a remedy must not describe what writing would do.
// While one copy still opens, writing carries on and the remedy describes it.
func TestNoRemedyTellsOfAWriteThatIsRefused(t *testing.T) {
	held := listAt("10", entry("first", "First", checklist.Working))
	for cause, mode := range map[string]os.FileMode{"may not be read": 0, "others may read it": 0o044} {
		t.Run(cause, func(t *testing.T) {
			// Both copies of a list abcd has moved.
			root := newRepo(t)
			if err := checklist.WriteForTest(root, held); err != nil {
				t.Fatal(err)
			}
			shut := func(root string, rels ...string) {
				for _, rel := range rels {
					p := abs(root, rel)
					if err := os.Chmod(p, mode); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
					if _, err := os.ReadFile(p); err == nil && mode == 0 {
						t.Skip("this account reads a mode-000 file (root)")
					}
				}
			}
			shut(root, mirrorRel)
			if read := checklist.Read(root); !strings.Contains(read.Reason, "chmod u+r") {
				t.Fatalf("the read gives no remedy: %s", read.Reason)
			}
			shut(root, liveRel)
			read := checklist.Read(root)
			if read.Source != checklist.FromNothing || !read.Unread {
				t.Fatalf("source %q, unread %v: want a list that could not be read", read.Source, read.Unread)
			}
			if strings.Contains(read.Reason, ofAWrite) {
				t.Errorf("nothing can be written here, yet the reason speaks of a write: %s", read.Reason)
			}
			if !strings.Contains(read.Reason, "chmod u+r") {
				t.Errorf("the remedy is gone: %s", read.Reason)
			}

			// The same before a move, where a session start says it.
			old := unmoved(t, held)
			shut(old, mirrorRel, oldRel)
			_, err := checklist.Protect(context.Background(), old)
			var open *checklist.OpenError
			if !errors.As(err, &open) {
				t.Fatalf("Protect = %v, want the list left where it is", err)
			}
			if strings.Contains(open.Sentence(), ofAWrite) {
				t.Errorf("nothing can be written here, yet the session start speaks of a write: %s", open.Sentence())
			}
		})
	}
	t.Run("one copy still reads", func(t *testing.T) {
		root := newRepo(t)
		if err := checklist.WriteForTest(root, held); err != nil {
			t.Fatal(err)
		}
		p := abs(root, liveRel)
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
		if _, err := os.ReadFile(p); err == nil {
			t.Skip("this account reads a mode-000 file (root)")
		}
		if read := checklist.Read(root); !strings.Contains(read.Reason, ofAWrite) {
			t.Errorf("a write goes ahead over the last good copy, and the reason does not tell of it: %s", read.Reason)
		}
	})
}

// TestAHalfUndoneMoveSaysEachThingOnce: a move that fails and then cannot be
// undone tells what is kept beside the list, and tells it one time.
func TestAHalfUndoneMoveSaysEachThingOnce(t *testing.T) {
	withoutGit(t)
	const kept = "what the list did not take is kept as"
	said := 0
	for what, lay := range movingFixtures() {
		for stop := 1; ; stop++ {
			root := lay(t)
			backs := 0
			restore := checklist.SwapStepForTest(func(name string) error {
				switch name {
				case "mkdir":
					return errStop
				case "put-back":
					if backs++; backs == stop {
						return errStop
					}
				}
				return nil
			})
			err := addEntry(root, "added")
			restore()
			if backs < stop {
				break
			}
			if err == nil {
				t.Fatalf("%s, put-back %d: the write went through", what, stop)
			}
			switch n := strings.Count(err.Error(), kept); {
			case n > 1:
				t.Errorf("%s, put-back %d says %d times %q: %v", what, stop, n, kept, err)
			case n == 1:
				said++
			}
		}
	}
	if said == 0 {
		t.Fatal("no fixture reached a refusal that tells of a kept file, so the test proves nothing")
	}
}
