package cli

import (
	"context"
	"os/exec"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
)

// drain_drive_preflight_end.go ends a lane's preflight: the drive's wait for
// it, and the bound on a run that does not end (iss-2612222354166763).

// runDrivePreflight runs cmd, which leads its own group, tracked while it runs
// so a pause stops its group with the drive. It sees the exit before it reaps
// the command, ends what is left of the group (a server a test started, still
// holding the output) and only then waits, so nothing in the group holds off
// the end of the output the wait reads to. exited is called as the exit is
// seen.
func runDrivePreflight(cmd *exec.Cmd, exited func()) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	forget := procgroup.Track(cmd.Process.Pid)
	defer forget()
	if procgroup.AwaitExit(cmd) != nil {
		// With no wait that leaves the command unreaped, Wait comes first.
		err := cmd.Wait()
		exited()
		procgroup.KillLeft(cmd)
		return err
	}
	exited()
	procgroup.KillLeft(cmd)
	return cmd.Wait()
}

// preflightClockTick is the most one look of a preflightClock counts.
const preflightClockTick = time.Minute

// preflightClock ends a lane's preflight still running bound after its load
// gate let it through. It counts by looks, no look more than
// preflightClockTick, so the time a drive stands paused, its preflight stopped
// with it, ends no run.
type preflightClock struct {
	bound time.Duration
	end   context.CancelFunc

	mu            sync.Mutex
	timer         *time.Timer
	last          time.Time
	spent         time.Duration
	done, overran bool
}

// opened starts the clock, once.
func (c *preflightClock) opened() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.done || c.timer != nil {
		return
	}
	c.last = time.Now()
	c.timer = time.AfterFunc(min(c.bound, preflightClockTick), c.look)
}

// look ends the run once its bound is counted, and otherwise looks again.
func (c *preflightClock) look() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.done {
		return
	}
	if left := c.count(time.Now()); left > 0 {
		c.timer.Reset(min(left, preflightClockTick))
		return
	}
	c.overran = true
	c.end()
}

// count adds the time run since the last look and answers what is left of the
// bound.
func (c *preflightClock) count(now time.Time) time.Duration {
	c.spent += min(now.Sub(c.last), preflightClockTick)
	c.last = now
	return c.bound - c.spent
}

// stop stops the clock, the run having exited, and reports whether the clock
// ended it.
func (c *preflightClock) stop() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.done = true
	if c.timer != nil {
		c.timer.Stop()
	}
	return c.overran
}
