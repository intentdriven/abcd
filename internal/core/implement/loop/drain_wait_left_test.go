package loop

import (
	"slices"
	"testing"
	"time"
)

// A wait a drain was left with, its lane since back in work
// (spc-2612281014127771 steps 4 and 5).

// waitsOnNothing fails unless the move's result and the drain's state both
// hold no wait.
func waitsOnNothing(t *testing.T, root string, res DrainResult) {
	t.Helper()
	if res.WaitingUntil != nil || res.Waiting != "" {
		t.Fatalf("the move still waits: %v %q %s", res.WaitingUntil, res.Waiting, res.Next)
	}
	st, _, err := readDrain(root)
	if err != nil || st.WaitingUntil != nil || st.Waiting != "" {
		t.Fatalf("the drain's state keeps the wait: %v %q %v", st.WaitingUntil, st.Waiting, err)
	}
}

// TestAReviewWaitEndsOnceTheReviewIsFiled: a session's drain left waiting on a
// lane's review waits no more once the review is filed, and names that lane to
// be stepped.
func TestAReviewWaitEndsOnceTheReviewIsFiled(t *testing.T) {
	c := newConnectedDrain(t)
	runID := c.standing(1, DrainOptions{Max: 1})[0]
	res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil || res.Waiting != DrainWaitReview {
		t.Fatalf("premise: the drain waits on the review: %q %v %s", res.Waiting, err, res.Next)
	}
	storeConnectedKey(t, c.home)
	c.step(runID)
	if got := c.status(runID); got != ConnectedFiled {
		t.Fatalf("premise: the review is filed: %s", got)
	}
	if res, err = Drain(c.repo.Root(), Options{}, DrainOptions{}); err != nil {
		t.Fatal(err)
	}
	waitsOnNothing(t, c.repo.Root(), res)
	if res.Lane == nil || res.Lane.RunID != runID || res.Lane.Outcome != DrainLaneInProgress {
		t.Fatalf("the move names the lane to step: %+v %s", res.Lane, res.Next)
	}
}

// TestALeftWaitOfAnyKindEndsWithALaneInWork: whichever wait the drain was left
// with, a move that goes on to drive a lane in work waits on nothing, and a
// move inside the pace's pause waits on the pause alone.
func TestALeftWaitOfAnyKindEndsWithALaneInWork(t *testing.T) {
	repo, _ := reservingDrainRepo(t, "commands/drain.md")
	if res := drainToLane(t, repo, Options{}, DrainOptions{}); res.Start == nil {
		t.Fatalf("premise: the drain opens a lane: %s", res.Next)
	}
	for _, kind := range drainWaitKinds {
		for name, paused := range map[string]bool{"driving": false, "paused": true} {
			t.Run(kind+", "+name, func(t *testing.T) {
				st, _, err := readDrain(repo.Root())
				if err != nil {
					t.Fatal(err)
				}
				until := time.Now().UTC().Add(10 * time.Minute)
				st.WaitingUntil, st.Waiting, st.NextEligibleAt = &until, kind, nil
				if paused {
					next := until.Add(time.Hour)
					st.NextEligibleAt = &next
				}
				if err := writeDrain(repo.Root(), st); err != nil {
					t.Fatal(err)
				}
				res, err := Drain(repo.Root(), Options{}, DrainOptions{})
				if err != nil {
					t.Fatal(err)
				}
				if (res.NextEligibleAt != nil) != paused {
					t.Fatalf("premise: paused %v: %v %s", paused, res.NextEligibleAt, res.Next)
				}
				if !paused {
					waitsOnNothing(t, repo.Root(), res)
				} else if res.WaitingUntil != nil || res.Waiting != "" {
					t.Fatalf("a paused move names a second wait: %v %q %s", res.WaitingUntil, res.Waiting, res.Next)
				}
			})
		}
	}
}

// TestADriveTakesUpADrainLeftWaitingOnAReview: the drive passes the waiting
// lane over and goes on to the next issue.
func TestADriveTakesUpADrainLeftWaitingOnAReview(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.step(c.runID)
	root := c.terminalWorld.repo.Root()
	others := slices.DeleteFunc([]string{eligibleIssue, secondIssue, thirdIssue}, func(id string) bool { return id == c.issue })
	res, err := Drain(root, Options{}, DrainOptions{Skip: others, SkipReason: "for this test"})
	if err != nil || res.Waiting != DrainWaitReview {
		t.Fatalf("premise: the session's drain waits on the review: %q %v %s", res.Waiting, err, res.Next)
	}
	// A drive held at the wait makes a move each half minute: stop it soon.
	stopped := false
	c.onSleep = func(time.Duration) {
		if len(c.sleeps) > 4 && !stopped {
			stopped = true
			close(c.stop)
		}
	}
	out := c.driveWith(t, func(o *TerminalOptions) { o.Drain.Unskip = others })
	c.wantPassedOver(t, out, "waits")
}
