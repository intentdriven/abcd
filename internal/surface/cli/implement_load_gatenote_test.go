package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// The drive reads the load gate's own lines out of a lane's preflight to say
// the preflight waits there (loop.GateNoteForTest). These are the lines the gate
// writes, from its own waitConditions and closing line, so a gate reworded
// fails here rather than leave the drive's count silently gone.
func TestTheDriveReadsTheLoadGatesOwnLines(t *testing.T) {
	waiting := func(r implement.WaitResult) string {
		return fmt.Sprintf("waiting for capacity: %s%s", waitConditions(r), raceClockText(r, time.Hour))
	}
	for _, c := range []struct {
		name string
		res  implement.WaitResult
		want string
	}{
		{"preflights ahead", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnLoad, implement.WaitOnPreflight},
			Load: 40, WaitLoad: 32, Preflights: []int{11, 12}}, "waiting for the load gate, 2 ahead"},
		{"one preflight ahead", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnPreflight},
			Preflights: []int{11}}, "waiting for the load gate, 1 ahead"},
		{"waiters ahead", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{1, 2, 3}}, "waiting for the load gate, 3 ahead"},
		{"one waiter ahead", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{1}}, "waiting for the load gate, 1 ahead"},
		{"waiters ahead, one running", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{1, 2, 3}, RunningWaiters: []int{3}}, "waiting for the load gate, 3 ahead"},
		{"one waiter running", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{3}, RunningWaiters: []int{3}}, "waiting for the load gate, 1 ahead"},
		{"narrow runs ahead", implement.WaitResult{Gate: implement.GateNarrow, NarrowRuns: 3, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{1, 2, 3, 4, 5}}, "waiting for the load gate, 5 ahead"},
		{"one narrow run ahead", implement.WaitResult{Gate: implement.GateNarrow, NarrowRuns: 1, Still: []string{implement.WaitOnWaiter},
			Waiters: []int{5}}, "waiting for the load gate, 1 ahead"},
		{"load alone", implement.WaitResult{Gate: implement.GateTests, Still: []string{implement.WaitOnLoad}, Load: 40, WaitLoad: 32},
			"waiting for the load gate"},
	} {
		line := waiting(c.res)
		if got, ok := loop.GateNoteForTest(line); !ok || got != c.want {
			t.Errorf("%s: the gate's line %q reads %q (%v), want %q", c.name, line, got, ok, c.want)
		}
	}
	for _, res := range []implement.WaitResult{
		{Status: implement.WaitOpen, Gate: implement.GateTests, WaitedS: 900, Load: 20, WaitLoad: 32},
		{Status: implement.WaitOpen, Gate: implement.GateNarrow, NarrowRuns: 3, WaitedS: 60, Load: 20, WaitLoad: 32},
		{Status: implement.WaitSkipped, Reason: "the check is off"},
	} {
		var b bytes.Buffer
		renderLoadWait(&b, res)
		line := strings.TrimSpace(b.String())
		if got, ok := loop.GateNoteForTest(line); !ok || got != loop.PreflightGateOpen {
			t.Errorf("the gate's open line %q reads %q (%v), want the let-through", line, got, ok)
		}
	}
}

// TestTheWaitingLineSaysWhichWaitersAreOnlyQueued: a waiter ahead in the queue
// is never said to be running its command (iss-2612042056121798).
func TestTheWaitingLineSaysWhichWaitersAreOnlyQueued(t *testing.T) {
	for name, c := range map[string]struct {
		waiters, running []int
		want             string
	}{
		"one queued":      {[]int{5}, nil, "another waiter is ahead in the queue (pid 5)"},
		"one running":     {[]int{5}, []int{5}, "another waiter is ahead, running its command (pid 5)"},
		"several queued":  {[]int{5, 6}, nil, "2 waiters are ahead in the queue (pids 5, 6)"},
		"several running": {[]int{5, 6}, []int{5, 6}, "2 waiters are ahead, running their commands (pids 5, 6)"},
		"both":            {[]int{5, 6, 7}, []int{6}, "3 waiters are ahead: 2 in the queue (pids 5, 7), 1 running its command (pid 6)"},
	} {
		got := waitConditions(implement.WaitResult{Gate: implement.GateTests, Slots: 1, Still: []string{implement.WaitOnWaiter},
			Waiters: c.waiters, RunningWaiters: c.running})
		if !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: the line reads %q, want it to start %q", name, got, c.want)
		}
	}
}

// The loop's cause for the gate's let-through is the one the drive's screen
// reads as it: a heartbeat with no cause leaves the gate's note standing, and
// only this clears it.
func TestTheGatesLetThroughIsTheCauseTheScreenReads(t *testing.T) {
	if loop.PreflightGateOpen == "" || loop.PreflightGateOpen != drivescreen.GateLetThrough {
		t.Fatalf("the loop says %q as the gate lets a preflight through, the screen reads %q", loop.PreflightGateOpen, drivescreen.GateLetThrough)
	}
}
