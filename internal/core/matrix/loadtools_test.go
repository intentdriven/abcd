//go:build unix

package matrix

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// The system's own tools a run's recorder reads the machine with
// (spc-2612160118357936 step 17).

// leavesAChild is a tool that prints the id of a child it leaves running.
var leavesAChild = []string{"-c", "/bin/sleep 300 >/dev/null 2>&1 & echo $!"}

// TestWhatAToolStartedEndsWithTheRun: every tool of a run's readings is in one
// group, on the run's records, and what one of them left running is gone once the
// launch has ended.
func TestWhatAToolStartedEndsWithTheRun(t *testing.T) {
	r, home, m, rec := laneLab(t, 2, 1, withMetrics(`"gpu_use", "gpu_memory"`))
	var mu sync.Mutex
	var children, groups []int
	l := testLauncher(r, home, m, held(150*time.Millisecond))
	l.loadEvery = 20 * time.Millisecond
	l.gauges = func(run machineload.Tool, _ func() machineload.Server) map[Metric]machineload.Gauge {
		read := func(ctx context.Context) (machineload.Value, error) {
			out, err := run(ctx, "/bin/sh", leavesAChild...)
			if err != nil {
				return machineload.Value{}, err
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
			if err != nil {
				return machineload.Value{}, err
			}
			mu.Lock()
			defer mu.Unlock()
			if g, err := syscall.Getpgid(pid); err == nil {
				children, groups = append(children, pid), append(groups, g)
			}
			return machineload.Value{Amount: 1}, nil
		}
		return map[Metric]machineload.Gauge{MetricGPUUse: read, MetricGPUMemory: read}
	}
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	all, open := runGroups(t, r, m, rec.RunID)
	if len(all["load"]) != 1 || len(open) != 0 {
		t.Fatalf("the run records the groups %+v for its readings, with no end %+v", all["load"], open)
	}
	if len(children) < 2 || slices.ContainsFunc(groups, func(g int) bool { return g != all["load"][0].Leader }) {
		t.Errorf("%d tools ran in the groups %v, want all in the one on record, led by %d", len(children), groups, all["load"][0].Leader)
	}
	for _, pid := range children {
		if !pidGone(pid) {
			t.Fatalf("process %d, which a tool left, outlives the launch", pid)
		}
	}
}

// TestAToolIsBoundedAndSaysHowItFailed: one past its reading's time is ended
// alone, one that fails keeps its words and what it wrote, one that writes without
// end is refused, none is handed this process's environment, and a closed box
// runs none.
func TestAToolIsBoundedAndSaysHowItFailed(t *testing.T) {
	t.Setenv("ABCD_TEST_WORD", "kept")
	box := &toolbox{ctx: t.Context(), backstop: time.Minute}
	t.Cleanup(box.close)
	sh := func(ctx context.Context, script string) (string, error) {
		out, err := box.run(ctx, "/bin/sh", "-c", script)
		return string(out), err
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	pid := filepath.Join(t.TempDir(), "pid")
	if out, err := sh(ctx, "echo $$ > '"+pid+"'; exec /bin/sleep 300"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a tool past its time answers %q (%v)", out, err)
	}
	if n := readPid(t, pid); !pidGone(n) {
		t.Errorf("a tool past its time, process %d, lives on", n)
	}
	var exit *exec.ExitError
	if out, err := sh(t.Context(), "echo part; echo refused >&2; exit 66"); out != "part\n" || !errors.As(err, &exit) || !strings.Contains(err.Error(), "refused") {
		t.Errorf("a tool that fails answers %q (%v)", out, err)
	}
	if out, err := sh(t.Context(), `echo "[$ABCD_TEST_WORD$HOME]$LC_ALL"`); err != nil || out != "[]C\n" {
		t.Errorf("a tool sees %q (%v) of the environment", out, err)
	}
	if out, err := sh(t.Context(), "exec /usr/bin/head -c 5000000 /dev/zero"); err == nil || out != "" || !strings.Contains(err.Error(), "more than") {
		t.Errorf("a tool that writes five megabytes answers %d bytes (%v)", len(out), err)
	}
	if _, err := box.run(t.Context(), "/nonexistent/tool"); err == nil || errors.As(err, &exit) {
		t.Errorf("a tool that is not there answers %v", err)
	}
	box.close()
	if out, err := sh(t.Context(), "echo late"); err == nil {
		t.Errorf("a closed box still runs a tool: %q", out)
	}
}

// localConfig serves the models qwen and devstral of the provider local at base,
// abcd starting a server for those named in started.
func localConfig(t *testing.T, home, base string, started ...string) {
	t.Helper()
	p := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	servers := make([]string, len(started))
	for i, m := range started {
		servers[i] = `"local/` + m + `": {"command": ["/bin/false"]}`
	}
	if err := os.WriteFile(p, []byte(`{"oracle": {"api": {
  "local": {"base_url": "`+base+`", "models": ["qwen", "devstral"]},
  "openrouter": {"base_url": "https://openrouter.ai/api/v1", "key": "openrouter", "models": ["vendor/model"]}}},
"runner": {"local_servers": {`+strings.Join(servers, ", ")+`}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTheServerReadIsTheRunningLocalTrys: the gauges are told the address of the
// model server of the local try that runs, and of none while only a remote one
// does.
func TestTheServerReadIsTheRunningLocalTrys(t *testing.T) {
	r, home, m, rec := laneLab(t, 2, 1, withMetrics(`"server_memory"`))
	localConfig(t, home, "http://127.0.0.1:8123/v1")
	var mu sync.Mutex
	type cellURL struct{ url, cell string }
	seen := map[cellURL]bool{}
	l := testLauncher(r, home, m, held(100*time.Millisecond))
	l.loadEvery = 10 * time.Millisecond
	l.gauges = func(_ machineload.Tool, server func() machineload.Server) map[Metric]machineload.Gauge {
		return map[Metric]machineload.Gauge{MetricServerMemory: func(context.Context) (machineload.Value, error) {
			mu.Lock()
			defer mu.Unlock()
			srv := server()
			seen[cellURL{srv.URL, srv.Cell}] = true
			return machineload.Value{}, nil
		}}
	}
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	delete(seen, cellURL{})
	if len(seen) != 2 || !seen[cellURL{"http://127.0.0.1:8123/v1", "local-a"}] || !seen[cellURL{"http://127.0.0.1:8123/v1", "local-b"}] {
		t.Errorf("the gauges are told of the servers %v", seen)
	}
}

// TestEachMetricIsTriedOnceBeforeItIsOffered over fake gauges: one that does not
// read is kept with its reason, a speed that wants a second reading is offered,
// and the metrics of the server are asked of the next one where one does not give
// them.
func TestEachMetricIsTriedOnceBeforeItIsOffered(t *testing.T) {
	tried := map[Metric][]string{}
	var beforeUpAsked []string
	var beforeUpWhy error
	beforeUp := func(_ context.Context, _ machineload.Tool, s machineload.Server) error {
		beforeUpAsked = append(beforeUpAsked, s.URL)
		return beforeUpWhy
	}
	gauges := func(_ machineload.Tool, server func() machineload.Server) map[Metric]machineload.Gauge {
		out := map[Metric]machineload.Gauge{}
		for _, m := range metrics[1:] {
			out[m] = func(ctx context.Context) (machineload.Value, error) {
				if _, bounded := ctx.Deadline(); !bounded {
					t.Errorf("the try of %s has no deadline", m)
				}
				tried[m] = append(tried[m], server().URL)
				switch {
				case m == MetricPowerDraw:
					return machineload.Value{}, errors.New("only an \x1b[31madministrator")
				case m == MetricTokensPerSecond && server().URL == "http://two":
					return machineload.Value{}, machineload.ErrFirstReading
				case m == MetricTokensPerSecond:
					return machineload.Value{}, errors.New("no counts")
				}
				return machineload.Value{}, nil
			}
		}
		return out
	}
	offers := func(servers ...modelServer) map[Metric]string {
		t.Helper()
		clear(tried)
		got, err := offersOf(t.Context(), servers, nil, gauges, beforeUp)
		if err != nil {
			t.Fatal(err)
		}
		out := map[Metric]string{}
		for i, o := range got {
			if o.Metric != metrics[i] {
				t.Errorf("offer %d is of %s, want the order a person is shown", i, o.Metric)
			}
			if o.Reason != "" {
				out[o.Metric] = o.Reason
			}
		}
		return out
	}
	refused := offers(modelServer{url: "http://one"}, modelServer{url: "http://two"})
	if len(refused) != 2 || refused[MetricGPUUse] != errNoGauge.Error() || !strings.Contains(refused[MetricPowerDraw], "administrator") || strings.Contains(refused[MetricPowerDraw], "\x1b") {
		t.Errorf("not offered: %q", refused)
	}
	if got := tried[MetricTokensPerSecond]; !slices.Equal(got, []string{"http://one", "http://two"}) {
		t.Errorf("the speed is asked of %v", got)
	}
	for _, m := range []Metric{MetricSwap, MetricPowerDraw, MetricServerMemory} {
		if len(tried[m]) != 1 {
			t.Errorf("%s is tried %d times", m, len(tried[m]))
		}
	}
	// A server abcd starts is not up before the run.
	refused = offers(modelServer{url: "http://two", started: true})
	if !strings.Contains(refused[MetricTokensPerSecond], "abcd starts") || len(tried[MetricTokensPerSecond]) != 0 {
		t.Errorf("the speed of a server abcd starts: %q, asked of %v", refused[MetricTokensPerSecond], tried[MetricTokensPerSecond])
	}
	if len(tried[MetricServerMemory]) != 0 || !slices.Equal(beforeUpAsked, []string{"http://two"}) || refused[MetricServerMemory] != "" {
		t.Errorf("the memory of a server abcd starts is asked of its gauge %v and of the before-up try at %v: %q", tried[MetricServerMemory], beforeUpAsked, refused[MetricServerMemory])
	}
	// Where it cannot be read before the server is up, the reason is the offer's.
	beforeUpWhy = errors.New("no \x1b[31mfootprint")
	if refused = offers(modelServer{url: "http://two", started: true}); !strings.Contains(refused[MetricServerMemory], "no ") || strings.Contains(refused[MetricServerMemory], "\x1b") {
		t.Errorf("the memory that cannot be tried before the server is up is offered: %q", refused[MetricServerMemory])
	}
	// A server that is up is read by its own gauge, the before-up try not asked.
	beforeUpAsked, beforeUpWhy = nil, nil
	if offers(modelServer{url: "http://two"}); len(beforeUpAsked) != 0 || len(tried[MetricServerMemory]) != 1 {
		t.Errorf("a server that is up is tried at %v, before-up at %v", tried[MetricServerMemory], beforeUpAsked)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := offersOf(ctx, []modelServer{{url: "http://one"}}, nil, gauges, beforeUp); err == nil {
		t.Errorf("a try that was stopped offers %v", got)
	}
}

// TestThisMachinesOffers reads the machine the test runs on, through its own
// tools, with no model server up: what it does not give carries a reason.
func TestThisMachinesOffers(t *testing.T) {
	r, home, _, _ := laneLab(t, 1, 1)
	localConfig(t, home, "http://127.0.0.1:1/v1", "qwen")
	got, err := MetricOffers(t.Context(), r.Root(), []string{"local/qwen", "openrouter/vendor/model"})
	if err != nil || len(got) != len(metrics) {
		t.Fatalf("the offers are %+v (%v)", got, err)
	}
	for _, o := range got {
		t.Logf("%s: %q", o.Metric, o.Reason)
		macOnly := slices.Contains([]Metric{MetricGPUUse, MetricGPUMemory, MetricServerMemory, MetricPowerDraw}, o.Metric)
		switch {
		case o.Metric == MetricCPULoad || o.Metric == MetricFreeMemory || o.Metric == MetricSwap || o.Metric == MetricServerMemory && runtime.GOOS == "darwin":
			if o.Reason != "" {
				t.Errorf("%s is not offered: %s", o.Metric, o.Reason)
			}
		case o.Metric == MetricTokensPerSecond && o.Reason == "", macOnly && runtime.GOOS != "darwin" && !strings.Contains(o.Reason, "macOS"):
			t.Errorf("%s is offered, or not, for the reason %q", o.Metric, o.Reason)
		}
	}
	if got, err := MetricOffers(t.Context(), r.Root(), []string{"openrouter/vendor/model"}); err != nil || got != nil {
		t.Errorf("with no local model the offers are %+v (%v)", got, err)
	}
}

type holdsModelServer struct{ s modelServer }

func TestAModelServersKeyCannotBePrinted(t *testing.T) {
	const key = "made-up-secret-key"
	s := modelServer{url: "http://127.0.0.1:1/v1", key: machineload.NewSecret(key)}
	for _, f := range []string{"%v", "%+v", "%#v", "%s", "%q", "%p", "%d", "%x"} {
		for name, v := range map[string]any{
			"server": s, "server pointer": &s, "unexported field": holdsModelServer{s}, "slice": []modelServer{s},
		} {
			if out := fmt.Sprintf(f, v); strings.Contains(out, key) {
				t.Errorf("%s of %s prints the key: %s", f, name, out)
			}
		}
	}
}
