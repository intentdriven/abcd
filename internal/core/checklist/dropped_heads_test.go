package checklist_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/gittest"
)

// dropped_heads_test.go — a drop's tips go to checklist.dropped-heads.json and
// stay out of the v1 list (iss-2612241552008275), because the strict readers of
// v0.19.0 and v0.19.1 reject a whole list over one unfamiliar key.

// headsRel is the drop tips' file. It is spelled out rather than taken from
// the package, so a rename of the file is seen here.
const headsRel = checklist.TierRelPath + "/checklist.dropped-heads.json"

const (
	tipA = "1111111111111111111111111111111111111111"
	tipB = "2222222222222222222222222222222222222222"
)

// The v0.19.0 list, as that release declares it: the fixture a list written
// today must still decode as, under the same strict decode.
type (
	list0190 struct {
		Schema    string     `json:"schema"`
		UpdatedAt string     `json:"updated_at"`
		UpdatedBy string     `json:"updated_by"`
		Items     []item0190 `json:"items"`
	}
	item0190 struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		State    string `json:"state"`
		WaitsOn  string `json:"waits_on,omitempty"`
		NextLook string `json:"next_look,omitempty"`
		Promise  *struct {
			Trigger string `json:"trigger"`
			Act     string `json:"act"`
		} `json:"promise,omitempty"`
		OwnerRefs  []string `json:"owner_refs,omitempty"`
		Credential *struct {
			Kind   string   `json:"kind"`
			Scope  []string `json:"scope"`
			Expiry string   `json:"expiry"`
		} `json:"credential,omitempty"`
	}
)

// droppedList is a list of one item in state state naming feat/held, with the
// tip in its dropped_heads when head is not "".
func droppedList(state checklist.State, head string) checklist.Checklist {
	it := checklist.Item{ID: "superseded", Title: "The superseded stack", State: state, OwnerRefs: []string{"branch:feat/held"}}
	if head != "" {
		it.DroppedHeads = map[string]string{"feat/held": head}
	}
	return checklist.Checklist{Schema: checklist.Schema, UpdatedAt: "2026-12-24T08:00:00Z",
		UpdatedBy: "6f1c2a9e-3b4d-4e5f-8a7b-0c1d2e3f4a5b", Items: []checklist.Item{it}}
}

// plantHeads writes the drop tips' file by hand: one item's one branch.
func plantHeads(t *testing.T, root, head string) {
	t.Helper()
	plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"superseded":{"feat/held":"`+head+`"}}}`+"\n"))
}

// headsOnDisk is the drop tips' file, decoded, by item id and branch.
func headsOnDisk(t *testing.T, root string) map[string]map[string]string {
	t.Helper()
	var f struct {
		Schema string                       `json:"schema"`
		Items  map[string]map[string]string `json:"items"`
	}
	if err := jsonstrict.Decode(readFile(t, abs(root, headsRel)), &f); err != nil {
		t.Fatalf("%s: %v", headsRel, err)
	}
	if f.Schema != "abcd/checklist-dropped-heads/v1" {
		t.Errorf("%s schema = %q", headsRel, f.Schema)
	}
	return f.Items
}

// fieldFreeLists fails unless the list and its last good copy both decode as
// v0.19.0 decodes them.
func fieldFreeLists(t *testing.T, root string) {
	t.Helper()
	for _, rel := range []string{checklist.FileRelPath, checklist.LastGoodRelPath} {
		var old list0190
		if err := jsonstrict.Decode(readFile(t, abs(root, rel)), &old); err != nil {
			t.Errorf("v0.19.0 refuses %s: %v", rel, err)
		}
	}
}

// tipRead is the tip the reader answers for feat/held on the first item.
func tipRead(t *testing.T, root string) string {
	t.Helper()
	res := checklist.Read(root)
	if res.Source != checklist.FromFile || len(res.Checklist.Items) == 0 {
		t.Fatalf("the list did not read clean: %s (%s)", res.Source, res.Reason)
	}
	return res.Checklist.Items[0].DroppedHeads["feat/held"]
}

// keepAsItIs is a write that changes nothing of its own.
func keepAsItIs(res checklist.Result) (checklist.Checklist, error) { return res.Checklist, nil }

func TestADroppedItemsListDecodesUnderTheV0190Shape(t *testing.T) {
	root := newRepo(t)
	if err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) {
		return droppedList(checklist.Dropped, tipA), nil
	}); err != nil {
		t.Fatal(err)
	}
	fieldFreeLists(t, root)
	want := map[string]map[string]string{"superseded": {"feat/held": tipA}}
	if got := headsOnDisk(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("tips on disk = %v, want %v", got, want)
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("the reader answers tip %q, want the commit the drop noted", got)
	}
	fi, err := os.Lstat(abs(root, headsRel))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("%s = %v, %v; want mode 0600", headsRel, fi, err)
	}
}

func TestAListWithNoDropMakesNoTipsFile(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, sample()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(abs(root, headsRel)); !os.IsNotExist(err) {
		t.Errorf("a list with nothing dropped made %s: %v", headsRel, err)
	}
}

func TestAListThatHoldsTheFieldIsMovedByTheNextWrite(t *testing.T) {
	root := newRepo(t)
	// What v0.19.2 leaves: the tip in the item, and no file of its own.
	plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipA)))
	if got := tipRead(t, root); got != tipA {
		t.Fatalf("the reader answers tip %q for a list that holds the field, want %s", got, tipA)
	}
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	fieldFreeLists(t, root)
	if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
		t.Errorf("the moved tip = %q, want %s", got, tipA)
	}
	if got := tipRead(t, root); got != tipA {
		t.Errorf("after the move the reader answers %q, want %s", got, tipA)
	}
}

func TestATipAlreadyInTheFileIsNeverReplacedByOneFromTheList(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
	plantHeads(t, root, tipA)
	if got := tipRead(t, root); got != tipA {
		t.Errorf("the two disagree and the reader answers %q, want the file's %s", got, tipA)
	}
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	fieldFreeLists(t, root)
	if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
		t.Errorf("the write left tip %q, want the one already in the file, %s", got, tipA)
	}
}

// TestATipWhoseItemLeftDroppedIsIgnoredAndRemoved: an older release can change
// an item's state and leave its entry behind. The list is not thrown out for
// that, and the next write here deletes the entry.
func TestATipWhoseItemLeftDroppedIsIgnoredAndRemoved(t *testing.T) {
	root := newRepo(t)
	plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Done, "")))
	plantHeads(t, root, tipA)
	if got := tipRead(t, root); got != "" {
		t.Errorf("an item that is not dropped reads with tip %q", got)
	}
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	if got := headsOnDisk(t, root); len(got) != 0 {
		t.Errorf("the next write kept a tip that counts for nothing: %v", got)
	}
	fieldFreeLists(t, root)
}

// TestATipsFileThatFailsTheChecksRetiresNothingAndIsNeverReplaced: the tips'
// file passes the checks the list does. One that fails them leaves the list
// readable with no tip at all, one the list still carries included, and refuses
// a write rather than being overwritten.
func TestATipsFileThatFailsTheChecksRetiresNothingAndIsNeverReplaced(t *testing.T) {
	for _, tc := range []struct {
		name    string
		arrange func(t *testing.T, root string)
		why     string
	}{
		{"a mode others can read", func(t *testing.T, root string) {
			if err := os.Chmod(abs(root, headsRel), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "readable by others than its owner"},
		{"a second name", func(t *testing.T, root string) {
			if err := os.Link(abs(root, headsRel), abs(root, "other.json")); err != nil {
				t.Skipf("no hard link here: %v", err)
			}
		}, "another name"},
		{"a key this build does not know", func(t *testing.T, root string) {
			plant(t, abs(root, headsRel), bytes.Replace(readFile(t, abs(root, headsRel)), []byte("{"), []byte(`{"from_a_newer_abcd":true,`), 1))
		}, "does not decode"},
		{"a tip that is no object name", func(t *testing.T, root string) {
			plantHeads(t, root, "main")
		}, "fails the schema"},
		{"a secret for a branch name", func(t *testing.T, root string) {
			plant(t, abs(root, headsRel), []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"superseded":{"`+token()+`":"`+tipA+`"}}}`))
		}, "carries a secret"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
			plantHeads(t, root, tipA)
			tc.arrange(t, root)
			file, heads := readFile(t, abs(root, checklist.FileRelPath)), readFile(t, abs(root, headsRel))

			res := checklist.Read(root)
			if res.Source != checklist.FromFile {
				t.Fatalf("the list did not read: %s (%s)", res.Source, res.Reason)
			}
			if got := res.Checklist.Items[0].DroppedHeads; len(got) != 0 {
				t.Errorf("a tips file that fails the checks answered %v", got)
			}
			for _, want := range []string{"checklist.dropped-heads.json", tc.why} {
				if !strings.Contains(res.Reason, want) {
					t.Errorf("reason %q does not say %q", res.Reason, want)
				}
			}
			assertNoEcho(t, "the reason", res.Reason, token())

			err := checklist.Update(root, keepAsItIs)
			if err == nil || !strings.Contains(err.Error(), tc.why) {
				t.Errorf("a write over it = %v, want a refusal that says %q", err, tc.why)
			}
			if !bytes.Equal(readFile(t, abs(root, headsRel)), heads) || !bytes.Equal(readFile(t, abs(root, checklist.FileRelPath)), file) {
				t.Error("the refused write changed a file")
			}
		})
	}
}

// TestTheReaderPassesOverATipsFileItMustNotRead: a tips file another account
// owns, one that is a symlink and one over the read cap each leave the list
// showing with no tip on any item, the one the list itself carries included,
// and the reason says why.
func TestTheReaderPassesOverATipsFileItMustNotRead(t *testing.T) {
	for _, tc := range []struct {
		name    string
		arrange func(t *testing.T, root string)
		why     string
	}{
		{"another account owns it", func(t *testing.T, root string) {
			heads, err := os.Lstat(abs(root, headsRel))
			if err != nil {
				t.Fatal(err)
			}
			// The tips file alone: the list beside it stays this account's.
			t.Cleanup(checklist.SwapOwnerForTest(func(fi os.FileInfo) (uint32, error) {
				if os.SameFile(fi, heads) {
					return uint32(os.Getuid()) + 1, nil
				}
				return uint32(os.Getuid()), nil
			}))
		}, "is owned by another account"},
		{"a symlink", func(t *testing.T, root string) {
			// The target would pass every check, and is inside the checkout.
			target := abs(root, headsRel) + ".target"
			if err := os.Rename(abs(root, headsRel), target); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Base(target), abs(root, headsRel)); err != nil {
				t.Skipf("no symlink here: %v", err)
			}
		}, "is not a regular file"},
		{"over the read cap", func(t *testing.T, root string) {
			// Trailing space leaves the JSON valid, so its size is all that is
			// wrong with it; the list stays under the cap.
			const limit = 4096
			t.Cleanup(checklist.SetReadCapForTest(limit))
			plant(t, abs(root, headsRel), append(readFile(t, abs(root, headsRel)), bytes.Repeat([]byte(" "), limit)...))
		}, "is larger than the 4096-byte read cap"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
			plantHeads(t, root, tipA)
			if got := tipRead(t, root); got != tipA {
				t.Fatalf("before the arrangement the reader answers %q, want %s", got, tipA)
			}
			tc.arrange(t, root)

			res := checklist.Read(root)
			if res.Source != checklist.FromFile || len(res.Checklist.Items) != 1 {
				t.Fatalf("the list did not show: %s (%s)", res.Source, res.Reason)
			}
			if got := res.Checklist.Items[0].DroppedHeads; len(got) != 0 || !res.TipsPassedOver {
				t.Errorf("tips = %v, passed over = %v; want none and true", got, res.TipsPassedOver)
			}
			if want := "checklist.dropped-heads.json are passed over, because that file " + tc.why; !strings.Contains(res.Reason, want) {
				t.Errorf("reason %q does not say %q", res.Reason, want)
			}
		})
	}
}

// TestATrackedTipsFileIsNotTheCheckoutsToSupply: a tips file git tracks came
// with the clone, as a tracked list does.
func TestATrackedTipsFileIsNotTheCheckoutsToSupply(t *testing.T) {
	repo := gittest.NewRepo(t)
	root := repo.Root()
	if err := os.MkdirAll(abs(root, checklist.TierRelPath), 0o755); err != nil {
		t.Fatal(err)
	}
	plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
	plantHeads(t, root, tipA)
	repo.Git("add", "-f", headsRel)
	res := checklist.Read(root)
	if res.Source != checklist.FromFile || len(res.Checklist.Items[0].DroppedHeads) != 0 || !strings.Contains(res.Reason, "tracked by git") {
		t.Errorf("a tracked tips file: %s, %v, %q", res.Source, res.Checklist.Items, res.Reason)
	}
	err := checklist.Update(root, keepAsItIs)
	if !errors.Is(err, checklist.ErrTracked) {
		t.Fatalf("a write over a tracked tips file = %v, want ErrTracked", err)
	}
	// The list is not what git holds, so the refusal names the file that is.
	for _, want := range []string{"checklist.dropped-heads.json", "git rm --cached"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
}

const (
	killedWriterEnv = "ABCD_CHECKLIST_KILLED_BETWEEN"
	killedStateEnv  = "ABCD_CHECKLIST_KILLED_STATE"
)

// TestKilledBetweenTheTwoFilesWriter is the writer the test below kills: it
// runs only when that test starts it.
func TestKilledBetweenTheTwoFilesWriter(t *testing.T) {
	root := os.Getenv(killedWriterEnv)
	if root == "" {
		t.Skip("runs only as the killed writer")
	}
	checklist.SetAfterDroppedHeadsForTest(func() {
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		select {}
	})
	var next checklist.Checklist
	if err := json.Unmarshal([]byte(os.Getenv(killedStateEnv)), &next); err != nil {
		t.Fatal(err)
	}
	if err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) { return next, nil }); err != nil {
		t.Fatal(err)
	}
}

// killedWriting runs a writer of next over root and requires it to die by the
// kill between the two files.
func killedWriting(t *testing.T, root string, next checklist.Checklist) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestKilledBetweenTheTwoFilesWriter$", "-test.count=1")
	cmd.Env = append(os.Environ(), killedWriterEnv+"="+root, killedStateEnv+"="+string(marshal(t, next)))
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("the writer was not killed between the two files: %v\n%s", err, out)
	}
	if ws, ok := exit.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGKILL {
		t.Fatalf("the writer was not killed between the two files: %v\n%s", err, out)
	}
}

func TestAWriterKilledBetweenTheTwoFilesNeverRetiresNorLosesByIt(t *testing.T) {
	t.Run("on a drop, the tip is written and counts for nothing yet", func(t *testing.T) {
		root := newRepo(t)
		if err := checklist.WriteForTest(root, droppedList(checklist.Working, "")); err != nil {
			t.Fatal(err)
		}
		killedWriting(t, root, droppedList(checklist.Dropped, tipA))
		if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
			t.Errorf("tips file = %q, want the tip written first", got)
		}
		if got := tipRead(t, root); got != "" {
			t.Errorf("an item not yet dropped reads with tip %q", got)
		}
		fieldFreeLists(t, root)
	})
	t.Run("on a move of the field, the tip is in both", func(t *testing.T) {
		root := newRepo(t)
		plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipA)))
		killedWriting(t, root, droppedList(checklist.Dropped, tipA))
		if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
			t.Errorf("tips file = %q, want the field's tip written before the list lost it", got)
		}
		if got := tipRead(t, root); got != tipA {
			t.Errorf("after the kill the reader answers %q, want %s", got, tipA)
		}
	})
	t.Run("on leaving dropped, the drop keeps the tip it had", func(t *testing.T) {
		root := newRepo(t)
		// The list still carries the field, at another tip than the file's.
		plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
		plantHeads(t, root, tipA)
		killedWriting(t, root, droppedList(checklist.Working, ""))
		if got := tipRead(t, root); got != tipA {
			t.Errorf("after the kill the drop holds tip %q, want the file's %s as before the write", got, tipA)
		}
	})
	// The same over a drop that stays dropped and lets the branch go
	// (iss-2612242056300798).
	for _, tc := range []struct {
		name string
		refs []string
	}{
		{"on clearing the references, the branch keeps the tip it had", nil},
		{"on naming another branch, the first keeps the tip it had", []string{"branch:feat/other"}},
		{"on respelling the branch, the first keeps the tip it had", []string{"branch:feat/Held"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			plant(t, abs(root, checklist.FileRelPath), marshal(t, droppedList(checklist.Dropped, tipB)))
			plantHeads(t, root, tipA)
			next := droppedList(checklist.Dropped, "")
			next.Items[0].OwnerRefs = tc.refs
			killedWriting(t, root, next)
			if got := tipRead(t, root); got != tipA {
				t.Errorf("after the kill the branch holds tip %q, want the file's %s, never the list's later one", got, tipA)
			}
		})
	}
}

// TestATipLeavesTheFileOnlyOnceTheListHasLetTheBranchGo: the write that takes a
// branch off a dropped item keeps its entry, which counts for nothing once the
// list lands; the next write removes it.
func TestATipLeavesTheFileOnlyOnceTheListHasLetTheBranchGo(t *testing.T) {
	for _, tc := range []struct {
		name string
		refs []string
	}{
		{"the references cleared", nil},
		{"the branch replaced by another", []string{"branch:feat/other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
				t.Fatal(err)
			}
			presentTip(t, tipB)
			if err := checklist.Update(root, asSet(false, tc.refs...)); err != nil {
				t.Fatal(err)
			}
			newly := map[string]string{}
			for _, ref := range tc.refs {
				newly[strings.TrimPrefix(ref, "branch:")] = tipB
			}
			want := map[string]string{"feat/held": tipA}
			for name, sha := range newly {
				want[name] = sha
			}
			if got := headsOnDisk(t, root)["superseded"]; !reflect.DeepEqual(got, want) {
				t.Errorf("the write that let the branch go left %v, want %v", got, want)
			}
			if got := checklist.Read(root).Checklist.Items[0].DroppedHeads["feat/held"]; got != "" {
				t.Errorf("a branch the item no longer names reads with tip %q", got)
			}
			if err := checklist.Update(root, keepAsItIs); err != nil {
				t.Fatal(err)
			}
			if got := headsOnDisk(t, root)["superseded"]; got["feat/held"] != "" || len(got) != len(newly) {
				t.Errorf("the next write left %v, want the let-go branch's entry removed", got)
			}
		})
	}
}

// TestATipIsRemovedByTheWriteAfterItsItemLeftDropped: an entry outlives the
// write that changes its item's state, because that write may die before saving
// the list, with the item still dropped. The following write deletes it.
func TestATipIsRemovedByTheWriteAfterItsItemLeftDropped(t *testing.T) {
	root := newRepo(t)
	if err := checklist.WriteForTest(root, droppedList(checklist.Dropped, tipA)); err != nil {
		t.Fatal(err)
	}
	// The change is made in place on what was read, as the verbs make it.
	leave := func(res checklist.Result) (checklist.Checklist, error) {
		res.Checklist.Items[0].State = checklist.Working
		res.Checklist.Items[0].DroppedHeads = nil
		return res.Checklist, nil
	}
	if err := checklist.Update(root, leave); err != nil {
		t.Fatal(err)
	}
	if got := headsOnDisk(t, root)["superseded"]["feat/held"]; got != tipA {
		t.Errorf("the write that left dropped holds tip %q, want it kept at %s", got, tipA)
	}
	if got := tipRead(t, root); got != "" {
		t.Errorf("an item that is not dropped reads with tip %q", got)
	}
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Fatal(err)
	}
	if got := headsOnDisk(t, root); len(got) != 0 {
		t.Errorf("the next write kept the tip: %v", got)
	}
}

// TestBranchNamesThatClashByCaseGetNoTip: to the strict decoder, keys that
// differ in capitals alone are duplicates. Writing both would produce a tips
// file that abcd could not read back, which would also block each following
// write.
func TestBranchNamesThatClashByCaseGetNoTip(t *testing.T) {
	root := newRepo(t)
	c := droppedList(checklist.Dropped, "")
	c.Items[0].OwnerRefs = []string{"branch:feat/held", "branch:feat/Held", "branch:feat/other"}
	c.Items[0].DroppedHeads = map[string]string{"feat/held": tipA, "feat/Held": tipB, "feat/other": tipA}
	if err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) { return c, nil }); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]string{"superseded": {"feat/other": tipA}}
	if got := headsOnDisk(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("tips on disk = %v, want the clashing names left out, %v", got, want)
	}
	if err := checklist.Update(root, keepAsItIs); err != nil {
		t.Errorf("a later write = %v, want it through", err)
	}
}

// TestADropRecordsNoTipForNamesThatClashByCase: what the verb answers is what
// is kept.
func TestADropRecordsNoTipForNamesThatClashByCase(t *testing.T) {
	t.Cleanup(checklist.SwapGitForTest(func(string, ...string) (string, error) { return tipA + "\n", nil }))
	it := droppedList(checklist.Dropped, "").Items[0]
	it.OwnerRefs = []string{"branch:feat/held", "branch:feat/Held", "branch:feat/other"}
	checklist.RecordDroppedHeads(context.Background(), t.TempDir(), &it, nil, true)
	if want := map[string]string{"feat/other": tipA}; !reflect.DeepEqual(it.DroppedHeads, want) {
		t.Errorf("recorded %v, want %v", it.DroppedHeads, want)
	}
}

// TestATipsFileTheReaderWouldRefuseIsNeverWritten: a write checks its encoded
// tips as a read would (size limit, strict decoding, schema) and saves nothing
// if they fail.
func TestATipsFileTheReaderWouldRefuseIsNeverWritten(t *testing.T) {
	root := newRepo(t)
	t.Cleanup(checklist.SetReadCapForTest(16))
	err := checklist.Update(root, func(checklist.Result) (checklist.Checklist, error) {
		return droppedList(checklist.Dropped, tipA), nil
	})
	if err == nil || !strings.Contains(err.Error(), "read cap") {
		t.Errorf("a write of a tips file over the read cap = %v, want a refusal that says so", err)
	}
	for _, rel := range []string{headsRel, checklist.FileRelPath, checklist.LastGoodRelPath} {
		if _, err := os.Lstat(abs(root, rel)); !os.IsNotExist(err) {
			t.Errorf("the refused write made %s: %v", rel, err)
		}
	}
}
