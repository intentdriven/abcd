package autonomy

import (
	"strings"
	"testing"
	"time"
)

// owed_next_test.go: the item the stop names as "Next:" is one that is not
// already waiting on live work, when there is one (iss-2612092228165117). Only
// which item is named, and how, changes; whether a stop is refused does not.

// TestNextSkipsALiveItem: a failing branch whose whole run is live ranks
// ahead of an unpushed one by kind, yet the unpushed one is named.
func TestNextSkipsALiveItem(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	live := running(failingPR, now.Add(-time.Minute))
	got, ok := owedOf(live, unpushedBr).Next()
	if !ok || got.Branch != unpushedBr.Branch {
		t.Fatalf("Next = %q (ok %v), want %q: the live item is waiting", got.Branch, ok, unpushedBr.Branch)
	}
	// Among the items with no live work, kind order still decides.
	got, _ = owedOf(live, unpushedBr, behindPR).Next()
	if got.Branch != behindPR.Branch {
		t.Fatalf("Next = %q, want %q: the best of the non-live items", got.Branch, behindPR.Branch)
	}
}

// TestNextAllLiveStillNamesOne: with every item live the first by kind is
// named, and the reason says it is waiting and on what.
func TestNextAllLiveStillNamesOne(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	owed := owedOf(running(unpushedBr, now), running(failingPR, now))
	got, ok := owed.Next()
	if !ok || got.Branch != failingPR.Branch {
		t.Fatalf("Next = %q (ok %v), want %q", got.Branch, ok, failingPR.Branch)
	}
	s := newSequence(t, awayRec(now, false), now)
	v := s.stop(owed, StopInput{})
	if !v.Block {
		t.Fatalf("an all-live set must still be refused on the first stop: %+v", v)
	}
	if !strings.Contains(v.Reason, "Next: ") || !strings.Contains(v.Reason, "waiting on "+got.Live.What) {
		t.Errorf("the reason does not say the named item is waiting and on what: %s", v.Reason)
	}
}

// TestNextLiveNamedNotWaitingWhenNotLive: a named item with no live work
// carries no waiting words.
func TestNextLiveNamedNotWaitingWhenNotLive(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	s := newSequence(t, awayRec(now, false), now)
	v := s.stop(owedOf(running(failingPR, now), unpushedBr), StopInput{})
	if strings.Contains(v.Reason, "waiting on") {
		t.Errorf("the named item is not live, yet the reason says waiting: %s", v.Reason)
	}
	if !strings.Contains(v.Reason, "feat/unpushed") {
		t.Errorf("the reason does not name the non-live item: %s", v.Reason)
	}
}

// TestNextChoiceLeavesTheVerdictAlone: the rows a set of mixed live and plain
// items takes are those the live work always gave it.
func TestNextChoiceLeavesTheVerdictAlone(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	wake := StopInput{SessionCrons: crons("*/10 * * * *")}

	// Mixed: a stop is refused, two wakes release it, the third is refused.
	s := newSequence(t, awayRec(now, false), now)
	owed := owedOf(running(failingPR, now), unpushedBr)
	for i, want := range []struct {
		block bool
		row   int
	}{{true, 2}, {false, 3}, {false, 3}, {true, 4}} {
		if v := s.stop(owed, wake); v.Block != want.block || v.Row != want.row {
			t.Fatalf("mixed stop %d: block %v row %d, want block %v row %d", i+1, v.Block, v.Row, want.block, want.row)
		}
	}

	// All capped items live: refused once, then released on every wake.
	s = newSequence(t, awayRec(now, false), now)
	owed = owedOf(running(failingPR, now), running(unpushedBr, now))
	if v := s.stop(owed, wake); !v.Block || v.Row != 2 {
		t.Fatalf("all live, first stop: block %v row %d, want refused at row 2", v.Block, v.Row)
	}
	for i := 0; i < 3; i++ {
		if v := s.stop(owed, wake); v.Block || v.Row != 3 {
			t.Fatalf("all live, wake %d: block %v row %d, want released at row 3", i+1, v.Block, v.Row)
		}
	}

	// No live work: today's rows, with no waiting words.
	s = newSequence(t, awayRec(now, false), now)
	if v := s.stop(owedOf(failingPR, unpushedBr), StopInput{}); !v.Block || v.Row != 2 || strings.Contains(v.Reason, "waiting on") {
		t.Fatalf("no live work: %+v", v)
	}
	// Nothing owed, no wake: row 7.
	s = newSequence(t, awayRec(now, false), now)
	if v := s.stop(Owed{}, StopInput{}); !v.Block || v.Row != 7 {
		t.Fatalf("nothing owed: block %v row %d, want row 7", v.Block, v.Row)
	}
}

// TestNextLiveSentenceNamesTheBranch: the sentence that says the named item is
// waiting names the branch, as the row-5 tail does, never "It", and the
// advice to take another item meanwhile is not said twice in a row.
func TestNextLiveSentenceNamesTheBranch(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	s := newSequence(t, awayRec(now, false), now)
	v := s.stop(owedOf(running(unpushedBr, now), running(failingPR, now)), StopInput{})
	if !v.Block || v.Row != 2 {
		t.Fatalf("all live, first stop: block %v row %d, want refused at row 2", v.Block, v.Row)
	}
	if strings.Contains(v.Reason, "It is waiting") {
		t.Errorf("the waiting sentence says \"It\": %s", v.Reason)
	}
	if !strings.Contains(v.Reason, failingPR.Branch+" is waiting on ") {
		t.Errorf("the waiting sentence does not name the branch %q: %s", failingPR.Branch, v.Reason)
	}
	if n := strings.Count(v.Reason, "take another item meanwhile"); n > 1 {
		t.Errorf("\"take another item meanwhile\" appears %d times: %s", n, v.Reason)
	}
}

// TestNextLiveSentenceNotAddedPastTheBound: a row-4 stop past the live bound
// already speaks of the wait in its tail, so the waiting sentence is not added.
func TestNextLiveSentenceNotAddedPastTheBound(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	rec := awayRec(now, false)
	wake := StopInput{SessionCrons: crons("*/10 * * * *")}
	young := owedOf(running(unpushedBr, now.Add(-time.Minute)))
	st := SessionState{Fingerprint: young.Fingerprint(), Under: rec.Start, WholeSaid: young.Fingerprint(), WakeFingerprint: young.CappedFingerprint(), Wakes: MaxWakesUnchanged}
	st.WaitingSince = now.Add(-LiveWorkBound - time.Minute)
	v := judgeAt(t, rec, young, wake, st, now)
	if !v.Block || v.Row != 4 || !strings.Contains(v.Reason, "longer than the bound") {
		t.Fatalf("past the bound: block %v row %d: %s", v.Block, v.Row, v.Reason)
	}
	if n := strings.Count(v.Reason, " is waiting on "); n != 0 {
		t.Errorf("the past-bound reason carries the waiting sentence %d times: %s", n, v.Reason)
	}
}
