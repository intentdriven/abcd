package checklist_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// dropped_heads_spelling_test.go — a second spelling of a branch a dropped item
// names (iss-2612242056289141). On a case-insensitive file system git answers
// for both, and the tips' file can hold only one of them.

// presentTip makes every branch's present tip sha, with nothing tracked.
func presentTip(t *testing.T, sha string) {
	t.Helper()
	t.Cleanup(checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
		if args[0] == "rev-parse" {
			return sha + "\n", nil
		}
		return "", nil
	}))
}

// asSet is `set` on the first item: its references replaced by refs, the item
// set to dropped again when fresh.
func asSet(fresh bool, refs ...string) func(checklist.Result) (checklist.Checklist, error) {
	return func(res checklist.Result) (checklist.Checklist, error) {
		it := &res.Checklist.Items[0]
		before := it.OwnerRefs
		it.OwnerRefs = refs
		checklist.RecordDroppedHeads(context.Background(), "", it, before, fresh)
		return res.Checklist, nil
	}
}

func TestASecondSpellingOfABranchTakesNoTipFromTheFirst(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fresh bool
		want  string
	}{
		{"added to the references", false, tipA},
		{"added as the item is dropped again", true, tipB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
				t.Fatal(err)
			}
			presentTip(t, tipB)
			check := func(after string, want string) {
				t.Helper()
				wantAll := map[string]map[string]string{"superseded": {"feat/held": want}}
				if got := headsOnDisk(t, root); !reflect.DeepEqual(got, wantAll) {
					t.Errorf("after %s the tips file holds %v, want %v", after, got, wantAll)
				}
			}
			if err := checklist.Update(root, asSet(tc.fresh, "branch:feat/held", "branch:feat/Held")); err != nil {
				t.Fatal(err)
			}
			check("the second spelling", tc.want)
			// The mistake put right keeps what the drop recorded.
			if err := checklist.Update(root, asSet(false, "branch:feat/held")); err != nil {
				t.Fatal(err)
			}
			check("the correction", tc.want)
		})
	}
}

// TestTwoSpellingsWithNoRecordedCommitStayOwedWhereOneBranchExists: where
// letter case is kept apart, git finds only the branch that is there. Which of
// the two the item meant is in doubt, so neither gets a commit.
func TestTwoSpellingsWithNoRecordedCommitStayOwedWhereOneBranchExists(t *testing.T) {
	t.Cleanup(checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
		if args[len(args)-1] == "refs/heads/feat/held^{commit}" {
			return tipA + "\n", nil
		}
		return "", errors.New("no such branch")
	}))
	it := droppedList(checklist.Dropped, "").Items[0]
	it.OwnerRefs = []string{"branch:feat/held", "branch:feat/Held"}
	checklist.RecordDroppedHeads(context.Background(), t.TempDir(), &it, nil, true)
	if len(it.DroppedHeads) != 0 {
		t.Errorf("recorded %v, want none for either spelling", it.DroppedHeads)
	}
}
