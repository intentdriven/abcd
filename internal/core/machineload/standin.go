package machineload

// standin.go is a served waiter as the others read it. The waiter abcd starts
// outside stands in the queue for an asking waiter that is in no queue, and
// the two sit apart in the process tree: the outer waiter under the abcd that
// serves the launch, the asking one under the work it gates. Read as they sit,
// the preflight above the asking waiter has no waiter beneath it and counts as
// running its stages, and the command that waiter runs is not beneath the one
// that holds the gate for it.

import (
	"slices"
	"sort"
	"strconv"
	"strings"
)

// ForAskerFlag carries, on an outer waiter's arguments, the process id of the
// asking waiter it stands in for.
const ForAskerFlag = "--for-asker"

// ForRaceRunFlag marks an outer waiter whose asking waiter gates a race run.
// Its own arguments hold no command, so it says what kind it stands for, as
// abcd read it outside.
const ForRaceRunFlag = "--for-race-run"

// standsForRace reports whether args carry ForRaceRunFlag.
func standsForRace(args []string) bool {
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == ForRaceRunFlag {
			return true
		}
	}
	return false
}

// forAsker is the process id args carry in ForAskerFlag, 0 when they carry
// none.
func forAsker(args []string) int {
	for _, a := range args {
		if a == "--" {
			break
		}
		if v, ok := strings.CutPrefix(a, ForAskerFlag+"="); ok {
			if pid, err := strconv.Atoi(v); err == nil && pid > 1 {
				return pid
			}
		}
	}
	return 0
}

// StandIns is snap with each outer waiter read where its asking waiter stands:
// under that waiter's parent, with that waiter's children as its own. The
// asking waiter stays, as a process that runs nothing. Once the asking waiter
// runs its command, the outer waiter's own children, its mark among them, are
// read as no one's, so what the two run reads as that command alone. Only
// parents change, and only in a copy.
//
// An outer waiter speaks only for a process in its own parent abcd's tree:
// both are abcd, the parent is abcd, the asking waiter asks, descends from that
// parent, and neither of the two is beneath the other. Anything else is read as
// it sits. args is keyed by pid, the program name dropped, for the processes
// GateCandidates names.
func StandIns(snap Snapshot, args map[int][]string) Snapshot {
	var outers []int
	byPID := make(map[int]Proc, len(snap.Procs))
	for _, p := range snap.Procs {
		byPID[p.PID] = p
		if forAsker(args[p.PID]) != 0 {
			outers = append(outers, p.PID)
		}
	}
	sort.Ints(outers)
	stands := map[int]int{} // asking waiter to outer waiter
	for _, o := range outers {
		a := forAsker(args[o])
		outer, asker := byPID[o], byPID[a]
		parent := byPID[outer.PPID]
		_, claimed := stands[a]
		if claimed || a == o || outer.PPID <= 1 ||
			!isAbcdName(outer.Name) || !isAbcdName(parent.Name) || !isAbcdName(asker.Name) ||
			!isLoadWaiter(args[o]) || askingAs(args[a]) == "" ||
			!Descends(snap.Procs, a, parent.PID) || Descends(snap.Procs, a, o) || Descends(snap.Procs, o, a) {
			continue
		}
		stands[a] = o
	}
	if len(stands) == 0 {
		return snap
	}
	place := map[int]int{} // outer waiter to the parent it is read under
	for a, o := range stands {
		parent := byPID[a].PPID
		if above, ok := stands[parent]; ok {
			parent = above
		}
		place[o] = parent
	}
	// The outer waiters whose asking waiter now runs its command.
	running := map[int]bool{}
	for _, p := range snap.Procs {
		if o, ok := stands[p.PPID]; ok && !IsErrand(p, args) {
			running[o] = true
		}
	}
	procs := slices.Clone(snap.Procs)
	for i := range procs {
		if parent, ok := place[procs[i].PID]; ok {
			procs[i].PPID = parent
		} else if o, ok := stands[procs[i].PPID]; ok {
			procs[i].PPID = o
		} else if running[procs[i].PPID] {
			procs[i].PPID = 1
		}
	}
	snap.Procs = procs
	return snap
}
