package cli

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// renewFixture swaps the waiter's renewal for renew, run every millisecond,
// and returns a channel that receives once after each round has been
// reported.
func renewFixture(t *testing.T, renew func(root string) ([]claim.Renewal, error)) <-chan struct{} {
	t.Helper()
	rounds := make(chan struct{}, 64)
	prevRenew, prevEvery, prevRound := loadRenew, loadRenewEvery, loadRenewRound
	loadRenew, loadRenewEvery = renew, time.Millisecond
	// A full channel drops the signal rather than block the round: renewal now
	// runs for the whole command, so a test that stops reading must not wedge it.
	loadRenewRound = func() {
		select {
		case rounds <- struct{}{}:
		default:
		}
	}
	t.Cleanup(func() { loadRenew, loadRenewEvery, loadRenewRound = prevRenew, prevEvery, prevRound })
	return rounds
}

// gateReads makes the n-th read of the machine, from the second on, wait for
// the (n-1)-th renewal round, so the wait lasts as long as the rounds the test
// needs, and no longer.
func gateReads(t *testing.T, rounds <-chan struct{}, need int) {
	t.Helper()
	var mu sync.Mutex
	reads, seen := 0, 0
	prev := loadReader
	loadReader = func() (machineload.Snapshot, error) {
		mu.Lock()
		reads++
		for seen < min(reads-1, need) {
			select {
			case <-rounds:
				seen++
			case <-time.After(10 * time.Second):
				mu.Unlock()
				t.Error("no renewal round came while the waiter waited")
				return prev()
			}
		}
		mu.Unlock()
		return prev()
	}
	t.Cleanup(func() { loadReader = prev })
}

// TestImplementLoadWaitRenewsTheCallersHoldsWhileItWaits
// (iss-2610170926295770): while the waiter waits, its own reservations half
// through their lease are renewed and each renewal is said on standard error;
// a renewal that fails is said once, and the wait goes on and opens.
func TestImplementLoadWaitRenewsTheCallersHoldsWhileItWaits(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace), machine(3, 3, 3, liveRace), machine(3, 3, 3))
	until := time.Date(2026, 10, 11, 20, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	var roots []string
	rounds := renewFixture(t, func(root string) ([]claim.Renewal, error) {
		mu.Lock()
		defer mu.Unlock()
		roots = append(roots, root)
		if len(roots) == 1 {
			return []claim.Renewal{{Record: "iss-5", Until: until}, {Record: "iss-6", Err: errors.New("the push was refused")}}, nil
		}
		return []claim.Renewal{{Record: "iss-6", Err: errors.New("the push was refused")}}, nil
	})
	gateReads(t, rounds, 2)
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if want := "abcd implement load --wait: renewed your reservation on iss-5, half its lease having passed while this waits, until 2026-10-11T20:00:00Z\n"; !strings.Contains(errOut, want) {
		t.Errorf("standard error lacks %q:\n%s", want, errOut)
	}
	fail := "abcd implement load --wait: could not renew your reservation on iss-6 (the push was refused); the wait goes on\n"
	if n := strings.Count(errOut, fail); n != 1 {
		t.Errorf("the failed renewal is said %d times, want once until it succeeds:\n%s", n, errOut)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(roots) < 2 || roots[0] == "" {
		t.Fatalf("the renewal ran %d times, at %q; want at least two rounds in the checkout", len(roots), roots)
	}
}

// TestImplementLoadWaitSaysABusyRenewalAsItself (iss-2610270659564789): a
// round that renewed nothing because a sibling pass in the copy held the
// renewal lock says so, once while it stands, and never as a view that could
// not be read.
func TestImplementLoadWaitSaysABusyRenewalAsItself(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace), machine(3, 3, 3, liveRace), machine(3, 3, 3))
	rounds := renewFixture(t, func(string) ([]claim.Renewal, error) {
		return nil, fmt.Errorf("%w for over 2m0s", claim.ErrRenewalBusy)
	})
	gateReads(t, rounds, 2)
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	busy := "abcd implement load --wait: renewed nothing this round, since another renewal pass in this copy has held its lock for over 2m0s; the wait goes on\n"
	if n := strings.Count(errOut, busy); n != 1 {
		t.Errorf("the busy round is said %d times, want once while it stands:\n%s", n, errOut)
	}
	if strings.Contains(errOut, "could not read the reservations") {
		t.Errorf("a busy round reads as a view that could not be read:\n%s", errOut)
	}
}

// TestImplementLoadWaitNeverWaitsOnARenewal: a renewal that never returns,
// as a push stuck on the network would, does not delay the open, the waiter's
// exit waits for it no longer than its bound (loadRenewStopWait), and past
// that bound nothing more is said of it.
func TestImplementLoadWaitNeverWaitsOnARenewal(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	prevStopWait := loadRenewStopWait
	loadRenewStopWait = 50 * time.Millisecond
	t.Cleanup(func() { loadRenewStopWait = prevStopWait })
	stuck := make(chan struct{})
	started := make(chan struct{}, 1)
	// The renewal comes back after renewalStall, so the open is judged against
	// waiting that out (testtiming.CutShort), not a constant a slow runner's
	// start can pass (iss-2612022218392055).
	const renewalStall = time.Minute
	renewFixture(t, func(string) ([]claim.Renewal, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-stuck:
		case <-time.After(renewalStall):
		}
		return []claim.Renewal{{Record: "iss-5", Until: time.Now()}}, nil
	})
	defer close(stuck)
	begin := time.Now()
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if err := testtiming.CutShort.Check("the gate's open with a renewal stuck", time.Since(begin), renewalStall); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(errOut, "renew") {
		t.Errorf("a renewal is said on standard error:\n%s", errOut)
	}
}

// TestImplementLoadWaitExitsSoonAfterItsCommandThoughARoundIsInFlight
// (dcn-2610300422481486): a renewal round still in flight when the gated
// command exits, its push slow on the network, holds the waiter's exit for a
// few seconds at most, well inside the plain form's settle hold, not for as
// long as the push may take: a waiter lingering on it reads as queued, with
// only git and gh children, and holds every other gate on the machine shut.
// The renewal the round makes after that is not said.
func TestImplementLoadWaitExitsSoonAfterItsCommandThoughARoundIsInFlight(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	if loadRenewStopWait > implement.WaitSettle/10 {
		t.Errorf("the waiter waits up to %s for a round in flight; want a few seconds, well inside the settle hold of %s", loadRenewStopWait, implement.WaitSettle)
	}
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	// The round comes back after roundStall, so the exit is judged against
	// waiting that out (testtiming.CutShort): twenty seconds left a slow
	// runner ten to start and end the waiter in (iss-2612022218392055).
	const roundStall = time.Minute
	renewFixture(t, func(string) ([]claim.Renewal, error) {
		select {
		case <-release:
		case <-time.After(roundStall):
		}
		return []claim.Renewal{{Record: "iss-5", Until: time.Now()}}, nil
	})
	begin := time.Now()
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "true")
	took := time.Since(begin)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if err := testtiming.CutShort.Check("the waiter's exit after its command, a renewal round in flight,", took, roundStall); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(errOut, "renewed your reservation") {
		t.Errorf("the renewal finished past the bound is said:\n%s", errOut)
	}
}
