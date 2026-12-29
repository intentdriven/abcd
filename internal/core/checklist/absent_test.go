package checklist_test

import (
	"os"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// neverWritten is the reader's sentence for a working copy no list was written
// in. A front door tells that from a list it cannot read by this answer.
const neverWritten = "No checklist has been written in this working copy yet."

// TestAnEmptyReadingSaysWhetherAListMayBeThere: every read that ends with no
// list says "never written" only where no file and no folder speaks of one, and
// marks every other such answer unread, which a front door decides by.
func TestAnEmptyReadingSaysWhetherAListMayBeThere(t *testing.T) {
	broken := func(rel string) func(*testing.T) string {
		return func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, rel), []byte("{"))
			return root
		}
	}
	for _, tc := range []struct {
		name  string
		lay   func(*testing.T) string
		never bool
	}{
		{"no local tier", func(t *testing.T) string { return t.TempDir() }, true},
		{"an empty tier", newRepo, true},
		{"the folder with the list and its copy gone", func(t *testing.T) string {
			root := newRepo(t)
			if err := addEntry(root, "first"); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{liveRel, mirrorRel} {
				if err := os.Remove(abs(root, rel)); err != nil {
					t.Fatal(err)
				}
			}
			return root
		}, false},
		{"a list that does not decode", broken(liveRel), false},
		{"a copy that does not decode, alone", broken(mirrorRel), false},
		{"a list not yet moved that does not decode", broken(oldRel), false},
		{"a list others can read", func(t *testing.T) string {
			root := newRepo(t)
			plant(t, abs(root, liveRel), marshal(t, sample()))
			if err := os.Chmod(abs(root, liveRel), 0o644); err != nil {
				t.Fatal(err)
			}
			return root
		}, false},
		{"a tier that is a file", func(t *testing.T) string {
			root := t.TempDir()
			if err := os.Mkdir(abs(root, ".abcd"), 0o755); err != nil {
				t.Fatal(err)
			}
			plant(t, abs(root, checklist.TierRelPath), []byte("x"))
			return root
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := checklist.Read(tc.lay(t))
			if res.Source != checklist.FromNothing {
				t.Fatalf("Read = %+v, want no list", res)
			}
			if (res.Reason == neverWritten) != tc.never {
				t.Errorf("Read says %q; never written is %v here", res.Reason, tc.never)
			}
			if res.Unread == tc.never {
				t.Errorf("Unread = %v over %q; never written is %v here", res.Unread, res.Reason, tc.never)
			}
		})
	}
}
