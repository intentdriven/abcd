package runner

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// standInGate is a stand-in for the abcd that serves a request: it records its
// arguments, answers open unless GATE_SILENT is set, holds until its standard
// input closes, and records that it was released.
func standInGate(t *testing.T) (bin, out string) {
	t.Helper()
	out = t.TempDir()
	bin = filepath.Join(t.TempDir(), "abcd")
	script := "#!/bin/sh\n" +
		"echo \"$1 $2 $3\" > \"$GATE_OUT/argv\"\n" +
		"cp \"$4/order.json\" \"$GATE_OUT/order.json\"\n" +
		"[ -n \"$GATE_SILENT\" ] || echo '{\"schema_version\":1,\"result\":{\"status\":\"open\"}}' > \"$4/answer.json\"\n" +
		"cat >/dev/null\n" +
		"echo released > \"$GATE_OUT/released\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GATE_OUT", out)
	t.Setenv("GATE_SILENT", "")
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

// look runs the server's looks until request id has its answer.
func look(t *testing.T, s *GateServer, root int, id string) GateAnswer {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		s.look(root)
		a, err := ReadGateAnswer(s.Dir(), id)
		if err == nil {
			return a
		}
		if !errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			t.Fatalf("no answer to %s: %v", id, err)
		}
	}
}

const waitRequest = `{"schema_version":1,"gate":"tests","timeout_s":60}`

// The server finds the asker itself: the oldest waiter queued at that gate in
// the tree it started. A waiter outside the tree is never it, whatever its
// words claim.
func TestTheGateServerFindsTheAskerInItsOwnTree(t *testing.T) {
	bin, out := standInGate(t)
	const root = 7000
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(root, 1, time.Hour), gateProc(7001, root, time.Minute),
			gateProc(7002, root, 2*time.Minute), gateProc(7003, root, 3*time.Minute), gateProc(8001, 1, time.Hour)}
	}, map[int][]string{
		7001: {"implement", "load", "--wait"},
		7002: {"implement", "load", "--wait", "--", "go", "test", "-race", "./..."},
		7003: {"implement", "load", "--race-gate"},
		8001: {"implement", "load", "--wait", "--gate=of-launch-7000"},
	})
	s, err := NewGateServer(bin, "/lane")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := putRequest(t, s, waitRequest)
	if a := look(t, s, root, id); a.Refused != "" {
		t.Fatalf("refused: %s", a.Refused)
	}
	raw, err := os.ReadFile(filepath.Join(out, "order.json"))
	if err != nil {
		t.Fatal(err)
	}
	var o GateOrder
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	if o.AskerPID != 7002 || !o.HasCommand || !o.RaceCommand || o.Dir != "/lane" {
		t.Errorf("order = %+v", o)
	}
	if argv, _ := os.ReadFile(filepath.Join(out, "argv")); strings.TrimSpace(string(argv)) != "implement load --gate" {
		t.Errorf("argv = %q", argv)
	}
	// It holds until the done marker.
	s.look(root)
	if _, err := os.Stat(filepath.Join(out, "released")); err == nil {
		t.Fatal("released while the command ran")
	}
	if err := os.WriteFile(GateDonePath(s.Dir(), id), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.look(root)
	if _, err := os.Stat(filepath.Join(out, "released")); err != nil {
		t.Error("the done marker did not release the outer waiter")
	}
}

func TestTheGateServerRefuses(t *testing.T) {
	bin, _ := standInGate(t)
	const root = 7000
	gateTable(t, func() []machineload.Proc {
		return []machineload.Proc{gateProc(root, 1, time.Hour), gateProc(7001, root, time.Minute)}
	}, map[int][]string{7001: {"implement", "load", "--wait"}})
	s, err := NewGateServer(bin, "/lane")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for body, why := range map[string]string{
		`not json`: "does not parse",
		`{"schema_version":1,"gate":"tests","timeout_s":1,"asker_pid":8001}`:  "does not parse",
		`{"schema_version":1,"gate":"tests","gate":"race","timeout_s":1}`:     "does not parse",
		`{"schema_version":1,"gate":"none","timeout_s":1}`:                    "no gate",
		`{"schema_version":1,"gate":"tests","timeout_s":1000000}`:             "past the bound",
		`{"schema_version":1,"gate":"tests","timeout_s":1,"command":["go"]}`:  "only a narrow run",
		`{"schema_version":1,"gate":"narrow","timeout_s":1,"command":["rm"]}`: "not a narrow run",
		`{"schema_version":1,"gate":"race","timeout_s":1}`:                    "no waiter at this gate",
	} {
		id := putRequest(t, s, body)
		if a := look(t, s, root, id); !strings.Contains(a.Refused, why) {
			t.Errorf("%s: answer %q, want it to say %q", body, a.Refused, why)
		}
	}
	// One request at a time: the first is still queued, so a second is shut.
	t.Setenv("GATE_SILENT", "1")
	first := putRequest(t, s, waitRequest)
	s.look(root)
	second := putRequest(t, s, waitRequest)
	if a := look(t, s, root, second); !strings.Contains(a.Refused, "still waiting") {
		t.Errorf("second request: %q", a.Refused)
	}
	if _, err := ReadGateAnswer(s.Dir(), first); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the first was answered: %v", err)
	}
}
