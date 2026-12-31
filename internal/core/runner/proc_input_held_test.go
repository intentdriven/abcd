//go:build unix

package runner

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// inputHolderArg is the first argument after "--" that makes the helper below
// act.
const inputHolderArg = "input-holder"

// inputHeldFor is how long the process that left the group keeps the input open
// before it ends by itself.
const inputHeldFor = 30 * time.Second

// TestInputHolderHelperProcess is the program the test below runs, not a test of
// its own. Its arguments after "--" are the marker, the folder to write in and
// whether it waits to be killed. It starts a process in a group of its own that
// holds the program's input, never reads it and holds no output, writes that
// process's id to $dir/left.pid, then exits or waits.
func TestInputHolderHelperProcess(t *testing.T) {
	args := flag.Args()
	if len(args) != 3 || args[0] != inputHolderArg {
		return
	}
	child := exec.Command("/bin/sleep", strconv.Itoa(int(inputHeldFor/time.Second)))
	child.Stdin = os.Stdin
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := child.Start(); err != nil {
		os.Exit(3)
	}
	pid := filepath.Join(args[1], "left.pid")
	if os.WriteFile(pid+".new", []byte(strconv.Itoa(child.Process.Pid)), 0o600) == nil {
		_ = os.Rename(pid+".new", pid)
	}
	if args[2] == "true" {
		_ = child.Wait()
	}
	os.Exit(0)
}

// TestAProcessHoldingTheInputDoesNotHoldTheRun: a process that left the group
// and keeps the program's input open, unread, keeps abcd for the grace and no
// longer, whether the program exited or was stopped, and the run says a process
// may still be running.
func TestAProcessHoldingTheInputDoesNotHoldTheRun(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		stopped bool
		says    string
	}{
		{"the program exited", false, "left its group"},
		{"the program was stopped", true, "left its group and may still be running"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			l := defaultLauncher()
			l.gateWaiting = nil
			l.grace = shortGrace
			// More than a pipe holds, so the write of it cannot end unread.
			l.stdin = strings.NewReader(strings.Repeat("x", 1<<20))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if c.stopped {
				// Stopped once the process that leaves the group has started.
				go func() {
					for ctx.Err() == nil {
						if _, err := os.Stat(filepath.Join(dir, "left.pid")); err == nil {
							cancel()
							return
						}
						time.Sleep(10 * time.Millisecond)
					}
				}()
			}
			res, err := l.run(ctx, Claude, self, []string{"-test.run=^TestInputHolderHelperProcess$", "--", inputHolderArg, dir,
				strconv.FormatBool(c.stopped)}, nil, dir, time.Minute)
			pid := leftChild(t, dir)
			// Read as the run returns: the holder ends by itself after
			// inputHeldFor, so a run that waited for it finds it gone.
			if !alive(pid) {
				t.Fatalf("the run returned only once the process holding its input had ended: %v", err)
			}
			t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
			if !res.outputHeld {
				t.Error("the result does not say a process may still be running")
			}
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("err = %v, want one saying %q", err, c.says)
			}
		})
	}
}
