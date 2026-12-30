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

// gateRun is one waiter at the gate in a table several of them share, with what
// its own checkout reads of the release.
type gateRun struct {
	pid  int
	uid  uint32
	age  time.Duration
	mark string
	cuts []ReleaseCut
	err  error
	// stuck says its mark cannot be taken off.
	stuck bool
}

// stillWaiting looks once for each waiting run in turn, until each has opened;
// a run that opened leaves the table, and no clock runs, so no timeout or bound
// ends anything. It returns the pids still waiting after.
func stillWaiting(t *testing.T, runs ...*gateRun) []int {
	t.Helper()
	left := slices.Clone(runs)
	for range len(runs) + 2 {
		for _, r := range slices.Clone(left) {
			var procs []machineload.Proc
			args := map[int][]string{}
			for _, o := range left {
				if o == r {
					continue
				}
				procs = append(procs, machineload.Proc{PID: o.pid, PPID: 1, PGID: o.pid, UID: o.uid, Age: o.age, Name: "abcd"})
				args[o.pid] = []string{"implement", "load", "--wait"}
				if o.mark != "" {
					args[o.pid] = append(args[o.pid], "--release-run="+o.mark)
				}
			}
			clock := &fakeClock{now: waitT0}
			req := waitReq(t.TempDir(), r.pid, clock, poll{load: 3, procs: procs, args: args})
			req.Self.UID, req.Timeout = r.uid, 0
			read := req.Read
			req.Read = func() (machineload.Snapshot, error) {
				s, err := read()
				for i := range s.Procs {
					if s.Procs[i].PID == r.pid {
						s.Procs[i].UID, s.Procs[i].Age = r.uid, s.Procs[i].Age+r.age
					}
				}
				return s, err
			}
			req.ReadReleases = func(string, time.Time) ([]ReleaseCut, error) { return r.cuts, r.err }
			req.ReleaseMark = r.mark
			req.DropMark = func(time.Duration) {
				if !r.stuck {
					r.mark = ""
				}
			}
			res, err := WaitLoad(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status == WaitOpen {
				left = slices.DeleteFunc(left, func(o *gateRun) bool { return o == r })
			}
		}
	}
	var out []int
	for _, r := range left {
		out = append(out, r.pid)
	}
	return out
}

// The reader's account is 501 and the former holder's 502.
const (
	otherUID  = 501
	holderUID = 502
	marked    = "v0.20.0"
)

// TestAReleaseThatEndedUnseenStopsNoTwoRuns: only the holder's clone knows the
// release ended. Its marked run takes the mark off, so the other account's
// earlier held run is not left waiting for a run that queues behind it.
func TestAReleaseThatEndedUnseenStopsNoTwoRuns(t *testing.T) {
	held := &gateRun{pid: 40000, uid: otherUID, age: 10 * time.Minute, cuts: []ReleaseCut{theirCut}}
	former := &gateRun{pid: 50000, uid: holderUID, age: time.Minute, mark: marked}
	if left := stillWaiting(t, held, former); len(left) != 0 {
		t.Fatalf("still waiting: %v", left)
	}
}

// TestATakeoverUnderTheSameTagStopsNoTwoRuns: the release changes hands while
// two runs of the former holder wait with its mark, beside one of the new.
func TestATakeoverUnderTheSameTagStopsNoTwoRuns(t *testing.T) {
	runs := func() (first, second, taker *gateRun) {
		return &gateRun{pid: 40000, uid: holderUID, age: 10 * time.Minute, mark: marked, cuts: []ReleaseCut{theirCut}},
			&gateRun{pid: 50000, uid: holderUID, age: 9 * time.Minute, mark: marked, cuts: []ReleaseCut{theirCut}},
			&gateRun{pid: 60000, uid: otherUID, age: time.Minute, mark: marked, cuts: []ReleaseCut{ownCut}}
	}
	first, second, taker := runs()
	if left := stillWaiting(t, first, second, taker); len(left) != 0 {
		t.Fatalf("still waiting: %v", left)
	}
	if first.mark != "" || second.mark != "" || taker.mark != marked {
		t.Fatalf("marks %q %q %q; the former holder's come off, the new one's stays", first.mark, second.mark, taker.mark)
	}
	// Where the marks cannot be taken off, one account's marked runs still do
	// not hold each other.
	first, second, _ = runs()
	first.stuck, second.stuck = true, true
	if left := stillWaiting(t, first, second); len(left) != 0 {
		t.Fatalf("with marks that stay, still waiting: %v", left)
	}
}

// TestAReservationThatCannotBeReadStopsNoTwoRuns: the holder's clone reads an
// unreadable reservation, or none at all for an error.
func TestAReservationThatCannotBeReadStopsNoTwoRuns(t *testing.T) {
	for name, former := range map[string]*gateRun{
		"unreadable reservation": {cuts: []ReleaseCut{{Release: marked, Until: theirCut.Until}}},
		"unreadable refs":        {err: errors.New("no refs")},
	} {
		t.Run(name, func(t *testing.T) {
			held := &gateRun{pid: 40000, uid: otherUID, age: 10 * time.Minute, cuts: []ReleaseCut{theirCut}}
			former.pid, former.uid, former.age, former.mark = 50000, holderUID, time.Minute, marked
			if left := stillWaiting(t, held, former); len(left) != 0 {
				t.Fatalf("still waiting: %v", left)
			}
		})
	}
}

// TestAHeldRunWaitsForMarkedRunsNoLongerThanTheBound: a marked run that stays
// holds another account's run for the bound and no longer, and the wait says so
// once before it goes on.
func TestAHeldRunWaitsForMarkedRunsNoLongerThanTheBound(t *testing.T) {
	running, args := holderWaiter(90000, 10*time.Minute, "--wait")
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 50000, clock,
		poll{load: 3, procs: []machineload.Proc{running, runningUnder(90000)}, args: map[int][]string{90000: args}})
	req.Getenv, req.Timeout, req.Poll = slotsEnv("4"), 3*WaitReleaseBound, time.Minute
	req.ReadReleases = releasesRead([]ReleaseCut{theirCut})
	var said []WaitResult
	req.OnReleaseBound = func(r WaitResult) { said = append(said, r) }
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	waited := time.Duration(res.WaitedS * float64(time.Second))
	if res.Status != WaitOpen || waited < WaitReleaseBound || waited > WaitReleaseBound+5*time.Minute {
		t.Fatalf("status %q after %s", res.Status, waited)
	}
	if len(said) != 1 || !slices.Equal(said[0].ReleaseRuns, []int{90000}) || !slices.Equal(res.ReleaseRuns, []int{90000}) {
		t.Fatalf("said %+v, runs %v", said, res.ReleaseRuns)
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
