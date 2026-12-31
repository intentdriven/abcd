package machineload

import (
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"
)

// served is one launch asking for a preflight's gate, as the table holds it:
// the serving abcd at base, a shell, a make preflight, its asking waiter and
// the outer waiter the serving abcd started for it, age old.
func served(base int, age time.Duration, gate string, args map[int][]string) []Proc {
	p := func(pid, ppid int, age time.Duration, name string) Proc {
		return Proc{PID: pid, PPID: ppid, PGID: base, UID: 501, Age: age, Name: name}
	}
	args[base+2] = []string{"preflight"}
	args[base+3] = []string{"implement", "load", "--asking=wait", "--", "make", "preflight-stages"}
	args[base+4] = []string{"implement", "load", "--wait", ForAskerFlag + "=" + strconv.Itoa(base+3), "--gate", "d"}
	if gate == gateOfRace {
		args[base+3] = []string{"implement", "load", "--asking=race"}
		args[base+4] = []string{"implement", "load", "--race-gate", ForAskerFlag + "=" + strconv.Itoa(base+3), "--gate", "d"}
	}
	return []Proc{p(base, 1, time.Hour, "abcd"), p(base+1, base, 2*time.Hour, "sh"), p(base+2, base+1, time.Hour, "make"),
		p(base+3, base+2, age+time.Minute, "abcd"), p(base+4, base, age, "abcd")}
}

// without is procs less the launch served at base: what its own outer waiter
// reads.
func without(procs []Proc, base int) []Proc {
	return slices.DeleteFunc(slices.Clone(procs), func(p Proc) bool { return p.PID > base && p.PID < base+4 })
}

func seen(procs []Proc, self int, args map[int][]string) Ahead {
	snap := Snapshot{Procs: procs, HasProcs: true}
	return QueueAhead(StandIns(snap, args), Self{PID: self}, args)
}

// A preflight that asks from inside a fence is queued at its gate, with the
// outer waiter as its place.
func TestAServedPreflightIsQueuedByItsOuterWaiter(t *testing.T) {
	// A waiter older than the outer one: neither is shut by the other's claim.
	args := map[int][]string{200: {"implement", "load", "--wait"}}
	procs := append(served(100, time.Minute, gateOfTests, args),
		Proc{PID: 200, PPID: 1, PGID: 200, UID: 501, Age: 10 * time.Minute, Name: "abcd"})
	if a := seen(procs, 200, args); len(a.Preflights) != 0 || len(a.Waiters) != 0 {
		t.Errorf("the older waiter reads %+v", a)
	}
	if a := seen(without(procs, 100), 104, args); !slices.Equal(a.Queued, []int{200}) {
		t.Errorf("the outer waiter reads %+v", a)
	}

	// Two served launches: exactly one is shut by nothing.
	args = map[int][]string{}
	procs = append(served(100, 2*time.Minute, gateOfTests, args), served(300, time.Minute, gateOfTests, args)...)
	var open []int
	for _, base := range []int{100, 300} {
		a := seen(without(procs, base), base+4, args)
		if preflight, waiter := a.Shut(1); !preflight && !waiter {
			open = append(open, base)
		}
	}
	if !slices.Equal(open, []int{100}) {
		t.Errorf("open: %v", open)
	}
}

// Once its gate is open the served command is one unit of work, the waiter
// that holds the gate reading as running it.
func TestAServedCommandRunsUnderItsOuterWaiter(t *testing.T) {
	args := map[int][]string{105: {"preflight-stages"}}
	procs := append(served(100, time.Minute, gateOfTests, args),
		Proc{PID: 105, PPID: 103, PGID: 100, UID: 501, Age: time.Second, Name: "make"})
	view := StandIns(Snapshot{Procs: procs, HasProcs: true}, args)
	if !Descends(view.Procs, 105, 104) || !Descends(view.Procs, 104, 102) {
		t.Errorf("the command is not read under the outer waiter: %+v", view.Procs)
	}
	a := seen(procs, 0, args)
	if len(a.Busy) != 1 || len(a.Queued) != 0 || !slices.Contains(a.Waiters, 104) {
		t.Errorf("%+v", a)
	}
}

// At its race gate a served preflight takes no slot above one.
func TestAServedPreflightAtItsRaceGate(t *testing.T) {
	args := map[int][]string{}
	procs := served(100, time.Minute, gateOfRace, args)
	a := seen(procs, 0, args)
	if !slices.Equal(a.AtRaceGate, []int{102}) || len(a.TakingSlots(3).Busy) != 0 {
		t.Errorf("%+v", a)
	}
}

// An outer waiter speaks only for a process in its own parent's tree.
func TestStandInsReadsAnotherTreeAsItSits(t *testing.T) {
	args := map[int][]string{}
	procs := served(100, time.Minute, gateOfTests, args)
	procs = append(procs, served(300, time.Minute, gateOfTests, args)...)
	snap := Snapshot{Procs: procs, HasProcs: true}
	args[104] = []string{"implement", "load", "--wait", ForAskerFlag + "=303", "--gate", "d"}
	delete(args, 304)
	if got := StandIns(snap, args); !reflect.DeepEqual(got, snap) {
		t.Errorf("another launch's waiter was stood in for: %+v", got.Procs)
	}
}

// commandOf is a served `--wait -- <command>` after its gate opened: the shell
// runs the asking waiter, the outer waiter holds with its mark, a cat.
func commandOf(args map[int][]string, command []string, flags ...string) []Proc {
	p := func(pid, ppid int, age time.Duration, name string) Proc {
		return Proc{PID: pid, PPID: ppid, PGID: 100, UID: 501, Age: age, Name: name}
	}
	args[103] = append([]string{"implement", "load", "--asking=wait", "--"}, command...)
	args[104] = append(append([]string{"implement", "load", "--wait"}, flags...), ForAskerFlag+"=103", "--gate", "d")
	return []Proc{p(100, 1, time.Hour, "abcd"), p(101, 100, time.Hour, "sh"), p(103, 101, 2*time.Minute, "abcd"),
		p(104, 100, time.Minute, "abcd"), p(107, 104, time.Second, "cat")}
}

// A served records-only preflight keeps no place, as one outside a fence does.
func TestAServedRecordsOnlyPreflightKeepsNoPlace(t *testing.T) {
	args := map[int][]string{105: {"preflight"}, 106: {"preflight-records"}}
	procs := append(commandOf(args, []string{"make", "preflight"}),
		Proc{PID: 105, PPID: 103, PGID: 100, UID: 501, Age: time.Second, Name: "make"},
		Proc{PID: 106, PPID: 105, PGID: 100, UID: 501, Age: time.Second, Name: "make"})
	view := StandIns(Snapshot{Procs: procs, HasProcs: true}, args)
	if !RecordsOnlyWaiter(view, args, 104) {
		t.Errorf("not read as records-only: %+v", view.Procs)
	}
	if a := seen(procs, 0, args); len(a.Waiters) != 0 || len(a.Preflights) != 0 || len(a.Busy) != 0 {
		t.Errorf("%+v", a)
	}
}

// A served race run is one from the moment its gate opens, before its go test
// is in the table.
func TestAServedRaceRunIsSeenFromItsMark(t *testing.T) {
	args := map[int][]string{}
	race := []string{"go", "test", "-race", "./..."}
	procs := commandOf(args, race, ForRaceRunFlag)
	snap := StandIns(Snapshot{Procs: procs, HasProcs: true}, args)
	if got := RaceCommandWaiters(snap, Self{}, args); !slices.Equal(got, []int{104}) {
		t.Errorf("race command waiters: %v", got)
	}
	procs = commandOf(args, []string{"make", "x"})
	snap = StandIns(Snapshot{Procs: procs, HasProcs: true}, args)
	if got := RaceCommandWaiters(snap, Self{}, args); len(got) != 0 {
		t.Errorf("a command that is no race run: %v", got)
	}
}
