package claim

import (
	"context"
	"os"
	"os/exec"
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

// TestNamingASiblingStartsNoGitPerWorktree: two releases reserved from two
// worktrees are each named as their own worktree by their hold (what `abcd
// status`, `abcd land` and the loop read), and the person's reservations are
// named so against the ceiling, with four worktrees beside the checkout and
// with twelve, and each read starts as many git processes with twelve as with
// four.
func TestNamingASiblingStartsNoGitPerWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	started := map[int]map[string][]string{}
	for _, worktrees := range []int{4, 12} {
		w := newWorld(t)
		p := w.clone("1234+octo@users.noreply.github.com", "")
		sib := p.worktree("lane-b")
		if _, err := sib.do(Request{Record: "rel-v0.16.0", Lease: time.Hour}); err != nil {
			t.Fatal(err)
		}
		if _, err := sib.reserve("iss-2", "b.go"); err != nil {
			t.Fatal(err)
		}
		// The verb refuses a second release while one is being cut, so the
		// second is written on origin as a cut that raced the first would
		// stand: the first's message, with lane-c's copy key.
		other := p.worktree("lane-c")
		first, err := CopyKey(sib.dir)
		if err != nil {
			t.Fatal(err)
		}
		second, err := CopyKey(other.dir)
		if err != nil {
			t.Fatal(err)
		}
		msg := w.remoteMessage(w.remoteTip("rel-v0.16.0"))
		w.pushHostile("rel-v0.17.0", strings.ReplaceAll(strings.ReplaceAll(msg, "0.16.0", "0.17.0"), first, second), t0)
		keyedWorktrees(t, p, worktrees-2)
		if _, err := Fetch(p.dir, p.opts()); err != nil {
			t.Fatal(err)
		}
		shown := map[string]string{"rel-v0.16.0": shownPath(t, sib.dir), "rel-v0.17.0": shownPath(t, other.dir)}
		// eachNamed is whether holds are the two releases, each named as the
		// worktree that cuts it.
		eachNamed := func(holds []Hold) bool {
			got := map[string]string{}
			for _, h := range holds {
				got[h.Subject] = h.Sibling
			}
			return len(holds) == 2 && reflect.DeepEqual(got, shown)
		}
		started[worktrees] = map[string][]string{}

		// A git of its own on PATH for each read counted: a listing of what a
		// tree tracks is kept by the git that gave it, so a read after another
		// would start none for a worktree already asked.
		calls, _ := gitOnPath(t, 0, nil)
		holds, err := JudgedHolds(p.dir, w.clock(), p.opts())
		started[worktrees]["the hold"] = calls()
		if err != nil || !eachNamed(holds) {
			t.Fatalf("%d worktrees: holds = %+v, %v; want them held by %v", worktrees, holds, err, shown)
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
		if err != nil || !eachNamed(v.Holds) {
			t.Fatalf("%d worktrees: the status holds = %+v, %v; want them held by %v", worktrees, v.Holds, err, shown)
		}
	}
	for read, few := range started[4] {
		if many := started[12][read]; len(many) != len(few) {
			t.Errorf("reading %s starts %d git processes with 4 worktrees and %d with 12:\n%s",
				read, len(few), len(many), strings.Join(many, "\n"))
		}
	}
}

// TestOnlyAWorktreeWhoseKeyGitDoesNotTrackIsNamed: two worktrees keeping one key,
// a copied worktree, are both named; once git tracks the key file in one of
// them its key came with a commit, so that one is not named, though the key in
// it still matches; and with git tracking both, the copy is named as on another
// computer, as one no worktree here holds is. The paths that write judge the
// same: the heartbeat's pass and a renewal from any worktree neither use the
// tracked worktree nor write its note, and with both tracked the pass leaves
// the reservation out and the renewal is refused as another copy's.
func TestOnlyAWorktreeWhoseKeyGitDoesNotTrackIsNamed(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	b, c := p.worktree("lane-b"), p.worktree("lane-c")
	b.git("checkout", "-q", "-b", "lane-b")
	c.git("checkout", "-q", "-b", "lane-c")
	if _, err := b.do(Request{Record: "rel-v0.16.0", Lease: 5 * time.Hour}); err != nil {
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

	// Half through iss-2's lease, the pass renews it for lane-b alone.
	w.set(t0.Add(70 * time.Minute))
	fromB := "your worktree " + shownB + " on this machine"
	var asked []string
	held, err := RenewHeld(p.dir, liveOn(&asked, "lane-b", "lane-c"), p.opts())
	if err != nil || len(held) != 1 || !held[0].Renewed || held[0].Err != nil || held[0].HeldFrom != fromB {
		t.Errorf("git tracks lane-c's key: the pass = %+v, %v; want iss-2 renewed for %q", held, err, fromB)
	}
	if !reflect.DeepEqual(asked, []string{"lane-b"}) {
		t.Errorf("git tracks lane-c's key: the pass asked about %v; want lane-b alone", asked)
	}
	res, err := p.do(Request{Record: "iss-2", Renew: true, AnyWorktree: true})
	if err != nil || res.HeldFrom != fromB {
		t.Errorf("git tracks lane-c's key: the renewal = %+v, %v; want it for %q", res, err, fromB)
	}
	if tip, got := w.remoteTip("iss-2"), pushedHere(b.dir, "iss-2"); got != tip {
		t.Errorf("lane-b's note of its last push = %q; want %q", got, tip)
	}
	if got := pushedHere(c.dir, "iss-2"); got != "" {
		t.Errorf("git tracks lane-c's key: a note was written there: %q", got)
	}

	b.git("add", "-f", "--", copyKeyRel)
	if hold, row := named(); hold != "" || row != "" {
		t.Errorf("git tracks both keys: the hold names %q and iss-2 %q; want neither", hold, row)
	}
	tip := w.remoteTip("iss-2")
	if held, err := RenewHeld(p.dir, liveOn(&asked, "lane-b", "lane-c"), p.opts()); err != nil || len(held) != 0 {
		t.Errorf("git tracks both keys: the pass = %+v, %v; want nothing listed", held, err)
	}
	_, err = p.do(Request{Record: "iss-2", Renew: true, AnyWorktree: true})
	notHeld(t, err, NotHeldAnotherCopy)
	if w.remoteTip("iss-2") != tip || pushedHere(c.dir, "iss-2") != "" {
		t.Error("git tracks both keys: the branch moved, or a note was written in lane-c")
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
// other keyed worktrees as with one. It lists the worktrees once for the pass,
// and once more for the renewal, which reads them afresh.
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
		listings := 0
		for _, call := range started[others] {
			if strings.Contains(call, " worktree list ") {
				listings++
			}
		}
		if listings != 2 {
			t.Errorf("%d other worktrees: the worktrees were listed %d times; want one for the pass and one for the renewal",
				others, listings)
		}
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

// failWorktreeList puts a git first on PATH that fails every `worktree list`
// and runs the real git for every other call.
func failWorktreeList(t *testing.T) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \" $* \" in *' worktree list '*) echo 'fatal: no listing' >&2; exit 128 ;; esac\n" +
		"exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestTheHeartbeatSaysWhyAHoldingWorktreeWasNotLookedFor: when the worktrees
// cannot be listed, the pass lists each reservation held from another copy
// with that reason, renews none of them, and still renews this copy's own.
func TestTheHeartbeatSaysWhyAHoldingWorktreeWasNotLookedFor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	a, b := p.worktree("lane-a"), p.worktree("lane-b")
	a.git("checkout", "-q", "-b", "lane-a")
	b.git("checkout", "-q", "-b", "lane-b")
	def := p.git("symbolic-ref", "--short", "HEAD")
	if _, err := a.reserve("iss-1", "a.go"); err != nil {
		t.Fatal(err)
	}
	w.set(t0.Add(90 * time.Minute))
	if _, err := b.reserve("iss-2", "b.go"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.reserve("iss-3", "c.go"); err != nil {
		t.Fatal(err)
	}
	w.set(t0.Add(170 * time.Minute))
	tip := w.remoteTip("iss-2")

	failWorktreeList(t)
	var asked []string
	held, err := RenewHeld(p.dir, liveOn(&asked, "lane-a", "lane-b", def), p.opts())
	if err != nil || len(held) != 3 {
		t.Fatalf("held = %+v, %v; want iss-1, iss-2 and iss-3 listed", held, err)
	}
	for i, id := range []string{"iss-1", "iss-2"} {
		h := held[i]
		if h.Record != id || h.Renewed || h.HeldFrom != "" || h.Err == nil ||
			!strings.Contains(h.Err.Error(), "worktrees could not be listed") {
			t.Errorf("%+v (%v); want %s listed, not renewed, saying the worktrees could not be listed", h, h.Err, id)
		}
	}
	if w.remoteTip("iss-2") != tip {
		t.Error("iss-2 was renewed though its worktree was not looked for")
	}
	if own := held[2]; own.Record != "iss-3" || !own.Renewed || own.Err != nil {
		t.Errorf("%+v (%v); want this copy's own iss-3 renewed", own, own.Err)
	}
}

// TestARenewalForATipNamingNoCopyListsNoWorktree: a tip whose copy is no copy
// key belongs to no worktree, so a renewal from any worktree starts no git to
// look for one.
func TestARenewalForATipNamingNoCopyListsNoWorktree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	w := newWorld(t)
	p := w.clone("1234+octo@users.noreply.github.com", "")
	for _, key := range []string{"", "no-copy-key"} {
		var j judged
		j.mine, j.Copy = true, key
		calls, _ := gitOnPath(t, 0, nil)
		act := &prepared{root: p.dir, req: Request{Renew: true, AnyWorktree: true}}
		if act.renewsForSibling(j) {
			t.Errorf("a tip naming the copy %q is renewed for a worktree", key)
		}
		if got := calls(); len(got) != 0 {
			t.Errorf("a tip naming the copy %q: %d git processes were started:\n%s", key, len(got), strings.Join(got, "\n"))
		}
	}
}
