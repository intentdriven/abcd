package drivescreen

import "testing"

// The keys of the 11 Dec round of the live drive screen: q stops all from
// every view, after a yes; in the stop question y stops all and n keeps
// going; s on the lanes list stops the lane selected, after a yes; ? opens
// the help.

// q in an opened lane asks to stop all; it no longer goes back.
func TestQInAnOpenedLaneAsksToStopAll(t *testing.T) {
	m := boardModel()
	var b Board
	b.Key(m, "RET", boardAt)
	if got := b.Key(m, "q", boardAt); got != BoardDraw || b.View() != ViewRun || !b.StopKey(m, "y") {
		t.Fatalf("q in a lane: %v, view %v, y a stop key %v", got, b.View(), b.StopKey(m, "y"))
	}
}

// In the stop question y stops all now, and n keeps going.
func TestTheStopQuestionTakesYToStopAllAndNToKeepGoing(t *testing.T) {
	m := boardModel()
	var b Board
	b.Key(m, "q", boardAt)
	if got := b.Key(m, "n", boardAt.Add(StopKeyGap)); got != BoardDraw {
		t.Fatalf("n in the stop question: %v, want it closed", got)
	}
	b.Key(m, "q", boardAt.Add(2*StopKeyGap))
	if got := b.Key(m, "y", boardAt.Add(3*StopKeyGap)); got != BoardStopNow {
		t.Fatalf("y in the stop question: %v, want a stop now", got)
	}
	b.Key(m, "q", boardAt.Add(4*StopKeyGap))
	if got := b.Key(m, "a", boardAt.Add(5*StopKeyGap)); got != BoardStopAfter {
		t.Fatalf("a in the stop question: %v, want a stop after the lanes in hand", got)
	}
}

// s on the lanes list asks to stop the lane selected, and y stops it.
func TestSOnTheLanesListStopsTheSelectedLaneAfterAYes(t *testing.T) {
	m := boardModel()
	var b Board
	b.Key(m, "down", boardAt)
	if got := b.Key(m, "s", boardAt); got != BoardDraw {
		t.Fatalf("s on the lanes list: %v", got)
	}
	if got := b.Key(m, "y", boardAt); got != BoardStopRun {
		t.Fatalf("y after s: %v, want the lane stopped", got)
	}
}

// ? opens the help, and ESC goes back to the view it was opened from.
func TestQuestionMarkOpensTheHelp(t *testing.T) {
	m := boardModel()
	var b Board
	if got := b.Key(m, "?", boardAt); got != BoardDraw || b.View() == ViewBoard {
		t.Fatalf("? on the lanes list: %v, view %v", got, b.View())
	}
	if got := b.Key(m, "ESC", boardAt); got != BoardDraw || b.View() != ViewBoard {
		t.Fatalf("ESC from the help: %v, view %v", got, b.View())
	}
}
