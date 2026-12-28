package checklist_test

import (
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// later_copy_test.go — a last good copy whose own stamp is later than the
// list's was not left by a stopped write, which leaves the older of the two.

func TestACopyStampedLaterThanTheListIsKeptBeforeItIsWrittenOver(t *testing.T) {
	for name, c := range map[string]struct {
		copied string
		kept   bool
	}{
		"stamped later":   {copied: "20", kept: true},
		"stamped alike":   {copied: "10"},
		"stamped earlier": {copied: "05"},
	} {
		t.Run(name, func(t *testing.T) {
			root := newRepo(t)
			plant(t, abs(root, liveRel), marshal(t, listAt("10", entry("first", "First", checklist.Working))))
			theirs := marshal(t, listAt(c.copied, entry("first", "First", checklist.Done)))
			plant(t, abs(root, mirrorRel), theirs)
			var beside checklist.Beside
			if err := addEntry(root, "added", &beside); err != nil {
				t.Fatal(err)
			}
			if kept := keptHolding(t, root, theirs); (kept != "") != c.kept {
				t.Errorf("the copy is kept as %q, want it kept: %v", kept, c.kept)
			}
			if got := len(beside.Files); got != 0 != c.kept {
				t.Errorf("the write names %v", beside.Files)
			}
			// The write leaves the two alike, so the next keeps nothing more.
			if err := addEntry(root, "more"); err != nil {
				t.Fatal(err)
			}
			files, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.kept-*.json"))
			if err != nil {
				t.Fatal(err)
			}
			if want := map[bool]int{true: 1}[c.kept]; len(files) != want {
				t.Errorf("after the next write the folder has %d kept files, want %d", len(files), want)
			}
		})
	}
}
