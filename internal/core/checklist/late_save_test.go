package checklist_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// late_save_test.go — a save at the old name that lands after the move's last
// look is not lost: the move reads what it took, and takes nothing back over a
// newer file (iss-2612241040232726).

// saveAtStep has an editor's save, a new file renamed over the old name, land
// just before the step, and answers the bytes it saved.
func saveAtStep(t *testing.T, root, at string) []byte {
	t.Helper()
	c := sample()
	c.UpdatedAt = "2099-01-01T00:00:00Z"
	c.Items = append(c.Items, checklist.Item{ID: "saved-late", Title: "Saved late", State: checklist.Working})
	data := marshal(t, c)
	done := false
	restore := checklist.SwapStepForTest(func(name string) error {
		if name != at || done {
			return nil
		}
		done = true
		plant(t, abs(root, oldRel)+".saving", data)
		return os.Rename(abs(root, oldRel)+".saving", abs(root, oldRel))
	})
	t.Cleanup(restore)
	return data
}

func TestASaveBeforeTheOldFileIsTakenIsKept(t *testing.T) {
	for name, move := range map[string]func(root string) error{
		"a write": func(root string) error { return addEntry(root, "added") },
		"a session start": func(root string) error {
			_, err := checklist.Protect(context.Background(), root)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := unmoved(t, sample())
			before := tierFiles(t, root)
			saved := saveAtStep(t, root, "remove-old")
			err := move(root)
			if err == nil {
				t.Fatal("the move went through over a save it never read")
			}
			before["checklist.json"] = string(saved)
			after := tierFiles(t, root)
			delete(before, checklist.LockRelPath)
			delete(after, checklist.LockRelPath)
			if !maps.Equal(before, after) {
				t.Errorf("err %v\nbefore: %q\nafter:  %q", err, before, after)
			}
			var open *checklist.OpenError
			if !errors.Is(err, checklist.ErrChanged) && !errors.As(err, &open) {
				t.Errorf("err = %v, want the file named as changed", err)
			}
		})
	}
}

func TestASaveAfterTheOldFileIsTakenIsNotWrittenOver(t *testing.T) {
	root := unmoved(t, sample())
	saved := saveAtStep(t, root, "mkdir")
	if err := addEntry(root, "added"); err == nil {
		t.Fatal("the write went through with a file where the folder goes")
	}
	if got := readFile(t, abs(root, oldRel)); string(got) != string(saved) {
		t.Errorf("the saved file was written over:\n%s", got)
	}
	// Run again, the change takes the saved entries in.
	if err := addEntry(root, "added"); err != nil {
		t.Fatal(err)
	}
	ids := idsOf(checklist.Read(root).Checklist)
	for _, want := range []string{"saved-late", "added"} {
		found := false
		for _, id := range ids {
			found = found || id == want
		}
		if !found {
			t.Errorf("%s is not listed: %v", want, ids)
		}
	}
}
