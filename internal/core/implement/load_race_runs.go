package implement

import (
	"errors"
	"os"
	"runtime"
	"time"

	"github.com/intentdriven/abcd/internal/cienv"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// The race gate admits up to load.race_runs race runs of one account at once
// (raceRuns, iss-2612050804534648). At one, the default, it reads exactly as
// it did before the setting existed: any live race run, or race command's
// waiter running its command, shuts it. Above one, and only above one
// preflight at a time (with one the race gate opens at once and the first
// gate already runs one unit of work), a race gate or a race command's
// waiter is shut on race-run only while
//
//   - another account's race run is live: across accounts nothing changes,
//     one at a time apart from the narrow window the gate already has; or
//   - this account's live race runs, each counted once however many go test
//     processes it runs (machineload.RaceUnits), number the setting or more.
//
// Everything else that shuts the race gate still does: the load limit, the
// memory floor, a race waiter queued ahead (the queue order), and the race
// gate's hold, which keeps two openings of the account at least WaitSettle
// apart, a race command's hold included (raceHoldSettling). Each race stage
// takes at most the cores divided among the live race runs as its -p
// (PreflightRaceParallelism), read as the stage starts: the later of two
// shares the cores, the first keeps its -p, and the load limit and the
// spacing bound the pair.

// raceRunShuts reports whether the live racing (race runs and race
// commands' waiters, by pid) shut this wait on race-run, and notes why on res.
func raceRunShuts(req WaitRequest, res *WaitResult, snap machineload.Snapshot, args map[int][]string, racing []int) bool {
	if res.raceRuns <= 1 || res.Slots <= 1 || !(req.Race || raceCommandAtBothGates(req, res)) {
		return true
	}
	own := 0
	for _, unit := range machineload.RaceUnits(snap, req.Self, args, racing) {
		uid, ok := machineload.UnitUID(snap, unit)
		if !ok || uid != req.Self.UID {
			res.RaceRunsElsewhere = true
			continue
		}
		own++
	}
	if res.RaceRunsElsewhere {
		return true
	}
	if own >= res.raceRuns {
		res.RaceRunsFull = true
		return true
	}
	return false
}

// raceHoldSettling reports whether h, a hold of gate, keeps the race gate
// shut as a settle hold would, above one race run: a race command's hold ends
// once its race run starts (holdInForce), which with one race run at a time
// leaves that race run to shut the gate, but with more would let the next
// race run open seconds after it. So above one it lasts at least WaitSettle
// from its opening, never past its own end, so the load shows each race run
// before the next starts.
func raceHoldSettling(h WaitHolder, res *WaitResult, gate string, t time.Time) bool {
	if gate != GateRace || res.raceRuns <= 1 || res.Slots <= 1 {
		return false
	}
	end := h.Opened.Add(WaitSettle)
	if h.Until.Before(end) {
		end = h.Until
	}
	return t.Before(end)
}

// PreflightRaceParallelism is the -p a preflight's race stage takes
// (cmd/test-parallelism -race, and cmd/check-tests for its race stage after a
// wait): PreflightParallelism's, and above one race run at most the cores
// divided among the live race runs this one joins, of every account, each
// counted once (machineload.RaceUnits) with readArgs reading the go, make and
// abcd processes' arguments. It is read once, as the stage starts, so a race
// run joining one already live, or an older checkout's ungated race run,
// shares the cores with it, while the earlier keeps the -p it started with.
// At one race run it is PreflightParallelism's, unchanged. A
// table or arguments it cannot read leave PreflightParallelism's.
func PreflightRaceParallelism(getenv func(string) string, read func() (machineload.Snapshot, error), readArgs func([]int) (map[int][]string, error), self machineload.Self, slots, raceRuns int) int {
	if getenv == nil {
		getenv = os.Getenv
	}
	if read == nil {
		read = machineload.Read
	}
	if readArgs == nil {
		readArgs = machineload.ReadArgs
	}
	if raceRuns <= 1 {
		return PreflightParallelism(getenv, read, slots)
	}
	if _, ci := cienv.Runner(getenv); ci {
		return runtime.GOMAXPROCS(0)
	}
	snap, err := read()
	if !snap.HasLoad || (err != nil && errors.Is(err, machineload.ErrUnsupported)) {
		return runtime.GOMAXPROCS(0)
	}
	p := machineload.GoTestParallelism(snap, slots)
	if !snap.HasProcs {
		return p
	}
	args, err := readArgs(machineload.GateCandidates(snap, self))
	if err != nil {
		return p
	}
	// A served waiter is read where the waiter it stands in for is, as the
	// gate reads it, so its race run counts once.
	snap = machineload.StandIns(snap, args)
	runs := machineload.RaceRuns(snap, self, args)
	racing := append(runs, machineload.RaceCommandWaiters(snap, self, args)...)
	live := len(machineload.RaceUnits(snap, self, args, racing))
	cores := snap.Cores
	if cores < 1 {
		cores = runtime.NumCPU()
	}
	return min(p, max(1, cores/(live+1)))
}
