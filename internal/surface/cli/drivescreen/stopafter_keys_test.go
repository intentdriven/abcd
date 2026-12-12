package drivescreen

import "testing"

// With a stop after the lanes in hand set, only y at the stop question stops
// every lane: n answered at the question and pressed again on the lanes list
// (a double press, or a key's repeat) opens the question again and stops
// nothing.
func TestADoubleNNeverStopsEveryLane(t *testing.T) {
	m := boardModel()
	m.State.StopAfter = &StopAfter{Source: "keys", At: boardAt}
	var b Board
	b.Ask(boardAt)
	if got := b.Key(m, "n", boardAt.Add(StopKeyGap)); got != BoardDraw {
		t.Fatalf("n at the stop question: %v, want it closed", got)
	}
	if got := b.Key(m, "n", boardAt.Add(4*StopKeyGap)); got == BoardStopNow {
		t.Fatal("a second n on the lanes list stopped every lane with no yes")
	}
	if !b.StopKey(m, "y") {
		t.Fatal("n on the lanes list with a stop after set did not open the stop question")
	}
	if got := b.Key(m, "y", boardAt.Add(6*StopKeyGap)); got != BoardStopNow {
		t.Fatalf("y at the question: %v, want every lane stopped", got)
	}
}

// With a stop after set, k on the lanes list moves the selection as it does
// everywhere else (the help's "↑↓ j k choose a lane"); the stop is withdrawn
// only at the stop question, by k there.
func TestKWithdrawsAStopAfterOnlyAtTheQuestion(t *testing.T) {
	m := boardModel()
	m.State.StopAfter = &StopAfter{Source: "keys", At: boardAt}
	var b Board
	b.Key(m, "down", boardAt)
	below := b.Selected(m, boardAt)
	if got := b.Key(m, "k", boardAt.Add(2*StopKeyGap)); got != BoardDraw {
		t.Fatalf("k on the lanes list: %v, want the selection moved", got)
	}
	if b.Selected(m, boardAt) == below {
		t.Fatal("k on the lanes list did not move the selection up")
	}
	b.Key(m, "q", boardAt.Add(4*StopKeyGap))
	if got := b.Key(m, "k", boardAt.Add(6*StopKeyGap)); got != BoardKeepGoing {
		t.Fatalf("k at the stop question with a stop after set: %v, want it withdrawn", got)
	}
}
