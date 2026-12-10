package cli

// drain_drive_pin_test.go is the drive's pin of the dogfood build it runs from
// (iss-2612091906228672).

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestADrivePinsTheBuildItRunsFromUntilItEnds: a drive started from a dogfood
// build stopped at its next stage once the builder of a newer reviewed tip
// pruned that build. The drive pins its own binary at its start, for its own
// process, says so when the pin fails, and releases it as it ends, a start
// refused before anything runs included.
func TestADrivePinsTheBuildItRunsFromUntilItEnds(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	t.Setenv("CLAUDECODE", "1")
	var calls int
	var gotHome, gotBin string
	var gotPID int
	released := 0
	was := drivePinBuild
	t.Cleanup(func() { drivePinBuild = was })
	drivePinBuild = func(home, bin string, pid int) (func(), string) {
		calls++
		gotHome, gotBin, gotPID = home, bin, pid
		return func() { released++ }, "abcd dogfood: the pin note under test"
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code == 0 {
		t.Fatalf("premise: a drive inside an agent's session is refused; stderr %s", errb.String())
	}
	if calls != 1 || gotHome != w.home || gotBin != runner.SelfBinary() || gotPID != os.Getpid() {
		t.Fatalf("pin calls = %d (home %q, bin %q, pid %d), want one for this process's own binary under %q",
			calls, gotHome, gotBin, gotPID, w.home)
	}
	if released != 1 {
		t.Fatalf("the pin was released %d times as the drive ended, want once", released)
	}
	if !strings.Contains(errb.String(), "the pin note under test") {
		t.Fatalf("a pin that failed is not said: %s", errb.String())
	}
}
