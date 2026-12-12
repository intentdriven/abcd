package drivescreen

import (
	"testing"
	"time"
)

// A screen just shown takes no ENTER for FreshFor: ten fast ENTERs open one
// lane, not one and then whatever the next screen does with the rest, and
// an ENTER hammered back on the lanes list does not open a lane again until
// the time has passed. A key the screen took first makes the ENTER the
// person's own.
func TestAScreenJustShownTakesNoEnter(t *testing.T) {
	m := mockModel(true, false)
	var b Board
	at := mockAt
	for i := 0; i < 10; i++ {
		b.Key(m, "RET", at.Add(time.Duration(i)*20*time.Millisecond))
	}
	if b.View() != ViewRun {
		t.Fatalf("ten fast ENTERs left the view at %v, want the lane open", b.View())
	}
	opened := b.Opened()
	back := at.Add(time.Second)
	b.Key(m, "ESC", back)
	if a := b.Key(m, "RET", back.Add(100*time.Millisecond)); a != BoardNone || b.View() != ViewBoard {
		t.Fatalf("an ENTER 100ms after the lanes list came back opened %v (%v)", b.View(), a)
	}
	if b.Key(m, "RET", back.Add(FreshFor)); b.View() != ViewRun || b.Opened() != opened {
		t.Fatalf("an ENTER once the list had stood %s did not open the lane: %v", FreshFor, b.View())
	}
	b.Key(m, "ESC", back.Add(2*time.Second))
	b.Key(m, "down", back.Add(2*time.Second+10*time.Millisecond))
	if b.Key(m, "RET", back.Add(2*time.Second+20*time.Millisecond)); b.View() != ViewRun {
		t.Fatalf("an ENTER after a move on the list did not open a lane: %v", b.View())
	}
}
