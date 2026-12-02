package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/occupancy"
)

// storeAdd makes a worktree called name in this repository's lane of the
// machine-scoped store through the store's own add verb, on a new branch cut
// from base, and records the branch as the verb's caller does, with this
// session as its creator.
func (f *fx) storeAdd(name, branch, base string) worktree.Added {
	f.t.Helper()
	run := func(dir string, args ...string) (string, error) {
		return f.git(append([]string{"-C", dir}, args...)...), nil
	}
	added, err := worktree.Add(f.root, worktree.AddOptions{Name: name, Branch: branch, Base: base, Git: run})
	if err != nil {
		f.t.Fatal(err)
	}
	if err := RecordAdded(f.root, branch, true, Options{Home: f.home, SessionID: sessMe}); err != nil {
		f.t.Fatal(err)
	}
	return added
}

// commitIn commits one new file in the worktree at dir.
func (f *fx) commitIn(dir, file, msg string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(msg+"\n"), 0o644); err != nil {
		f.t.Fatal(err)
	}
	f.git("-C", dir, "add", file)
	f.git("-C", dir, "commit", "-q", "-m", msg)
}

// readAs is ReadOwed while away, as this session, with live as the live
// sessions.
func (f *fx) readAs(live ...occupancy.Session) Owed {
	f.t.Helper()
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads, live...)
	return f.readWith(o)
}

// recutFx is the shape of iss-2612011425290581, with receipts minted: the
// store's add verb made a worktree for feat/first, which holds a commit;
// feat/recut was cut inside that worktree from feat/first's tip, holds a
// commit and is checked out there now, so feat/first is checked out nowhere;
// with moveOn, feat/first then gains a commit feat/recut lacks. feat/merger,
// in a worktree of its own and recorded, merged feat/recut.
func recutFx(t *testing.T, moveOn bool) (*fx, worktree.Added) {
	t.Helper()
	f := newFx(t)
	f.mintReceipts()
	first := f.storeAdd("first", "feat/first", f.head("main"))
	f.commitIn(first.Path, "first.txt", "first work")
	f.git("-C", first.Path, "switch", "-q", "-c", "feat/recut")
	f.commitIn(first.Path, "recut.txt", "recut work")
	if moveOn {
		f.commitOn("feat/first", "first moves on", "")
	}
	merger := f.worktreeWith("feat/merger")
	f.recordCreated("feat/merger", sessMe)
	f.git("-C", merger, "merge", "-q", "--no-ff", "--no-edit", "feat/recut")
	return f, first
}

// stackedOn reports whether owed holds branch as stacked on base, with the
// reason, for a failure message.
func stackedOn(owed Owed, branch, base string) (bool, string) {
	it, ok := find(owed, OwedStacked, branch)
	if !ok {
		return false, ""
	}
	return strings.Contains(it.Reason, branch+" is stacked on "+base+","), it.Reason
}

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
	f, _ := recutFx(t, true)
	me := occupancy.Session{ID: sessMe, Checkout: f.root}
	peer := occupancy.Session{ID: sessPeer, Checkout: f.root}

	for _, c := range []struct {
		name string
		live []occupancy.Session
	}{{"alone", []occupancy.Session{me}}, {"beside a peer", []occupancy.Session{me, peer}}} {
		owed := f.readAs(c.live...)
		if on, reason := stackedOn(owed, "feat/merger", "feat/recut"); !on {
			t.Fatalf("%s: feat/merger merged feat/recut, so it is stacked on it: %q\n%s", c.name, reason, describe(owed))
		}
		if it, _ := find(owed, OwedStacked, "feat/merger"); strings.Contains(it.Reason, "feat/first") {
			t.Fatalf("%s: feat/merger is never stacked on feat/first, which feat/recut was cut from: %s", c.name, describe(owed))
		}
	}
	beside := f.readAs(me, peer)
	for _, it := range beside.Items {
		if it.Branch == "feat/recut" {
			t.Errorf("a branch in a store worktree with no session recorded stays left out beside a live peer: %s", describe(beside))
		}
	}

	f.git("push", "-q", "origin", "feat/recut:main")
	f.git("fetch", "-q", "origin")
	landed := f.readAs(me)
	if has(landed, OwedStacked, "feat/merger") {
		t.Fatalf("with feat/recut in the default branch, feat/merger is stacked on nothing: %s", describe(landed))
	}
	for _, n := range landed.Notes {
		if strings.Contains(n, "feat/merger is waiting on its base") {
			t.Fatalf("with feat/recut in the default branch, feat/merger waits on no base: %s", describe(landed))
		}
	}
}

// TestARecutSupersedesTheBranchItWasCutFrom (iss-2612011425290581): the branch
// a store worktree was added on, checked out in no worktree now that a branch
// re-cut from it is checked out there, is superseded by the re-cut for
// stacking. The re-cut is never read as stacked on it, whether or not it went
// on with a commit the re-cut lacks after the cut, and a branch that merged
// the re-cut is stacked on the re-cut, never on it. Its own judgement is kept:
// its unpushed commits are still owed, for the person to retire it.
func TestARecutSupersedesTheBranchItWasCutFrom(t *testing.T) {
	for _, c := range []struct {
		name   string
		moveOn bool
	}{{"it stays", false}, {"it moved on", true}} {
		t.Run(c.name, func(t *testing.T) {
			f, _ := recutFx(t, c.moveOn)
			owed := f.readAs(occupancy.Session{ID: sessMe, Checkout: f.root})
			if it, ok := find(owed, OwedStacked, "feat/recut"); ok {
				t.Fatalf("feat/recut supersedes feat/first, so it is stacked on nothing: %q\n%s", it.Reason, describe(owed))
			}
			for _, n := range owed.Notes {
				if strings.Contains(n, "feat/recut is waiting on its base") {
					t.Fatalf("feat/recut waits on no base: %s", describe(owed))
				}
			}
			if on, reason := stackedOn(owed, "feat/merger", "feat/recut"); !on {
				t.Fatalf("feat/merger merged feat/recut, so it is stacked on it: %q\n%s", reason, describe(owed))
			}
			if !has(owed, OwedUnpushed, "feat/first") {
				t.Fatalf("feat/first keeps its own judgement: its unpushed commits are still owed: %s", describe(owed))
			}
		})
	}
}

// TestAStaleStartRecordAdmitsNothing (iss-2612011425290581): the store's
// add verb made a worktree for feat/first and recorded it; the worktree was
// removed, which leaves its start record, and a peer then made a worktree at
// the same path with a plain git command, on feat/peer cut from main, and
// committed there. feat/first's reflog set a commit of its own, so the
// rejection rests on feat/peer's history, which holds nothing feat/first's
// reflog set: the stale record proves nothing, and feat/peer is never this
// copy's own.
func TestAStaleStartRecordAdmitsNothing(t *testing.T) {
	f := newFx(t)
	first := f.storeAdd("first", "feat/first", f.head("main"))
	f.commitIn(first.Path, "first.txt", "first work")
	f.git("worktree", "remove", "--force", first.Path)
	f.git("worktree", "add", "-q", "-b", "feat/peer", first.Path, "main")
	f.commitIn(first.Path, "peer.txt", "the peer's work")
	owed := f.readAs(occupancy.Session{ID: sessMe, Checkout: f.root})
	for _, it := range owed.Items {
		if it.Branch == "feat/peer" {
			t.Fatalf("a stale start record made a peer's branch this copy's own: %s", describe(owed))
		}
	}
}

// TestAStackIsNotARecut: a branch cut from another and worked in a store
// worktree of its own, while the other stays checked out in its own, is
// stacked on it as before; so is a branch re-cut inside a store worktree from
// the branch it was added on while that branch is checked out in this copy,
// since a branch checked out anywhere is still being worked.
func TestAStackIsNotARecut(t *testing.T) {
	t.Run("in its own worktree", func(t *testing.T) {
		f := newFx(t)
		f.mintReceipts()
		base := f.storeAdd("base", "feat/base", f.head("main"))
		f.commitIn(base.Path, "base.txt", "base work")
		top := f.storeAdd("top", "feat/top", f.head("feat/base"))
		f.commitIn(top.Path, "top.txt", "top work")
		f.commitIn(base.Path, "more.txt", "base moves on")
		owed := f.readAs(occupancy.Session{ID: sessMe, Checkout: f.root})
		if on, reason := stackedOn(owed, "feat/top", "feat/base"); !on {
			t.Fatalf("feat/top was cut from feat/base, which is still worked in its worktree, so it is stacked on it: %q\n%s", reason, describe(owed))
		}
	})
	t.Run("its base checked out here", func(t *testing.T) {
		f, _ := recutFx(t, true)
		f.git("checkout", "-q", "feat/first")
		owed := f.readAs(occupancy.Session{ID: sessMe, Checkout: f.root})
		if on, reason := stackedOn(owed, "feat/recut", "feat/first"); !on {
			t.Fatalf("feat/first is checked out in this copy, so feat/recut cut from it is stacked on it: %q\n%s", reason, describe(owed))
		}
	})
}
