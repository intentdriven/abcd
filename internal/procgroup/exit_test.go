package procgroup

import (
	"os/exec"
	"syscall"
	"testing"
)

// TestInterruptedTakesTheDrivesStopSignals: a process killed by an
// interrupt, a termination or a hang-up, each a stop to a drive, is
// interrupted; one killed by SIGKILL, a bound's kill, is not
// (iss-2612131550010961). Watched failing: a hang-up was not.
func TestInterruptedTakesTheDrivesStopSignals(t *testing.T) {
	for _, tc := range []struct {
		sig  syscall.Signal
		want bool
	}{{syscall.SIGINT, true}, {syscall.SIGTERM, true}, {syscall.SIGHUP, true}, {syscall.SIGKILL, false}} {
		cmd := exec.Command("sleep", "30")
		if err := cmd.Start(); err != nil {
			t.Fatalf("premise: %v", err)
		}
		if err := cmd.Process.Signal(tc.sig); err != nil {
			t.Fatalf("premise: %v", err)
		}
		if got := Interrupted(cmd.Wait()); got != tc.want {
			t.Errorf("killed by %v: Interrupted %v, want %v", tc.sig, got, tc.want)
		}
	}
}
