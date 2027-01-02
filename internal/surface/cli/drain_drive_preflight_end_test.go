package cli

// drain_drive_preflight_end_test.go is iss-2612222354166763: a lane's
// preflight that leaves a process holding its output, or never ends, must not
// hold the drive. Every process a stand-in starts ends by itself after thirty
// seconds and as soon as its release file appears, which each test writes.

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// holder is a stand-in's process that keeps the output it was started with
// open: ranOut appears only if it ended by itself, so its absence once the
// drive's preflight has returned says the drive did not wait it out.
type holder struct{ release, ranOut string }

func newHolder(t *testing.T) holder {
	t.Helper()
	dir := t.TempDir()
	h := holder{release: filepath.Join(dir, "release"), ranOut: filepath.Join(dir, "ran-out")}
	t.Cleanup(func() { h.end(t) })
	return h
}

// loop is the shell command the holder runs.
func (h holder) loop() string {
	return "( i=0; while [ ! -f '" + h.release + "' ] && [ $i -lt 300 ]; do /bin/sleep 0.1; i=$((i+1)); done; " +
		"[ -f '" + h.release + "' ] || : > '" + h.ranOut + "' )"
}

func (h holder) end(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(h.release, nil, 0o600); err != nil {
		t.Error(err)
	}
}

func (h holder) waitedOut() bool {
	_, err := os.Stat(h.ranOut)
	return err == nil
}

// preflightThrough runs drivePreflight with shell running script as the
// preflight program, and returns its error and what the drive said.
func preflightThrough(t *testing.T, ctx context.Context, shell, script string, log io.Writer) (string, error) {
	t.Helper()
	was := drivePreflightProgram
	t.Cleanup(func() { drivePreflightProgram = was })
	drivePreflightProgram = func() (string, []string, error) { return shell, []string{"-c", script}, nil }
	w := newDriveWorld(t)
	p, err := runner.DriveProfile(w.home, "")
	if err != nil {
		t.Fatal(err)
	}
	p.Repo = w.repo
	if _, err := runner.WriteWallSettings(p, runner.SelfBinary()); err != nil {
		t.Fatal(err)
	}
	var said strings.Builder
	err = drivePreflight(&lockedWriter{w: &said}, p, t.TempDir(), takenDriveTools(p))(ctx, t.TempDir(), "", log)
	return said.String(), err
}

// shortPreflightWaits shortens the two waits a drive's preflight is bounded by
// for the test's length.
func shortPreflightWaits(t *testing.T, bound, delay time.Duration) {
	t.Helper()
	wasBound, wasDelay := drivePreflightBound, drivePreflightWaitDelay
	t.Cleanup(func() { drivePreflightBound, drivePreflightWaitDelay = wasBound, wasDelay })
	drivePreflightBound, drivePreflightWaitDelay = bound, delay
}

const standInGateOpen = "echo 'load gate open without waiting: a stand-in'; "

// shortPreflightWaitCaps shortens the most a preflight's clock leaves out, of
// one wait and of all, for the test's length.
func shortPreflightWaitCaps(t *testing.T, one, all time.Duration) {
	t.Helper()
	wasOne, wasAll := drivePreflightWaitCap, drivePreflightWaitsCap
	t.Cleanup(func() { drivePreflightWaitCap, drivePreflightWaitsCap = wasOne, wasAll })
	drivePreflightWaitCap, drivePreflightWaitsCap = one, all
}

// TestAPreflightThatLeavesAProcessHoldingItsOutputEnds: a process the
// preflight left in its group is ended with it, whatever the preflight's exit,
// and the exit is read as it was.
func TestAPreflightThatLeavesAProcessHoldingItsOutputEnds(t *testing.T) {
	for name, exit := range map[string]string{"passed": "0", "failed": "2"} {
		t.Run(name, func(t *testing.T) {
			h := newHolder(t)

			_, err := preflightThrough(t, context.Background(), "/bin/sh", h.loop()+" & exit "+exit, nil)

			if h.waitedOut() {
				t.Fatal("the drive waited for the process the preflight left to end by itself")
			}
			var ran *loop.PreflightRunFailed
			if exit == "0" && err != nil {
				t.Fatalf("a preflight that passed: %v", err)
			}
			if exit == "2" && !errors.As(err, &ran) {
				t.Fatalf("a preflight that failed is a failed run: %#v", err)
			}
		})
	}
}

// TestAProcessThatLeftThePreflightsGroupIsNotWaitedOn: a process in a group of
// its own (a job shell's background job) is not the drive's to end, and holds
// the output only until the wait delay. The preflight that exited 0 passed,
// and the drive says a process still held the output.
func TestAProcessThatLeftThePreflightsGroupIsNotWaitedOn(t *testing.T) {
	shortPreflightWaits(t, time.Hour, time.Second)
	h := newHolder(t)

	said, err := preflightThrough(t, context.Background(), "/bin/bash", "set -m; "+h.loop()+" & exit 0", nil)

	if h.waitedOut() {
		t.Fatal("the drive waited for the process that left the preflight's group to end by itself")
	}
	if err != nil {
		t.Fatalf("a preflight that passed: %v", err)
	}
	if !strings.Contains(said, "still held its output") {
		t.Fatalf("the drive says nothing of the process that held the output:\n%s", said)
	}
}

// TestAStopEndsAPreflightWhoseOutputIsStillHeld: a stop that arrives after the
// preflight exited, with its output still held, ends the wait.
func TestAStopEndsAPreflightWhoseOutputIsStillHeld(t *testing.T) {
	shortPreflightWaits(t, time.Hour, time.Second)
	h := newHolder(t)
	exiting := filepath.Join(t.TempDir(), "exiting")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		testtiming.Await(t, 10*time.Millisecond, func() bool {
			_, err := os.Stat(exiting)
			return err == nil
		})
		cancel()
	}()

	_, _ = preflightThrough(t, ctx, "/bin/bash", "set -m; "+h.loop()+" & : > '"+exiting+"'; exit 0", nil)
	<-stopped

	if h.waitedOut() {
		t.Fatal("a stopped drive waited for the process holding the output to end by itself")
	}
}

// TestAPreflightThatNeverEndsIsEndedAtItsBound: a preflight still running the
// bound after its gate let it through is ended, and is neither a pass nor a
// failed run a fix round would open on.
func TestAPreflightThatNeverEndsIsEndedAtItsBound(t *testing.T) {
	shortPreflightWaits(t, 200*time.Millisecond, time.Second)
	h := newHolder(t)

	_, err := preflightThrough(t, context.Background(), "/bin/sh", standInGateOpen+h.loop()+"; exit 0", nil)

	if h.waitedOut() {
		t.Fatal("the drive waited for the preflight to end by itself")
	}
	var over *loop.PreflightOverran
	var ran *loop.PreflightRunFailed
	if !errors.As(err, &over) || errors.As(err, &ran) || over.Bound != 200*time.Millisecond {
		t.Fatalf("a preflight that never ends: %#v", err)
	}
}

// TestAPreflightsBoundDoesNotCountTheTimeADriveStoodPaused: a pause stops the
// preflight with the drive, so the look that follows it counts none of the
// hours between, even with less than a tick of the bound left.
func TestAPreflightsBoundDoesNotCountTheTimeADriveStoodPaused(t *testing.T) {
	began := time.Now()
	c := &preflightClock{bound: time.Minute, last: began}

	if left := c.count(began.Add(9 * time.Hour)); left != time.Minute {
		t.Fatalf("left after a pause of nine hours: %v, want 1m", left)
	}
	// A look a tick after the one before is the preflight running.
	if left := c.count(began.Add(9*time.Hour + preflightClockTick)); left != 0 {
		t.Fatalf("left after a tick of running: %v, want 0", left)
	}
}

// TestAPreflightAtItsBoundIsEndedByNoLine: a line saying a wait begins, read
// as the last of the bound is counted, does not put the end off.
func TestAPreflightAtItsBoundIsEndedByNoLine(t *testing.T) {
	at := time.Now()
	ended := false
	c := &preflightClock{bound: time.Minute, waitCap: time.Hour, waitsCap: time.Hour, last: at, end: func() { ended = true }}

	c.turnAt(at.Add(time.Minute), true)

	if !ended || !c.overran {
		t.Fatalf("a wait said with nothing left of the bound: ended %v, overran %v", ended, c.overran)
	}
}

// TestAPreflightWaitingItsTurnPastTheBoundIsNotEnded: a preflight queued
// inside its run, after its load gate let it through, waits longer than the
// bound and then passes: the wait is not counted. Each kind of wait the drive
// tells apart has its own lines.
func TestAPreflightWaitingItsTurnPastTheBoundIsNotEnded(t *testing.T) {
	for name, wait := range map[string]struct{ begins, ends string }{
		"at a later gate":         {"waiting for capacity: a stand-in", "race gate open after 4s: a stand-in"},
		"for the check directory": {"check-tests: waiting for another check of a stand-in", "check-tests: no longer waiting for the check directory"},
	} {
		t.Run(name, func(t *testing.T) {
			shortPreflightWaits(t, 2*time.Second, time.Second)

			// One write says the gate let it through and that it waits, so no
			// time is counted between the two however slow the machine.
			_, err := preflightThrough(t, context.Background(), "/bin/sh",
				"printf '%s\\n' 'load gate open without waiting: a stand-in' '"+wait.begins+"'; /bin/sleep 3; "+
					"echo '"+wait.ends+"'; exit 0", nil)

			if err != nil {
				t.Fatalf("a preflight that waited its turn and then passed: %v", err)
			}
		})
	}
}

// TestAPreflightsClockLeavesAWaitOutUpToItsCaps: a wait for a turn is not
// counted, up to the most one wait is left out for and the most all are. A
// line that says the wait again begins no new one, so a run that hangs after
// saying it waits, or goes on saying so, is still ended.
func TestAPreflightsClockLeavesAWaitOutUpToItsCaps(t *testing.T) {
	at := time.Now()
	c := &preflightClock{bound: time.Hour, waitCap: 3 * time.Minute, waitsCap: 5 * time.Minute, last: at}
	pass := func(minutes int, left time.Duration, what string) {
		t.Helper()
		var got time.Duration
		for range minutes {
			at = at.Add(time.Minute)
			got = c.count(at)
		}
		if got != left {
			t.Fatalf("%s: %v left, want %v", what, got, left)
		}
	}
	pass(1, 59*time.Minute, "running")
	c.turnAt(at, true)
	pass(3, 59*time.Minute, "a wait is left out")
	pass(1, 58*time.Minute, "past the most one wait is left out for")
	c.turnAt(at, true)
	pass(1, 57*time.Minute, "the same wait said again")
	c.turnAt(at, false)
	pass(1, 56*time.Minute, "running again")
	c.turnAt(at, true)
	pass(2, 56*time.Minute, "a new wait is left out")
	pass(1, 55*time.Minute, "past the most all waits are left out for")
	if c.waited != 5*time.Minute {
		t.Fatalf("left out in all: %v, want 5m", c.waited)
	}
}

// TestAPreflightThatHangsAfterSayingItWaitsIsEnded: the wait is left out only
// so long, and what was left out is said.
func TestAPreflightThatHangsAfterSayingItWaitsIsEnded(t *testing.T) {
	shortPreflightWaits(t, 200*time.Millisecond, time.Second)
	shortPreflightWaitCaps(t, time.Second, time.Hour)
	h := newHolder(t)

	_, err := preflightThrough(t, context.Background(), "/bin/sh",
		"printf '%s\\n' 'load gate open without waiting: a stand-in' 'waiting for capacity: a stand-in'; "+h.loop()+"; exit 0", nil)

	if h.waitedOut() {
		t.Fatal("the drive waited for the preflight to end by itself")
	}
	var over *loop.PreflightOverran
	if !errors.As(err, &over) || over.Waited <= 0 {
		t.Fatalf("a preflight that hangs after saying it waits: %#v", err)
	}
}

// TestAPreflightsGroupIsForgottenBeforeItsNumberIsGivenUp: once what was left
// of the group is ended, no pause signals its number, which the wait that reads
// the rest of the output gives up (reaps) while it still reads.
func TestAPreflightsGroupIsForgottenBeforeItsNumberIsGivenUp(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "exit 0")
	procgroup.Lead(cmd)
	was := driveTrack
	t.Cleanup(func() { driveTrack = was })
	forgotten, reaped := false, false
	driveTrack = func(pid int) func() {
		forget := was(pid)
		return func() {
			if !forgotten {
				forgotten, reaped = true, cmd.ProcessState != nil
			}
			forget()
		}
	}

	if err := runDrivePreflight(cmd, func() {}); err != nil {
		t.Fatal(err)
	}

	if !forgotten || reaped {
		t.Fatalf("forgotten %v, after the command was reaped %v", forgotten, reaped)
	}
}

// TestAPreflightsBoundCountsFromItsGateOpening: the wait at the load gate is
// the gate's own to bound, so a preflight queued there longer than the run's
// bound is not ended.
func TestAPreflightsBoundCountsFromItsGateOpening(t *testing.T) {
	shortPreflightWaits(t, 3*time.Second, time.Second)

	_, err := preflightThrough(t, context.Background(), "/bin/sh",
		"echo 'waiting for capacity: a stand-in'; /bin/sleep 4; "+standInGateOpen+"exit 0", nil)

	if err != nil {
		t.Fatalf("a preflight that waited at the gate and then passed: %v", err)
	}
}
