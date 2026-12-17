package peers_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestAWorktreeInAFencedLaunchIsNamedAndItsBranchRead (itd-2610161621364075,
// criterion 2): the scan starts no git in a worktree a launch holds and reads
// none of its files. It says the worktree is in a fenced launch, reads what
// its branch commits from this repository's own store, and counts that branch
// as one a worktree has; every other peer is read as before.
func TestAWorktreeInAFencedLaunchIsNamedAndItsBranchRead(t *testing.T) {
	f := newFixture(t)
	held := f.worktree("held", "feat/held")
	f.write(held, ".abcd/work/issues/open/iss-200-committed.md", issue("iss-200", "Committed"))
	f.git(held, "add", "-A")
	f.git(held, "commit", "-q", "-m", "a record")
	f.write(held, ".abcd/work/issues/open/iss-201-on-disk.md", issue("iss-201", "On disk"))
	free := f.worktree("free", "feat/free")
	f.write(free, ".abcd/work/issues/open/iss-202-free.md", issue("iss-202", "Free"))
	gitDir, _ := gittest.HoldLane(t, held)
	starts := gittest.RecordGit(t)

	rep := f.read()
	var named, branch *peers.Peer
	for i, p := range rep.Peers {
		switch {
		case p.Branch == "feat/held" && p.Source == peers.SourceWorktree:
			named = &rep.Peers[i]
		case p.Branch == "feat/held" && p.Source == peers.SourceBranch:
			branch = &rep.Peers[i]
		}
	}
	if named == nil || named.NotRead != peers.NotReadFenced || len(named.Rows) != 0 {
		t.Fatalf("the held worktree = %+v, want it named, not read, in a fenced launch", named)
	}
	if strings.Contains(named.NotRead, gitDir) || strings.Contains(named.NotRead, f.home) {
		t.Errorf("the reason names the launch's folder: %q", named.NotRead)
	}
	if branch == nil || branch.NotRead != "" || !branch.CheckedOut() || len(branch.Rows) != 1 || branch.Rows[0].ID != "iss-200" {
		t.Fatalf("its branch = %+v, want iss-200 read from this repository's store, checked out", branch)
	}
	// What the branch commits is known, so the launch is no unknown holder that
	// would stop every other start.
	if un := rep.Unjudged(); len(un) != 0 {
		t.Errorf("Unjudged = %+v, want none", un)
	}
	if p, ok := findPeer(rep, "feat/free"); !ok || p.NotRead != "" || len(p.Rows) != 1 || p.Rows[0].ID != "iss-202" {
		t.Errorf("the worktree beside it = %+v", p)
	}
	for _, s := range gittest.StartsIn(starts(), held) {
		t.Errorf("git ran in the held worktree: %s", s)
	}
}

// TestADetachedWorktreeInAFencedLaunchIsUnjudged: with no branch there is
// nothing to read instead, so what it holds is unknown.
func TestADetachedWorktreeInAFencedLaunchIsUnjudged(t *testing.T) {
	f := newFixture(t)
	dir := filepath.Join(f.home, "wt", "bare-head")
	f.git(f.here(), "worktree", "add", "-q", "--detach", dir, "main")
	gittest.HoldLane(t, dir)
	un := f.read().Unjudged()
	if len(un) != 1 || un[0].NotRead != peers.NotReadFenced {
		t.Fatalf("Unjudged = %+v, want the detached held worktree", un)
	}
}

// TestAWorktreeWhoseGitFileCannotBeReadIsUnjudged: a launch may hold it, so no
// git is asked there, and what it holds is unknown.
func TestAWorktreeWhoseGitFileCannotBeReadIsUnjudged(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every file")
	}
	f := newFixture(t)
	shut := f.worktree("shut", "feat/shut")
	if err := os.Chmod(filepath.Join(shut, ".git"), 0); err != nil {
		t.Fatal(err)
	}
	starts := gittest.RecordGit(t)
	un := f.read().Unjudged()
	if len(un) != 1 || un[0].NotRead != peers.NotReadGitFile {
		t.Fatalf("Unjudged = %+v, want the worktree whose .git file cannot be read", un)
	}
	for _, s := range gittest.StartsIn(starts(), shut) {
		t.Errorf("git ran there: %s", s)
	}
}

// TestHeldUnderCountsTheWorktreesInAFencedLaunch: the board's one scan counts
// them apart, and none of them as spent, merged branch or not.
func TestHeldUnderCountsTheWorktreesInAFencedLaunch(t *testing.T) {
	f := newFixture(t)
	gittest.HoldLane(t, f.worktree("merged", "feat/merged"))
	f.worktree("spent", "feat/spent")
	rep, err := peers.Scan(f.here())
	if err != nil {
		t.Fatal(err)
	}
	if held, spent, fenced := rep.HeldUnder(filepath.Join(f.home, "wt")); held != 2 || spent != 1 || fenced != 1 {
		t.Errorf("HeldUnder = %d held, %d spent, %d fenced; want 2, 1 and 1", held, spent, fenced)
	}
}

// TestAScanFromAFencedLaunchSaysSo: a checkout that is itself held cannot be
// read from outside the fence, and the error says why.
func TestAScanFromAFencedLaunchSaysSo(t *testing.T) {
	f := newFixture(t)
	held := f.worktree("held", "feat/held")
	gittest.HoldLane(t, held)
	if _, err := peers.Read(held); err == nil || !strings.Contains(err.Error(), "fenced launch") {
		t.Fatalf("Read from a held worktree = %v", err)
	}
}
