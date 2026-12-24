package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestHookStopFailedHandBackGivesNoText: a block that a failed hand-back turns
// into an allow never reached the session, so the next hold gives the whole
// text.
func TestHookStopFailedHandBackGivesNoText(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow, true)
	ready := autonomy.OwedItem{Kind: autonomy.OwedUnpushed, Capped: true, Branch: "feat/ready", Head: strings.Repeat("c", 40)}
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}, HandedBack: []autonomy.OwedItem{ready}}
	fakeOwed(t, &owed)
	st := awayStore(t, root)
	var out stopOut
	var so, se string
	if err := st.WithLock(func() error {
		out, so, se = runStop(t, stopHookPayload(t, "hb-fail", root, false, "Done."))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if out.Decision != "" || !strings.Contains(se, "hand-back") {
		t.Fatalf("the fixture's hand-back did not fail: stdout %q stderr %q", so, se)
	}
	state, err := autonomy.LoadSession(context.Background(), root, "hb-fail")
	if err != nil || state.OwedSaid != "" {
		t.Errorf("state %+v (%v): the text is marked given, though no block was made", state, err)
	}
	// A new chain, a look held: the set was never given, so it is held.
	out, so, _ = runStop(t, stopHookPayload(t, "hb-fail", root, false, "Done.", "*/10 * * * *"))
	if out.Decision != "block" || !strings.Contains(so, autonomy.DeclinedCallLine()) {
		t.Errorf("the next hold lacks the whole text: %s", so)
	}
}
