package cli

// sweep_drive_end_test.go is the sweep at a drive's end (iss-2612111459412366).

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// TestADrivesEndSweepIsOneLineOfCounts: on 11 Dec the sweep at a drive's end
// printed one line of thousands of characters. At a drive's end the sweep this
// front door installs answers its counts and the command that lists the rows,
// and no row, while the sweep after a landing still names its rows.
func TestADrivesEndSweepIsOneLineOfCounts(t *testing.T) {
	t.Cleanup(installAutoSweep())
	repo, done := sweepFixture(t)
	repo.Write("AGENTS.md", managedMarker)
	line := loop.AutoSweepAtDriveEndForTest(context.Background(), repo.Root())
	if !strings.HasPrefix(line, "abcd swept on its own: ") || !strings.Contains(line, " removed or deleted, ") || !strings.HasSuffix(line, "; `abcd sweep` lists every row") ||
		strings.Contains(line, "[") {
		t.Fatalf("the drive's end sweep answered %q", line)
	}
	if _, err := os.Stat(done); !os.IsNotExist(err) {
		t.Fatalf("the drive's end sweep did not sweep: %v", err)
	}
}

// TestADrivesEndSweepOnABusyMachineIsSkippedAndSaid: on a machine too busy for
// the sweep's reads to prove anything, the drive's end runs no sweep and says
// so in one line; a landing's sweep is not judged by the load.
func TestADrivesEndSweepOnABusyMachineIsSkippedAndSaid(t *testing.T) {
	t.Cleanup(installAutoSweep())
	was := sweepTooBusy
	t.Cleanup(func() { sweepTooBusy = was })
	sweepTooBusy = func(context.Context) string {
		return "the machine is too busy to prove anything (load 40.0 on 8 cores)"
	}
	repo, done := sweepFixture(t)
	repo.Write("AGENTS.md", managedMarker)
	line := loop.AutoSweepAtDriveEndForTest(context.Background(), repo.Root())
	if line != "abcd did not sweep at the drive's end: the machine is too busy to prove anything (load 40.0 on 8 cores); `abcd sweep` judges every row once it is quieter" {
		t.Fatalf("the busy drive's end answered %q", line)
	}
	if _, err := os.Stat(done); err != nil {
		t.Fatalf("a skipped sweep removed the worktree: %v", err)
	}
	if line := loop.AutoSweepForTest(context.Background(), repo.Root()); !strings.HasPrefix(line, "abcd swept on its own: ") {
		t.Fatalf("a landing's sweep was judged by the load: %q", line)
	}
}

// TestTheSweepIsTooBusyAtTheLoadGatesWaitLimit: a reading at or over the load
// the gate's waiter opens below is too busy, and says the load, the cores and
// the limit; one under it, or one with no load read, is not.
func TestTheSweepIsTooBusyAtTheLoadGatesWaitLimit(t *testing.T) {
	if got := tooBusyToSweep(machineload.Snapshot{Load1: 16, HasLoad: true, Cores: 8}, 16); got != "the machine is too busy to prove anything (load 16.0 on 8 cores, at or over the 16 the load gate waits below)" {
		t.Fatalf("at the limit: %q", got)
	}
	for _, snap := range []machineload.Snapshot{{Load1: 15.9, HasLoad: true, Cores: 8}, {Load1: 99, Cores: 8}} {
		if got := tooBusyToSweep(snap, 16); got != "" {
			t.Fatalf("%+v reads as too busy: %q", snap, got)
		}
	}
}
