package loop

import (
	"testing"
	"time"
)

// The goroutines the drive's terminal starts beside its work run the surface's
// Guard first, so a panic on one is recovered where the surface restores what
// it must (the terminal's mode) before the panic goes on (spc-2611251805244246,
// "Every way out").
func TestTheTerminalsHelperGoroutinesRunTheGuard(t *testing.T) {
	was := terminalRenewTick
	terminalRenewTick = 5 * time.Millisecond
	t.Cleanup(func() { terminalRenewTick = was })
	guarded := make(chan any, 4)
	tm := newTerminal(stateRoot(t, 60, 3), TerminalOptions{
		Options: Options{Now: time.Now},
		Say:     func(string) {},
		State:   func(DriveState) { panic("a state's panic on the tick") },
		Guard: func() {
			if r := recover(); r != nil {
				guarded <- r
			}
		},
	})
	tm.state = DriveState{State: DriveWorking, Since: time.Now()}
	for name, run := range map[string]func(func()){"ticking": tm.ticking, "renewing": tm.renewing} {
		run(func() {
			select {
			case r := <-guarded:
				if r != "a state's panic on the tick" {
					t.Errorf("%s: the guard recovered %v", name, r)
				}
			case <-time.After(10 * time.Second):
				t.Errorf("%s: the tick's panic never reached the guard", name)
			}
		})
	}
}
