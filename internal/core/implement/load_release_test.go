package implement

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// The load gate knows that a release is being cut: another account's full run
// waits while the holder of the release reservation has a run at the gates, and
// otherwise starts and is told it slows the release.

// theirCut and ownCut are one release being cut, held by another account and
// by the waiter's own.
var (
	theirCut = ReleaseCut{Release: "v0.20.0", Holder: "h-0123456789abcdef", Until: waitT0.Add(20 * time.Hour)}
	ownCut   = ReleaseCut{Release: "v0.20.0", Holder: "h-0123456789abcdef", Until: waitT0.Add(20 * time.Hour), Own: true}
)

// releasesRead answers cuts at each look, the last answer repeating.
func releasesRead(answers ...[]ReleaseCut) func(string, time.Time) ([]ReleaseCut, error) {
	i := 0
	return func(string, time.Time) ([]ReleaseCut, error) {
		a := answers[min(i, len(answers)-1)]
		i++
		return a, nil
	}
}

// holderWaiter is a waiter of the release holder's account at pid, marked for
// the release, its words naming the gate it waits at.
func holderWaiter(pid int, age time.Duration, gate string) (machineload.Proc, []string) {
	return machineload.Proc{PID: pid, PPID: 1, PGID: pid, UID: 502, Age: age, Name: "abcd"},
		[]string{"implement", "load", gate, "--release-run=v0.20.0"}
}

// runningUnder is the command a waiter is running.
func runningUnder(parent int) machineload.Proc {
	return machineload.Proc{PID: parent + 1, PPID: parent, PGID: parent + 1, UID: 502, Age: time.Minute, Name: "make"}
}

// TestALaterRunOfTheHolderHoldsAnotherAccountsFullRun: the holder's waiter,
// queued behind this one or running its command, holds another account's full
// run, which names the release; once it has gone the run opens.
func TestALaterRunOfTheHolderHoldsAnotherAccountsFullRun(t *testing.T) {
	queued, args := holderWaiter(90000, 500*time.Millisecond, "--wait")
	running, runArgs := holderWaiter(90000, 10*time.Minute, "--wait")
	raceGate, raceArgs := holderWaiter(90000, 10*time.Minute, "--race-gate")
	for name, c := range map[string]struct {
		procs []machineload.Proc
		args  map[int][]string
	}{
		"queued":            {[]machineload.Proc{queued}, map[int][]string{90000: args}},
		"running":           {[]machineload.Proc{running, runningUnder(90000)}, map[int][]string{90000: runArgs}},
		"at its race stage": {[]machineload.Proc{raceGate}, map[int][]string{90000: raceArgs}},
	} {
		t.Run(name, func(t *testing.T) {
			// One slot's queue would hold the running case too; two slots
			// leave the release as the condition under test.
			clock := &fakeClock{now: waitT0}
			req := waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: c.procs, args: c.args})
			req.Getenv = slotsEnv("4")
			req.Command = true
			req.ReadReleases = releasesRead([]ReleaseCut{theirCut})
			res, err := WaitLoad(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status != WaitTimedOut || !slices.Equal(res.Still, []string{WaitOnRelease}) {
				t.Fatalf("status %q, still %v; want a timeout on the release alone", res.Status, res.Still)
			}
			if !slices.Equal(res.ReleaseRuns, []int{90000}) || len(res.ReleaseCuts) != 1 || res.ReleaseCuts[0] != theirCut {
				t.Fatalf("runs %v, cuts %v", res.ReleaseRuns, res.ReleaseCuts)
			}
		})
	}
}

// TestAFullRunStartsWhenTheHolderRunsNothing: with no run of the holder at the
// gates the run opens at once and carries the release for the line that says it
// slows it; a release that ends during a wait stops holding.
func TestAFullRunStartsWhenTheHolderRunsNothing(t *testing.T) {
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 50000, clock, poll{load: 3})
	req.ReadReleases = releasesRead([]ReleaseCut{theirCut})
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitOpen || len(res.WaitedOn) != 0 || len(res.ReleaseCuts) != 1 || len(res.ReleaseRuns) != 0 {
		t.Fatalf("result = %+v", res)
	}

	running, args := holderWaiter(90000, 10*time.Minute, "--wait")
	clock = &fakeClock{now: waitT0}
	req = waitReq(t.TempDir(), 50000, clock,
		poll{load: 3, procs: []machineload.Proc{running, runningUnder(90000)}, args: map[int][]string{90000: args}})
	req.Getenv = slotsEnv("4")
	req.ReadReleases = releasesRead([]ReleaseCut{theirCut}, nil)
	res, err = WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitOpen || !slices.Equal(res.WaitedOn, []string{WaitOnRelease}) || len(res.ReleaseCuts) != 0 {
		t.Fatalf("result = %+v", res)
	}
}

// TestTheHoldersRunDoesNotQueueBehindAHeldRun: the holder's own run opens past
// an unmarked waiter queued ahead of it, which the release holds: counting it
// would leave each waiting on the other. A waiter running its command is under
// way and still counts.
func TestTheHoldersRunDoesNotQueueBehindAHeldRun(t *testing.T) {
	ahead := machineload.Proc{PID: 40000, PPID: 1, PGID: 40000, UID: 502, Age: 10 * time.Minute, Name: "abcd"}
	args := map[int][]string{40000: {"implement", "load", "--wait"}}
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: []machineload.Proc{ahead}, args: args})
	req.ReadReleases = releasesRead([]ReleaseCut{ownCut})
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitOpen || len(res.WaitedOn) != 0 {
		t.Fatalf("the holder's run waited: %+v", res)
	}

	clock = &fakeClock{now: waitT0}
	req = waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: []machineload.Proc{ahead, runningUnder(40000)}, args: args})
	req.ReadReleases = releasesRead([]ReleaseCut{ownCut})
	res, err = WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !slices.Equal(res.Still, []string{WaitOnWaiter}) {
		t.Fatalf("status %q, still %v; a run under way is not stopped or passed", res.Status, res.Still)
	}
}

// TestTheReleaseHoldsNoRunUnderWayAndNoNarrowRun: the race gate, a waiter
// inside a turn already won and a narrow run are not held.
func TestTheReleaseHoldsNoRunUnderWayAndNoNarrowRun(t *testing.T) {
	holder, args := holderWaiter(90000, 500*time.Millisecond, "--wait")
	procs := map[int][]string{90000: args}
	outer := machineload.Proc{PID: 49998, PPID: 1, PGID: 49998, UID: 501, Age: time.Hour, Name: "abcd"}
	for name, edit := range map[string]func(*WaitRequest){
		"race gate": func(r *WaitRequest) { r.Race = true; r.Getenv = slotsEnv("2") },
		"narrow":    func(r *WaitRequest) { r.Narrow, r.Command = true, true },
		"inside a turn": func(r *WaitRequest) {
			read, readArgs := r.Read, r.ReadArgs
			r.Read = func() (machineload.Snapshot, error) {
				s, err := read()
				for i := range s.Procs {
					if s.Procs[i].PID == 49998 && s.Procs[i].Name == "zsh" {
						s.Procs[i] = outer
					}
				}
				return s, err
			}
			r.ReadArgs = func(pids []int) (map[int][]string, error) {
				out, err := readArgs(pids)
				out[49998] = []string{"implement", "load", "--wait", "--", "make", "preflight"}
				return out, err
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			clock := &fakeClock{now: waitT0}
			req := waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: []machineload.Proc{holder}, args: procs})
			req.ReadReleases = releasesRead([]ReleaseCut{theirCut})
			edit(&req)
			res, err := WaitLoad(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status != WaitOpen || slices.Contains(res.WaitedOn, WaitOnRelease) || len(res.ReleaseCuts) != 0 {
				t.Fatalf("result = %+v", res)
			}
		})
	}
}

// TestANarrowRunDoesNotStandAsideForAHeldRun: a whole run the release holds is
// not one a narrow run stands aside for, however long it has queued.
func TestANarrowRunDoesNotStandAsideForAHeldRun(t *testing.T) {
	held := machineload.Proc{PID: 40000, PPID: 1, PGID: 40000, UID: 502, Age: time.Hour, Name: "abcd"}
	holder, args := holderWaiter(90000, 500*time.Millisecond, "--wait")
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: []machineload.Proc{held, holder},
		args: map[int][]string{40000: {"implement", "load", "--wait"}, 90000: args}})
	req.Narrow, req.Command = true, true
	req.Getenv = slotsEnv("4")
	req.ReadReleases = releasesRead([]ReleaseCut{theirCut})
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	// The holder's run has queued half a second, so it is not overdue; the held
	// one, queued an hour, would be.
	if res.Status != WaitOpen || len(res.WaitedOn) != 0 {
		t.Fatalf("result = %+v", res)
	}
}

// TestReleasesThatCannotBeReadHoldNothing: the gate never refuses on them, and
// says why.
func TestReleasesThatCannotBeReadHoldNothing(t *testing.T) {
	holder, args := holderWaiter(90000, 500*time.Millisecond, "--wait")
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 50000, clock, poll{load: 3, procs: []machineload.Proc{holder}, args: map[int][]string{90000: args}})
	req.ReadReleases = func(string, time.Time) ([]ReleaseCut, error) { return nil, errors.New("no refs") }
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitOpen || res.ReleaseNote == "" {
		t.Fatalf("result = %+v", res)
	}
}
