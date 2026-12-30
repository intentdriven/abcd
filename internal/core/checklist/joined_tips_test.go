package checklist_test

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// joined_tips_test.go — a drop's commit through everything that moves and joins
// the list's files (iss-2612241552008275, iss-2612241040232726): the move off
// the old name, one list made of files that differ, a move put back and a move
// cut short.

// tipC is a third commit, for an entry that belongs to neither work of a case.
const tipC = "3333333333333333333333333333333333333333"

// releasedDrop lays out a list as v0.19.2 leaves it after a drop: the commit in
// the item, at the old name and in the copy, and no tips' file.
func releasedDrop(t *testing.T) string {
	t.Helper()
	return unmoved(t, droppedList(checklist.Dropped, tipA))
}

// commitOf is the commit the reader answers for feat/held on the item with
// title, and the item's id.
func commitOf(t *testing.T, root, title string) (id, sha string) {
	t.Helper()
	res := checklist.Read(root)
	for _, it := range res.Checklist.Items {
		if it.Title == title {
			return it.ID, it.DroppedHeads["feat/held"]
		}
	}
	t.Fatalf("no item is titled %q: %+v (%s)", title, res.Checklist.Items, res.Reason)
	return "", ""
}

// work is one dropped item naming feat/held, with the commit sha in the item
// when sha is not "".
func work(title, sha string) checklist.Item {
	it := entry("x", title, checklist.Dropped)
	it.OwnerRefs = []string{"branch:feat/held"}
	if sha != "" {
		it.DroppedHeads = map[string]string{"feat/held": sha}
	}
	return it
}

func TestAMoveTakesAnOlderListsCommitsToTheTipsFile(t *testing.T) {
	for name, move := range map[string]func(t *testing.T, root string){
		"at a write": func(t *testing.T, root string) {
			if err := checklist.Update(root, keepAsItIs); err != nil {
				t.Fatal(err)
			}
		},
		"at a session start": func(t *testing.T, root string) {
			if _, err := checklist.Protect(context.Background(), root); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := releasedDrop(t)
			move(t, root)
			if !blocked(root) {
				t.Fatal("the list was not moved")
			}
			fieldFreeLists(t, root)
			if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
				t.Errorf("the tips file holds %q, want the commit the older list held, %s", got, tipA)
			}
			if got := tipRead(t, root); got != tipA {
				t.Errorf("after the move the drop reads commit %q, want %s", got, tipA)
			}
		})
	}
}

// TestASessionStartMovesNothingOverATipsFileItCannotUse: the move would take
// the commit out of the older list with nowhere to put it.
func TestASessionStartMovesNothingOverATipsFileItCannotUse(t *testing.T) {
	root := releasedDrop(t)
	plant(t, abs(root, headsRel), []byte("{"))
	before := tierFiles(t, root)
	_, err := checklist.Protect(context.Background(), root)
	var open *checklist.OpenError
	if !errors.As(err, &open) || open.File != "checklist.dropped-heads.json" {
		t.Errorf("a session start = %v, want an OpenError naming the tips file", err)
	}
	if !maps.Equal(before, tierFiles(t, root)) {
		t.Error("a file was changed")
	}
}

// TestAJoinKeepsACommitOnlyTheListNotTakenHolds: the list here has the drop with
// no commit, and the older release's list, which loses on its date, has one.
func TestAJoinKeepsACommitOnlyTheListNotTakenHolds(t *testing.T) {
	for name, state := range map[string]checklist.State{
		"the item stays dropped":          checklist.Dropped,
		"the item is at work in the list": checklist.Working,
	} {
		t.Run(name, func(t *testing.T) {
			mine := work("Ours", "")
			mine.State = state
			theirs := work("Ours", tipB)
			theirs.NextLook = "2026-12-26T10:00:00Z"
			root := removedBlock(t, listAt("30", mine), listAt("20", theirs))
			want := ""
			if state == checklist.Dropped {
				want = tipB
			}
			if _, got := commitOf(t, root, "Ours"); got != want {
				t.Errorf("the joined list reads commit %q, want %q", got, want)
			}
			for range 2 {
				if err := checklist.Update(root, keepAsItIs); err != nil {
					t.Fatal(err)
				}
				if got := headsOnDisk(t, root)["x"]["feat/held"]; got != tipB {
					t.Errorf("the tips file holds %q, want %s", got, tipB)
				}
				if _, got := commitOf(t, root, "Ours"); got != want {
					t.Errorf("after the write the item reads commit %q, want %q", got, want)
				}
				fieldFreeLists(t, root)
			}
		})
	}
}

// TestListsThatDifferOnlyInACommitDoNotDiffer: a commit goes to the tips' file,
// so no version of an item is left out and none is copied beside.
func TestListsThatDifferOnlyInACommitDoNotDiffer(t *testing.T) {
	root := removedBlock(t, listAt("10", work("Ours", "")), listAt("20", work("Ours", tipB)))
	var beside checklist.Beside
	if _, err := checklist.UpdateKept(root, keepAsItIs, &beside); err != nil {
		t.Fatal(err)
	}
	if len(beside.IDs) != 0 || len(beside.Files) != 0 {
		t.Errorf("the write names %+v, want nothing differing", beside)
	}
	if _, got := commitOf(t, root, "Ours"); got != tipB {
		t.Errorf("the item reads commit %q, want %s", got, tipB)
	}
}

// twoWorks is one id under two titles: the list here holds "Ours", dropped at
// tipA, and an older release's newer list holds "Theirs" under the same id.
func twoWorks(t *testing.T, theirCommit string) string {
	t.Helper()
	root := removedBlock(t, listAt("10", work("Ours", tipA)), listAt("20", work("Theirs", theirCommit)))
	if got := headsOnDisk(t, root)["x"]["feat/held"]; got != tipA {
		t.Fatalf("before the join the tips file holds %q for x, want %s", got, tipA)
	}
	return root
}

// wantWorks fails unless each work has its own id and its own commit.
func wantWorks(t *testing.T, root, when, theirs string) {
	t.Helper()
	if id, got := commitOf(t, root, "Ours"); id != "x" || got != tipA {
		t.Errorf("%s: Ours is %q at commit %q, want x at %s", when, id, got, tipA)
	}
	if id, got := commitOf(t, root, "Theirs"); id != "x-2" || got != theirs {
		t.Errorf("%s: Theirs is %q at commit %q, want x-2 at %q", when, id, got, theirs)
	}
}

func TestAnItemGivenAnotherIDKeepsItsOwnCommitAndTakesNoOther(t *testing.T) {
	withoutGit(t)
	for name, tc := range map[string]struct {
		theirs, orphan string
	}{
		"with a commit of its own": {theirs: tipB},
		"with none":                {},
		"with none, onto an id the file speaks of": {orphan: tipC},
	} {
		for how, move := range map[string]func(t *testing.T, root string){
			"written": func(t *testing.T, root string) {},
			"moved at a session start": func(t *testing.T, root string) {
				if _, err := checklist.Protect(context.Background(), root); err != nil {
					t.Fatal(err)
				}
			},
		} {
			t.Run(name+", "+how, func(t *testing.T) {
				root := twoWorks(t, tc.theirs)
				if tc.orphan != "" {
					plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{`+
						`"x":{"feat/held":"`+tipA+`"},"x-2":{"feat/held":"`+tc.orphan+`"}}}`+"\n"))
				}
				wantWorks(t, root, "at the first read", tc.theirs)
				move(t, root)
				wantWorks(t, root, "after the move", tc.theirs)
				for range 2 {
					if err := checklist.Update(root, keepAsItIs); err != nil {
						t.Fatal(err)
					}
					wantWorks(t, root, "after a write", tc.theirs)
				}
				fieldFreeLists(t, root)
			})
		}
	}
}

// TestACommitRecordedForOneWorkIsNotGivenToAnotherUnderItsID: the list here is
// gone and its copy still holds "Ours", while the old name has "Theirs" under
// the same id. The join lists "Theirs" alone under that id.
func TestACommitRecordedForOneWorkIsNotGivenToAnotherUnderItsID(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("10", work("Ours", tipA))); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{oldRel, liveRel} {
		if err := os.RemoveAll(abs(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	plant(t, abs(root, oldRel), marshal(t, listAt("20", work("Theirs", ""))))
	if _, got := commitOf(t, root, "Theirs"); got != "" {
		t.Errorf("before a write Theirs reads commit %q, want none", got)
	}
	for range 2 {
		if err := checklist.Update(root, keepAsItIs); err != nil {
			t.Fatal(err)
		}
		if _, got := commitOf(t, root, "Theirs"); got != "" {
			t.Errorf("after a write Theirs reads commit %q, want none", got)
		}
	}
}

// TestAMoveCutShortAtAnyStepKeepsTheDropsCommit: the move from a v0.19.2 list is
// stopped before each of its steps, as a kill stops it, and finished later.
func TestAMoveCutShortAtAnyStepKeepsTheDropsCommit(t *testing.T) {
	withoutGit(t)
	for name, move := range map[string]func(root string) error{
		"at a write": func(root string) error { return checklist.Update(root, keepAsItIs) },
		"at a session start": func(root string) error {
			_, err := checklist.Protect(context.Background(), root)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			var steps []string
			restore := checklist.SwapStepForTest(func(s string) error { steps = append(steps, s); return nil })
			err := move(releasedDrop(t))
			restore()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(steps, "write-tips") {
				t.Fatalf("steps = %v, want the tips file written among them", steps)
			}
			for stop := range steps {
				if steps[stop] == "read-between" || steps[stop] == "note" {
					continue
				}
				root := releasedDrop(t)
				n := 0
				restore := checklist.SwapStepForTest(func(string) error {
					n++
					if n > stop {
						return errStop
					}
					return nil
				})
				err := move(root)
				restore()
				if written := slices.Index(steps, "drop-held"); err == nil && (written < 0 || stop < written) {
					t.Fatalf("the move was not stopped before %s", steps[stop])
				}
				if got := tipRead(t, root); got != tipA {
					t.Errorf("stopped before %s the drop reads commit %q, want %s", steps[stop], got, tipA)
				}
				if err := checklist.Update(root, keepAsItIs); err != nil {
					t.Fatalf("stopped before %s, the next write: %v", steps[stop], err)
				}
				if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
					t.Errorf("stopped before %s the next write leaves %q in the tips file", steps[stop], got)
				}
				fieldFreeLists(t, root)
			}
		})
	}
}

// releasedDropBesideTips is releasedDrop with a tips' file about another item.
func releasedDropBesideTips(t *testing.T) string {
	t.Helper()
	root := releasedDrop(t)
	plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"elsewhere":{"feat/other":"`+tipB+`"}}}`+"\n"))
	return root
}

// TestAMoveThatCannotBePutBackNamesTheTipsFile: the message names each file
// there, the tips' file and the copy held of it among them.
func TestAMoveThatCannotBePutBackNamesTheTipsFile(t *testing.T) {
	for stop := 1; ; stop++ {
		root := releasedDropBesideTips(t)
		backs := 0
		restore := checklist.SwapStepForTest(func(name string) error {
			switch name {
			case "mkdir":
				return errStop
			case "put-back":
				backs++
				if backs == stop {
					return errStop
				}
			}
			return nil
		})
		err := checklist.Update(root, keepAsItIs)
		restore()
		if err == nil {
			t.Fatal("the write went through")
		}
		if backs < stop {
			if stop == 1 {
				t.Fatalf("nothing was put back: %v", err)
			}
			return
		}
		for name := range tierFiles(t, root) {
			if !strings.Contains(name, string(filepath.Separator)) && !strings.Contains(err.Error(), name) {
				t.Errorf("put-back %d: %s is there and not named: %s", stop, name, err)
			}
		}
		if got := tipRead(t, root); got != tipA {
			t.Errorf("put-back %d: the drop reads commit %q, want %s", stop, got, tipA)
		}
	}
}

// TestATipsFileTrackedUnderAnotherSpellingIsTheCheckouts: git is asked about the
// tips' file as about the list's own files.
func TestATipsFileTrackedUnderAnotherSpellingIsTheCheckouts(t *testing.T) {
	const name = ".abcd/.work.local/Checklist.Dropped-Heads.json"
	repo, root := gitCheckout(t, "")
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	indexOnly(t, repo, name)
	t.Cleanup(checklist.SwapSameNameForTest(strings.EqualFold))

	res := checklist.Read(root)
	if !res.TipsPassedOver || !strings.Contains(res.Reason, "tracked by git under another index entry") {
		t.Errorf("the read: passed over %v, %q", res.TipsPassedOver, res.Reason)
	}
	if got := res.Checklist.Items[0].DroppedHeads; len(got) != 0 {
		t.Errorf("a tracked tips file answered %v", got)
	}
	before := tierFiles(t, root)
	err := checklist.Update(root, keepAsItIs)
	if !errors.Is(err, checklist.ErrTracked) || !strings.Contains(err.Error(), "Checklist.Dropped-Heads.json") {
		t.Errorf("a write = %v, want ErrTracked naming the index entry", err)
	}
	if !maps.Equal(before, tierFiles(t, root)) {
		t.Error("the refused write changed a file")
	}
}

// slowTips makes the scanner's run over the tips' file, known by a branch only
// it names, outlast the test. A held run is ended where it stands.
func slowTips(t *testing.T) {
	t.Helper()
	// Registered first, so it is undone once the held run has ended and
	// unwound: its Goexit unwinds as a panic does (collections_test.go).
	t.Cleanup(holdCollections())
	held := new(atomic.Int32)
	release, gone := make(chan struct{}), make(chan struct{}, 16)
	restore := scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
		return &augmenttest.Func{F: func(text, _ string) ([]scanner.Finding, error) {
			if !strings.Contains(text, "only-in-the-tips") {
				return nil, nil
			}
			held.Add(1)
			select {
			case <-release:
				endHeld(gone)
			case <-time.After(slowRun):
				held.Add(-1)
			}
			return nil, nil
		}}
	})
	t.Cleanup(func() {
		restore()
		close(release)
		for range held.Load() {
			<-gone
		}
		awaitUnwound(t)
	})
}

// TestTheScanOfTheTipsFileEndsWithinTheDeadline: a session start is answered in
// its time, and moves nothing after it.
func TestTheScanOfTheTipsFileEndsWithinTheDeadline(t *testing.T) {
	tips := []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"elsewhere":{"feat/only-in-the-tips":"` + tipB + `"}}}` + "\n")
	for name, call := range map[string]func(t *testing.T, ctx context.Context, root string){
		"a read": func(t *testing.T, ctx context.Context, root string) {
			if res := checklist.ReadContext(ctx, root); res.Source != checklist.FromNothing || !strings.Contains(res.Reason, "time given ran out") {
				t.Errorf("the read = %+v", res)
			}
		},
		"a move": func(t *testing.T, ctx context.Context, root string) {
			if _, err := checklist.Protect(ctx, root); !errors.Is(err, checklist.ErrLate) {
				t.Errorf("a session start = %v, want ErrLate", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := releasedDrop(t)
			plant(t, abs(root, headsRel), tips)
			before := tierFiles(t, root)
			slowTips(t)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			started := time.Now()
			call(t, ctx, root)
			if err := testtiming.CutShort.Check("the answer under a deadline of a second", time.Since(started), slowRun); err != nil {
				t.Error(err)
			}
			if after := tierFiles(t, root); !reflect.DeepEqual(before, after) {
				t.Errorf("files changed: %q", after)
			}
		})
	}
}

// TestAfterAMoveEveryFileHoldingACommitIsRefusedToTheFileTools: the list left
// the older name, and each file the commit went to is one the verbs alone write.
func TestAfterAMoveEveryFileHoldingACommitIsRefusedToTheFileTools(t *testing.T) {
	root := releasedDrop(t)
	if _, err := checklist.Protect(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	holding := 0
	for name, content := range tierFiles(t, root) {
		if !strings.Contains(content, tipA) {
			continue
		}
		holding++
		if !guard.ChecklistStorePath(abs(root, checklist.TierRelPath+"/"+name)) {
			t.Errorf("%s holds the commit and the file tools may write it", name)
		}
	}
	if holding == 0 {
		t.Fatal("no file holds the commit")
	}
}

// TestACommitTakenOutOfTheTipsFileIsCopiedAndNamed: an entry under an id that
// now stands for another piece of work leaves the tips' file, and the file as it
// was is kept beside and named, as a list's losing file is.
func TestACommitTakenOutOfTheTipsFileIsCopiedAndNamed(t *testing.T) {
	root := twoWorks(t, "")
	orphan := []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"x":{"feat/held":"` + tipA + `"},"x-2":{"feat/held":"` + tipC + `"}}}` + "\n")
	plant(t, abs(root, headsRel), orphan)
	var beside checklist.Beside
	if _, err := checklist.UpdateKept(root, keepAsItIs, &beside); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(beside.Taken, "x-2") {
		t.Errorf("the write names the entries %v, want x-2 among them", beside.Taken)
	}
	for _, rel := range beside.TipCopies {
		if bytes.Equal(readFile(t, abs(root, rel)), orphan) {
			if !strings.Contains(beside.Differed(), rel) {
				t.Errorf("the copy %s is not named: %s", rel, beside.Differed())
			}
			return
		}
	}
	t.Errorf("no file kept beside is the tips file as it was: %v", beside.TipCopies)
}

// TestARefusedMoveLeavesTheTipsFileAsItWas: stopped before any of its steps and
// taken back, the move leaves every file as it was, the tips' file among them.
func TestARefusedMoveLeavesTheTipsFileAsItWas(t *testing.T) {
	for stop := 1; ; stop++ {
		root := releasedDropBesideTips(t)
		before := tierFiles(t, root)
		n, stopped := 0, ""
		written := false
		restore := checklist.SwapStepForTest(func(name string) error {
			// From the first copy dropped the list is written, and a stop
			// refuses nothing.
			written = written || strings.HasPrefix(name, "drop-")
			if written || name == "read-between" || name == "note" || name == "put-back" || strings.HasPrefix(name, "write-list") {
				return nil
			}
			if n++; n == stop {
				stopped = name
				return errStop
			}
			return nil
		})
		err := checklist.Update(root, keepAsItIs)
		restore()
		if stopped == "" {
			if stop == 1 {
				t.Fatalf("the move took no step: %v", err)
			}
			return
		}
		if err == nil {
			t.Fatalf("stopped before %s the write went through", stopped)
		}
		if after := tierFiles(t, root); !maps.Equal(before, after) {
			t.Errorf("stopped before %s the files are %q, want %q", stopped, after, before)
		}
	}
}
