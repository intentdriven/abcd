package implement

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// A waiter that cannot write its hold opens none of the three gates, the race
// gate that takes no hold at one preflight at a time included.
func TestAWaiterThatCannotWriteItsHoldRefuses(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only folder")
	}
	home := t.TempDir()
	dir := abcdhome.Path(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	for gate, set := range map[string]func(*WaitRequest){
		GateTests:  func(*WaitRequest) {},
		GateRace:   func(r *WaitRequest) { r.Race = true },
		GateNarrow: func(r *WaitRequest) { r.Narrow, r.Command = true, true },
	} {
		req := waitReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1})
		set(&req)
		res, err := WaitLoad(req)
		if err == nil || res.Status == WaitOpen || !strings.Contains(err.Error(), "fence") {
			t.Errorf("%s gate: status %q, err %v; want a refusal that names the fence", gate, res.Status, err)
		}
	}
}

// The launch a served test's order names: its process, and when it started.
const (
	launchPID = 70
	launchAge = 5 * time.Minute
)

// serving is the abcd a served test's waiter answers to: its parent.
var serving = os.Getppid()

// gateFolder is a gate directory as the serving abcd makes one.
func gateFolder(t *testing.T) string {
	t.Helper()
	dir, release, err := runner.NewGateFolderForTest(t.TempDir(), serving)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	return dir
}

// orderAt is the directory of request id's order in the gate directory gate.
func orderAt(gate, id string) string { return filepath.Join(gate, fence.GateOrders, id) }

// order is the order abcd writes for a request of its launch at gate.
func order(gate string) runner.GateOrder {
	return runner.GateOrder{SchemaVersion: 1, Gate: gate, TimeoutS: 120, HasCommand: true, Dir: "/lane", Stage: "/lane/writes",
		Launch: runner.GateLaunch{PID: launchPID, StartUnix: waitT0.Add(-launchAge).Unix()}}
}

// answerAt is where the waiter of the order in orderDir writes its answer.
func answerAt(orderDir string) string {
	return runner.GateAnswerPath(filepath.Dir(filepath.Dir(orderDir)), filepath.Base(orderDir))
}

// writeOrder writes o as abcd does and gives the outer waiter's directory.
func writeOrder(t *testing.T, o runner.GateOrder) string {
	t.Helper()
	dir := orderAt(gateFolder(t), "00112233aabbccdd")
	writeOrderAt(t, dir, o)
	return dir
}

// writeOrderAt writes o into the order's directory dir, with its place for an
// answer.
func writeOrderAt(t *testing.T, dir string, o runner.GateOrder) {
	t.Helper()
	for _, d := range []string{dir, filepath.Dir(answerAt(dir))} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "order.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// serveOnce serves o on outer, releasing the waiter once it has answered, and
// gives the answer it wrote.
func serveOnce(t *testing.T, o runner.GateOrder, outer WaitRequest) (WaitResult, string) {
	t.Helper()
	dir := writeOrder(t, o)
	released := make(chan struct{})
	served := make(chan error, 1)
	go func() { served <- ServeGate(dir, outer, released) }()
	var raw []byte
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		var err error
		if raw, err = os.ReadFile(answerAt(dir)); err == nil {
			break
		}
		select {
		case err := <-served:
			t.Fatalf("the outer waiter left with no answer: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the outer waiter wrote no answer")
		}
	}
	close(released)
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	var a runner.GateAnswer
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	var res WaitResult
	if a.Refused != "" {
		t.Fatalf("refused: %s", a.Refused)
	}
	if err := json.Unmarshal(a.Result, &res); err != nil {
		t.Fatal(err)
	}
	return res, string(raw)
}

// startServed serves o on outer and returns once it has answered, with the
// waiter still there; release ends it.
func startServed(t *testing.T, o runner.GateOrder, outer WaitRequest) (dir string, release func()) {
	t.Helper()
	dir = writeOrder(t, o)
	released := make(chan struct{})
	served := make(chan error, 1)
	go func() { served <- ServeGate(dir, outer, released) }()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(answerAt(dir)); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the outer waiter wrote no answer")
		}
	}
	return dir, func() {
		close(released)
		if err := <-served; err != nil {
			t.Fatal(err)
		}
	}
}

// holds are the hold records under home, by file.
func holds(t *testing.T, home string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, gate := range []string{GateTests, GateRace, GateNarrow} {
		raw, err := os.ReadFile(filepath.Join(abcdhome.Path(home), holdFileName(gate)))
		if err == nil {
			out[gate] = string(raw)
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return out
}

// outside is a gate directory and the outer waiter a test starts for the one
// request it holds, judging on its own fake machine.
type outside struct {
	t        *testing.T
	dir      string
	outer    WaitRequest
	released chan struct{}
	served   chan error
	request  map[string]any
	refuse   string
}

func newOutside(t *testing.T, outer WaitRequest) *outside {
	o := &outside{t: t, dir: gateFolder(t), outer: outer, released: make(chan struct{}), served: make(chan error, 1)}
	if err := os.Mkdir(filepath.Join(o.dir, "ask"), 0o700); err != nil {
		t.Fatal(err)
	}
	return o
}

// serve answers the request in the directory, as abcd does outside, and returns
// once the answer is there.
func (o *outside) serve() {
	if o.request != nil {
		return
	}
	names, err := filepath.Glob(filepath.Join(o.dir, "ask", "*.request"))
	if err != nil || len(names) != 1 {
		o.t.Fatalf("requests = %q, %v; want one", names, err)
	}
	raw, err := os.ReadFile(names[0])
	if err != nil {
		o.t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &o.request); err != nil {
		o.t.Fatal(err)
	}
	id := strings.TrimSuffix(filepath.Base(names[0]), ".request")
	orderDir := orderAt(o.dir, id)
	if err := os.MkdirAll(orderDir, 0o700); err != nil {
		o.t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(answerAt(orderDir)), 0o700); err != nil {
		o.t.Fatal(err)
	}
	if o.refuse != "" {
		if err := runner.WriteGateAnswer(orderDir, runner.GateAnswer{Refused: o.refuse}); err != nil {
			o.t.Fatal(err)
		}
		return
	}
	var ask runner.GateRequest
	if raw, err = os.ReadFile(names[0]); err == nil {
		err = json.Unmarshal(raw, &ask)
	}
	if err != nil {
		o.t.Fatal(err)
	}
	ord := order(ask.Gate)
	ord.TimeoutS, ord.Command, ord.Sequence = ask.TimeoutS, ask.Command, ask.Sequence
	if raw, err = json.Marshal(ord); err != nil {
		o.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orderDir, "order.json"), raw, 0o600); err != nil {
		o.t.Fatal(err)
	}
	go func() { o.served <- ServeGate(orderDir, o.outer, o.released) }()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if _, err := runner.ReadGateAnswer(o.dir, id); !errors.Is(err, fs.ErrNotExist) {
			return
		}
		if time.Now().After(deadline) {
			o.t.Fatal("the outer waiter wrote no answer")
		}
	}
}

// asking is a waiter inside a fence: it is named o's directory, and reading the
// machine is a failure of the test.
func (o *outside) asking(words []string) WaitRequest {
	clock := &fakeClock{now: waitT0}
	return WaitRequest{
		Getenv: func(name string) string {
			if name == "ABCD_STAGE_GATE" {
				return o.dir
			}
			return ""
		},
		Read: func() (machineload.Snapshot, error) {
			o.t.Error("the asking waiter read the machine")
			return machineload.Snapshot{}, machineload.ErrUnsupported
		},
		Home: filepath.Join(o.dir, "no-home"), Now: clock.Now, Timeout: time.Hour, Command: true, Words: words,
		Sleep: func(d time.Duration) { clock.Sleep(d); o.serve() },
	}
}

// The asker writes closed fields and opens only on the outer waiter's answer.
// The outer waiter keeps the gate shut on a loaded machine, holds in its own
// name while the command runs, and releases when told to.
func TestAnAskingWaiterOpensOnTheOuterWaitersAnswer(t *testing.T) {
	home := t.TempDir()
	const outer = 90
	o := newOutside(t, waitReq(home, outer, &fakeClock{now: waitT0}, poll{load: 1000}, poll{load: 1000}, poll{load: 1}))
	res, err := WaitLoad(o.asking(nil))
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitOpen || !res.Asked || res.EndMark == nil || !slices.Contains(res.WaitedOn, WaitOnLoad) {
		t.Fatalf("result = %+v", res)
	}
	var keys []string
	for k := range o.request {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"gate", "schema_version", "timeout_s"}) {
		t.Errorf("request fields = %q", keys)
	}
	select {
	case err := <-o.served:
		t.Fatalf("the outer waiter left while the command ran: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	root, err := os.OpenRoot(abcdhome.Path(home))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	h, ok := readHoldIn(root, GateTests)
	if !ok || h.PID != outer || h.Form != HoldCommand || h.Dir != "/lane" {
		t.Fatalf("hold = %+v, %v; want a command hold in the outer waiter's name", h, ok)
	}
	res.EndMark()
	if done, _ := filepath.Glob(filepath.Join(o.dir, "ask", "*.done")); len(done) != 1 {
		t.Errorf("done markers = %q", done)
	}
	close(o.released)
	if err := <-o.served; err != nil {
		t.Fatal(err)
	}
	if h, ok := readHoldIn(root, GateTests); ok {
		t.Errorf("the hold stayed: %+v", h)
	}
}

func TestANarrowRequestCarriesItsWords(t *testing.T) {
	home := t.TempDir()
	words := []string{"go", "test", "./internal/core/fence"}
	o := newOutside(t, narrowReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1}))
	req := o.asking(words)
	req.Narrow, req.Sequence = true, "0123456789abcdef"
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen || res.Gate != GateNarrow {
		t.Fatalf("result = %+v, %v", res, err)
	}
	got, _ := o.request["command"].([]any)
	if len(got) != len(words) || o.request["gate"] != GateNarrow || o.request["sequence"] != "0123456789abcdef" {
		t.Errorf("request = %v", o.request)
	}
	res.EndMark()
	close(o.released)
	if err := <-o.served; err != nil {
		t.Fatal(err)
	}
}

func TestAnAskingWaiterStaysShut(t *testing.T) {
	o := newOutside(t, WaitRequest{})
	o.refuse = "the request names no gate there is"
	res, err := WaitLoad(o.asking(nil))
	if err == nil || res.Status == WaitOpen || !strings.Contains(err.Error(), o.refuse) {
		t.Errorf("refused: %+v, %v", res, err)
	}
	// Nothing outside answers: the asker gives up after its own timeout.
	o = newOutside(t, WaitRequest{})
	req := o.asking(nil)
	clock := &fakeClock{now: waitT0}
	req.Now, req.Sleep = clock.Now, clock.Sleep
	res, err = WaitLoad(req)
	if err != nil || res.Status != WaitTimedOut {
		t.Errorf("unanswered: %+v, %v", res, err)
	}
}

// A preflight's waiter inside a fence keeps the watch on its own checkout, and
// gives up its request when the checkout moves.
func TestAnAskingWaiterKeepsItsOwnPreflightWatch(t *testing.T) {
	o := newOutside(t, WaitRequest{})
	req := o.asking(nil)
	clock := &fakeClock{now: waitT0}
	req.Now, req.Sleep = clock.Now, clock.Sleep
	req.Race, req.Command, req.Dir = true, false, "/lane"
	req.PreflightState = strings.Repeat("a", 40) + " clean"
	looks := 0
	req.ReadTree = func(string) (TreeState, error) {
		looks++
		if looks < 3 {
			return TreeState{Head: strings.Repeat("a", 40)}, nil
		}
		return TreeState{Head: strings.Repeat("b", 40)}, nil
	}
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitGaveUp || !strings.Contains(res.GaveUp, "HEAD moved") {
		t.Fatalf("result = %+v, %v", res, err)
	}
	if done, _ := filepath.Glob(filepath.Join(o.dir, "ask", "*.done")); len(done) != 1 {
		t.Errorf("done markers = %q", done)
	}
}

// servedTable is a served test's machine: the outer waiter at 90 (waitReq's
// chain) beside procs, at a load of 1.
func servedTable(home string, clock *fakeClock, args map[int][]string, procs ...machineload.Proc) WaitRequest {
	return waitReq(home, 90, clock, poll{load: 1, procs: procs, args: args})
}

func abcdAt(pid, ppid, pgid int, age time.Duration) machineload.Proc {
	return machineload.Proc{PID: pid, PPID: ppid, PGID: pgid, UID: 501, Age: age, Name: "abcd"}
}

// The outer waiter stands in the queue as itself. It leaves out the launch it
// serves, the process abcd started with its descendants and its group, and
// nothing else: not what those processes claim to be.
func TestAServedWaiterStandsInTheQueueAsItself(t *testing.T) {
	waiter := []string{"implement", "load", "--wait", "--", "make", "x"}
	launch := machineload.Proc{PID: launchPID, PPID: serving, PGID: launchPID, UID: 501, Age: launchAge, Name: "claude"}
	// Beneath the launch: a process posing as a waiter, the asker under it,
	// and a waiter that left the tree and stayed in the group.
	inside := []machineload.Proc{launch, abcdAt(71, launchPID, launchPID, 4*time.Minute),
		abcdAt(72, 71, launchPID, time.Minute), abcdAt(73, 1, launchPID, 3*time.Minute)}
	args := map[int][]string{
		50: waiter, 71: waiter, 73: waiter, 74: waiter,
		72: {"implement", "load", "--asking=wait", "--", "make", "x"},
	}
	for name, c := range map[string]struct {
		procs []machineload.Proc
		order func(*runner.GateOrder)
		want  string
	}{
		"the launch's own": {procs: inside, want: WaitOpen},
		"an older waiter of another launch": {want: WaitTimedOut,
			procs: append(slices.Clone(inside), abcdAt(50, 1, 50, 10*time.Minute))},
		"a process that left the tree and the group": {want: WaitTimedOut,
			procs: append(slices.Clone(inside), abcdAt(74, 1, 74, 3*time.Minute))},
		"a launch that is not the serving abcd's own": {want: WaitTimedOut,
			procs: append([]machineload.Proc{{PID: launchPID, PPID: 1, PGID: launchPID, UID: 501, Age: launchAge, Name: "claude"}}, inside[1:]...)},
		"a launch whose start is not the one recorded": {want: WaitTimedOut, procs: inside,
			order: func(o *runner.GateOrder) { o.Launch.StartUnix -= 3600 }},
	} {
		o := order(GateTests)
		if c.order != nil {
			c.order(&o)
		}
		res, _ := serveOnce(t, o, servedTable(t.TempDir(), &fakeClock{now: waitT0}, args, c.procs...))
		if res.Status != c.want {
			t.Errorf("%s: status %q (waited on %q), want %q", name, res.Status, res.Still, c.want)
		}
	}
}

// A release that comes while the outer waiter takes its last look, or while it
// is still queued, leaves no hold behind.
func TestAReleasedServedWaiterLeavesNoHold(t *testing.T) {
	for name, load := range map[string]float64{"during the open look": 1, "while queued": 1000} {
		home := t.TempDir()
		clock := &fakeClock{now: waitT0}
		released := make(chan struct{})
		release := sync.OnceFunc(func() { close(released) })
		outer := waitReq(home, 90, clock, poll{load: load})
		outer.Sleep = func(d time.Duration) {
			clock.Sleep(d)
			if d == WaitOpenPause || load > 1 {
				release()
			}
		}
		dir := writeOrder(t, order(GateTests))
		if err := ServeGate(dir, outer, released); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := holds(t, home); len(got) != 0 {
			t.Errorf("%s: holds stayed: %v", name, got)
		}
		if _, err := os.Stat(answerAt(dir)); err == nil {
			t.Errorf("%s: a released waiter answered", name)
		}
	}
}

// Two tries of one narrow run in one launch are one wait: its budget is keyed
// on the launch's checkout, write folders and words, so the second starts from
// what the first spent.
func TestAServedNarrowRunKeepsItsBudgetByItsLaunch(t *testing.T) {
	home := t.TempDir()
	clock := &fakeClock{now: waitT0}
	words := []string{"go", "test", "./internal/core/fence"}
	o := order(GateNarrow)
	o.Command = words
	// A whole run long queued with a slot free: the narrow run stands aside
	// for it, which spends its allowance.
	args := map[int][]string{50: {"implement", "load", "--wait", "--", "make", "x"}}
	for try := range 2 {
		outer := servedTable(home, clock, args, abcdAt(50, 1, 50, time.Hour))
		if res, _ := serveOnce(t, o, outer); res.Status != WaitTimedOut {
			t.Fatalf("try %d: %+v", try, res)
		}
	}
	root, err := os.OpenRoot(abcdhome.Path(home))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	got, ok := loadCarry(root, narrowCarryKey("/lane", "/lane/writes", words), clock.Now())
	if !ok || !got.First.Equal(waitT0) {
		t.Errorf("carried = %+v, %v; want the first try's start, %v", got, ok, waitT0)
	}
}

// At the disk floor, a served waiter trims for the launch's checkout.
func TestAServedWaiterTrimsForItsLaunchsCheckout(t *testing.T) {
	home := t.TempDir()
	free := 3 * gib
	trimmingDisk(t, home, &free)
	var dirs []string
	withTrimAtFloor(t, func(_, dir string, _ time.Time, _ func(string)) worktree.FloorTrim {
		dirs = append(dirs, dir)
		free = 63 * gib
		return goStepTrim(60 * gib)
	})
	o := order(GateTests)
	o.TimeoutS = 3600 // a trim starts only with that much of the wait left
	res, _ := serveOnce(t, o, waitReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1}))
	if res.Status != WaitOpen || !slices.Equal(dirs, []string{"/lane"}) {
		t.Errorf("status %q, trimmed for %q", res.Status, dirs)
	}
}

// A nested request runs under the place its launch holds: it passes the queue
// that place passed, takes no hold, and changes none, before and after that
// place is given up.
func TestANestedServedRunTakesNoPlace(t *testing.T) {
	home := t.TempDir()
	const holder = 80
	clock := &fakeClock{now: waitT0}
	dir, release := startServed(t, order(GateTests), waitReq(home, holder, clock, poll{load: 1}))
	held := holds(t, home)
	if len(held) == 0 {
		t.Fatal("the holder took no hold")
	}
	// The holder, running as the serving abcd started it, and another account's
	// waiter queued meanwhile.
	procs := []machineload.Proc{abcdAt(holder, serving, holder, time.Minute),
		{PID: 81, PPID: holder, PGID: holder, UID: 501, Age: time.Minute, Name: "cat"},
		abcdAt(50, 1, 50, 30*time.Second)}
	args := map[int][]string{holder: {"implement", "load", "--wait", "--gate", dir},
		50: {"implement", "load", "--wait", "--", "make", "x"}}
	next := func(under int) WaitResult {
		o := order(GateTests)
		o.Under = under
		res, _ := serveOnce(t, o, servedTable(home, &fakeClock{now: clock.Now()}, args, procs...))
		return res
	}
	if res := next(holder); res.Status != WaitOpen {
		t.Errorf("nested: %q (waited on %q)", res.Status, res.Still)
	}
	if got := holds(t, home); len(got) != len(held) || got[GateTests] != held[GateTests] {
		t.Errorf("a nested run changed the holds: %v, were %v", got, held)
	}
	if res := next(0); res.Status == WaitOpen {
		t.Error("a request of its own passed the queue and the hold")
	}
	// A waiter the serving abcd did not start is not one it runs under.
	ownParent := procs[0].PPID
	procs[0].PPID = 1
	if res := next(holder); res.Status == WaitOpen {
		t.Error("an order passed the hold of a waiter that is not the serving abcd's own")
	}
	procs[0].PPID = ownParent
	release()
	// With the place gone, a nested waiter still takes none while it is open.
	o := order(GateTests)
	o.Under = holder
	_, done := startServed(t, o, servedTable(home, &fakeClock{now: clock.Now()}, args, procs...))
	if got := holds(t, home); len(got) != 0 {
		t.Errorf("a nested run took a hold: %v", got)
	}
	done()
}

// The answer names no other checkout and no path under the home.
func TestAServedAnswerNamesNoCheckout(t *testing.T) {
	home := t.TempDir()
	writeHold(t, home, WaitHolder{PID: 50, StartUnix: waitT0.Add(-10 * time.Minute).Unix(), Opened: waitT0,
		Until: waitT0.Add(time.Hour), Form: HoldCommand, Gate: GateTests, Dir: "/elsewhere/other-checkout", Sequence: "0123456789abcdef"})
	res, raw := serveOnce(t, order(GateTests), servedTable(home, &fakeClock{now: waitT0}, nil, abcdAt(50, 1, 50, 10*time.Minute)))
	if res.Status != WaitTimedOut || res.Holder == nil || res.Holder.PID != 50 {
		t.Fatalf("result = %+v", res)
	}
	if strings.Contains(raw, "other-checkout") || strings.Contains(raw, "0123456789abcdef") {
		t.Errorf("answer = %s", raw)
	}
	t.Setenv("HOME", home)
	out := answerable(WaitResult{Reason: home + "/a", DiskNote: home + "/b", DiskTrim: home + "/c", MemoryNote: home + "/d",
		SlotsNote: home + "/e", LimitSource: home + "/f", Holder: &WaitHolder{Dir: "/elsewhere"}, Quiet: &QuietHolder{Checkout: "/elsewhere"},
		Hold: &WaitHolder{Dir: "/elsewhere"}, Malformed: home + "/g", MarkNote: home + "/h",
		// The releases are read where abcd runs, so a failed reading's cause
		// names that checkout.
		ReleaseNote: "the releases being cut could not be read, so none holds this wait: open /elsewhere/x: permission denied"})
	got, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), home) || strings.Contains(string(got), "/elsewhere") {
		t.Errorf("answer = %s", got)
	}
}

// A release order gives up every hold in the named waiter's name.
func TestAReleaseOrderGivesUpADeadWaitersHolds(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	for gate, pid := range map[string]int{GateTests: 4321, GateRace: 4321, GateNarrow: 99} {
		raw, err := json.Marshal(WaitHolder{PID: pid, Server: serving, Opened: waitT0, Until: waitT0.Add(time.Hour), Form: HoldCommand, Gate: gate})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(abcdhome.Path(home), holdFileName(gate)), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir := writeOrder(t, runner.GateOrder{SchemaVersion: 1, Release: 4321})
	if err := ServeGate(dir, WaitRequest{Home: home}, nil); err != nil {
		t.Fatal(err)
	}
	if got := holds(t, home); len(got) != 1 || got[GateNarrow] == "" {
		t.Errorf("holds = %v; want the other waiter's alone", got)
	}
}

// A waiter takes an order from under order/ of the gate directory its own
// parent serves, and from nowhere else: nothing is given up otherwise.
func TestAnOrderCountsOnlyFromItsServersGateDirectory(t *testing.T) {
	release := runner.GateOrder{SchemaVersion: 1, Release: 4242}
	made := func(t *testing.T, server int, held bool) string {
		dir, let, err := runner.NewGateFolderForTest(t.TempDir(), server)
		if err != nil {
			t.Fatal(err)
		}
		if !held {
			let()
		}
		t.Cleanup(let)
		return orderAt(dir, "00112233aabbccdd")
	}
	for name, at := range map[string]func(*testing.T) string{
		"a folder with no owner lock": func(t *testing.T) string {
			return orderAt(filepath.Join(t.TempDir(), fence.GateFolderPrefix+"x"), "00112233aabbccdd")
		},
		"a lock that names another process": func(t *testing.T) string { return made(t, serving+1, true) },
		"a lock nobody holds":               func(t *testing.T) string { return made(t, serving, false) },
		"a folder that is no gate directory": func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "00112233aabbccdd")
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			holdRecord(t, home, WaitHolder{PID: 4242, Server: serving})
			dir := at(t)
			writeOrderAt(t, dir, release)
			if err := ServeGate(dir, WaitRequest{Home: home}, nil); err == nil || !strings.Contains(err.Error(), "no order to serve") {
				t.Errorf("err = %v, want the order refused", err)
			}
			if _, ok := holds(t, home)[GateTests]; !ok {
				t.Error("the hold was given up")
			}
		})
	}
}

// A release order gives up the holds its own server's waiters took, and no
// other hold in the same name.
func TestAReleaseOrderGivesUpItsServersHoldsAlone(t *testing.T) {
	for server, stays := range map[int]bool{serving: false, serving + 1: true, 0: true} {
		home := t.TempDir()
		holdRecord(t, home, WaitHolder{PID: 4242, Server: server})
		if err := ServeGate(writeOrder(t, runner.GateOrder{SchemaVersion: 1, Release: 4242}), WaitRequest{Home: home}, nil); err != nil {
			t.Fatal(err)
		}
		if _, ok := holds(t, home)[GateTests]; ok != stays {
			t.Errorf("a hold taken for %d: held = %v, want %v", server, ok, stays)
		}
	}
}

// holdRecord writes h under home as the first gate's hold.
func holdRecord(t *testing.T, home string, h WaitHolder) {
	t.Helper()
	h.Opened, h.Until, h.Form, h.Gate = waitT0, waitT0.Add(time.Hour), HoldCommand, GateTests
	raw, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, holdFileName(GateTests)), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}
