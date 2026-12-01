package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// TestABranchRecutInAStoreWorktreeThisCopyMadeIsOwn is the detector of
// iss-2612011425290581: this session's worktree store add verb made a
// worktree for feat/first, and feat/recut was later cut inside that worktree
// from feat/first's tip and is checked out there now, while feat/first went on
// with a commit of its own. feat/merger, in a worktree of its own, merged
// feat/recut. The re-cut is this copy's as the worktree is, so the merger is
// stacked on it while it is open, never on feat/first, whose merge would bring
// nothing the merger needs; once the re-cut is in the default branch the
// merger is stacked on nothing. With a live peer in the repository the re-cut,
// recorded with no session, is still left out of this session's owed work as
// before, and still serves as the merger's base.
func TestABranchRecutInAStoreWorktreeThisCopyMadeIsOwn(t *testing.T) {
	f := newFx(t)
	f.mintReceipts()
	run := func(dir string, args ...string) (string, error) {
		return f.git(append([]string{"-C", dir}, args...)...), nil
	}
	added, err := worktree.Add(f.root, worktree.AddOptions{Name: "first", Branch: "feat/first", Base: f.head("main"), Git: run})
	if err != nil {
		t.Fatal(err)
	}
	if err := RecordAdded(f.root, "feat/first", true, Options{Home: f.home, SessionID: sessMe}); err != nil {
		t.Fatal(err)
	}
	commitIn := func(dir, file, msg string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(msg+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		f.git("-C", dir, "add", file)
		f.git("-C", dir, "commit", "-q", "-m", msg)
	}
	commitIn(added.Path, "first.txt", "first work")
	f.git("-C", added.Path, "switch", "-q", "-c", "feat/recut")
	commitIn(added.Path, "recut.txt", "recut work")
	f.commitOn("feat/first", "first moves on", "")
	merger := f.worktreeWith("feat/merger")
	f.recordCreated("feat/merger", sessMe)
	f.git("-C", merger, "merge", "-q", "--no-ff", "--no-edit", "feat/recut")

	read := func(live ...occupancy.Session) Owed {
		t.Helper()
		reads := 0
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.SessionID = sessMe
		o.LiveSessions = liveAs(&reads, live...)
		return f.readWith(o)
	}
	me := occupancy.Session{ID: sessMe, Checkout: f.root}
	peer := occupancy.Session{ID: sessPeer, Checkout: f.root}

	for _, c := range []struct {
		name string
		live []occupancy.Session
	}{{"alone", []occupancy.Session{me}}, {"beside a peer", []occupancy.Session{me, peer}}} {
		owed := read(c.live...)
		it, ok := find(owed, OwedStacked, "feat/merger")
		if !ok || !strings.Contains(it.Reason, "feat/merger is stacked on feat/recut,") {
			t.Fatalf("%s: feat/merger merged feat/recut, so it is stacked on it: %q\n%s", c.name, it.Reason, describe(owed))
		}
		if strings.Contains(it.Reason, "feat/first") {
			t.Fatalf("%s: feat/merger is never stacked on feat/first, which feat/recut was cut from: %s", c.name, describe(owed))
		}
	}
	beside := read(me, peer)
	for _, it := range beside.Items {
		if it.Branch == "feat/recut" {
			t.Errorf("a branch in a store worktree with no session recorded stays left out beside a live peer: %s", describe(beside))
		}
	}

	f.git("push", "-q", "origin", "feat/recut:main")
	f.git("fetch", "-q", "origin")
	landed := read(me)
	if has(landed, OwedStacked, "feat/merger") {
		t.Fatalf("with feat/recut in the default branch, feat/merger is stacked on nothing: %s", describe(landed))
	}
	for _, n := range landed.Notes {
		if strings.Contains(n, "feat/merger is waiting on its base") {
			t.Fatalf("with feat/recut in the default branch, feat/merger waits on no base: %s", describe(landed))
		}
	}
}
