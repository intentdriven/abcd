package checklist_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// The files of the list, spelt out: a released abcd knows oldRel and mirrorRel
// by these names and not liveRel, whatever this tree calls its constants.
const (
	oldRel    = ".abcd/.work.local/checklist.json"
	liveRel   = ".abcd/.work.local/checklist.live.json"
	mirrorRel = ".abcd/.work.local/checklist.last-good.json"
)

func entry(id, title string, state checklist.State) checklist.Item {
	return checklist.Item{ID: id, Title: title, State: state}
}

// listAt is a valid checklist written at minute of one hour, so a later minute
// is a newer list.
func listAt(minute string, items ...checklist.Item) checklist.Checklist {
	return checklist.Checklist{Schema: checklist.Schema, UpdatedAt: "2026-12-25T10:" + minute + ":00Z",
		UpdatedBy: "a-session", Items: items}
}

func idsOf(c checklist.Checklist) []string {
	ids := []string{}
	for _, it := range c.Items {
		ids = append(ids, it.ID)
	}
	slices.Sort(ids)
	return ids
}

func stateOf(c checklist.Checklist, id string) checklist.State {
	for _, it := range c.Items {
		if it.ID == id {
			return it.State
		}
	}
	return ""
}

// releasedWrite saves as released versions of the verbs do: an atomic rename
// puts the bytes at checklist.json and, provided that worked, the copy gets
// them next.
func releasedWrite(t *testing.T, root string, c checklist.Checklist) error {
	t.Helper()
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	data := marshal(t, c)
	releasedCleanup(t, root)
	if err := fsutil.WriteFileAtomicInRoot(r, oldRel, data, 0o600); err != nil {
		return err
	}
	return fsutil.WriteFileAtomicInRoot(r, mirrorRel, data, 0o600)
}

// releasedRead is the list a released abcd builds on: checklist.json when it
// is a file, else the last good copy.
func releasedRead(t *testing.T, root string) checklist.Checklist {
	t.Helper()
	for _, rel := range []string{oldRel, mirrorRel} {
		fi, err := os.Lstat(abs(root, rel))
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		c, err := checklist.Decode(readFile(t, abs(root, rel)))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return c
	}
	return listAt("00")
}

func blocked(root string) bool {
	fi, err := os.Lstat(abs(root, oldRel))
	return err == nil && fi.IsDir()
}

func addEntry(root, id string, beside ...*checklist.Beside) error {
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c := res.Checklist
		if res.Source == checklist.FromNothing {
			c = listAt("00")
		}
		c.Items = append(c.Items, entry(id, "Title of "+id, checklist.Working))
		return c, nil
	}, beside...)
	return err
}

func rewrite(root string) error {
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		return res.Checklist, nil
	})
	return err
}

// unmoved lays out a list as a released abcd left it: checklist.json and its
// last good copy.
func unmoved(t *testing.T, c checklist.Checklist) string {
	t.Helper()
	root := newRepo(t)
	plant(t, abs(root, oldRel), marshal(t, c))
	plant(t, abs(root, mirrorRel), marshal(t, c))
	return root
}

func wantIDs(t *testing.T, what string, c checklist.Checklist, ids ...string) {
	t.Helper()
	got := idsOf(c)
	for _, id := range ids {
		if !slices.Contains(got, id) {
			t.Errorf("%s: %q is missing from %v", what, id, got)
		}
	}
}

func TestAReleasedWriteCannotTouchTheListOrItsMirror(t *testing.T) {
	root := newRepo(t)
	for i, id := range []string{"first", "second"} {
		if err := addEntry(root, id); err != nil {
			t.Fatal(err)
		}
		live, mirror := readFile(t, abs(root, liveRel)), readFile(t, abs(root, mirrorRel))
		// A new list of one entry, the list it read with one more, and an
		// empty one: whatever it writes, the first of its two writes fails.
		more := releasedRead(t, root)
		more.Items = append(more.Items, entry("old-add", "Added by a released abcd", checklist.Working))
		for _, c := range []checklist.Checklist{listAt("59", entry("only", "Only", checklist.Done)), more, listAt("59")} {
			if err := releasedWrite(t, root, c); err == nil {
				t.Fatalf("round %d: a released write went through", i)
			}
		}
		if !bytes.Equal(readFile(t, abs(root, liveRel)), live) || !bytes.Equal(readFile(t, abs(root, mirrorRel)), mirror) {
			t.Fatalf("round %d: a released write changed the list or its mirror", i)
		}
		wantIDs(t, "what a released abcd reads", releasedRead(t, root), "first")
	}
	notes, err := os.ReadDir(abs(root, oldRel))
	if err != nil || len(notes) != 1 {
		t.Fatalf("the block holds %v, %v; want the one note", notes, err)
	}
	note := string(readFile(t, filepath.Join(abs(root, oldRel), notes[0].Name())))
	for _, want := range []string{"checklist.live.json", "update"} {
		if !strings.Contains(strings.ToLower(note), want) {
			t.Errorf("the note does not say %q: %s", want, note)
		}
	}
	for _, ban := range []string{"rm ", "rmdir", "delete", "remove", "mv "} {
		if strings.Contains(strings.ToLower(note), ban) {
			t.Errorf("the note carries %q: %s", ban, note)
		}
	}
}

func TestTheFirstWriteMovesTheListAndBlocksTheOldName(t *testing.T) {
	root := unmoved(t, sample())
	if res := checklist.Read(root); res.Source != checklist.FromFile || len(res.Checklist.Items) != len(sample().Items) {
		t.Fatalf("a list not yet moved reads as %+v", res)
	}
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	if !blocked(root) {
		t.Fatal("the old name is not blocked")
	}
	if !bytes.Equal(readFile(t, abs(root, liveRel)), readFile(t, abs(root, mirrorRel))) {
		t.Error("the mirror is not the list")
	}
	wantIDs(t, "after the move", checklist.Read(root).Checklist, append(idsOf(sample()), "added")...)
}

var errStop = errors.New("stopped here, as a kill, a full disk or a refused permission stops a write")

// TestAWriteStoppedAtAnyStepLosesAndRevivesNothing: the write that first moves
// a list, and finishes an entry, stopped before each of its steps; then a
// released abcd writes if it still can, and then a new one.
func TestAWriteStoppedAtAnyStepLosesAndRevivesNothing(t *testing.T) {
	withoutGit(t)
	start := listAt("10", entry("finish-me", "Finish me", checklist.Working), entry("done-before", "Done before", checklist.Done))
	finish := func(root string) error {
		_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
			c := res.Checklist
			c.UpdatedAt = "2026-12-25T10:20:00Z"
			for i := range c.Items {
				if c.Items[i].ID == "finish-me" {
					c.Items[i].State = checklist.Done
				}
			}
			return c, nil
		})
		return err
	}
	var steps []string
	restore := checklist.SwapStepForTest(func(name string) error { steps = append(steps, name); return nil })
	err := finish(unmoved(t, start))
	restore()
	if err != nil {
		t.Fatal(err)
	}
	block := slices.Index(steps, "block")
	change := slices.Index(steps, "write-list")
	if block < 0 || change < 0 || block > change {
		t.Fatalf("steps = %v: the old name must be blocked before the changed list is written", steps)
	}
	for stop := range steps {
		if steps[stop] == "read-between" {
			continue
		}
		t.Run(steps[stop]+"-"+string(rune('a'+stop)), func(t *testing.T) {
			root := unmoved(t, start)
			n := 0
			restore := checklist.SwapStepForTest(func(string) error {
				n++
				if n > stop {
					return errStop
				}
				return nil
			})
			err := finish(root)
			restore()
			// From the first copy dropped the list is written.
			written := slices.IndexFunc(steps, func(n string) bool { return strings.HasPrefix(n, "drop-") })
			if err == nil && steps[stop] != "note" && (written < 0 || stop < written) {
				t.Fatalf("the write was not stopped before %s", steps[stop])
			}
			after := checklist.Read(root)
			wantIDs(t, "after the stop", after.Checklist, "finish-me", "done-before")
			finished := stateOf(after.Checklist, "finish-me") == checklist.Done

			old := releasedRead(t, root)
			old.UpdatedAt = "2026-12-25T10:30:00Z"
			old.Items = append(old.Items, entry("from-old", "From a released abcd", checklist.Working))
			wrote := releasedWrite(t, root, old) == nil

			if err := rewrite(root); err != nil {
				t.Fatalf("the next write: %v", err)
			}
			end := checklist.Read(root).Checklist
			wantIDs(t, "after the next write", end, "finish-me", "done-before")
			if wrote {
				wantIDs(t, "after a released write", end, "from-old")
			}
			if stateOf(end, "done-before") != checklist.Done || (finished && stateOf(end, "finish-me") != checklist.Done) {
				t.Errorf("a finished entry came back: %+v", end.Items)
			}
			if !blocked(root) {
				t.Error("the next write left the old name open")
			}
		})
	}
}

// TestNoWriteReplacesAMirrorHoldingMore: what only the mirror holds must
// outlast a write, in two states. In the first the old name has a list of one
// new entry and the mirror the older ones, as a released abcd leaves them when
// it fails to read the list, begins a fresh one and is stopped between its two
// writes: the next write has to put the entries of both into the list and the
// mirror. In the second the old name is a folder by then, and the mirror is
// given an entry the list lacks: the read shows it, and after one more write
// the mirror still has it, beside the entry just added and the one that came
// from the old name.
func TestNoWriteReplacesAMirrorHoldingMore(t *testing.T) {
	root := unmoved(t, sample())
	plant(t, abs(root, oldRel), marshal(t, listAt("50", entry("new-only", "New only", checklist.Working))))
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{liveRel, mirrorRel} {
		c, err := checklist.Decode(readFile(t, abs(root, rel)))
		if err != nil {
			t.Fatal(err)
		}
		wantIDs(t, rel, c, "added", "new-only", "renew-signing", "wrap-the-store")
	}

	// With the old name blocked, a mirror that holds more than the list.
	more := releasedRead(t, root)
	more.Items = append(more.Items, entry("mirror-only", "Mirror only", checklist.Working))
	plant(t, abs(root, mirrorRel), marshal(t, more))
	wantIDs(t, "the read", checklist.Read(root).Checklist, "mirror-only")
	if err := addEntry(root, "again"); err != nil {
		t.Fatal(err)
	}
	wantIDs(t, "after the write", releasedRead(t, root), "mirror-only", "again", "new-only")
}

func TestAWriteLackingAnEntryTheMirrorHoldsIsRefused(t *testing.T) {
	root := newRepo(t)
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	mirror := readFile(t, abs(root, mirrorRel))
	_, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c := res.Checklist
		c.Items = nil
		return c, nil
	})
	if err == nil {
		t.Fatal("a write without the entry went through")
	}
	if !bytes.Equal(readFile(t, abs(root, mirrorRel)), mirror) {
		t.Error("the refused write changed the mirror")
	}
}

// removedBlock is a list this build wrote, then the block taken away by hand
// and a released write made over it.
func removedBlock(t *testing.T, mine, theirs checklist.Checklist) string {
	t.Helper()
	root := newRepo(t)
	if err := checklist.WriteForTest(root, mine); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	if err := releasedWrite(t, root, theirs); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestWhereTwoListsDifferTheLosingFileIsKeptAndNamed(t *testing.T) {
	for name, tc := range map[string]struct {
		mine, theirs string
		want         checklist.State
		loser        string
	}{
		"the released write is newer": {"10", "20", checklist.Done, liveRel},
		"the released write is older": {"20", "10", checklist.Working, oldRel},
		"one second holds both":       {"10", "10", checklist.Working, oldRel},
	} {
		t.Run(name, func(t *testing.T) {
			root := removedBlock(t, listAt(tc.mine, entry("x", "X", checklist.Working)),
				listAt(tc.theirs, entry("x", "X", checklist.Done), entry("y", "Y", checklist.Working)))
			// The mirror holds the released write, whatever it lost to.
			losing := readFile(t, abs(root, tc.loser))
			res := checklist.Read(root)
			if stateOf(res.Checklist, "x") != tc.want {
				t.Errorf("x is %s, want %s", stateOf(res.Checklist, "x"), tc.want)
			}
			wantIDs(t, "the read", res.Checklist, "x", "y")
			if blocked(root) {
				t.Fatal("a read wrote the block")
			}
			var beside checklist.Beside
			if err := addEntry(root, "z", &beside); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(beside.IDs, []string{"x"}) {
				t.Errorf("the write names %v, want x", beside.IDs)
			}
			found := false
			for _, rel := range beside.Files {
				if bytes.Equal(readFile(t, abs(root, rel)), losing) {
					found = true
				}
			}
			if !found {
				t.Errorf("no file kept beside holds the losing list: %v", beside.Files)
			}
			wantIDs(t, "after the write", checklist.Read(root).Checklist, "x", "y", "z")
		})
	}
}

func TestOneIDUnderTwoTitlesKeepsBothEntriesOnce(t *testing.T) {
	theirs := listAt("20", entry("fix", "Fix the gate", checklist.Working))
	root := removedBlock(t, listAt("10", entry("fix", "Fix the page", checklist.Done)), theirs)
	for range 2 {
		if err := rewrite(root); err != nil {
			t.Fatal(err)
		}
		c := checklist.Read(root).Checklist
		if got := idsOf(c); !slices.Equal(got, []string{"fix", "fix-2"}) {
			t.Fatalf("entries = %v, want the two", got)
		}
		if err := os.RemoveAll(abs(root, oldRel)); err != nil {
			t.Fatal(err)
		}
		if err := releasedWrite(t, root, theirs); err != nil {
			t.Fatal(err)
		}
	}
}

func TestADamagedListIsNotAnEmptyOne(t *testing.T) {
	root := newRepo(t)
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), []byte("{"))
	res := checklist.Read(root)
	if res.Source != checklist.FromLastGood || !strings.Contains(res.Reason, "checklist.live.json") {
		t.Errorf("over a damaged list the read is %s: %s", res.Source, res.Reason)
	}
	if err := os.Remove(abs(root, mirrorRel)); err != nil {
		t.Fatal(err)
	}
	res = checklist.Read(root)
	if res.Source != checklist.FromNothing || !strings.Contains(res.Reason, "checklist.live.json does not decode") ||
		strings.Contains(res.Reason, "has been written") {
		t.Errorf("a damaged list reads as %s: %s", res.Source, res.Reason)
	}
}

func TestEachFaultNamesItsFileAndItsRepair(t *testing.T) {
	bad := sample()
	bad.Items[0].Title = "paste " + token()
	for name, tc := range map[string]struct {
		break_ func(t *testing.T, root string)
		want   string
	}{
		"damaged": {func(t *testing.T, root string) { plant(t, abs(root, liveRel), []byte("{")) }, "update abcd"},
		"shared": {func(t *testing.T, root string) {
			if err := os.Chmod(abs(root, liveRel), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "chmod u+r,go-rwx"},
		"secret": {func(t *testing.T, root string) { plant(t, abs(root, liveRel), marshal(t, bad)) }, "remove the secret"},
		"scanner": {func(t *testing.T, root string) {
			if err := os.MkdirAll(abs(root, ".abcd/config"), 0o755); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, ".abcd/config/pii.json"), []byte("{"))
		}, "abcd lint"},
	} {
		t.Run(name, func(t *testing.T) {
			root := newRepo(t)
			if err := addEntry(root, "first"); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(abs(root, mirrorRel)); err != nil {
				t.Fatal(err)
			}
			tc.break_(t, root)
			res := checklist.Read(root)
			for _, want := range []string{"checklist.live.json", tc.want, "Leave the folder checklist.json/"} {
				if !strings.Contains(res.Reason, want) {
					t.Errorf("the reason does not say %q: %s", want, res.Reason)
				}
			}
		})
	}
}

func TestALinkAtTheOldNameGivesWayToTheBlock(t *testing.T) {
	root := newRepo(t)
	if err := os.Symlink("elsewhere", abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	if err := addEntry(root, "first"); err != nil {
		t.Fatal(err)
	}
	if !blocked(root) {
		t.Fatal("the old name is not blocked")
	}
}

// TestTheReaderDoesNotMissAListBeingMoved: the list moves between the
// reader's look at the old name and its look at the new one, while the mirror
// is behind.
func TestTheReaderDoesNotMissAListBeingMoved(t *testing.T) {
	root := unmoved(t, sample())
	ahead := sample()
	ahead.Items = append(ahead.Items, entry("ahead", "Ahead of the mirror", checklist.Working))
	plant(t, abs(root, oldRel), marshal(t, ahead))
	moved := false
	var restore func()
	restore = checklist.SwapStepForTest(func(name string) error {
		if name == "read-between" && !moved {
			moved = true
			if _, err := checklist.Protect(context.Background(), root); err != nil {
				t.Error(err)
			}
		}
		return nil
	})
	defer restore()
	res := checklist.Read(root)
	if !moved {
		t.Fatal("the list did not move during the read")
	}
	wantIDs(t, "the read", res.Checklist, "ahead")
}

func TestProtectBlocksAnUnprotectedList(t *testing.T) {
	root := unmoved(t, sample())
	if _, err := checklist.Protect(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if !blocked(root) {
		t.Fatal("the old name is not blocked")
	}
	if err := releasedWrite(t, root, listAt("59")); err == nil {
		t.Fatal("a released write went through")
	}
	for _, rel := range []string{liveRel, mirrorRel} {
		c, err := checklist.Decode(readFile(t, abs(root, rel)))
		if err != nil {
			t.Fatal(err)
		}
		wantIDs(t, rel, c, "renew-signing", "wrap-the-store")
	}
}

func TestProtectMovesNothingOnAPassingFault(t *testing.T) {
	for name, fault := range map[string]func(t *testing.T, root string) (context.Context, func()){
		"the scanner cannot run": func(t *testing.T, root string) (context.Context, func()) {
			if err := os.MkdirAll(abs(root, ".abcd/config"), 0o755); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, ".abcd/config/pii.json"), []byte("{"))
			return context.Background(), func() { _ = os.Remove(abs(root, ".abcd/config/pii.json")) }
		},
		"a spent deadline": func(t *testing.T, root string) (context.Context, func()) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx, func() {}
		},
		"a field from a newer version": func(t *testing.T, root string) (context.Context, func()) {
			plant(t, abs(root, oldRel), badChecklist(t))
			return context.Background(), func() { plant(t, abs(root, oldRel), marshal(t, sample())) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, sample())
			ctx, clear := fault(t, root)
			before := readFile(t, abs(root, oldRel))
			_, _ = checklist.Protect(ctx, root)
			if blocked(root) || !bytes.Equal(readFile(t, abs(root, oldRel)), before) {
				t.Fatal("the list was moved")
			}
			if _, err := os.Lstat(abs(root, liveRel)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("the list was copied: %v", err)
			}
			clear()
			if _, err := checklist.Protect(context.Background(), root); err != nil || !blocked(root) {
				t.Fatalf("with the fault gone Protect = %v, blocked %v", err, blocked(root))
			}
		})
	}
}

func TestProtectPutsARemovedBlockBackAndNamesWhatDiffered(t *testing.T) {
	root := removedBlock(t, listAt("10", entry("x", "X", checklist.Working)),
		listAt("20", entry("x", "X", checklist.Done)))
	beside, err := checklist.Protect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if !blocked(root) || !slices.Equal(beside.IDs, []string{"x"}) || len(beside.Files) == 0 {
		t.Fatalf("blocked %v, kept %+v", blocked(root), beside)
	}
	if err := os.RemoveAll(abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	if _, err := checklist.Protect(context.Background(), root); err != nil || !blocked(root) {
		t.Fatalf("a removed block: Protect = %v, blocked %v", err, blocked(root))
	}
}

func TestNothingIsMadeWhereThereIsNoChecklist(t *testing.T) {
	root := newRepo(t)
	checklist.Read(root)
	if _, err := checklist.Protect(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadDir(abs(root, checklist.TierRelPath)); err != nil || len(got) != 0 {
		t.Fatalf("the tier holds %v, %v", got, err)
	}
}

// TestASessionStartLeavesTheListToAWriterHoldingTheLock: the writer makes the
// folder on its way to writing, so the start waits its short wait, changes
// nothing and reports no fault.
func TestASessionStartLeavesTheListToAWriterHoldingTheLock(t *testing.T) {
	root := unmoved(t, sample())
	defer checklist.SwapProtectWaitForTest(10 * time.Millisecond)()
	r, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	err = fsutil.WithFileLockIn(r, checklist.LockRelPath, time.Second, func() error {
		before := tierFiles(t, root)
		start := time.Now()
		if _, err := checklist.Protect(context.Background(), root); err != nil {
			t.Errorf("Protect = %v, want no fault", err)
		}
		// Against the wait one writer gives another: a session start that took
		// that wait for its own would be far over the bound.
		if err := testtiming.CutShort.Check("the session start under a writer's lock", time.Since(start), checklist.WriterWaitForTest()); err != nil {
			t.Error(err)
		}
		if !maps.Equal(before, tierFiles(t, root)) {
			t.Error("Protect changed a file under a writer's lock")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
