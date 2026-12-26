package landing

import "testing"

// TestAnUnmergeableQueueEntryIsReportedStuck: an entry the forge reports
// UNMERGEABLE is said to be stuck, with the act to take
// (iss-2612250957397912); every other queue state reads as it did.
func TestAnUnmergeableQueueEntryIsReportedStuck(t *testing.T) {
	const act = "; dequeue it, then put it back in the merge queue"
	s := PRState{Number: 7, Branch: "feat", State: PRQueued, QueueState: "UNMERGEABLE", Position: 2}
	if got, want := s.Line(), "#7 (feat): stuck in the merge queue, UNMERGEABLE, position 2"+act; got != want {
		t.Errorf("Line() = %q\nwant %q", got, want)
	}
	s.Position = 0
	if got, want := s.Line(), "#7 (feat): stuck in the merge queue, UNMERGEABLE"+act; got != want {
		t.Errorf("Line() = %q\nwant %q", got, want)
	}
	for _, state := range []string{"", "QUEUED", "AWAITING_CHECKS", "MERGEABLE", "LOCKED"} {
		s := PRState{Number: 7, Branch: "feat", State: PRQueued, QueueState: state, Position: 2}
		want := "#7 (feat): queued in the merge queue"
		if state != "" {
			want += ", " + state
		}
		want += ", position 2"
		if got := s.Line(); got != want {
			t.Errorf("Line() = %q\nwant %q", got, want)
		}
	}
}
