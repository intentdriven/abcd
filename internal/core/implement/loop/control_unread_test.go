package loop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A run's control record names the folder the run reads a stop from, the stop that marks
// it and the driver that holds it. Each test here has the read of it fail, at the open of
// the checkout's root unless the test says otherwise, and holds one reader of the record
// to what it does with a record it did not read: it refuses, waits or keeps what the run
// holds, and never goes on as it would for a run that names nothing.

// noControlRead has every read of a control record made without the run's lock fail at
// the open of its checkout's root; it returns the count of the opens it failed.
func noControlRead(t *testing.T) *int {
	t.Helper()
	return noRootOpens(t, func() bool { return true })
}

// wantUnopened fails the test unless err is the failed open of the checkout's root, as
// the read of a control record refuses it, with what the failed open said.
func wantUnopened(t *testing.T, err error, what string) {
	t.Helper()
	r, ok := AsRefusal(err)
	if !ok || !strings.Contains(r.Reason, "the checkout could not be opened to read the control record of run") || !strings.Contains(r.Reason, "too many open files") {
		t.Fatalf("%s: %v", what, err)
	}
}

// wantUnreadNote fails the test unless note says the run's control record could not be
// read, with what the failed open said.
func wantUnreadNote(t *testing.T, note, runID, what string) {
	t.Helper()
	for _, want := range []string{"the control record of run " + runID + " cannot be read, so nothing is done for it", "too many open files"} {
		if !strings.Contains(note, want) {
			t.Fatalf("%s: %q lacks %q", what, note, want)
		}
	}
}

// pinnedStop is a run that pinned the folder it started under, where the person's stop
// now stands, the account's setting gone since: only the run's control record says where
// its stop is read from.
func pinnedStop(t *testing.T) (*gittest.Repo, string, Options) {
	t.Helper()
	repo, runID, _, _, _ := deadLane(t)
	home, _ := stopWorld(t, true)
	o := Options{stopHome: home}
	if err := checkOnce(repo.Root(), runID, o); err != nil {
		t.Fatal(err)
	}
	if c := controlOf(t, repo.Root(), runID); c.Shared == nil || c.Shared.Folder == "" {
		t.Fatalf("premise: the run pinned its folder: %+v", c)
	}
	if _, err := runstop.Set(home, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(settingOf(home)); err != nil {
		t.Fatal(err)
	}
	return repo, runID, o
}

// haltedRun is a run a person's stop halted, the stop lifted since: it waits for a
// take-over, which only the mark in its control record says.
func haltedRun(t *testing.T) (*gittest.Repo, string, Options) {
	t.Helper()
	repo, runID, _, _, _ := deadLane(t)
	home, _ := stopWorld(t, false)
	markHalted(t, repo.Root(), runID, true)
	return repo, runID, Options{stopHome: home}
}

// markRun writes mark as the stop's mark of runID, leaving the run's state as it is.
func markRun(t *testing.T, repoRoot, runID string, mark RunStop) {
	t.Helper()
	if err := mutate(repoRoot, runID, func(root *os.Root, _ *State) (bool, error) {
		c, err := readControl(root, runID)
		if err != nil {
			return false, err
		}
		c.Stop = &mark
		return false, writeControl(root, runID, c)
	}); err != nil {
		t.Fatal(err)
	}
}

// TestAnUnopenedCheckoutIsNoEmptyControlRecord: the read every caller below makes. A run
// with no record yet reads as one that names nothing, and so does an id that names no
// run; a checkout whose root cannot be opened is an error that names the run and carries
// what the open said.
func TestAnUnopenedCheckoutIsNoEmptyControlRecord(t *testing.T) {
	repo, runID, _, _ := awaitingLane(t)
	if err := os.Remove(filepath.Join(repo.Root(), filepath.FromSlash(controlRel(runID)))); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if c, err := runControl(repo.Root(), runID); err != nil || c.Driver != nil || c.Stop != nil || c.Shared != nil {
		t.Fatalf("a run with no record: %+v, %v", c, err)
	}
	failed := noControlRead(t)
	c, err := runControl(repo.Root(), runID)
	wantUnopened(t, err, "the read of a record whose checkout cannot be opened")
	if !strings.Contains(err.Error(), runID) || *failed != 1 {
		t.Fatalf("the error names the run and one open failed: %v, %d", err, *failed)
	}
	if c.Driver != nil || c.Stop != nil || c.Shared != nil {
		t.Fatalf("a failed read returned a record: %+v", c)
	}
	if c, err := runControl(repo.Root(), "../"+runID); err != nil || c.Stop != nil {
		t.Fatalf("an id that names no run: %+v, %v", c, err)
	}
}

// TestAMoveIsRefusedWhenItsControlRecordWasNotRead: the check every move makes reads the
// run's stop from the folder its record pins and the mark its record carries. With the
// record not read, a stop standing in the pinned folder and a halt that waits for a
// take-over are each unseen, so the move is refused and nothing is written.
func TestAMoveIsRefusedWhenItsControlRecordWasNotRead(t *testing.T) {
	t.Run("a stop stands in the folder the run pinned", func(t *testing.T) {
		repo, runID, o := pinnedStop(t)
		noControlRead(t)
		wantUnopened(t, checkOnce(repo.Root(), runID, o), "a move under a stop its run's record places")
		if c := controlOf(t, repo.Root(), runID); c.Stop != nil {
			t.Fatalf("the refused move wrote a mark: %+v", c.Stop)
		}
	})
	t.Run("the run waits for a take-over", func(t *testing.T) {
		repo, runID, o := haltedRun(t)
		wantStopRefusal(t, checkOnce(repo.Root(), runID, o))
		noControlRead(t)
		wantUnopened(t, checkOnce(repo.Root(), runID, o), "a move of a run a stop halted")
	})
}

// TestAStepClaimsNothingWhenItsControlRecordWasNotRead: a step claims nothing under a
// stop, nor a run a stop halted. With the record that places the stop not read, the claim
// is refused and records no driver.
func TestAStepClaimsNothingWhenItsControlRecordWasNotRead(t *testing.T) {
	repo, runID, o := pinnedStop(t)
	o.Session = "session-one"
	procsOf(t, hostOne, hostOne)
	if c := controlOf(t, repo.Root(), runID); c.Driver != nil {
		t.Fatalf("premise: the run names no driver: %+v", c.Driver)
	}
	noControlRead(t)
	wantUnopened(t, ClaimDriver(repo.Root(), runID, o), "a step's claim under a stop its run's record places")
	if c := controlOf(t, repo.Root(), runID); c.Driver != nil {
		t.Fatalf("the refused claim recorded a driver: %+v", c.Driver)
	}
}

// TestATakeOverIsRefusedWhenItsControlRecordWasNotRead: nothing is taken over while a stop
// holds, which a run reads from the folder its record pins. With that record not read the
// take-over is refused before it changes anything.
func TestATakeOverIsRefusedWhenItsControlRecordWasNotRead(t *testing.T) {
	repo, runID, o := pinnedStop(t)
	procsOf(t, hostOne, hostOne)
	entries := len(entriesOf(t, repo.Root(), runID))
	noControlRead(t)
	_, err := TakeRun(repo.Root(), runID, o)
	wantUnopened(t, err, "a take-over under a stop the run's record places")
	if c := controlOf(t, repo.Root(), runID); c.Driver != nil || c.Stop != nil {
		t.Fatalf("the refused take-over changed the control record: %+v %+v", c.Driver, c.Stop)
	}
	if got := len(entriesOf(t, repo.Root(), runID)); got != entries {
		t.Fatalf("the refused take-over added %d entries to the run's record", got-entries)
	}
}

// TestADrainIsRefusedWhenARunsControlRecordWasNotRead: a drain reads each run's stop from
// the folder that run pinned. With one run's record not read, the drain's own check is
// refused, and it opens nothing on the chance that no stop stands there.
func TestADrainIsRefusedWhenARunsControlRecordWasNotRead(t *testing.T) {
	repo, _, o := pinnedStop(t)
	noControlRead(t)
	_, err := drainStop(repo.Root(), &DrainState{}, o, nil)
	wantUnopened(t, err, "a drain's check under a stop a run's record places")
}

// TestAStopMarkNoteSaysWhenTheControlRecordWasNotRead: what a run waits for is read from
// its mark, and a drain finishes a parked run only where that note is empty. A record
// that was not read is said, in each note, and is never the empty note of a run no stop
// marks; the second read a note makes says so as the first does.
func TestAStopMarkNoteSaysWhenTheControlRecordWasNotRead(t *testing.T) {
	repo, runID, o := haltedRun(t)
	if note := waitsForItsTakeOver(repo.Root(), runID, false); !strings.Contains(note, "implement resume --take "+runID) {
		t.Fatalf("premise: the run waits for its take-over: %q", note)
	}
	t.Run("what the run waits for", func(t *testing.T) {
		noControlRead(t)
		wantUnreadNote(t, waitsForItsTakeOver(repo.Root(), runID, false), runID, "what a halted run waits for")
	})
	t.Run("why nothing is done for it", func(t *testing.T) {
		noControlRead(t)
		wantUnreadNote(t, stopMarkNoteTo(repo.Root(), runID, false), runID, "the note of a marked run")
	})
	t.Run("a parked run", func(t *testing.T) {
		noControlRead(t)
		note, err := parkedStopNote(repo.Root(), runID, false, o)
		if err != nil {
			t.Fatal(err)
		}
		wantUnreadNote(t, note, runID, "the note of a parked run")
	})
	t.Run("the second read of a mark that has not settled", func(t *testing.T) {
		now := time.Now().UTC()
		markRun(t, repo.Root(), runID, RunStop{SetBy: "someone", SetAt: now, NotedAt: now, FromFile: true})
		if note := stopMarkNoteTo(repo.Root(), runID, false); !strings.Contains(note, "has not settled") {
			t.Fatalf("premise: the mark has not settled: %q", note)
		}
		opens := 0
		noRootOpens(t, func() bool { opens++; return opens > 1 })
		wantUnreadNote(t, stopMarkNoteTo(repo.Root(), runID, false), runID, "the note of a run whose mark the second read did not reach")
	})
}

// TestALaneAtLandIsNotDiscardableWhenItsControlRecordWasNotRead: a lane waiting at land on
// a reservation its run let go may be discarded only with no stop's mark standing, since a
// halted run's answer is its take-over. A record that was not read does not say no mark
// stands.
func TestALaneAtLandIsNotDiscardableWhenItsControlRecordWasNotRead(t *testing.T) {
	repo, runID, _ := haltedRun(t)
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	st.Lanes[0].Stage = StageLand
	if letGoAtLand(repo.Root(), st, st.Lanes[0]) {
		t.Fatal("premise: a halted run's lane at land waits for the take-over")
	}
	// With no mark the same lane is one its run let go at land, so the mark alone
	// is what the answer above read.
	halted := *controlOf(t, repo.Root(), runID).Stop
	if err := mutate(repo.Root(), runID, func(root *os.Root, _ *State) (bool, error) {
		c, err := readControl(root, runID)
		if err != nil {
			return false, err
		}
		c.Stop = nil
		return false, writeControl(root, runID, c)
	}); err != nil {
		t.Fatal(err)
	}
	if !letGoAtLand(repo.Root(), st, st.Lanes[0]) {
		t.Fatal("premise: with no mark standing the lane is one its run let go at land")
	}
	markRun(t, repo.Root(), runID, halted)
	noControlRead(t)
	if letGoAtLand(repo.Root(), st, st.Lanes[0]) {
		t.Fatal("a lane of a halted run reads as let go at land on a control record that was not read")
	}
}

// TestTheFenceRefusesWhenTheControlRecordWasNotRead: a run that holds no reservation is
// judged at the land fence by its stop's mark first. With the record not read, a run a
// stop halted that never reserved does not arm on the chance that no mark stands.
func TestTheFenceRefusesWhenTheControlRecordWasNotRead(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	f.toArmOnce(t)
	now := time.Now().UTC()
	markRun(t, f.repo.Root(), f.runID, RunStop{SetBy: "someone", SetAt: now, NotedAt: now, HaltedAt: &now, FromFile: true, Released: noReservationHeld})
	st, err := ReadState(f.repo.Root(), f.runID)
	if err != nil {
		t.Fatal(err)
	}
	c := Context{RepoRoot: f.repo.Root(), State: st, Now: now}
	if _, _, err := fence(c, st.Lanes[0], fenceLease, fenceQueue); err == nil || !strings.Contains(refusalReason(err), "let its reservation") {
		t.Fatalf("premise: the fence refuses a run a stop halted: %v", err)
	}
	noControlRead(t)
	_, _, err = fence(c, st.Lanes[0], fenceLease, fenceQueue)
	if r, ok := AsRefusal(err); !ok || !r.Contention || !strings.Contains(r.Reason, "cannot be read") {
		t.Fatalf("the fence does not say the control record was not read: %v", err)
	}
}

// TestAStopEndsNoRenewalWhenTheControlRecordWasNotRead: under a stop a run keeps its
// reservation renewed while a lane holds work a save could not take, which the stop's
// mark says. With the record not read the renewal is not ended, so the claim over that
// work does not lapse on a failed read.
func TestAStopEndsNoRenewalWhenTheControlRecordWasNotRead(t *testing.T) {
	repo, runID, l, _, _ := deadLane(t)
	now := time.Now().UTC().Truncate(time.Second)
	gonePastItsLease(t, repo, runID, now)
	home, _ := stopWorld(t, true)
	if _, err := runstop.Set(home, now); err != nil {
		t.Fatal(err)
	}
	stopHomeIs(t, home)
	markRun(t, repo.Root(), runID, RunStop{SetBy: "someone", SetAt: now, NotedAt: now, FromFile: true,
		Left: []StopLeft{{Lane: l.ID, Stage: StageImplement, Note: "its uncommitted work could not be saved"}}})
	st, err := ReadState(repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	if stopEndsRenewal(repo.Root(), st, now) {
		t.Fatal("premise: work a save could not take keeps the run's renewal")
	}
	failed := noControlRead(t)
	if stopEndsRenewal(repo.Root(), st, now) {
		t.Fatal("a stop ended the renewal of a run whose control record was not read")
	}
	if *failed == 0 {
		t.Fatal("the renewal read no control record")
	}
}

// directTerminal is a drive over w's checkout, not started, reading its stop from home.
func directTerminal(t *testing.T, w *terminalWorld, home string) *terminal {
	t.Helper()
	w.stop = make(chan struct{})
	w.lines, w.sleeps = nil, nil
	o := w.options(t)
	o.Options.stopHome = home
	return newTerminal(w.repo.Root(), o)
}

// TestAHaltedLaneStaysHaltedWhenItsControlRecordWasNotRead: a drain's lane passed over for
// its take-over reads as halted while its run is, and as taken over once the run's mark is
// gone. A move whose read of the record failed does not write the lane as taken over.
func TestAHaltedLaneStaysHaltedWhenItsControlRecordWasNotRead(t *testing.T) {
	w, run, home := claimInterrupted(t)
	root := w.repo.Root()
	claimLaneOutcome(t, root, run.RunID, DrainLaneHalted)
	claimNextStart(t)
	tm := directTerminal(t, w, home)
	failed := noControlRead(t)
	_, _ = Drain(root, tm.o.Options, tm.o.Drain)
	if *failed == 0 {
		t.Fatal("the move read no control record")
	}
	st, _, err := readDrain(root)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(st.Lanes, func(l DrainLane) bool { return l.RunID == run.RunID })
	if i < 0 || st.Lanes[i].Outcome != DrainLaneHalted {
		t.Fatalf("the halted lane after a move that did not read its run's control record: %+v", st.Lanes)
	}
	if c := controlOf(t, root, run.RunID); c.Stop == nil {
		t.Fatal("the run's mark is gone")
	}
}

// TestADriveReservesNothingOnAControlRecordItDidNotRead: nothing reserves while a stop's
// mark stands, and a lane whose record was not read may carry one. The drive waits and
// looks again: the lane does not go on, the run's reservation is not taken again and its
// mark stands.
func TestADriveReservesNothingOnAControlRecordItDidNotRead(t *testing.T) {
	w, run, home := claimInterrupted(t)
	root := w.repo.Root()
	claimNextStart(t)
	tm := directTerminal(t, w, home)
	failed := noControlRead(t)
	done, ended := tm.takeUp(context.Background(), run.RunID)
	if !done || ended != "" || *failed == 0 {
		t.Fatalf("a lane whose control record was not read went on: done %v, ended %q, %d opens failed\n%s", done, ended, *failed, w.said())
	}
	if !strings.Contains(w.said(), "the control record of run "+run.RunID+" cannot be read") || len(w.sleeps) == 0 {
		t.Fatalf("the drive does not wait on the record it could not read: %v\n%s", w.sleeps, w.said())
	}
	if r := reservationOf(t, root, run.Key, w.clock.t); r.State != claim.StateReleased {
		t.Fatalf("the run's reservation was taken again: %+v\n%s", r, w.said())
	}
	if c := controlOf(t, root, run.RunID); c.Stop == nil || c.Stop.HaltedAt == nil {
		t.Fatalf("the run's mark: %+v", c.Stop)
	}
}

// TestAStartNamesARunWhoseControlRecordItDidNotRead: a drive's start takes over the runs a
// stop marked that it may take. One whose record it could not read is passed over and
// named, with what the read said, and is neither taken over nor stepped.
func TestAStartNamesARunWhoseControlRecordItDidNotRead(t *testing.T) {
	w, run, home := claimInterrupted(t)
	root := w.repo.Root()
	claimNextStart(t)
	tm := directTerminal(t, w, home)
	noControlRead(t)
	ended, err := tm.takeEarlier(context.Background())
	if err != nil || ended != "" {
		t.Fatalf("the start's look at earlier runs: %q, %v", ended, err)
	}
	i := slices.IndexFunc(tm.passedOver, func(p Excluded) bool { return p.ID == run.Key })
	if i < 0 || tm.passedOver[i].Check != CheckNeedsPerson {
		t.Fatalf("the start does not name the run whose record it could not read: %+v\n%s", tm.passedOver, w.said())
	}
	wantUnreadNote(t, tm.passedOver[i].Reason, run.RunID, "why the run was passed over")
	if c := controlOf(t, root, run.RunID); c.Stop == nil || c.Stop.HaltedAt == nil {
		t.Fatalf("the run's mark: %+v", c.Stop)
	}
	if len(tm.stepped) != 0 {
		t.Fatalf("the start stepped a run whose record it could not read: %v", tm.stepped)
	}
}

// TestAMarkIsNotSettledOnAControlRecordThatWasNotRead: a mark that went with the check lets
// its run go on, and one that settled lets it be taken over. A record that was not read
// says neither: the drive says the read failed, at the read before the check and at the
// read after it.
func TestAMarkIsNotSettledOnAControlRecordThatWasNotRead(t *testing.T) {
	t.Run("before the check", func(t *testing.T) {
		w, run, home := claimInterrupted(t)
		claimNextStart(t)
		tm := directTerminal(t, w, home)
		if why, gone := tm.settleMark(run.RunID, "then"); why != "" || gone {
			t.Fatalf("premise: a settled mark is one to take over: %q, %v", why, gone)
		}
		noControlRead(t)
		why, gone := tm.settleMark(run.RunID, "then")
		if gone {
			t.Fatal("a mark on a record that was not read reads as gone")
		}
		wantUnreadNote(t, why, run.RunID, "why the mark did not settle")
	})
	t.Run("after the check", func(t *testing.T) {
		w, run, home := claimInterrupted(t)
		root := w.repo.Root()
		claimUnsettled(t, root, run.RunID)
		claimNextStart(t)
		tm := directTerminal(t, w, home)
		// Every read fails from the moment the check has settled the mark.
		failed := noRootOpens(t, func() bool {
			r, err := os.OpenRoot(root)
			if err != nil {
				return false
			}
			defer r.Close()
			c, err := readControl(r, run.RunID)
			return err == nil && c.Stop != nil && c.Stop.HaltedAt != nil
		})
		why, gone := tm.settleMark(run.RunID, "then")
		if *failed == 0 {
			t.Fatalf("premise: the check settles the mark, and the read after it fails: %q, %v\n%s", why, gone, w.said())
		}
		if gone {
			t.Fatal("a mark on a record that was not read reads as gone")
		}
		wantUnreadNote(t, why, run.RunID, "why the mark did not settle")
	})
}

// TestAHoldIsKeptWhenItsControlRecordWasNotRead is the drive's end over a run whose record
// it cannot read. A run the signal's stop could not be applied to, which another live
// driver works, keeps that driver's renewals: its hold is neither released nor left to
// lapse, whether the checkout cannot be opened or the record does not parse. A run the
// start took up is not let go either, and a run a stop's mark holds with its work keeps
// its reservation, named as kept for the read that failed. Where the drive may not push,
// the list of what it did not release names such a hold as kept for that read, never as
// a release to make by hand.
func TestAHoldIsKeptWhenItsControlRecordWasNotRead(t *testing.T) {
	plain := func(w *terminalWorld) *terminal {
		return newTerminal(w.repo.Root(), TerminalOptions{Options: Options{Now: w.clock.now}, Say: func(s string) { w.lines = append(w.lines, s) }})
	}
	unparsed := func(t *testing.T, root, runID string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(controlRel(runID))), []byte("{\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	keptUnread := func(run State) string {
		return run.Key + ": its reservation is kept, since the control record of run " + run.RunID + " could not be read"
	}
	wantKept := func(t *testing.T, w *terminalWorld, run State) {
		t.Helper()
		kept := tipOf(t, w.bare, run.Key)
		if kept.released || claim.LeftToLapse(w.repo.Root(), run.Key, kept.commit) {
			t.Fatalf("the hold of a run whose control record was not read is released, or left to lapse: %+v\n%s", kept, w.said())
		}
	}
	for name, unread := range map[string]func(*testing.T, string, string){
		"the checkout cannot be opened": func(t *testing.T, _, _ string) { noControlRead(t) },
		"the record does not parse":     unparsed,
	} {
		t.Run("a stop that could not be applied, where "+name, func(t *testing.T) {
			w, run, _ := stopUnclaimable(t, schemaVersionPrevious)
			tm := plain(w)
			tm.haltOnSignal()
			if !tm.unstoppedRun(run.RunID) {
				t.Fatalf("premise: the signal's stop could not be applied to the run:\n%s", w.said())
			}
			unread(t, w.repo.Root(), run.RunID)
			tm.letGo()
			wantKept(t, w, run)
		})
		t.Run("a run the start took up, where "+name, func(t *testing.T) {
			w, run, _ := stopUnclaimable(t, schemaVersionPrevious)
			tm := plain(w)
			unread(t, w.repo.Root(), run.RunID)
			tm.letGoTakenUp(run.RunID)
			wantKept(t, w, run)
		})
		t.Run("a run a stop's mark holds, where "+name, func(t *testing.T) {
			w, run, _ := stopKilled(t)
			now := w.clock.now()
			markRun(t, w.repo.Root(), run.RunID, RunStop{SetBy: "someone", SetAt: now, NotedAt: now, FromFile: true})
			tm := plain(w)
			tm.letGo()
			if tipOf(t, w.bare, run.Key).released {
				t.Fatalf("premise: a mark that has not settled holds the run's reservation:\n%s", w.said())
			}
			unread(t, w.repo.Root(), run.RunID)
			tm.letGo()
			wantKept(t, w, run)
			if !strings.Contains(w.said(), keptUnread(run)) {
				t.Fatalf("the drive's end does not name the hold it kept for the read that failed:\n%s", w.said())
			}
		})
		t.Run("a let-go the drive may not push, where "+name, func(t *testing.T) {
			w, run, _ := stopKilled(t)
			tm := plain(w)
			stopped := errors.New("what the drive holds is not as it should be")
			byHand := run.Key + ": its reservation was not released and"
			tm.leftHeld(stopped, w.clock.now())
			if !strings.Contains(w.said(), byHand) {
				t.Fatalf("premise: a hold the let-go would have released is named as one to release by hand:\n%s", w.said())
			}
			w.lines = nil
			unread(t, w.repo.Root(), run.RunID)
			tm.leftHeld(stopped, w.clock.now())
			wantKept(t, w, run)
			if strings.Contains(w.said(), byHand) || !strings.Contains(w.said(), keptUnread(run)) {
				t.Fatalf("the hold of a run whose control record was not read is not named as kept for that read:\n%s", w.said())
			}
		})
	}
}

// TestTheListingNamesARunWhoseControlRecordItDidNotRead: the listing takes a run's driver,
// the stop that marks it and its agents' launches from its control record. A run whose
// record does not read is named as unread, with its key and what the read said, and is
// given no account: one made without the record lists it as a run nobody drives, to take
// over. The run beside it keeps its account, whichever of the two is read first, and a
// listing asked for the unread run alone names it the same way.
func TestTheListingNamesARunWhoseControlRecordItDidNotRead(t *testing.T) {
	const halted = "run-2601010000000004"
	for name, unreadIsHalted := range map[string]bool{"the run a gone driver left": false, "the run a stop halted": true} {
		t.Run(name, func(t *testing.T) {
			repo, left, _, _, _ := deadLane(t)
			home, _ := stopWorld(t, false)
			driverGone(t, repo.Root(), left, home)
			plantLaneRun(t, repo.Root(), repo.Root(), left, halted, time.Now().Add(-2*time.Hour))
			o := Options{stopHome: home}
			account := func(l Listing, runID string) string {
				t.Helper()
				r := theRun(t, l, runID)
				if runID == halted {
					if r.Stop == nil || r.Stop.HaltedAt == nil || !strings.Contains(r.Next, "--take "+halted) {
						t.Fatalf("the run a stop halted is listed without its stop: %+v", r)
					}
				} else if r.Driver == nil || r.Driver.State != "gone" || !strings.Contains(r.Next, "--take "+left) {
					t.Fatalf("the run a gone driver left is listed without its driver: %+v", r)
				}
				return r.Key
			}
			both, err := ListRuns(repo.Root(), "", o)
			if err != nil || len(both.Unreadable) != 0 {
				t.Fatalf("premise: both runs read: %q, %v", both.Unreadable, err)
			}
			account(both, left)
			account(both, halted)

			unread, read := left, halted
			if unreadIsHalted {
				unread, read = halted, left
			}
			key := account(both, unread)
			if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(controlRel(unread))), []byte("{\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, only := range []string{"", unread} {
				l, err := ListRuns(repo.Root(), only, o)
				if err != nil {
					t.Fatalf("the listing asked for %q: %v", only, err)
				}
				if i := slices.IndexFunc(l.Runs, func(r ListedRun) bool { return r.RunID == unread }); i >= 0 {
					t.Fatalf("the listing asked for %q gives an account of a run whose control record it did not read: %+v", only, l.Runs[i])
				}
				if len(l.Unreadable) != 1 {
					t.Fatalf("the listing asked for %q names as unread: %q", only, l.Unreadable)
				}
				for _, want := range []string{unread + " (" + key + ") in ", "its control record could not be read", "does not parse as this abcd's control record"} {
					if !strings.Contains(l.Unreadable[0], want) {
						t.Fatalf("the listing asked for %q names the unread run as %q, which lacks %q", only, l.Unreadable[0], want)
					}
				}
				if only == "" {
					account(l, read)
				} else if len(l.Runs) != 0 {
					t.Fatalf("the listing asked for %q lists another run: %+v", only, l.Runs)
				}
			}
		})
	}
}

// TestALetGosOwnFailedReadKeepsTheHoldOfAMarkedRun: the let-go at a drive's end, and the
// list it prints when it may not push, read a run's control record before anything else is
// asked of the run, and that read decides. The run here is one the signal's stop could not
// be applied to, whose driver has gone since and which a stop's mark now stands on, so its
// claims are held with its work. The let-go's own read of the record fails, and the next
// read of it, the one that asks whether a driver elsewhere works the run, succeeds and
// finds none: the run keeps what it holds, named for the read that failed, and is not left
// to lapse on the word of a later read that never showed there was no mark at the first.
func TestALetGosOwnFailedReadKeepsTheHoldOfAMarkedRun(t *testing.T) {
	for name, end := range map[string]func(*terminal, *terminalWorld){
		"the let-go": func(tm *terminal, _ *terminalWorld) { tm.letGo() },
		"a let-go the drive may not push": func(tm *terminal, w *terminalWorld) {
			tm.leftHeld(errors.New("what the drive holds is not as it should be"), w.clock.now())
		},
	} {
		t.Run(name, func(t *testing.T) {
			w, run, _ := stopUnclaimable(t, schemaVersionPrevious)
			tm := newTerminal(w.repo.Root(), TerminalOptions{Options: Options{Now: w.clock.now}, Say: func(s string) { w.lines = append(w.lines, s) }})
			tm.haltOnSignal()
			if !tm.unstoppedRun(run.RunID) {
				t.Fatalf("premise: the signal's stop could not be applied to the run:\n%s", w.said())
			}
			claimNextStart(t)
			root, err := os.OpenRoot(w.repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			c, err := readControl(root, run.RunID)
			if err != nil || c.Driver == nil {
				t.Fatalf("premise: the run's control record names the driver that has gone: %+v, %v", c, err)
			}
			now := w.clock.now()
			c.Stop = &RunStop{SetBy: "someone", SetAt: now, NotedAt: now, FromFile: true}
			if err := writeControl(root, run.RunID, c); err != nil {
				t.Fatal(err)
			}
			if tm.drivenElsewhere(run.RunID) {
				t.Fatalf("premise: a read of the record that succeeds finds no driver at work on the run elsewhere")
			}

			w.lines = nil
			opens := 0
			failed := noRootOpens(t, func() bool { opens++; return opens == 1 })
			end(tm, w)
			if *failed != 1 || opens < 1 {
				t.Fatalf("premise: one read of the control record failed, the first: %d of %d\n%s", *failed, opens, w.said())
			}
			kept := tipOf(t, w.bare, run.Key)
			if kept.released || claim.LeftToLapse(w.repo.Root(), run.Key, kept.commit) {
				t.Fatalf("a marked run's hold is released, or left to lapse, after the let-go's own read of its control record failed: %+v\n%s", kept, w.said())
			}
			if want := run.Key + ": its reservation is kept, since the control record of run " + run.RunID + " could not be read"; !strings.Contains(w.said(), want) {
				t.Fatalf("the hold is not named as kept for the read that failed:\n%s", w.said())
			}
			if strings.Contains(w.said(), "since the stop could not be applied to run") {
				t.Fatalf("the run is named as one no mark stands on, on a read that failed:\n%s", w.said())
			}
		})
	}
}

// TestTheRemedyForAControlRecordThatDoesNotReadIsToRestoreIt: a run with no control record
// reads as one that names no driver, no stop's mark and no folder its stop is read from,
// so the remedy for a record that does not read is to restore it. Removing it is named
// only with what the run then reads as, and for a run no session or drive is at work on
// and no stop is meant to hold: the read's own refusal says so, and so does the refusal
// of a save over a run whose file states another version.
func TestTheRemedyForAControlRecordThatDoesNotReadIsToRestoreIt(t *testing.T) {
	repo, runID, _, _ := awaitingLane(t)
	root, err := os.OpenRoot(repo.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	record := filepath.Join(repo.Root(), filepath.FromSlash(controlRel(runID)))
	wantRestore := func(t *testing.T, r *Refusal) {
		t.Helper()
		for _, want := range []string{
			"as the loop last wrote it",
			"Removing it instead makes the run read as one that names no driver, no stop's mark and no folder its stop is read from",
			"remove it only once no session or drive is at work on the run and no stop is meant to hold it",
		} {
			if !strings.Contains(r.Remedy, want) {
				t.Fatalf("the remedy %q lacks %q", r.Remedy, want)
			}
		}
		if strings.Contains(r.Remedy, "restore it or remove it") || strings.Contains(r.Remedy, "or remove it;") {
			t.Fatalf("the remedy offers removing the record as it offers restoring it: %q", r.Remedy)
		}
	}
	for name, body := range map[string][]byte{
		"a record that does not parse": []byte("{\n"),
		"a record past its size":       []byte(strings.Repeat(" ", maxControlBytes+1)),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(record, body, 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := readControl(root, runID)
			r := mustRefusal(t, err)
			if !strings.HasPrefix(r.Remedy, "the loop is the file's only writer; restore it") {
				t.Fatalf("the read's remedy: %q", r.Remedy)
			}
			wantRestore(t, r)

			_, err = mayWholeSave(root, runID, schemaVersionPrevious, Options{})
			r = mustRefusal(t, err)
			if !strings.Contains(r.Reason, "its control record cannot be read") || !strings.HasPrefix(r.Remedy, "restore "+controlRel(runID)) ||
				!strings.Contains(r.Remedy, "`abcd implement step --run "+runID+"`") {
				t.Fatalf("the refusal of a save over a run whose control record does not read: %+v", r)
			}
			wantRestore(t, r)
		})
	}
}

// TestAnUnopenableCheckoutIsARefusalNamingTheHomeAsTilde: a lockless read of a run's
// control record whose checkout cannot be opened is refused, as a record that cannot be
// read is, and the refusal names the checkout under the home as ~, never the absolute
// path the failed open carried.
func TestAnUnopenableCheckoutIsARefusalNamingTheHomeAsTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PERSON_HOME", "")
	noRootOpens(t, func() bool { return true })
	checkout := filepath.Join(home, "projects", "app")
	_, err := controlRead(checkout, "run-0000000000000001")
	r, ok := AsRefusal(err)
	if !ok {
		t.Fatalf("an unopenable checkout gave no refusal: %v", err)
	}
	if strings.Contains(r.Reason, home) || strings.Contains(r.Error(), home) {
		t.Fatalf("the refusal names the home: %q", r.Error())
	}
	for _, want := range []string{"~/projects/app", "run-0000000000000001", "too many open files"} {
		if !strings.Contains(r.Reason, want) {
			t.Fatalf("the reason %q lacks %q", r.Reason, want)
		}
	}
}
