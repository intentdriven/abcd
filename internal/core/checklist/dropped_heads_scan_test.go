package checklist_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// TestAnErrorFromTheAugmenterOverTheTipsLeavesTheListReadable: one scanner
// serves both files, so the list has to reach it first.
func TestAnErrorFromTheAugmenterOverTheTipsLeavesTheListReadable(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"superseded":{"feat/held":"`+
		tipA+`"},"elsewhere":{"feat/only-in-the-tips":"`+tipB+`"}}}`+"\n"))
	// Each scanner gets its own augmenter, as the registered one does, which
	// fails on the tips file's text alone.
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
		return &augmenttest.Func{F: func(text, _ string) ([]scanner.Finding, error) {
			if strings.Contains(text, "only-in-the-tips") {
				return nil, errors.New("the run timed out")
			}
			return nil, nil
		}}
	}))
	res := checklist.Read(root)
	if res.Source != checklist.FromFile || !res.TipsPassedOver {
		t.Errorf("read from %q, tips passed over %v: %s", res.Source, res.TipsPassedOver, res.Reason)
	}
	err := checklist.Update(root, keepAsItIs)
	var tips *checklist.DroppedHeadsError
	if !errors.As(err, &tips) {
		t.Errorf("the refusal is not the tips file's: %v", err)
	}
}

// TestAWriteOverATipsFileItsReadPassedOverKeepsTheListsCommit: one item's
// commit is recorded inside the list and nowhere else. The scanner errors on
// the tips' file a single time, so the first read of the change does without
// that file and any later look would find it sound. The commit is safe twice
// over: the write is refused, and a write also collects the tips each list
// file records, so this fails only where both are gone.
func TestAWriteOverATipsFileItsReadPassedOverKeepsTheListsCommit(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, tipA)))
	plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"elsewhere":{"feat/only-in-the-tips":"`+tipB+`"}}}`+"\n"))
	failed := false
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
		return &augmenttest.Func{F: func(text, _ string) ([]scanner.Finding, error) {
			if !failed && strings.Contains(text, "only-in-the-tips") {
				failed = true
				return nil, errors.New("the run timed out")
			}
			return nil, nil
		}}
	}))
	err := checklist.Update(root, keepAsItIs)
	if !failed {
		t.Fatal("the scan of the tips file never failed")
	}
	var tips *checklist.DroppedHeadsError
	if err != nil && (!errors.As(err, &tips) || checklist.Wrote(err)) {
		t.Errorf("the write = %v, want it through or a refusal over the tips file with nothing written", err)
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("after the write (%v) the list's commit reads %q, want %s", err, got, tipA)
	}
}

// TestAFailedScanOfTheCopyDoesNotLetAWriteDropTheCopysCommit: only
// checklist.last-good.json records tipA. The augmenter errors once, on that
// file's text. One scanner serves a whole read and is unusable after an error,
// so the read gets nothing from the copy or from the drop tips file. Setting
// the copy aside then would leave tipA entered nowhere that counts. Two
// refusals stand in the way, and the commit goes only without both: UpdateKept
// returns early when TipsPassedOver is set, which is the answer this test
// holds it to, and confirm refuses over a copy the read could not check.
func TestAFailedScanOfTheCopyDoesNotLetAWriteDropTheCopysCommit(t *testing.T) {
	for name, lay := range map[string]func(t *testing.T) string{
		"list at the old name": func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, "")))
			return root
		},
		"list at the new name": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, "")); err != nil {
				t.Fatal(err)
			}
			return root
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := lay(t)
			plant(t, abs(root, checklist.LastGoodRelPath), marshal(t, droppedList(checklist.Dropped, tipA)))
			plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"elsewhere":{"feat/only-in-the-tips":"`+tipB+`"}}}`+"\n"))
			if got := tipRead(t, root); got != tipA {
				t.Fatalf("before the write the copy's commit reads %q, want %s", got, tipA)
			}
			failed := false
			t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter {
				return &augmenttest.Func{F: func(text, _ string) ([]scanner.Finding, error) {
					if !failed && strings.Contains(text, tipA) {
						failed = true
						return nil, errors.New("the run timed out")
					}
					return nil, nil
				}}
			}))
			err := checklist.Update(root, keepAsItIs)
			if !failed {
				t.Fatal("the scan of the last good copy never failed")
			}
			var tips *checklist.DroppedHeadsError
			if err != nil && (!errors.As(err, &tips) || checklist.Wrote(err)) {
				t.Errorf("the write = %v, want it through or a refusal over the tips file with nothing written", err)
			}
			if got := tipRead(t, root); got != tipA {
				t.Errorf("after the write (%v) the copy's commit reads %q, want %s", err, got, tipA)
			}
		})
	}
}
