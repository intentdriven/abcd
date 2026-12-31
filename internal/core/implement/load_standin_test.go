package implement

import (
	"slices"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A waiter outside reads a preflight that asks from inside a fence as queued
// behind it, not as running its stages.
func TestAServedPreflightDoesNotShutTheGate(t *testing.T) {
	procs := []machineload.Proc{
		abcdAt(300, 1, 300, time.Hour),
		{PID: 302, PPID: 300, PGID: 300, UID: 501, Age: time.Hour, Name: "make"},
		abcdAt(303, 302, 300, time.Minute),
		abcdAt(304, 300, 300, time.Second),
	}
	args := map[int][]string{
		300: {"build"},
		302: {"preflight"},
		303: {"implement", "load", "--asking=wait", "--", "make", "preflight-stages"},
		304: {"implement", "load", "--wait", "--for-asker=303", "--gate", "d"},
	}
	req := waitReq(t.TempDir(), 90, &fakeClock{now: waitT0}, poll{load: 1, procs: procs, args: args})
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen {
		t.Fatalf("%+v, %v", res, err)
	}
}

// A waiter that runs beneath a served waiter's command does not stand back from
// the waiter outside at its last look: that one holds its own turn.
func TestAServedTurnIsNotStoodBackFrom(t *testing.T) {
	p := func(pid, ppid int, age time.Duration, name string) machineload.Proc {
		return machineload.Proc{PID: pid, PPID: ppid, PGID: 100, UID: 501, Age: age, Name: name}
	}
	// The asking waiter at 103 runs make, which runs this waiter at 90; the
	// waiter outside, at 200, opened a moment ago, as its mark shows.
	procs := []machineload.Proc{p(100, 1, time.Hour, "abcd"), p(101, 100, time.Hour, "sh"), p(103, 101, 2*time.Minute, "abcd"),
		p(104, 103, time.Minute, "make"), p(90, 104, time.Second, "abcd"),
		p(200, 100, time.Minute, "abcd"), p(201, 200, time.Second, "cat")}
	args := map[int][]string{
		90:  {"implement", "load", "--wait", "--", "make", "x"},
		100: {"build"},
		103: {"implement", "load", "--asking=wait", "--", "make", "x"},
		200: {"implement", "load", "--wait", "--for-asker=103", "--gate", "d"},
	}
	req := waitReq(t.TempDir(), 90, &fakeClock{now: waitT0}, poll{load: 1})
	req.Read = func() (machineload.Snapshot, error) {
		return machineload.Snapshot{Load1: 1, Load5: 1, Load15: 1, HasLoad: true, Cores: 16, Procs: slices.Clone(procs), HasProcs: true}, nil
	}
	req.ReadArgs = func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, pid := range pids {
			if a, ok := args[pid]; ok {
				out[pid] = a
			}
		}
		return out, nil
	}
	req.Command = true
	req.Mark = func() (func(), error) { return func() {}, nil }
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen || res.Backoffs != 0 {
		t.Fatalf("status %q, stood back %d times, %v", res.Status, res.Backoffs, err)
	}
}

// A preflight's race stage counts a served race run once: its go test and the
// waiter outside that holds for it are one run.
func TestARaceStageCountsAServedRaceRunOnce(t *testing.T) {
	p := func(pid, ppid int, age time.Duration, name string) machineload.Proc {
		return machineload.Proc{PID: pid, PPID: ppid, PGID: 100, UID: 501, Age: age, Name: name}
	}
	procs := append(waiterAt(60000), p(100, 1, time.Hour, "abcd"), p(101, 100, time.Hour, "sh"),
		p(103, 101, 2*time.Minute, "abcd"), p(105, 103, time.Minute, "go"),
		p(104, 100, time.Minute, "abcd"), p(107, 104, time.Second, "cat"))
	args := map[int][]string{
		100: {"build"},
		103: {"implement", "load", "--asking=wait", "--", "go", "test", "-race", "./..."},
		104: {"implement", "load", "--wait", machineload.ForRaceRunFlag, machineload.ForAskerFlag + "=103", "--gate", "d"},
		105: {"test", "-race", "./..."},
	}
	read := func() (machineload.Snapshot, error) {
		return machineload.Snapshot{Load1: 2, HasLoad: true, Cores: 16, Procs: slices.Clone(procs), HasProcs: true}, nil
	}
	readArgs := func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, pid := range pids {
			if a, ok := args[pid]; ok {
				out[pid] = a
			}
		}
		return out, nil
	}
	// Two slots give eight; one live race run leaves half the cores, two a third.
	if got := PreflightRaceParallelism(noEnv, read, readArgs, machineload.Self{PID: 60000, UID: 501}, 2, 3); got != 8 {
		t.Fatalf("-p beside one served race run = %d, want 8", got)
	}
}
