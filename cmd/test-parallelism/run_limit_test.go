package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A run-lowered limit (abcd implement load limit) is for the gate's admission
// alone: a stage's -p divides the cores by the person's own load.preflights
// and load.race_runs, so lowering either while runs admitted under the
// person's are going never gives a stage more of the machine.

// personWithRunLimits is a home whose machine config.json holds person and
// whose run state lowers each key in run to its value, set now.
func personWithRunLimits(t *testing.T, person string, run map[string]string) string {
	t.Helper()
	home := t.TempDir()
	dir := abcdhome.Path(home)
	if err := os.MkdirAll(filepath.Join(dir, "run"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(person), 0o600); err != nil {
		t.Fatal(err)
	}
	limits := map[string]any{}
	for k, v := range run {
		limits[k] = map[string]any{"value": v, "set_at": time.Now()}
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "limits": limits})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, implement.RunLimitsFileRel), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return home
}

// TestARunLoweredSlotCountKeepsThePersonsShare: the person's three lowered to
// one for the run still gives a 16-core idle machine's stage a third of the
// cores, 5, never all 16.
func TestARunLoweredSlotCountKeepsThePersonsShare(t *testing.T) {
	home := personWithRunLimits(t, `{"load": {"preflights": 3}}`, map[string]string{implement.PreflightSlotsKey: "1"})
	if n, src, _, err := implement.PreflightSlots(func(string) string { return "" }, home); err != nil || n != 1 || src != implement.SlotsRun {
		t.Fatalf("PreflightSlots = %d (%s), %v; want the run's 1 for admission", n, src, err)
	}
	zero := func() (machineload.Snapshot, error) {
		return machineload.Snapshot{Load1: 0, HasLoad: true, Cores: 16}, nil
	}
	var out, errOut bytes.Buffer
	run(&out, &errOut, func(string) string { return "" }, zero, home)
	if got := out.String(); got != "5\n" || errOut.Len() != 0 {
		t.Fatalf("printed %q (stderr %q), want the person's third of 16 cores, %q", got, errOut.String(), "5\n")
	}
}

// TestARunLoweredRaceRunsKeepsTheRaceShare: the person's two race runs lowered
// to one for the run still divide a race stage's cores among the live race
// runs it joins: beside two, a third of 16 cores, 5, never the slots' 8.
func TestARunLoweredRaceRunsKeepsTheRaceShare(t *testing.T) {
	home := personWithRunLimits(t, `{"load": {"preflights": 2, "race_runs": 2}}`, map[string]string{implement.RaceRunsKey: "1"})
	read := func() (machineload.Snapshot, error) {
		return machineload.Snapshot{Load1: 0, HasLoad: true, Cores: 16, HasProcs: true, Procs: []machineload.Proc{
			{PID: 1, PPID: 0, PGID: 1, UID: 0, Age: 50 * time.Hour, Name: "launchd"},
			{PID: 70000, PPID: 1, PGID: 70000, UID: 502, Age: 3 * time.Minute, Name: "go"},
			{PID: 71000, PPID: 1, PGID: 71000, UID: 502, Age: 3 * time.Minute, Name: "go"},
		}}, nil
	}
	readArgs := func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, pid := range pids {
			out[pid] = []string{"test", "-race", "./internal/..."}
		}
		return out, nil
	}
	var out, errOut bytes.Buffer
	runRace(&out, &errOut, func(string) string { return "" }, read, readArgs, home)
	if got := out.String(); got != "5\n" || errOut.Len() != 0 {
		t.Fatalf("printed %q (stderr %q), want a third of 16 cores beside two race runs, %q", got, errOut.String(), "5\n")
	}
}
