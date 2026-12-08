package loop

// lanestop.go is the person's stop of one run while the drive goes on (the 8
// Dec ruling on the live drive screen, its third point): `s` in a run's detail
// on the drive's board, confirmed. The stop is taken at the lane's next step,
// as a stop now is, so the agent in a call finishes that call and its receipt
// is recorded; the run is then halted in a stop's order, what the lane left
// saved aside and its reservation and claims released (haltRun), the lane left
// on its branch, and passed over for the rest of the drive, which goes on to
// its next issue. A later drive takes the run over as it takes over any run a
// person's stop halted.

import (
	"fmt"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// LaneStop holds the person's asks to stop one run each. The zero value holds
// none and is ready to use; it is safe for concurrent use.
type LaneStop struct {
	mu    sync.Mutex
	asked map[string]time.Time
}

// Ask asks the run runID to stop at its next step, at at. It reports false for
// an id that is no run's, or a run already asked.
func (s *LaneStop) Ask(runID string, at time.Time) bool {
	if s == nil || !ValidRunID(runID) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.asked[runID]; ok {
		return false
	}
	if s.asked == nil {
		s.asked = map[string]time.Time{}
	}
	s.asked[runID] = at
	return true
}

// take reports the ask to stop runID and its time, and forgets it.
func (s *LaneStop) take(runID string) (time.Time, bool) {
	if s == nil {
		return time.Time{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.asked[runID]
	delete(s.asked, runID)
	return at, ok
}

// laneStopSetBy is who a run stopped from the board was stopped by, as its
// record says.
const laneStopSetBy = "the person, from the drive's screen"

// stopLane takes the ask to stop runID made at at: the run is halted in a
// stop's order and passed over for the rest of the drive, and the run's end is
// said as a lane set aside, with what became of it. A halt that could not be
// applied keeps the run's reservation, said so, and the run is still passed
// over, so this drive does not step it again.
func (t *terminal) stopLane(runID string, at time.Time) {
	run, err := ReadState(t.repoRoot, runID)
	if err != nil {
		t.say("%s: the stop asked from the drive's screen could not read the run, so nothing of it was changed: %s", runID, err.Error())
		return
	}
	rec, err := haltRun(t.repoRoot, runID, runstop.Stop{SetBy: laneStopSetBy, SetAt: at}, t.o.Stages, t.o.Options)
	cause := "stopped from the drive's screen; its branch is kept and its reservation released"
	switch {
	case err != nil:
		said, _, _ := hostFreeErr(err)
		cause = "stopped from the drive's screen; the stop could not be applied, so its reservation is kept: " + said
		t.unstopped = append(t.unstopped, runID)
	case rec != nil && rec.HaltedAt == nil:
		cause = "stopped from the drive's screen; an agent is still in its call, so the next drive settles what it left"
	}
	t.passLane(run, &Refusal{Reason: "the person stopped it from the drive's screen", Remedy: "a later `abcd drain --drive` takes it over"})
	t.emit(DriveEvent{Kind: EventSetAside, Issue: run.Key, Run: runID, Cause: cause,
		Sentence: fmt.Sprintf("%s, run %s: %s", termsafe.Sanitize(run.Key), runID, cause)})
}
