package checklist_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// heldIn is the files of the tier that hold what, one of entriesIn's strings.
func heldIn(t *testing.T, root, what string) []string {
	t.Helper()
	var in []string
	for name, data := range tierFiles(t, root) {
		if slices.Contains(entriesIn(data), what) {
			in = append(in, name)
		}
	}
	return in
}

func wantHeld(t *testing.T, root, what string) {
	t.Helper()
	if len(heldIn(t, root, what)) == 0 {
		t.Errorf("no file holds %q: %v", what, tierFiles(t, root))
	}
}

const heldCommit = "commit superseded feat/held " + tipA

// saveAt has another program save data at rel, by a rename, before the first
// step named at.
func saveAt(t *testing.T, root, at, rel string, data []byte) {
	t.Helper()
	saved := false
	t.Cleanup(func() {
		if !saved {
			t.Errorf("the write reached no step %q", at)
		}
	})
	t.Cleanup(checklist.SwapStepForTest(func(name string) error {
		if name == at && !saved {
			saved = true
			renameOver(t, root, rel, data)
		}
		return nil
	}))
}

// killedAt runs a write and stops it before the step at, as a kill would.
func killedAt(t *testing.T, root, at string) {
	t.Helper()
	defer holdCollections()()
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == at {
			panic(killed{name})
		}
		return nil
	})
	defer restore()
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(killed); !ok {
				panic(r)
			}
		}
	}()
	// An id of its own, so a second stopped write of one checkout is not
	// refused before its first step.
	_ = addEntry(root, fmt.Sprintf("stopped-%d", len(checklist.Read(root).Checklist.Items)))
	t.Fatalf("the write was not stopped before %s", at)
}

func saidByAnother(t *testing.T) []byte {
	t.Helper()
	return marshal(t, listAt("30", entry("foreign-mark", "Saved by another program", checklist.Working)))
}

func moved(t *testing.T, live, mirror checklist.Checklist) string {
	t.Helper()
	root := newRepo(t)
	plant(t, abs(root, liveRel), marshal(t, live))
	plant(t, abs(root, mirrorRel), marshal(t, mirror))
	if err := os.Mkdir(abs(root, oldRel), 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

// Under the old name or the new, what a newer copy says of an entry, its drop's
// commit and its title among it, is in a file after the write and the entry is
// named.
func TestACopyStampedLaterIsKeptUnderEitherName(t *testing.T) {
	later := func(c checklist.Checklist) checklist.Checklist {
		c.UpdatedAt = "2026-12-25T10:30:00Z"
		return c
	}
	first := listAt("10", open("first", "First"))
	for name, tc := range map[string]struct {
		list, copy checklist.Checklist
		// lost is what only the copy holds, and id the entry to be named.
		lost, id string
	}{
		"another state": {first, listAt("30", entry("first", "First", checklist.Done)),
			"entry First " + string(checklist.Done), "first"},
		"another commit": {droppedList(checklist.Dropped, tipA), later(droppedList(checklist.Dropped, tipB)),
			"commit superseded feat/held " + tipB, "superseded"},
		"a title a second id has": {listAt("10", open("one", "A"), open("one-2", "B")),
			listAt("30", entry("one", "B", checklist.Done)), "entry B " + string(checklist.Done), "one"},
	} {
		for way, run := range map[string]func(*testing.T) (string, checklist.Beside){
			"the old name, a session start": func(t *testing.T) (string, checklist.Beside) {
				root := unmoved(t, tc.list)
				plant(t, abs(root, mirrorRel), marshal(t, tc.copy))
				beside, err := checklist.Protect(context.Background(), root)
				if err != nil {
					t.Fatal(err)
				}
				return root, beside
			},
			"the old name, a write": func(t *testing.T) (string, checklist.Beside) {
				root := unmoved(t, tc.list)
				plant(t, abs(root, mirrorRel), marshal(t, tc.copy))
				var beside checklist.Beside
				if err := addEntry(root, "added", &beside); err != nil {
					t.Fatal(err)
				}
				return root, beside
			},
			"the new name, a write": func(t *testing.T) (string, checklist.Beside) {
				root := moved(t, tc.list, tc.copy)
				var beside checklist.Beside
				if err := addEntry(root, "added", &beside); err != nil {
					t.Fatal(err)
				}
				return root, beside
			},
		} {
			t.Run(name+"/"+way, func(t *testing.T) {
				root, beside := run(t)
				wantHeld(t, root, tc.lost)
				if !slices.Contains(beside.IDs, tc.id) {
					t.Errorf("%q is not named: %v", tc.id, beside.IDs)
				}
			})
		}
	}
}

// A release writes its copy with the list's stamp, and a write stopped between
// the two leaves the older one: neither costs a kept file.
func TestACopyNoLaterThanTheListCostsNoKeptFile(t *testing.T) {
	for name, mirror := range map[string]checklist.Checklist{
		"the same":            listAt("10", open("first", "First")),
		"left by a stop":      listAt("00", entry("first", "First", checklist.Done)),
		"no later, different": listAt("10", entry("first", "First", checklist.Done)),
	} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, listAt("10", open("first", "First")))
			plant(t, abs(root, mirrorRel), marshal(t, mirror))
			beside, err := checklist.Protect(context.Background(), root)
			if err != nil {
				t.Fatal(err)
			}
			for file := range tierFiles(t, root) {
				if keptBeside(file) {
					t.Errorf("%s is kept: %+v", file, beside)
				}
			}
		})
	}
}

// What an earlier move left is not removed once a list or the tips' file that
// had some of it has another program's content.
func TestATakenFileStaysOnceAFileCountedForItIsSavedOver(t *testing.T) {
	none := []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{}}` + "\n")
	t.Run("the drop tips, by the next write", func(t *testing.T) {
		root := unmoved(t, droppedList(checklist.Dropped, tipA))
		killedAt(t, root, checklist.DropTakenStepForTest)
		saveAt(t, root, checklist.DropTakenStepForTest, headsRel, none)
		_ = addEntry(root, "added")
		wantHeld(t, root, heldCommit)
	})
	t.Run("a list, by the next write", func(t *testing.T) {
		root := unmoved(t, listAt("10", open("first", "First")))
		killedAt(t, root, checklist.DropTakenStepForTest)
		// The write fails at its copy, which stays older than the list and
		// lacks the entry, so the list it did write is the one holder.
		plant(t, abs(root, mirrorRel), marshal(t, listAt("00")))
		foreign, saved := saidByAnother(t), false
		t.Cleanup(checklist.SwapStepForTest(func(name string) error {
			switch {
			case name == "write-list-mirror":
				return errors.New("no room")
			case name == checklist.DropTakenStepForTest && !saved:
				saved = true
				renameOver(t, root, liveRel, foreign)
			}
			return nil
		}))
		if err := addEntry(root, "added"); err == nil || !saved {
			t.Fatalf("the write did not fail at its copy and go on: %v", err)
		}
		wantHeld(t, root, "entry First "+string(checklist.Working))
	})
	// A tips' file that was not there when the write planned its own is not one
	// it leaves, whatever it holds by the time the taken file is judged.
	t.Run("drop tips the write does not write", func(t *testing.T) {
		var tips []byte
		lay := func(t *testing.T) string {
			root := unmoved(t, droppedList(checklist.Dropped, tipA))
			killedAt(t, root, checklist.DropTakenStepForTest)
			tips = readFile(t, abs(root, headsRel))
			if err := os.Remove(abs(root, headsRel)); err != nil {
				t.Fatal(err)
			}
			return root
		}
		taken := func(rel string) bool { return strings.Contains(rel, "checklist.taken-") }
		judging := opensBeforeAStep(t, lay, taken)
		root := lay(t)
		atOpen(t, taken, judging, func() { plant(t, abs(root, headsRel), tips) })
		if err := addEntry(root, "added"); err != nil {
			t.Fatal(err)
		}
		if in := heldIn(t, root, heldCommit); !slices.ContainsFunc(in, taken) {
			t.Errorf("the taken file did not stay: %v holds the commit", in)
		}
	})
	// The old name is gone again by the time the move would take it, so the
	// move writes no list of its own.
	t.Run("a list, by a move that writes none", func(t *testing.T) {
		held := listAt("10", open("first", "First"))
		// With no copy beside it, the stopped move leaves none of its own.
		root := newRepo(t)
		plant(t, abs(root, oldRel), marshal(t, held))
		killedAt(t, root, "mkdir")
		plant(t, abs(root, oldRel), marshal(t, held))
		plant(t, abs(root, mirrorRel), marshal(t, listAt("00")))
		foreign, done := saidByAnother(t), false
		t.Cleanup(checklist.SwapStepForTest(func(name string) error {
			if name == "block" && !done {
				done = true
				if err := os.Remove(abs(root, oldRel)); err != nil {
					t.Error(err)
				}
				renameOver(t, root, liveRel, foreign)
			}
			return nil
		}))
		if _, err := checklist.Protect(context.Background(), root); err != nil {
			t.Fatal(err)
		}
		wantHeld(t, root, "entry First "+string(checklist.Working))
	})
}

// namesIn is the tier's file names, in order.
func namesIn(t *testing.T, root string) []string {
	t.Helper()
	return slices.Sorted(maps.Keys(tierFiles(t, root)))
}

// What an earlier move took goes only once a change is written: a write that
// fails or is stopped leaves it for the next to judge, says nothing false of it
// and adds nothing each time.
func TestATakenFileWaitsOutWritesThatFail(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	killedAt(t, root, checklist.DropTakenStepForTest)
	full := errors.New("no room")
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "write-list" {
			return full
		}
		return nil
	})
	var after []string
	var record string
	for i := range 4 {
		var beside checklist.Beside
		if err := addEntry(root, "added", &beside); !errors.Is(err, full) {
			t.Fatalf("write %d: %v", i, err)
		}
		files := tierFiles(t, root)
		if i == 0 {
			after, record = namesIn(t, root), files[shortName(untoldRel)]
		}
		if !slices.Equal(namesIn(t, root), after) || files[shortName(untoldRel)] != record || len(beside.Held) > 0 {
			t.Fatalf("write %d left more than the first: %v, held %v, record %s",
				i, namesIn(t, root), beside.Held, files[shortName(untoldRel)])
		}
	}
	restore()
	takenThere := func() bool {
		return slices.ContainsFunc(namesIn(t, root), func(n string) bool { return strings.HasPrefix(n, "checklist.taken-") })
	}
	if !takenThere() {
		t.Fatalf("the taken file went before a change was written: %v", after)
	}
	if reason := checklist.Read(root).Reason; strings.Contains(reason, "does not hold") || strings.Contains(reason, "checklist.taken-") {
		t.Errorf("the read says of a file the list holds all of: %s", reason)
	}
	// A write stopped after its lists leaves the file, and the one that follows
	// removes it.
	killedAt(t, root, checklist.DropTakenStepForTest)
	if !takenThere() {
		t.Fatalf("the stopped write removed it: %v", namesIn(t, root))
	}
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	if takenThere() {
		t.Errorf("a written change leaves it: %v", namesIn(t, root))
	}
}

// A list a move wrote carries the time of the lists it was made from, not the
// newer copy's. What follows, with the folder in place or an earlier release
// writing beside it, finds nothing left to keep or to name a second time.
func TestALaterCopyIsKeptAndNamedOnce(t *testing.T) {
	kept := func(t *testing.T, root string) []string {
		return slices.DeleteFunc(namesIn(t, root), func(n string) bool { return !keptBeside(n) })
	}
	copied := listAt("30", entry("first", "First", checklist.Done), open("only-copy", "Only in the copy"))
	for name, tc := range map[string]struct {
		stop string
		// files is how many hold the copy's version: the one kept beside, and
		// after a stop the move's own copy of what it was to replace.
		files int
	}{"a move that finished": {"", 1}, "a move stopped before the copy": {"write-mirror", 2}} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, listAt("10", open("first", "First")))
			plant(t, abs(root, mirrorRel), marshal(t, copied))
			if tc.stop != "" {
				killedAt(t, root, tc.stop)
			}
			beside, err := checklist.Protect(context.Background(), root)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(beside.IDs, "first") {
				t.Errorf("the session start does not name the entry: %v", beside.IDs)
			}
			checklist.Told(root, beside)
			if got := len(heldIn(t, root, "entry First "+string(checklist.Done))); got != tc.files {
				t.Errorf("the copy's version is in %d files: %v", got, namesIn(t, root))
			}
			once := kept(t, root)
			quiet := func(step string, beside checklist.Beside) {
				checklist.Told(root, beside)
				if len(beside.IDs) > 0 || len(beside.Files) > 0 || !slices.Equal(kept(t, root), once) {
					t.Errorf("%s names %v and %v, with %v kept after %v", step, beside.IDs, beside.Files, kept(t, root), once)
				}
			}
			for _, id := range []string{"added", "again"} {
				var said checklist.Beside
				if err := addEntry(root, id, &said); err != nil {
					t.Fatal(err)
				}
				quiet("a later write", said)
			}

			// An earlier release writes the old name and its copy again, later.
			list := checklist.Read(root).Checklist
			list.UpdatedAt = "2026-12-25T10:40:00Z"
			if err := os.RemoveAll(abs(root, oldRel)); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, oldRel), marshal(t, list))
			plant(t, abs(root, mirrorRel), marshal(t, list))
			beside, err = checklist.Protect(context.Background(), root)
			if err != nil {
				t.Fatal(err)
			}
			quiet("the session start after an earlier release", beside)
		})
	}
}

// The drop tips' file is taken back only while the lists it took commits from
// still hold them.
func TestTheTipsStayWhileAListTheyCameFromIsSavedOver(t *testing.T) {
	t.Run("a move reversed", func(t *testing.T) {
		// No copy beside the old list, so nothing else holds its commit.
		root := newRepo(t)
		plant(t, abs(root, oldRel), marshal(t, droppedList(checklist.Dropped, tipA)))
		saveAt(t, root, "remove-old", oldRel, saidByAnother(t))
		if err := addEntry(root, "added"); !errors.Is(err, checklist.ErrChanged) && !checklist.Wrote(err) {
			t.Fatalf("the move was not refused: %v", err)
		}
		wantHeld(t, root, heldCommit)
	})
	t.Run("a write with no move", func(t *testing.T) {
		root := moved(t, droppedList(checklist.Dropped, tipA), listAt("00"))
		saveAt(t, root, "write-list", liveRel, saidByAnother(t))
		if err := addEntry(root, "added"); err == nil {
			t.Fatal("the write was not refused")
		}
		wantHeld(t, root, heldCommit)
	})
}

// A file copied because it loses is copied as it was judged, or not at all.
func TestALosingFileIsCopiedOnlyAsItWasJudged(t *testing.T) {
	lay := func(t *testing.T) string {
		return moved(t, listAt("10", open("first", "First")), listAt("00", open("first", "Another")))
	}
	mirror := func(rel string) bool { return rel == mirrorRel }
	copying := opensBeforeAStep(t, lay, mirror)
	root, saved := lay(t), false
	atOpen(t, mirror, copying, func() {
		saved = true
		renameOver(t, root, mirrorRel, saidByAnother(t))
	})
	err := addEntry(root, "added")
	if !saved {
		t.Fatal("the copy was never read to be kept")
	}
	if !errors.Is(err, checklist.ErrChanged) {
		t.Errorf("the write was not refused as changed: %v", err)
	}
	for name, data := range tierFiles(t, root) {
		if keptBeside(name) && strings.Contains(data, "foreign-mark") {
			t.Errorf("%s holds a save nobody judged", name)
		}
	}
}

// opensBeforeAStep counts the opens of a name match takes that a write of what
// lay lays out makes before the first step of its writing. The last of them is
// the read that judges the file, or copies it, ahead of any change.
func opensBeforeAStep(t *testing.T, lay func(*testing.T) string, match func(string) bool) int {
	t.Helper()
	root := lay(t)
	n, stepped := 0, false
	defer checklist.SwapStepForTest(func(name string) error {
		// The read the write starts from has a step of its own.
		stepped = stepped || name != "read-between"
		return nil
	})()
	defer checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm fs.FileMode) (*os.File, error) {
		if !stepped && match(rel) {
			n++
		}
		return r.OpenFile(rel, flag, perm)
	})()
	if err := addEntry(root, "counted"); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no such name was opened before the first step")
	}
	return n
}

// atOpen runs act as the nth open of a name match takes is made.
func atOpen(t *testing.T, match func(string) bool, nth int, act func()) {
	t.Helper()
	n := 0
	t.Cleanup(checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm fs.FileMode) (*os.File, error) {
		if match(rel) {
			if n++; n == nth {
				act()
			}
		}
		return r.OpenFile(rel, flag, perm)
	}))
}

// droppedAnew is a list whose drop is on record in the tips' file, with the old
// name and its copy written by 0.19.2 since: alike but for the commit of the
// drop it made anew in them.
func droppedAnew(t *testing.T) string {
	t.Helper()
	root := unmoved(t, droppedList(checklist.Dropped, tipB))
	plant(t, abs(root, liveRel), marshal(t, droppedList(checklist.Dropped, "")))
	plantHeads(t, root, tipA)
	return root
}

// started is what a session start says.
func started(t *testing.T, root string) checklist.Beside {
	t.Helper()
	beside, err := checklist.Protect(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return beside
}

// written is what a write that adds id says.
func written(id string) func(*testing.T, string) checklist.Beside {
	return func(t *testing.T, root string) checklist.Beside {
		t.Helper()
		var beside checklist.Beside
		if err := addEntry(root, id, &beside); err != nil {
			t.Fatal(err)
		}
		return beside
	}
}

func keptOnes(t *testing.T, root string) []string {
	t.Helper()
	return slices.DeleteFunc(namesIn(t, root), func(n string) bool { return !keptBeside(n) })
}

// A list's file with a drop's commit the tips' file will not hold is copied
// beside and named once, whether it is taken or written over. The tips' file
// still says which commit the branch is owed from.
func TestACommitTheTipsFileWillNotHoldIsKeptAndNamedOnce(t *testing.T) {
	only := "commit superseded feat/held " + tipB
	copyAlone := func(t *testing.T) string {
		root := moved(t, droppedList(checklist.Dropped, ""), droppedList(checklist.Dropped, tipB))
		plantHeads(t, root, tipA)
		return root
	}
	stop := func(t *testing.T, root string) { killedAt(t, root, checklist.DropTakenStepForTest) }
	for name, tc := range map[string]struct {
		lay    func(*testing.T) string
		before func(*testing.T, string)
		act    func(*testing.T, string) checklist.Beside
	}{
		"moved by a session start": {droppedAnew, nil, started},
		"moved by a write":         {droppedAnew, nil, written("added")},
		"after a stop":             {droppedAnew, stop, written("added")},
		"found by a later write": {droppedAnew, func(t *testing.T, root string) {
			stop(t, root)
			plant(t, abs(root, mirrorRel), marshal(t, droppedList(checklist.Dropped, tipB)))
		}, written("added")},
		"in the copy alone": {copyAlone, nil, written("added")},
	} {
		t.Run(name, func(t *testing.T) {
			root := tc.lay(t)
			if tc.before != nil {
				tc.before(t, root)
			}
			beside := tc.act(t, root)
			in := heldIn(t, root, only)
			if len(in) != 1 || !strings.HasPrefix(in[0], "checklist.kept-") {
				t.Fatalf("the commit is in %v: %v", in, namesIn(t, root))
			}
			if want := checklist.TierRelPath + "/" + in[0]; !slices.Contains(beside.Files, want) || !slices.Contains(beside.IDs, "superseded") {
				t.Errorf("named %v about %v, want %s about superseded", beside.Files, beside.IDs, want)
			}
			if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
				t.Errorf("the tips' file holds %q for feat/held, want %s", got, tipA)
			}
			for _, it := range checklist.Read(root).Checklist.Items {
				if it.ID == "superseded" && (it.State != checklist.Dropped || it.DroppedHeads["feat/held"] != tipA) {
					t.Errorf("the branch no longer reads as owed from %s: %s %v", tipA, it.State, it.DroppedHeads)
				}
			}
			checklist.Told(root, beside)
			once := keptOnes(t, root)
			for _, again := range []func(*testing.T, string) checklist.Beside{written("again"), started} {
				said := again(t, root)
				checklist.Told(root, said)
				if len(said.Files) > 0 || len(said.Held) > 0 || len(said.IDs) > 0 || !slices.Equal(keptOnes(t, root), once) {
					t.Errorf("named again %v %v %v, with %v kept after %v", said.Files, said.Held, said.IDs, keptOnes(t, root), once)
				}
			}
		})
	}
}

// Commits the tips' file takes in cost no kept file: a first move of a list with
// them in its items, and one where the tips' file has the same.
func TestCommitsTheTipsFileTakesCostNoKeptFile(t *testing.T) {
	for name, known := range map[string]bool{"a first move": false, "the tips' file has it": true} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, droppedList(checklist.Dropped, tipA))
			if known {
				plantHeads(t, root, tipA)
			}
			beside := started(t, root)
			if got := keptOnes(t, root); len(got) > 0 || len(beside.Files) > 0 || len(beside.IDs) > 0 {
				t.Errorf("kept %v, named %v about %v", got, beside.Files, beside.IDs)
			}
			if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
				t.Errorf("the tips' file holds %q", got)
			}
		})
	}
}

// The list holds one entry otherwise than the old name did, so the old file is
// copied beside, whole. That copy holds the taken file, which goes, at once or
// at the write after a stop.
func TestATakenFileACopyHoldsGoes(t *testing.T) {
	for name, stopped := range map[string]bool{"a move that finished": false, "a move that stopped": true} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, listAt("10", open("first", "First")))
			newer := marshal(t, listAt("20", entry("first", "First", checklist.Done)))
			plant(t, abs(root, liveRel), newer)
			plant(t, abs(root, mirrorRel), newer)
			var beside checklist.Beside
			if stopped {
				killedAt(t, root, checklist.DropTakenStepForTest)
				beside = written("added")(t, root)
			} else {
				beside = started(t, root)
			}
			in := heldIn(t, root, "entry First "+string(checklist.Working))
			if len(in) != 1 || !strings.HasPrefix(in[0], "checklist.kept-") {
				t.Errorf("the old name's version is in %v: %v", in, namesIn(t, root))
			}
			if len(beside.Held) > 0 {
				t.Errorf("named as left behind: %v", beside.Held)
			}
		})
	}
}

// takenName is the one file a move took from the old name and left.
func takenName(t *testing.T, root string) string {
	t.Helper()
	taken := slices.DeleteFunc(namesIn(t, root), func(n string) bool { return !strings.HasPrefix(n, "checklist.taken-") })
	if len(taken) != 1 {
		t.Fatalf("want one taken file: %v", namesIn(t, root))
	}
	return taken[0]
}

// noOpening fails every open of the file name, for a cause that may pass.
func noOpening(t *testing.T, name string) (restore func()) {
	t.Helper()
	restore = checklist.SwapOpenForTest(func(r *os.Root, rel string, flag int, perm fs.FileMode) (*os.File, error) {
		if shortName(rel) == name {
			return nil, syscall.EIO
		}
		return r.OpenFile(rel, flag, perm)
	})
	t.Cleanup(restore)
	return restore
}

// A taken file a write cannot read is not judged: the write goes on, says
// nothing of it and leaves it on record, and the first write that reads it
// judges it.
func TestATakenFileNotReadIsNotJudged(t *testing.T) {
	for name, c := range map[string]struct {
		savedOver bool
		held      int
	}{"the list holds all of it": {false, 0}, "the list does not": {true, 1}} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, listAt("10", open("first", "First")))
			killedAt(t, root, checklist.DropTakenStepForTest)
			taken := takenName(t, root)
			if c.savedOver {
				plant(t, abs(root, checklist.TierRelPath+"/"+taken), marshal(t, listAt("10", open("other", "Other"))))
			}
			restore := noOpening(t, taken)
			for i := range 3 {
				beside := written(fmt.Sprintf("added-%d", i))(t, root)
				if len(beside.Held) > 0 {
					t.Errorf("write %d says of a file it did not read: %s", i, beside.Differed())
				}
			}
			if reason := checklist.Read(root).Reason; strings.Contains(reason, taken) {
				t.Errorf("a read names a file nothing read: %s", reason)
			}
			restore()
			if takenName(t, root) != taken {
				t.Fatalf("the file not read went: %v", namesIn(t, root))
			}
			if beside := written("read-again")(t, root); len(beside.Held) != c.held {
				t.Errorf("once read, held %v, want %d", beside.Held, c.held)
			}
			if stays := slices.Contains(namesIn(t, root), taken); stays != c.savedOver {
				t.Errorf("once judged, the file is there: %v, want %v", stays, c.savedOver)
			}
		})
	}
}

// A move taken back in part says nothing of an earlier taken file it did not
// read either.
func TestAMoveTakenBackInPartLeavesAnUnreadTakenFileUnjudged(t *testing.T) {
	root := unmoved(t, listAt("10", open("first", "First")))
	killedAt(t, root, checklist.DropTakenStepForTest)
	taken := takenName(t, root)
	if err := os.RemoveAll(abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, oldRel), marshal(t, listAt("20", open("first", "First"), open("later", "Later"))))
	noOpening(t, taken)
	full, saved := errors.New("no room"), false
	foreign := saidByAnother(t)
	t.Cleanup(checklist.SwapStepForTest(func(name string) error {
		switch {
		case name == "write-list":
			return full
		case name == "put-back" && !saved:
			saved = true
			renameOver(t, root, liveRel, foreign)
		}
		return nil
	}))
	var beside checklist.Beside
	err := addEntry(root, "added", &beside)
	if !errors.Is(err, full) || !saved || !checklist.Wrote(err) {
		t.Fatalf("the move was not taken back in part: %v, saved %v", err, saved)
	}
	if slices.ContainsFunc(beside.Held, func(rel string) bool { return shortName(rel) == taken }) {
		t.Errorf("says of a file it did not read: %s", beside.Differed())
	}
	record := tierFiles(t, root)[shortName(untoldRel)]
	if !strings.Contains(record, `{"name":"`+taken+`","kind":"taken"}`) {
		t.Errorf("the record no longer says it is to be judged: %s", record)
	}
}
