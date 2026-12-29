package implement

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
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

// outside is a gate directory and the outer waiter a test starts for the one
// request it holds, judging on its own fake machine.
type outside struct {
	t        *testing.T
	dir      string
	outer    WaitRequest
	asker    int
	released chan struct{}
	served   chan error
	request  map[string]any
	refuse   string
}

func newOutside(t *testing.T, outer WaitRequest, asker int) *outside {
	o := &outside{t: t, dir: t.TempDir(), outer: outer, asker: asker, released: make(chan struct{}), served: make(chan error, 1)}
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
	orderDir := filepath.Dir(runner.GateAnswerPath(o.dir, id))
	if err := os.MkdirAll(orderDir, 0o700); err != nil {
		o.t.Fatal(err)
	}
	if o.refuse != "" {
		if err := runner.WriteGateAnswer(orderDir, runner.GateAnswer{Refused: o.refuse}); err != nil {
			o.t.Fatal(err)
		}
		return
	}
	command, _ := o.request["command"].([]any)
	order := map[string]any{"schema_version": 1, "asker_pid": o.asker, "gate": o.request["gate"],
		"timeout_s": o.request["timeout_s"], "has_command": true, "command": command, "dir": "/lane"}
	raw, err = json.Marshal(order)
	if err != nil {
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

// The asker writes closed fields, opens only on the outer waiter's answer, and
// the outer waiter keeps the gate shut on a loaded machine, holds in the
// asker's name while its command runs, and releases when told to.
func TestAnAskingWaiterOpensOnTheOuterWaitersAnswer(t *testing.T) {
	home := t.TempDir()
	const asker = 90
	o := newOutside(t, waitReq(home, asker, &fakeClock{now: waitT0}, poll{load: 1000}, poll{load: 1000}, poll{load: 1}), asker)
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
	if !ok || h.PID != asker || h.Form != HoldCommand || h.Dir != "/lane" {
		t.Fatalf("hold = %+v, %v; want a command hold in the asker's name", h, ok)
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
	o := newOutside(t, narrowReq(home, 90, &fakeClock{now: waitT0}, poll{load: 1}), 90)
	req := o.asking(words)
	req.Narrow = true
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen || res.Gate != GateNarrow {
		t.Fatalf("result = %+v, %v", res, err)
	}
	got, _ := o.request["command"].([]any)
	if len(got) != len(words) || o.request["gate"] != GateNarrow {
		t.Errorf("request = %v", o.request)
	}
	close(o.released)
	if err := <-o.served; err != nil {
		t.Fatal(err)
	}
}

func TestAnAskingWaiterStaysShut(t *testing.T) {
	o := newOutside(t, WaitRequest{}, 90)
	o.refuse = "the request names no gate there is"
	res, err := WaitLoad(o.asking(nil))
	if err == nil || res.Status == WaitOpen || !strings.Contains(err.Error(), o.refuse) {
		t.Errorf("refused: %+v, %v", res, err)
	}
	// Nothing outside answers: the asker gives up after its own timeout.
	o = newOutside(t, WaitRequest{}, 90)
	req := o.asking(nil)
	clock := &fakeClock{now: waitT0}
	req.Now, req.Sleep = clock.Now, clock.Sleep
	res, err = WaitLoad(req)
	if err != nil || res.Status != WaitTimedOut {
		t.Errorf("unanswered: %+v, %v", res, err)
	}
}

// Two askers of two launches are queued. Each outer waiter leaves out its own
// asker alone: the other's counts, whatever its words say, so the two open in
// the order they started.
func TestTwoOuterWaitersKeepTheOrderTheirAskersStarted(t *testing.T) {
	abcd := func(pid, ppid int, age time.Duration) machineload.Proc {
		return machineload.Proc{PID: pid, PPID: ppid, PGID: pid, UID: 501, Age: age, Name: "abcd"}
	}
	sh := func(pid int) machineload.Proc {
		return machineload.Proc{PID: pid, PPID: 1, PGID: pid, UID: 501, Age: time.Hour, Name: "claude"}
	}
	const first, second = 301, 401
	table := []machineload.Proc{sh(300), abcd(first, 300, 2*time.Minute), sh(400), abcd(second, 400, time.Minute)}
	// Each claims, in its words, to be asking on the other's behalf.
	args := map[int][]string{
		first:  {"implement", "load", "--wait", "--gate=of-launch-400", "--", "make", "x"},
		second: {"implement", "load", "--wait", "--gate=of-launch-300", "--", "make", "x"},
	}
	for asker, want := range map[int]string{second: WaitTimedOut, first: WaitOpen} {
		home := t.TempDir()
		req := WaitRequest{Getenv: noEnv, Home: home, Command: true, Self: machineload.Self{PID: asker, UID: 501},
			Now: (&fakeClock{now: waitT0}).Now, Sleep: func(time.Duration) {}, Jitter: func() time.Duration { return 0 },
			Mark: func() (func(), error) { return func() {}, nil },
			Read: func() (machineload.Snapshot, error) { return loadSnapshot(1, table...), nil },
			ReadArgs: func(pids []int) (map[int][]string, error) {
				out := map[int][]string{}
				for _, p := range pids {
					if a, ok := args[p]; ok {
						out[p] = a
					}
				}
				return out, nil
			}}
		res, err := WaitLoad(req)
		if err != nil || res.Status != want {
			t.Errorf("the outer waiter of %d: %q (waited on %q), %v; want %q", asker, res.Status, res.Still, err, want)
		}
	}
}
