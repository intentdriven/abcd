package checklist_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// TestAScannerRunThatFailsOnTheTipsFileDoesNotHideTheList: a failed augmenter
// run degrades a scanner for good, so the tips' file must not be what the
// list's scanner runs on first.
func TestAScannerRunThatFailsOnTheTipsFileDoesNotHideTheList(t *testing.T) {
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
