package loop

import (
	"strings"
	"testing"
	"time"
)

// A connected request asks the run again as it is about to leave, too: a model
// that has written the change since, or a place another request holds, sends
// nothing.
func TestAConnectedRequestAsksTheRunAgainAsItLeaves(t *testing.T) {
	t.Run("the model has written the change", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.allows(personsFile{})
		asLeaving(t, func() { c.writes("gemini-2.5-flash") })
		res := c.step()
		c.wantNothingSent(res, ConnectedWaiting, "wrote the change")
	})
	t.Run("the place is another request's", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		c.allows(personsFile{})
		asLeaving(t, func() {
			c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.ReplyKey = "another" })
		})
		res := c.step()
		if n := len(c.in.requests()); n != 0 {
			t.Fatalf("%d requests went (%s)", n, res.Next)
		}
		if v := c.place(RoleRuthless, 0); v.Connected.ReplyKey != "another" || v.Connected.Status != ConnectedSent {
			t.Fatalf("another request's place was written: %+v", v.Connected)
		}
	})
}

// A drain names no lane whose Codex review is held back, and waits until the
// time it may be started again.
func TestADrainDoesNotComeBackToACodexReviewBeforeItsTime(t *testing.T) {
	now := time.Date(2030, time.March, 4, 9, 0, 0, 0, time.UTC)
	later := now.Add(3 * time.Hour)
	s := DrainConnected{RunID: "run-1", Lane: "lane-1", Status: ConnectedWaiting, Codex: true, notBefore: &later}
	if s.due(now) || !s.due(later) {
		t.Fatalf("due before %v, or not at it", later)
	}
	if said := s.ways(s.RunID, s.Lane); !strings.Contains(said, later.Format(time.RFC3339)) {
		t.Fatalf("what moves it names no time: %q", said)
	}
	var st DrainState
	var res DrainResult
	waitOnStanding(&st, &res, []DrainConnected{s}, drainWait{}, "a review waits", now, time.Time{})
	// The time the drain writes is not codex's own, three hours on: a session
	// that stayed away that long would outlast the lane's two-hour
	// reservation. It is asked back within the lease, told codex's time, and
	// the place is still not due before it.
	want := now.Add(heldLookAgain)
	if st.WaitingUntil == nil || !st.WaitingUntil.Equal(want) || !strings.Contains(res.Next, later.Format(time.RFC3339)) {
		t.Fatalf("the drain waits until %v, want %v, naming %v: %s", st.WaitingUntil, want, later, res.Next)
	}
}
