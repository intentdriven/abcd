package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// sleepLauncher is a launcher that runs the system's sleep, asking gate
// whether its tree waits at the load gate every few milliseconds.
func sleepLauncher(t *testing.T, gate func(int) bool) (launcher, string) {
	t.Helper()
	bin, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("no sleep on PATH")
	}
	l := defaultLauncher()
	l.gateWaiting, l.gatePoll = gate, 20*time.Millisecond
	return l, bin
}

// TestARunWaitingAtTheLoadGateIsNotKilledForIt: a run whose tree waits at
// the load gate for longer than its bound leaves the gate with its clock
// stopped, and finishes its work rather than being killed at the bound
// (iss-2611021751406429).
//
// The run's work ends once the gate has opened, not after a fixed time: a
// sleep of 1.5s behind a 0.8s wait left 0.3s of a 1s bound for starting the
// process and asking the gate, which a slow runner can spend
// (iss-2612022218392055). Now the gate waits past the bound, so a run charged
// for its wait is killed whatever the runner's speed, and once it opens, what
// is left of the bound and its credit (gateCredit, the bound again), two
// seconds, is for a shell loop to see one file and exit.
func TestARunWaitingAtTheLoadGateIsNotKilledForIt(t *testing.T) {
	const bound, wait = 3 * time.Second, 4 * time.Second
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on PATH")
	}
	// The gate opens on its own clock, not when it is next asked: the run
	// stops asking once its credit is spent, which comes before the gate
	// opens.
	opened := filepath.Join(t.TempDir(), "opened")
	start := time.Now()
	open := time.AfterFunc(wait, func() { _ = os.WriteFile(opened, nil, 0o600) })
	t.Cleanup(func() { open.Stop() })
	l, _ := sleepLauncher(t, func(int) bool { return time.Since(start) < wait })
	work := "while [ ! -e '" + opened + "' ]; do sleep 0.02; done"
	if _, err := l.run(context.Background(), Claude, shell, []string{"-c", work}, nil, t.TempDir(), bound); err != nil {
		t.Fatalf("a run that waited %s at the load gate, past its %s bound, then ended, failed: %v", wait, bound, err)
	}
}

// TestARunNotWaitingAtTheGateIsKilledAtItsBound: the clock stops only for
// the gate, and a kill at the bound names its cause, ErrKilled.
func TestARunNotWaitingAtTheGateIsKilledAtItsBound(t *testing.T) {
	var asked atomic.Int32
	l, bin := sleepLauncher(t, func(int) bool { asked.Add(1); return false })
	_, err := l.run(context.Background(), Claude, bin, []string{"5"}, nil, t.TempDir(), 500*time.Millisecond)
	var fl *Failure
	if !errors.As(err, &fl) || !errors.Is(err, ErrKilled) || !strings.Contains(fl.Detail, "time allowed") {
		t.Fatalf("err = %v, want a kill at the bound", err)
	}
	if asked.Load() == 0 {
		t.Error("the run never asked whether its tree waited at the load gate")
	}
}

// TestTheGateCreditIsBounded: a waiter that never opens holds a run open for
// at most gateCredit past its bound, and the kill says how long it waited.
//
// The run is judged against the same run with no wait, killed at its bound,
// timed beside it: what a slow runner adds to starting and killing the process
// it adds to both (iss-2612022218392055). The waited run lasts LongestRun, the
// bound and the credit, so it may take that many times the reference and half
// the reference again for the gate's polls, and never less than LongestRun and
// the two seconds the test allowed before: one start or kill a loaded runner
// holds up a few hundred milliseconds longer than the other must not fail it.
// A credit never ended runs the sleep's whole minute, far over either.
func TestTheGateCreditIsBounded(t *testing.T) {
	const bound = 500 * time.Millisecond
	l, bin := sleepLauncher(t, func(int) bool { return false })
	began := time.Now()
	if _, err := l.run(context.Background(), Claude, bin, []string{"60"}, nil, t.TempDir(), bound); !errors.Is(err, ErrKilled) {
		t.Fatalf("premise: the run with no wait is killed at its bound: %v", err)
	}
	reference := time.Since(began)

	l, bin = sleepLauncher(t, func(int) bool { return true })
	start := time.Now()
	_, err := l.run(context.Background(), Claude, bin, []string{"60"}, nil, t.TempDir(), bound)
	took := time.Since(start)
	if !errors.Is(err, ErrKilled) {
		t.Fatalf("err = %v, want a kill", err)
	}
	longest := testtiming.Bound{Ratio: float64(LongestRun(bound))/float64(bound) + 0.5, Floor: LongestRun(bound) + 2*time.Second}
	if err := longest.Check("the run held at the gate", took, reference); err != nil {
		t.Errorf("%v: past its longest (%s)", err, LongestRun(bound))
	}
	if !strings.Contains(err.Error(), "load gate") {
		t.Errorf("the kill does not say the run waited at the load gate: %v", err)
	}
}

// TestQueuedAtGateReadsTheHarnessTree: the production question reads the
// process table for the tree the harness leads.
func TestQueuedAtGateReadsTheHarnessTree(t *testing.T) {
	snap := machineload.Snapshot{HasProcs: true, Procs: []machineload.Proc{
		{PID: 10, PPID: 1, Name: "claude"},
		{PID: 11, PPID: 10, Name: "abcd"},
	}}
	args := []string{"implement", "load", "--wait"}
	oldT, oldA := readTable, readArgs
	t.Cleanup(func() { readTable, readArgs = oldT, oldA })
	readTable = func() (machineload.Snapshot, error) { return snap, nil }
	readArgs = func(pids []int) (map[int][]string, error) { return map[int][]string{11: args}, nil }
	if !queuedAtGate(10) {
		t.Error("a queued waiter under the harness was not seen")
	}
	// A queued waiter at its own `go env` is still queued: the go child's
	// arguments are asked for with the waiter's.
	snap.Procs = append(snap.Procs, machineload.Proc{PID: 12, PPID: 11, Name: "go"})
	all := map[int][]string{11: args, 12: {"env", "GOCACHE"}}
	readArgs = func(pids []int) (map[int][]string, error) {
		got := map[int][]string{}
		for _, p := range pids {
			if a, ok := all[p]; ok {
				got[p] = a
			}
		}
		return got, nil
	}
	if !queuedAtGate(10) {
		t.Error("a queued waiter asking go for its cache was read as running")
	}
	if queuedAtGate(99) {
		t.Error("a waiter outside the harness's tree was counted")
	}
	readTable = func() (machineload.Snapshot, error) { return machineload.Snapshot{}, machineload.ErrUnsupported }
	if queuedAtGate(10) {
		t.Error("an unread table stopped the clock")
	}
}

// TestThePromptSaysTheGateIsNotCounted: the role is told its bound leaves
// out its wait at the load gate, so it does not hurry past a queue.
func TestThePromptSaysTheGateIsNotCounted(t *testing.T) {
	p := prompt(Request{Role: "implementer", Brief: "b", Receipt: "r", Timeout: 3 * time.Hour})
	if !strings.Contains(p, "stopped 3h0m0s after it starts") || !strings.Contains(p, "load gate") {
		t.Fatalf("the prompt names the bound and the load gate's credit:\n%s", p)
	}
}
