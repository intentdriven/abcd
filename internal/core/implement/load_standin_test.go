package implement

import (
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
