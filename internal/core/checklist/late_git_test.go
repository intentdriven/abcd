package checklist_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// late_git_test.go — the time running out while git is asked about the files
// the record names (iss-2612241040232726).

// endingAtTheRecord ends the context at git's second listing, the one that
// asks about the files on record, and with hang does not answer it until the
// test is over. The answer waits, within a bound, for a call to finish.
func endingAtTheRecord(t *testing.T, cancel context.CancelFunc, hang bool) (waitFor func(<-chan struct{})) {
	t.Helper()
	var listings atomic.Int32
	release, answered := make(chan struct{}), make(chan struct{})
	restore := checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "ls-files" && listings.Add(1) == 2 {
			defer close(answered)
			cancel()
			if hang {
				<-release
			}
		}
		return "", nil
	})
	t.Cleanup(restore)
	t.Cleanup(func() {
		close(release)
		if listings.Load() >= 2 {
			<-answered
		}
	})
	return func(finished <-chan struct{}) {
		t.Helper()
		select {
		case <-finished:
		case <-time.After(10 * time.Second):
			t.Fatal("no answer while git was not answering")
		}
	}
}

// onRecord puts one file of kind under root, and on record.
func onRecord(t *testing.T, root, kind, name string) {
	t.Helper()
	rel := checklist.TierRelPath + "/" + name
	plant(t, abs(root, rel), marshal(t, listAt("05", entry("older", "Older", checklist.Working))))
	plant(t, abs(root, checklist.UntoldRelPath), recordOf(t, keptEntry{kind: kind, file: rel}))
}

func TestNoMoveFollowsADeadlineThatEndsAtTheRecord(t *testing.T) {
	for name, hang := range map[string]bool{"git answers late": false, "git does not answer": true} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, sample())
			onRecord(t, root, "taken", "checklist.taken-20260101T000000Z.json")
			before := tierFiles(t, root)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			waitFor := endingAtTheRecord(t, cancel, hang)
			finished := make(chan struct{})
			var err error
			go func() {
				defer close(finished)
				_, err = checklist.Protect(ctx, root)
			}()
			waitFor(finished)
			if !errors.Is(err, checklist.ErrLate) {
				t.Errorf("Protect = %v, want ErrLate", err)
			}
			if blocked(root) {
				t.Error("the list was moved after the time ran out")
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
			}
		})
	}
}

// Git has answered, and the time ends while the taken file is read.
func TestNoMoveFollowsADeadlineThatEndsAsATakenFileIsRead(t *testing.T) {
	const name = "checklist.taken-20260101T000000Z.json"
	root := unmoved(t, sample())
	onRecord(t, root, "taken", name)
	before := tierFiles(t, root)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The file's owner is asked twice in one read, of its name and then of
	// the opened handle. Ending at the second leaves no later use of this
	// stand-in in what Protect has stopped waiting for.
	asked := 0
	defer checklist.SwapOwnerForTest(func(fi os.FileInfo) (uint32, error) {
		if fi.Name() == name {
			if asked++; asked == 2 {
				cancel()
			}
		}
		return fsutil.InfoOwnerUID(fi)
	})()
	if _, err := checklist.Protect(ctx, root); !errors.Is(err, checklist.ErrLate) {
		t.Errorf("Protect = %v, want ErrLate", err)
	}
	if after := tierFiles(t, root); !maps.Equal(before, after) {
		t.Errorf("files changed\nbefore: %q\nafter:  %q", before, after)
	}
}
