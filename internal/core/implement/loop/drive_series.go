package loop

import "fmt"

// driveSeries is a drive's count of the lanes it opens across the drains it
// begins (spc-2611251810508418 step 4). The cap is the drive's, never a
// drain's: a drain the drive begins has no cap of its own, and the drive ends
// once the lanes it has opened reach maxLanes. With maxLanes zero the drive
// has no cap and no count ends it; only its end time does.
//
// opened starts at the count a re-execution passed on (zero at a typed start),
// so a drive that replaces its own process goes on counting rather than
// beginning again. drain is the drain of this drive the loop is working,
// counted from one.
type driveSeries struct {
	maxLanes int
	opened   int
	drain    int
}

// newDriveSeries is the series of a drive with the lane cap maxLanes (zero
// for none) that has opened opened lanes so far. A negative figure is read as
// zero: neither can come from a start, and neither may raise the cap or lower
// the count below what a start gave.
func newDriveSeries(maxLanes, opened int) driveSeries {
	return driveSeries{maxLanes: max(maxLanes, 0), opened: max(opened, 0), drain: 1}
}

// count counts the lane res opened, if it opened one, and reports whether it
// did. A move opens a lane when it started a run and left a lane in progress
// (res.Start and res.Lane both set); every other move, a judgement asked or a
// lane advanced, counts nothing.
func (s *driveSeries) count(res DrainResult) bool {
	if res.Start == nil || res.Lane == nil {
		return false
	}
	s.opened++
	return true
}

// capReached reports whether the drive has opened as many lanes as its cap
// allows. A drive with no cap never reaches one.
func (s driveSeries) capReached() bool {
	return s.maxLanes > 0 && s.opened >= s.maxLanes
}

// nextDrain records that the drive begins its next drain, which takes the
// next number. It is kept apart from the line, so a drive that begins a drain
// can say so later, or not at all (step 5 says nothing for a drain that found
// nothing).
func (s *driveSeries) nextDrain() { s.drain++ }

// beganLine is the one line the drive says for the drain it is working, after
// ended left the one before it ended: "began drain <n> of this drive: the
// last opened <k> lanes and ended at its cap". k is every lane the ended
// drain opened, as its move read them, which includes the lanes an earlier
// start opened in a drain this drive took over.
func (s driveSeries) beganLine(ended DrainResult) string {
	k := len(ended.Lanes)
	return fmt.Sprintf("began drain %d of this drive: the last opened %d %s and %s",
		s.drain, k, plural(k, "lane", "lanes"), drainEndedWords(ended.Stopped))
}

// drainEndedWords is why a drain ended, in the words the drive's line uses.
// Only the stops the loop writes are named; any other value says only that
// the drain ended, so no text a state file carries reaches the line.
func drainEndedWords(stopped string) string {
	switch stopped {
	case DrainStoppedCap:
		return "ended at its cap"
	case DrainStoppedOutage:
		return "ended on an outage"
	case DrainStoppedOrigin:
		return "ended waiting on origin"
	case DrainStoppedEmpty:
		return "ended with nothing eligible"
	}
	return "ended"
}
