package machineload

import (
	"slices"
	"testing"
	"time"
)

// An asking waiter is in no queue, and its gate is read from its own spelling
// of the flag as a waiter's is.
func TestAnAskingWaiterIsInNoQueue(t *testing.T) {
	for _, c := range []struct {
		args   []string
		gate   string
		queued bool
	}{
		{[]string{"implement", "load", "--asking=wait", "--", "make", "x"}, "tests", false},
		{[]string{"implement", "load", "--asking=race"}, "race", false},
		{[]string{"implement", "load", "--narrow=true", "--asking=wait", "--", "go", "test", "./a/b"}, "narrow", false},
		{[]string{"implement", "load", "--wait", "--narrow=true", "--", "go", "test", "./a/b"}, "narrow", true},
		{[]string{"implement", "load", "--race-gate"}, "race", true},
		{[]string{"implement", "load", "--wait"}, "tests", true},
		{[]string{"implement", "load", "--gate", "/d"}, "", false},
		{[]string{"implement", "load", "--", "--asking=wait"}, "", false},
		{[]string{"test", "--asking=wait"}, "", false},
	} {
		gate, ok := WaiterGate(c.args)
		if gate != c.gate || ok != (c.gate != "") || IsLoadWaiter(c.args) != c.queued {
			t.Errorf("%q: gate %q, %v, in a queue %v", c.args, gate, ok, IsLoadWaiter(c.args))
		}
	}
}

// An asking waiter is found under its launch until it runs its command, and the
// go test it then runs is gated work.
func TestAnAskingWaiterIsFoundAndItsTestsAreGated(t *testing.T) {
	proc := func(pid, ppid int, name string) Proc {
		return Proc{PID: pid, PPID: ppid, PGID: pid, Age: time.Minute, Name: name}
	}
	snap := Snapshot{HasProcs: true, Procs: []Proc{proc(10, 1, "claude"), proc(11, 10, "abcd"), proc(12, 10, "abcd"),
		proc(13, 12, "go"), proc(14, 1, "abcd")}}
	args := map[int][]string{
		11: {"implement", "load", "--asking=wait"},
		12: {"implement", "load", "--asking=wait", "--", "go", "test", "./..."},
		13: {"test", "./..."},
		14: {"implement", "load", "--asking=wait"},
	}
	if got := AskersUnder(snap, 10, args); !slices.Equal(got, []int{11}) {
		t.Errorf("askers = %v", got)
	}
	if got := UngatedTests(snap, Self{PID: 999}, args); len(got) != 0 {
		t.Errorf("an asking waiter's test is named ungated: %v", got)
	}
}

// The request an asking waiter writes is named in its own arguments, before the
// command it gates.
func TestAskIDIsReadFromTheWaitersOwnArguments(t *testing.T) {
	for _, c := range []struct {
		args []string
		id   string
	}{
		{[]string{"implement", "load", "--asking=wait", "--ask-id=ab"}, "ab"},
		{[]string{"implement", "load", "--asking=wait"}, ""},
		{[]string{"implement", "load", "--asking=wait", "--", "x", "--ask-id=ab"}, ""},
	} {
		if got := AskID(c.args); got != c.id {
			t.Errorf("%q: %q, want %q", c.args, got, c.id)
		}
	}
}
