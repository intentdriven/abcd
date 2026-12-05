package implement

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// load.race_runs (iss-2612050804534648): how many race runs of one account
// the race gate admits at once, a machine setting read as load.preflights is,
// one by default and two at most. Every wait below runs against the fake
// machine and clock of load_wait_test.go.

// raceRunsEnv sets load.preflights and load.race_runs through the
// environment, as a trial does; "" leaves one unset.
func raceRunsEnv(slots, raceRuns string) func(string) string {
	return func(k string) string {
		switch k {
		case PreflightSlotsEnv:
			return slots
		case RaceRunsEnv:
			return raceRuns
		}
		return ""
	}
}

// ownRaceCommand is this account's (uid 501) `--wait -- go test -race`
// waiter at pid, running its command: the go test it started is pid+1.
func ownRaceCommand(pid int) poll {
	return poll{load: 3, procs: []machineload.Proc{
		{PID: pid, PPID: 1, PGID: pid, UID: 501, Age: 3 * time.Minute, Name: "abcd"},
		{PID: pid + 1, PPID: pid, PGID: pid, UID: 501, Age: 2 * time.Minute, Name: "go"},
	}, args: map[int][]string{
		pid:     {"implement", "load", "--wait", "--", "go", "test", "-race", "./..."},
		pid + 1: {"test", "-race", "./..."},
	}}
}

// ownPreflightRaceStage is this account's preflight at pid in its race stage:
// make preflight, its first gate's waiter running the stages' make, the
// check-tests line, and two go test -race processes the stage runs side by
// side (internal/testreuse runs one per split package within its -p).
func ownPreflightRaceStage(pid int) poll {
	return poll{load: 3, procs: []machineload.Proc{
		{PID: pid, PPID: 1, PGID: pid, UID: 501, Age: 40 * time.Minute, Name: "make"},
		{PID: pid + 1, PPID: pid, PGID: pid + 1, UID: 501, Age: 40 * time.Minute, Name: "abcd"},
		{PID: pid + 2, PPID: pid + 1, PGID: pid + 1, UID: 501, Age: 30 * time.Minute, Name: "make"},
		{PID: pid + 3, PPID: pid + 2, PGID: pid + 1, UID: 501, Age: 2 * time.Minute, Name: "check-tests"},
		{PID: pid + 4, PPID: pid + 3, PGID: pid + 1, UID: 501, Age: time.Minute, Name: "go"},
		{PID: pid + 5, PPID: pid + 3, PGID: pid + 1, UID: 501, Age: time.Minute, Name: "go"},
	}, args: map[int][]string{
		pid:     {"preflight"},
		pid + 1: {"implement", "load", "--wait", "--timeout", "12h", "--", "make", "--no-print-directory", "preflight-stages"},
		pid + 2: {"--no-print-directory", "preflight-stages"},
		pid + 4: {"test", "-race", "-p", "1", "./internal/a"},
		pid + 5: {"test", "-race", "-p", "1", "./internal/b"},
	}}
}

// joinPolls is one reading holding each of ps.
func joinPolls(ps ...poll) poll {
	out := poll{load: 3, args: map[int][]string{}}
	for _, p := range ps {
		out.procs = append(out.procs, p.procs...)
		for k, v := range p.args {
			out.args[k] = v
		}
	}
	return out
}

// raceGateReq is a race gate's wait at pid under home against p, with env.
func raceGateReq(home string, pid int, clock *fakeClock, env func(string) string, p ...poll) WaitRequest {
	req := waitReq(home, pid, clock, p...)
	req.Getenv = env
	req.Race = true
	req.Timeout = time.Minute
	return req
}

// TestRaceRunsDefaultsToOneAndIsReadAsPreflightsIs: unset, one; set through
// the environment or the machine's config.json, as load.preflights is.
func TestRaceRunsDefaultsToOneAndIsReadAsPreflightsIs(t *testing.T) {
	n, src, err := RaceRuns(noEnv, t.TempDir())
	if err != nil || n != 1 || src != SlotsDefault {
		t.Fatalf("RaceRuns = %d, %q, %v; want 1 from the default", n, src, err)
	}
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 2, "race_runs": 2}}`)
	if n, src, err := RaceRuns(noEnv, home); err != nil || n != 2 || src != SlotsMachine {
		t.Fatalf("RaceRuns = %d, %q, %v; want 2 from the machine's config.json", n, src, err)
	}
	// The key is one the load object takes: load.preflights beside it reads
	// with no note of a key nothing reads.
	if n, _, note, err := PreflightSlots(noEnv, home); err != nil || n != 2 || note != "" {
		t.Fatalf("PreflightSlots beside race_runs = %d, %q, %v; want 2 and no note", n, note, err)
	}
	writeMachineConfig(t, home, `{"load": {"race_runs": 1}}`)
	if n, src, err := RaceRuns(raceRunsEnv("", "2"), home); err != nil || n != 2 || src != SlotsEnv {
		t.Fatalf("RaceRuns = %d, %q, %v; want 2 from %s over the file", n, src, err, RaceRunsEnv)
	}
}

// TestRaceRunsRefusesAnUnusableValue: a value that is not a whole number from
// one to two, from either place, is refused naming where it was set, and the
// wait refuses with it, as an unusable load.preflights does; a config.json
// that cannot be read is read past at one.
func TestRaceRunsRefusesAnUnusableValue(t *testing.T) {
	if MaxRaceRuns != 2 {
		t.Fatalf("MaxRaceRuns = %d, want 2", MaxRaceRuns)
	}
	for _, v := range []string{"0", "3", "two", "1.5", "-1"} {
		if _, _, err := RaceRuns(raceRunsEnv("", v), t.TempDir()); err == nil || !strings.Contains(err.Error(), RaceRunsEnv) {
			t.Errorf("%s=%q: err = %v, want a refusal naming the variable", RaceRunsEnv, v, err)
		}
	}
	for _, body := range []string{
		`{"load": {"race_runs": 0}}`,
		`{"load": {"race_runs": 3}}`,
		`{"load": {"race_runs": "2"}}`,
		`{"load": {"race_runs": null}}`,
	} {
		home := t.TempDir()
		writeMachineConfig(t, home, body)
		if _, _, err := RaceRuns(noEnv, home); err == nil || !strings.Contains(err.Error(), "config.json") {
			t.Errorf("%s: err = %v, want a refusal naming config.json", body, err)
		}
	}
	const most = "the race gate admits at most 2 race runs at once"
	if _, _, err := RaceRuns(raceRunsEnv("", "3"), t.TempDir()); err == nil || !strings.Contains(err.Error(), most) {
		t.Errorf("%s=3: err = %v, want %q", RaceRunsEnv, err, most)
	}
	for _, race := range []bool{false, true} {
		home := t.TempDir()
		writeMachineConfig(t, home, `{"load": {"preflights": 2, "race_runs": 3}}`)
		req := waitReq(home, 60000, &fakeClock{now: waitT0}, poll{load: 3})
		req.Race = race
		if _, err := WaitLoad(req); err == nil || !strings.Contains(err.Error(), RaceRunsKey) || !strings.Contains(err.Error(), "nothing was waited for") {
			t.Errorf("race gate %v: err = %v, want the wait refused naming %s", race, err, RaceRunsKey)
		}
	}
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"race_runs": 2}`)
	if n, src, err := RaceRuns(noEnv, home); err != nil || n != 1 || src != SlotsDefault {
		t.Fatalf("unreadable config.json: RaceRuns = %d, %q, %v; want 1 from the default", n, src, err)
	}
}

// TestRaceRunsNeverReadsARepositoryFile: a checkout's own .abcd/config.json
// naming race_runs is never read, so a repository cannot raise the gate: the
// race gate there stays shut behind one race run of the account.
func TestRaceRunsNeverReadsARepositoryFile(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".abcd", "config.json"), []byte(`{"load": {"preflights": 2, "race_runs": 2}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	home := t.TempDir()
	if n, src, err := RaceRuns(noEnv, home); err != nil || n != 1 || src != SlotsDefault {
		t.Fatalf("RaceRuns = %d, %q, %v; want 1 from the default, the repository's 2 ignored", n, src, err)
	}
	req := raceGateReq(home, 60000, &fakeClock{now: waitT0}, raceRunsEnv("2", ""), ownRaceCommand(70000))
	req.Dir = repo
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitTimedOut || !slices.Contains(res.Still, WaitOnRaceRun) {
		t.Fatalf("race gate = %+v, %v; want shut on race-run, the repository's race_runs ignored", res, err)
	}
}

// TestRaceGateAtOneStaysShutBehindOneRaceRun: at the default a second race
// waiter of the account stays shut while one race run is live, as before
// the setting existed, and its result carries no race-runs field.
func TestRaceGateAtOneStaysShutBehindOneRaceRun(t *testing.T) {
	for _, env := range []func(string) string{raceRunsEnv("2", ""), raceRunsEnv("2", "1")} {
		res, err := WaitLoad(raceGateReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, env, ownRaceCommand(70000)))
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != WaitTimedOut || !reflect.DeepEqual(res.Still, []string{WaitOnRaceRun}) || !reflect.DeepEqual(res.RaceRuns, []int{70000, 70001}) {
			t.Fatalf("result = %+v; want still on [race-run] naming 70000 and 70001", res)
		}
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "race_runs_") {
			t.Fatalf("a result at one race run reports the setting: %s", raw)
		}
	}
}

// TestRaceGateAtTwoOpensBesideOneAndShutsAtTwo: at two, a race waiter opens
// while one race run of the account is live, however many go test processes
// that run starts, and stays shut once two are, saying the setting holds it.
func TestRaceGateAtTwoOpensBesideOneAndShutsAtTwo(t *testing.T) {
	env := raceRunsEnv("2", "2")
	for name, p := range map[string]poll{
		"a race command":           ownRaceCommand(70000),
		"a preflight's race stage": ownPreflightRaceStage(80000),
	} {
		res, err := WaitLoad(raceGateReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, env, p))
		if err != nil || res.Status != WaitOpen || res.RaceRunsLimit != 2 || res.RaceRunsSource != SlotsEnv {
			t.Fatalf("beside %s: %+v, %v; want open at two race runs from the environment", name, res, err)
		}
	}
	for name, p := range map[string]poll{
		"two race commands":               joinPolls(ownRaceCommand(70000), ownRaceCommand(71000)),
		"a race command and a race stage": joinPolls(ownRaceCommand(70000), ownPreflightRaceStage(80000)),
	} {
		res, err := WaitLoad(raceGateReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, env, p))
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != WaitTimedOut || !reflect.DeepEqual(res.Still, []string{WaitOnRaceRun}) || !res.RaceRunsFull || res.RaceRunsElsewhere {
			t.Fatalf("beside %s: %+v; want still on [race-run], the account's race runs full", name, res)
		}
	}
}

// TestRaceGateAtTwoStillKeepsAccountsApart: another account's race run shuts
// the race gate at two, as at one.
func TestRaceGateAtTwoStillKeepsAccountsApart(t *testing.T) {
	res, err := WaitLoad(raceGateReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, raceRunsEnv("2", "2"),
		poll{load: 3, procs: []machineload.Proc{raceRun(70000, 1)}}))
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !reflect.DeepEqual(res.Still, []string{WaitOnRaceRun}) || !res.RaceRunsElsewhere || res.RaceRunsFull {
		t.Fatalf("result = %+v; want still on [race-run] for another account's race run", res)
	}
}

// TestRaceCommandAtTwoCountsAgainstTheSameLimit: a `--wait -- go test -race`
// waiter at the first gate, with two slots and two race runs, opens beside one
// race run of the account and stays shut beside two.
func TestRaceCommandAtTwoCountsAgainstTheSameLimit(t *testing.T) {
	env := raceRunsEnv("2", "2")
	cmd := func(p poll) WaitRequest {
		req := waitReq(t.TempDir(), 60000, &fakeClock{now: waitT0}, p)
		req.Getenv = env
		req.Command, req.RaceCommand = true, true
		req.Timeout = time.Minute
		return req
	}
	res, err := WaitLoad(cmd(ownPreflightRaceStage(80000)))
	if err != nil || res.Status != WaitOpen {
		t.Fatalf("beside one race run: %+v, %v; want open", res, err)
	}
	// The preflight in its race stage takes a slot and the race command takes
	// the other, so beside two race runs the race-run count is what shuts it.
	res, err = WaitLoad(cmd(joinPolls(ownRaceCommand(70000), ownRaceCommand(71000))))
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !slices.Contains(res.Still, WaitOnRaceRun) || !res.RaceRunsFull {
		t.Fatalf("beside two race runs: %+v; want shut on race-run, the account's race runs full", res)
	}
}

// TestRaceGateAtTwoHoldSpacesOpenings: at two, the race gate's hold still
// keeps two openings of the account WaitSettle apart: a race waiter opening
// beside a race run another waiter of the account admitted a moment ago waits
// for the hold, and a race command's hold, which ends as its race run
// starts, lasts WaitSettle from its opening.
func TestRaceGateAtTwoHoldSpacesOpenings(t *testing.T) {
	env := raceRunsEnv("2", "2")
	home := t.TempDir()
	first, err := WaitLoad(raceGateReq(home, 60000, &fakeClock{now: waitT0}, env, poll{load: 3}))
	if err != nil || first.Status != WaitOpen || first.Hold == nil {
		t.Fatalf("first race waiter = %+v, %v; want open with a hold", first, err)
	}
	opened := first.Hold.Opened
	clock := &fakeClock{now: opened.Add(10 * time.Second)}
	req := raceGateReq(home, 61000, clock, env, ownRaceCommand(70000))
	req.Timeout = 5 * time.Minute
	second, err := WaitLoad(req)
	if err != nil || second.Status != WaitOpen || !slices.Contains(second.WaitedOn, WaitOnLock) || second.Hold == nil || second.Hold.Opened.Before(opened.Add(WaitSettle)) {
		t.Fatalf("second race waiter = %+v, %v; want open only once the first's hold lapsed at %s", second, err, opened.Add(WaitSettle))
	}

	// A race command's hold on the race gate, whose race run has started.
	home = t.TempDir()
	cmdOpened := waitT0.Add(-30 * time.Second)
	writeGateHold(t, home, GateRace, WaitHolder{PID: 70000, StartUnix: waitT0.Add(-3 * time.Minute).Unix(), Opened: cmdOpened,
		Until: cmdOpened.Add(WaitCommandCap), Form: HoldCommand, Gate: GateRace})
	res, err := WaitLoad(raceGateReq(home, 60000, &fakeClock{now: waitT0}, env, ownRaceCommand(70000)))
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !reflect.DeepEqual(res.Still, []string{WaitOnLock}) {
		t.Fatalf("beside a race command opened 30s ago: %+v; want still on [lock] alone", res)
	}
	clock = &fakeClock{now: waitT0}
	req = raceGateReq(home, 60000, clock, env, ownRaceCommand(70000))
	req.Timeout = 5 * time.Minute
	res, err = WaitLoad(req)
	if err != nil || res.Status != WaitOpen || clock.Now().Before(cmdOpened.Add(WaitSettle)) {
		t.Fatalf("result = %+v, %v at %s; want open once %s from the race command's opening", res, err, clock.Now(), WaitSettle)
	}
}

// TestPreflightRaceParallelismDividesAmongLiveRaceRuns: above one race run,
// a race stage's -p is at most the cores divided among the live race runs it
// joins, each counted once, of any account; at one it is unchanged.
func TestPreflightRaceParallelismDividesAmongLiveRaceRuns(t *testing.T) {
	self := machineload.Self{PID: 60000, UID: 501}
	table := func(p poll) (func() (machineload.Snapshot, error), func([]int) (map[int][]string, error)) {
		read := func() (machineload.Snapshot, error) {
			return machineload.Snapshot{Load1: 2, HasLoad: true, Cores: 16, Procs: append(waiterAt(60000), p.procs...), HasProcs: true}, nil
		}
		args := func(pids []int) (map[int][]string, error) {
			out := map[int][]string{}
			for _, pid := range pids {
				if a, ok := p.args[pid]; ok {
					out[pid] = a
				} else {
					out[pid] = []string{"test", "-race", "./internal/..."}
				}
			}
			return out, nil
		}
		return read, args
	}
	// Two race runs live, one a preflight's stage of two go tests: a third
	// takes a third of the cores, where the slots alone would give it half.
	read, args := table(joinPolls(ownRaceCommand(70000), ownPreflightRaceStage(80000)))
	if got := PreflightRaceParallelism(noEnv, read, args, self, 2, 2); got != 16/3 {
		t.Fatalf("-p beside two race runs at two = %d, want %d", got, 16/3)
	}
	if got := PreflightRaceParallelism(noEnv, read, args, self, 2, 1); got != PreflightParallelism(noEnv, read, 2) || got != 8 {
		t.Fatalf("-p at one race run = %d, want PreflightParallelism's 8, unchanged", got)
	}
	// One preflight at a time, with an older checkout's ungated race run live:
	// half the cores, where one slot would give all sixteen.
	read, args = table(poll{load: 2, procs: []machineload.Proc{raceRun(70000, 1)}})
	if got := PreflightRaceParallelism(noEnv, read, args, self, 1, 2); got != 8 {
		t.Fatalf("-p beside one race run at one slot = %d, want 8", got)
	}
	read, args = table(poll{load: 2})
	if got := PreflightRaceParallelism(noEnv, read, args, self, 2, 2); got != 8 {
		t.Fatalf("-p alone at two slots = %d, want the slots' 8", got)
	}
}
