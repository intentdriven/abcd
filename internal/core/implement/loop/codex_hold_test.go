package loop

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/lease"
)

// A wait for codex can end days on, and a lane's reservation lasts as long as
// its lease from the last move that renewed it: a session that does nothing but
// follow the times abcd gives it keeps the reservation
// (itd-2612090324132384).

// lateBy is how late the tests' session comes back to a time it was told.
const lateBy = 2 * time.Minute

// codexBuild is a build holding its reservation on origin, its code review out
// of allowance until wait from now and nothing else left to do. The time
// returned is when codex may be started again.
func codexBuild(t *testing.T, wait time.Duration, long func(now *time.Time)) (c *codexRun, now *time.Time, reset time.Time) {
	t.Helper()
	c = codexSetUp(t, RoleRuthless)
	// A build reserves with its spec's footprint.
	c.repo.Write(specRel, specWithSteps("")+"\n## Footprint\n\n- packages: internal/widget\n- tests: the widget\n")
	c.repo.Commit("the footprint")
	asPat(t, c.repo)
	c.repo.Git("push", "-q", "origin", "main")
	c.repo.Git("fetch", "-q", "origin")
	now = c.clock()
	reset = now.Add(wait).Truncate(time.Minute)
	codextest.Failed(t, c.fake, limitUntil(reset))
	cfg := c.config()
	start, err := Start(c.repo.Root(), "itd-10", Options{Now: c.o.Now, Runners: cfg, Codex: c.pass(cfg).Codex})
	if err != nil {
		t.Fatal(err)
	}
	c.start, c.id = start, start.RunID
	implemented(t, c.repo, c.id, DefaultStages(), "built.txt")
	if long != nil {
		underSlot(t, func() { long(now) })
	}
	c.step()
	// A test of the long launch looks at what that one step left behind, before
	// a later step could renew.
	if long == nil {
		c.otherWork()
	}
	return c, now, reset.Add(time.Minute)
}

// told takes one step and returns what it says and the time it says to look
// again, whether or not it refused for want of an agent to hand out.
func (c *codexRun) told() (string, *time.Time) {
	c.t.Helper()
	res, err := c.try(context.Background())
	if err == nil {
		return res.Next, res.WaitingUntil
	}
	rf, ok := AsRefusal(err)
	if !ok {
		c.t.Fatal(err)
	}
	return rf.Wrote, rf.WaitingUntil
}

// wantHeldAt fails unless ref is still held on origin at now.
func (c *codexRun) wantHeldAt(ref string, now time.Time) {
	c.t.Helper()
	held := originReservation(c.t, c.origin, ref)
	if held.released || !now.Before(held.expires) {
		c.t.Fatalf("the reservation ran out at %s, before the session came back at %s\n%s",
			held.expires.Format(time.RFC3339), now.Format(time.RFC3339), c.record())
	}
}

// wantNamesBoth fails unless said names codex's own time and why the session
// is asked sooner.
func wantNamesBoth(t *testing.T, said string, reset time.Time) {
	t.Helper()
	for _, want := range []string{reset.Format(time.RFC3339), "renews the lane's reservation"} {
		if !strings.Contains(said, want) {
			t.Fatalf("the message lacks %q: %s", want, said)
		}
	}
}

// A build's session that follows the times it is given keeps the reservation
// for the five hours codex's allowance takes to come back. No step before then
// starts codex or names another reviewer, and the step at that time starts it.
func TestABuildThatFollowsItsTimesKeepsTheHoldThroughACodexWait(t *testing.T) {
	c, now, reset := codexBuild(t, 5*time.Hour, nil)
	ref := claim.RefPrefix + "itd-10"
	said, at := c.told()
	if at == nil || at.After(now.Add(lease.Default/2)) {
		t.Fatalf("the session is told to stay away until %v at %s, on a reservation of %s: %s", at, now, lease.Default, said)
	}
	wantNamesBoth(t, said, reset)
	line := ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), c.config())
	if !strings.Contains(line, reset.Format(time.RFC3339)) || !strings.Contains(line, "keeps the lane's reservation") {
		t.Fatalf("the status line = %q", line)
	}
	if v := c.place(RoleRuthless, 0); v.Connected.NotBefore == nil || !v.Connected.NotBefore.Equal(reset) {
		t.Fatalf("the place's own time moved: %+v", v.Connected)
	}
	for moves := 0; now.Before(reset); moves++ {
		if at == nil || moves > 40 {
			t.Fatalf("no time to come back to after %d moves: %s", moves, said)
		}
		if n := c.launches(); n != 1 {
			t.Fatalf("a step before %s started codex: %d starts", reset, n)
		}
		*now = at.Add(lateBy)
		c.wantHeldAt(ref, *now)
		if !now.Before(reset) {
			codextest.Answered(t, c.fake, c.says("SHIP"))
			codextest.Put(t, c.fake, codextest.Exit, "0")
		}
		said, at = c.told()
	}
	if n := c.launches(); n != 2 {
		t.Fatalf("at codex's time: %d starts\n%s", n, c.record())
	}
	c.wantFiled(RoleRuthless, "SHIP")
	if fbs := c.fallbacks(); len(fbs) != 0 {
		t.Fatalf("fallbacks = %+v", fbs)
	}
	c.wantHeldAt(ref, *now)
}

// The same for a drain: following its moves' times keeps the lane's
// reservation, no move starts codex, and none counts a refusal against the
// lane.
func TestADrainThatFollowsItsTimesKeepsTheHoldThroughACodexWait(t *testing.T) {
	c, now, reset := codexDrainFor(t, 5*time.Hour)
	ref := claim.RefPrefix + stateOnDisk(t, c.repo.Root(), c.id).Issue()
	res := c.move()
	if res.WaitingUntil == nil || res.WaitingUntil.After(now.Add(lease.Default/2)) {
		t.Fatalf("the drain says to stay away until %v at %s, on a reservation of %s: %s", res.WaitingUntil, now, lease.Default, res.Next)
	}
	wantNamesBoth(t, res.Next, reset)
	for moves := 0; now.Before(reset); moves++ {
		// A move that only closes the drain's window gives the next window's
		// time instead.
		at := res.NextEligibleAt
		if at == nil {
			at = res.WaitingUntil
		}
		if at == nil || moves > 40 {
			t.Fatalf("no time to come back to after %d moves: %s", moves, res.Next)
		}
		*now = at.Add(lateBy)
		c.wantHeldAt(ref, *now)
		res = c.move()
	}
	if res.Lane == nil || res.Lane.RunID != c.id {
		t.Fatalf("at codex's time the drain names no lane due: %s", res.Next)
	}
	lane := currentLane(t, c.repo, c.id)
	if n := c.launches(); n != 1 || lane.Refused != nil || len(c.codexFallbacks()) != 0 {
		t.Fatalf("%d starts, refused %+v, fallbacks %+v\n%s", n, lane.Refused, c.codexFallbacks(), c.record())
	}
}

// A step that only closes the run's window renews the reservation too: it may
// be the one move a waiting session makes.
func TestAStepThatClosesItsWindowRenewsTheHold(t *testing.T) {
	c, now, _ := codexBuild(t, 5*time.Hour, nil)
	ref := claim.RefPrefix + "itd-10"
	*now = originReservation(t, c.origin, ref).claimed.Add(lease.Default/2 + time.Minute)
	opened := now.Add(-3 * time.Hour)
	if err := mutate(c.repo.Root(), c.id, func(_ *os.Root, st *State) (bool, error) {
		st.WindowStartedAt, st.NextEligibleAt = &opened, nil
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	res := c.step()
	if res.NextEligibleAt == nil {
		t.Fatalf("premise: the step closes the window: %s", res.Next)
	}
	if got := originReservation(t, c.origin, ref); !got.claimed.Equal(*now) {
		t.Fatalf("the step left the reservation claimed at %s\n%s", got.claimed, c.record())
	}
}

// A launch can run long before codex says the allowance is used up: the wait it
// leaves renews what is due, so the session that is then told to come back
// later still holds the lane.
func TestACodexWaitAfterALongLaunchRenewsTheHold(t *testing.T) {
	var after time.Time
	c, _, _ := codexBuild(t, 5*time.Hour, func(now *time.Time) {
		*now = now.Add(lease.Default - 20*time.Minute)
		after = *now
	})
	if got := originReservation(t, c.origin, claim.RefPrefix+"itd-10"); !got.claimed.Equal(after) {
		t.Fatalf("the reservation is claimed at %s, and the wait was written at %s\n%s", got.claimed, after, c.record())
	}
}

// A place out with codex can be taken back later than the lease lasts: the time
// given for it is held within the lease as a wait's is.
func TestAPlaceOutWithCodexIsLookedAtWithinTheLease(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	now := c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	c.otherWork()
	c.keep(RoleRuthless, *now, nil)
	then := now.Add(codexStale(c.config(), RoleRuthless)).Truncate(time.Second)
	said, at := c.told()
	if at == nil || at.After(now.Add(lease.Default/2)) {
		t.Fatalf("the session is told to stay away until %v: %s", at, said)
	}
	wantNamesBoth(t, said, then)
}
