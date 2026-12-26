package checklist_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/checklist"
)

// passing_fault_test.go — a file that the read could not use, or that changed
// after it, and that reads whole when the write comes to replace it
// (iss-2612241040232726). The change function runs between the two, so it is
// where each test lets the fault pass.

// heal builds the change that writes data at rel and then adds one entry to
// the list it was handed.
func heal(t *testing.T, root, rel string, data []byte) func(checklist.Result) (checklist.Checklist, error) {
	return func(res checklist.Result) (checklist.Checklist, error) {
		plant(t, abs(root, rel), data)
		c := res.Checklist
		c.Items = append(c.Items, entry("added", "Added", checklist.Working))
		return c, nil
	}
}

func setAside(t *testing.T, root string) []string {
	t.Helper()
	got, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.unreadable-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAWriteNeverReplacesAListThatReadsMoreThanTheChangeWasBuiltOn(t *testing.T) {
	first := entry("first", "First", checklist.Working)
	saved := listAt("30", first, entry("saved-only", "Saved only", checklist.Working))
	for name, tc := range map[string]struct {
		lay    func(t *testing.T) (root, rel string)
		damage bool
	}{
		"half-written at the read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, liveRel
		}, true},
		"two names, the new one half-written": {func(t *testing.T) (string, string) {
			return unmoved(t, listAt("10", first)), liveRel
		}, true},
		"changed after a clean read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, liveRel
		}, false},
		"the copy changed after a clean read": {func(t *testing.T) (string, string) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("10", first)); err != nil {
				t.Fatal(err)
			}
			return root, mirrorRel
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			root, rel := tc.lay(t)
			if tc.damage {
				plant(t, abs(root, rel), []byte("{"))
			}
			data := marshal(t, saved)
			before := tierFiles(t, root)
			before[filepath.Base(rel)] = string(data)

			_, err := checklist.UpdateKept(root, heal(t, root, rel, data))
			if err == nil {
				t.Fatalf("the write went through; %s holds %s", rel, readFile(t, abs(root, rel)))
			}
			if checklist.Wrote(err) {
				t.Errorf("the refusal says something was written: %v", err)
			}
			if after := tierFiles(t, root); !maps.Equal(before, after) {
				t.Errorf("files changed\nbefore: %q\nafter:  %q\nerror: %v", before, after, err)
			}
			if err := addEntry(root, "added"); err != nil {
				t.Fatalf("the same change again: %v", err)
			}
			wantIDs(t, "after the change again", checklist.Read(root).Checklist, "first", "saved-only", "added")
		})
	}
}

// The file that reads again holds no entry the change lacks, but other values
// for them, so the write goes through and the file is kept.
func TestAListThatFailedTheReadIsKeptThoughItReadsAgain(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("10", entry("first", "First", checklist.Working))); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, liveRel), []byte("{"))
	saved := marshal(t, listAt("30", entry("first", "First", checklist.Done)))
	var beside checklist.Beside
	kept, err := checklist.UpdateKept(root, heal(t, root, liveRel, saved), &beside)
	if err != nil {
		t.Fatal(err)
	}
	if kept == "" || beside.Replaced != liveRel {
		t.Fatalf("nothing was kept: %q %+v; set aside: %v", kept, beside, setAside(t, root))
	}
	if !bytes.Equal(readFile(t, abs(root, kept)), saved) {
		t.Errorf("%s does not hold the list that was replaced", kept)
	}
}

// failingFrom is an opt-in scanner augmenter whose runs fail from the nth on,
// as one that hits its time limit does.
type failingFrom struct {
	nth, runs int
}

func (f *failingFrom) Available() error {
	if f.runs >= f.nth {
		return errors.New("the run did not finish")
	}
	return nil
}

func (f *failingFrom) Scan(string, string) []scanner.Finding {
	f.runs++
	return nil
}

// TestAScannerFaultAtAnyRunNeverMovesAnUnjudgedList: one session start for
// each run of the scanner a clean start makes, with the scanner failing from
// that run on, moves nothing; a start whose runs all succeed moves the list.
func TestAScannerFaultAtAnyRunNeverMovesAnUnjudgedList(t *testing.T) {
	start := func(t *testing.T, nth int) (root string, before map[string]string, runs int, err error) {
		t.Helper()
		root = unmoved(t, sample())
		before = tierFiles(t, root)
		aug := &failingFrom{nth: nth}
		restore := scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return aug })
		defer restore()
		_, err = checklist.Protect(context.Background(), root)
		return root, before, aug.runs, err
	}
	moved := func(t *testing.T, root string, err error) {
		t.Helper()
		if err != nil || !blocked(root) {
			t.Fatalf("a start with no fault: %v; blocked %v", err, blocked(root))
		}
		if got := setAside(t, root); len(got) != 0 {
			t.Fatalf("set aside: %v", got)
		}
		c, derr := checklist.Decode(readFile(t, abs(root, liveRel)))
		if derr != nil {
			t.Fatal(derr)
		}
		wantIDs(t, "the moved list", c, idsOf(sample())...)
	}

	root, _, clean, err := start(t, 1<<30)
	moved(t, root, err)
	if clean == 0 {
		t.Fatal("a clean start ran no scan")
	}
	for nth := 1; nth <= clean; nth++ {
		t.Run(fmt.Sprintf("run %d fails", nth), func(t *testing.T) {
			root, before, _, err := start(t, nth)
			if after := tierFiles(t, root); err == nil || !maps.Equal(before, after) {
				t.Fatalf("Protect = %v\nbefore: %q\nafter:  %q", err, before, after)
			}
		})
	}
	root, _, _, err = start(t, clean+1)
	moved(t, root, err)
}
