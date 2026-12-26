package checklist_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// dropped_heads_kept_test.go — a write that would take recorded commits out of
// the tips' file for a list that was set or moved aside keeps the file as it
// was beside it (iss-2612241552008275).

// keptTips is the copies of the tips' file kept in root's tier.
func keptTips(t *testing.T, root string) []string {
	t.Helper()
	found, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.dropped-heads.replaced-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestARecordedCommitIsNeverErasedInSilence(t *testing.T) {
	// Each case leaves the tips' file holding tipA for a drop the next write
	// cannot see.
	for _, tc := range []struct {
		name string
		lose func(t *testing.T, root string)
	}{
		{"the two old files are put away by hand and work begins on an empty list", func(t *testing.T, root string) {
			for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
				if err := os.Rename(abs(root, rel), abs(root, rel)+".aside"); err != nil {
					t.Fatal(err)
				}
			}
		}},
		{"a write dies between the list and its copy, and the list breaks afterwards", func(t *testing.T, root string) {
			plant(t, abs(root, checklist.LastGoodRelPath), marshal(t, droppedList(checklist.Working, "")))
			plant(t, abs(root, checklist.FileRelPath), []byte("{"))
		}},
		{"another list is put where the list was", func(t *testing.T, root string) {
			plant(t, abs(root, checklist.FileRelPath), marshal(t, sample()))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
				t.Fatal(err)
			}
			was := readFile(t, abs(root, headsRel))
			tc.lose(t, root)
			if err := checklist.Update(root, func(res checklist.Result) (checklist.Checklist, error) {
				if res.Source == checklist.FromNothing {
					return sample(), nil
				}
				return res.Checklist, nil
			}); err != nil {
				t.Fatal(err)
			}
			kept := keptTips(t, root)
			if len(kept) != 1 {
				t.Fatalf("copies of the tips file kept = %v, want one", kept)
			}
			if got := readFile(t, kept[0]); !bytes.Equal(got, was) {
				t.Errorf("the copy holds %s, want the file as it was, %s", got, was)
			}
		})
	}
}

// TestAnOrdinaryRemovalKeepsNoCopy: an entry whose item left dropped goes as it
// always did.
func TestAnOrdinaryRemovalKeepsNoCopy(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	leave := func(res checklist.Result) (checklist.Checklist, error) {
		res.Checklist.Items[0].State = checklist.Working
		res.Checklist.Items[0].DroppedHeads = nil
		return res.Checklist, nil
	}
	for _, change := range []func(checklist.Result) (checklist.Checklist, error){leave, keepAsItIs} {
		if err := checklist.Update(root, change); err != nil {
			t.Fatal(err)
		}
	}
	if got := headsOnDisk(t, root); len(got) != 0 {
		t.Fatalf("the entry was not removed: %v", got)
	}
	if kept := keptTips(t, root); len(kept) != 0 {
		t.Errorf("an ordinary removal kept a copy: %v", kept)
	}
}
