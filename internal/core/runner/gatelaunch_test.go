package runner

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A launch told which abcd serves its gate is named a gate directory, is
// answered while it runs, and leaves nothing serving or on disk when it ends.
func TestALaunchServesItsGateDirectory(t *testing.T) {
	bin, out := standInGate(t)
	pidFile := filepath.Join(out, "harness-pid")
	// The stand-in harness's waiter: a process under it, queued at the gate.
	const asker = 999999
	gateTable(t, func() []machineload.Proc {
		raw, err := os.ReadFile(pidFile)
		if err != nil {
			return nil
		}
		pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
		return []machineload.Proc{gateProc(pid, 1, time.Minute), gateProc(asker, pid, time.Second)}
	}, map[int][]string{asker: {"implement", "load", "--asking=wait", "--ask-id=0123456789abcdef"}})
	script := `echo $$ > "$GATE_OUT/harness-pid"
[ -n "$ABCD_STAGE_GATE" ] || { echo unnamed; exit 0; }
echo "$ABCD_STAGE_GATE" > "$GATE_OUT/dir"
printf '%s' '` + waitRequest + `' > "$ABCD_STAGE_GATE/ask/0123456789abcdef.request"
n=0
while [ ! -f "$ABCD_STAGE_GATE/answer/0123456789abcdef/answer.json" ] && [ $n -lt 600 ]; do sleep 0.1; n=$((n+1)); done
cat "$ABCD_STAGE_GATE/answer/0123456789abcdef/answer.json"`
	t.Setenv("GATE_SAY", "abcd implement load: could not mark this waiter")
	l := defaultLauncher()
	l.gateBin = bin
	res, err := l.run(context.Background(), Claude, "/bin/sh", []string{"-c", script}, nil, t.TempDir(), 2*time.Minute)
	if err != nil || !strings.Contains(string(res.stdout), `"status":"open"`) {
		t.Fatalf("run: %v\n%s%s", err, res.stdout, res.stderr)
	}
	// What abcd says of the gate is apart from what the harness wrote, which
	// here is nothing on standard error.
	if said := strings.Join(res.said, "\n"); !strings.Contains(said, "could not mark this waiter") {
		t.Errorf("abcd's lines do not say what its waiter could not do: %q", said)
	}
	if seen := claudeSeen(res); len(res.stderr) != 0 || seen.Stderr != "" {
		t.Errorf("the harness's error text is %q, seen as %q", res.stderr, seen.Stderr)
	}
	if _, err := os.Stat(filepath.Join(out, "released-0123456789abcdef")); err != nil {
		t.Error("the outer waiter was not released when the launch ended")
	}
	dir, err := os.ReadFile(filepath.Join(out, "dir"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSpace(string(dir))); !os.IsNotExist(err) {
		t.Errorf("the gate directory outlived the launch: %v", err)
	}
	// Told of no binary, a launch is named no directory.
	l.gateBin = ""
	res, err = l.run(context.Background(), Claude, "/bin/sh", []string{"-c", script}, []string{GateDirEnv}, t.TempDir(), time.Minute)
	if err != nil || !strings.Contains(string(res.stdout), "unnamed") {
		t.Fatalf("unserved run: %v\n%s", err, res.stdout)
	}
}

// A launch's clock stands still while the waiter abcd started outside waits
// for its gate, though its own asker is in no queue.
func TestALaunchClockStandsStillWhileItsOuterWaits(t *testing.T) {
	bin, out := standInGate(t)
	pidFile := filepath.Join(out, "harness-pid")
	const asker = 999999
	gateTable(t, func() []machineload.Proc {
		raw, err := os.ReadFile(pidFile)
		if err != nil {
			return nil
		}
		pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
		return []machineload.Proc{gateProc(pid, 1, time.Minute), gateProc(asker, pid, time.Second)}
	}, map[int][]string{asker: {"implement", "load", "--asking=wait", "--ask-id=0123456789abcdef"}})
	// The answer comes after the launch's own bound.
	// The margins are wide, so a loaded machine's slow starts decide nothing:
	// the answer comes past the bound, and the kill the bound would give with
	// the clock running is well short of the answer.
	t.Setenv("GATE_AFTER", "12")
	script := `echo $$ > "$GATE_OUT/harness-pid"
echo '` + waitRequest + `' > "$ABCD_STAGE_GATE/ask/0123456789abcdef.request"
while [ ! -f "$ABCD_STAGE_GATE/answer/0123456789abcdef/answer.json" ]; do sleep 0.1; done
echo answered`
	l := defaultLauncher()
	l.gateBin, l.gatePoll = bin, 100*time.Millisecond
	res, err := l.run(context.Background(), Claude, "/bin/sh", []string{"-c", script}, nil, t.TempDir(), 10*time.Second)
	if err != nil || !strings.Contains(string(res.stdout), "answered") {
		t.Fatalf("run: %v: %s %s", err, res.stdout, res.stderr)
	}
}
