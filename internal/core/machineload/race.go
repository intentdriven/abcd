package machineload

import (
	"sort"
	"strconv"
	"strings"
)

// The waiter (`abcd implement load --wait`, iss-2610111826193257) holds its gate
// shut while another `go test -race` run is live. It judges that from the
// process table and each candidate's argv, never from a pattern over a command
// line: on 2026-10-11 a hand-written waiter, `pgrep -f "go test -race"`, matched
// its own shell, whose command line carried that very string, and so never
// opened. Here a race run is a process the kernel records as executing go
// (Proc.Name) whose go command is `test` with the -race flag, and the waiter's
// own process and every ancestor of it are never candidates.

// GoProgram is the base name of the go command's executable, as the process
// table names it (Proc.Name, the kernel's record of what was executed, never a
// word of a command line).
const GoProgram = "go"

// maxLineage bounds every walk up the parent chain, so a torn snapshot whose
// parent links form a cycle ends.
const maxLineage = 4096

// goCommand is a go command's arguments from its command word on: args are its
// arguments after the program name, and its own leading `-C dir` is skipped.
func goCommand(args []string) []string {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "-C" || a == "--C" {
			i += 2
			continue
		}
		if strings.HasPrefix(a, "-C=") || strings.HasPrefix(a, "--C=") {
			i++
			continue
		}
		break
	}
	return args[min(i, len(args)):]
}

// testFlags returns the arguments of a go command that starts a test run:
// args are the go command's arguments after the program name, the command word
// (goCommand) must be `test`, and the run's own arguments end at `-args`,
// which hands everything after it to the test binary. ok is false for any
// other go command.
func testFlags(args []string) (flags []string, ok bool) {
	words := goCommand(args)
	if len(words) == 0 || words[0] != "test" {
		return nil, false
	}
	rest := words[1:]
	for j, a := range rest {
		if a == "-args" || a == "--args" {
			return rest[:j], true
		}
	}
	return rest, true
}

// isRaceTest reports whether args, a go command's arguments after the program
// name, start a test run (testFlags) with the race detector: -race (or --race,
// or -race=<true>) among the run's own arguments.
// `go run ./cmd/abcd implement load --wait -- go test -race` is therefore not a
// race run: its subcommand is `run`, and `test -race` are its program's words.
func isRaceTest(args []string) bool {
	flags, ok := testFlags(args)
	if !ok {
		return false
	}
	for _, a := range flags {
		flag := strings.TrimPrefix(strings.TrimPrefix(a, "-"), "-")
		if flag == a {
			continue
		}
		if flag == "race" {
			return true
		}
		if v, ok := strings.CutPrefix(flag, "race="); ok {
			if b, err := strconv.ParseBool(v); err == nil && b {
				return true
			}
		}
	}
	return false
}

// ancestry returns pid and every ancestor of it the process table holds.
func lineage(procs []Proc, pid int) map[int]bool {
	byPID := make(map[int]Proc, len(procs))
	for _, p := range procs {
		byPID[p.PID] = p
	}
	out := map[int]bool{}
	for hops := 0; pid > 0 && !out[pid] && hops < maxLineage; hops++ {
		out[pid] = true
		p, ok := byPID[pid]
		if !ok {
			break
		}
		pid = p.PPID
	}
	return out
}

// Descends reports whether pid is a descendant of ancestor (a process is not
// its own descendant).
func Descends(procs []Proc, pid, ancestor int) bool {
	if pid == ancestor {
		return false
	}
	return lineage(procs, pid)[ancestor]
}

// raceCandidates returns, in pid order, the processes a race run could be: those
// executing go, outside self's process and its ancestors. Only these are asked
// for their arguments.
func raceCandidates(snap Snapshot, self Self) []int {
	chain := lineage(snap.Procs, self.PID)
	var out []int
	for _, p := range snap.Procs {
		if p.Name == GoProgram && !chain[p.PID] {
			out = append(out, p.PID)
		}
	}
	sort.Ints(out)
	return out
}

// RaceRuns returns, in pid order, the candidates whose arguments (args, keyed by
// pid, the program name dropped) start a race run. A candidate with no
// arguments read (gone by the time they were asked for) is not one.
func RaceRuns(snap Snapshot, self Self, args map[int][]string) []int {
	var out []int
	for _, pid := range raceCandidates(snap, self) {
		if a, ok := args[pid]; ok && isRaceTest(a) {
			out = append(out, pid)
		}
	}
	return out
}

// UngatedTests returns, in pid order, the candidates whose arguments start a
// go test run, with any flags, that no gate admitted (iss-2610241130157455):
// no ancestor of it is a make preflight or a waiter (`abcd implement load
// --wait`). Those are the gate's own work: a waiter runs its command once
// admitted, and a preflight waits at its gate once, as one whole run, before
// any of its stages. A records-only preflight's shorter rule waits at no
// gate, and its tests, beneath its make, are not named either. Any other run
// adds to the load the gate waits on without ever waiting itself, so the
// waiter names it beside the load. It shuts nothing.
func UngatedTests(snap Snapshot, self Self, args map[int][]string) []int {
	byPID := make(map[int]Proc, len(snap.Procs))
	for _, p := range snap.Procs {
		byPID[p.PID] = p
	}
	var out []int
	for _, pid := range raceCandidates(snap, self) {
		a, ok := args[pid]
		if !ok {
			continue
		}
		if _, ok := testFlags(a); !ok {
			continue
		}
		gated := false
		for anc := range lineage(snap.Procs, pid) {
			p := byPID[anc]
			if anc != pid && ((isMakeName(p.Name) && isPreflightMake(args[anc])) || (isAbcdName(p.Name) && (isLoadWaiter(args[anc]) || askingAs(args[anc]) != ""))) {
				gated = true
				break
			}
		}
		if !gated {
			out = append(out, pid)
		}
	}
	return out
}

// RaceUnits groups racing, the race runs and race commands' waiters a look
// found live (RaceRuns, RaceCommandWaiters), into the race runs they are, so
// a count of them counts one per run however many go test processes it
// starts: a preflight's race stage runs one go test per split package within
// its -p (internal/testreuse), and a race command's waiter is live beside the
// go test it started. Each pid belongs to the nearest process at or above it
// that is a waiter running its command (abcd's `implement load --wait`, not a
// race gate's waiter, which runs nothing) or a make preflight, and to itself
// when none is, so an ungated race run counts once per go test, never fewer.
// The nearest, not the outermost, so two runs never collapse into one through
// a shared ancestor further up. A unit that is self or an ancestor of it is
// self's own work and is left out. The units are returned in pid order.
func RaceUnits(snap Snapshot, self Self, args map[int][]string, racing []int) []int {
	if len(racing) == 0 {
		return nil
	}
	byPID := make(map[int]Proc, len(snap.Procs))
	for _, p := range snap.Procs {
		byPID[p.PID] = p
	}
	chain := lineage(snap.Procs, self.PID)
	seen := map[int]bool{}
	var out []int
	for _, r := range racing {
		unit := r
		visited := map[int]bool{}
		for pid, hops := r, 0; pid > 0 && !visited[pid] && hops < maxLineage; hops++ {
			visited[pid] = true
			p, ok := byPID[pid]
			if !ok {
				break
			}
			a, read := args[pid]
			if read && ((isAbcdName(p.Name) && isLoadWaiter(a) && !isRaceWaiter(a)) || (isMakeName(p.Name) && isPreflightMake(a))) {
				unit = pid
				break
			}
			pid = p.PPID
		}
		if chain[unit] || seen[unit] {
			continue
		}
		seen[unit] = true
		out = append(out, unit)
	}
	sort.Ints(out)
	return out
}

// UnitUID is the effective uid of pid in snap, and false when the snapshot
// does not hold it.
func UnitUID(snap Snapshot, pid int) (uint32, bool) {
	for _, p := range snap.Procs {
		if p.PID == pid {
			return p.UID, true
		}
	}
	return 0, false
}
