//go:build unix

package runner

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, left := range []bool{true, false} {
		// A subtest each, so a pass's clean-up fires as the pass ends, while the
		// child it names still sleeps.
		t.Run(map[bool]string{true: "a child that left the group", false: "a child that stayed in the group"}[left], func(t *testing.T) {
			dir := t.TempDir()
			l := defaultLauncher()
			l.gateWaiting = nil
			if left {
				l.grace = shortGrace
			}
			// The harness is this test binary run again as the helper below, which
			// starts the child by a system call: no shell, so no job control.
			var err error
			launchUntilSpoken(t, dir, "left.pid", 5*time.Second, func(bound time.Duration) error {
				_, err = l.run(context.Background(), Claude, self, []string{"-test.run=^TestEscapingHarnessHelperProcess$", "--", escapeHelperArg, dir, strconv.FormatBool(left)}, nil, dir, bound)
				return err
			})
			pid := leftChild(t, dir)
			if left {
				// Only the last launch can have recorded its child. One killed
				// before it did leaves a child that left the group to its own 60s
				// sleep.
				t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
				// The escape must have happened, or the assertions prove nothing.
				if pgid, err := syscall.Getpgid(pid); err != nil || pgid != pid {
					t.Fatalf("the child is in group %d (%v), want a group of its own, %d: it did not leave", pgid, err, pid)
				}
			}
			if err == nil || !strings.Contains(err.Error(), "within the time allowed") {
				t.Fatalf("a run past its limit = %v", err)
			}
			if said := strings.Contains(err.Error(), "left its group and may still be running"); said != left {
				t.Errorf("with a process out of the group %v, the failure says so %v: %v", left, said, err)
			}
		})
	}
}

// escapeHelperArg is the first argument after "--" that makes the helper below
// act; run on its own, as part of the whole suite, it does nothing.
const escapeHelperArg = "escaping-harness"

// TestEscapingHarnessHelperProcess is the harness the test above runs, not a
// test of its own. Its arguments after "--" are the marker, the folder to write
// in and whether the child it starts leaves the group. It starts a sleeping
// child (in a group of its own with Setpgid when asked), renames a file holding
// the child's process id into place at $dir/left.pid, so that its presence means
// the id is whole, and waits to be killed.
func TestEscapingHarnessHelperProcess(t *testing.T) {
	args := flag.Args()
	if len(args) != 3 || args[0] != escapeHelperArg {
		return
	}
	child := exec.Command("/bin/sleep", "60")
	// The child holds the harness's output, as a real escaped process does:
	// the run notices a leaver by the pipe still open after the group is killed.
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: args[2] == "true"}
	if err := child.Start(); err != nil {
		os.Exit(3)
	}
	pid := filepath.Join(args[1], "left.pid")
	if os.WriteFile(pid+".new", []byte(strconv.Itoa(child.Process.Pid)), 0o600) == nil {
		_ = os.Rename(pid+".new", pid)
	}
	_ = child.Wait()
	os.Exit(4)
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
	const limitCase = "its limit passes"
	broken := filepath.Join(t.TempDir(), "harness")
	if err := os.WriteFile(broken, []byte("#!/no/such/interpreter\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	// The two launches of the case whose limit passes each say in heard that they
	// wrote their output, the first by one and the second, only after a first
	// that did, by fakeSpoke.
	heard := t.TempDir()
	one, both := filepath.Join(heard, "one"), filepath.Join(heard, fakeSpoke)
	for _, tc := range []struct {
		name, bin, script string
		timeout           time.Duration
	}{
		{"it ends well", "/bin/sh", "echo out; echo err >&2", time.Minute},
		{"it exits 7", "/bin/sh", "echo out; exit 7", time.Minute},
		{"it exits as a signal's number would read", "/bin/sh", "exit 143", time.Minute},
		{"it exits as a shell that found no program does", "/bin/sh", "exit 127", time.Minute},
		{"a signal ends it", "/bin/sh", "kill -9 $$", time.Minute},
		{limitCase, "/bin/sh", "echo out; if [ -e '" + one + "' ]; then : > '" + both + "'; else : > '" + one + "'; fi; sleep 60", time.Second},
		{"it cannot be started", broken, "", time.Minute},
		{"it reads its environment", "/usr/bin/env", "", time.Minute},
		{"it holds no pipe of abcd's", "/bin/sh", "(: <&3) 2>/dev/null && echo held; echo none", time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var args []string
			if tc.script != "" {
				args = []string{"-c", tc.script}
			}
			var res [2]procResult
			var err [2]error
			launch := func(bound time.Duration) error {
				if e := os.Remove(one); e != nil && !errors.Is(e, fs.ErrNotExist) {
					t.Fatal(e)
				}
				res, err = asSupervised(t, nil, bound, tc.bin, args...)
				return errors.Join(err[0], err[1])
			}
			if tc.name == limitCase {
				// A shell killed before it wrote says nothing of how a run's
				// output is read: both are launched again under a longer limit,
				// the same for the two (iss-2612230236268866).
				launchUntilSpoken(t, heard, fakeSpoke, tc.timeout, launch)
			} else {
				_ = launch(tc.timeout)
			}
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
			h := newHarness(t, mustLoad(t, `{"oracle":{"api":{"local":{"base_url":"http://localhost:11434/v1","models":["qwen"]}}},`+
				`"roles":{"ruthless-reviewer":{"runner":"`+name+`"}},"runner":{"claude":{},"opencode":{"model":"local/qwen"}}}`, ""), !cell)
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
