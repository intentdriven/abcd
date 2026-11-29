package matrix

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// Local cells are served by one inference server at a time (decision 12,
// spc-2610161949559050 steps 3 and 12), started as one owned process group
// and stopped as one when its cells end, its command named by the person's
// machine layer alone.

// serverArgv is a stand-in inference server that starts a child of its own
// and writes the child's pid, so the test can see the whole group go.
func serverArgv(t *testing.T) ([]string, string) {
	t.Helper()
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	return []string{"/bin/sh", "-c", `sleep 300 & echo $! > "$1"; wait`, "server", pidFile}, pidFile
}

func serverPid(t *testing.T, pidFile string) int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 0 {
				return pid
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the stand-in server never wrote its pid")
	return 0
}

func gone(pid int) bool {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// pidIn is the pid a stand-in server wrote at path, 0 before it has.
func pidIn(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	return pid
}

// awaitPidIn is the pid a stand-in server wrote at path, waiting a bounded
// while for it to write one, and 0 if it never does. Unlike serverPid it does
// not end the test, so a copy's own goroutine may call it.
func awaitPidIn(path string) int {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if pid := pidIn(path); pid > 0 {
			return pid
		}
		time.Sleep(20 * time.Millisecond)
	}
	return 0
}

// TestOneLocalServerAtATimeAsAnOwnedProcessGroup: a second cell's server is
// refused while the first's runs; the first is its own process group, and
// stopping it stops the group, the child it started included; the next cell's
// server then starts.
func TestOneLocalServerAtATimeAsAnOwnedProcessGroup(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	ctx := context.Background()
	argv, pidFile := serverArgv(t)
	if err := s.start(ctx, "local-a", serverSpec{argv: argv}); err != nil {
		t.Fatal(err)
	}
	child := serverPid(t, pidFile)
	lead := s.cmd.Process.Pid
	if pgid, err := syscall.Getpgid(lead); err != nil || pgid != lead {
		t.Fatalf("the server leads its own process group: pgid %d, pid %d, %v", pgid, lead, err)
	}
	if pgid, err := syscall.Getpgid(child); err != nil || pgid != lead {
		t.Fatalf("the server's child is in its group: pgid %d, %v", pgid, err)
	}
	if s.serving() != "local-a" {
		t.Fatalf("the server names the cell it serves: %q", s.serving())
	}

	other, _ := serverArgv(t)
	if err := s.start(ctx, "local-b", serverSpec{argv: other}); err == nil || !strings.Contains(err.Error(), "local-a") {
		t.Fatalf("a second cell's server is refused, naming the one running: %v", err)
	}
	if err := s.start(ctx, "local-a", serverSpec{argv: argv}); err != nil {
		t.Fatalf("the running cell's server is the one it already has: %v", err)
	}

	if err := s.stop(); err != nil {
		t.Fatal(err)
	}
	if !gone(lead) || !gone(child) {
		t.Fatal("stopping the server stops its whole group")
	}
	if s.serving() != "" {
		t.Fatalf("a stopped server serves nothing: %q", s.serving())
	}
	next, nextPid := serverArgv(t)
	if err := s.start(ctx, "local-b", serverSpec{argv: next}); err != nil {
		t.Fatalf("the next cell's server starts once the first is stopped: %v", err)
	}
	serverPid(t, nextPid)
}

// TestAServerThatEndsByItselfLeavesNothing: a server that exits on its own is
// noticed, what it left of its group is stopped, and the slot is free.
func TestAServerThatEndsByItselfLeavesNothing(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	if err := s.start(context.Background(), "local-a", serverSpec{argv: []string{"/bin/sh", "-c", `sleep 300 & echo $! > "$1"; exit 0`, "server", pidFile}}); err != nil {
		t.Fatal(err)
	}
	child := serverPid(t, pidFile)
	deadline := time.Now().Add(5 * time.Second)
	for s.serving() != "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if s.serving() != "" {
		t.Fatal("a server that ended is not noticed")
	}
	if !gone(child) {
		t.Fatal("what an ended server left of its group is stopped")
	}
}

// TestALocalServerNeedsACommand: an empty command starts nothing.
func TestALocalServerNeedsACommand(t *testing.T) {
	var s localServer
	if err := s.start(context.Background(), "local-a", serverSpec{}); err == nil {
		t.Fatal("an empty command started a server")
	}
}

// TestALocalServersGroupEndsItselfOnceAbcdsPipeCloses: the group's watcher
// ends the whole group once abcd's end of its pipe closes, as it does when
// abcd is gone however it ended, with no signal from abcd.
func TestALocalServersGroupEndsItselfOnceAbcdsPipeCloses(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	argv, pidFile := serverArgv(t)
	if err := s.start(context.Background(), "local-a", serverSpec{argv: argv}); err != nil {
		t.Fatal(err)
	}
	child := serverPid(t, pidFile)
	lead := s.cmd.Process.Pid
	s.mu.Lock()
	_ = s.alive.Close()
	done := s.done
	s.mu.Unlock()
	if !ended(done, 5*time.Second) || !gone(child) {
		t.Fatalf("the group outlived abcd's pipe: leader %d, child %d", lead, child)
	}
}

// TestLocalServerHelperProcess is the fake inference server the readiness
// tests start: not a test of its own. It waits a moment, as a runtime
// loading its model does, then answers its model listing at the address it
// is given, or ends at once when told to.
func TestLocalServerHelperProcess(t *testing.T) {
	addr := os.Getenv("ABCD_TEST_FAKE_SERVER_ADDR")
	if addr == "" {
		return
	}
	// The server is killed, so its TestMain never removes the home it made.
	if h := os.Getenv("HOME"); strings.HasPrefix(filepath.Base(h), "abcd-matrix-home-") {
		_ = os.RemoveAll(h)
	}
	if pf := os.Getenv("ABCD_TEST_FAKE_SERVER_PID"); pf != "" {
		_ = os.WriteFile(pf, []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	if os.Getenv("ABCD_TEST_FAKE_SERVER_EXIT") != "" {
		os.Exit(3)
	}
	if lc := os.Getenv(LoadCapEnv); lc != "" {
		_ = os.WriteFile(os.Getenv("ABCD_TEST_FAKE_SERVER_PID")+".cap", []byte(lc), 0o600)
	}
	time.Sleep(300 * time.Millisecond)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"data":[]}`)) })
	_ = http.ListenAndServe(addr, mux)
	os.Exit(4)
}

// freeAddr is a loopback address nothing answers at.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

// fakeServer is a server spec that starts the test binary as the fake
// inference server at addr, writing its pid to pidFile.
func fakeServer(t *testing.T, addr, pidFile string, exit bool) serverSpec {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := []string{"ABCD_TEST_FAKE_SERVER_ADDR=" + addr, "ABCD_TEST_FAKE_SERVER_PID=" + pidFile}
	if exit {
		env = append(env, "ABCD_TEST_FAKE_SERVER_EXIT=1")
	}
	return serverSpec{argv: []string{self, "-test.run=^TestLocalServerHelperProcess$"}, base: "http://" + addr + "/v1", env: env, dir: t.TempDir()}
}

// TestALocalServerAnswersBeforeItsCellsCopiesStart: start returns once the
// server answers at its address, and stopping it frees the address.
func TestALocalServerAnswersBeforeItsCellsCopiesStart(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	addr := freeAddr(t)
	pidFile := filepath.Join(t.TempDir(), "server.pid")
	if err := s.start(context.Background(), "local-a", fakeServer(t, addr, pidFile, false)); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://" + addr + "/v1/models")
	if err != nil {
		t.Fatalf("the server does not answer once start returns: %v", err)
	}
	resp.Body.Close()
	pid := serverPid(t, pidFile)
	if err := s.stop(); err != nil {
		t.Fatal(err)
	}
	if !gone(pid) || answers(addr) {
		t.Fatal("a stopped server's process and address are gone")
	}
}

// TestALocalServerThatEndsBeforeItAnswersIsTheRunsError: a server that ends
// before it answers is refused, naming its cell, and leaves nothing running.
func TestALocalServerThatEndsBeforeItAnswersIsTheRunsError(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	addr := freeAddr(t)
	pidFile := filepath.Join(t.TempDir(), "server.pid")
	err := s.start(context.Background(), "local-a", fakeServer(t, addr, pidFile, true))
	if err == nil || !strings.Contains(err.Error(), "local-a") || !strings.Contains(err.Error(), "ended before it answered") {
		t.Fatalf("a server that ends first is refused: %v", err)
	}
	if s.serving() != "" {
		t.Fatal("a server that never answered holds the slot")
	}
}

// TestALocalServerIsNotStartedWhereSomethingAlreadyAnswers: a server whose
// address another process already answers at is never started.
func TestALocalServerIsNotStartedWhereSomethingAlreadyAnswers(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	pidFile := filepath.Join(t.TempDir(), "server.pid")
	err = s.start(context.Background(), "local-a", fakeServer(t, l.Addr().String(), pidFile, false))
	if err == nil || !strings.Contains(err.Error(), "already answers") {
		t.Fatalf("a server where another answers is refused: %v", err)
	}
	if _, err := os.Stat(pidFile); err == nil || s.serving() != "" {
		t.Fatal("the refused server was started")
	}
	if err := (&localServer{}).start(context.Background(), "local-a", serverSpec{argv: []string{"/bin/true"}, base: "https://example.com/v1"}); err == nil {
		t.Fatal("a server asked for off this machine is started")
	}
}

// TestNoLocalServerStartsWithoutTheConsentedLoadCap: a local cell's slot is
// refused, its server's command never read, for a run that recorded no load
// cap, or one not below this machine's cores; with the cap, the server is
// started with the cap in its environment.
func TestNoLocalServerStartsWithoutTheConsentedLoadCap(t *testing.T) {
	pin := CellPin{Cell: "local-a", Role: RoleBuilder, Source: SourceLocal, Model: "local/qwen"}
	asked := 0
	addr := freeAddr(t)
	pidFile := filepath.Join(t.TempDir(), "server.pid")
	spec := func(CellPin) (*serverSpec, error) {
		asked++
		s := fakeServer(t, addr, pidFile, false)
		return &s, nil
	}
	for name, cap := range map[string]*int{"no cap": nil, "a cap at the cores": ptr(8)} {
		slot := newLocalSlot(cap, 8, []CellPin{pin}, spec)
		if _, err := slot.acquire(context.Background(), pin, nil); err == nil || !strings.Contains(err.Error(), "load cap") {
			t.Errorf("%s: the slot is refused naming the load cap: %v", name, err)
		}
		if asked != 0 || slot.server.serving() != "" {
			t.Fatalf("%s: a server was asked for or started", name)
		}
	}
	slot := newLocalSlot(ptr(3), 8, []CellPin{pin}, spec)
	t.Cleanup(func() { _ = slot.close() })
	release, err := slot.acquire(context.Background(), pin, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(pidFile + ".cap"); err != nil || string(got) != "3" {
		t.Fatalf("the server is started with the consented cap in %s: %q %v", LoadCapEnv, got, err)
	}
	pid := serverPid(t, pidFile)
	if err := release(); err != nil {
		t.Fatal(err)
	}
	if !gone(pid) {
		t.Fatal("the server is stopped once its cell's last copy ends")
	}
}

func ptr(n int) *int { return &n }

// localLab is a lab whose run declares two local builder cells of one code
// task, making as many copies at once as concurrency.
func localLab(t *testing.T, concurrency int) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(fmt.Sprintf(`{
  "schema_version": 1,
  "name": "local models",
  "tasks": [{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}],
  "builders": [
    {"id": "local-a", "route": "builder=runner:opencode@local/qwen"},
    {"id": "local-b", "route": "builder=runner:opencode@local/devstral"}
  ],
  "repeats": {"pilot": 3, "max": 20},
  "load_cap": 1,
  "concurrency": %d
}`, concurrency))
		pin := func(cell, model string) CellPin {
			return CellPin{Cell: cell, Role: RoleBuilder, Source: SourceLocal, Runner: "opencode", Model: model, HarnessVersion: "1.2.3",
				LocalPin: &LocalPin{Runtime: "llama.cpp", RuntimeVersion: "b6000", WeightsSHA256: hex64("7"), Quantisation: "Q4_K_M"}}
		}
		in.Cells = []CellPin{pin("local-a", "local/qwen"), pin("local-b", "local/devstral")}
	})
	return r, home, m, rec
}

// TestLocalCellsAreServedByOneServerAtATime: a launch serves each local cell's
// copies from that cell's server alone, the copies of a cell together; a
// second cell's server starts only once the first's has stopped; and no
// server outlives the launch.
func TestLocalCellsAreServedByOneServerAtATime(t *testing.T) {
	r, home, m, rec := localLab(t, 4)
	for _, cell := range []string{"local-a", "local-b"} {
		for rep := 1; rep <= 2; rep++ {
			awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: cell, Repeat: rep}, KindCode)
		}
	}
	pids := t.TempDir()
	servers := map[string]int{}
	l := testLauncher(r, home, m, nil)
	l.server = func(pin CellPin) (*serverSpec, error) {
		servers[pin.Cell]++
		// The stand-in writes its pid a moment after its process starts, as a
		// real server is not ready the instant it starts; a spec naming no
		// address is not waited for, so a copy may start in that moment.
		return &serverSpec{argv: []string{"/bin/sh", "-c", `sleep 0.3; echo $$ > "$1"; exec sleep 300`, "server", filepath.Join(pids, pin.Cell)}}, nil
	}
	var mu sync.Mutex
	var order []string
	f := &fakeCell{answer: madeReceipt, meet: 2, transcript: func(req runner.Request) string { return "read " + req.Brief + "\n" }}
	l.configure = func(pin CellPin) (cellDispatch, error) {
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			// The copy's own server serves it, and no other cell's runs.
			if own := awaitPidIn(filepath.Join(pids, pin.Cell)); own == 0 || !alive(own) {
				t.Errorf("a copy of %s ran with its server down", pin.Cell)
			}
			for _, cell := range []string{"local-a", "local-b"} {
				if other := pidIn(filepath.Join(pids, cell)); cell != pin.Cell && other != 0 && !gone(other) {
					t.Errorf("a copy of %s ran while %s's server served", pin.Cell, cell)
				}
			}
			mu.Lock()
			order = append(order, pin.Cell)
			mu.Unlock()
			return f.dispatch(ctx, req, check)
		}, nil
	}
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Copies) != 4 {
		t.Fatalf("every copy is launched: %+v", res.Copies)
	}
	if strings.Join(order, " ") != "local-a local-a local-b local-b" {
		t.Errorf("each cell's copies are made together: %v", order)
	}
	if f.peak != 2 {
		t.Errorf("a cell's two copies run together beside its one server: peak %d", f.peak)
	}
	if servers["local-a"] != 1 || servers["local-b"] != 1 {
		// Each cell's server is read once, before any copy runs.
		t.Errorf("each cell's server is read once: %v", servers)
	}
	for _, cell := range []string{"local-a", "local-b"} {
		if !gone(serverPid(t, filepath.Join(pids, cell))) {
			t.Errorf("cell %s's server outlived the launch", cell)
		}
	}
}

// TestASecondCellsServerWaitsForTheFirstsToStop: while a cell's copy runs,
// another local cell's copy waits, its server not started, and starts once
// the first's copy has ended and its server stopped.
func TestASecondCellsServerWaitsForTheFirstsToStop(t *testing.T) {
	r, home, m, rec := localLab(t, 2)
	for _, cell := range []string{"local-a", "local-b"} {
		awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: cell, Repeat: 1}, KindCode)
	}
	pids := t.TempDir()
	l := testLauncher(r, home, m, nil)
	l.server = func(pin CellPin) (*serverSpec, error) {
		return &serverSpec{argv: []string{"/bin/sh", "-c", `echo $$ > "$1"; exec sleep 300`, "server", filepath.Join(pids, pin.Cell)}}, nil
	}
	f := &fakeCell{answer: madeReceipt, entered: make(chan struct{}), release: make(chan struct{}),
		transcript: func(req runner.Request) string { return "read " + req.Brief + "\n" }}
	l.configure = func(CellPin) (cellDispatch, error) { return f.dispatch, nil }
	done := make(chan error, 1)
	go func() {
		_, err := l.launch(context.Background(), rec.RunID, nil, nil)
		done <- err
	}()
	<-f.entered
	first := serverPid(t, filepath.Join(pids, "local-a"))
	time.Sleep(300 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(pids, "local-b")); err == nil {
		t.Fatal("the second cell's server started while the first's copy ran")
	}
	f.release <- struct{}{}
	<-f.entered
	if !gone(first) {
		t.Fatal("the second cell's copy started while the first's server ran")
	}
	second := serverPid(t, filepath.Join(pids, "local-b"))
	f.release <- struct{}{}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !gone(second) {
		t.Fatal("the second cell's server outlived the launch")
	}
}

// TestTheLocalServerCommandComesOnlyFromThePersonsMachineLayer: the person's
// machine layer names a local model's server, which a launch reads; the same
// key in the repository's file, or in a run's declaration, is refused; and a
// command is held to an absolute program, a model on a block on this machine
// that lists it.
func TestTheLocalServerCommandComesOnlyFromThePersonsMachineLayer(t *testing.T) {
	const provider = `"oracle":{"api":{"local":{"base_url":"http://127.0.0.1:8080/v1","models":["qwen"]},` +
		`"remote":{"base_url":"https://api.example.com/v1","key":"example","models":["qwen"]}}}`
	const servers = `"runner":{"local_servers":{"local/qwen":{"command":["/opt/llama/llama-server","-m","/models/qwen.gguf","--port","8080"]}}}`
	write := func(t *testing.T, path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	roots := func(t *testing.T, machine, repo string) layered.Roots {
		r := layered.Roots{Repo: t.TempDir(), Home: t.TempDir()}
		if machine != "" {
			write(t, abcdhome.Path(r.Home, "config.json"), machine)
		}
		if repo != "" {
			write(t, filepath.Join(r.Repo, ".abcd", "config.json"), repo)
		}
		return r
	}

	c, err := runner.Load(roots(t, "{"+provider+","+servers+"}", ""))
	if err != nil {
		t.Fatal(err)
	}
	ls, ok := c.LocalServer("local/qwen")
	if !ok || len(ls.Command) != 5 || ls.Command[0] != "/opt/llama/llama-server" || ls.BaseURL != "http://127.0.0.1:8080/v1" {
		t.Fatalf("the machine's server is read: %+v %v", ls, ok)
	}
	if _, ok := c.LocalServer("local/other"); ok {
		t.Fatal("a model the machine names no server for has one")
	}

	if _, err := runner.Load(roots(t, "{"+provider+"}", "{"+servers+"}")); err == nil ||
		!strings.Contains(err.Error(), abcdhome.Display("config.json")) || !strings.Contains(err.Error(), ".abcd/config.json") {
		t.Fatalf("a repository's local server is refused, naming the machine's file: %v", err)
	}

	for _, key := range []string{`"local_servers"`, `"local_server"`, `"server"`} {
		decl := strings.Replace(goodDeclaration, `"concurrency": 2,`, `"concurrency": 2, `+key+`: {"local/qwen": {"command": ["/bin/sh"]}},`, 1)
		if _, err := parseDeclaration([]byte(decl)); err == nil {
			t.Errorf("a declaration naming %s is read", key)
		}
	}

	for name, body := range map[string]string{
		"a program off a path":   `"runner":{"local_servers":{"local/qwen":{"command":["llama-server","--port","8080"]}}}`,
		"an unclean path":        `"runner":{"local_servers":{"local/qwen":{"command":["/opt/../bin/sh"]}}}`,
		"no program":             `"runner":{"local_servers":{"local/qwen":{"command":[]}}}`,
		"a control character":    `"runner":{"local_servers":{"local/qwen":{"command":["/opt/llama/llama-server","a\u001bb"]}}}`,
		"a remote provider":      `"runner":{"local_servers":{"remote/qwen":{"command":["/opt/llama/llama-server"]}}}`,
		"an unlisted model":      `"runner":{"local_servers":{"local/devstral":{"command":["/opt/llama/llama-server"]}}}`,
		"an unknown key":         `"runner":{"local_servers":{"local/qwen":{"command":["/opt/llama/llama-server"],"shell":true}}}`,
		"a route with no model":  `"runner":{"local_servers":{"local":{"command":["/opt/llama/llama-server"]}}}`,
		"a misspelt local_serve": `"runner":{"local_server":{"local/qwen":{"command":["/opt/llama/llama-server"]}}}`,
	} {
		if _, err := runner.Load(roots(t, "{"+provider+","+body+"}", "")); err == nil {
			t.Errorf("%s is read", name)
		}
	}

	// A launch reads the cell's server from the person's machine layer.
	repo := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	write(t, abcdhome.Path(home, "config.json"), "{"+provider+","+servers+"}")
	spec, err := personsServer(repo, home)(CellPin{Cell: "local-a", Source: SourceLocal, Model: "local/qwen"})
	if err != nil || spec == nil || spec.argv[0] != "/opt/llama/llama-server" || spec.base != "http://127.0.0.1:8080/v1" || spec.dir != home {
		t.Fatalf("the launch's server is the machine's: %+v %v", spec, err)
	}
	if spec, err := personsServer(repo, home)(CellPin{Cell: "local-b", Source: SourceLocal, Model: "local/devstral"}); err != nil || spec != nil {
		t.Fatalf("a model with no server names none: %+v %v", spec, err)
	}
}

// TestALocalServerStartReportsItsOwnOutcome: start's answer is the started
// command's own.
func TestALocalServerStartReportsItsOwnOutcome(t *testing.T) {
	addr := freeAddr(t)
	go func() {
		time.Sleep(200 * time.Millisecond)
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"data":[]}`)) })
		srv := &http.Server{Addr: addr, Handler: mux}
		t.Cleanup(func() { _ = srv.Close() })
		_ = srv.ListenAndServe()
	}()
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	err := s.start(context.Background(), "local-a", serverSpec{argv: []string{"/bin/sh", "-c", "sleep 1; exit 1"}, base: "http://" + addr + "/v1"})
	if err == nil || !strings.Contains(err.Error(), "ended before it answered") {
		t.Fatalf("start = %v", err)
	}
}

// TestARunErrorInOneLocalCellStartsNothingForTheNext: a copy of one local
// cell that ends the launch with the run's error leaves the next local cell's
// copy unlaunched and its server unstarted.
func TestARunErrorInOneLocalCellStartsNothingForTheNext(t *testing.T) {
	r, home, m, rec := localLab(t, 2)
	for _, cell := range []string{"local-a", "local-b"} {
		awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: cell, Repeat: 1}, KindCode)
	}
	pids := t.TempDir()
	l := testLauncher(r, home, m, nil)
	l.server = func(pin CellPin) (*serverSpec, error) {
		return &serverSpec{argv: []string{"/bin/sh", "-c", `echo $$ > "$1"; exec sleep 300`, "server", filepath.Join(pids, pin.Cell)}}, nil
	}
	var mu sync.Mutex
	var dispatched []string
	l.configure = func(pin CellPin) (cellDispatch, error) {
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			mu.Lock()
			dispatched = append(dispatched, pin.Cell)
			mu.Unlock()
			// The launch reaches the next cell's copy while this one runs.
			time.Sleep(300 * time.Millisecond)
			return runner.Outcome{}, errors.New("the runner refused the dispatch whole")
		}, nil
	}
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err == nil {
		t.Fatal("a run error ends the launch with it")
	}
	if strings.Join(dispatched, " ") != "local-a" {
		t.Fatalf("copies launched after the run's error: %v", dispatched)
	}
	if _, err := os.Stat(filepath.Join(pids, "local-b")); err == nil {
		t.Fatal("the next cell's server started after the run's error")
	}
	if h := handOffNow(t, r, m, rec, TrialKey{Task: "feature-a", Cell: "local-b", Repeat: 1}); h.State != HandOffAwaitingRunner {
		t.Fatalf("the next cell's copy still waits for its runner: %+v", h)
	}
}

// TestALocalServerThatCannotBeStoppedHoldsTheSlot: once a server's stop
// fails, no other cell's server starts and no copy runs.
func TestALocalServerThatCannotBeStoppedHoldsTheSlot(t *testing.T) {
	a := CellPin{Cell: "local-a", Role: RoleBuilder, Source: SourceLocal, Model: "local/qwen"}
	b := CellPin{Cell: "local-b", Role: RoleBuilder, Source: SourceLocal, Model: "local/devstral"}
	pids := t.TempDir()
	spec := func(pin CellPin) (*serverSpec, error) {
		return &serverSpec{argv: []string{"/bin/sh", "-c", `echo $$ > "$1"; exec sleep 300`, "server", filepath.Join(pids, pin.Cell)}}, nil
	}
	slot := newLocalSlot(ptr(1), 8, []CellPin{a, b}, spec)
	t.Cleanup(func() { _ = slot.close() })
	release, err := slot.acquire(context.Background(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	serverPid(t, filepath.Join(pids, "local-a"))
	// Something answers where the server was, so its stop reports a failure.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	slot.mu.Lock()
	slot.server.mu.Lock()
	slot.server.base = "http://" + l.Addr().String() + "/v1"
	slot.server.mu.Unlock()
	slot.mu.Unlock()
	if err := release(); err == nil {
		t.Fatal("the stop's failure is reported")
	}
	for _, pin := range []CellPin{b, a} {
		if _, err := slot.acquire(context.Background(), pin, nil); err == nil {
			t.Fatalf("cell %s took the slot after a failed stop", pin.Cell)
		}
	}
	if _, err := os.Stat(filepath.Join(pids, "local-b")); err == nil {
		t.Fatal("another server started after a failed stop")
	}
}

// TestALocalCellsCopiesRunOnlyBesideItsServer: a later copy of the cell the
// slot serves is refused once that cell's server has ended, and nothing is
// started in its place; a cell with no server command is held as before.
func TestALocalCellsCopiesRunOnlyBesideItsServer(t *testing.T) {
	a := CellPin{Cell: "local-a", Role: RoleBuilder, Source: SourceLocal, Model: "local/qwen"}
	pids := t.TempDir()
	starts := 0
	spec := func(pin CellPin) (*serverSpec, error) {
		starts++
		return &serverSpec{argv: []string{"/bin/sh", "-c", `echo $$ > "$1"; exec sleep 300`, "server", filepath.Join(pids, pin.Cell)}}, nil
	}
	slot := newLocalSlot(ptr(1), 8, []CellPin{a, a, a}, spec)
	t.Cleanup(func() { _ = slot.close() })
	if _, err := slot.acquire(context.Background(), a, nil); err != nil {
		t.Fatal(err)
	}
	pid := serverPid(t, filepath.Join(pids, "local-a"))
	if _, err := slot.acquire(context.Background(), a, nil); err != nil {
		t.Fatalf("a second copy runs beside the running server: %v", err)
	}
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for slot.server.serving() != "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := slot.acquire(context.Background(), a, nil); err == nil || !strings.Contains(err.Error(), "local-a") {
		t.Fatalf("a copy runs with its cell's server ended: %v", err)
	}
	if starts != 1 {
		t.Fatalf("a server was started in the ended one's place: %d starts", starts)
	}

	none := newLocalSlot(ptr(1), 8, []CellPin{a, a}, func(CellPin) (*serverSpec, error) { return nil, nil })
	for i := 0; i < 2; i++ {
		if _, err := none.acquire(context.Background(), a, nil); err != nil {
			t.Fatalf("a cell with no server command is held: %v", err)
		}
	}
}

// TestALocalServersStartFailureSaysWhy: what the server wrote on its error
// stream before it ended is in the refusal, made inert and bounded.
func TestALocalServersStartFailureSaysWhy(t *testing.T) {
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	addr := freeAddr(t)
	script := `printf 'error: cannot load model file \033[31mqwen.gguf\033[0m\n' >&2; head -c 20000 /dev/zero | tr '\0' x >&2; printf '\nlast line\n' >&2; exit 1`
	err := s.start(context.Background(), "local-a", serverSpec{argv: []string{"/bin/sh", "-c", script}, base: "http://" + addr + "/v1", scanRoot: gittest.NewRepo(t).Root()})
	if err == nil || !strings.Contains(err.Error(), "last line") {
		t.Fatalf("the refusal carries the server's last words: %v", err)
	}
	if strings.Contains(err.Error(), "\033") || len(err.Error()) > 4096 {
		t.Fatalf("the server's words are inert and bounded: %d bytes, %q", len(err.Error()), err.Error())
	}
}

// TestTheLocalServersQuotedWordsAreBounded: what a failed start quotes of the
// server's error stream is sealed, inert, on one line and bounded, at every
// length and wherever it is cut.
func TestTheLocalServersQuotedWordsAreBounded(t *testing.T) {
	home := filepath.Join(t.TempDir(), "callerhome")
	t.Setenv("HOME", home)
	root := gittest.NewRepo(t).Root()
	body := strings.Repeat("Q7", 18)
	tok := "gh" + "p_" + body
	whole := serverSaid(root, "config token="+tok+" in "+home+"/models/x.gguf\x1b[31m‮\nline2")
	if strings.Contains(whole, body) || strings.Contains(whole, "callerhome") || strings.Contains(whole, "\x1b") {
		t.Errorf("whole: %q", whole)
	}
	for _, at := range []int{2, 8, 20, 36} {
		rest := tok[at:]
		said := serverSaid(root, "config token="+tok[:at]+rest+" "+strings.Repeat("y", maxServerSaid-len(rest)-1))
		if strings.Contains(said, rest) {
			t.Errorf("cut %d: %q", at, said[:min(80, len(said))])
		}
	}
	for _, at := range []int{3, 6, 9} {
		tail := home[len(home)-at:] + "/models/x " + strings.Repeat("y", maxServerSaid-at-10)
		if said := serverSaid(root, "open "+home[:len(home)-at]+tail); strings.Contains(said, "home/models") || strings.Contains(said, "ome/models") {
			t.Errorf("home cut %d: %q", at, said[:min(60, len(said))])
		}
	}
	big := serverSaid(root, strings.Repeat("é\n", 40000))
	if len(big) > maxServerSaid || strings.Contains(big, "\n") {
		t.Errorf("unbounded or multi-line: %d", len(big))
	}
	if got := serverSaid(filepath.Join(t.TempDir(), "absent"), "leak-1"); strings.Contains(got, "leak-1") {
		t.Errorf("a scanner that cannot run echoed: %q", got)
	}
	// What the stream's own buffer keeps begins at a whole word.
	b := &tailBuffer{limit: 30}
	_, _ = b.Write([]byte(strings.Repeat("z", 40) + " " + tok + " end"))
	if kept := b.tail(); strings.Contains(kept, tok[len(tok)-20:]) && !strings.Contains(kept, tok) {
		t.Errorf("the buffer keeps a word it cut: %q", kept)
	}
}

// TestALocalServerStartSeesItsCommandEnd: start sees the started command end
// within the settling time, whatever still holds its error stream.
func TestALocalServerStartSeesItsCommandEnd(t *testing.T) {
	if _, err := os.Stat("/usr/bin/perl"); err != nil {
		t.Skip("no perl to leave a process outside the group")
	}
	addr := freeAddr(t)
	go func() {
		time.Sleep(200 * time.Millisecond)
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"data":[]}`)) })
		srv := &http.Server{Addr: addr, Handler: mux}
		t.Cleanup(func() { _ = srv.Close() })
		_ = srv.ListenAndServe()
	}()
	var s localServer
	t.Cleanup(func() { _ = s.stop() })
	// The command leaves a process of its own session holding its error
	// stream for a few seconds, and ends.
	argv := []string{"/usr/bin/perl", "-MPOSIX", "-e", "fork and exit; POSIX::setsid(); sleep 7"}
	err := s.start(context.Background(), "local-a", serverSpec{argv: argv, base: "http://" + addr + "/v1"})
	if err == nil || !strings.Contains(err.Error(), "ended before it answered") {
		t.Fatalf("start = %v", err)
	}
}
