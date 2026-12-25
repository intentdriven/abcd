package autonomy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// livework_rides_test.go: a branch inside the commit of a running preflight
// rides that run (livework.go, markRiding). It is waiting on the run, not
// stuck. The tests are numbered as the plan of iss-2612200214065900 numbers
// them.

// rideFx is a checkout whose own branch feat/inner, holding one commit not
// pushed, is inside feat/bundle, which holds one more and is checked out in
// the fixture's own working copy. Receipts are minted here, and the fake
// forge lists no pull request.
func rideFx(t *testing.T) *fx {
	t.Helper()
	f := newFx(t)
	f.mintReceipts()
	f.branchHere("feat/inner")
	f.branchHere("feat/bundle")
	return f
}

// stackedRideFx is rideFx with inner stacked on base, a branch already pushed,
// so base owes nothing and inner is owed both its preflight, as a stacked
// branch, and its push.
func stackedRideFx(t *testing.T, base, inner, carrier string) *fx {
	t.Helper()
	f := newFx(t)
	f.mintReceipts()
	f.branchHere(base)
	f.push(base)
	f.branchHere(inner)
	f.branchHere(carrier)
	return f
}

// branchHere cuts name from the commit checked out, checks it out in the
// fixture's own copy and records one commit of its own on it.
func (f *fx) branchHere(name string) {
	f.t.Helper()
	f.git("checkout", "-q", "-b", name)
	f.commitOn(name, "work on "+name, "")
}

// markerAt plants the preflight's marker for pid, written in dir at head.
func (f *fx) markerAt(pid int, start time.Time, dir, head string) {
	f.t.Helper()
	preflight := true
	f.plant(implement.WholeRunMarker{SchemaVersion: 2, PID: pid, StartUnix: start.Unix(), Dir: dir, Head: head,
		Preflight: &preflight, Kind: implement.WholeRunKind, Began: start})
}

// preflightLive plants a preflight in dir at the commit checked out there, and
// returns a table that holds its process, and when it started.
func (f *fx) preflightLive(dir string) (*table, time.Time) {
	f.t.Helper()
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.markerAt(livePID, start, dir, f.git("-C", dir, "rev-parse", "HEAD"))
	return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}, start
}

// rideRead is readLive that also returns the away record, for Judge.
func (f *fx) rideRead(tb *table) (Owed, *Record) {
	f.t.Helper()
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.ProcTable = tb.read
	o.ProcArgs = tb.readArgs
	o.PreflightSlots = func(string) (int, error) { return implement.MaxPreflightSlots, nil }
	return f.readWith(o), o.Record
}

// wantRide holds that branch's item of kind is owed and rides carrier's run.
func wantRide(t *testing.T, o Owed, kind OwedKind, branch, carrier string, since time.Time) {
	t.Helper()
	it, ok := find(o, kind, branch)
	if !ok {
		t.Fatalf("%s %s is not owed: %s", kind, branch, describe(o))
	}
	if it.Live == nil {
		t.Fatalf("%s %s, inside %s whose preflight runs, is not marked live: %s", kind, branch, carrier, describe(o))
	}
	if want := carrier + "'s preflight, whose commit holds this branch"; it.Live.What != want {
		t.Errorf("%s %s: Live.What = %q, want %q", kind, branch, it.Live.What, want)
	}
	if d := it.Live.Since.Sub(since); d > time.Second || d < -time.Minute {
		t.Errorf("%s %s: Live.Since = %s, want the run's start %s", kind, branch, it.Live.Since, since)
	}
	if want := branch + " is inside " + carrier + ", whose preflight is queued or running: start none of its own"; it.Reason != want {
		t.Errorf("%s %s: Reason = %q, want %q", kind, branch, it.Reason, want)
	}
}

// wantNoRide holds that branch's item of kind is owed, with no live work.
func wantNoRide(t *testing.T, o Owed, kind OwedKind, branch string) OwedItem {
	t.Helper()
	it, ok := find(o, kind, branch)
	if !ok {
		t.Fatalf("%s %s is not owed: %s", kind, branch, describe(o))
	}
	if it.Live != nil {
		t.Fatalf("%s %s was marked live: %+v", kind, branch, it.Live)
	}
	if strings.Contains(it.Reason, "start none of its own") {
		t.Errorf("%s %s: Reason = %q, want no ride named", kind, branch, it.Reason)
	}
	return it
}

// thirdWake is the verdict on the third wake that reads owed unchanged.
func thirdWake(t *testing.T, rec *Record, owed Owed, now time.Time) Verdict {
	t.Helper()
	s := newSequence(t, rec, now)
	wake := StopInput{SessionCrons: crons("*/10 * * * *")}
	if v := s.stop(owed, wake); v.Row != 2 {
		t.Fatalf("the first stop is row %d, want the first block", v.Row)
	}
	s.stop(owed, wake)
	s.stop(owed, wake)
	return s.stop(owed, wake)
}

// 0: work in no running preflight stays owed. A branch inside another branch
// is not excused by that alone, and a receipt on the containing branch does
// not excuse it either: nothing says that branch will ever land.
func TestWorkInNoRunningPreflightStaysOwed(t *testing.T) {
	f := stackedRideFx(t, "feat/base", "feat/inner", "feat/bundle")
	// A run is live elsewhere, on a commit that holds none of this work, and
	// the bundle's own marker is left by a process that has ended.
	side := filepath.Join(t.TempDir(), "side")
	f.git("worktree", "add", "-q", "-b", "side/run", side, "main")
	tb, start := f.preflightLive(side)
	f.markerAt(livePID+1, start, f.root, f.head("feat/bundle"))

	owed, rec := f.rideRead(tb)
	wantNoRide(t, owed, OwedUnpushed, "feat/inner")
	wantNoRide(t, owed, OwedStacked, "feat/inner")
	if v := thirdWake(t, rec, owed, f.now); !v.Block {
		t.Errorf("with no run for the bundle, the third wake is allowed (row %d), want it refused", v.Row)
	}

	// The bundle's preflight passed and it was pushed, with no pull request.
	f.receipt(f.head("feat/bundle"))
	f.push("feat/bundle")
	owed, rec = f.rideRead(tb)
	wantNoRide(t, owed, OwedStacked, "feat/inner")
	if v := thirdWake(t, rec, owed, f.now); !v.Block {
		t.Errorf("with the bundle passed and pushed, the third wake is allowed (row %d), want it refused", v.Row)
	}
}

// 1: an unpushed branch inside a branch whose preflight runs rides that run.
func TestRidingBranchIsWaitingOnTheCarriersPreflight(t *testing.T) {
	f := rideFx(t)
	tb, start := f.preflightLive(f.root)
	wantRide(t, f.readLive(tb), OwedUnpushed, "feat/inner", "feat/bundle", start)
}

// 2: a stacked branch that needs only its preflight rides too, and with every
// capped item live a third wake is allowed.
func TestStackedRiderReleasesEveryWake(t *testing.T) {
	f := stackedRideFx(t, "feat/base", "feat/inner", "feat/bundle")
	tb, start := f.preflightLive(f.root)
	owed, rec := f.rideRead(tb)
	wantRide(t, owed, OwedStacked, "feat/inner", "feat/bundle", start)
	wantRide(t, owed, OwedUnpushed, "feat/inner", "feat/bundle", start)
	if v := thirdWake(t, rec, owed, f.now); v.Block {
		t.Errorf("the third wake is refused (row %d), want it allowed: every capped item waits on the bundle's run: %s", v.Row, describe(owed))
	}
}

// 3: a branch at the run's own commit rides it: the receipt names its head.
func TestRiderAtTheSameCommit(t *testing.T) {
	f := newFx(t)
	f.mintReceipts()
	f.branchHere("feat/inner")
	f.git("checkout", "-q", "-b", "feat/bundle")
	tb, start := f.preflightLive(f.root)
	wantRide(t, f.readLive(tb), OwedUnpushed, "feat/inner", "feat/bundle", start)
}

// 4: the carrier may be another live session's: its run covers this session's
// branch all the same, though the carrier is not owed here.
func TestRideInAPeersWorktree(t *testing.T) {
	f, wt := peerRideFx(t)
	tb, start := f.preflightLive(wt)
	owed := f.peerRead(tb, wt)
	if has(owed, OwedUnpushed, "feat/bundle") || !strings.Contains(strings.Join(owed.Notes, "\n"), "1 other live session holds work") {
		t.Fatalf("the fixture must leave feat/bundle to the peer: %s", describe(owed))
	}
	wantRide(t, owed, OwedUnpushed, "feat/inner", "feat/bundle", start)
}

// peerRideFx is a checkout whose own branch feat/inner is inside feat/bundle,
// which another live session made and has checked out in a worktree of its
// own, returned.
func peerRideFx(t *testing.T) (*fx, string) {
	t.Helper()
	f := newFx(t)
	f.mintReceipts()
	f.git("branch", "feat/inner", "main")
	f.commitOn("feat/inner", "inner work", "")
	f.own("feat/inner")
	wt := filepath.Join(t.TempDir(), "bundle")
	f.git("worktree", "add", "-q", "-b", "feat/bundle", wt, "feat/inner")
	f.commitOn("feat/bundle", "bundle work", "")
	f.recordCreated("feat/inner", sessMe)
	f.recordCreated("feat/bundle", sessPeer)
	return f, wt
}

// peerRead is ReadOwed while away as sessMe, with the peer of peerRideFx live
// in wt.
func (f *fx) peerRead(tb *table, wt string) Owed {
	f.t.Helper()
	reads := 0
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.ProcTable = tb.read
	o.SessionID = sessMe
	o.LiveSessions = liveAs(&reads,
		occupancy.Session{ID: sessMe, Checkout: f.root},
		occupancy.Session{ID: sessPeer, Checkout: wt})
	// Pinned as readLive pins it, so no full gate marks the branch.
	o.PreflightSlots = func(string) (int, error) { return implement.MaxPreflightSlots, nil }
	return f.readWith(o)
}

// 5: when the load gate is full too, the mark names the run that carries the
// branch, not only the gate.
func TestRideNamesTheCarrierNotTheGate(t *testing.T) {
	f := rideFx(t)
	tb, start := f.preflightLive(f.root)
	wantRide(t, f.readGate(tb, 1, nil), OwedUnpushed, "feat/inner", "feat/bundle", start)
}

// 6: a run that ends with no receipt for the branch leaves it owed again.
func TestRideEndsWithTheRun(t *testing.T) {
	f := rideFx(t)
	tb, _ := f.preflightLive(f.root)
	if owed := f.readLive(tb); !has(owed, OwedUnpushed, "feat/inner") {
		t.Fatalf("feat/inner is not owed while the run lives: %s", describe(owed))
	}
	delete(tb.procs, livePID)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 7: a branch whose next step is not a preflight does not ride: with its own
// receipt it can be pushed now, and where no receipts are minted no preflight
// is owed.
func TestReceiptedBranchDoesNotRide(t *testing.T) {
	f := rideFx(t)
	f.receipt(f.head("feat/inner"))
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")

	if err := os.RemoveAll(f.mintReceipts()); err != nil {
		t.Fatal(err)
	}
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 8: a stacked branch that needs more than its preflight does not ride on
// that item: its other need can be met now.
func TestStackedBranchWithAnotherNeedDoesNotRide(t *testing.T) {
	f := stackedRideFx(t, "feat/base", "feat/inner", "feat/bundle")
	f.commitOn("feat/base", "the base moves on", "")
	tb, _ := f.preflightLive(f.root)
	it := wantNoRide(t, f.readLive(tb), OwedStacked, "feat/inner")
	if !strings.Contains(it.Reason, "the merge from its base") || !strings.Contains(it.Reason, "the preflight") {
		t.Fatalf("the fixture must owe both a merge and a preflight: %q", it.Reason)
	}
}

// 9: a branch with an open pull request of its own does not ride.
func TestBranchWithAPullRequestDoesNotRide(t *testing.T) {
	f := rideFx(t)
	f.forge.prs = []fakePR{pr(7, "feat/inner", "main", "alice")}
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 10: with the listing not read, no branch is known to have no pull request.
func TestNoRideWithoutTheListing(t *testing.T) {
	f := rideFx(t)
	f.forge.err = errors.New("the forge is down")
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 11: a listing cut at its limit cannot say so either.
func TestNoRideWithATruncatedListing(t *testing.T) {
	f := rideFx(t)
	for i := 0; i < prListLimit; i++ {
		f.forge.prs = append(f.forge.prs, pr(100+i, fmt.Sprintf("other/%d", i), "main", "bob"))
	}
	tb, _ := f.preflightLive(f.root)
	owed := f.readLive(tb)
	if !strings.Contains(strings.Join(owed.Notes, "\n"), "truncated") {
		t.Fatalf("the fixture's listing must be truncated: %v", owed.Notes)
	}
	wantNoRide(t, owed, OwedUnpushed, "feat/inner")
}

// 12: a carrier the checklist dropped will not land, so it carries nothing.
func TestNoRideOnADroppedBranch(t *testing.T) {
	f := rideFx(t)
	f.writeDroppedAt(map[string]string{"feat/bundle": f.head("feat/bundle")})
	tb, _ := f.preflightLive(f.root)
	owed := f.readLive(tb)
	if has(owed, OwedUnpushed, "feat/bundle") {
		t.Fatalf("the fixture's checklist must drop feat/bundle: %s", describe(owed))
	}
	wantNoRide(t, owed, OwedUnpushed, "feat/inner")
}

// 12, again: a carrier another session made, which this checklist dropped,
// carries nothing either.
func TestNoRideOnAPeersDroppedBranch(t *testing.T) {
	f, wt := peerRideFx(t)
	f.writeDroppedAt(map[string]string{"feat/bundle": f.head("feat/bundle")})
	tb, _ := f.preflightLive(wt)
	wantNoRide(t, f.peerRead(tb, wt), OwedUnpushed, "feat/inner")
}

// 13, again: of two open pull requests from the carrier, one into another
// branch is enough, whichever the forge lists first.
func TestNoRideWhenAnyPullRequestLandsElsewhere(t *testing.T) {
	into := pr(7, "feat/bundle", "main", "alice")
	elsewhere := pr(8, "feat/bundle", "feat/inner", "alice")
	for name, prs := range map[string][]fakePR{
		"the default branch's first":  {into, elsewhere},
		"the default branch's second": {elsewhere, into},
	} {
		t.Run(name, func(t *testing.T) {
			f := rideFx(t)
			f.forge.prs = prs
			tb, _ := f.preflightLive(f.root)
			wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
		})
	}
}

// 13: a carrier whose pull request goes into the branch does not take the
// branch with it.
func TestNoRideOnABranchThatLandsElsewhere(t *testing.T) {
	f := rideFx(t)
	f.forge.prs = []fakePR{pr(7, "feat/bundle", "feat/inner", "alice")}
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 14: the default branch carries nothing: its preflight lands no branch.
func TestNoRideOnTheDefaultBranch(t *testing.T) {
	f := newFx(t)
	f.mintReceipts()
	f.git("branch", "feat/inner", "main")
	f.commitOn("feat/inner", "inner work", "")
	f.own("feat/inner")
	f.git("update-ref", "refs/heads/main", f.head("feat/inner"))
	f.commitOn("main", "more on main", "")
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 15: a run whose worktree has moved on since its marker counts for nothing,
// though the branch is inside both commits.
func TestNoRideOnceTheCarrierMovedOn(t *testing.T) {
	f := rideFx(t)
	tb, _ := f.preflightLive(f.root)
	f.commitOn("feat/bundle", "more bundle work", "")
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 16: a branch not inside the run's commit does not ride it.
func TestNoRideOutsideTheCommit(t *testing.T) {
	f := gateFx(t)
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/other")
}

// 17: only a run its process proves carries anything.
func TestNoRideOnAnUnprovedRun(t *testing.T) {
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	cases := map[string]map[int]tableProc{
		"a dead marker":             {},
		"another account's process": {livePID: {me() + 1, "abcd", start}},
	}
	for name, procs := range cases {
		t.Run(name, func(t *testing.T) {
			f := rideFx(t)
			f.markerAt(livePID, start, f.root, f.head("feat/bundle"))
			wantNoRide(t, f.readLive(&table{procs: procs}), OwedUnpushed, "feat/inner")
		})
	}
}

// 18: a branch listing git refuses marks nothing, and says so. The deadline
// half is in livework_rides_deadline_test.go.
func TestRideUnreadBranchListingMarksNothing(t *testing.T) {
	f := rideFx(t)
	inner := f.head("feat/inner")
	// The carrier's ref names a commit the store lacks: the worktree listing
	// still gives it, and git refuses --merged on it.
	missing := strings.Repeat("1", 40)
	if err := os.WriteFile(filepath.Join(f.root, ".git", "refs", "heads", "feat", "bundle"), []byte(missing+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.markerAt(livePID, start, f.root, missing)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	r := &owedReader{ctx: context.Background(), root: f.root, home: f.home, away: true, procTable: tb.read,
		receiptsMinted: true, list: listing{read: true}, defName: "main",
		slotsRead: func(string) (int, error) { return implement.MaxPreflightSlots, nil },
		items:     []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/inner", Head: inner}}}
	r.readLiveWork()
	if r.items[0].Live != nil {
		t.Fatalf("an unread branch listing marked the item: %+v", r.items[0].Live)
	}
	if !strings.Contains(strings.Join(r.notes, "\n"), "branches inside a running preflight's commit were not listed") {
		t.Errorf("no note names the unread listing: %v", r.notes)
	}
}

// 20: with no default branch known nothing carries, since the default branch
// itself could. feat/inner has an upstream it is ahead of, so it is owed with
// no default branch to judge it against.
func TestNoRideWithNoDefaultBranch(t *testing.T) {
	f := newFx(t)
	f.mintReceipts()
	f.branchHere("feat/inner")
	f.push("feat/inner")
	f.commitOn("feat/inner", "more inner work", "")
	f.branchHere("feat/bundle")
	f.git("branch", "-m", "main", "base")
	f.git("remote", "set-head", "origin", "-d")
	f.git("update-ref", "-d", "refs/remotes/origin/main")
	if d := gitutil.DefaultRefContext(context.Background(), f.root); d != "" {
		t.Fatalf("the fixture's default branch is still known: %s", d)
	}
	tb, _ := f.preflightLive(f.root)
	wantNoRide(t, f.readLive(tb), OwedUnpushed, "feat/inner")
}

// 21: a listing of the person's own pull requests alone, made where their
// forge name is not known, grants no ride: another's could say the carrier
// lands elsewhere.
func TestNoRideOnAListingOfThePersonsAlone(t *testing.T) {
	f := rideFx(t)
	if who := claim.ReaderHolderContext(context.Background(), f.root, claim.Options{Home: f.home}); who != "" {
		t.Fatalf("the fixture's person is known as %q, so the listing would be everyone's", who)
	}
	tb, _ := f.preflightLive(f.root)
	o := f.opts()
	o.Person = ""
	o.Record = f.awayRecord(false)
	o.ProcTable = tb.read
	o.PreflightSlots = func(string) (int, error) { return implement.MaxPreflightSlots, nil }
	wantNoRide(t, f.readWith(o), OwedUnpushed, "feat/inner")
}

// 22: a receipt lookup that fails grants no ride and no wait on a full gate,
// and says so once: a receipt git tracks is refused.
func TestNoRideWhenTheReceiptIsNotRead(t *testing.T) {
	f := rideFx(t)
	inner := f.head("feat/inner")
	f.receipt(inner)
	f.git("add", "-f", ".abcd/.work.local/preflight-receipts/"+inner)
	tb, _ := f.preflightLive(f.root)
	owed := f.readLive(tb)
	wantNoRide(t, owed, OwedUnpushed, "feat/inner")
	if n := strings.Count(strings.Join(owed.Notes, "\n"), "the preflight receipt of branch feat/inner was not read"); n != 1 {
		t.Errorf("the unread receipt is noted %d times, want once: %v", n, owed.Notes)
	}
	// The one live run fills an allowance of one.
	wantNoRide(t, f.readGate(tb, 1, nil), OwedUnpushed, "feat/inner")
}

// 19: with long branch names the line a refused stop prints, cut where it is,
// still says to start no preflight.
func TestRideNoteSurvivesLongNames(t *testing.T) {
	long := strings.Repeat("x", 100)
	inner := "a-inner/" + long
	f := stackedRideFx(t, "b-base/"+long, inner, "z-bundle/"+long)
	tb, _ := f.preflightLive(f.root)
	owed, rec := f.rideRead(tb)
	v := Judge(rec, owed, StopInput{}, SessionState{}, f.now)
	if !v.Block {
		t.Fatalf("the first stop with no wake is allowed (row %d)", v.Row)
	}
	if !strings.Contains(v.Reason, "Next: "+inner[:80]+" is inside ") || !strings.Contains(v.Reason, "start none of its own.") {
		t.Errorf("the refused stop's line lost the note:\n%s", v.Reason)
	}
}
