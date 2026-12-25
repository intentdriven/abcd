package cli

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// spendWakes brings a session's stops to row 4's block: the first block, then
// the two free wakes.
func spendWakes(t *testing.T, session, root string) {
	t.Helper()
	for i, want := range []bool{true, false, false} {
		out, so, _ := runStop(t, stopHookPayload(t, session, root, false, "Done.", "*/10 * * * *"))
		if (out.Decision == "block") != want {
			t.Fatalf("stop %d: blocked %v, want %v: %s", i+1, !want, want, so)
		}
	}
}

// TestHookStopOwedTextOncePerChain: across hook processes, the stop blocked
// for owed work is let go on the chain's next stops while a look is held, and
// blocked once again after the next wake.
func TestHookStopOwedTextOncePerChain(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow, false)
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	fakeOwed(t, &owed)
	spendWakes(t, "chain-1", root)
	for i, c := range []struct{ active, block bool }{{false, true}, {true, false}, {true, false}, {false, true}, {true, false}} {
		out, so, _ := runStop(t, stopHookPayload(t, "chain-1", root, c.active, "Done.", "*/10 * * * *"))
		if (out.Decision == "block") != c.block {
			t.Fatalf("stop %d (stop_hook_active %v): want blocked %v, got %s", i+1, c.active, c.block, so)
		}
		if !c.block && so != "" {
			t.Errorf("stop %d: a repeat let go prints %s", i+1, so)
		}
	}
	st, err := autonomy.LoadSession(context.Background(), root, "chain-1")
	if err != nil || st.Wakes != autonomy.MaxWakesUnchanged || st.State != autonomy.StateWaiting {
		t.Errorf("state %+v (%v); want waiting, the wake count unmoved", st, err)
	}
	if stops := readAway(t, root).Stops; len(stops) != 0 {
		t.Errorf("recorded %+v; a repeat let go records nothing", stops)
	}
}

// TestHookStopEarlyAllowOpensANewChain: a chain whose first stop the check
// could not judge does not inherit the last chain's text.
func TestHookStopEarlyAllowOpensANewChain(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow, false)
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	fakeOwed(t, &owed)
	failing := false
	read := stopOwedReader
	stopOwedReader = func(ctx context.Context, q autonomy.ReadOptions) (autonomy.Owed, error) {
		if failing {
			return autonomy.Owed{}, errors.New("no reading")
		}
		return read(ctx, q)
	}
	spendWakes(t, "chain-2", root)
	if out, so, _ := runStop(t, stopHookPayload(t, "chain-2", root, false, "Done.", "*/10 * * * *")); out.Decision != "block" {
		t.Fatalf("row 4: %s", so)
	}
	failing = true
	if out, so, _ := runStop(t, stopHookPayload(t, "chain-2", root, false, "Done.", "*/10 * * * *")); out.Decision != "" {
		t.Fatalf("an unread owed set blocked: %s", so)
	}
	failing = false
	if out, so, _ := runStop(t, stopHookPayload(t, "chain-2", root, true, "Done.", "*/10 * * * *")); out.Decision != "block" {
		t.Fatalf("the new chain was never given the owed text: %s", so)
	}
}
