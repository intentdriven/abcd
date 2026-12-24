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
	if n, _, _, err := preflightSlots(noEnv, home); err != nil || n != 1 {
		t.Errorf("preflightSlots = %d, %v; want the run's 1 under the person's 3", n, err)
	}
	if n, _, err := raceRuns(noEnv, home); err != nil || n != 1 {
		t.Errorf("raceRuns = %d, %v; want the run's 1 under the person's 2", n, err)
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
	if n, _, _, err := preflightSlots(noEnv, home); err != nil || n != 3 {
		t.Errorf("preflightSlots = %d, %v; want the person's 3, never the run's 4", n, err)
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
	if n, _, _, _ := preflightSlots(noEnv, home); n != 2 {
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
		if n, _, _, err := preflightSlots(noEnv, home); err != nil || n != c.want {
			t.Errorf("%s: preflightSlots = %d, %v; want %d", c.name, n, err, c.want)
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
			if n, _, _, err := preflightSlots(noEnv, home); err != nil || n != 3 {
				t.Errorf("preflightSlots = %d, %v; want the person's 3", n, err)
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

// TestAResetReplacesARunStateThatDoesNotParse (iss-2612130557348586): a run
// state read safely that does not parse is replaced whole by a reset, with one
// holding no run value, and the result says so; the person's values then
// apply. One that parses is never reported as replaced.
func TestAResetReplacesARunStateThatDoesNotParse(t *testing.T) {
	entry := `{"value": "1", "set_at": "` + time.Now().UTC().Format(time.RFC3339) + `"}`
	for _, c := range []struct{ name, body string }{
		{"cut off", `{"schema_version": 1, "limits": {"load.race_runs": ` + entry + `, "load.pre`},
		{"no JSON at all", "not a run state\n"},
		{"empty", ""},
		{"another shape", `{"schema_version": 1, "limits": ["load.race_runs"]}`},
		{"one entry of another shape", `{"schema_version": 1, "limits": {"load.race_runs": ` + entry + `, "load.preflights": 1}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			writeMachineConfig(t, home, `{"load": {"preflights": 3, "race_runs": 2}}`)
			putRunLimits(t, home, c.body)
			res, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true})
			if err != nil {
				t.Fatalf("the reset: %v", err)
			}
			if !res.Reset || !res.ReplacedUnparsed || res.Effective != "" || res.Applies != "3" {
				t.Errorf("result = %+v; want a reset that replaced the file, the person's 3 applying", res)
			}
			path := abcdhome.Path(home, "run", "limits.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var doc runLimitsDoc
			if err := json.Unmarshal(raw, &doc); err != nil || doc.SchemaVersion != runLimitsSchema || len(doc.Limits) != 0 {
				t.Errorf("the run state reads %+v, %v; want schema %d and no run value", doc, err, runLimitsSchema)
			}
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != abcdhome.FileMode {
				t.Errorf("the run state's mode: %v, %v; want %v", info, err, abcdhome.FileMode)
			}
			views, err := RunLimits(noEnv, home)
			if err != nil {
				t.Fatalf("the listing after the reset: %v", err)
			}
			for _, v := range views {
				if v.Effective != "" || v.Applies != v.Person {
					t.Errorf("%+v; want the person's value and no run value", v)
				}
			}
			// The next reset finds a file that parses, and replaces nothing.
			if res, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true}); err != nil || res.ReplacedUnparsed {
				t.Errorf("a second reset = %+v, %v; want no replacement", res, err)
			}
		})
	}
}

// TestAResetKeepsTheOtherValuesOfARunStateThatParses: only a file that does
// not parse is replaced whole. One of another schema version still parses, so
// a reset takes its one key out and keeps the rest.
func TestAResetKeepsTheOtherValuesOfARunStateThatParses(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3, "race_runs": 2}}`)
	body := limitsBody(t, time.Now(), PreflightSlotsKey, "1", RaceRunsKey, "1")
	putRunLimits(t, home, strings.Replace(body, `"schema_version":1`, `"schema_version":7`, 1))
	res, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true})
	if err != nil || res.ReplacedUnparsed {
		t.Fatalf("the reset = %+v, %v; want one that replaced nothing", res, err)
	}
	limits, err := readRunLimits(home)
	if err != nil || len(limits) != 1 || limits[RaceRunsKey].Value != "1" {
		t.Errorf("the run state holds %+v, %v; want load.race_runs 1 alone", limits, err)
	}
}

// TestAReplacedRunStateIsSaidWhenThePersonsValueCannotBeRead: the replacement
// ends run values the reset did not name, so an error after it still says so.
func TestAReplacedRunStateIsSaidWhenThePersonsValueCannotBeRead(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 99}}`)
	putRunLimits(t, home, "{")
	_, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true})
	if err == nil || !strings.Contains(err.Error(), "was replaced") || !strings.Contains(err.Error(), PreflightSlotsKey) {
		t.Errorf("err = %v; want the person's bad value named and the replacement said", err)
	}
	if _, err := readRunLimits(home); err != nil {
		t.Errorf("the run state after the reset: %v", err)
	}
}

// TestARunStateThatDoesNotParseIsRefusedWithTheWayOut: a set and the listing
// still refuse such a file, untouched, and name the command that clears it;
// a key no agent moves is refused before the file is looked at.
func TestARunStateThatDoesNotParseIsRefusedWithTheWayOut(t *testing.T) {
	const garbage = `{"limits": `
	home := t.TempDir()
	putRunLimits(t, home, garbage)
	_, setErr := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: RaceRunsKey, Value: "1"})
	_, listErr := RunLimits(noEnv, home)
	for _, c := range []struct {
		name string
		err  error
		hint string
	}{
		{"a set", setErr, "abcd implement load limit <key> --reset"},
		{"the listing", listErr, "abcd implement load limit " + PreflightSlotsKey + " --reset"},
	} {
		if c.err == nil {
			t.Errorf("%s read a run state that does not parse", c.name)
			continue
		}
		for _, want := range []string{abcdhome.Display(RunLimitsFileRel), "does not parse", c.hint, "every run value in it"} {
			if !strings.Contains(c.err.Error(), want) {
				t.Errorf("%s: %q does not say %q", c.name, c.err, want)
			}
		}
	}
	for _, key := range []string{"facilitator.mode", "matrix.spend_cap", "load.nonsense"} {
		_, err := SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: key, Reset: true})
		if got := refcode.CodeOf(err); got != refcode.ImplementLimitNotMovable {
			t.Errorf("resetting %s: code %q (%v), want %q", key, got, err, refcode.ImplementLimitNotMovable)
		}
	}
	if got, err := os.ReadFile(abcdhome.Path(home, "run", "limits.json")); err != nil || string(got) != garbage {
		t.Errorf("a refusal changed the run state: %q, %v", got, err)
	}
}

// TestAResetLeavesARunStateItCannotTrust: a run state refused before its
// content is judged (not a regular file, behind a link, writable by others,
// past the cap) or that cannot be read is no file --reset may replace, though
// its content does not parse either: the reset refuses and changes nothing,
// and the refusal does not offer --reset.
func TestAResetLeavesARunStateItCannotTrust(t *testing.T) {
	const garbage = "not a run state"
	for _, c := range []struct {
		name string
		lay  func(t *testing.T, home, path string)
	}{
		{"a symbolic link", func(t *testing.T, home, path string) {
			putRunLimits(t, home, garbage)
			if err := os.Rename(path, filepath.Join(home, "elsewhere.json")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(home, "elsewhere.json"), path); err != nil {
				t.Fatal(err)
			}
		}},
		{"a folder", func(t *testing.T, _, path string) {
			if err := os.MkdirAll(path, 0o700); err != nil {
				t.Fatal(err)
			}
		}},
		{"behind a linked folder", func(t *testing.T, home, path string) {
			putRunLimits(t, home, garbage)
			run := filepath.Dir(path)
			if err := os.Rename(run, filepath.Join(home, "elsewhere")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(home, "elsewhere"), run); err != nil {
				t.Fatal(err)
			}
		}},
		{"writable by the group", func(t *testing.T, home, path string) {
			putRunLimits(t, home, garbage)
			if err := os.Chmod(path, 0o620); err != nil {
				t.Fatal(err)
			}
		}},
		{"in a folder every account can write", func(t *testing.T, home, path string) {
			putRunLimits(t, home, garbage)
			if err := os.Chmod(filepath.Dir(path), 0o777); err != nil {
				t.Fatal(err)
			}
		}},
		{"past the cap", func(t *testing.T, home, _ string) {
			putRunLimits(t, home, strings.Repeat("x", maxRunLimitsBytes+1))
		}},
		{"unreadable", func(t *testing.T, home, path string) {
			if os.Getuid() == 0 {
				t.Skip("root reads a file of any mode")
			}
			putRunLimits(t, home, garbage)
			if err := os.Chmod(path, 0o200); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			path := abcdhome.Path(home, "run", "limits.json")
			c.lay(t, home, path)
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = SetRunLimit(RunLimitRequest{Home: home, Getenv: noEnv, Key: PreflightSlotsKey, Reset: true})
			if err == nil {
				t.Fatal("a reset took a run state it cannot trust")
			}
			if strings.Contains(err.Error(), "--reset") {
				t.Errorf("the refusal offers a reset that would be refused: %v", err)
			}
			after, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if !os.SameFile(before, after) || before.Mode() != after.Mode() || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
				t.Errorf("the reset changed the run state: %v %d, was %v %d", after.Mode(), after.Size(), before.Mode(), before.Size())
			}
		})
	}
}
