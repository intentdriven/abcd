package loop

import (
	"strings"
	"testing"
)

// openedMove is a move that opened a lane; advancedMove one that moved a
// lane already open, and judgedMove one that asked a judgement.
func openedMove(issue string) DrainResult {
	return DrainResult{Start: &StartResult{}, Lane: &DrainLane{Issue: issue}}
}

func advancedMove(issue string) DrainResult { return DrainResult{Lane: &DrainLane{Issue: issue}} }

func judgedMove() DrainResult {
	return DrainResult{Judging: &DrainJudging{Issue: "iss-2611270000000009"}}
}

// TestTheCountGoesOnAcrossDrainsAndEndsAtTheCap: a drive with a cap of three
// counts the lanes its moves open, and only those, across the drains it
// begins, says which drain it began and what the last did, and reaches its cap
// at the third lane, the second drain's first. A drive resumed with a count
// goes on from it.
func TestTheCountGoesOnAcrossDrainsAndEndsAtTheCap(t *testing.T) {
	s := newDriveSeries(3, 0)
	for i, m := range []DrainResult{openedMove("iss-1"), advancedMove("iss-1"), judgedMove(), openedMove("iss-2")} {
		s.count(m)
		if s.capReached() {
			t.Fatalf("move %d reached the cap with %d lanes opened", i, s.opened)
		}
	}
	if s.opened != 2 {
		t.Fatalf("opened = %d after two lanes, a lane advanced and a judgement, want 2", s.opened)
	}
	ended := DrainResult{Stopped: DrainStoppedCap, Lanes: []DrainLane{{Issue: "iss-1"}, {Issue: "iss-2"}}}
	if got, want := s.beganLine(ended), "began drain 1 of this drive: the last opened 2 lanes and ended at its cap"; got != want {
		t.Errorf("beganLine before nextDrain = %q, want %q", got, want)
	}
	s.nextDrain()
	if got, want := s.beganLine(ended), "began drain 2 of this drive: the last opened 2 lanes and ended at its cap"; got != want {
		t.Errorf("beganLine = %q, want %q", got, want)
	}
	if again := s.beganLine(ended); !strings.HasPrefix(again, "began drain 2 ") {
		t.Errorf("saying the line again numbers another drain: %q", again)
	}
	if !s.count(openedMove("iss-3")) {
		t.Fatal("a move that opened a lane is not counted")
	}
	if !s.capReached() || s.opened != 3 {
		t.Fatalf("the third lane, in the second drain, does not reach the cap of three: opened %d", s.opened)
	}

	resumed := newDriveSeries(3, 2)
	resumed.count(openedMove("iss-3"))
	if !resumed.capReached() {
		t.Errorf("a drive resumed with two lanes opened does not reach its cap of three at its next lane")
	}
	one := newDriveSeries(0, 0)
	one.nextDrain()
	if got := one.beganLine(DrainResult{Stopped: DrainStoppedOutage, Lanes: []DrainLane{{Issue: "iss-1"}}}); got != "began drain 2 of this drive: the last opened 1 lane and ended on an outage" {
		t.Errorf("began after an outage = %q", got)
	}
	one.nextDrain()
	if got := one.beganLine(DrainResult{Stopped: "../../a hand-written stop", Lanes: nil}); !strings.HasSuffix(got, "drain 3 of this drive: the last opened 0 lanes and ended") {
		t.Errorf("a stop the loop never writes is named in the line: %q", got)
	}
}

// TestWithNoCapTheDriveEndsOnNoCount: a drive with no cap counts its lanes and
// is never at its cap, however many it opens; nor does a negative figure from
// a start raise a cap or a count.
func TestWithNoCapTheDriveEndsOnNoCount(t *testing.T) {
	s := newDriveSeries(0, 0)
	for i := 0; i < 500; i++ {
		s.count(openedMove("iss-1"))
		if s.capReached() {
			t.Fatalf("a drive with no cap reached one at lane %d", i+1)
		}
	}
	if s.opened != 500 {
		t.Errorf("opened = %d, want 500", s.opened)
	}
	neg := newDriveSeries(-1, -5)
	if neg.maxLanes != 0 || neg.opened != 0 || neg.capReached() {
		t.Errorf("newDriveSeries(-1, -5) = %+v, want no cap and nothing opened", neg)
	}
}
