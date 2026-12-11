package implement

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	refcode "github.com/intentdriven/abcd/internal/core/refusal"
)

// A machine limit's run-time effective value (iss-2612111730242945,
// dcn-2612111730178396): an agent may move a limit only in the safer
// direction, a lower ceiling or a floor that shuts sooner, and back up to the
// person's value, never past it. The value lives in abcd's run state,
// ~/.abcd.noindex/run/limits.json, never in the person's config.json, and the
// load gate reads the safer of the two.

// putRunLimits writes ~/.abcd.noindex/run/limits.json under home by hand, as
// an agent's file tool could.
func putRunLimits(t *testing.T, home, body string) {
	t.Helper()
	dir := abcdhome.Path(home, "run")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "limits.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTheGateReadsTheSaferOfThePersonsLimitAndTheRunsValue: the run's value
// lowers a ceiling and never raises one, for the first gate and the race
// gate alike, and makes the memory floor shut sooner, never later.
func TestTheGateReadsTheSaferOfThePersonsLimitAndTheRunsValue(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3, "race_runs": 2, "narrow_runs": 6, "memory_floor_macos": "critical", "memory_floor_linux": 20}}`)
	putRunLimits(t, home, `{"schema_version": 1, "limits": {"load.preflights": "1", "load.race_runs": "1", "load.narrow_runs": "2", "load.memory_floor_macos": "warn", "load.memory_floor_linux": "5"}}`)
	if n, _, _, err := PreflightSlots(noEnv, home); err != nil || n != 1 {
		t.Errorf("PreflightSlots = %d, %v; want the run's 1 under the person's 3", n, err)
	}
	if n, _, err := RaceRuns(noEnv, home); err != nil || n != 1 {
		t.Errorf("RaceRuns = %d, %v; want the run's 1 under the person's 2", n, err)
	}
	if n, _, err := narrowRuns(home); err != nil || n != 2 {
		t.Errorf("narrowRuns = %d, %v; want the run's 2 under the person's 6", n, err)
	}
	floor, _, err := memoryFloorAt(home, "")
	if err != nil || floor.Level != "warn" || floor.StallPct != 5 {
		t.Errorf("memoryFloorAt = %+v, %v; want warn and 5%% from the run", floor, err)
	}

	// A value an agent wrote past the person's is never read past it.
	putRunLimits(t, home, `{"schema_version": 1, "limits": {"load.preflights": "4", "load.race_runs": "2", "load.memory_floor_linux": "50"}}`)
	if n, _, _, err := PreflightSlots(noEnv, home); err != nil || n != 3 {
		t.Errorf("PreflightSlots = %d, %v; want the person's 3, never the run's 4", n, err)
	}
	if floor, _, err := memoryFloorAt(home, ""); err != nil || floor.StallPct != 20 || floor.Level != "critical" {
		t.Errorf("memoryFloorAt = %+v, %v; want the person's own floor", floor, err)
	}
}

// TestSetRunLimitMovesOnlyTheSaferWay: the verb's core writes a safer value
// owner-only into the run state, leaves the person's config.json alone, and
// refuses a value past the person's (implement/limit-past-person) and a
// choice or an unknown key (implement/limit-not-movable), writing nothing.
func TestSetRunLimitMovesOnlyTheSaferWay(t *testing.T) {
	home := t.TempDir()
	const person = `{"load": {"preflights": 3}}`
	writeMachineConfig(t, home, person)
	res, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Value: "2"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Effective != "2" || res.Person != "3" {
		t.Errorf("result = %+v; want effective 2 under the person's 3", res)
	}
	path := abcdhome.Path(home, "run", "limits.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Errorf("the run state's mode is %v, want owner-only", info.Mode().Perm())
	}
	if got, _ := os.ReadFile(abcdhome.Path(home, "config.json")); string(got) != person {
		t.Errorf("the person's config.json changed: %s", got)
	}
	if n, _, _, _ := PreflightSlots(noEnv, home); n != 2 {
		t.Errorf("the gate reads %d, want 2", n)
	}

	before, _ := os.ReadFile(path)
	for _, c := range []struct {
		key, value string
		code       refcode.Code
	}{
		{PreflightSlotsKey, "4", refcode.ImplementLimitPastPerson},
		{PreflightSlotsKey, "0", refcode.ImplementLimitPastPerson},
		{MemoryFloorLinuxKey, "11", refcode.ImplementLimitPastPerson},
		{"facilitator.mode", "auto", refcode.ImplementLimitNotMovable},
		{"oracle.backend", "x", refcode.ImplementLimitNotMovable},
		{"load.nonsense", "1", refcode.ImplementLimitNotMovable},
	} {
		_, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: c.key, Value: c.value})
		if got := refcode.CodeOf(err); got != c.code {
			t.Errorf("%s %s: code %q (%v), want %q", c.key, c.value, got, err, c.code)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Errorf("a refused move wrote the run state:\n%s", after)
	}

	// Back up to the person's value, and reset.
	if _, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Value: "3"}); err != nil {
		t.Errorf("back to the person's value: %v", err)
	}
	if _, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); strings.Contains(string(got), PreflightSlotsKey) {
		t.Errorf("a reset left the key in the run state: %s", got)
	}
}

// TestRunLimitsListsEveryMovableLimit: the bare listing names each limit
// with the person's value and the one the gate reads.
func TestRunLimitsListsEveryMovableLimit(t *testing.T) {
	home := t.TempDir()
	putRunLimits(t, home, `{"schema_version": 1, "limits": {"load.memory_floor_linux": "4"}}`)
	views, err := RunLimits(noEnv, home)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]RunLimitView{}
	for _, v := range views {
		seen[v.Key] = v
	}
	for _, k := range []string{PreflightSlotsKey, RaceRunsKey, NarrowRunsKey, MemoryFloorMacOSKey, MemoryFloorLinuxKey} {
		if _, ok := seen[k]; !ok {
			t.Errorf("the listing leaves out %s", k)
		}
	}
	if v := seen[MemoryFloorLinuxKey]; v.Effective != "4" || v.Person != "10" {
		t.Errorf("memory floor = %+v; want 4 under the person's 10", v)
	}
	var bad *RunLimitError
	if _, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: "matrix.spend_cap", Value: "1"}); !errors.As(err, &bad) {
		t.Errorf("the spend cap: err = %v, want a refusal", err)
	}
}
