package implement

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// A run-lowered load.preflights is for admission alone. A bound derived
// inversely from the count, the disk floor, a stage's -p (cmd/test-parallelism)
// and the race-gate shortcut, reads the person's own count, so lowering the
// count while runs admitted under the person's are still going never lowers
// the floor beneath them, gives them more of the machine, or lets a race stage
// open beside a live race run unlooked.

// TestARunLoweredCountKeepsThePersonsDiskFloor: with the person's three and a
// run value of one, the floor stays at three preflights' 12 GiB, read alone
// and at every look of a wait, where the run's one would give 8 GiB.
func TestARunLoweredCountKeepsThePersonsDiskFloor(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3}}`)
	putRunLimits(t, home, limitsBody(t, time.Now(), "load.preflights", "1"))
	if n, _, _, err := preflightSlots(noEnv, home); err != nil || n != 1 {
		t.Fatalf("preflightSlots = %d, %v; want the run's 1 for admission", n, err)
	}
	if got := diskFloorAt(noEnv, home); got != 12*gib {
		t.Fatalf("diskFloorAt = %s, want the person's three preflights' %s", bytesText(got), bytesText(12*gib))
	}

	var floors []uint64
	withReadDisk(t, func(_ string, floor uint64) DiskCheck {
		floors = append(floors, floor)
		return DiskCheck{Status: DiskOK, FloorBytes: floor, Volumes: []DiskVolume{}}
	})
	res, err := WaitLoad(waitReq(home, 51000, &fakeClock{now: waitT0}, poll{load: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if res.Slots != 1 || res.SlotsSource != SlotsRun {
		t.Errorf("the gate admitted by %d (%s), want the run's 1", res.Slots, res.SlotsSource)
	}
	if len(floors) == 0 || slices.ContainsFunc(floors, func(f uint64) bool { return f != 12*gib }) {
		t.Errorf("the gate judged the disk against %v, want the person's %s at every look", floors, bytesText(12*gib))
	}
}

// TestARunLoweredCountKeepsTheRaceGateLooking: the race gate opens at once
// only at the person's own one preflight at a time. Under the person's three
// lowered to one for the run, preflights admitted under three may be racing,
// so a race gate with a race run live still looks and stays shut.
func TestARunLoweredCountKeepsTheRaceGateLooking(t *testing.T) {
	home := t.TempDir()
	writeMachineConfig(t, home, `{"load": {"preflights": 3}}`)
	putRunLimits(t, home, limitsBody(t, time.Now(), "load.preflights", "1"))
	req := waitReq(home, 60000, &fakeClock{now: waitT0}, poll{load: 3, procs: []machineload.Proc{raceRun(70000, 1)}})
	req.Race = true
	req.Timeout = time.Minute
	res, err := WaitLoad(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != WaitTimedOut || !reflect.DeepEqual(res.Still, []string{WaitOnRaceRun}) {
		t.Fatalf("result = %+v, want the race gate still on [race-run], not open at once", res)
	}
}
