package machineload

// asking.go is the waiter inside a fence (spc-2610161751056096, step 16). It
// judges nothing: abcd's own waiter outside stands in the queue for its launch.
// So it takes itself out of every queue by spelling its gate with AskFlag in
// place of --wait or --race-gate, which every waiter, an older abcd among
// them, reads as no waiter at all. Taking itself out lets nobody pass it who
// would not pass a process that was never there, and nothing outside relies on
// it doing so.

import (
	"slices"
	"sort"
	"strings"
)

// AskFlag spells the gate of a waiter that asks for it from outside: "wait"
// for the first gate and "race" for the race gate.
const (
	AskFlag = "--asking"
	AskWait = "wait"
	AskRace = "race"
)

// AskIDFlag carries, on an asking waiter's own arguments, the id of the request
// it writes. abcd outside reads it from the process table, so a request is tied
// to the process that wrote it though the request itself names none.
const AskIDFlag = "--ask-id"

// AskID is the request id args carry, "" when they carry none.
func AskID(args []string) string {
	id := ""
	for _, a := range args {
		if a == "--" {
			break
		}
		if v, ok := strings.CutPrefix(a, AskIDFlag+"="); ok {
			id = v
		}
	}
	return id
}

// The gates a waiter's arguments put it at, as the load gate names them.
const (
	gateOfTests  = "tests"
	gateOfRace   = "race"
	gateOfNarrow = "narrow"
)

// askingAs is the gate args ask for, "" when they ask for none.
func askingAs(args []string) string {
	var verb []string
	as := ""
	for _, a := range args {
		if a == "--" {
			break
		}
		if v, ok := strings.CutPrefix(a, AskFlag+"="); ok {
			as = v
		}
		if !strings.HasPrefix(a, "-") && len(verb) < 2 {
			verb = append(verb, a)
		}
	}
	if !slices.Equal(verb, []string{"implement", "load"}) {
		return ""
	}
	return as
}

// WaiterGate is the gate of a waiter's or an asking waiter's arguments: "tests",
// "race" or "narrow". ok is false for arguments of neither.
func WaiterGate(args []string) (gate string, ok bool) {
	as := askingAs(args)
	switch {
	case isRaceWaiter(args) || as == AskRace:
		return gateOfRace, true
	case !isLoadWaiter(args) && as != AskWait:
		return "", false
	case hasNarrowMark(args) && IsNarrowCommand(gatedCommand(args)):
		return gateOfNarrow, true
	}
	return gateOfTests, true
}

// AskersUnder returns, in pid order, the waiters and asking waiters descended
// from root that run no command yet. args is keyed by pid, the program name
// dropped, for the processes QueuedCandidates names.
func AskersUnder(snap Snapshot, root int, args map[int][]string) []int {
	if !snap.HasProcs || root <= 0 {
		return nil
	}
	running := map[int]bool{}
	for _, p := range snap.Procs {
		if !IsErrand(p, args) {
			running[p.PPID] = true
		}
	}
	var out []int
	for _, pid := range abcdUnder(snap, root) {
		if _, ok := WaiterGate(args[pid]); ok && !running[pid] {
			out = append(out, pid)
		}
	}
	sort.Ints(out)
	return out
}
