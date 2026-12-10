package loop

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
)

// TestALaneAWallEndedIsTakenUpByTheNextStart: a drive whose check before a stage stops
// holding (a part of the machine's configuration the drive holds, edited while it ran:
// iss-2612092119094959) ends with its lane in progress, the run and its branch kept,
// the reservation let go with the drive's mark and the command that carries the drive on
// named; the next start takes the lane up again and drives it to its end.
func TestALaneAWallEndedIsTakenUpByTheNextStart(t *testing.T) {
	w := newTerminalWorld(t)
	w.realWorktree()
	edited := false
	claimHoldAtLand(w, func() { edited = true })
	claimProcs(t, claimShell, claimFirst, claimLogin, claimShell, claimFirst)
	home, _ := stopWorld(t, false)
	why := "runner.claude.model in " + abcdhome.Display("config.json") + " changed while the drive ran"
	res, err := claimStartWith(t, w, home, func(o *TerminalOptions) {
		o.BeforeStage = func() error {
			if edited {
				return errors.New(why)
			}
			return nil
		}
	})
	if err != nil {
		t.Fatalf("%v\n%s", err, w.said())
	}
	if res.Ended != TerminalWall || !strings.Contains(res.Why, why) || res.Run == "" {
		t.Fatalf("premise: the drive ends on the wall, naming the key, with its lane in hand: %+v\n%s", res, w.said())
	}
	if res.Resume == "" {
		t.Fatalf("the end names no command that carries the drive on: %+v\n%s", res, w.said())
	}
	run, err := ReadState(w.repo.Root(), res.Run)
	if err != nil {
		t.Fatal(err)
	}
	if run.Complete() || !letGoByDrive(run) {
		t.Fatalf("the lane is not left in progress with the drive's mark: %+v", run.Record)
	}
	if r := reservationOf(t, w.repo.Root(), run.Key, w.clock.t); r.State != claim.StateReleased {
		t.Fatalf("premise: the drive's end let the reservation go: %+v", r)
	}
	claimNextStart(t)
	claimStart(t, w, home)
	if !tookUpLine(w, run.RunID) {
		t.Fatalf("the next start does not take the lane up:\n%s", w.said())
	}
	if after, err := ReadState(w.repo.Root(), run.RunID); err != nil || !after.Complete() {
		t.Fatalf("the lane the next start took up is not driven to its end: %v\n%s", err, w.said())
	}
}
