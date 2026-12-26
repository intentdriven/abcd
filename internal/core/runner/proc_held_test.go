package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// shortGrace is the grace of a run whose output a process that left the group
// still holds, so that its test does not wait pipeGrace out. A run whose output
// ends with the kill keeps pipeGrace, which costs it nothing: the read ends at
// the end of the output. Under this one, a killed process slow to exit on a
// loaded machine would read as one that left (iss-2612230236247331).
const shortGrace = 300 * time.Millisecond

// fakeLeaveOpen is a stage that starts a child holding its stdout and exits
// at once, leaving the child running. With alone, the child starts a session
// of its own, so it leaves the stage's process group; without, it stays in it.
// The child's pid is written to left.pid under the fake's log.
func fakeLeaveOpen(alone bool) int {
	child := exec.Command("/bin/sleep", "30")
	child.Stdout = os.Stdout
	if alone {
		child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	}
	if err := child.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "the child did not start:", err)
		return 1
	}
	_ = os.WriteFile(filepath.Join(os.Getenv(fakeLogEnv), "left.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
	fmt.Println("started")
	return 0
}

// leftChild is the pid fakeLeaveOpen wrote under log.
func leftChild(t *testing.T, log string) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(log, "left.pid"))
	if err != nil {
		t.Fatalf("the stage wrote no child's pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 1 {
		t.Fatalf("the stage wrote no child's pid: %q", raw)
	}
	return pid
}

// alive reports whether pid names a process that has not yet been reaped.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil || errors.Is(syscall.Kill(pid, 0), syscall.EPERM)
}

// TestAStageThatLeavesAProcessHoldingItsOutputIsMarked: a stage that exits
// leaving a child holding its stdout is marked once what is left of its group
// is killed and a short grace has passed, when that child left the group and
// so outlived the kill; its caller is told and the run fails naming why. A
// child that stayed in the group is killed with it, the output ends, and the
// run is no one's to mark. Either way the run does not wait for the child's own
// end, 30 seconds on.
func TestAStageThatLeavesAProcessHoldingItsOutputIsMarked(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, mode string
		held       bool
		// grace is how long the run reads on, zero for pipeGrace (shortGrace says
		// why only the first case shortens it).
		grace time.Duration
	}{
		{"a child that left the group", "leaveopen", true, shortGrace},
		{"a child that stayed in the group", "leaveopen-group", false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			log := t.TempDir()
			t.Setenv(fakeModeEnv, c.mode)
			t.Setenv(fakeLogEnv, log)
			l := defaultLauncher()
			l.gateWaiting = nil
			l.grace = c.grace
			told := 0
			ctx := OnOutputHeld(context.Background(), func() { told++ })
			start := time.Now()
			res, err := l.run(ctx, Claude, bin, nil, nil, t.TempDir(), 20*time.Second)
			took := time.Since(start)
			pid := leftChild(t, log)
			if c.held {
				// The child left the group, so nothing of the run's reaches it.
				t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
			}
			if res.outputHeld != c.held {
				t.Errorf("the result's mark is %v, want %v", res.outputHeld, c.held)
			}
			if want := map[bool]int{true: 1, false: 0}[c.held]; told != want {
				t.Errorf("the caller was told %d times, want %d", told, want)
			}
			if !strings.Contains(string(res.stdout), "started") {
				t.Errorf("the stage's output was not read: %q", res.stdout)
			}
			switch {
			case c.held && (err == nil || !strings.Contains(err.Error(), "held its output")):
				t.Errorf("err = %v, want the run to fail naming the output held", err)
			case !c.held && err != nil:
				t.Errorf("err = %v, want none once the group's kill ended the output", err)
			}
			if !c.held {
				for end := time.Now().Add(5 * time.Second); alive(pid) && time.Now().Before(end); {
					time.Sleep(20 * time.Millisecond)
				}
				if alive(pid) {
					t.Errorf("the child in the group, %d, outlived the run", pid)
				}
			}
			// The child holds the output for 30 seconds, so a run that waited for
			// it cannot end within 25, and a slow machine has room to.
			if took > 25*time.Second {
				t.Errorf("the run took %s: it waited for the child's own end", took)
			}
		})
	}
}
