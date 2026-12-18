package procgroup

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// AwaitExit returns once the leader has exited and leaves it unreaped: its
// group is still its own to signal, and KillLeft reaches what it left.
func TestAwaitExitLeavesTheLeaderUnreapedForKillLeft(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", `sleep 60 & echo $!; exit 0`)
	Lead(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 32)
	n, _ := out.Read(buf)
	child, err := strconv.Atoi(strings.TrimSpace(string(buf[:n])))
	if err != nil {
		t.Fatalf("the child's pid is not said: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- AwaitExit(cmd) }()
	select {
	case err := <-done:
		if err != nil {
			t.Skipf("no wait that leaves the leader unreaped here: %v", err)
		}
	case <-time.After(30 * time.Second):
		_ = syscall.Kill(child, syscall.SIGKILL)
		t.Fatal("AwaitExit never returned for a leader that exited")
	}
	if err := syscall.Kill(cmd.Process.Pid, 0); err != nil {
		t.Errorf("the leader is reaped after AwaitExit: %v", err)
	}
	KillLeft(cmd)
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(10 * time.Second); syscall.Kill(child, 0) == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("what the leader left of its group is still running after KillLeft")
		}
	}
}
