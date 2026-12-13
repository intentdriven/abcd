package cli

// drain_drive_stopstart_test.go holds a drive the person stopped while it was
// still starting (iss-2612131550010961): it ends stopped, never refused, and
// while the stop waits on the step in hand, the notice names that step.

import (
	"context"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// stopTwice is the person's two interrupts where no key is read: the first
// asks the stop after the lane, the second stops the drive now. It waits for
// the stop to take effect, once its notice is said.
func stopTwice(s *driveSignals, o loop.TerminalOptions) {
	s.signal(syscall.SIGINT)
	s.signal(syscall.SIGINT)
	<-o.Stop
}

// TestAStartStoppedNowIsNotReportedAsRefused: a start the loop refuses once
// the person stopped the drive now (the second interrupt reached the git the
// start ran) ends as the stop, with the stop's exit, and says nothing of the
// refusal. Watched failing: the refusal printed after the stop, exit 2.
func TestAStartStoppedNowIsNotReportedAsRefused(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		stopTwice(sig, o)
		return loop.TerminalResult{}, &loop.Refusal{Stage: "drain",
			Reason: "the drive cannot start: it could not ask origin for its default branch's tip: git ls-remote: signal: interrupt",
			Remedy: "settle what git reports when it asks origin for its default branch, then start the drive again; nothing was made"}
	}
	var out, errb strings.Builder
	code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
	said := out.String() + errb.String()
	if code != driveKilledExit {
		t.Fatalf("a start stopped now exits %d, want %d:\n%s", code, driveKilledExit, said)
	}
	for _, refused := range []string{"cannot start", "settle what git reports"} {
		if strings.Contains(said, refused) {
			t.Errorf("the stopped start says it was refused (%q):\n%s", refused, said)
		}
	}
	if !strings.Contains(said, "ended: stopped") {
		t.Errorf("the stopped start does not end stopped:\n%s", said)
	}
}

// TestAStopNamesTheStepTheDriveFinishes: a stop now while the loop works on a
// step says the drive stops once it finishes that step, naming it, and how to
// quit now. Watched failing: the notice said only that the drive was stopping.
func TestAStopNamesTheStepTheDriveFinishes(t *testing.T) {
	pinDriveStopClock(t)
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		o.State(loop.DriveState{State: loop.DriveWorking, On: "the drive's start"})
		stopTwice(s, o)
		return loop.TerminalResult{Ended: loop.TerminalStopped}
	})
	if code != driveKilledExit {
		t.Fatalf("exit %d, want %d:\n%s", code, driveKilledExit, said)
	}
	if !strings.Contains(said, driveLine+"stopping once it finishes the drive's start") || !strings.Contains(said, driveStopQuit) {
		t.Fatalf("the stop does not name the step it waits on:\n%s", said)
	}
}
