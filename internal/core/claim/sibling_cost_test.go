package claim

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// Naming the worktree a reservation came from asks git about the key file of a
// worktree that holds a key being looked up, and of no other
// (iss-2612231432434120), so what a read starts does not grow with the
// worktrees. The git counted is every git started (gitOnPath): the package's
// own trace does not show the one a key file's read starts.

// shownPath is a worktree as a hold's words name it.
func shownPath(t *testing.T, dir string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return fsutil.RedactHome(real)
}

// TestNamingASiblingStartsNoGitPerWorktree: a release reserved from one
// worktree is named as that worktree by the hold (what `abcd status`, `abcd
// land` and the loop read), and the person's reservations are named so against
// the ceiling, with three worktrees beside the checkout and with twelve, and
// each read starts as many git processes with twelve as with three.
func TestNamingASiblingStartsNoGitPerWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	started := map[int]map[string][]string{}
	for _, worktrees := range []int{3, 12} {
		w := newWorld(t)
		p := w.clone("1234+octo@users.noreply.github.com", "")
		sib := p.worktree("lane-b")
		if _, err := sib.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
			t.Fatal(err)
		}
		if _, err := sib.reserve("iss-2", "b.go"); err != nil {
			t.Fatal(err)
		}
		keyedWorktrees(t, p, worktrees-1)
		if _, err := Fetch(p.dir, p.opts()); err != nil {
			t.Fatal(err)
		}
		shown := shownPath(t, sib.dir)
		started[worktrees] = map[string][]string{}

		// A git of its own on PATH for each read counted: a listing of what a
		// tree tracks is kept by the git that gave it, so a read after another
		// would start none for a worktree already asked.
		calls, _ := gitOnPath(t, 0, nil)
		holds, err := JudgedHolds(p.dir, w.clock(), p.opts())
		started[worktrees]["the hold"] = calls()
		if err != nil || len(holds) != 1 || holds[0].Sibling != shown {
			t.Fatalf("%d worktrees: holds = %+v, %v; want the one held by %s", worktrees, holds, err, shown)
		}

		snap, err := View(p.dir, w.clock())
		if err != nil {
			t.Fatal(err)
		}
		calls, _ = gitOnPath(t, 0, nil)
		c, ok := CeilingFor(p.dir, &snap, p.opts())
		started[worktrees]["the ceiling"] = calls()
		if want := []SiblingLive{{Name: "lane-b", Live: 1}}; !ok || !reflect.DeepEqual(c.Siblings, want) {
			t.Fatalf("%d worktrees: the ceiling = %+v, %v; want its siblings %+v", worktrees, c, ok, want)
		}

		v, err := ReadStatus(context.Background(), p.dir, w.clock(), p.opts())
		if err != nil || len(v.Holds) != 1 || v.Holds[0].Sibling != shown {
			t.Fatalf("%d worktrees: the status holds = %+v, %v; want the one held by %s", worktrees, v.Holds, err, shown)
		}
	}
	for read, few := range started[3] {
		if many := started[12][read]; len(many) != len(few) {
			t.Errorf("reading %s starts %d git processes with 3 worktrees and %d with 12:\n%s",
				read, len(few), len(many), strings.Join(many, "\n"))
		}
	}
}

// TestOnlyAWorktreeWhoseKeyGitDoesNotTrackIsNamed: two worktrees keeping one key,
// a copied worktree, are both named; once git tracks the key file in one of
// them its key came with a commit, so that one is not named, though the key in
// it still matches; and with git tracking both, the copy is named as on another
// computer, as one no worktree here holds is.
func TestOnlyAWorktreeWhoseKeyGitDoesNotTrackIsNamed(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	b, c := p.worktree("lane-b"), p.worktree("lane-c")
	if _, err := b.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.reserve("iss-2", "b.go"); err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(filepath.Join(b.dir, filepath.FromSlash(copyKeyRel)))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(c.dir, filepath.FromSlash(stateRelDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.dir, filepath.FromSlash(copyKeyRel)), key, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(p.dir, p.opts()); err != nil {
		t.Fatal(err)
	}
	// named is the hold's sibling and the name iss-2 is shown with.
	named := func() (hold, row string) {
		t.Helper()
		holds, err := JudgedHolds(p.dir, w.clock(), p.opts())
		if err != nil || len(holds) != 1 {
			t.Fatalf("holds = %+v, %v; want one", holds, err)
		}
		snap, err := View(p.dir, w.clock())
		if err != nil {
			t.Fatal(err)
		}
		snap.NameSiblings(p.dir, ReaderSelf(p.dir, p.opts()))
		for _, r := range snap.Reservations {
			if r.Record == "iss-2" {
				row = r.Sibling
			}
		}
		return holds[0].Sibling, row
	}
	shownB, shownC := shownPath(t, b.dir), shownPath(t, c.dir)
	hold, row := named()
	for _, want := range []string{shownB, shownC, " or "} {
		if !strings.Contains(hold, want) {
			t.Errorf("one key in two worktrees: the hold names %q; want %q in it", hold, want)
		}
	}
	for _, want := range []string{"lane-b", "lane-c", " or "} {
		if !strings.Contains(row, want) {
			t.Errorf("one key in two worktrees: iss-2 is shown from %q; want %q in it", row, want)
		}
	}

	c.git("add", "-f", "--", copyKeyRel)
	if hold, row := named(); hold != shownB || row != "lane-b" {
		t.Errorf("git tracks lane-c's key: the hold names %q and iss-2 %q; want lane-b alone (%q)", hold, row, shownB)
	}

	b.git("add", "-f", "--", copyKeyRel)
	if hold, row := named(); hold != "" || row != "" {
		t.Errorf("git tracks both keys: the hold names %q and iss-2 %q; want neither", hold, row)
	}
}

// TestThePromptShowsTheHoldAndStartsNoGitPerKeyedWorktree: the prompt's block
// shows a release being cut from another worktree of the person's, with that
// worktree the only one keeping a key and with eight more keeping one, and its
// read starts as many git processes in both.
func TestThePromptShowsTheHoldAndStartsNoGitPerKeyedWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	started := map[int][]string{}
	for _, others := range []int{0, 8} {
		w := newWorld(t)
		p := w.clone("1234+octo@users.noreply.github.com", "")
		sib := p.worktree("lane-b")
		if _, err := sib.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
			t.Fatal(err)
		}
		keyedWorktrees(t, p, others)
		if _, err := Fetch(p.dir, p.opts()); err != nil {
			t.Fatal(err)
		}
		stretchPromptBudget(t)
		calls, _ := gitOnPath(t, 0, nil)
		n, err := PromptNotes(context.Background(), p.dir, w.clock(), p.opts())
		started[others] = calls()
		if err != nil || !strings.Contains(n.Text, "release v0.16.0 being cut by") {
			t.Fatalf("%d more keyed worktrees: the block %q, %v; want it to show the hold", others, n.Text, err)
		}
	}
	if len(started[8]) != len(started[0]) {
		t.Errorf("the prompt starts %d git processes with one keyed worktree and %d with nine:\n%s",
			len(started[0]), len(started[8]), strings.Join(started[8], "\n"))
	}
}

// TestTheHeartbeatStartsNoGitPerKeyedWorktree: a pass over two reservations
// held from two worktrees, one lapsed and one due for renewal, names each
// worktree, renews the due one and starts as many git processes with nine
// other keyed worktrees as with one.
func TestTheHeartbeatStartsNoGitPerKeyedWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	started := map[int][]string{}
	for _, others := range []int{1, 9} {
		w := newWorld(t)
		p := w.clone("1234+octo@users.noreply.github.com", "")
		a, b := p.worktree("lane-a"), p.worktree("lane-b")
		a.git("checkout", "-q", "-b", "lane-a")
		b.git("checkout", "-q", "-b", "lane-b")
		if _, err := a.reserve("iss-1", "a.go"); err != nil {
			t.Fatal(err)
		}
		w.set(t0.Add(90 * time.Minute))
		if _, err := b.reserve("iss-2", "b.go"); err != nil {
			t.Fatal(err)
		}
		keyedWorktrees(t, p, others)
		w.set(t0.Add(170 * time.Minute))

		var asked []string
		calls, _ := gitOnPath(t, 0, nil)
		held, err := RenewHeld(p.dir, liveOn(&asked, "lane-a", "lane-b"), p.opts())
		started[others] = calls()
		if err != nil || len(held) != 2 {
			t.Fatalf("%d other worktrees: held = %+v, %v; want iss-1 and iss-2", others, held, err)
		}
		lapsed, due := held[0], held[1]
		if lapsed.Record != "iss-1" || lapsed.State != StateExpired || lapsed.Renewed || lapsed.Err != nil {
			t.Errorf("%d other worktrees: %+v; want iss-1 listed lapsed and left", others, lapsed)
		}
		if due.Record != "iss-2" || !due.Renewed || due.Err != nil {
			t.Errorf("%d other worktrees: %+v; want iss-2 renewed", others, due)
		}
		for _, c := range []struct{ got, dir string }{{lapsed.HeldFrom, a.dir}, {due.HeldFrom, b.dir}} {
			if want := "your worktree " + shownPath(t, c.dir) + " on this machine"; c.got != want {
				t.Errorf("%d other worktrees: held from %q; want %q", others, c.got, want)
			}
		}
	}
	if len(started[9]) != len(started[1]) {
		t.Errorf("the pass starts %d git processes with 1 other keyed worktree and %d with 9:\n%s",
			len(started[1]), len(started[9]), strings.Join(started[9], "\n"))
	}
}
