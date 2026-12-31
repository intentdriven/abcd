package loop

import (
	"context"
	"testing"
)

// TestACallWhosePlaceIsGoneIsStillTheStepsOneRequest: one request is sent in a
// step, the one whose place another process took meanwhile among them.
func TestACallWhosePlaceIsGoneIsStillTheStepsOneRequest(t *testing.T) {
	f, c := twoLaneFixture(t, Options{SubAgents: strp("3")})
	f.stepUntil(t, "both implementers are out", func(st State) bool {
		return len(st.Lanes) == 2 && len(st.Lanes[0].Awaits) == 1 && len(st.Lanes[1].Awaits) == 1
	})
	f.implement(t, "lane-1", "one.txt")
	f.implement(t, "lane-2", "two.txt")
	c.onlyConnectedOpen("lane-1")
	c.onlyConnectedOpen("lane-2")
	storeConnectedKey(t, c.home)
	old := connectedAfterCall
	t.Cleanup(func() { connectedAfterCall = old })
	calls := 0
	connectedAfterCall = func() {
		if calls++; calls == 1 {
			c.discardLane("lane-1")
		}
	}
	if _, err := connectedPass(context.Background(), c.repo.Root(), c.id, StepResult{}, DefaultStages(), c.o, c.route); err != nil {
		t.Fatal(err)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests in one step = %d, want 1", n)
	}
}
