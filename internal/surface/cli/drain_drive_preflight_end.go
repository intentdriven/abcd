package cli

import (
	"context"
	"os/exec"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// drain_drive_preflight_end.go ends a lane's preflight: the drive's wait for
// it, and the bound on a run that does not end (iss-2612222354166763).

// runDrivePreflight runs cmd, which leads its own group, tracked while it runs
// so a pause stops its group with the drive. It sees the exit before it reaps
// the command, ends what is left of the group (a server a test started, still
// holding the output), stops tracking it and only then waits, so nothing in
// the group holds off the end of the output the wait reads to, and no pause
// signals the group's number once the wait has given it up. exited is called
// as the exit is seen.
func runDrivePreflight(cmd *exec.Cmd, exited func()) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	forget := driveTrack(cmd.Process.Pid)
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
	forget()
	return cmd.Wait()
}

// driveTrack is procgroup.Track, for a test to watch when a group is forgotten.
var driveTrack = procgroup.Track

// preflightClockTick is the most one look of a preflightClock counts.
const preflightClockTick = time.Minute

// The most a preflight's clock leaves out for one wait for a turn, and for all
// of a run's waits together. One: the longest a gate or the check directory
// lets a run wait by its own limit, and an hour for the looks around it. All:
// fourteen days, twenty-eight waits at twelve hours each. Past either, the time
// counts again, so a run that hangs after saying it waits, or goes on saying
// so, is still ended. Variables so a test can shorten them.
var (
	drivePreflightWaitCap  = landing.PreflightLongestWait + time.Hour
	drivePreflightWaitsCap = 14 * 24 * time.Hour
)

// preflightClock ends a lane's preflight once bound has been counted since its
// load gate let it through. A wait for a turn the preflight says it is in
// (turn) is not counted, up to waitCap for one and waitsCap for all. It counts
// by looks, no look more than preflightClockTick and a long gap between two
// not at all, so the time a drive stands paused, its preflight stopped with
// it, ends no run.
type preflightClock struct {
	bound, waitCap, waitsCap time.Duration
	end                      context.CancelFunc

	mu    sync.Mutex
	timer *time.Timer
	last  time.Time
	// spent is what has been counted, wait what has been left out of the
	// wait under way, and waited what has been left out in all.
	spent, wait, waited    time.Duration
	waiting, done, overran bool
}

// newPreflightClock is a clock that ends its preflight through end.
func newPreflightClock(end context.CancelFunc) *preflightClock {
	return &preflightClock{bound: drivePreflightBound, waitCap: drivePreflightWaitCap, waitsCap: drivePreflightWaitsCap, end: end}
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

// turn notes that the preflight says it waits for its turn, or no longer does.
func (c *preflightClock) turn(waiting bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.turnAt(time.Now(), waiting)
}

// turnAt counts the time up to now as it stood, then turns. A wait that goes
// on, said again, is the same wait.
func (c *preflightClock) turnAt(now time.Time, waiting bool) {
	if c.done || c.overran {
		return
	}
	if !c.last.IsZero() && c.count(now) <= 0 {
		// The bound is counted: nothing this line says puts the end off.
		c.overran = true
		c.end()
		return
	}
	if waiting && !c.waiting {
		c.wait = 0
	}
	c.waiting = waiting
	if c.timer != nil {
		c.timer.Reset(c.next())
	}
}

// leftOut reports whether the time now passing is left out of the bound.
func (c *preflightClock) leftOut() bool {
	return c.waiting && c.wait < c.waitCap && c.waited < c.waitsCap
}

// next is how long until the clock looks again.
func (c *preflightClock) next() time.Duration {
	if c.leftOut() {
		return min(c.waitCap-c.wait, c.waitsCap-c.waited, preflightClockTick)
	}
	return min(c.bound-c.spent, preflightClockTick)
}

// look ends the run once its bound is counted, and otherwise looks again.
func (c *preflightClock) look() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.done {
		return
	}
	if c.count(time.Now()) > 0 {
		c.timer.Reset(c.next())
		return
	}
	c.overran = true
	c.end()
}

// count adds the time run since the last look, to what is left out or to what
// is counted, and answers what is left of the bound.
func (c *preflightClock) count(now time.Time) time.Duration {
	// Looks come no more than a tick apart, so a gap of more than two is a
	// drive that stood stopped, its preflight with it: none of it is counted.
	ran := now.Sub(c.last)
	if ran > 2*preflightClockTick {
		ran = 0
	}
	ran = min(ran, preflightClockTick)
	if c.leftOut() {
		c.wait += ran
		c.waited += ran
	} else {
		c.spent += ran
	}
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
