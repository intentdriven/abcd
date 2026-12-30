package checklist_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// tracked_spelling_test.go — each case puts an oddly spelt path in git's index
// and writes nothing at that spelling. A probe in a temporary folder says
// whether this machine's volume reads the odd component and the real name as
// one file, and the expectation follows it: the read, the write and the session
// start refuse where it does, and carry on as usual where it finds two names.

// volumeOpens says the volume holding the test's temporary folders opens a
// file made under name by the spelling too.
func volumeOpens(t *testing.T, name, spelling string) bool {
	t.Helper()
	dir := t.TempDir()
	plant(t, filepath.Join(dir, name), nil)
	_, err := os.Lstat(filepath.Join(dir, spelling))
	return err == nil
}

// spellings is each of the checklist's names, or a folder above them, spelt
// another way. part is the component that differs and as how it is spelt.
var spellings = map[string]struct{ entry, part, as string }{
	"long s in the list":        {".abcd/.work.local/check" + "li\u017Ft.live.json", "checklist.live.json", "checkli\u017Ft.live.json"},
	"long s in the copy":        {".abcd/.work.local/checklist.la\u017Ft-good.json", "checklist.last-good.json", "checklist.la\u017Ft-good.json"},
	"kelvin sign in the list":   {".abcd/.work.local/chec\u212Alist.live.json", "checklist.live.json", "chec\u212Alist.live.json"},
	"kelvin sign in a folder":   {".abcd/.wor\u212A.local/checklist.live.json", ".work.local", ".wor\u212A.local"},
	"ligature st in the list":   {".abcd/.work.local/checkli\uFB06.live.json", "checklist.live.json", "checkli\uFB06.live.json"},
	"a mark ignored by some":    {".ab\u200Ccd/.work.local/checklist.live.json", ".abcd", ".ab\u200Ccd"},
	"long s below the old name": {".abcd/.work.local/checkli\u017Ft.json/note", "checklist.json", "checkli\u017Ft.json"},
	"a trailing dot":            {".abcd/.work.local/checklist.live.json.", "checklist.live.json", "checklist.live.json."},
	"an accent":                 {".abcd/.work.local/check\u00EDist.live.json", "checklist.live.json", "check\u00EDist.live.json"},
	"a folder entry, spelt so":  {".abcd/.WOR\u212A.local", ".work.local", ".WOR\u212A.local"},
}

func TestAnEntryTheVolumeOpensAsTheChecklistIsTracked(t *testing.T) {
	for what, tc := range spellings {
		for _, layout := range []string{"no list yet", "beside a list", "beside a list not yet moved"} {
			t.Run(what+", "+layout, func(t *testing.T) {
				same := volumeOpens(t, tc.part, tc.as)
				listed, unmoved := layout != "no list yet", layout == "beside a list not yet moved"
				repo, root := gitCheckout(t, "")
				switch {
				case unmoved:
					plant(t, abs(root, oldRel), marshal(t, sample()))
					plant(t, abs(root, mirrorRel), marshal(t, sample()))
				case listed:
					if err := checklist.WriteForTest(root, sample()); err != nil {
						t.Fatal(err)
					}
				}
				indexOnly(t, repo, tc.entry)
				before := tierFiles(t, root)

				res := checklist.Read(root)
				// A moved list's old name is a folder, which no read judges.
				judged := listed && (unmoved || tc.part != "checklist.json")
				if same && judged && !strings.Contains(res.Reason, "tracked by git") {
					t.Errorf("the volume opens %+q as %s, and the read = %s", tc.as, tc.part, res.Reason)
				}
				if !same && strings.Contains(res.Reason, "tracked") {
					t.Errorf("the volume keeps %+q apart from %s, and the read = %s", tc.as, tc.part, res.Reason)
				}
				if !maps.Equal(before, tierFiles(t, root)) {
					t.Errorf("a read left something behind: %v", tierFiles(t, root))
				}
				err := addEntry(root, "added")
				switch {
				case same && !errors.Is(err, checklist.ErrTracked):
					t.Errorf("the volume opens %+q as %s, and a write = %v", tc.as, tc.part, err)
				case !same && err != nil:
					t.Errorf("the volume keeps %+q apart from %s, and a write = %v", tc.as, tc.part, err)
				}
				var open *checklist.OpenError
				if _, err := checklist.Protect(context.Background(), root); same && unmoved && !errors.As(err, &open) {
					t.Errorf("a session start = %v, want the tracked file named", err)
				}
			})
		}
	}
}
