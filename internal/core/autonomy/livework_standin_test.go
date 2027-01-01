package autonomy

import (
	"strconv"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// The count of live work reads a served waiter where the waiter it stands in
// for is: a preflight whose race gate is asked from inside a fence is parked at
// that gate, so above one slot its run holds none.
func TestFullGateReadsAServedWaiterWhereItsAskerStands(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	// The abcd that serves the launch, its shell, a preflight and the waiter
	// that preflight asks with, which wrote the marker.
	const launcher, shell, preflight, outer = livePID - 3, livePID - 2, livePID - 1, livePID + 1
	proc := func(name string) tableProc { return tableProc{me(), name, start} }
	// A second counted run, a waiter running its command: of two slots it
	// holds one.
	const second, stage = livePID + 10, livePID + 11
	f.plantMarker(second, start, f.root)
	tb := &table{
		procs: map[int]tableProc{
			launcher: proc("abcd"), shell: proc("sh"), preflight: proc("make"), livePID: proc("abcd"),
			second: proc("abcd"), stage: proc("make"),
		},
		ppid: map[int]int{shell: launcher, preflight: shell, livePID: preflight, stage: second},
		args: map[int][]string{
			launcher: {"build"}, shell: {"-c", "x"}, preflight: {"preflight"},
			livePID: {"implement", "load", "--asking=race"},
			second:  {"implement", "load", "--wait", "--", "make", "preflight-stages"},
			stage:   {"preflight-stages"},
		},
	}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Fatal("with no waiter outside, the preflight is not read as filling the gate")
	}
	tb.procs[outer], tb.ppid[outer] = proc("abcd"), launcher
	tb.args[outer] = []string{"implement", "load", "--race-gate", machineload.ForAskerFlag + "=" + strconv.Itoa(livePID), "--gate", "d"}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live != nil {
		t.Errorf("a preflight parked at its race gate still fills the gate: %q", it.Live.What)
	}
}
