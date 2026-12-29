package checklist_test

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// join_entries_test.go — nothing an entry of the list's files holds leaves a join unsaid
// (iss-2612241040232726).

// named is one dropped or working entry under id that names feat/held, with the
// commit sha in the item when sha is not "".
func named(id, title string, state checklist.State, sha string) checklist.Item {
	it := entry(id, title, state)
	it.OwnerRefs = []string{"branch:feat/held"}
	if sha != "" {
		it.DroppedHeads = map[string]string{"feat/held": sha}
	}
	return it
}

// shape is each entry of c as its title, state and commit for feat/held, in
// order of text, so that no id is part of it.
func shape(c checklist.Checklist) []string {
	out := []string{}
	for _, it := range c.Items {
		out = append(out, fmt.Sprintf("%s/%s/%s", it.Title, it.State, it.DroppedHeads["feat/held"]))
	}
	slices.Sort(out)
	return out
}

// releasedAgain takes the folder away and leaves c at the old name alone, as a
// move cut short before it left the old name would.
func releasedAgain(t *testing.T, root string, c checklist.Checklist) {
	t.Helper()
	if err := os.RemoveAll(abs(root, oldRel)); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, oldRel), marshal(t, c))
}

func TestEveryEntryOfEachListIsInTheJoin(t *testing.T) {
	for name, stamps := range map[string]struct{ mine, theirs string }{
		"the older release's list is newer": {"10", "20"},
		"the older release's list is older": {"20", "10"},
	} {
		t.Run(name, func(t *testing.T) {
			theirs := listAt(stamps.theirs,
				named("x", "Theirs", checklist.Working, ""),
				named("x-2", "Theirs", checklist.Dropped, tipA))
			root := unmoved(t, theirs)
			plant(t, abs(root, liveRel), marshal(t, listAt(stamps.mine, entry("x", "Ours", checklist.Working))))
			want := []string{"Ours/working/", "Theirs/dropped/" + tipA, "Theirs/working/"}
			check := func(when string) {
				t.Helper()
				if got := shape(checklist.Read(root).Checklist); !slices.Equal(got, want) {
					t.Errorf("%s: entries = %q, want %q", when, got, want)
				}
			}
			check("the read")
			if err := checklist.Update(root, keepAsItIs); err != nil {
				t.Fatal(err)
			}
			check("after the write")
			releasedAgain(t, root, theirs)
			check("read again beside the written join")
			if err := checklist.Update(root, keepAsItIs); err != nil {
				t.Fatal(err)
			}
			check("written again")

			// The older release has since finished one of the two.
			changed := listAt("50", named("x", "Theirs", checklist.Done, ""), theirs.Items[1])
			releasedAgain(t, root, changed)
			want = []string{"Ours/working/", "Theirs/done/", "Theirs/dropped/" + tipA, "Theirs/working/"}
			check("after the older release changed an entry")
		})
	}
}

// TestTheCopysSecondEntryOfATitleIsNotLost: the copy holds two entries of one
// title, one under an id the list uses for another piece of work and one the
// list lacks.
func TestTheCopysSecondEntryOfATitleIsNotLost(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, listAt("20", open("x", "Ours"))); err != nil {
		t.Fatal(err)
	}
	copied := marshal(t, listAt("10", open("x", "Theirs"), entry("x-2", "Theirs", checklist.Done)))
	plant(t, abs(root, mirrorRel), copied)
	var beside checklist.Beside
	if _, err := checklist.UpdateKept(root, keepAsItIs, &beside); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(beside.IDs, "x") || len(beside.Files) != 1 || string(readFile(t, abs(root, beside.Files[0]))) != string(copied) {
		t.Errorf("the entry under x left the files unsaid: %+v, list %q", beside, shape(checklist.Read(root).Checklist))
	}
}
