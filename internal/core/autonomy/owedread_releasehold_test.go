package autonomy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// The release the fixtures cut, and the no-reply addresses that name the
// person cutting it: quinn, another person, and pat, this checkout's own.
const (
	cutRelease = "rel-v0.18.0"
	quinnMail  = "99+quinn@users.noreply.github.com"
	patMail    = "1234+octo@users.noreply.github.com"
)

// heldFx is a checkout with three own branches, each owed a step as the
// reader stands today: feat/a's pull request #2 is behind main, which a merge
// queue guards, and nobody armed it (arm it); feat/b's pull request #3 is
// failing its checks; feat/c has a commit not pushed.
func heldFx(t *testing.T) *fx {
	t.Helper()
	f := newFx(t)
	f.forge.rules = queueRules
	for _, b := range []string{"feat/a", "feat/b", "feat/c"} {
		f.git("branch", b)
		f.commitOn(b, b+" work", "")
		f.push(b)
		f.own(b)
	}
	f.commitOn("feat/c", "feat/c more work", "")
	a := pr(2, "feat/a", "main", "alice")
	a.HeadRefOid = f.head("feat/a")
	a.MergeStateStatus = "BEHIND"
	b := pr(3, "feat/b", "main", "alice")
	b.HeadRefOid = f.head("feat/b")
	b.StatusCheckRollup = rollupFailing
	f.forge.prs = []fakePR{a, b}
	return f
}

// storeArmingFx is a checkout whose one own branch, feat/w, was cut and is
// checked out in a store worktree this copy's session made, with that
// worktree's local tier: its pull request #4 is behind main, which a merge
// queue guards, and nobody armed it. It returns the worktree's path.
func storeArmingFx(t *testing.T) (*fx, string) {
	t.Helper()
	f := newFx(t)
	f.forge.rules = queueRules
	w := f.storeAdd("w", "feat/w", f.head("main"))
	f.commitIn(w.Path, "w.txt", "w work")
	f.push("feat/w")
	if err := os.MkdirAll(filepath.Join(w.Path, ".abcd", ".work.local"), 0o700); err != nil {
		t.Fatal(err)
	}
	p := pr(4, "feat/w", "main", "alice")
	p.HeadRefOid = f.head("feat/w")
	p.MergeStateStatus = "BEHIND"
	f.forge.prs = []fakePR{p}
	return f, w.Path
}

// noForgeUser keeps a reservation from asking the forge whose account it is.
func noForgeUser(string) (string, int64, error) {
	return "", 0, errors.New("no forge in this test")
}

// cutAt is when the fixtures reserve the release: a minute before the check,
// so the hold is neither dated ahead nor lapsed.
func (f *fx) cutAt() time.Time { return f.now.UTC().Add(-time.Minute) }

// cutFrom reserves the release at at from the working copy dir as the person
// whose holder id home keeps, as a session starting a cut does, then fetches
// the reservations into this checkout, so it holds them as last fetched,
// stamped now.
func (f *fx) cutFrom(dir, home string, at time.Time) {
	f.t.Helper()
	o := claim.Options{Home: home, Now: func() time.Time { return at }, ForgeUser: noForgeUser}
	if res, err := claim.Reserve(dir, claim.Request{Record: cutRelease}, o); err != nil || res.Act != claim.ActReserved {
		f.t.Fatalf("reserving %s: %+v %v", cutRelease, res, err)
	}
	if _, err := claim.Fetch(f.root, claim.Options{Home: f.home, ForgeUser: noForgeUser}); err != nil {
		f.t.Fatalf("fetching the reservations: %v", err)
	}
}

// cutByQuinn clones origin as another person's working copy, with a home of
// their own, and cuts the release from it at cutAt. It returns quinn's holder
// id.
func (f *fx) cutByQuinn() string {
	f.t.Helper()
	return f.cutByQuinnAt(f.cutAt())
}

// cutByQuinnAt is cutByQuinn with the reservation dated at.
func (f *fx) cutByQuinnAt(at time.Time) string {
	f.t.Helper()
	dir := filepath.Join(f.t.TempDir(), "quinn")
	f.git("clone", "-q", f.origin, dir)
	f.git("-C", dir, "config", "user.name", "Quinn Example")
	f.git("-C", dir, "config", "user.email", quinnMail)
	if err := os.MkdirAll(filepath.Join(dir, ".abcd", ".work.local"), 0o700); err != nil {
		f.t.Fatal(err)
	}
	home := filepath.Join(f.t.TempDir(), "quinn-home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		f.t.Fatal(err)
	}
	f.cutFrom(dir, home, at)
	id, err := os.ReadFile(abcdhome.Path(home, "holder-id"))
	if err != nil {
		f.t.Fatalf("no holder id is kept for quinn: %v", err)
	}
	return strings.TrimSpace(string(id))
}

// cutAsPat cuts the release as pat, this checkout's person, from dir: this
// copy itself, or a worktree of it. The identity is the repository's, so
// every worktree of it shares it.
func (f *fx) cutAsPat(dir string) {
	f.t.Helper()
	f.git("config", "user.name", "Pat Example")
	f.git("config", "user.email", patMail)
	f.cutFrom(dir, f.home, f.cutAt())
}

// reservationTier is where the working copy dir keeps its reservations'
// local state: the fetch stamp and the first sightings.
func reservationTier(dir string) string {
	return filepath.Join(dir, ".abcd", ".work.local", "reservation")
}

// tierFiles is every file under the reservation tier of each of dirs, with its
// size and modification time: what a read that writes nothing leaves as it was.
func tierFiles(t *testing.T, dirs ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, d := range dirs {
		err := filepath.WalkDir(reservationTier(d), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			info, err := e.Info()
			if err != nil {
				return err
			}
			out[p] = fmt.Sprintf("%v %d %d", e.IsDir(), info.Size(), info.ModTime().UnixNano())
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// holdStall is how long a stalled git sleeps: a read that returns before
// half of it has passed was not held by that git.
const holdStall = 60 * time.Second

// gitWatched puts a git first on PATH that logs each call's argv, one line a
// call. With stall, the first call that lists the reservations as last
// fetched (an argv naming the reservations' tracking refs that is not the
// count of release reservations) signals, then sleeps for holdStall in place
// of git, and the signal calls cancel, so the check's ctx ends exactly while
// git hangs. Every other call runs the real git. calls answers the log;
// stalled, once the read is done, whether the stall came.
func gitWatched(t *testing.T, stall bool, cancel context.CancelFunc) (calls func() []string, stalled func() bool) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	bin, dir := t.TempDir(), t.TempDir()
	log, mark, fifo := filepath.Join(dir, "calls"), filepath.Join(dir, "stalled"), filepath.Join(dir, "stall")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\n"
	if stall {
		if err := syscall.Mkfifo(fifo, 0o600); err != nil {
			t.Skipf("no fifo: %v", err)
		}
		script += "case \"$*\" in\n*--count=*) ;;\n*abcd-reserved/*) if mkdir '" + mark + "' 2>/dev/null; then printf x > '" + fifo +
			"'; exec sleep " + strconv.Itoa(int(holdStall/time.Second)) + "; fi ;;\nesac\n"
	}
	script += "exec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	calls = func() []string {
		raw, _ := os.ReadFile(log)
		var out []string
		for _, l := range strings.Split(string(raw), "\n") {
			if l != "" {
				out = append(out, l)
			}
		}
		return out
	}
	if !stall {
		return calls, func() bool { return false }
	}
	came, done := false, make(chan struct{})
	go func() {
		defer close(done)
		b, _ := os.ReadFile(fifo)
		came = len(b) > 0
		cancel()
	}()
	return calls, func() bool {
		if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = w.Close()
		}
		<-done
		return came
	}
}

// wantOwed fails unless heldFx's failing checks and unpushed commit are owed,
// and, with arming, its arming as well.
func wantOwed(t *testing.T, owed Owed, arming bool) {
	t.Helper()
	if arming {
		if it, ok := find(owed, OwedBehind, "feat/a"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
			t.Errorf("the unarmed pull request behind a queue is owed its arming: %+v (%s)", it, describe(owed))
		}
	}
	if !has(owed, OwedFailing, "feat/b") {
		t.Errorf("the pull request failing its checks is owed its fixes: %s", describe(owed))
	}
	if !has(owed, OwedUnpushed, "feat/c") {
		t.Errorf("the branch with a commit not pushed is owed its push: %s", describe(owed))
	}
}

// waitNote is the reader's note naming the armings waiting on a release cut.
func waitNote(owed Owed) string {
	for _, n := range owed.Notes {
		if strings.Contains(n, "waits on the release cut") {
			return n
		}
	}
	return ""
}

// TestAnArmingTheReleaseHoldForbidsIsNotOwed (iss-2612021123210747): while a
// release another copy is cutting holds the merge, `abcd land` arms and
// queues nothing (landing's releaseHold), so the stop check owes no arming of
// an own pull request a merge queue guards: it waits on the cut, and one note
// names the release, its holder, until when, when the reservations were
// fetched and `abcd peers` to fetch them again. Everything else stays owed: a
// branch may still be pushed during a cut, its failing checks fixed, its base
// merged in and its conflicts resolved. The hold is the one land judges
// (claim.MergeHoldsContext, read from the reservations as last fetched): with
// none, and in the copy cutting the release, the arming is owed as before. A
// hold that cannot be read, or a view older than holdViewWindow, leaves the
// arming owed, said in a note.
func TestAnArmingTheReleaseHoldForbidsIsNotOwed(t *testing.T) {
	t.Run("held: the arming waits on the cut, the push and the fixes stay owed", func(t *testing.T) {
		f := heldFx(t)
		holder := f.cutByQuinn()
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/a"); ok {
			t.Errorf("an arming the release hold forbids is owed: %q (%s)", it.Reason, describe(owed))
		}
		wantOwed(t, owed, false)
		note := waitNote(owed)
		until := f.cutAt().Add(24 * time.Hour).Format(time.RFC3339)
		for _, want := range []string{"the arming of #2 (feat/a) waits", "release v0.18.0 is being cut by " + holder,
			"until " + until, "v0.18.0 is tagged", "(reservations fetched ", "abcd peers"} {
			if !strings.Contains(note, want) {
				t.Errorf("the note names the arming, the release, its holder, until when, what ends it and the view's age; %q missing: %s", want, describe(owed))
			}
		}
		if strings.Contains(note, "feat/b") || strings.Contains(note, "feat/c") {
			t.Errorf("only the arming waits on the cut: %q", note)
		}
		if n := strings.Count(strings.Join(owed.Notes, "\x00"), "waits on the release cut"); n != 1 {
			t.Errorf("the armings waiting are named in one note, named in %d: %s", n, describe(owed))
		}
	})

	t.Run("held, no merge queue: the merge-in stays owed", func(t *testing.T) {
		f := heldFx(t)
		f.forge.rules = nil
		f.cutByQuinn()
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/a"); !ok || !strings.HasSuffix(it.Reason, ": merge it in") {
			t.Errorf("a merge-in is no arming, so it stays owed under the hold: %+v (%s)", it, describe(owed))
		}
		wantOwed(t, owed, false)
		if note := waitNote(owed); note != "" {
			t.Errorf("with no arming owed nothing waits on the cut: %q", note)
		}
	})

	t.Run("no hold: owed as today", func(t *testing.T) {
		f := heldFx(t)
		owed := f.read(true)
		wantOwed(t, owed, true)
		if note := waitNote(owed); note != "" {
			t.Errorf("with no release being cut nothing waits on one: %q", note)
		}
	})

	t.Run("the copy cutting the release: owed as today", func(t *testing.T) {
		f := heldFx(t)
		f.cutAsPat(f.root)
		owed := f.read(true)
		wantOwed(t, owed, true)
		if note := waitNote(owed); note != "" {
			t.Errorf("the cutting copy lands through its own hold, so nothing of its waits: %q", note)
		}
	})

	t.Run("held, a conflict: still owed", func(t *testing.T) {
		f := heldFx(t)
		f.forge.prs[0].MergeStateStatus = "DIRTY"
		f.cutByQuinn()
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/a"); !ok || !strings.Contains(it.Reason, "conflicts with its base") {
			t.Errorf("a conflict is resolved without landing, so it stays owed under the hold: %+v (%s)", it, describe(owed))
		}
		wantOwed(t, owed, false)
	})

	t.Run("the hold not read: owed as today, and said", func(t *testing.T) {
		f := heldFx(t)
		f.cutByQuinn()
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.MergeHold = func(context.Context, string, time.Time) (claim.MergeHold, error) {
			return claim.MergeHold{}, errors.New("reading the reservations: exit status 128")
		}
		owed := f.readWith(o)
		wantOwed(t, owed, true)
		notes := strings.Join(owed.Notes, " | ")
		if !strings.Contains(notes, "the release holds as last fetched could not be read (the read failed)") ||
			!strings.Contains(notes, "#2 (feat/a) is owed as before") {
			t.Errorf("a hold that cannot be read is said, and the arming stays owed: %s", describe(owed))
		}
	})

	// The view's age, either side of holdViewWindow: the reservations were
	// fetched when the release was cut, and the check runs later.
	for _, c := range []struct {
		name  string
		later time.Duration
		owed  bool
	}{
		{"a view fetched within the bound: the arming waits", holdViewWindow - 30*time.Minute, false},
		{"a view fetched past the bound: stale, the arming owed and said", holdViewWindow + time.Hour, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := heldFx(t)
			f.cutByQuinn()
			f.now = f.now.Add(c.later)
			owed := f.read(true)
			if has(owed, OwedBehind, "feat/a") != c.owed {
				t.Errorf("%s later, the arming is owed = %v, want %v: %s", c.later, !c.owed, c.owed, describe(owed))
			}
			wantOwed(t, owed, c.owed)
			notes := strings.Join(owed.Notes, " | ")
			stale := strings.Contains(notes, "whether a release cut holds the arming of #2 (feat/a) is not read") &&
				strings.Contains(notes, "more than 2 hours ago") && strings.Contains(notes, "run abcd peers to fetch them again")
			if stale != c.owed || (waitNote(owed) != "") == c.owed {
				t.Errorf("%s later, the note says the hold is stale = %v and the arming waits = %v: %s", c.later, stale, waitNote(owed) != "", describe(owed))
			}
		})
	}

	t.Run("a branch in the worktree cutting the release: its arming stays owed", func(t *testing.T) {
		f, w := storeArmingFx(t)
		f.cutAsPat(w)
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/w"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
			t.Errorf("land run in the cutting worktree may arm its branch, so the arming stays owed: %+v (%s)", it, describe(owed))
		}
		if note := waitNote(owed); note != "" {
			t.Errorf("an arming the cutting copy may make waits on nothing: %q", note)
		}
	})

	t.Run("a branch in a store worktree another person's cut holds: it waits", func(t *testing.T) {
		f, _ := storeArmingFx(t)
		f.cutByQuinn()
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/w"); ok {
			t.Errorf("held in this copy and in its worktree, the arming is not owed: %q (%s)", it.Reason, describe(owed))
		}
		if !strings.Contains(waitNote(owed), "#4 (feat/w)") {
			t.Errorf("the arming waiting is named: %s", describe(owed))
		}
	})

	t.Run("fetched from the branch's worktree alone: the view is dated by that fetch, and the arming waits", func(t *testing.T) {
		f, w := storeArmingFx(t)
		f.cutByQuinn()
		if err := os.Remove(filepath.Join(reservationTier(f.root), "fetched-at")); err != nil {
			t.Fatal(err)
		}
		if _, err := claim.Fetch(w, claim.Options{Home: f.home, ForgeUser: noForgeUser}); err != nil {
			t.Fatalf("fetching the reservations in the worktree: %v", err)
		}
		stamped := claim.LastFetchedContext(context.Background(), w)
		if stamped.IsZero() || !claim.LastFetchedContext(context.Background(), f.root).IsZero() {
			t.Fatal("the fixture stamps the worktree's fetch alone; the test proves nothing")
		}
		owed := f.read(true)
		if it, ok := find(owed, OwedBehind, "feat/w"); ok {
			t.Errorf("land and peers run in the branch's worktree stamp the fetch there, so the hold is read: %q (%s)", it.Reason, describe(owed))
		}
		if note := waitNote(owed); !strings.Contains(note, "#4 (feat/w)") || !strings.Contains(note, "(reservations fetched "+showTime(stamped)+";") {
			t.Errorf("the note dates the view by the worktree's fetch, %s: %s", showTime(stamped), describe(owed))
		}
	})

	// The stop's reason carries each note cut at maxReasonNote, so the note
	// says when the view was fetched and how to fetch it again before the
	// hold's own words, which run long: another person's cut, and the
	// person's own cut from a sibling worktree, whose words name its path.
	for _, c := range []struct {
		name string
		cut  func(f *fx)
	}{
		{"another person's cut", func(f *fx) { f.cutByQuinn() }},
		{"the person's own cut from a sibling worktree", func(f *fx) {
			cw := f.storeAdd("cutting-the-release-from-a-worktree-with-a-long-name", "release/cut", f.head("main"))
			if err := os.MkdirAll(filepath.Join(cw.Path, ".abcd", ".work.local"), 0o700); err != nil {
				f.t.Fatal(err)
			}
			f.cutAsPat(cw.Path)
		}},
	} {
		t.Run("the stop's reason keeps the fetch time and abcd peers: "+c.name, func(t *testing.T) {
			f := heldFx(t)
			c.cut(f)
			o := f.opts()
			o.Record = f.awayRecord(false)
			owed := f.readWith(o)
			note := waitNote(owed)
			if note == "" {
				t.Fatalf("the arming waits on the cut: %s", describe(owed))
			}
			reason := owedReason(o.Record, owed, "", false)
			stamped := claim.LastFetchedContext(context.Background(), f.root)
			for _, want := range []string{"the arming of #2 (feat/a) waits on the release cut", "(reservations fetched " + showTime(stamped) + "; abcd peers fetches them again)"} {
				if !strings.Contains(reason, want) {
					t.Errorf("the stop's reason, its note cut at %d bytes from %d, keeps %q: %s", maxReasonNote, len(note), want, reason)
				}
			}
		})
	}
}

// TestTheStopCheckJudgesTheReleaseHoldBounded (iss-2612021123210747): the
// release reservations are refs anyone who can push to origin can make, so
// the stop check's judgement of the hold is bounded by what it reads, not by
// what was pushed, and writes nothing. A view too old to trust, or never
// stamped, reads no reservation at all; more than holdRefCap release
// reservations are not judged; a judgement the check's deadline ends stops
// with it, marked cut short; and no worktree's reservation tier is written,
// so a release dated ahead that the copy judged has not sighted holds nothing
// and the arming stays owed. In each the arming stays owed.
func TestTheStopCheckJudgesTheReleaseHoldBounded(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(f *fx)
		says  string
	}{
		{"a view past the bound", func(f *fx) { f.now = f.now.Add(holdViewWindow + time.Hour) }, "more than 2 hours ago"},
		{"a view never stamped", func(f *fx) {
			if err := os.Remove(filepath.Join(reservationTier(f.root), "fetched-at")); err != nil {
				f.t.Fatal(err)
			}
		}, "no fetch of the reservations is stamped here or in a worktree the branch is in"},
		{"a view stamped ahead of this clock", func(f *fx) {
			ahead := f.now.Add(time.Hour).UTC().Format(time.RFC3339) + "\n"
			if err := os.WriteFile(filepath.Join(reservationTier(f.root), "fetched-at"), []byte(ahead), 0o600); err != nil {
				f.t.Fatal(err)
			}
		}, "(one dated ahead of this clock counts as none)"},
	} {
		t.Run(c.name+": no reservation is read", func(t *testing.T) {
			f := heldFx(t)
			f.cutByQuinn()
			c.setup(f)
			calls, _ := gitWatched(t, false, nil)
			owed := f.read(true)
			wantOwed(t, owed, true)
			if !strings.Contains(strings.Join(owed.Notes, " | "), c.says) {
				t.Errorf("the note says why the hold is not read (%q): %s", c.says, describe(owed))
			}
			for _, call := range calls() {
				if strings.Contains(call, "abcd-reserved") {
					t.Errorf("a view not trusted still read the reservations: git %s", call)
				}
			}
		})
	}

	// The release reservations as last fetched, holdRefCap of them and one
	// more: quinn's cut and as many others made beside it by update-ref.
	for _, c := range []struct {
		name string
		refs int
		owed bool
	}{
		{"as many release reservations as the cap: judged, the arming waits", holdRefCap, false},
		{"one release reservation past the cap: not judged, the arming owed and said", holdRefCap + 1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := heldFx(t)
			f.cutByQuinn()
			tip := strings.TrimSpace(f.git("rev-parse", claim.TrackingPrefix+cutRelease))
			for i := 1; i < c.refs; i++ {
				f.git("update-ref", claim.TrackingPrefix+fmt.Sprintf("rel-v0.90.%d", i), tip)
			}
			owed := f.read(true)
			if has(owed, OwedBehind, "feat/a") != c.owed {
				t.Errorf("with %d release reservations, the arming is owed = %v, want %v: %s", c.refs, !c.owed, c.owed, describe(owed))
			}
			wantOwed(t, owed, c.owed)
			past := strings.Contains(strings.Join(owed.Notes, " | "),
				fmt.Sprintf("is not read: more than %d release reservations are listed as last fetched", holdRefCap))
			if past != c.owed || (waitNote(owed) != "") == c.owed {
				t.Errorf("with %d release reservations, the note says they are past the cap = %v and the arming waits = %v: %s",
					c.refs, past, waitNote(owed) != "", describe(owed))
			}
		})
	}

	t.Run("the deadline ending mid-judgement: the read stops, cut short, the arming owed", func(t *testing.T) {
		f := heldFx(t)
		f.cutByQuinn()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		_, stalled := gitWatched(t, true, cancel)
		o := f.opts()
		o.Record = f.awayRecord(false)
		start := time.Now()
		owed, err := ReadOwed(ctx, o)
		took := time.Since(start)
		if !stalled() {
			t.Fatal("the judgement never listed the reservations; the test proves nothing")
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := testtiming.CutShort.Check("the judgement a deadline ended while git hung", took, holdStall); err != nil {
			t.Errorf("%v; it stops with the deadline", err)
		}
		if !owed.Incomplete {
			t.Errorf("a judgement the deadline ended marks the reading cut short: %s", describe(owed))
		}
		if it, ok := find(owed, OwedBehind, "feat/a"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
			t.Errorf("an arming the deadline left unjudged stays owed: %+v (%s)", it, describe(owed))
		}
		if note := waitNote(owed); note != "" {
			t.Errorf("nothing waits on a hold not judged: %q", note)
		}
	})

	// quinn's cut dated an hour ahead of this clock, which a copy counts from
	// its first sighting of it: this copy's, which the fetch kept, is dropped
	// in the first case and kept in the second, where the hold holds this
	// copy and the store worktree feat/w is checked out in is judged. Neither
	// tier is written, and the worktree that keeps no sighting holds nothing.
	for _, c := range []struct {
		name  string
		drop  bool
		where string
	}{
		{"this copy keeps no sighting", true, "this copy"},
		{"the worktree keeps no sighting", false, "the worktree "},
	} {
		t.Run("a release dated ahead, "+c.name+": nothing written, the arming owed", func(t *testing.T) {
			f, w := storeArmingFx(t)
			f.cutByQuinnAt(f.now.UTC().Add(time.Hour))
			if c.drop {
				if err := os.RemoveAll(filepath.Join(reservationTier(f.root), "undated")); err != nil {
					t.Fatal(err)
				}
			}
			before := tierFiles(t, f.root, w)
			owed := f.read(true)
			after := tierFiles(t, f.root, w)
			for p, v := range after {
				if before[p] != v {
					t.Errorf("the stop check wrote %s in a reservation tier", p)
				}
			}
			for p := range before {
				if _, ok := after[p]; !ok {
					t.Errorf("the stop check removed %s from a reservation tier", p)
				}
			}
			if it, ok := find(owed, OwedBehind, "feat/w"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
				t.Errorf("a release dated ahead and not sighted holds nothing here, so the arming stays owed: %+v (%s)", it, describe(owed))
			}
			notes := strings.Join(owed.Notes, " | ")
			if !strings.Contains(notes, "the arming of #4 (feat/w) is owed as before: a release dated ahead of this clock (v0.18.0) counts only once a first sighting is kept, which abcd peers keeps and the stop check does not, and none is kept in "+c.where) {
				t.Errorf("the note names the release not counted and the copy that keeps no sighting (%q): %s", c.where, describe(owed))
			}
		})
	}
}

// TestAnUntrustedSightingsFolderJudgesNoHold (iss-2612021123210747): the
// stop check asks git once whether the folder of kept first sightings may be
// read, which is stricter than land's question of each sighting, so a file
// in that folder git tracks refuses every sighting there. A release dated
// ahead counted from its own date in place of the sighting land counts from
// could look held while land finds it lapsed, so the stop check judges no hold
// then: claim.MergeHoldsContext answers claim.ErrSightingsUntrusted, the arming
// stays owed and one note says why, while land's judgement (claim.MergeHolds)
// still holds by each sighting.
func TestAnUntrustedSightingsFolderJudgesNoHold(t *testing.T) {
	f := heldFx(t)
	f.cutByQuinnAt(f.now.UTC().Add(time.Hour))
	o := claim.Options{Home: f.home, Now: func() time.Time { return f.now }, ForgeUser: noForgeUser}
	if m, err := claim.MergeHolds(f.root, f.now, o); err != nil || !m.Held() {
		t.Fatalf("land holds by the sighting the fetch kept: %+v %v", m, err)
	}
	if m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, o); err != nil || !m.Held() {
		t.Fatalf("with the sightings' folder trusted the stop check holds as land does: %+v %v", m, err)
	}
	stray := filepath.Join(reservationTier(f.root), "undated", "stray")
	if err := os.WriteFile(stray, []byte("not a sighting\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.git("add", "-f", stray)

	if m, err := claim.MergeHolds(f.root, f.now, o); err != nil || !m.Held() {
		t.Errorf("land still holds by each sighting, the file git tracks beside them being none: %+v %v", m, err)
	}
	m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, o)
	if !errors.Is(err, claim.ErrSightingsUntrusted) || m.Held() || len(m.Ahead) > 0 {
		t.Errorf("with a file in the sightings' folder git tracks the stop check judges no hold: %+v %v", m, err)
	}
	owed := f.read(true)
	wantOwed(t, owed, true)
	if note := waitNote(owed); note != "" {
		t.Errorf("nothing waits on a hold not judged: %q", note)
	}
	const why = "the arming of #2 (feat/a) is owed as before: whether a release cut holds it is not read, since the folder of first sightings of the reservations could not be trusted (git tracks a file in it, or could not say) in this copy"
	if n := strings.Count(strings.Join(owed.Notes, "\x00"), why); n != 1 {
		t.Errorf("one note says the sightings' folder could not be trusted, said %d times: %s", n, describe(owed))
	}
}

// untrustedNote is the note saying the folder of first sightings kept at where
// ("this copy", or "the worktree " and its path) could not be trusted, for the
// armings of prs checked out there.
func untrustedNote(prs, where string) string {
	return "the arming of " + prs + " is owed as before: whether a release cut holds it is not read, since the folder of first sightings of the reservations could not be trusted (git tracks a file in it, or could not say) in " + where
}

// trackStray writes a file beside the first sightings kept in the working copy
// dir and has git track it there, in dir's own index.
func (f *fx) trackStray(dir string) {
	f.t.Helper()
	stray := filepath.Join(reservationTier(dir), "undated", "stray")
	if err := os.WriteFile(stray, []byte("not a sighting\n"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.git("-C", dir, "add", "-f", stray)
}

// TestAnUntrustedSightingsFolderInAWorktreeJudgesNoHoldThere
// (iss-2612021123210747): the hold is judged again in the worktree an armed
// branch is checked out in, and a worktree whose folder of kept first
// sightings holds a file git tracks judges no hold there, though the hold
// holds this copy: the arming of the branch checked out there stays owed, and
// one note names that worktree's folder as not trusted, not a hold that could
// not be read.
func TestAnUntrustedSightingsFolderInAWorktreeJudgesNoHoldThere(t *testing.T) {
	f, w := storeArmingFx(t)
	f.cutByQuinnAt(f.now.UTC().Add(time.Hour))
	if _, err := claim.Fetch(w, claim.Options{Home: f.home, ForgeUser: noForgeUser}); err != nil {
		t.Fatalf("fetching the reservations in the worktree: %v", err)
	}
	f.trackStray(w)
	o := claim.Options{Home: f.home, Now: func() time.Time { return f.now }, ForgeUser: noForgeUser}
	if m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, o); err != nil || !m.Held() {
		t.Fatalf("this copy's folder is trusted and its sighting kept, so the hold holds it: %+v %v", m, err)
	}
	if m, err := claim.MergeHolds(w, f.now, o); err != nil || !m.Held() {
		t.Fatalf("land run in the worktree holds by the sighting kept there: %+v %v", m, err)
	}
	if m, err := claim.MergeHoldsContext(context.Background(), w, f.now, o); !errors.Is(err, claim.ErrSightingsUntrusted) || m.Held() || len(m.Ahead) > 0 {
		t.Fatalf("with a file in the worktree's sightings' folder git tracks, the stop check judges no hold there: %+v %v", m, err)
	}
	owed := f.read(true)
	if it, ok := find(owed, OwedBehind, "feat/w"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
		t.Errorf("a worktree that judges no hold holds nothing, so the arming checked out there stays owed: %+v (%s)", it, describe(owed))
	}
	if note := waitNote(owed); note != "" {
		t.Errorf("nothing waits on a hold the worktree did not judge: %q", note)
	}
	notes := strings.Join(owed.Notes, "\x00")
	if n := strings.Count(notes, untrustedNote("#4 (feat/w)", "the worktree "+fsutil.RedactHome(w))); n != 1 {
		t.Errorf("one note says the worktree's sightings' folder could not be trusted, said %d times: %s", n, describe(owed))
	}
	if strings.Contains(notes, "could not be read for the worktree") {
		t.Errorf("a folder not trusted is said as such, not as a hold that could not be read: %s", describe(owed))
	}
}

// gitFailingListings puts a git first on PATH that, while armed, fails every
// listing of the index (ls-files), as a git that cannot read the repository
// does, and runs the real git for every other call. failed counts the
// listings it failed. Each arming and disarming replaces the script, one
// line longer while armed, so the failing git is another executable than the
// one that answered before it, as a git that stops answering is: a listing
// kept for the answering git is never the failing one's
// (gitutil.TrackedInTreeContext keys what it keeps on the git it ran).
func gitFailingListings(t *testing.T) (arm func(on bool), failed func() int) {
	t.Helper()
	return gitFailing(t, "*ls-files*", "fatal: the index could not be read")
}

// gitFailing is gitFailingListings for the calls whose argv matches the shell
// pattern match, each failing with said on stderr.
func gitFailing(t *testing.T, match, said string) (arm func(on bool), failed func() int) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	bin, dir := t.TempDir(), t.TempDir()
	mark, log := filepath.Join(dir, "armed"), filepath.Join(dir, "failed")
	script := "#!/bin/sh\ncase \"$*\" in\n" + match + ") if [ -e '" + mark + "' ]; then printf 'x\\n' >> '" + log +
		"'; echo '" + said + "' >&2; exit 128; fi ;;\nesac\nexec '" + real + "' \"$@\"\n"
	shim := filepath.Join(bin, "git")
	if err := os.WriteFile(shim, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	arm = func(on bool) {
		body := script
		if on {
			body += "# armed\n"
		}
		// Replaced, not rewritten in place: a git already running reads the
		// script it started with.
		next := filepath.Join(dir, "git.next")
		if err := os.WriteFile(next, []byte(body), 0o755); err != nil {
			t.Errorf("rewriting the failing git: %v", err)
		} else if err := os.Rename(next, shim); err != nil {
			t.Errorf("replacing the failing git: %v", err)
		}
		if on {
			if err := os.WriteFile(mark, nil, 0o600); err != nil {
				t.Errorf("arming the failing git: %v", err)
			}
			return
		}
		if err := os.Remove(mark); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("disarming the failing git: %v", err)
		}
	}
	failed = func() int {
		raw, _ := os.ReadFile(log)
		return strings.Count(string(raw), "x")
	}
	return arm, failed
}

// TestASightingsFolderGitCannotAnswerForJudgesNoHold (iss-2612021123210747):
// when git cannot say whether it tracks a file in the folder of kept first
// sightings, the stop check trusts no sighting there either, so it judges no
// hold (claim.ErrSightingsUntrusted, the refusal carrying git's failure and
// naming no path), the arming stays owed and one note says why. git fails
// only while this copy's hold is judged; this copy is unstamped and the
// branch's worktree fetched, so that judgement asks git of nothing in the
// local tier before the folder but the copy key, which it reads as none.
func TestASightingsFolderGitCannotAnswerForJudgesNoHold(t *testing.T) {
	f, w := storeArmingFx(t)
	f.cutByQuinnAt(f.now.UTC().Add(time.Hour))
	if err := os.Remove(filepath.Join(reservationTier(f.root), "fetched-at")); err != nil {
		t.Fatal(err)
	}
	if _, err := claim.Fetch(w, claim.Options{Home: f.home, ForgeUser: noForgeUser}); err != nil {
		t.Fatalf("fetching the reservations in the worktree: %v", err)
	}
	co := claim.Options{Home: f.home, Now: func() time.Time { return f.now }, ForgeUser: noForgeUser}
	if m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, co); err != nil || !m.Held() {
		t.Fatalf("with git answering, the sighting this copy keeps holds it: %+v %v", m, err)
	}
	arm, failed := gitFailingListings(t)
	arm(true)
	m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, co)
	arm(false)
	var refused *localtier.Refused
	if !errors.Is(err, claim.ErrSightingsUntrusted) || !errors.As(err, &refused) || refused.Cause == nil || len(refused.Paths) > 0 || m.Held() || len(m.Ahead) > 0 {
		t.Errorf("git unable to say whether it tracks a file in the sightings' folder, the stop check judges no hold: %+v %v", m, err)
	}
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.MergeHold = func(ctx context.Context, dir string, now time.Time) (claim.MergeHold, error) {
		if sameDir(dir, f.root) {
			arm(true)
			defer arm(false)
		}
		return claim.MergeHoldsContext(ctx, dir, now, claim.Options{Home: f.home, Now: func() time.Time { return now }})
	}
	before := failed()
	owed := f.readWith(o)
	if failed() == before {
		t.Fatal("git failed no listing while this copy's hold was judged; the test proves nothing")
	}
	if it, ok := find(owed, OwedBehind, "feat/w"); !ok || !strings.HasSuffix(it.Reason, ": arm it") {
		t.Errorf("a hold not judged holds nothing, so the arming stays owed: %+v (%s)", it, describe(owed))
	}
	if note := waitNote(owed); note != "" {
		t.Errorf("nothing waits on a hold not judged: %q", note)
	}
	if n := strings.Count(strings.Join(owed.Notes, "\x00"), untrustedNote("#4 (feat/w)", "this copy")); n != 1 {
		t.Errorf("one note says the sightings' folder could not be trusted, said %d times: %s", n, describe(owed))
	}
}

// TestALapsedReleaseBesideATrackedFileLeavesTheArmingOwed
// (iss-2612021123210747): the case the untrusted-folder rule is for. quinn's
// release is dated within the skew of this clock, but this copy first sighted
// it more than a day ago, so land counts it from that sighting and finds it
// lapsed, and arms. With a file git tracks beside that sighting the stop check
// cannot read it, and counted from its own date the release would look held,
// leaving out of the owed work an arming land makes. So the stop check judges
// no hold: the arming stays owed and one note says why.
func TestALapsedReleaseBesideATrackedFileLeavesTheArmingOwed(t *testing.T) {
	f := heldFx(t)
	f.cutByQuinn()
	tip := strings.TrimSpace(f.git("rev-parse", claim.TrackingPrefix+cutRelease))
	undated := filepath.Join(reservationTier(f.root), "undated")
	if err := os.MkdirAll(undated, 0o700); err != nil {
		t.Fatal(err)
	}
	sighted := f.now.UTC().Add(-25*time.Hour).Format(time.RFC3339) + "\n"
	if err := os.WriteFile(filepath.Join(undated, tip), []byte(sighted), 0o600); err != nil {
		t.Fatal(err)
	}
	o := claim.Options{Home: f.home, Now: func() time.Time { return f.now }, ForgeUser: noForgeUser}
	if m, err := claim.MergeHolds(f.root, f.now, o); err != nil || m.Held() || len(m.Ahead) > 0 {
		t.Fatalf("land counts the release from its sighting more than a day ago, so it has lapsed: %+v %v", m, err)
	}
	if m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, o); err != nil || m.Held() || len(m.Ahead) > 0 {
		t.Fatalf("with the sightings' folder trusted, the stop check finds the release lapsed as land does: %+v %v", m, err)
	}
	f.trackStray(f.root)

	if m, err := claim.MergeHolds(f.root, f.now, o); err != nil || m.Held() || len(m.Ahead) > 0 {
		t.Fatalf("land still reads the sighting, the file git tracks beside it being none, and finds the release lapsed: %+v %v", m, err)
	}
	if m, err := claim.MergeHoldsContext(context.Background(), f.root, f.now, o); !errors.Is(err, claim.ErrSightingsUntrusted) || m.Held() || len(m.Ahead) > 0 {
		t.Errorf("with a file in the sightings' folder git tracks, the stop check judges no hold, never one counted from the release's own date: %+v %v", m, err)
	}
	owed := f.read(true)
	wantOwed(t, owed, true)
	if note := waitNote(owed); note != "" {
		t.Errorf("an arming land makes, the release lapsed by its sighting, waits on nothing: %q", note)
	}
	if n := strings.Count(strings.Join(owed.Notes, "\x00"), untrustedNote("#2 (feat/a)", "this copy")); n != 1 {
		t.Errorf("one note says the sightings' folder could not be trusted, said %d times: %s", n, describe(owed))
	}
}

// longArmingsFx is a checkout with n own branches whose names run long, each
// with an unarmed pull request behind main, which a merge queue guards, and
// feat/c, which has a commit not pushed.
func longArmingsFx(t *testing.T, n int) *fx {
	t.Helper()
	f := newFx(t)
	f.forge.rules = queueRules
	var prs []fakePR
	for i := range n {
		b := fmt.Sprintf("feat/a-branch-name-that-runs-well-past-what-a-note-shows-%02d", i)
		f.git("branch", b)
		f.commitOn(b, b+" work", "")
		f.push(b)
		f.own(b)
		p := pr(10+i, b, "main", "alice")
		p.HeadRefOid = f.head(b)
		p.MergeStateStatus = "BEHIND"
		prs = append(prs, p)
	}
	f.git("branch", "feat/c")
	f.commitOn("feat/c", "feat/c work", "")
	f.push("feat/c")
	f.own("feat/c")
	f.commitOn("feat/c", "feat/c more work", "")
	f.forge.prs = prs
	return f
}

// TestAReleaseHoldNoteKeepsItsOwnWordsWithinTheStopsLine
// (iss-2612021123210747): the stop's reason cuts each note at maxReasonNote,
// so a release-hold note names three pull requests at most, each branch cut
// short, and says when the reservations were fetched and how to fetch them
// again within its line however many armings wait and however long their
// branches' names run.
func TestAReleaseHoldNoteKeepsItsOwnWordsWithinTheStopsLine(t *testing.T) {
	for _, c := range []struct {
		name  string
		later time.Duration
		want  string
	}{
		{"the armings wait", 0, "; abcd peers fetches them again)"},
		{"the view is stale", holdViewWindow + time.Hour, "; run abcd peers to fetch them again"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := longArmingsFx(t, 6)
			f.cutByQuinn()
			stamped := claim.LastFetchedContext(context.Background(), f.root)
			f.now = f.now.Add(c.later)
			o := f.opts()
			o.Record = f.awayRecord(false)
			owed := f.readWith(o)
			reason := owedReason(o.Record, owed, "", false)
			want := c.want
			if c.later == 0 {
				want = "(reservations fetched " + showTime(stamped) + c.want
			}
			if !strings.Contains(reason, want) {
				t.Errorf("the stop's reason keeps %q: %s", want, reason)
			}
			if !strings.Contains(reason, "...) and 3 more") {
				t.Errorf("the note names three pull requests, each branch cut short, and counts the rest: %s", reason)
			}
		})
	}
}

// TestTheStopCheckJudgesTheHoldInAFewWorktreesAtMost (iss-2612021123210747):
// each worktree an armed branch is checked out in is judged on its own, so
// the stop check judges holdWorktreeCap of them at most; an arming checked
// out in a worktree past them stays owed, said in a note.
func TestTheStopCheckJudgesTheHoldInAFewWorktreesAtMost(t *testing.T) {
	f := newFx(t)
	f.forge.rules = queueRules
	var prs []fakePR
	for i := range holdWorktreeCap + 1 {
		name := fmt.Sprintf("w%d", i)
		b := "feat/" + name
		w := f.storeAdd(name, b, f.head("main"))
		f.commitIn(w.Path, name+".txt", name+" work")
		f.push(b)
		if err := os.MkdirAll(filepath.Join(w.Path, ".abcd", ".work.local"), 0o700); err != nil {
			t.Fatal(err)
		}
		p := pr(20+i, b, "main", "alice")
		p.HeadRefOid = f.head(b)
		p.MergeStateStatus = "BEHIND"
		prs = append(prs, p)
	}
	f.forge.prs = prs
	f.cutByQuinn()
	owed := f.read(true)
	var still []OwedItem
	for i := range holdWorktreeCap + 1 {
		if it, ok := find(owed, OwedBehind, fmt.Sprintf("feat/w%d", i)); ok {
			still = append(still, it)
		}
	}
	if len(still) != 1 || !strings.HasSuffix(still[0].Reason, ": arm it") {
		t.Fatalf("the arming checked out past the %d worktrees judged stays owed, and only it: %+v (%s)", holdWorktreeCap, still, describe(owed))
	}
	want := fmt.Sprintf("whether a release cut holds the arming of #%d (%s) is not read: its branch is checked out in a worktree past the %d the stop check judges the hold in",
		still[0].PR, still[0].Branch, holdWorktreeCap)
	if !strings.Contains(strings.Join(owed.Notes, " | "), want) {
		t.Errorf("the note names the arming not judged (%q): %s", want, describe(owed))
	}
	if strings.Count(waitNote(owed), "(feat/w") != holdWorktreeCap {
		t.Errorf("the armings judged wait on the cut: %s", describe(owed))
	}
}
