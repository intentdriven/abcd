//go:build darwin

package procgroup

import (
	"os/exec"
	"testing"
	"time"
)

// A registration for a process that is gone, the kernel's ESRCH, is no wait and
// no error, and never hangs. The other refusals (EPERM and the rest) cannot be
// made here without a process of another account or a fake kernel, so they
// are not tested.
func TestAwaitExitReadsAGoneProcessAsExited(t *testing.T) {
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- awaitExit(gone.Process.Pid) }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("awaitExit of a process that is gone = %v, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("awaitExit of a process that is gone never returned")
	}
}
