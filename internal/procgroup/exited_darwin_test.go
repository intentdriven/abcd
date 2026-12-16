//go:build darwin

package procgroup

import (
	"os/exec"
	"testing"
	"time"
)

// A registration the kernel refuses comes back as an event with its error: a
// process that is not ours to watch is that error, and a process that is gone is
// no wait. Neither may hang.
func TestAwaitExitReadsARefusedRegistrationAsItsError(t *testing.T) {
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		pid     int
		wantErr bool
	}{
		"a process that is gone":  {gone.Process.Pid, false},
		"a process of the system": {1, true},
	} {
		done := make(chan error, 1)
		go func() { done <- awaitExit(c.pid) }()
		select {
		case err := <-done:
			if (err != nil) != c.wantErr {
				t.Errorf("%s: awaitExit = %v, want an error: %v", name, err, c.wantErr)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: awaitExit never returned", name)
		}
	}
}
