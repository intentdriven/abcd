package implement

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// How many preflights the first gate admits at once, each as one whole run
// (iss-2610161639025702), one race stage able to run beside them
// (iss-2610282016250805), is a setting of the person's own machine, never of
// a checkout: a repository that could raise it could raise the machine's load
// for every account on it.
// So it is read from two places only, the first that holds it winning:
//
//   - ABCD_LOAD_PREFLIGHTS in the waiter's own environment, so a measured
//     trial can raise it without editing a file;
//   - load.preflights in ~/.abcd.noindex/config.json, the machine layer of the
//     layered configuration, loaded alone (layered.MachineRoots), so the
//     guarded read refuses a file that is not a regular file this account
//     owns and nobody else can write, and a home inside a git working tree
//     that is not the account's own is not read at all, exactly as for every
//     machine setting.
//
// Absent from both it is one, and every gate reads as it did before the
// setting existed. A value from either place that is not a whole number from
// one to MaxPreflightSlots is refused naming where it was set, never replaced
// by the default: a setting that silently did less than it says is the
// failure the layered reader exists to close.
//
// A machine config.json that cannot be read for the count at all (writable by
// others, not valid JSON, a load that is not an object) is read past instead,
// with a note naming the file: the count is the default, one. The gate never
// read that file before the setting existed, so refusing there would stop
// every make preflight of a person who never set the count, for a file that
// holds other settings. A key under load that nothing reads is named in the
// note too, and a usable load.preflights beside it still counts. A later step
// derives the count from the machine's resources instead
// (iss-2610161756384596).

// PreflightSlotsEnv is the environment variable a trial sets the count with.
const PreflightSlotsEnv = "ABCD_LOAD_PREFLIGHTS"

// PreflightSlotsKey is the machine configuration key.
const PreflightSlotsKey = "load.preflights"

// MaxPreflightSlots bounds the count. The product thinker approved a measured
// trial of two preflights at once (dcn-2610161814279204), and on 2026-10-28
// asked for the machine's capacity to be used, so four is the most either
// place may set: one race run at a time (the race gate) and the load limit
// stay the bounds, each stage's -p is the cores divided among the slots
// (machineload.GoTestParallelism), and the count is the person's own setting.
// A larger value is refused saying so (slotsRangeError).
const MaxPreflightSlots = 4

// slotsRangeError is the refusal of a count outside one to MaxPreflightSlots.
func slotsRangeError(n int) error {
	if n > MaxPreflightSlots {
		return fmt.Errorf("the first gate admits at most %d preflights at once (want a whole number from 1 to %d)",
			MaxPreflightSlots, MaxPreflightSlots)
	}
	return fmt.Errorf("want a whole number from 1 to %d", MaxPreflightSlots)
}

// Where the count came from.
const (
	SlotsDefault = "default"
	SlotsMachine = "machine"
	SlotsEnv     = "env"
	// SlotsRun is the run's effective value, lower than the person's
	// (load_limits.go).
	SlotsRun = "run"
)

// slotsSetting is the setting a count from src was read from, as a message
// names it.
func slotsSetting(src string) string {
	if src == SlotsEnv {
		return PreflightSlotsEnv
	}
	return PreflightSlotsKey
}

// The gates a waiter waits at.
const (
	// GateTests is the first gate, before any of a preflight's stages.
	GateTests = "tests"
	// GateRace is the race gate, before the race stage (--race-gate).
	GateRace = "race"
	// GateNarrow is a narrow run's own gate (load_narrow.go).
	GateNarrow = "narrow"
)

// preflightSlots resolves how many preflights the first gate admits at once,
// where that came from, and a note when the machine's config.json was read
// past (machineConfigNote), for the account whose home is home. It reads
// getenv and the machine's config.json, and no repository file. It is the
// count the first gate admits by: WaitLoad reads it at every look.
//
// The run's effective value (RunLimitsFileRel) lowers it and never raises it:
// the count is the lower of the two, with SlotsRun as its source when the
// run's is the lower (dcn-2612111730178396). That value is for admission
// alone. Everything derived inversely from the count (the disk floor, a
// stage's -p, the race-gate shortcut that trusts the first gate to have run
// one preflight at a time) reads PersonPreflightSlots instead, so that
// lowering the count while runs admitted under the person's are still going
// never gives those runs more of the machine or lowers the floor beneath them.
func preflightSlots(getenv func(string) string, home string) (int, string, string, error) {
	n, src, note, err := PersonPreflightSlots(getenv, home)
	if err != nil {
		return n, src, note, err
	}
	n, src = runLowered(home, PreflightSlotsKey, n, src)
	return n, src, note, nil
}

// runLowered is the count n from src, lowered to the run's effective value of
// key when that is the lower, with SlotsRun as its source then.
func runLowered(home, key string, n int, src string) (int, string) {
	if eff, ok := runCeiling(home, key); ok && eff < n {
		return eff, SlotsRun
	}
	return n, src
}

// GatePreflightSlots is how many whole preflight runs the gate admits at once
// now: the person's count, lowered to the run's. It is for a reader asking
// whether the gate is full; a bound that grows as the count falls reads
// PersonPreflightSlots.
func GatePreflightSlots(getenv func(string) string, home string) (int, string, string, error) {
	return preflightSlots(getenv, home)
}

// PersonPreflightSlots is the person's own count, from the environment, the
// machine's config.json or the default, before the run's effective value. A
// bound that grows as the count falls reads this, never preflightSlots: the
// disk floor (diskFloorAt, and WaitLoad's at each look), the -p of a stage
// (cmd/test-parallelism, cmd/check-tests, PreflightParallelism) and the
// race-gate shortcut. The run's value may only ever make the gate admit
// fewer; it must not make what was admitted take more.
func PersonPreflightSlots(getenv func(string) string, home string) (int, string, string, error) {
	if v := strings.TrimSpace(getenv(PreflightSlotsEnv)); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			n = 0
		}
		if n < 1 || n > MaxPreflightSlots {
			return 0, "", "", fmt.Errorf("%s is %q: %w", PreflightSlotsEnv, layered.BoundKey(v), slotsRangeError(n))
		}
		return n, SlotsEnv, "", nil
	}
	roots, _ := layered.MachineRoots(home)
	if roots.HomeRefused {
		// Its own note, not MachineRoots': the wait refuses such a home
		// before reading this (WaitLoad), and test-parallelism reads it too.
		return 1, SlotsDefault, fmt.Sprintf("HOME lies inside a git working tree and is not this account's home, so %s is not read for %s and one preflight at a time applies",
			layered.Config.MachineOrigin(), PreflightSlotsKey), nil
	}
	stack, err := layered.Load(layered.Config, roots)
	if err != nil {
		return 1, SlotsDefault, machineConfigNote(err), nil
	}
	if _, err := stack.Lookup(PreflightSlotsKey); err != nil {
		return 1, SlotsDefault, machineConfigNote(err), nil
	}
	claimErr := stack.Claim("load", loadKeys...)
	v, err := layered.Get(stack, PreflightSlotsKey, 1, func(n int) error {
		if n < 1 || n > MaxPreflightSlots {
			return slotsRangeError(n)
		}
		return nil
	})
	if err != nil {
		return 0, "", "", fmt.Errorf("the load gate stops rather than guess how many preflights the first gate admits at once: %w", err)
	}
	if v.Layer == layered.Machine {
		note := ""
		if claimErr != nil {
			note = fmt.Sprintf("the machine configuration %s holds a key under load that nothing reads (%v); %s is %d as set there",
				layered.Config.MachineOrigin(), claimErr, PreflightSlotsKey, v.V)
		}
		return v.V, SlotsMachine, note, nil
	}
	if claimErr != nil {
		return v.V, SlotsDefault, machineConfigNote(claimErr), nil
	}
	return v.V, SlotsDefault, "", nil
}

// machineConfigNote says why the machine config.json was read past for the
// count, naming the file, the cause and how to fix it.
func machineConfigNote(err error) string {
	file := layered.Config.MachineOrigin()
	return fmt.Sprintf("the machine configuration %s cannot be read for %s (%v), so one preflight at a time applies, and one race run at a time; "+
		"to set it, keep %s a regular file you own that nobody else can write (chmod go-w %s), holding one valid JSON object whose \"load\" names no key but \"preflights\" (a whole number from 1 to %d), \"race_runs\" (a whole number from 1 to %d), \"narrow_runs\", \"memory_floor_macos\", \"memory_floor_linux\" and \"go_cache_limit_gib\"",
		file, PreflightSlotsKey, err, file, file, MaxPreflightSlots, MaxRaceRuns)
}

// How many race stages the race gate admits at once within one account is a
// setting of the person's own machine too, read exactly as load.preflights
// is and from the same two places only: RaceRunsEnv in the waiter's own
// environment, for a trial, then load.race_runs in ~/.abcd.noindex/config.json
// (layered.MachineRoots, the guarded read), never a repository file, so a
// checkout cannot raise it (iss-2612050804534648). Absent from both it is one,
// and every gate reads as it did before the setting existed. A value that is
// not a whole number from one to MaxRaceRuns is refused naming where it was
// set; a config.json that cannot be read is read past at one, and
// preflightSlots, read at the same look, names the file, as narrowRuns does.
//
// It counts only above one preflight at a time: with one, the race gate opens
// at once (the first gate already runs one unit of work at a time) and the
// first gate is shut by every race run, so a second race run never starts
// within the account whatever this says.

// RaceRunsEnv is the environment variable a trial sets the race runs with.
const RaceRunsEnv = "ABCD_LOAD_RACE_RUNS"

// RaceRunsKey is the machine configuration key.
const RaceRunsKey = "load.race_runs"

// MaxRaceRuns bounds the race runs. One race run at a time came after
// 2026-10-11, when four race runs started together on 16 cores; two, started
// at least WaitSettle apart under the load limit, the later sharing the cores
// (PreflightRaceParallelism), is the most either place may set.
const MaxRaceRuns = 2

// raceRunsRangeError is the refusal of a count outside one to MaxRaceRuns.
func raceRunsRangeError(n int) error {
	if n > MaxRaceRuns {
		return fmt.Errorf("the race gate admits at most %d race runs at once (want a whole number from 1 to %d)", MaxRaceRuns, MaxRaceRuns)
	}
	return fmt.Errorf("want a whole number from 1 to %d", MaxRaceRuns)
}

// raceRuns resolves how many race runs of this account the race gate admits
// at once, and where that came from (SlotsDefault, SlotsMachine or SlotsEnv),
// for the account whose home is home. It reads getenv and the machine's
// config.json, and no repository file. WaitLoad reads it at every look beside
// preflightSlots, for admission.
// The run's effective value lowers it as it lowers preflightSlots, and as
// there, for admission alone: a race stage's -p (cmd/test-parallelism -race,
// cmd/check-tests, PreflightRaceParallelism) reads PersonRaceRuns, since at
// one race run that -p skips the division among the live race runs.
func raceRuns(getenv func(string) string, home string) (int, string, error) {
	n, src, err := PersonRaceRuns(getenv, home)
	if err != nil {
		return n, src, err
	}
	n, src = runLowered(home, RaceRunsKey, n, src)
	return n, src, nil
}

// PersonRaceRuns is the person's own race runs, before the run's value: the
// count a race stage's -p reads (PreflightRaceParallelism), so a run-lowered
// value never lets a race stage admitted beside a live one skip sharing the
// cores with it.
func PersonRaceRuns(getenv func(string) string, home string) (int, string, error) {
	if v := strings.TrimSpace(getenv(RaceRunsEnv)); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			n = 0
		}
		if n < 1 || n > MaxRaceRuns {
			return 0, "", fmt.Errorf("%s is %q: %w", RaceRunsEnv, layered.BoundKey(v), raceRunsRangeError(n))
		}
		return n, SlotsEnv, nil
	}
	roots, _ := layered.MachineRoots(home)
	if roots.HomeRefused {
		return 1, SlotsDefault, nil
	}
	stack, err := layered.Load(layered.Config, roots)
	if err != nil {
		return 1, SlotsDefault, nil
	}
	if _, err := stack.Lookup(RaceRunsKey); err != nil {
		return 1, SlotsDefault, nil
	}
	_ = stack.Claim("load", loadKeys...)
	v, err := layered.Get(stack, RaceRunsKey, 1, func(n int) error {
		if n < 1 || n > MaxRaceRuns {
			return raceRunsRangeError(n)
		}
		return nil
	})
	if err != nil {
		return 0, "", fmt.Errorf("the load gate stops rather than guess how many race runs the race gate admits at once: %w", err)
	}
	if v.Layer == layered.Machine {
		return v.V, SlotsMachine, nil
	}
	return v.V, SlotsDefault, nil
}
