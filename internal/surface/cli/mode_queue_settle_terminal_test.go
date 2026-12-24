package cli

import (
	"strings"
	"testing"
)

// TestModeQueueSettleOfAClassedStepNeedsATerminal (iss-2612222328489228): with
// no marker set but no terminal on standard input and output, --settle on a
// step queued under an act is refused as to an agent's session, exit 3,
// naming the act and the terminal, and writes nothing, as `abcd mode back
// --ack` is; a step with no class is settled all the same, with no agent
// recorded; at the person's terminal the classed step settles.
func TestModeQueueSettleOfAClassedStepNeedsATerminal(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asPerson(t)
	if _, err := runCLIErr(t, "mode", "queue", "approve the embargo close", "--act", "embargo-approve"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "queue", "rerun the flaky test"); err != nil {
		t.Fatal(err)
	}
	_, _, h := queueListing(t)
	if len(h) != 2 {
		t.Fatalf("handles %v, want two", h)
	}
	_, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "dcn-2612201900000001")
	if err == nil || exitCodeOf(err) != 3 || !strings.Contains(err.Error(), "embargo-approve") || !strings.Contains(err.Error(), "not both a terminal") {
		t.Fatalf("a settle of a classed step with no terminal: err = %v, want exit 3 naming the act and the terminal", err)
	}
	if steps, _, _ := queueListing(t); len(steps) != 2 {
		t.Fatalf("open steps = %v, want the classed step still open", steps)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[1], "--by", "it passed on rerun"); err != nil {
		t.Fatalf("a settle of a step with no class with no terminal: %v", err)
	}
	for _, q := range readAway(t, mustGetwd(t)).Queue {
		if q.Act == "" && (q.Settled == nil || q.Settled.Agent) {
			t.Errorf("the step with no class: settled %+v, want it settled with no agent recorded", q.Settled)
		}
	}
	atOwnTerminal(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "approved at the desk"); err != nil {
		t.Fatalf("the person at their terminal: %v", err)
	}
}
