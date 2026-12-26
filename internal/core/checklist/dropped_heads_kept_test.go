package checklist_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/guard"
)

// dropped_heads_kept_test.go — no write removes an entry from the tips' file
// (iss-2612241552008275). An entry that has stopped applying stays, for a list
// that returns.

// moveListsAway puts both list files out of the reader's sight.
func moveListsAway(t *testing.T, root string) {
	t.Helper()
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		if err := os.Rename(abs(root, rel), abs(root, rel)+".aside"); err != nil {
			t.Fatal(err)
		}
	}
}

// startAfresh is a write of a list that knows nothing of the one before.
func startAfresh(checklist.Result) (checklist.Checklist, error) { return sample(), nil }

// droppedRepo is a checkout whose one item is dropped at tipA, recorded.
func droppedRepo(t *testing.T) string {
	t.Helper()
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	return root
}

// wantRecorded fails unless the tips' file still has tipA for feat/held.
func wantRecorded(t *testing.T, root string) {
	t.Helper()
	if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
		t.Errorf("the tips file holds %q for feat/held, want %s", got, tipA)
	}
}

func TestAListThatComesBackStillHasItsDrops(t *testing.T) {
	root := droppedRepo(t)
	moveListsAway(t, root)
	for _, change := range []func(checklist.Result) (checklist.Checklist, error){startAfresh, keepAsItIs} {
		if err := checklist.Update(root, change); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		if err := os.Rename(abs(root, rel)+".aside", abs(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("the returned list reads commit %q, want %s", got, tipA)
	}
}

func TestAnEntryThatNoLongerAppliesStaysAndRetiresNothing(t *testing.T) {
	root := droppedRepo(t)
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
	wantRecorded(t, root)
	if got := tipRead(t, root); got != "" {
		t.Errorf("an item that is not dropped reads with commit %q", got)
	}
}

// TestALaterWriteLeavesTheCommitOfACutOffDrop: the last good copy lags behind a
// drop, the list breaks, and a release without the tips' file writes the next
// list from that copy.
func TestALaterWriteLeavesTheCommitOfACutOffDrop(t *testing.T) {
	root := droppedRepo(t)
	behind := marshal(t, droppedList(checklist.Working, ""))
	plant(t, abs(root, checklist.LastGoodRelPath), behind)
	plant(t, abs(root, checklist.FileRelPath), behind)
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	wantRecorded(t, root)
}

// olderShapes are the two ways a commit can still sit only inside its item: no
// tips' file yet, and one that has nothing on that item.
var olderShapes = []struct {
	name  string
	heads string
}{
	{"no tips file", ""},
	{"a tips file about another item", `{"schema":"abcd/checklist-dropped-heads/v1","items":{"elsewhere":{"feat/other":"` + tipB + `"}}}`},
}

// itemHeldCommit is a checkout whose dropped item carries tipA itself.
func itemHeldCommit(t *testing.T, heads string) string {
	t.Helper()
	root := newRepo(t)
	plant(t, abs(root, checklist.OldFileRelPath), marshal(t, droppedList(checklist.Dropped, tipA)))
	if heads != "" {
		plant(t, abs(root, headsRel), []byte(heads))
	}
	return root
}

func TestRespellingABranchKeepsTheCommitStoredInItsItem(t *testing.T) {
	for _, tc := range olderShapes {
		t.Run(tc.name, func(t *testing.T) {
			root := itemHeldCommit(t, tc.heads)
			presentTip(t, tipB)
			if err := checklist.Update(root, asSet(false, "branch:feat/Held")); err != nil {
				t.Fatal(err)
			}
			wantRecorded(t, root)
			if err := checklist.Update(root, asSet(false, "branch:feat/held")); err != nil {
				t.Fatal(err)
			}
			if got := tipRead(t, root); got != tipA {
				t.Errorf("the spelling put back reads commit %q, want %s", got, tipA)
			}
		})
	}
}

func TestASecondDropOfAVanishedBranchKeepsTheItemsStoredCommit(t *testing.T) {
	for _, tc := range olderShapes {
		t.Run(tc.name, func(t *testing.T) {
			root := itemHeldCommit(t, tc.heads)
			t.Cleanup(checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
				if args[0] == "rev-parse" {
					return "", errors.New("no such branch")
				}
				return "", nil
			}))
			var answered checklist.Checklist
			if err := checklist.Update(root, func(res checklist.Result) (checklist.Checklist, error) {
				out, err := asSet(true, "branch:feat/held")(res)
				answered = out
				return out, err
			}); err != nil {
				t.Fatal(err)
			}
			wantRecorded(t, root)
			if got := answered.Items[0].DroppedHeads["feat/held"]; got != tipA {
				t.Errorf("the write answers commit %q, want %s", got, tipA)
			}
		})
	}
}

// TestAFailedWriteLeavesNoSecondFileOfCommits: a write stopped at any of these
// places leaves the commits in the tips' file, with no other file of them.
func TestAFailedWriteLeavesNoSecondFileOfCommits(t *testing.T) {
	for _, tc := range []struct {
		name string
		stop func(t *testing.T, root string)
	}{
		{"at the last good copy", func(t *testing.T, root string) {
			if err := os.MkdirAll(abs(root, checklist.LastGoodRelPath)+"/in-the-way", 0o700); err != nil {
				t.Error(err)
			}
		}},
		{"at the list, with no way back for the tips", func(t *testing.T, root string) {
			tier := abs(root, checklist.TierRelPath)
			t.Cleanup(func() { _ = os.Chmod(tier, 0o700) })
			if err := os.Chmod(tier, 0o500); err != nil {
				t.Error(err)
			}
		}},
		{"at the check of the written list", func(t *testing.T, _ string) {
			t.Cleanup(checklist.SwapOwnerForTest(func(os.FileInfo) (uint32, error) {
				return uint32(syscall.Getuid()) + 1, nil
			}))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := droppedRepo(t)
			moveListsAway(t, root)
			t.Cleanup(checklist.SetAfterDroppedHeadsForTest(func() { tc.stop(t, root) }))
			if err := checklist.Update(root, startAfresh); err == nil {
				t.Fatal("the write went through")
			}
			found, err := filepath.Glob(abs(root, checklist.TierRelPath+"/checklist.dropped-heads*"))
			if err != nil || len(found) != 1 {
				t.Errorf("files of commits = %v (%v), want the tips file alone", found, err)
			}
		})
	}
}

// TestEveryFileHoldingCommitsIsRefusedToTheFileTools: a write makes no file of
// commits that the guard would let a file tool write.
func TestEveryFileHoldingCommitsIsRefusedToTheFileTools(t *testing.T) {
	root := droppedRepo(t)
	moveListsAway(t, root)
	if err := checklist.Update(root, startAfresh); err != nil {
		t.Fatal(err)
	}
	found, err := filepath.Glob(abs(root, checklist.TierRelPath+"/*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range found {
		// The folder at the old name is no file of commits.
		if fi, err := os.Lstat(path); err == nil && fi.IsDir() {
			continue
		}
		if strings.Contains(string(readFile(t, path)), tipA) && !guard.ChecklistStorePath(path) {
			t.Errorf("%s holds a commit and the file tools may write it", filepath.Base(path))
		}
	}
}

// heldAt drops the item on whatever the checkout holds for its branch: tip, or
// no such branch when tip is "".
func heldAt(t *testing.T, root, tip string) {
	t.Helper()
	t.Cleanup(checklist.SwapGitForTest(func(_ string, args ...string) (string, error) {
		if args[0] != "rev-parse" {
			return "", nil
		}
		if tip == "" {
			return "", errors.New("no such branch")
		}
		return tip, nil
	}))
	if err := checklist.Update(root, func(res checklist.Result) (checklist.Checklist, error) {
		res.Checklist.Items[0].State = checklist.Dropped
		return asSet(true, "branch:feat/held")(res)
	}); err != nil {
		t.Fatal(err)
	}
}

// releasedLater is an earlier release writing c after this build moved the
// list: possible only once the folder at its name is gone, and stamped later.
func releasedLater(t *testing.T, root string, c checklist.Checklist) {
	t.Helper()
	c.UpdatedAt = "2027-01-01T00:00:00Z"
	if err := os.RemoveAll(abs(root, checklist.OldFileRelPath)); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{checklist.OldFileRelPath, checklist.LastGoodRelPath} {
		plant(t, abs(root, rel), marshal(t, c))
	}
}

// TestAnItemThatTakesAnOldIDIsRetiredOnlyWhereThatIDWasDropped: an earlier item
// of the same id was dropped at tipA. The new one is retired at the commit its
// own drop reads, and otherwise at that earlier drop's.
func TestAnItemThatTakesAnOldIDIsRetiredOnlyWhereThatIDWasDropped(t *testing.T) {
	newList := func(t *testing.T) string {
		t.Helper()
		root := droppedRepo(t)
		moveListsAway(t, root)
		if err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) {
			return droppedList(checklist.Working, ""), nil
		}); err != nil {
			t.Fatal(err)
		}
		return root
	}
	for _, tc := range []struct {
		name string
		drop func(t *testing.T, root string)
		want string
	}{
		{"dropped with its branch here", func(t *testing.T, root string) { heldAt(t, root, tipB) }, tipB},
		{"dropped with its branch gone", func(t *testing.T, root string) { heldAt(t, root, "") }, tipA},
		{"dropped by v0.19.0, which records nothing", func(t *testing.T, root string) {
			releasedLater(t, root, droppedList(checklist.Dropped, ""))
		}, tipA},
		{"dropped by v0.19.2, which records inside the item", func(t *testing.T, root string) {
			releasedLater(t, root, droppedList(checklist.Dropped, tipB))
		}, tipA},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newList(t)
			if got := tipRead(t, root); got != "" {
				t.Fatalf("before any drop the new item reads commit %q", got)
			}
			tc.drop(t, root)
			for _, when := range []string{"at once", "after a later write"} {
				if got := tipRead(t, root); got != tc.want {
					t.Errorf("%s the new item reads commit %q, want %s", when, got, tc.want)
				}
				if err := checklist.Update(root, keepAsItIs); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// TestAFullTipsFileRefusesOnlyAWriteThatWouldAddToIt: no write removes
// entries, so a file at the read cap still has to let other writes through.
func TestAFullTipsFileRefusesOnlyAWriteThatWouldAddToIt(t *testing.T) {
	root := droppedRepo(t)
	items := map[string]map[string]string{"superseded": {"feat/held": tipA}}
	for n := range 60 {
		items[fmt.Sprintf("gone-%d", n)] = map[string]string{"feat/gone": tipB}
	}
	data, err := json.MarshalIndent(map[string]any{"schema": "abcd/checklist-dropped-heads/v1", "items": items}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, headsRel), data)
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	full := readFile(t, abs(root, headsRel))
	t.Cleanup(checklist.SetReadCapForTest(int64(len(full))))
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatalf("a write that adds no entry was refused: %v", err)
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("at the cap the dropped item reads commit %q, want %s", got, tipA)
	}
	presentTip(t, tipB)
	if err := checklist.Update(root, asSet(true, "branch:feat/held", "branch:feat/more")); err == nil {
		t.Fatal("an entry was added past the read cap")
	}
	if got := readFile(t, abs(root, headsRel)); string(got) != string(full) {
		t.Error("the refused write changed the tips file")
	}
}
