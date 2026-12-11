package implement

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// limitsBody is a run state holding each key and value in kv, every one set
// at at.
func limitsBody(t *testing.T, at time.Time, kv ...string) string {
	t.Helper()
	limits := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		limits[kv[i]] = map[string]any{"value": kv[i+1], "set_at": at}
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "limits": limits})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestTheGateReadsTheSaferOfThePersonsLimitAndTheRunsValue: the run's value
// lowers a ceiling and never raises one, for the first gate and the race
// gate alike, and makes the memory floor shut sooner, never later.
func TestTheGateReadsTheSaferOfThePersonsLimitAndTheRunsValue(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3, "race_runs": 2, "narrow_runs": 6, "memory_floor_macos": "critical", "memory_floor_linux": 20}}`)
	putRunLimits(t, home, limitsBody(t, time.Now(), "load.preflights", "1", "load.race_runs", "1", "load.narrow_runs", "2", "load.memory_floor_macos", "warn", "load.memory_floor_linux", "5"))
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
	putRunLimits(t, home, limitsBody(t, time.Now(), "load.preflights", "4", "load.race_runs", "2", "load.memory_floor_linux", "50"))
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
	putRunLimits(t, home, limitsBody(t, time.Now(), "load.memory_floor_linux", "4"))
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

// TestARunLimitLapsesAfterADay (dcn-2612111730178396's fix round): each run
// value carries when it was set, and one set more than RunLimitTTL ago, or
// stamped in the future, is ignored, so a value a session left behind does
// not hold the gate below the person's figure for good.
func TestARunLimitLapsesAfterADay(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3}}`)
	now := time.Now()
	for _, c := range []struct {
		name string
		at   time.Time
		want int
	}{
		{"set an hour ago", now.Add(-time.Hour), 1},
		{"set a day and an hour ago", now.Add(-RunLimitTTL - time.Hour), 3},
		{"stamped an hour ahead", now.Add(time.Hour), 3},
		{"never stamped", time.Time{}, 3},
	} {
		putRunLimits(t, home, limitsBody(t, c.at, PreflightSlotsKey, "1"))
		if n, _, _, err := PreflightSlots(noEnv, home); err != nil || n != c.want {
			t.Errorf("%s: PreflightSlots = %d, %v; want %d", c.name, n, err, c.want)
		}
	}
	// A move stamps the value now, and the listing says when it lapses.
	if _, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Value: "2"}); err != nil {
		t.Fatal(err)
	}
	views, err := RunLimits(noEnv, home)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range views {
		if v.Key != PreflightSlotsKey {
			continue
		}
		if v.Applies != "2" || v.Until == nil || v.Until.Before(now.Add(RunLimitTTL-time.Minute)) || v.Until.After(time.Now().Add(RunLimitTTL)) {
			t.Errorf("the listing reads %+v; want 2, lapsing a day from now", v)
		}
	}
}

// TestARunStateThatCannotBeTrustedLeavesThePersonsLimit: a run state that
// does not parse, that is a symbolic link, or that someone else may write is
// read as absent by the gate, so the person's value applies; the listing and
// a move refuse it rather than write over it.
func TestARunStateThatCannotBeTrustedLeavesThePersonsLimit(t *testing.T) {
	for _, c := range []struct {
		name string
		lay  func(t *testing.T, home, path string)
	}{
		{"malformed", func(t *testing.T, home, _ string) { putRunLimits(t, home, `{"limits": `) }},
		{"symlinked", func(t *testing.T, home, path string) {
			putRunLimits(t, home, "")
			elsewhere := filepath.Join(t.TempDir(), "limits.json")
			if err := os.WriteFile(elsewhere, []byte(limitsBody(t, time.Now(), PreflightSlotsKey, "1")), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, path); err != nil {
				t.Fatal(err)
			}
		}},
		{"group-writable", func(t *testing.T, home, path string) {
			putRunLimits(t, home, limitsBody(t, time.Now(), PreflightSlotsKey, "1"))
			if err := os.Chmod(path, 0o620); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			writeMachineConfig(t, home, `{"load": {"preflights": 3}}`)
			path := abcdhome.Path(home, "run", "limits.json")
			c.lay(t, home, path)
			if n, _, _, err := PreflightSlots(noEnv, home); err != nil || n != 3 {
				t.Errorf("PreflightSlots = %d, %v; want the person's 3", n, err)
			}
			if _, err := RunLimits(noEnv, home); err == nil {
				t.Error("the listing read a run state it cannot trust")
			}
			if _, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Value: "2"}); err == nil {
				t.Error("a move wrote over a run state it cannot trust")
			}
		})
	}
}
