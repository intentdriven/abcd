package runner

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// standInGate is a stand-in for the abcd that serves a request, and passes for
// the running one. For each order it records its arguments and the order under
// the request's name, then answers open and holds until its standard input
// closes. GATE_SILENT withholds the answer, GATE_AFTER delays it by that many
// seconds, and GATE_CRASH ends it with a failure once it has answered. GATE_SAY
// is a line it writes on standard error.
func standInGate(t *testing.T) (bin, out string) {
	t.Helper()
	out = t.TempDir()
	bin = filepath.Join(t.TempDir(), "abcd")
	script := `#!/bin/sh
d=""; prev=""
for a in "$@"; do [ "$prev" = "--gate" ] && d="$a"; prev="$a"; done
id="${d##*/}"
if grep -q '"release"' "$d/order.json"; then cat "$d/order.json" > "$GATE_OUT/release"; exit 0; fi
echo "$@" > "$GATE_OUT/argv-$id"
cat "$d/order.json" > "$GATE_OUT/order-$id"
[ -n "$GATE_SAY" ] && echo "$GATE_SAY" >&2
[ -n "$GATE_AFTER" ] && sleep "$GATE_AFTER"
a="$d/../../answer/$id"
# Written beside its name and renamed, so no reader finds half of it.
[ -n "$GATE_SILENT" ] || { echo '{"schema_version":1,"result":{"status":"open"}}' > "$a/answer.part" && mv "$a/answer.part" "$a/answer.json"; }
[ -n "$GATE_CRASH" ] && exit 1
cat >/dev/null
echo released > "$GATE_OUT/released-$id"
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	own := ownExecutable
	t.Cleanup(func() { ownExecutable = own })
	ownExecutable = func() (string, error) { return bin, nil }
	// A server sweeps what a killed abcd left; here it sweeps nothing, so no
	// test reaches the account's temporary folder.
	beside := gateSweepBeside
	t.Cleanup(func() { gateSweepBeside = beside })
	gateSweepBeside = func(string, *gateLines) {}
	t.Setenv("GATE_OUT", out)
	for _, name := range []string{"GATE_SILENT", "GATE_AFTER", "GATE_CRASH", "GATE_SAY"} {
		t.Setenv(name, "")
	}
	return bin, out
}

// gateTable makes the process table: procs by pid with their arguments.
func gateTable(t *testing.T, procs func() []machineload.Proc, args map[int][]string) {
	t.Helper()
	table, read, alive := readTable, readArgs, gateAlive
	t.Cleanup(func() { readTable, readArgs, gateAlive = table, read, alive })
	readTable = func() (machineload.Snapshot, error) {
		return machineload.Snapshot{Procs: procs(), HasProcs: true}, nil
	}
	readArgs = func(pids []int) (map[int][]string, error) {
		got := map[int][]string{}
		for _, p := range pids {
			if a, ok := args[p]; ok {
				got[p] = a
			}
		}
		return got, nil
	}
	gateAlive = func(int) bool { return true }
}

func gateProc(pid, ppid int, age time.Duration) machineload.Proc {
	return machineload.Proc{PID: pid, PPID: ppid, Age: age, Name: "abcd"}
}

const gateRoot = 7000

// served is a server of the launch at gateRoot, looked at by the test alone.
func served(t *testing.T, bin string) *GateServer {
	t.Helper()
	s, err := newGateServerIn("", bin, "/lane", "/lane/writes")
	if err != nil {
		t.Fatal(err)
	}
	s.launch = GateLaunch{PID: gateRoot, StartUnix: 1000}
	t.Cleanup(func() {
		for id := range s.active {
			s.end(id, "the test ended")
		}
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func putRequest(t *testing.T, s *GateServer, body string) string {
	t.Helper()
	id, err := NewGateID()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(GateRequestPath(s.Dir(), id), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return id
}

// tie makes the arguments of the waiter at pid name request id, as an asking
// waiter's do.
func tie(args map[int][]string, pid int, id string) {
	a := slices.DeleteFunc(slices.Clone(args[pid]), func(w string) bool { return strings.HasPrefix(w, machineload.AskIDFlag+"=") })
	at := slices.Index(a, "--")
	if at < 0 {
		at = len(a)
	}
	args[pid] = slices.Insert(a, at, machineload.AskIDFlag+"="+id)
}

// askAs puts body as the request the waiter at pid writes.
func askAs(t *testing.T, s *GateServer, args map[int][]string, pid int, body string) string {
	t.Helper()
	id := putRequest(t, s, body)
	tie(args, pid, id)
	return id
}

// look runs the server's looks until request id has its answer.
func look(t *testing.T, s *GateServer, id string) GateAnswer {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s.look()
		a, err := ReadGateAnswer(s.Dir(), id)
		if err == nil {
			return a
		}
		if !errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			t.Fatalf("no answer to %s: %v", id, err)
		}
	}
}

// openAt runs looks until the server has read request id's open answer.
func openAt(t *testing.T, s *GateServer, id string) {
	t.Helper()
	if a := look(t, s, id); a.Refused != "" {
		t.Fatalf("refused: %s", a.Refused)
	}
	s.look()
}

// served reads the order and the arguments the stand-in of request id was given.
func orderOf(t *testing.T, out, id string) (GateOrder, []string) {
	t.Helper()
	var o GateOrder
	raw, err := os.ReadFile(filepath.Join(out, "order-"+id))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	argv, err := os.ReadFile(filepath.Join(out, "argv-"+id))
	if err != nil {
		t.Fatal(err)
	}
	return o, strings.Fields(string(argv))
}

const (
	waitRequest   = `{"schema_version":1,"gate":"tests","timeout_s":60}`
	raceRequest   = `{"schema_version":1,"gate":"race","timeout_s":60}`
	narrowRequest = `{"schema_version":1,"gate":"narrow","timeout_s":60,"command":["go","test","./a/b"],"sequence":"0123456789abcdef"}`
)

// The server finds the asker in the tree it started, and starts the outer
// waiter spelt as a waiter of that gate, so it stands in the queue as itself.
func TestTheGateServerStartsAWaiterForItsLaunch(t *testing.T) {
	bin, out := standInGate(t)
	args := map[int][]string{
		7001: {"implement", "load", "--asking=wait"},
		7002: {"implement", "load", "--asking=wait", "--narrow", "--", "go", "test", "./a/b"},
		// One that stayed in the queue is found as well: nothing rests on
		// an asker taking itself out.
		7003: {"implement", "load", "--race-gate"},
		8001: {"implement", "load", "--asking=race"},
	}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute),
			gateProc(7002, gateRoot, 2*time.Minute), gateProc(7003, gateRoot, 3*time.Minute), gateProc(8001, 1, time.Hour)}
	}, args)
	for body, want := range map[string]struct {
		argv  []string
		gate  string
		asker int
	}{
		waitRequest:   {[]string{"implement", "load", "--wait", "--gate"}, gateTests, 7001},
		raceRequest:   {[]string{"implement", "load", "--race-gate", "--gate"}, gateRace, 7003},
		narrowRequest: {[]string{"implement", "load", "--wait", "--narrow", "--gate"}, gateNarrow, 7002},
	} {
		s := served(t, bin)
		id := askAs(t, s, args, want.asker, body)
		if a := look(t, s, id); a.Refused != "" {
			t.Fatalf("%s: refused: %s", want.gate, a.Refused)
		}
		o, argv := orderOf(t, out, id)
		if o.Gate != want.gate || o.Launch != s.launch || o.Dir != "/lane" || o.Stage != "/lane/writes" || o.Under != 0 {
			t.Errorf("%s: order = %+v", want.gate, o)
		}
		// It names the waiter it stands in for.
		want.argv = slices.Insert(want.argv, len(want.argv)-1, machineload.ForAskerFlag+"="+strconv.Itoa(want.asker))
		if len(argv) < len(want.argv) || !slices.Equal(argv[:len(want.argv)], want.argv) {
			t.Errorf("%s: argv = %q", want.gate, argv)
		}
		if gate, ok := machineload.WaiterGate(argv); !ok || gate != want.gate || !machineload.IsLoadWaiter(argv) {
			t.Errorf("%s: every other waiter reads the outer one at %q, %v", want.gate, gate, ok)
		}
		if want.gate == gateNarrow && (!slices.Contains(argv, "./a/b") || o.Sequence != "0123456789abcdef") {
			t.Errorf("narrow: argv %q, sequence %q", argv, o.Sequence)
		}
		if strings.Contains(strings.Join(argv, " "), "--race-gate") != (want.gate == gateRace) {
			t.Errorf("%s: argv = %q", want.gate, argv)
		}
		// It holds until the done marker.
		s.look()
		if _, err := os.Stat(filepath.Join(out, "released-"+id)); err == nil {
			t.Fatal("released while the command ran")
		}
		if err := os.WriteFile(GateDonePath(s.Dir(), id), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		s.look()
		if _, err := os.Stat(filepath.Join(out, "released-"+id)); err != nil {
			t.Error("the done marker did not release the outer waiter")
		}
		s.look()
		left, err := os.ReadDir(filepath.Join(s.Dir(), "ask"))
		if err != nil || len(left) != 0 {
			t.Errorf("%s: ask/ keeps %v, %v", want.gate, left, err)
		}
	}
}

func TestTheGateServerRefuses(t *testing.T) {
	bin, _ := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait"}, 7002: {"implement", "load", "--asking=wait"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute),
			gateProc(7002, gateRoot, time.Second)}
	}, args)
	s := served(t, bin)
	for body, why := range map[string]string{
		`not json`: "does not parse",
		`{"schema_version":1,"gate":"tests","timeout_s":1,"asker_pid":8001}`:                              "does not parse",
		`{"schema_version":1,"gate":"tests","gate":"race","timeout_s":1}`:                                 "does not parse",
		`{"schema_version":1,"gate":"none","timeout_s":1}`:                                                "no gate",
		`{"schema_version":1,"gate":"tests","timeout_s":1000000}`:                                         "past the bound",
		`{"schema_version":1,"gate":"tests","timeout_s":1,"command":["go"]}`:                              "only a narrow run",
		`{"schema_version":1,"gate":"tests","timeout_s":1,"sequence":"0123456789abcdef"}`:                 "only a narrow run",
		`{"schema_version":1,"gate":"narrow","timeout_s":1,"command":["rm"]}`:                             "not a narrow run",
		`{"schema_version":1,"gate":"narrow","timeout_s":1,"command":["go","test","./a"],"sequence":"x"}`: "not a sequence token",
		`{"schema_version":1,"gate":"race","timeout_s":1}`:                                                "no waiter at this gate",
	} {
		id := putRequest(t, s, body)
		if a := look(t, s, id); !strings.Contains(a.Refused, why) {
			t.Errorf("%s: answer %q, want it to say %q", body, a.Refused, why)
		}
	}
	// One request at a time waits for a place: the first is still queued, so
	// a second is shut.
	t.Setenv("GATE_SILENT", "1")
	first := askAs(t, s, args, 7001, waitRequest)
	s.look()
	if !s.Queued() {
		t.Error("an unanswered outer waiter is not counted as queued")
	}
	second := askAs(t, s, args, 7002, waitRequest)
	if a := look(t, s, second); !strings.Contains(a.Refused, "still waiting") {
		t.Errorf("second request: %q", a.Refused)
	}
	if _, err := ReadGateAnswer(s.Dir(), first); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the first was answered: %v", err)
	}
}

// A request from beneath an asker whose gate is open takes no place: its outer
// waiter is spelt as no waiter and runs under the one that holds. One beneath
// an asker that is not open, or that holds no place at that gate, is asked for
// as any other is.
func TestANestedRequestTakesNoPlace(t *testing.T) {
	bin, out := standInGate(t)
	var procs []machineload.Proc
	args := map[int][]string{
		7001: {"implement", "load", "--asking=wait"},
		7003: {"implement", "load", "--asking=wait"},
		7005: {"implement", "load", "--asking=race"},
	}
	gateTable(t, func() []machineload.Proc { return procs }, args)
	// 7002 is the command 7001 runs, and 7003 and 7005 ask from beneath it.
	outer := []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	inner := []machineload.Proc{gateProc(7002, 7001, time.Second), gateProc(7003, 7002, time.Second), gateProc(7005, 7002, time.Second)}

	s := served(t, bin)
	procs = outer
	first := askAs(t, s, args, 7001, waitRequest)
	openAt(t, s, first)
	procs = append(slices.Clone(outer), inner...)
	nested := askAs(t, s, args, 7003, waitRequest)
	openAt(t, s, nested)
	o, argv := orderOf(t, out, nested)
	var holder int
	for id, c := range s.active {
		if id == first {
			holder = c.cmd.Process.Pid
		}
	}
	if holder == 0 || o.Under != holder {
		t.Errorf("nested order runs under %d, want the holder %d", o.Under, holder)
	}
	if _, waiter := machineload.WaiterGate(argv); waiter {
		t.Errorf("a nested outer waiter is spelt as a waiter: %q", argv)
	}
	// A gate the holder has no place at is asked for as any request is.
	race := askAs(t, s, args, 7005, raceRequest)
	openAt(t, s, race)
	if o, argv := orderOf(t, out, race); o.Under != 0 || !slices.Contains(argv, "--race-gate") {
		t.Errorf("a race request under a first gate's hold: under %d, argv %q", o.Under, argv)
	}
	// The nested run ends with the place it runs under.
	if err := os.WriteFile(GateDonePath(s.Dir(), first), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.look()
	s.look()
	if _, still := s.active[nested]; still {
		t.Error("a nested run outlived the place it ran under")
	}

	// Beneath an asker that is still queued, a request waits its turn.
	t.Setenv("GATE_SILENT", "1")
	s = served(t, bin)
	procs = outer
	askAs(t, s, args, 7001, waitRequest)
	s.look()
	procs = append(slices.Clone(outer), inner...)
	early := askAs(t, s, args, 7003, waitRequest)
	if a := look(t, s, early); !strings.Contains(a.Refused, "still waiting") {
		t.Errorf("a request beneath a queued asker: %q", a.Refused)
	}
}

// Past the requests a command is answered for, each later one is told the gate
// is shut.
func TestTheGateServerClosesAfterItsBound(t *testing.T) {
	bin, _ := standInGate(t)
	gateTable(t, func() []machineload.Proc { return nil }, nil)
	s := served(t, bin)
	for i := range maxGateRequests {
		s.seen[strconv.Itoa(i)] = true
	}
	for range 2 {
		id := putRequest(t, s, waitRequest)
		if a := look(t, s, id); !strings.Contains(a.Refused, "has asked for the gate") {
			t.Errorf("answer %q", a.Refused)
		}
	}
}

// A process table that does not read once is read again, and one that never
// does is named in the refusal.
func TestTheGateServerLooksAgainAtAnUnreadableTable(t *testing.T) {
	bin, _ := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	}, args)
	read := readTable
	fails := 2
	readTable = func() (machineload.Snapshot, error) {
		if fails > 0 {
			fails--
			return machineload.Snapshot{}, errors.New("ps failed")
		}
		return read()
	}
	s := served(t, bin)
	id := askAs(t, s, args, 7001, waitRequest)
	if a := look(t, s, id); a.Refused != "" {
		t.Errorf("after two failed reads: %q", a.Refused)
	}
	fails = 1 << 30
	s = served(t, bin)
	id = askAs(t, s, args, 7001, waitRequest)
	if a := look(t, s, id); !strings.Contains(a.Refused, "process table could not be read") {
		t.Errorf("answer %q", a.Refused)
	}
}

// A look unlinks every name it can and walks no folder, and the directory goes
// at Close whatever was put under it and whatever modes were set.
func TestTheGateDirectoryStaysSmallAndIsRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes what a mode forbids")
	}
	bin, _ := standInGate(t)
	gateTable(t, func() []machineload.Proc { return nil }, nil)
	s := served(t, bin)
	leave := func() {
		sealed := filepath.Join(s.Dir(), "ask", "sealed")
		if err := os.MkdirAll(filepath.Join(sealed, "deeper"), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{filepath.Join(sealed, "deeper", "f"), filepath.Join(s.Dir(), "ask", "junk"),
			GateDonePath(s.Dir(), "00000000000000aa")} {
			if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chmod(filepath.Join(sealed, "deeper"), 0); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(sealed, 0); err != nil {
			t.Fatal(err)
		}
	}
	leave()
	s.look()
	left, err := os.ReadDir(filepath.Join(s.Dir(), "ask"))
	if err != nil || len(left) != 1 || left[0].Name() != "sealed" {
		t.Errorf("ask/ keeps %v, %v; want the folder alone", left, err)
	}
	if info, err := os.Lstat(filepath.Join(s.Dir(), "ask", "sealed")); err != nil || info.Mode().Perm() != 0 {
		t.Errorf("a look walked into a folder: %v, %v", info, err)
	}
	if err := s.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	if _, err := os.Stat(s.Dir()); !os.IsNotExist(err) {
		t.Errorf("the gate directory stayed: %v", err)
	}
}

// Only the abcd that is running serves a gate.
func TestAGateIsServedByTheRunningAbcdAlone(t *testing.T) {
	bin, _ := standInGate(t)
	other := filepath.Join(t.TempDir(), "abcd")
	if err := os.WriteFile(other, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if s, err := newGateServerIn("", other, t.TempDir(), ""); err == nil {
		_ = s.Close()
		t.Error("another binary was taken")
	}
	s, err := newGateServerIn("", bin, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

// The holds of an outer waiter that did not leave cleanly are given up by a
// second run of abcd.
func TestADeadOutersHoldsAreGivenUp(t *testing.T) {
	bin, out := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait", "--", "make", "x"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	}, args)
	t.Setenv("GATE_CRASH", "1")
	s := served(t, bin)
	askAs(t, s, args, 7001, waitRequest)
	s.look()
	var pid int
	for _, c := range s.active {
		pid = c.cmd.Process.Pid
		<-c.exited
	}
	s.look()
	raw, err := os.ReadFile(filepath.Join(out, "release"))
	if err != nil {
		t.Fatalf("no release was asked for: %v", err)
	}
	var o GateOrder
	if err := json.Unmarshal(raw, &o); err != nil || o.Release != pid {
		t.Errorf("release order %s, %v; want pid %d", raw, err, pid)
	}
}

// An asker that is gone, having written no done marker, has its waiter released.
func TestTheGateServerReleasesAGoneAsker(t *testing.T) {
	bin, out := standInGate(t)
	args := map[int][]string{7001: {"implement", "load", "--asking=wait"}}
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(gateRoot, 1, time.Hour), gateProc(7001, gateRoot, time.Minute)}
	}, args)
	gone := false
	gateAlive = func(pid int) bool { return !gone || pid != 7001 }
	s := served(t, bin)
	id := askAs(t, s, args, 7001, waitRequest)
	openAt(t, s, id)
	if _, err := os.Stat(filepath.Join(out, "released-"+id)); err == nil {
		t.Fatal("released while the asker waited")
	}
	gone = true
	s.look()
	if _, err := os.Stat(filepath.Join(out, "released-"+id)); err != nil {
		t.Error("the waiter of a gone asker was not released")
	}
}

// A waiter reads the order its server wrote, the one a release is given in
// included, bounded and through no link.
func TestAServersOrderReadsForItsWaiter(t *testing.T) {
	bin, _ := standInGate(t)
	s := served(t, bin)
	dir := gateOrderPath(s.Dir(), "00112233aabbccdd")
	want := GateOrder{SchemaVersion: gateSchema, Gate: gateTests, Launch: s.launch}
	if _, err := s.outer(context.Background(), dir, want, 0); err != nil {
		t.Fatal(err)
	}
	release := filepath.Join(dir, gateReleasePrefix+"4242")
	if _, err := s.outer(context.Background(), release, GateOrder{SchemaVersion: gateSchema, Release: 4242}, 0); err != nil {
		t.Fatal(err)
	}
	for at, gate := range map[string]string{dir: gateTests, release: ""} {
		if o, err := ReadGateOrder(at, os.Getpid()); err != nil || o.Gate != gate {
			t.Errorf("the server's order reads as %+v, %v", o, err)
		}
		if _, err := ReadGateOrder(at, os.Getpid()+1); err == nil {
			t.Error("an order was read for another process")
		}
	}
	file := filepath.Join(dir, gateOrderFile)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(raw, strings.Repeat(" ", gateMaxBytes)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGateOrder(dir, os.Getpid()); err == nil {
		t.Error("a file over the bound was read")
	}
	other := filepath.Join(t.TempDir(), gateOrderFile)
	if err := os.WriteFile(other, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, file); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGateOrder(dir, os.Getpid()); err == nil {
		t.Error("a link was followed")
	}
}
