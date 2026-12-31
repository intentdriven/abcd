package checklist_test

import (
	"errors"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// swapped_open_test.go — a handle whose file lost its name to a later write
// shows zero links, and abcd reads the name again rather than acting on that
// (iss-2612261503101696).

// swapAfterOpen renames a copy of the file at rel over it once it is open, up
// to times times.
func swapAfterOpen(t *testing.T, root, rel string, times int) (restore func()) {
	t.Helper()
	return checklist.SwapOpenForTest(func(r *os.Root, name string, flag int, perm os.FileMode) (*os.File, error) {
		f, err := r.OpenFile(name, flag, perm)
		if err != nil || name != rel || times == 0 {
			return f, err
		}
		times--
		data := readFile(t, abs(root, rel))
		plant(t, abs(root, rel+".next"), data)
		if err := os.Rename(abs(root, rel+".next"), abs(root, rel)); err != nil {
			t.Fatal(err)
		}
		return f, nil
	})
}

// fiveFiles is each file abcd reads through its judged open, with a working
// copy that holds it.
func fiveFiles() map[string]func(*testing.T) string {
	// A move of two lists that differ leaves the list, its copy, the drop
	// tips and the record of what is kept beside.
	moved := func(t *testing.T) string {
		old := droppedList(checklist.Dropped, tipA)
		old.Items = append(old.Items, entry("both", "Both", checklist.Working))
		root := unmoved(t, old)
		plant(t, abs(root, liveRel), marshal(t, listAt("05", entry("both", "Both", checklist.Done))))
		if err := rewrite(root); err != nil {
			t.Fatal(err)
		}
		if err := addEntry(root, "once-more"); err != nil {
			t.Fatal(err)
		}
		return root
	}
	return map[string]func(*testing.T) string{
		liveRel:                 moved,
		mirrorRel:               moved,
		headsRel:                moved,
		checklist.UntoldRelPath: moved,
		oldRel: func(t *testing.T) string {
			return unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
		},
	}
}

func TestAFileRenamedOverAfterItsOpenIsNoLastingFault(t *testing.T) {
	withoutGit(t)
	for rel, lay := range fiveFiles() {
		t.Run(rel+", once", func(t *testing.T) {
			root := lay(t)
			if _, err := os.Lstat(abs(root, rel)); err != nil {
				t.Fatalf("the fixture lacks the file: %v", err)
			}
			was := checklist.Read(root)
			restore := swapAfterOpen(t, root, rel, 1)
			got := checklist.Read(root)
			restore()
			if got.Source != was.Source || got.Reason != was.Reason {
				t.Errorf("the read says %q %q, want %q %q", got.Source, got.Reason, was.Source, was.Reason)
			}
			before := tierFiles(t, root)
			restore = swapAfterOpen(t, root, rel, 1)
			err := addEntry(root, "added")
			restore()
			if err != nil {
				t.Errorf("the write = %v", err)
			}
			for name := range tierFiles(t, root) {
				if _, held := before[name]; !held && strings.Contains(name, "checklist.unreadable-") {
					t.Errorf("the write set a sound file aside as %s", name)
				}
			}
		})
		// The record's own case is failed_look_test.go's.
		if rel == checklist.UntoldRelPath {
			continue
		}
		t.Run(rel+", every time", func(t *testing.T) {
			root := lay(t)
			restore := swapAfterOpen(t, root, rel, -1)
			defer restore()
			read := checklist.Read(root)
			for _, said := range []string{"remove its other name", "copy it to a new file", "move that one file aside"} {
				if strings.Contains(read.Reason, said) {
					t.Errorf("the read advises %q over a file that only changed: %s", said, read.Reason)
				}
			}
			before := tierFiles(t, root)
			err := addEntry(root, "added")
			// The drop tips' own refusal says they were written again.
			if err == nil || rel != headsRel && !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) {
				t.Errorf("the write = %v, want a refusal to be run again, with nothing written", err)
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
			}
		})
	}
}
