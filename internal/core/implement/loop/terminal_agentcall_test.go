package loop

import (
	"context"
	"strings"
	"testing"
)

// TestAnAgentCallIsSaidWhereTheTerminalHasOnlySay: each agent call is a line of the
// log alone on a drive that hands its events to one, and is said where the terminal
// has only Say, as it was before the drive's board counted it.
func TestAnAgentCallIsSaidWhereTheTerminalHasOnlySay(t *testing.T) {
	w := newTerminalWorld(t)
	o := oneLane(t, w)
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.said(), ": an agent ran on ") {
		t.Fatalf("no agent call is said:\n%s", w.said())
	}

	w = newTerminalWorld(t)
	o = oneLane(t, w)
	var calls []DriveEvent
	o.Event = func(e DriveEvent) {
		if e.Kind == EventAgentCall {
			calls = append(calls, e)
		}
	}
	if _, err := RunTerminal(context.Background(), w.repo.Root(), o); err != nil {
		t.Fatal(err)
	}
	if len(calls) == 0 {
		t.Fatal("a drive with an event sink is handed no agent call")
	}
	for _, e := range calls {
		if !e.Quiet {
			t.Fatalf("an agent call is a line of its own on a drive's screen: %+v", e)
		}
	}
}
