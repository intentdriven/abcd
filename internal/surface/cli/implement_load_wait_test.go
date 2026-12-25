package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/tools"
)

// waitFixture points `implement load --wait` at a fake machine whose readings
// follow polls (the last repeats) and a fake clock that sleeps by advancing, in
// a committed repository under a temporary HOME. Every go process beside the
// caller's chain is a race run. It returns the clock's start.
func waitFixture(t *testing.T, polls ...machineload.Snapshot) time.Time {
	t.Helper()
	loadFixture(t, polls[0], nil)
	var mu sync.Mutex
	i := 0
	t0 := time.Date(2026, 10, 11, 18, 0, 0, 0, time.UTC)
	now := t0
	prevRead, prevArgs, prevNow, prevSleep, prevJitter := loadReader, loadArgsReader, loadNow, loadSleep, loadJitter
	loadReader = func() (machineload.Snapshot, error) {
		mu.Lock()
		defer mu.Unlock()
		s := polls[min(i, len(polls)-1)]
		i++
		return s, nil
	}
	loadArgsReader = func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, p := range pids {
			out[p] = []string{"test", "-race", "./..."}
		}
		return out, nil
	}
	loadNow = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	loadSleep = func(d time.Duration) { mu.Lock(); defer mu.Unlock(); now = now.Add(d) }
	loadJitter = func() time.Duration { return 20 * time.Second }
	t.Cleanup(func() {
		loadReader, loadArgsReader, loadNow, loadSleep, loadJitter = prevRead, prevArgs, prevNow, prevSleep, prevJitter
	})
	return t0
}

// liveRace is a live `go test -race` by another session.
var liveRace = machineload.Proc{PID: 70000, PPID: 1, PGID: 70000, UID: 501, Age: time.Minute, Name: "go"}

// TestImplementLoadWaitOpensOnceTheRaceRunExits: the waiter says once that it is
// waiting and on what, opens when the race run exits, and takes the hold.
func TestImplementLoadWaitOpensOnceTheRaceRunExits(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace), machine(3, 3, 3, liveRace), machine(3, 3, 3))
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if n := strings.Count(out, "waiting for capacity:"); n != 1 {
		t.Fatalf("%d waiting lines, want 1:\n%s", n, out)
	}
	for _, want := range []string{
		"waiting for capacity: a go test -race run is live (pid 70000)",
		"load gate open after 50s: load 3.0 is below 32 (2 x 16 online cores), and no other go test -race run, make preflight or waiter ahead is live;",
		"held for 2m0s, so one waiter starts at a time",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); err != nil {
		t.Fatalf("no hold written: %v", err)
	}
}

// TestImplementLoadWaitTimeoutExitsNonZero: a load that never falls ends the
// wait at --timeout with a non-zero exit naming what it still waited on.
func TestImplementLoadWaitTimeoutExitsNonZero(t *testing.T) {
	waitFixture(t, machine(40, 40, 40))
	code, out, _ := implementCLI(t, "implement", "load", "--wait", "--timeout", "1m")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	want := "LOAD GATE TIMED OUT after 1m0s: exit 1, nothing ran: load 40.0 is not below 32 (2 x 16 online cores)"
	if !strings.Contains(out, want) {
		t.Fatalf("output lacks %q:\n%s", want, out)
	}
}

// TestImplementLoadWaitJSON reports what it waited on and for how long, and
// prints no waiting line into the JSON.
func TestImplementLoadWaitJSON(t *testing.T) {
	waitFixture(t, machine(40, 40, 40), machine(4, 4, 4))
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--json")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	var res implement.WaitResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("not one JSON document: %v\n%s", err, out)
	}
	if res.Status != implement.WaitOpen || res.WaitedS != 35 || len(res.WaitedOn) != 1 || res.WaitedOn[0] != implement.WaitOnLoad || res.Hold == nil {
		t.Fatalf("result = %+v", res)
	}
	// An open after a wait carries nothing still shut: the last shut look's
	// conditions are history, in waited_on, not the gate's state.
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	if still, ok := raw["still"]; ok {
		t.Fatalf("an open gate reports still %v:\n%s", still, out)
	}
}

// TestImplementLoadWaitRunsTheCommandAndReleases: the command form runs its
// command once the gate opens, exits with the command's code, and releases its
// hold when the command is done.
func TestImplementLoadWaitRunsTheCommandAndReleases(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "sh", "-c", "echo gated-command-ran; exit 3")
	if code != 3 {
		t.Fatalf("exit %d, want the command's 3\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "gated-command-ran") {
		t.Fatalf("the command did not run:\n%s", out)
	}
	home, _ := os.UserHomeDir()
	if _, err := os.Stat(abcdhome.Path(home, implement.WaitHoldFileName)); !os.IsNotExist(err) {
		t.Fatalf("the hold outlived its command: %v", err)
	}
}

// TestImplementLoadWaitRefusals: --wait takes no --site, --timeout needs --wait,
// a command goes after --, and a negative timeout is refused, each at exit 2.
func TestImplementLoadWaitRefusals(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	for _, args := range [][]string{
		{"implement", "load", "--wait", "--site", "preflight"},
		{"implement", "load", "--site", "preflight", "--timeout", "1m"},
		{"implement", "load", "--wait", "make", "preflight"},
		{"implement", "load", "--site", "preflight", "--", "make"},
		{"implement", "load", "--wait", "--timeout", "-1m"},
		// A sequence token waives a narrow run's settle, so it needs --narrow,
		// and only a drawn hex token is one (dcn-2612131919188280).
		{"implement", "load", "--wait", "--narrow-sequence=a1b2c3d4e5f60708", "--", "go", "test", "./a"},
		{"implement", "load", "--wait", "--narrow", "--narrow-sequence=precheck", "--", "go", "test", "./a"},
	} {
		if code, out, errOut := implementCLI(t, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2\n%s%s", args, code, out, errOut)
		}
	}
}

// TestImplementLoadWaitRefusesASymlinkedHome: a symlinked ~/.abcd.noindex is
// refused with the sentence every home writer uses, and nothing is waited for.
func TestImplementLoadWaitRefusesASymlinkedHome(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	home, _ := os.UserHomeDir()
	if err := os.RemoveAll(abcdhome.Path(home)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(home, abcdhome.Rel())); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code == 0 || !strings.Contains(out+errOut, "is a symlink, which abcd refuses rather than follows") {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
}

// TestImplementLoadWaitNamesAnotherAccountsPreflight: the waiter names another
// account's make preflight, read from the process table, as what it waits on;
// once the machine is free it says it checks again after the jitter, once, and
// then opens.
func TestImplementLoadWaitNamesAnotherAccountsPreflight(t *testing.T) {
	preflight := machineload.Proc{PID: 80000, PPID: 1, PGID: 80000, UID: 502, Age: 3 * time.Minute, Name: "make"}
	waitFixture(t, machine(3, 3, 3, preflight), machine(3, 3, 3))
	loadArgsReader = func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, p := range pids {
			if p == 80000 {
				out[p] = []string{"preflight"}
			}
		}
		return out, nil
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	for _, want := range []string{
		"waiting for capacity: another make preflight is running (pid 80000)",
		"load gate: the machine looks free; checking everything again in 20s before opening",
		"load gate open after 35s:",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "checking everything again"); n != 1 {
		t.Fatalf("%d settle lines, want 1:\n%s", n, out)
	}
}

// TestImplementLoadWaitMarksUntilTheCommandStarts: the command form shows in
// the process table as running its command from the moment it opens, by its
// mark, and stops the mark once the command has started.
func TestImplementLoadWaitMarksUntilTheCommandStarts(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	marked, stopped := 0, 0
	prev := loadMark
	loadMark = func() (func(), error) {
		marked++
		return func() { stopped++ }, nil
	}
	t.Cleanup(func() { loadMark = prev })
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "sh", "-c", "exit 0")
	if code != 0 || marked != 1 || stopped != 1 {
		t.Fatalf("exit %d, marked %d, stopped %d; want 0, one mark, stopped once\n%s%s", code, marked, stopped, out, errOut)
	}
}

// TestImplementLoadWaitSaysWhenItStandsBack: a waiter whose last look finds
// another waiter opened in the same moment, ahead of it by start, says so,
// names it, and opens later.
func TestImplementLoadWaitSaysWhenItStandsBack(t *testing.T) {
	opener := []machineload.Proc{
		{PID: 40001, PPID: 1, PGID: 40001, UID: 502, Age: time.Hour, Name: "abcd"},
		{PID: 40002, PPID: 40001, PGID: 40001, UID: 502, Name: "sleep"},
	}
	free := machine(3, 3, 3)
	waitFixture(t, free, free, machine(3, 3, 3, opener...), free)
	loadArgsReader = func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, p := range pids {
			if p == 40001 {
				out[p] = []string{"implement", "load", "--wait", "--", "make", "preflight"}
			}
		}
		return out, nil
	}
	prev := loadMark
	loadMark = func() (func(), error) { return func() {}, nil }
	t.Cleanup(func() { loadMark = prev })
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "sh", "-c", "exit 0")
	if code != 0 || !strings.Contains(out, "standing back") || !strings.Contains(out, "pid 40001") {
		t.Fatalf("exit %d; want 0 and a line standing back from pid 40001\n%s%s", code, out, errOut)
	}
}

// TestImplementLoadWaitSaysAQuietHolder: a command hold whose holder's tree
// has used little CPU for the quiet span is named again in the waiting line,
// as a fact, with its pid, checkout and how long it has held the slot, and
// the wait still times out behind it: the gate says, it never stops the holder
// (iss-2610241419324875).
func TestImplementLoadWaitSaysAQuietHolder(t *testing.T) {
	t0 := waitFixture(t, machine(3, 3, 3))
	opened := t0.Add(-time.Minute)
	home, _ := os.UserHomeDir()
	raw, _ := json.Marshal(implement.WaitHolder{PID: 777, StartUnix: opened.Unix(), Opened: opened,
		Until: opened.Add(implement.WaitCommandCap), Form: implement.HoldCommand, Dir: "/work/repo"})
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, implement.WaitHoldFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	// The holder and its make age with the clock and use no CPU.
	loadReader = func() (machineload.Snapshot, error) {
		aged := loadNow().Sub(t0)
		return machine(3, 3, 3,
			machineload.Proc{PID: 777, PPID: 1, PGID: 777, UID: 501, Age: time.Minute + aged, Name: "abcd"},
			machineload.Proc{PID: 778, PPID: 777, PGID: 777, UID: 501, Age: time.Minute + aged, CPU: time.Second, Name: "make"}), nil
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--timeout", "12m")
	if code != 1 {
		t.Fatalf("exit %d, want 1 (timed out)\n%s%s", code, out, errOut)
	}
	if n := strings.Count(out, "waiting for capacity:"); n != 2 {
		t.Fatalf("%d waiting lines, want 2 (the wait, then the quiet holder):\n%s", n, out)
	}
	for _, want := range []string{
		"another waiter holds the gate (pid 777, until",
		"; the holder (pid 777, /work/repo) has held the test slot for 11m0s using little CPU (under 10% of a core for the last 10m0s); if it is yours and stuck, stop it by its own pid",
		"LOAD GATE TIMED OUT after 12m0s",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

// lockedBuffer is a writer a goroutine writes while the test reads it.
type lockedBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

// TestStartQuietWatchSaysItsOwnQuiet drives the holder's own watch at a short
// interval against a quiet tree on macOS's reader, a fresh ps child of the
// holder at every read: the reads are left out, and the holder says once,
// on its own output, that it has held the slot using little CPU while a
// waiter queues.
func TestStartQuietWatchSaysItsOwnQuiet(t *testing.T) {
	var mu sync.Mutex
	t0 := time.Date(2026, 10, 24, 14, 0, 0, 0, time.UTC)
	now, n := t0, 0
	prevRead, prevArgs, prevNow, prevEvery := loadReader, loadArgsReader, loadNow, loadQuietEvery
	t.Cleanup(func() { loadReader, loadArgsReader, loadNow, loadQuietEvery = prevRead, prevArgs, prevNow, prevEvery })
	loadQuietEvery = time.Millisecond
	loadNow = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	loadReader = func() (machineload.Snapshot, error) {
		mu.Lock()
		defer mu.Unlock()
		now = now.Add(time.Minute)
		n++
		aged := now.Sub(t0)
		ps := machineload.Proc{PID: 9000 + n, PPID: 777, PGID: 777, UID: 501, CPU: 20 * time.Millisecond, Name: "ps"}
		snap := machine(3, 3, 3,
			machineload.Proc{PID: 777, PPID: 1, PGID: 777, UID: 501, Age: time.Minute + aged, Name: "abcd"},
			machineload.Proc{PID: 778, PPID: 777, PGID: 777, UID: 501, Age: time.Minute + aged, CPU: time.Second, Name: "make"},
			machineload.Proc{PID: 60000, PPID: 1, PGID: 60000, UID: 501, Age: aged, Name: "abcd"},
			ps)
		return snap, nil
	}
	loadArgsReader = func([]int) (map[int][]string, error) {
		return map[int][]string{60000: {"implement", "load", "--wait", "--", "make", "preflight"}}, nil
	}
	var out lockedBuffer
	stop := startQuietWatch(&out, implement.WaitHolder{PID: 777, Opened: t0, Form: implement.HoldCommand, Gate: implement.GateTests, Dir: "/work/repo"}, nil)
	for deadline := time.Now().Add(10 * time.Second); !strings.Contains(out.String(), "using little CPU") && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	got := out.String()
	if strings.Count(got, "using little CPU") != 1 {
		t.Fatalf("want the quiet said once:\n%s", got)
	}
	for _, want := range []string{"this command (pid 777, /work/repo) has held the test slot for", "another waiter queues (pid 60000)", "stop it by its own pid"} {
		if !strings.Contains(got, want) {
			t.Fatalf("output lacks %q:\n%s", want, got)
		}
	}
}

// TestImplementLoadWaitReleasesItsHoldBeforeStoppingTheWatch: the holder's
// watch can be in the middle of a slow read of the table when the command
// ends, and the hold is released without waiting for that read.
func TestImplementLoadWaitReleasesItsHoldBeforeStoppingTheWatch(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	prevEvery, prevMark := loadQuietEvery, loadMark
	t.Cleanup(func() { loadQuietEvery, loadMark = prevEvery, prevMark })
	loadQuietEvery = 10 * time.Millisecond
	loadMark = func() (func(), error) { return func() {}, nil }
	home, _ := os.UserHomeDir()
	hold := abcdhome.Path(home, implement.WaitHoldFileName)
	started := filepath.Join(t.TempDir(), "started")
	read := loadReader
	var mu sync.Mutex
	released := map[bool]int{}
	loadReader = func() (machineload.Snapshot, error) {
		if _, err := os.Stat(started); err == nil {
			// The watch's read: slow until the hold is gone, as a ps run on a
			// loaded machine can be, or three seconds at most.
			gone := false
			for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
				if _, err := os.Stat(hold); errors.Is(err, os.ErrNotExist) {
					gone = true
					break
				}
			}
			mu.Lock()
			released[gone]++
			mu.Unlock()
		}
		return read()
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "sh", "-c", `touch "$1"; sleep 0.2`, "sh", started)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if released[true] == 0 || released[false] != 0 {
		t.Fatalf("watch reads ending with the hold released / still held: %d / %d; want the hold released while a read was in flight", released[true], released[false])
	}
}

// TestImplementLoadWaitLinesShowEachHolder: the first waiting line names the
// holder's age and says it is not yet measured; the line a span later gives
// its tree's CPU over that span (iss-2610241457170255).
func TestImplementLoadWaitLinesShowEachHolder(t *testing.T) {
	t0 := waitFixture(t, machine(3, 3, 3))
	opened := t0.Add(-time.Minute)
	home, _ := os.UserHomeDir()
	raw, _ := json.Marshal(implement.WaitHolder{PID: 777, StartUnix: opened.Unix(), Opened: opened,
		Until: opened.Add(implement.WaitCommandCap), Form: implement.HoldCommand, Dir: "/work/repo"})
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, implement.WaitHoldFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	// The holder's make keeps a whole core busy.
	loadReader = func() (machineload.Snapshot, error) {
		aged := loadNow().Sub(t0)
		return machine(3, 3, 3,
			machineload.Proc{PID: 777, PPID: 1, PGID: 777, UID: 501, Age: time.Minute + aged, Name: "abcd"},
			machineload.Proc{PID: 778, PPID: 777, PGID: 777, UID: 501, Age: time.Minute + aged, CPU: aged, Name: "make"}), nil
	}
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--timeout", "11m")
	if code != 1 {
		t.Fatalf("exit %d, want 1 (timed out)\n%s%s", code, out, errOut)
	}
	if n := strings.Count(out, "waiting for capacity:"); n != 2 {
		t.Fatalf("%d waiting lines, want 2:\n%s", n, out)
	}
	for _, want := range []string{
		"; holding: pid 777 for 1m0s, not yet measured\n",
		"; holding: pid 777 for 11m0s, using 100% of a core over the last 10m0s\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
}

// TestHoldersTextMarksAQuietHolder: a measured holder marked quiet reads
// `quiet:` in place of `using`, so a stalled run above one slot, which holds
// its slot under the settle hold and is never named by the quiet notice,
// still reads as one in the `holding:` part (iss-2610241419324875); a busy
// one and one not yet measured read as before.
func TestHoldersTextMarksAQuietHolder(t *testing.T) {
	got := holdersText([]implement.GateHolder{
		{PID: 777, AgeS: 40 * 60, Measured: true, Quiet: true},
		{PID: 888, AgeS: 30 * 60, Measured: true, CPU: 0.5},
		{PID: 999, AgeS: 60},
	})
	want := "pid 777 for 40m0s, quiet: 0% of a core over the last 10m0s; " +
		"pid 888 for 30m0s, using 50% of a core over the last 10m0s; " +
		"pid 999 for 1m0s, not yet measured"
	if got != want {
		t.Fatalf("holdersText = %q, want %q", got, want)
	}
}

// lastLine is the last line of out that holds anything.
func lastLine(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	return lines[len(lines)-1]
}

// TestImplementLoadWaitTimeoutIsTheLastLine: a wait that times out says so in
// its very last line, in words a pipe cannot lose, since on 2026-11-04 builders'
// `| tail` hid the exit code and they read a timed-out gate as still running. A
// settings notice comes before it; the exit code stays 1.
func TestImplementLoadWaitTimeoutIsTheLastLine(t *testing.T) {
	waitFixture(t, machine(40, 40, 40))
	home, _ := os.UserHomeDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "load-limits"), []byte("no-such-key 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ := implementCLI(t, "implement", "load", "--wait", "--timeout", "1m")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	want := "LOAD GATE TIMED OUT after 1m0s: exit 1, nothing ran: load 40.0 is not below 32"
	if !strings.HasPrefix(lastLine(out), want) {
		t.Fatalf("last line = %q, want it to start %q:\n%s", lastLine(out), want, out)
	}
	if !strings.Contains(out, "LOAD CHECK SETTINGS UNUSABLE") {
		t.Fatalf("the settings notice went missing:\n%s", out)
	}
}

// TestImplementLoadWaitTimeoutComesAfterARenewalInFlight: with standard error
// sent to the same pipe, a renewal's message said as the waiter stops would land
// after the closing line.
func TestImplementLoadWaitTimeoutComesAfterARenewalInFlight(t *testing.T) {
	waitFixture(t, machine(40, 40, 40))
	renewFixture(t, func(string) ([]claim.Renewal, error) {
		time.Sleep(200 * time.Millisecond)
		return []claim.Renewal{{Record: "iss-1", Until: time.Now()}}, nil
	})
	var both bytes.Buffer
	w := &lockedWriter{w: &both}
	code := Run([]string{"implement", "load", "--wait", "--timeout", "1m"}, w, w)
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, both.String())
	}
	if !strings.HasPrefix(lastLine(both.String()), "LOAD GATE TIMED OUT after 1m0s:") {
		t.Fatalf("last line = %q:\n%s", lastLine(both.String()), both.String())
	}
}

// TestImplementLoadWaitDefaultTimeout: left to its default, a gated test waits
// long enough for a busy machine.
func TestImplementLoadWaitDefaultTimeout(t *testing.T) {
	var asJSON bool
	f := newImplementLoadCommand(&asJSON).Flags().Lookup("timeout")
	if f == nil || f.DefValue != "6h0m0s" {
		t.Fatalf("--timeout default = %+v, want 6h0m0s", f)
	}
}

// fakeGo puts a go on PATH that answers `go env GOFLAGS` with goflags and otherwise
// records the environment it ran under in the file it returns, exiting with code.
func fakeGo(t *testing.T, goflags string, code int) string {
	t.Helper()
	dir := t.TempDir()
	ran := filepath.Join(dir, "ran")
	body := fmt.Sprintf("#!/bin/sh\nif [ \"$1\" = env ]; then echo %q; exit 0; fi\necho \"GOFLAGS=$GOFLAGS GOMAXPROCS=$GOMAXPROCS\" > %q\nexit %d\n", goflags, ran, code)
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOMAXPROCS", "")
	return ran
}

// reexecFixture records a fallback instead of replacing the test's process.
func reexecFixture(t *testing.T) *[]string {
	t.Helper()
	var got []string
	prev := loadReexec
	loadReexec = func(argv []string) error {
		got = argv
		return errors.New("recorded")
	}
	t.Cleanup(func() { loadReexec = prev })
	return &got
}

// narrowArgs is the marked form of cmd.
func narrowArgs(cmd ...string) []string {
	return append([]string{"implement", "load", "--wait", "--narrow", "--timeout", "1m", "--"}, cmd...)
}

// TestImplementLoadWaitANarrowCommandWaitsAtItsOwnGate: a marked one-package go test
// opens past a live race run, which holds a whole run at one slot shut, runs bound to
// its share of the machine, and passes its exit code on.
func TestImplementLoadWaitANarrowCommandWaitsAtItsOwnGate(t *testing.T) {
	// As `make test` has it: the fixture clears it, or the stub go is asked for go env.
	t.Setenv(implement.TestHomeEnv, standInPath)
	waitFixture(t, machine(3, 3, 3, liveRace))
	ran := fakeGo(t, "", 7)
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "-count=1", "./internal/core/spec")...)
	if code != 7 {
		t.Fatalf("exit %d, want the command's 7:\n%s%s", code, out, errOut)
	}
	for _, want := range []string{
		"narrow gate open after 20s: load 3.0 is below 32 (2 x 16 online cores), and fewer than ",
		"held for 30s",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "waiting for capacity") {
		t.Fatalf("a narrow run waited on a race run:\n%s", out)
	}
	got, err := os.ReadFile(ran)
	if err != nil || strings.TrimSpace(string(got)) != "GOFLAGS=-p=1 GOMAXPROCS=2" {
		t.Fatalf("the command ran under %q (%v), want one package at a time on two cores", got, err)
	}

	// A lower GOMAXPROCS of the person's own stands.
	ran = fakeGo(t, "", 0)
	t.Setenv("GOMAXPROCS", "1")
	if code, out, errOut := implementCLI(t, narrowArgs("go", "test", "./a")...); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if got, _ := os.ReadFile(ran); strings.TrimSpace(string(got)) != "GOFLAGS=-p=1 GOMAXPROCS=1" {
		t.Fatalf("the command ran under %q", got)
	}
}

// TestImplementLoadWaitThePlainFormIsAWholeRun: without the mark the same command is
// a whole run, to itself as to every reader of its argv, and runs as it was given.
func TestImplementLoadWaitThePlainFormIsAWholeRun(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace))
	fakeGo(t, "", 0)
	for _, cmd := range [][]string{
		{"go", "test", "./internal/core/spec"},
		{"go", "test", "./..."},
		{"sh", "-c", "go test ./internal/core/spec"},
	} {
		code, out, errOut := implementCLI(t, append([]string{"implement", "load", "--wait", "--timeout", "1m", "--"}, cmd...)...)
		if code != 1 || !strings.Contains(out, "a go test -race run is live") {
			t.Fatalf("%v: exit %d, want it shut as a whole run:\n%s%s", cmd, code, out, errOut)
		}
	}
}

// TestImplementLoadWaitTheMarkOnAWholeCommand: a mark on what is no narrow run marks
// nothing: its argv reads as a whole run to everyone, so it waits as one and says so.
func TestImplementLoadWaitTheMarkOnAWholeCommand(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace))
	fakeGo(t, "", 0)
	got := reexecFixture(t)
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "./...")...)
	if code != 1 || !strings.Contains(out, "a go test -race run is live") {
		t.Fatalf("exit %d, want it shut as a whole run:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "not a narrow run") || *got != nil {
		t.Fatalf("stderr %q, re-exec %v; want the line and no re-exec", errOut, *got)
	}
}

// TestImplementLoadWaitFallsBackWhenGOFLAGSIsSet: the argv is the one truth, so a
// waiter that cannot honour its mark takes the mark off its argv, keeping its pid
// and its place, and says why. Effective GOFLAGS is go's own answer.
func TestImplementLoadWaitFallsBackWhenGOFLAGSIsSet(t *testing.T) {
	waitFixture(t, machine(3, 3, 3, liveRace))
	ran := fakeGo(t, "-race", 0)
	got := reexecFixture(t)
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "./a")...)
	if code != 2 || *got == nil {
		t.Fatalf("exit %d, re-exec %v; want the fallback:\n%s%s", code, *got, out, errOut)
	}
	if !strings.Contains(errOut, "GOFLAGS") || !strings.Contains(errOut, "whole run") {
		t.Fatalf("stderr does not say why:\n%s", errOut)
	}
	if slices.Contains(*got, "--narrow") {
		t.Fatalf("the mark stayed on: %v", *got)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Fatal("the command ran")
	}
}

// TestImplementLoadWaitRechecksGOFLAGSAtTheOpen: a wait can last hours, and go env -w
// can change what the command would read in that time.
func TestImplementLoadWaitRechecksGOFLAGSAtTheOpen(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	ran := fakeGo(t, "", 0)
	got := reexecFixture(t)
	calls := 0
	prev := loadGoFlags
	loadGoFlags = func(cmd []string) (string, error) {
		calls++
		if calls > 1 {
			return "-race", nil
		}
		return "", nil
	}
	t.Cleanup(func() { loadGoFlags = prev })
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "./a")...)
	if code != 2 || *got == nil || slices.Contains(*got, "--narrow") {
		t.Fatalf("exit %d, re-exec %v:\n%s%s", code, *got, out, errOut)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Fatal("the command ran under a GOFLAGS it was not cleared for")
	}
}

// TestEffectiveGoFlagsReadsGoEnv is the real go's answer: GOENV's file and the
// environment both reach it, where reading the environment alone misses the file.
func TestEffectiveGoFlagsReadsGoEnv(t *testing.T) {
	file := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(file, []byte("GOFLAGS=-p=64\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", file)
	t.Setenv("GOFLAGS", "")
	if got, err := loadGoFlags([]string{"go", "test", "./a"}); err != nil || got != "-p=64" {
		t.Fatalf("GOENV's file: %q, %v", got, err)
	}
	t.Setenv("GOFLAGS", "-race")
	if got, err := loadGoFlags([]string{"go", "test", "./a"}); err != nil || got != "-race" {
		t.Fatalf("the environment: %q, %v", got, err)
	}
}

// TestEffectiveGoFlagsReadsInTheCommandsFolder: a -C moves where go reads its
// settings, before test or first after it, so the flags are read there too.
func TestEffectiveGoFlagsReadsInTheCommandsFolder(t *testing.T) {
	bin, moved := t.TempDir(), t.TempDir()
	// A go that answers env GOFLAGS with the goflags file of the folder it is in.
	body := "#!/bin/sh\nif [ \"$1\" = -C ]; then cd \"$2\" || exit 1; shift 2; fi\n" +
		"case \"$1\" in -C=*) cd \"${1#-C=}\" || exit 1;; esac\n" +
		"if [ -f goflags ]; then cat goflags; fi\n"
	for path, content := range map[string]string{filepath.Join(bin, "go"): body, filepath.Join(moved, "goflags"): "-p=64\n"} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, cmd := range [][]string{
		{"go", "-C", moved, "test", "./a"},
		{"go", "-C=" + moved, "test", "./a"},
		{"go", "test", "-C", moved, "./a"},
		{"go", "test", "-C=" + moved, "./a"},
	} {
		if got, err := loadGoFlags(cmd); err != nil || got != "-p=64" {
			t.Errorf("%q: %q, %v; want the flags of its folder", cmd, got, err)
		}
	}
	if got, err := loadGoFlags([]string{"go", "test", "./a"}); err != nil || got != "" {
		t.Fatalf("with no -C: %q, %v", got, err)
	}
}

// TestWithoutNarrow takes the mark off before `--`, and only there.
func TestWithoutNarrow(t *testing.T) {
	got := withoutNarrow([]string{"abcd", "implement", "load", "--narrow", "--wait", "--narrow=true", "--", "go", "test", "--narrow", "./a"})
	want := []string{"abcd", "implement", "load", "--wait", "--", "go", "test", "--narrow", "./a"}
	if !slices.Equal(got, want) {
		t.Fatalf("withoutNarrow = %v", got)
	}
}

// TestAFallbackToAWholeRunTakesTheSequenceOffToo: --narrow-sequence goes only
// with --narrow, so a waiter that falls back to a whole run takes both off its
// argv, in either spelling, and the argv it re-executes is one the command
// takes: it waits as a whole run, as the fallback's line says, rather than
// exiting 2 on a sequence with no mark.
func TestAFallbackToAWholeRunTakesTheSequenceOffToo(t *testing.T) {
	const seq = "a1b2c3d4e5f60708"
	got := withoutNarrow([]string{"abcd", "implement", "load", "--wait", "--narrow", "--narrow-sequence=" + seq, "--narrow-sequence", seq, "--timeout", "1m", "--", "go", "test", "--narrow-sequence=" + seq, "./a"})
	want := []string{"abcd", "implement", "load", "--wait", "--timeout", "1m", "--", "go", "test", "--narrow-sequence=" + seq, "./a"}
	if !slices.Equal(got, want) {
		t.Fatalf("withoutNarrow = %v, want %v", got, want)
	}
	waitFixture(t, machine(3, 3, 3, liveRace))
	ran := fakeGo(t, "-race", 0)
	re := reexecFixture(t)
	args := []string{"implement", "load", "--wait", "--narrow", "--narrow-sequence=" + seq, "--timeout", "1m", "--", "go", "test", "./a"}
	prev := os.Args
	os.Args = append([]string{"abcd"}, args...)
	t.Cleanup(func() { os.Args = prev })
	code, out, errOut := implementCLI(t, args...)
	if code != 2 || *re == nil {
		t.Fatalf("exit %d, re-exec %v; want the fallback:\n%s%s", code, *re, out, errOut)
	}
	code, out, errOut = implementCLI(t, (*re)[1:]...)
	if code == 2 || strings.Contains(errOut, "goes with --narrow") {
		t.Fatalf("the re-executed argv %v exits %d, want it to wait as a whole run:\n%s%s", (*re)[1:], code, out, errOut)
	}
	if code != 1 || !strings.Contains(out, "a go test -race run is live") {
		t.Fatalf("the re-executed argv exits %d, want it shut as a whole run:\n%s%s", code, out, errOut)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Fatal("the command ran")
	}
}

// TestImplementLoadNarrowNeedsWait: the mark belongs to the first gate's waiter.
func TestImplementLoadNarrowNeedsWait(t *testing.T) {
	loadFixture(t, machine(3, 3, 3), nil)
	for _, args := range [][]string{
		{"implement", "load", "--narrow", "--site", "preflight"},
		{"implement", "load", "--race-gate", "--narrow"},
	} {
		if code, out, errOut := implementCLI(t, args...); code != 2 || !strings.Contains(errOut, "--narrow") {
			t.Errorf("%v: exit %d, want 2 naming the flag:\n%s%s", args, code, out, errOut)
		}
	}
}

// TestImplementLoadWaitTimeoutLineInJSON: --json keeps standard output one document,
// so a timeout's closing line goes to standard error, last; the code stays 1.
func TestImplementLoadWaitTimeoutLineInJSON(t *testing.T) {
	waitFixture(t, machine(40, 40, 40))
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--timeout", "1m", "--json")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s%s", code, out, errOut)
	}
	var res implement.WaitResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Status != implement.WaitTimedOut {
		t.Fatalf("stdout is not one document saying timeout: %v\n%s", err, out)
	}
	if !strings.HasPrefix(lastLine(errOut), "LOAD GATE TIMED OUT after 1m0s: exit 1, nothing ran:") {
		t.Fatalf("stderr's last line = %q", lastLine(errOut))
	}
}

// TestImplementLoadWaitNamesANarrowRunsHolders: what shuts a narrow gate reads as
// that gate's own.
func TestImplementLoadWaitNamesANarrowRunsHolders(t *testing.T) {
	running := []machineload.Proc{
		{PID: 70000, PPID: 1, PGID: 70000, UID: uint32(os.Geteuid()), Age: time.Minute, Name: "abcd"},
		{PID: 70001, PPID: 70000, PGID: 70000, UID: uint32(os.Geteuid()), Age: time.Minute, Name: "go"},
	}
	waitFixture(t, machine(3, 3, 3, running...))
	fakeGo(t, "", 0)
	prevSelf := loadSelf
	loadSelf = func() machineload.Self { return machineload.Self{PID: loadCaller.PID, UID: uint32(os.Geteuid())} }
	t.Cleanup(func() { loadSelf = prevSelf })
	prev := loadArgsReader
	loadArgsReader = func(pids []int) (map[int][]string, error) {
		out := map[int][]string{}
		for _, p := range pids {
			switch p {
			case 70000:
				out[p] = []string{"implement", "load", "--wait", "--narrow", "--", "go", "test", "./a"}
			case 70001:
				out[p] = []string{"test", "./a"}
			}
		}
		return out, nil
	}
	t.Cleanup(func() { loadArgsReader = prev })
	home, _ := os.UserHomeDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(`{"load": {"narrow_runs": 1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "./a")...)
	if code != 1 || !strings.Contains(out, "the narrow runs' limit of 1 is taken: a narrow run is running or queued ahead (pid 70000)") {
		t.Fatalf("exit %d, want shut on the narrow limit:\n%s%s", code, out, errOut)
	}

	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(`{"load": {"narrow_runs": 0}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = implementCLI(t, narrowArgs("go", "test", "./a")...)
	if code != 1 || !strings.Contains(errOut, implement.NarrowRunsKey) {
		t.Fatalf("exit %d, want a refusal naming %s:\n%s%s", code, implement.NarrowRunsKey, out, errOut)
	}
}

// TestImplementLoadHelpNamesTheNarrowGate: the verb's own help says it.
func TestImplementLoadHelpNamesTheNarrowGate(t *testing.T) {
	_, out, _ := implementCLI(t, "explain", "implement", "load")
	for _, want := range []string{implement.NarrowRunsKey, "narrow run"} {
		if !strings.Contains(out, want) {
			t.Fatalf("help lacks %q", want)
		}
	}
}

// TestImplementLoadHelpNamesEachLineTheWaiterSays: the help names every line
// the waiter says while the gate is shut, as WaitLoad says them (OnWait,
// OnQuiet, OnSettle, OnBackoff): not one line at the start and one at the
// first settle and nothing more (iss-2612020631442138). It reads the long
// help off the command tree, so nothing runs and no home is touched.
func TestImplementLoadHelpNamesEachLineTheWaiterSays(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"implement", "load"})
	if err != nil {
		t.Fatal(err)
	}
	help := strings.Join(strings.Fields(cmd.Long), " ")
	want := "It reads the machine every " + implement.WaitPollInterval.String() + " and, without --json, " +
		"prints a waiting line when it starts waiting, at each look whose conditions holding the gate " +
		"shut differ from its last line's, at the first look to find the gate shut after a settle line, " +
		"when the holder of the command hold goes quiet, and every " + implement.QuietSpan.String() +
		" while those conditions stay the same; a settle line when it first finds the machine free and " +
		"at each free look after a waiting line; and a back-off line at each back-off."
	if !strings.Contains(help, want) {
		t.Errorf("help lacks %q", want)
	}
	if strings.Contains(help, "nothing more until it opens") {
		t.Errorf("help still says the waiter says nothing more until it opens")
	}
}

// TestImplementLoadHelpSaysWhatTheVerbDoes: the help names the reservation
// renewals among what it writes, scopes "never waits" to the load check alone
// (--race-gate waits, and an unknown --site or a stray --timeout is refused),
// names the refusal of a home inside another working tree beside the symlinked
// one, and says a release reservation is never renewed (iss-2610252211480171).
func TestImplementLoadHelpSaysWhatTheVerbDoes(t *testing.T) {
	_, out, _ := implementCLI(t, "explain", "implement", "load")
	help := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{
		"Writes a run-log event, the wait's hold and reservation renewals; refuses an unknown --site.",
		"Without --wait or --race-gate it never waits and never stops anything",
		"or a home inside a git working tree that is not your account's own, is refused",
		"never a release reservation",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q", want)
		}
	}
	if strings.Contains(help, "never refuses, never waits") {
		t.Errorf("help still says the verb never refuses and never waits without --wait")
	}
}

// TestImplementLoadWaitDoesNotRunAProgramFromTheWorkingTree: the command's
// program, found by name on PATH, is held to the in-checkout rule
// (tools.LookPath): a make inside the working tree the waiter runs from, from
// any directory in it, is refused at once, before any wait, and never run. A
// lane's preflight starts `make preflight` through this waiter.
func TestImplementLoadWaitDoesNotRunAProgramFromTheWorkingTree(t *testing.T) {
	waitFixture(t, machine(3, 3, 3))
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	bin, sub := filepath.Join(root, "bin"), filepath.Join(root, "pkg")
	marker := filepath.Join(t.TempDir(), "ran")
	for _, d := range []string{bin, sub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "make"), []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, dir := range []string{root, sub} {
		t.Chdir(dir)
		code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--", "make", "preflight")
		if code != 127 || !strings.Contains(errOut, tools.ErrInsideWorkingTree.Error()) {
			t.Fatalf("from %s: exit %d, want 127 naming the refusal\n%s%s", dir, code, out, errOut)
		}
		if strings.Contains(out, "load gate open") {
			t.Fatalf("from %s: the waiter waited before refusing:\n%s", dir, out)
		}
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatalf("from %s: the make inside the working tree ran (%v)", dir, err)
		}
	}
}
