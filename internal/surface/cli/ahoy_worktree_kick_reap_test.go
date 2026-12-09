package cli

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// TestADetachedChildIsReaped: a child a long-lived drive starts detached, the cache
// trim each lane's start kicks once an hour, is waited on once it ends, so none is
// left in the process table as a defunct child of the drive (iss-2612080850213227).
// Several are started and ended, and every one is gone from the table: a child that
// has exited and was never waited on still answers a signal of 0.
func TestADetachedChildIsReaped(t *testing.T) {
	var pids []int
	for range 4 {
		cmd := exec.Command("/bin/sh", "-c", "exit 0")
		pid, err := startDetached(cmd)
		if err != nil {
			t.Fatal(err)
		}
		if pid <= 0 {
			t.Fatalf("no pid for the child: %d", pid)
		}
		pids = append(pids, pid)
	}
	deadline := time.Now().Add(10 * time.Second)
	for _, pid := range pids {
		for {
			err := syscall.Kill(pid, 0)
			if errors.Is(err, syscall.ESRCH) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("child %d ended and was left unreaped (a signal of 0 still reaches it: %v)", pid, err)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}
