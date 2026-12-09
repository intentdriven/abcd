//go:build unix

package loop

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
)

// TestAStopOfOneRunHaltsItAndTheDriveGoesOn: a stop of the lane in hand asked
// from the drive's screen while its implementer is in its call is taken at the
// lane's next step. The call finishes, the run is halted with its lane left on
// its branch and its reservation released, it is passed over and said as set
// aside, and the drive goes on: it ends on its own, not on a stop.
func TestAStopOfOneRunHaltsItAndTheDriveGoesOn(t *testing.T) {
	w := newTerminalWorld(t, "shape", "slow")
	w.realWorktree()
	o := w.options(t)
	o.LaneStop = &LaneStop{}
	asked := make(chan string, 1)
	go func() {
		defer close(asked)
		for range 4000 {
			if w.launches(t) >= 2 {
				if st, _, err := readDrain(w.repo.Root()); err == nil && len(st.Lanes) > 0 {
					id := st.Lanes[0].RunID
					if o.LaneStop.Ask(id, time.Now().UTC()) {
						asked <- id
					}
					return
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	res, err := RunTerminal(context.Background(), w.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	runID := <-asked
	if runID == "" {
		t.Fatalf("no lane was open to stop:\n%s", strings.Join(w.lines, "\n"))
	}
	if res.Ended == TerminalStopped || res.Ended == TerminalKilled {
		t.Fatalf("the drive ended on the stop of one run: %+v\n%s", res, strings.Join(w.lines, "\n"))
	}
	run, err := ReadState(w.repo.Root(), runID)
	if err != nil {
		t.Fatal(err)
	}
	l := run.Lanes[0]
	if len(l.Receipts) < 1 || l.HandBack != nil || l.Stage == StageDone {
		t.Fatalf("the call finished and the lane stays on its branch: %+v", l)
	}
	if r := reservationOf(t, w.repo.Root(), run.Key, w.clock.t); r.State != claim.StateReleased {
		t.Fatalf("the stopped run's reservation is released: %+v", r)
	}
	if !slices.ContainsFunc(res.PassedLanes, func(p PassedLane) bool { return p.Run == runID }) {
		t.Fatalf("the stopped run is not passed over: %+v", res.PassedLanes)
	}
	if !slices.ContainsFunc(w.lines, func(l string) bool { return strings.Contains(l, runID+": stopped from the drive's screen") }) {
		t.Fatalf("the stop is not said:\n%s", strings.Join(w.lines, "\n"))
	}
}

// TestALaneStopTakesEachAskOnce: an ask is held until taken, once; an id that
// is no run's, or a run already asked, is refused.
func TestALaneStopTakesEachAskOnce(t *testing.T) {
	var s LaneStop
	id := "run-2612080800000006"
	if s.Ask("not a run", time.Now()) {
		t.Fatal("an id that is no run's was taken")
	}
	if !s.Ask(id, time.Now()) || s.Ask(id, time.Now()) {
		t.Fatal("the first ask was refused, or a second taken")
	}
	if _, ok := s.take(id); !ok {
		t.Fatal("the ask was not taken")
	}
	if _, ok := s.take(id); ok {
		t.Fatal("the ask was taken twice")
	}
	var none *LaneStop
	if none.Ask(id, time.Now()) {
		t.Fatal("a nil stop took an ask")
	}
}

// TestALogOnlyLineIsQuietOnADrive: a line for the log alone (the
// fast-forward's, a lease's let-go) comes to a drive as a quiet note, which no
// screen shows; a run handed no Event says it as before.
func TestALogOnlyLineIsQuietOnADrive(t *testing.T) {
	var got []DriveEvent
	tm := newTerminal(t.TempDir(), TerminalOptions{Event: func(e DriveEvent) { got = append(got, e) }})
	tm.sayToLog("fast-forwarded this checkout to %s", "abc")
	if len(got) != 1 || got[0].Kind != EventNote || !got[0].Quiet || got[0].Sentence != "fast-forwarded this checkout to abc" {
		t.Fatalf("the line came as %+v", got)
	}
	var said []string
	tm = newTerminal(t.TempDir(), TerminalOptions{Say: func(s string) { said = append(said, s) }})
	tm.sayToLog("fast-forwarded this checkout to %s", "abc")
	if len(said) != 1 {
		t.Fatalf("with no Event the line is not said: %q", said)
	}
}
