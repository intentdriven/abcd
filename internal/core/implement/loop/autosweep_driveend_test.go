package loop

import (
	"context"
	"testing"
)

// TestOnlyADrivesEndSweepIsMarkedAsTheDrivesEnd (iss-2612111459412366): the
// sweep a terminal drive runs at its end is told it is that sweep, so the one
// installed answers in one line of counts and skips on a busy machine; the
// drain's own end and a context never marked are not.
func TestOnlyADrivesEndSweepIsMarkedAsTheDrivesEnd(t *testing.T) {
	var marks []bool
	t.Cleanup(SetAutoSweeper(func(ctx context.Context, _ string) string {
		marks = append(marks, AtDriveEnd(ctx))
		return "swept"
	}))
	repo := drainRepo(t)
	term := newTerminal(repo.Root(), TerminalOptions{Say: func(string) {}})
	term.ctx = context.Background()
	if res := term.ended(TerminalPassedLanes); res.Swept != "swept" {
		t.Fatalf("the drive's end did not sweep: %+v", res)
	}
	if _, err := Drain(drainRepo(t).Root(), Options{}, DrainOptions{Skip: []string{secondIssue, eligibleIssue}, SkipReason: "held"}); err != nil {
		t.Fatal(err)
	}
	if len(marks) != 2 || !marks[0] || marks[1] {
		t.Fatalf("the sweeps were marked as a drive's end %v; want the drive's end alone", marks)
	}
	if AtDriveEnd(context.Background()) {
		t.Fatal("a context never marked reads as a drive's end")
	}
}
