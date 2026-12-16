//go:build unix

package runner

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// TestAKilledRunNamesAProcessThatLeftItsGroup: a process the harness started in
// a group of its own is out of the kill's reach when the run is stopped at its
// limit, the known limit of killing a group, so the run's failure says it may
// still be running rather than leaving that to be found.
func TestAKilledRunNamesAProcessThatLeftItsGroup(t *testing.T) {
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on PATH")
	}
	for _, left := range []bool{true, false} {
		dir := t.TempDir()
		l := defaultLauncher()
		l.gateWaiting, l.grace = nil, 300*time.Millisecond
		work := `sleep 60 & echo $! > "$1/left.pid"; wait`
		if left {
			// A shell with job control starts each job in a group of its own.
			work = `set -m; ` + work
		}
		_, err := l.run(context.Background(), Claude, shell, []string{"-c", work, "sh", dir}, nil, dir, 2*time.Second)
		pid := leftChild(t, dir)
		if left {
			t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
		}
		if err == nil || !strings.Contains(err.Error(), "within the time allowed") {
			t.Fatalf("a run past its limit = %v", err)
		}
		if said := strings.Contains(err.Error(), "left its group and may still be running"); said != left {
			t.Errorf("with a process out of the group %v, the failure says so %v: %v", left, said, err)
		}
	}
}

// asSupervised runs args through a launcher with no supervisor and through one
// with, so what a run reports can be compared.
func asSupervised(t *testing.T, gate func(int) bool, timeout time.Duration, bin string, args ...string) (res [2]procResult, err [2]error) {
	t.Helper()
	for i, supervised := range []bool{false, true} {
		l := defaultLauncher()
		l.gateWaiting, l.gatePoll, l.supervised = gate, 20*time.Millisecond, supervised
		l.carry = func([]string) []string { return []string{"ONLY=this"} }
		res[i], err[i] = l.run(context.Background(), OpenCode, bin, args, nil, t.TempDir(), timeout)
	}
	return res, err
}

// TestASupervisedHarnessIsReadAsAnyOther: a harness's status, output, limit and
// failure to start, and the environment it is handed, are the same with abcd's
// supervisor round it as with none.
func TestASupervisedHarnessIsReadAsAnyOther(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "harness")
	if err := os.WriteFile(broken, []byte("#!/no/such/interpreter\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, bin, script string
		timeout           time.Duration
	}{
		{"it ends well", "/bin/sh", "echo out; echo err >&2", time.Minute},
		{"it exits 7", "/bin/sh", "echo out; exit 7", time.Minute},
		{"it exits as a signal's number would read", "/bin/sh", "exit 143", time.Minute},
		{"it exits as a shell that found no program does", "/bin/sh", "exit 127", time.Minute},
		{"a signal ends it", "/bin/sh", "kill -9 $$", time.Minute},
		{"its limit passes", "/bin/sh", "echo out; sleep 60", time.Second},
		{"it cannot be started", broken, "", time.Minute},
		{"it reads its environment", "/usr/bin/env", "", time.Minute},
		{"it holds no pipe of abcd's", "/bin/sh", "(: <&3) 2>/dev/null && echo held; echo none", time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var args []string
			if tc.script != "" {
				args = []string{"-c", tc.script}
			}
			res, err := asSupervised(t, nil, tc.timeout, tc.bin, args...)
			if res[0].exit != res[1].exit || !bytes.Equal(res[0].stdout, res[1].stdout) || !bytes.Equal(res[0].stderr, res[1].stderr) {
				t.Errorf("without a supervisor %d %q %q, with one %d %q %q", res[0].exit, res[0].stdout, res[0].stderr, res[1].exit, res[1].stdout, res[1].stderr)
			}
			if (err[0] == nil) != (err[1] == nil) || err[0] != nil && err[0].Error() != err[1].Error() {
				t.Errorf("without a supervisor %v, with one %v", err[0], err[1])
			}
			for _, stage := range []error{ErrNotStarted, ErrKilled} {
				if errors.Is(err[0], stage) != errors.Is(err[1], stage) {
					t.Errorf("without a supervisor %v is %v, with one it is not the same", err[0], stage)
				}
			}
		})
	}
}

// TestARunThatWaitedAtTheGateIsNotEndedByItsBackstop: a supervised run that
// waited at the load gate past its limit goes on to its own end, since its
// backstop is past the longest the gate lets it run and never its limit.
func TestARunThatWaitedAtTheGateIsNotEndedByItsBackstop(t *testing.T) {
	const limit, wait = 3 * time.Second, 4 * time.Second
	for _, l := range []time.Duration{time.Minute, MaxTimeout} {
		if backstopFor(l) <= LongestRun(l) {
			t.Errorf("a run of %s, %s at the longest, has its backstop at %s", l, LongestRun(l), backstopFor(l))
		}
	}
	opened := filepath.Join(t.TempDir(), "opened")
	start := time.Now()
	open := time.AfterFunc(wait, func() { _ = os.WriteFile(opened, nil, 0o600) })
	t.Cleanup(func() { open.Stop() })
	l := defaultLauncher()
	l.gateWaiting, l.gatePoll, l.supervised = func(int) bool { return time.Since(start) < wait }, 20*time.Millisecond, true
	work := "while [ ! -e '" + opened + "' ]; do sleep 0.02; done"
	if _, err := l.run(context.Background(), Claude, "/bin/sh", []string{"-c", work}, nil, t.TempDir(), limit); err != nil {
		t.Fatalf("a run that waited %s at the load gate, past its %s limit, then ended, failed: %v", wait, limit, err)
	}
}

// TestACellsHarnessIsSupervised: both harnesses a cell may run are started under
// abcd's supervisor, and a launch outside a cell as it always was.
func TestACellsHarnessIsSupervised(t *testing.T) {
	for _, name := range []string{Claude, OpenCode} {
		f := newFake(t, "ok", Claude, OpenCode)
		t.Setenv("ANTHROPIC_API_KEY", "stand-in")
		for _, cell := range []bool{true, false} {
			h := newHarness(t, mustLoad(t, `{"roles":{"ruthless-reviewer":{"runner":"`+name+`"}},"runner":{"claude":{},"opencode":{}}}`, ""), !cell)
			h.d.Cell = cell
			groups := 0
			ctx := procgroup.OnGroup(context.Background(), func(int, time.Time) (func(), error) { groups++; return nil, nil })
			out, err := h.d.Dispatch(ctx, f.request("ruthless-reviewer"))
			if err != nil || out.Answer == nil {
				t.Fatalf("%s in a cell %v: %+v, %v", name, cell, out.Failure, err)
			}
			if (groups > 0) != cell {
				t.Errorf("%s in a cell %v started %d supervised groups", name, cell, groups)
			}
		}
	}
}
