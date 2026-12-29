package checklist_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// swapped_step_test.go — a rename over a name between a judgement and the act
// that follows it, or between the events file's look and its open
// (iss-2612261503101696).

// A file judged unusable and then renamed over is another file than the one
// judged, so it is not the one to set aside.
func TestAFileRenamedOverSinceItWasJudgedIsNotSetAside(t *testing.T) {
	root := unmoved(t, listAt("10", entry("first", "First", checklist.Working)))
	if err := rewrite(root); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), []byte("{ torn"))
	sound := marshal(t, listAt("20", entry("saved-meanwhile", "Saved meanwhile", checklist.Working)))
	swapped := false
	restore := checklist.SwapStepForTest(func(name string) error {
		if name == "set-aside" && !swapped {
			swapped = true
			plant(t, abs(root, liveRel+".next"), sound)
			return os.Rename(abs(root, liveRel+".next"), abs(root, liveRel))
		}
		return nil
	})
	err := addEntry(root, "added")
	restore()
	if !swapped {
		t.Fatal("the write set nothing aside")
	}
	if !errors.Is(err, checklist.ErrChanged) || checklist.Wrote(err) {
		t.Errorf("the write = %v, want a refusal to be run again, with nothing written", err)
	}
	if got := readFile(t, abs(root, liveRel)); string(got) != string(sound) {
		t.Errorf("the list saved meanwhile is not at its name: %q", got)
	}
	for name := range tierFiles(t, root) {
		if strings.Contains(name, "checklist.unreadable-") {
			t.Errorf("a file was set aside as %s", name)
		}
	}
}

func TestACompactionIsRecordedOverAFileRenamedOverAfterItsOpen(t *testing.T) {
	root := newRepo(t)
	if err := checklist.RecordCompaction(root, "auto", time.Now()); err != nil {
		t.Fatal(err)
	}
	restore := swapAfterOpen(t, root, checklist.EventsRelPath, 1)
	defer restore()
	if err := checklist.RecordCompaction(root, "manual", time.Now()); err != nil {
		t.Fatalf("the second compaction: %v", err)
	}
	if got := strings.Count(string(readFile(t, abs(root, checklist.EventsRelPath))), "\n"); got != 2 {
		t.Errorf("the file holds %d lines, want 2", got)
	}
}
