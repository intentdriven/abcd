//go:build unix

package loop

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestAPassingPreflightStoppedByACheckIsNotSaidToHaveFailed
// (iss-2612111459402750): a lane's preflight that passed, whose check after it
// failed, is ended as a stage done and said as its own event, naming the check
// that stopped the lane; nothing the drive says, nor the refusal the lane
// keeps, calls it the preflight failing.
func TestAPassingPreflightStoppedByACheckIsNotSaidToHaveFailed(t *testing.T) {
	w := newTerminalWorld(t)
	w.noReceipt = true
	w.preflight = &PreflightPassedCheckFailed{Check: `the check "settings"`, Detail: "abcd's binary changed while the drive ran",
		Err: errors.New(`the check "settings" does not hold: abcd's binary changed while the drive ran`)}
	o := oneLane(t, w)
	var events []DriveEvent
	o.Event = func(e DriveEvent) { events = append(events, e) }
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	var said []string
	passed, done := false, false
	for _, e := range events {
		said = append(said, e.Sentence)
		if e.Stage == DriveStagePreflight && e.Kind == EventRoundFailed {
			t.Fatalf("a preflight that passed is ended as a failed round: %+v", e)
		}
		if e.Stage == DriveStagePreflight && e.Kind == EventStageDone {
			done = true
		}
		if e.Kind == EventNote && strings.Contains(e.Sentence, "the preflight passed in the drive's own checkout of") &&
			strings.Contains(e.Sentence, `the check "settings" stopped the lane: abcd's binary changed while the drive ran`) && !e.Quiet {
			passed = true
		}
	}
	all := strings.Join(said, "\n")
	if !done || !passed {
		t.Fatalf("the preflight is not ended as done (%v) and the check said as what stopped the lane (%v):\n%s", done, passed, all)
	}
	if strings.Contains(all, "preflight failed") {
		t.Fatalf("the drive says the preflight failed:\n%s", all)
	}
	st, _, _ := readDrain(w.repo.Root())
	for _, l := range st.Lanes {
		run, err := ReadState(w.repo.Root(), l.RunID)
		if err != nil {
			t.Fatal(err)
		}
		for _, lane := range run.Lanes {
			if r := lane.Refused; r != nil && !strings.HasPrefix(r.Reason, "its preflight passed, and the check") {
				t.Fatalf("the lane's refusal reads %q", r.Reason)
			}
		}
	}
	for _, h := range st.HandBacks {
		if strings.Contains(h.Reason, "preflight failed") {
			t.Fatalf("the hand-back says the preflight failed: %+v", h)
		}
	}
}
