package checklist_test

import (
	"bytes"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// spare_id_test.go — the id an entry is given when two files use its own for
// another piece of work (iss-2612241040232726). An id is taken if the list, the
// old name or the last good copy has an entry under it.

func titles(c checklist.Checklist) map[string]string {
	out := map[string]string{}
	for _, it := range c.Items {
		out[it.ID] = it.Title
	}
	return out
}

func wantTitles(t *testing.T, what string, c checklist.Checklist, want map[string]string) {
	t.Helper()
	got := titles(c)
	for id, title := range want {
		if got[id] != title {
			t.Errorf("%s: %q is titled %q, want %q (all: %v)", what, id, got[id], title, got)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: entries = %v, want %d", what, got, len(want))
	}
}

// threeFiles lays the list, the old name and the copy, each with its entries.
func threeFiles(t *testing.T, live, old, mirror checklist.Checklist) string {
	t.Helper()
	root := newRepo(t)
	plant(t, abs(root, liveRel), marshal(t, live))
	plant(t, abs(root, oldRel), marshal(t, old))
	plant(t, abs(root, mirrorRel), marshal(t, mirror))
	return root
}

func open(id, title string) checklist.Item { return entry(id, title, checklist.Working) }

func TestASecondTitleTakesAnIDNoFileUses(t *testing.T) {
	for name, tc := range map[string]struct {
		live, old, mirror []checklist.Item
		want              map[string]string
	}{
		"the losing file holds it": {
			live:   []checklist.Item{open("slug", "A")},
			old:    []checklist.Item{open("slug", "B"), open("slug-2", "C")},
			mirror: []checklist.Item{open("slug", "A")},
			want:   map[string]string{"slug": "A", "slug-2": "C", "slug-3": "B"},
		},
		"the copy alone holds it": {
			live:   []checklist.Item{open("fix", "A")},
			old:    []checklist.Item{open("fix", "B")},
			mirror: []checklist.Item{open("fix", "A"), open("fix-2", "X")},
			want:   map[string]string{"fix": "A", "fix-2": "X", "fix-3": "B"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := threeFiles(t, listAt("20", tc.live...), listAt("10", tc.old...), listAt("20", tc.mirror...))
			wantTitles(t, "the read", checklist.Read(root).Checklist, tc.want)
			if err := rewrite(root); err != nil {
				t.Fatal(err)
			}
			wantTitles(t, "after the write", checklist.Read(root).Checklist, tc.want)
		})
	}
}

// The copy's other title under an id the list holds is not brought into the
// list, and is not dropped with nothing left of it either.
func TestTheCopysOtherTitleIsKeptAndNamed(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("20", open("fix", "A"))); err != nil {
		t.Fatal(err)
	}
	other := marshal(t, listAt("10", open("fix", "Another piece of work")))
	plant(t, abs(root, mirrorRel), other)
	var beside checklist.Beside
	if err := addEntry(root, "added", &beside); err != nil {
		t.Fatal(err)
	}
	if len(beside.IDs) != 1 || beside.IDs[0] != "fix" || len(beside.Files) != 1 {
		t.Fatalf("the write names %+v, want fix and one file", beside)
	}
	if !bytes.Equal(readFile(t, abs(root, beside.Files[0])), other) {
		t.Errorf("%s does not hold the copy that was replaced", beside.Files[0])
	}
}

// TestTheFileWrittenLaterWinsWhateverSpellingItsStampHas: a stamp may carry an
// offset or a fraction, so which file is later is not the order of the text.
func TestTheFileWrittenLaterWinsWhateverSpellingItsStampHas(t *testing.T) {
	for name, tc := range map[string]struct{ earlier, later string }{
		"an offset":  {"2026-12-25T10:00:00+02:00", "2026-12-25T09:00:00Z"},
		"a fraction": {"2026-12-25T10:00:00Z", "2026-12-25T10:00:00.5Z"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, laterIsOld := range []bool{true, false} {
				done, working := listAt("00", entry("x", "X", checklist.Done)), listAt("00", entry("x", "X", checklist.Working))
				done.UpdatedAt, working.UpdatedAt = tc.later, tc.earlier
				live, old := working, done
				if !laterIsOld {
					live, old = done, working
				}
				res := checklist.Read(threeFiles(t, live, old, working))
				if stateOf(res.Checklist, "x") != checklist.Done || res.Checklist.UpdatedAt != tc.later {
					t.Errorf("later in the old name %v: x is %s, stamped %s; want done at %s",
						laterIsOld, stateOf(res.Checklist, "x"), res.Checklist.UpdatedAt, tc.later)
				}
			}
		})
	}
}
