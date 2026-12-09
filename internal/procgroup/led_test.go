//go:build unix

package procgroup

import (
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestSignalLedStopsAndContinuesEveryTrackedGroup: a command that leads its own
// group and is tracked is stopped by SignalLed(SIGSTOP) and continued by
// SignalLed(SIGCONT); one forgotten is reached no more (iss-2612080850202953).
func TestSignalLedStopsAndContinuesEveryTrackedGroup(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "30")
	Lead(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = Kill(cmd); _ = cmd.Wait() }()
	forget := Track(cmd.Process.Pid)
	state := func() string {
		out, _ := exec.Command("/bin/ps", "-o", "stat=", "-p", itoa(cmd.Process.Pid)).Output()
		return strings.TrimSpace(string(out))
	}
	wait := func(want byte) {
		t.Helper()
		for until := time.Now().Add(5 * time.Second); time.Now().Before(until); time.Sleep(20 * time.Millisecond) {
			if s := state(); s != "" && s[0] == want {
				return
			}
		}
		t.Fatalf("the group's leader is %q, want %c", state(), want)
	}
	if n := SignalLed(syscall.SIGSTOP); n != 1 {
		t.Fatalf("SIGSTOP reached %d groups, want 1", n)
	}
	wait('T')
	if n := SignalLed(syscall.SIGCONT); n != 1 {
		t.Fatalf("SIGCONT reached %d groups, want 1", n)
	}
	wait('S')
	forget()
	if n := SignalLed(syscall.SIGSTOP); n != 0 {
		t.Fatalf("a forgotten group was reached: %d", n)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
