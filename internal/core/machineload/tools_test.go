package machineload

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The outputs in testdata are what the tools of macOS 27.2 printed, run by an
// account that is no administrator's, cut to the lines around what is read, with
// what names the machine taken out and the power's times and lifetime counters
// set to one number. llama-metrics.txt is no recording: it
// is written to the format llama-server's source prints at its build b9860.

func recorded(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestTheGraphicsChipIsReadFromItsDriver(t *testing.T) {
	out := recorded(t, "ioreg-accelerator.txt")
	two := append(append([]byte{}, out...), `      "PerformanceStatistics" = {"In use system memory"=1000,"Device Utilization %"=61}`+"\n"...)
	for name, tc := range map[string]struct {
		out    []byte
		metric Metric
		want   float64
	}{
		"use":               {out, GPUUse, 3},
		"memory":            {out, GPUMemory, 20947681280},
		"use of two":        {two, GPUUse, 61},
		"memory of the two": {two, GPUMemory, 20947682280},
	} {
		if got, err := parseAccelerator(tc.out, tc.metric); err != nil || got != tc.want {
			t.Errorf("%s reads as %v (%v), want %v", name, got, err, tc.want)
		}
	}
	for name, bad := range map[string]string{
		"empty":           "",
		"no statistics":   `"CommandSubmissionEnabled" = Yes`,
		"only the driver": `"PerformanceStatistics" = {"In use system memory (driver)"=7,"Renderer Utilization %"=3}`,
		"no number":       `"PerformanceStatistics" = {"In use system memory"=,"Device Utilization %"="3"}`,
		"over a hundred":  `"PerformanceStatistics" = {"Device Utilization %"=300}`,
	} {
		for _, m := range []Metric{GPUUse, GPUMemory} {
			if got, err := parseAccelerator([]byte(bad), m); err == nil {
				t.Errorf("%s: %s reads as %v", name, m, got)
			}
		}
	}
}

// TestThePowerIsReadFromItsTelemetry: the figure carries the time the machine
// measured it, and one too old, at nothing or absent is a reason and no figure.
func TestThePowerIsReadFromItsTelemetry(t *testing.T) {
	out := string(recorded(t, "ioreg-battery.txt"))
	at := time.Unix(1797444235, 0)
	got, err := parsePower([]byte(out), at.Add(50*time.Second))
	if err != nil || got.Amount != 34.418 || !got.Measured.Equal(at) {
		t.Errorf("the power reads as %+v (%v), want 34.418 W measured at %s", got, err, at)
	}
	for name, tc := range map[string]struct {
		out  string
		now  time.Time
		want string
	}{
		"empty":        {"", at, "administrator"},
		"no telemetry": {`"UpdateTime" = 1797444235`, at, "administrator"},
		"no load":      {strings.Replace(out, `"SystemLoad"=34418`, `"SystemLoad"=`, 1), at, "administrator"},
		"at nothing":   {strings.Replace(out, `"SystemLoad"=34418`, `"SystemLoad"=0`, 1), at, "administrator"},
		"no time":      {strings.Replace(out, `"UpdateTime" = 1797444235`, `"UpdateTime" = soon`, 1), at, "when it was measured"},
		"too old":      {out, at.Add(3 * time.Minute), "last measured at 2026-12-16"},
		"yet to come":  {out, at.Add(-3 * time.Minute), "last measured at 2026-12-16"},
	} {
		if got, err := parsePower([]byte(tc.out), tc.now); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s reads as %+v (%v), want a reason saying %q", name, got, err, tc.want)
		}
	}
}

func TestTheFootprintIsThatOfTheProcessesAskedFor(t *testing.T) {
	one, tree := recorded(t, "footprint-one.txt"), recorded(t, "footprint-tree.txt")
	if got, err := parseFootprint(one, []int{4495}); err != nil || got != 20981539192 {
		t.Errorf("one process reads as %v (%v)", got, err)
	}
	if got, err := parseFootprint(tree, []int{27257}); err != nil || got != 43205520 {
		t.Errorf("a process and its child read as %v (%v), want what they take together", got, err)
	}
	unsummed, _, _ := strings.Cut(string(tree), "Summary")
	for name, tc := range map[string]struct {
		out string
		pid int
	}{
		"empty":                {"", 4495},
		"another process":      {string(one), 44},
		"no amount":            {"python3 [4495]: 64-bit    Footprint: much B\n", 4495},
		"nothing":              {"python3 [4495]: 64-bit    Footprint: 0 B\n", 4495},
		"several and no total": {unsummed, 27257},
	} {
		if got, err := parseFootprint([]byte(tc.out), []int{tc.pid}); err == nil {
			t.Errorf("%s reads as %v", name, got)
		}
	}
}

func TestOnlyAListenerThisMachineReachesCounts(t *testing.T) {
	if got := parseListeners(recorded(t, "lsof-listeners.txt")); fmt.Sprint(got) != "[27257 27266]" {
		t.Errorf("the listeners read as %v", got)
	}
	if got := parseListeners([]byte("p12\nf3\nn*:8000\nn[::1]:8000\np13\nf4\nn192.168.1.5:8000\npx\nn*:8000\np14\nf5\n")); fmt.Sprint(got) != "[12]" {
		t.Errorf("the listeners read as %v, want the one on every address", got)
	}
	if got := parseListeners(nil); got != nil {
		t.Errorf("no output reads as %v", got)
	}
}

// exited is a tool's error for a program that ran and failed.
var exited = fmt.Errorf("it failed: %w", &exec.ExitError{})

// TestAServerStartedAgainIsFoundAgain: the memory is that of whatever listens at
// the server's address at each reading, and while nothing does it is missing.
func TestAServerStartedAgainIsFoundAgain(t *testing.T) {
	listens := 0
	run := func(_ context.Context, path string, args ...string) ([]byte, error) {
		switch {
		case path == lsofPath && args[1] != "-iTCP:8123":
			t.Errorf("lsof is asked %v", args)
		case path == lsofPath && listens == 0:
			return nil, exited
		case path == lsofPath:
			return fmt.Appendf(nil, "p%d\nf3\nn127.0.0.1:8123\n", listens), nil
		case path == footprintPath && listens == 666:
			return nil, exited
		case path == footprintPath && args[len(args)-1] == fmt.Sprint(listens):
			return fmt.Appendf(nil, "server [%d]: 64-bit    Footprint: %d B (16384 bytes per page)\n", listens, listens*1000), nil
		}
		return nil, fmt.Errorf("%s %v is not expected", path, args)
	}
	s := Server{URL: "http://127.0.0.1:8123/v1"}
	for _, step := range []struct {
		pid  int
		want float64
		why  string
	}{{11, 11000, ""}, {0, 0, "no model server"}, {22, 22000, ""}, {666, 0, "administrator"}} {
		listens = step.pid
		got, err := listenerMemory(context.Background(), run, s)
		if step.why == "" && (err != nil || got != step.want) || step.why != "" && (err == nil || !strings.Contains(err.Error(), step.why)) {
			t.Errorf("with process %d serving, the memory reads as %v (%v)", step.pid, got, err)
		}
	}
	for name, s := range map[string]Server{"no server": {}, "another machine": {URL: "http://192.0.2.1:8123/v1"}} {
		if got, err := listenerMemory(context.Background(), run, s); err == nil {
			t.Errorf("%s reads as %v", name, got)
		}
	}
	broken := errors.New("lsof could not be run")
	if _, err := listenerMemory(context.Background(), func(context.Context, string, ...string) ([]byte, error) { return nil, broken }, s); !errors.Is(err, broken) {
		t.Errorf("a tool that could not be run reads as %v", err)
	}
}

func TestWhatTheServerHasWrittenIsReadFromItsMetrics(t *testing.T) {
	good := string(recorded(t, "llama-metrics.txt"))
	if got, err := parseWritten(good); err != nil || got != (written{12840, 301.25}) {
		t.Errorf("the counts read as %+v (%v)", got, err)
	}
	for name, bad := range map[string]string{
		"empty": "", "a page": "<html></html>",
		"one count":       "llamacpp:tokens_predicted_total 4\n",
		"no number":       strings.Replace(good, " 12840", " many", 1),
		"less than none":  strings.Replace(good, " 12840", " -1", 1),
		"another's count": strings.ReplaceAll(good, "llamacpp:", "other:"),
	} {
		if got, err := parseWritten(bad); err == nil {
			t.Errorf("%s reads as %+v", name, got)
		}
	}
}

// TestTheSpeedIsWhatWasWrittenSinceTheReadingBefore follows one server, started
// again on the way, through the gauge.
func TestTheSpeedIsWhatWasWrittenSinceTheReadingBefore(t *testing.T) {
	body, status := "", http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" || r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			t.Errorf("the server is asked %s %s with the key %q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		if status == http.StatusFound {
			http.Redirect(w, r, "/elsewhere", status)
			return
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	has := func(tokens int, seconds float64) string {
		return fmt.Sprintf("llamacpp:tokens_predicted_total %d\nllamacpp:tokens_predicted_seconds_total %v\n", tokens, seconds)
	}
	now := Server{URL: strings.Replace(srv.URL, "://", "://name:word@", 1) + "/v1/", Cell: "a"}
	gauge := tokenGauge(func() Server { return now })
	for i, step := range []struct {
		body, cell string
		status     int
		want       float64
		why        string
	}{
		{has(1000, 20), "a", 200, 0, "takes two readings"},
		{has(1500, 30), "a", 200, 50, ""},
		{has(1500, 30), "a", 200, 0, "finished no answer"},
		{"", "a", 404, 0, "--metrics"},
		{has(1800, 40), "a", 200, 30, ""},
		{has(90, 2), "a", 200, 0, "takes two readings"}, // started again
		{has(190, 4), "a", 200, 50, ""},
		{has(290, 6), "b", 200, 0, "takes two readings"}, // another builder's try
		{has(490, 8), "b", 200, 100, ""},
		{has(491, 8.00001), "b", 200, 0, "too little"},
		{"", "b", 401, 0, "only with a key"},
		{"", "b", 302, 0, "HTTP 302"},
		{"<html>", "b", 200, 0, "does not say"},
	} {
		body, now.Cell, status = step.body, step.cell, step.status
		got, err := gauge(context.Background())
		if step.why == "" && (err != nil || got.Amount != step.want) || step.why != "" && (err == nil || !strings.Contains(err.Error(), step.why)) {
			t.Errorf("step %d reads as %v (%v), want %v %q", i, got.Amount, err, step.want, step.why)
		}
	}
	srv.Close()
	if _, err := gauge(context.Background()); err == nil || !strings.Contains(err.Error(), "does not answer") || strings.Contains(err.Error(), "word") {
		t.Errorf("a server that is gone reads as %v", err)
	}
	for _, url := range []string{"", "http://192.0.2.1:8123/v1"} {
		now.URL = url
		if got, err := gauge(context.Background()); err == nil {
			t.Errorf("the server at %q reads as %v", url, got)
		}
	}
}

// TestTheMemoryOfAServerNotUpYetIsTriedOnAbcdsOwnProcess: nothing listening at
// the server's address is no fault and abcd's own process is read in its place;
// a tool that cannot run, or a footprint that fails, is the reason; and where
// something does listen, that is read.
func TestTheMemoryOfAServerNotUpYetIsTriedOnAbcdsOwnProcess(t *testing.T) {
	const own = 4242
	s := Server{URL: "http://127.0.0.1:8123/v1"}
	listening, footprintFails := 0, false
	var footprints []string
	run := func(_ context.Context, path string, args ...string) ([]byte, error) {
		switch {
		case path == lsofPath && args[1] != "-iTCP:8123":
			t.Errorf("lsof is asked %v", args)
		case path == lsofPath && listening == 0:
			return nil, exited
		case path == lsofPath:
			return fmt.Appendf(nil, "p%d\nf3\nn*:8123\n", listening), nil
		case path == footprintPath && footprintFails:
			return nil, exited
		case path == footprintPath:
			pid := args[len(args)-1]
			footprints = append(footprints, pid)
			return fmt.Appendf(nil, "x [%s]: 64-bit    Footprint: 1000 B (16384 bytes per page)\n", pid), nil
		}
		return nil, fmt.Errorf("%s %v is not expected", path, args)
	}
	if err := memoryBeforeUp(context.Background(), run, s, own); err != nil || fmt.Sprint(footprints) != "[4242]" {
		t.Errorf("with nothing listening: %v, read %v; want offered, on abcd's own process", err, footprints)
	}
	listening, footprints = 77, nil
	if err := memoryBeforeUp(context.Background(), run, s, own); err != nil || fmt.Sprint(footprints) != "[77]" {
		t.Errorf("with a process listening: %v, read %v; want its memory read", err, footprints)
	}
	listening, footprintFails = 0, true
	if err := memoryBeforeUp(context.Background(), run, s, own); err == nil || !strings.Contains(err.Error(), "administrator") {
		t.Errorf("with footprint failing: %v; want its reason", err)
	}
	broken := errors.New("lsof could not be run")
	if err := memoryBeforeUp(context.Background(), func(context.Context, string, ...string) ([]byte, error) { return nil, broken }, s, own); !errors.Is(err, broken) {
		t.Errorf("a tool that could not be run reads as %v", err)
	}
	for name, bad := range map[string]Server{"no server": {}, "another machine": {URL: "http://192.0.2.1:8123/v1"}} {
		if err := memoryBeforeUp(context.Background(), run, bad, own); err == nil {
			t.Errorf("%s is offered", name)
		}
	}
}
