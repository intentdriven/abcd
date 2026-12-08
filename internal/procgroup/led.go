package procgroup

import (
	"os/exec"
	"sync"
	"syscall"
)

// led is every process group this process started a command to lead and has
// not yet waited for (Track), so a pause can stop them all and a continue
// continue them (iss-2612080850202953): a group of its own is out of the
// terminal's foreground group, so the terminal's stop does not reach it.
var led struct {
	mu     sync.Mutex
	groups map[int]int
}

// Track records that the command whose pid is pid leads its own group (Lead)
// and has started; call the forget it returns once the command has been waited
// for. A pid of 0 or below tracks nothing.
func Track(pid int) (forget func()) {
	if pid <= 0 {
		return func() {}
	}
	led.mu.Lock()
	if led.groups == nil {
		led.groups = map[int]int{}
	}
	led.groups[pid]++
	led.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			led.mu.Lock()
			defer led.mu.Unlock()
			if led.groups[pid]--; led.groups[pid] <= 0 {
				delete(led.groups, pid)
			}
		})
	}
}

// SignalLed sends sig to every group Track holds, through each leader's pid,
// and reports how many it reached. The lock is held across the sends, so no
// group is forgotten and its id reused in between by this process's own doing.
func SignalLed(sig syscall.Signal) int {
	led.mu.Lock()
	defer led.mu.Unlock()
	n := 0
	// A leader reaped by Wait stays here until its forget runs: in that short
	// window a send reaches what is left of its group, as KillLeft's does.
	for pid := range led.groups {
		if syscall.Kill(-pid, sig) == nil {
			n++
		}
	}
	return n
}

// RunLed starts cmd, which leads its own group (Lead), tracks the group while
// it runs (Track) and waits for it, as cmd.Run does.
func RunLed(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	forget := Track(cmd.Process.Pid)
	defer forget()
	return cmd.Wait()
}
