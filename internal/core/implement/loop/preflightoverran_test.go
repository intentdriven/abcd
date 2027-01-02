package loop

// preflightoverran_test.go is the second part of iss-2612222354166763: a
// preflight the drive ended because it never ended.

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

// TestAPreflightTheDriveEndedAtItsBoundHandsTheLaneBackAtOnce: it is not run
// again, opens no fix round and is no pass.
func TestAPreflightTheDriveEndedAtItsBoundHandsTheLaneBackAtOnce(t *testing.T) {
	ownCheckoutHome(t)
	w := newTerminalWorld(t)
	w.noReceipt = true
	o := oneLane(t, w)
	runs := 0
	o.Preflight = func(context.Context, string, string, io.Writer) error {
		runs++
		return &PreflightOverran{Bound: 6 * time.Hour, Waited: 3*time.Hour + 25*time.Minute, Err: context.DeadlineExceeded}
	}

	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	said := strings.Join(w.lines, "\n") + "\n" + res.Why
	if err != nil {
		t.Fatalf("%v\n%s", err, said)
	}
	_, lane, st := diskLane(t, w)
	if len(st.HandBacks) != 1 || st.HandBacks[0].Kind != HandBackStuck || lane.Refused == nil {
		t.Fatalf("the lane is handed back as stuck: %+v\n%s", st.HandBacks, said)
	}
	if runs != 1 || lane.Refused.Count != 1 || len(lane.Syncs) != 0 {
		t.Fatalf("handed back at once, with no fix round: %d run(s), %+v, %+v", runs, lane.Refused, lane.Syncs)
	}
	for _, want := range []string{"in a way that cannot change", "still running there past its bound", "no pass",
		"once 6h0m0s had been counted", "3h25m0s of waiting its turn"} {
		if !strings.Contains(st.HandBacks[0].Reason, want) {
			t.Fatalf("the hand-back says %q: %q", want, st.HandBacks[0].Reason)
		}
	}
}
