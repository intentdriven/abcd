package cli

// update_drives_test.go is `abcd update` naming the drives still on the version
// it replaced (iss-2612111527027414).

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/update"
)

// shippedDriveRecordRunning is driveRecordRunning as the binary ships it, kept
// before TestMain stands a no-op in.
var shippedDriveRecordRunning func(string, string, string) func()

// TestAnUpdateNamesEachDriveStillOnTheVersionItReplaced: after a swap, the
// receipt names every drive running from a copy of the file it replaced, with
// its checkout and the command that starts it again, and refuses nothing.
func TestAnUpdateNamesEachDriveStillOnTheVersionItReplaced(t *testing.T) {
	var out strings.Builder
	renderUpdateResult(&out, false, updateResult{
		Report: update.Report{Action: update.ActionSwapped, NewVersion: "v0.18.4", OldVersion: "v0.18.3"},
		Drives: []runner.RunningDrive{{PID: 4242, Checkout: "/work/shop", Resume: "abcd drain --drive --until 2026-12-14T15:50:27Z"}},
	})
	// The receipt wraps its grey lines; the words are read across the wrap.
	got := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{"Updated to v0.18.4", "/work/shop", "4242", "still runs the version this replaced", "abcd drain --drive --until 2026-12-14T15:50:27Z"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the receipt does not name %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Refused") {
		t.Fatalf("a running drive refused the update:\n%s", got)
	}
}

// TestADriveIsOnTheRecordOfRunningDrivesWhileItRuns: while its loop runs, a
// drive is named for the file it started from, and once it ends it is not.
func TestADriveIsOnTheRecordOfRunningDrivesWhileItRuns(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	was := driveRecordRunning
	t.Cleanup(func() { driveRecordRunning = was })
	driveRecordRunning = shippedDriveRecordRunning
	started := runner.SelfStarted()
	var during []runner.RunningDrive
	driveTerminal = func(context.Context, string, loop.TerminalOptions) (loop.TerminalResult, error) {
		during = runner.RunningDrivesFrom(w.home, started)
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("the drive exits %d:\n%s%s", code, out.String(), errb.String())
	}
	if len(during) != 1 || during[0].PID != os.Getpid() || !strings.Contains(during[0].Resume, "abcd drain --drive") {
		t.Fatalf("while it ran the drive was recorded as %+v", during)
	}
	if after := runner.RunningDrivesFrom(w.home, started); len(after) != 0 {
		t.Fatalf("a drive that ended is still recorded: %+v", after)
	}
}
