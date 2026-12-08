package cli

// drain_drive_cap_test.go is the plan's cap line beside a drain in progress with a
// cap of its own (iss-2612071552396111).

import (
	"strings"
	"testing"
	"time"
)

// TestThePlanSaysTheCapOfTheDrainInProgress: with no --max the drive has no cap of
// its own, but the drain in progress keeps the cap it began with, so the plan's cap
// line says how many of its lanes are left, and that the drive begins the next drain
// itself after it, rather than a bare none above a drain line naming a cap.
func TestThePlanSaysTheCapOfTheDrainInProgress(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	now := time.Now().UTC().Truncate(time.Second)
	writeDriveDrain(t, w.repo, drainWithLanes(now.Add(-time.Hour), now, 3, 5))
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	logged := driveLogText(t, w.repo)
	for _, want := range []string{"cap:      none of the drive's own: the drain in progress keeps its cap of 5 lanes, 2 of them left, then the drive begins each next drain itself",
		"a cap of 5 lanes"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the plan does not say %q:\n%s", want, logged)
		}
	}
	if strings.Contains(logged, "cap:      none: the drive opens lanes until its end time") {
		t.Fatalf("the cap line contradicts the drain line:\n%s", logged)
	}
}
