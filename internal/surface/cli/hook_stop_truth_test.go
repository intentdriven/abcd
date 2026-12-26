package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// hook_stop_truth_test.go — the stop hook saves a mark only for what it showed,
// and holds once for the home-folder alarm and nothing else.

func stopState(t *testing.T, root, session string) autonomy.SessionState {
	t.Helper()
	st, err := autonomy.LoadSession(context.Background(), root, session)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// TestHookStopFailedHandBackMarksNothing: a block that a failed hand-back turns
// into an allow reached no session, so neither its checklist set nor its
// question is marked, and the next hold names both.
func TestHookStopFailedHandBackMarksNothing(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow, true)
	ready := autonomy.OwedItem{Kind: autonomy.OwedUnpushed, Capped: true, Branch: "feat/ready", Head: strings.Repeat("c", 40)}
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}, HandedBack: []autonomy.OwedItem{ready},
		Owned: []autonomy.OwnedRef{{Ref: "branch:feat/behind"}}}
	fakeOwed(t, &owed)
	st := awayStore(t, root)
	var out stopOut
	var so, se string
	if err := st.WithLock(func() error {
		out, so, se = runStop(t, stopHookPayload(t, "hb-marks", root, false, "Shall I?"))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if out.Decision != "" || !strings.Contains(se, "hand-back") {
		t.Fatalf("the fixture's hand-back did not fail: stdout %q stderr %q", so, se)
	}
	if s := stopState(t, root, "hb-marks"); s.ChecklistBlocked != "" || s.QuestionHash != "" || s.OwedSaid != "" || s.WholeSaid != "" {
		t.Errorf("state %+v: a mark stands for a block that was not made", s)
	}
	out, so, _ = runStop(t, stopHookPayload(t, "hb-marks", root, false, "Shall I?"))
	if out.Decision != "block" || !strings.Contains(out.Reason, "ends on a question") || !strings.Contains(out.Reason, "your checklist is behind") {
		t.Errorf("the next hold: %s", so)
	}
}

// TestHookStopFailedHandBackKeepsTheWake: where a wake would release the stop
// and the hand-back cannot be recorded, the saved wake count follows the answer
// the host gets: one for a stop let go, none for a stop held, whether the
// checklist, the findings list, both or neither asked for a hold.
func TestHookStopFailedHandBackKeepsTheWake(t *testing.T) {
	for _, c := range []struct {
		name                    string
		behind, finding, capped bool
		held                    bool
		wakes                   int
	}{
		{name: "the checklist's hold", behind: true, wakes: 1},
		{name: "the findings list's hold", finding: true, held: true},
		{name: "both holds", behind: true, finding: true, held: true},
		{name: "no hold", wakes: 1},
		// The verdict cannot be turned into a block at the host's cap; the
		// answer that replaces it still holds for the findings list.
		{name: "the findings list's hold at the cap", finding: true, capped: true, held: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := findingsCheckout(t)
			setAwayAt(t, root, stopTestNow, true)
			ready := autonomy.OwedItem{Kind: autonomy.OwedUnpushed, Capped: true, Branch: "feat/ready", Head: strings.Repeat("c", 40)}
			owed := &autonomy.Owed{Items: []autonomy.OwedItem{behindItem}, HandedBack: []autonomy.OwedItem{ready}}
			if c.behind {
				owed.Owned = []autonomy.OwnedRef{{Ref: "branch:feat/behind"}}
			}
			fakeOwed(t, owed)
			// The set's whole text was given under this record, so a wake
			// releases it.
			set := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
			given := autonomy.SessionState{SchemaVersion: autonomy.SchemaVersion, Under: readAway(t, root).Start,
				Fingerprint: set.Fingerprint(), WholeSaid: set.Fingerprint(), WakeFingerprint: set.CappedFingerprint()}
			t.Setenv(stopBlockCapEnv, "")
			if c.capped {
				t.Setenv(stopBlockCapEnv, "1")
				given.Blocks = 1
			}
			if err := autonomy.SaveSession(root, "hb-wake", given); err != nil {
				t.Fatal(err)
			}
			last := "Done."
			if c.finding {
				last += findingsBlock
			}
			st := awayStore(t, root)
			var out stopOut
			var so, se string
			if err := st.WithLock(func() error {
				out, so, se = runStop(t, stopHookPayload(t, "hb-wake", root, c.capped, last, "*/10 * * * *"))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if (out.Decision == "block") != c.held || !strings.Contains(se, "hand-back") {
				t.Fatalf("want held %v and a failed hand-back: stdout %q stderr %q", c.held, so, se)
			}
			if s := stopState(t, root, "hb-wake"); s.Wakes != c.wakes || s.ChecklistBlocked != "" {
				t.Errorf("state %+v: want %d wakes and the checklist set unmarked", s, c.wakes)
			}
		})
	}
}

// TestHookStopInTheWindowRecordsAHandBack: a stop let go inside the
// conversation window records the hand-back it judged by, since the session may
// not stop again.
func TestHookStopInTheWindowRecordsAHandBack(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow.Add(-time.Hour), true)
	ready := autonomy.OwedItem{Kind: autonomy.OwedUnpushed, Capped: true, Branch: "feat/ready", Head: strings.Repeat("c", 40)}
	fakeOwed(t, &autonomy.Owed{HandedBack: []autonomy.OwedItem{ready}})
	talking := autonomy.SessionState{SchemaVersion: autonomy.SchemaVersion, PersonPromptAt: stopTestNow.Add(-time.Minute)}
	if err := autonomy.SaveSession(root, "hb-window", talking); err != nil {
		t.Fatal(err)
	}
	out, so, se := runStop(t, stopHookPayload(t, "hb-window", root, false, "Done."))
	if out.Decision != "" {
		t.Fatalf("a stop with nothing owed inside the window: %s (stderr %s)", so, se)
	}
	got := readAway(t, root).HandedBack
	if len(got) != 1 || got[0].Branch != "feat/ready" || got[0].Head != ready.Head {
		t.Errorf("handed back %+v, want feat/ready (stderr %s)", got, se)
	}
}

// alarmCheckout is an away checkout whose sentinel has gone, with work owed, a
// branch the checklist does not list, and the findings part given room.
// restore puts the sentinel back.
func alarmCheckout(t *testing.T) (root string, restore func()) {
	t.Helper()
	root = findingsCheckout(t)
	fakeOwed(t, &autonomy.Owed{Items: []autonomy.OwedItem{behindItem}, Owned: []autonomy.OwnedRef{{Ref: "branch:feat/behind"}}})
	setAwayAt(t, root, stopTestNow, false)
	sentinel := awayStore(t, root).SentinelPath()
	raw, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(sentinel); err != nil {
		t.Fatal(err)
	}
	return root, func() {
		if err := os.WriteFile(sentinel, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// TestHookStopAlarmIsTheOnlyInstruction: the alarm holds one stop with nothing
// else in it, then lets the stop go and records it; what the hold did not show
// is still held for once the sentinel is back.
func TestHookStopAlarmIsTheOnlyInstruction(t *testing.T) {
	root, restore := alarmCheckout(t)
	// The findings block is read only where it ends the text, so the closing
	// question is a second session's below.
	out, so, se := runStop(t, stopHookPayload(t, "al-1", root, false, "Done."+findingsBlock, "*/10 * * * *"))
	if out.Decision != "block" || !strings.HasPrefix(out.Reason, "abcd: ") || !strings.Contains(out.Reason, "home folder may have been deleted") {
		t.Fatalf("the first stop: %s (stderr %s)", so, se)
	}
	for _, never := range []string{"feat/behind", "ends on a question", "checklist is behind", "abcd findings", "the retry may loop"} {
		if strings.Contains(out.Reason, never) {
			t.Errorf("the alarm's hold says %q: %s", never, out.Reason)
		}
	}
	if out.SystemMessage != "" {
		t.Errorf("a line beside the hold with nothing failed: %q", out.SystemMessage)
	}
	es := sessionOpen(t, root, "al-1")
	if len(es) != 1 {
		t.Fatalf("the closing text put %d entries, want 1 (stderr %s)", len(es), se)
	}
	s := stopState(t, root, "al-1")
	if s.OwedSaid != "" || s.WholeSaid != "" || s.QuestionHash != "" || s.ChecklistBlocked != "" || s.Fingerprint != "" || len(s.CronPrompts) != 1 {
		t.Errorf("state %+v: want nothing marked as shown, and the wake kept", s)
	}
	if stops := readAway(t, root).Stops; len(stops) != 0 {
		t.Errorf("a held stop was recorded: %+v", stops)
	}
	out, so, _ = runStop(t, stopHookPayload(t, "al-1q", root, false, "Shall I?"))
	if out.Decision != "block" || strings.Contains(out.Reason, "ends on a question") || stopState(t, root, "al-1q").QuestionHash != "" {
		t.Errorf("a closing question under the alarm: %s", so)
	}

	out, so, _ = runStop(t, stopHookPayload(t, "al-1", root, true, "Done."))
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") {
		t.Errorf("the second stop: %s; want it let go, the alarm as the line", so)
	}
	if stops := readAway(t, root).Stops; len(stops) != 1 || stops[0].Kind != autonomy.StopAlarm {
		t.Errorf("recorded %+v; want one stop of the alarm's kind", stops)
	}

	restore()
	out, so, _ = runStop(t, stopHookPayload(t, "al-1", root, false, "Shall I?"))
	for _, want := range []string{"ends on a question", "checklist is behind", es[0].Handle()} {
		if out.Decision != "block" || !strings.Contains(out.Reason, want) {
			t.Errorf("after the alarm: the hold lacks %q: %s", want, so)
		}
	}
	out, so, _ = runStop(t, stopHookPayload(t, "al-1", root, false, "Done."))
	if out.Decision != "block" || !strings.Contains(out.Reason, "feat/behind") || !strings.Contains(out.Reason, autonomy.DeclinedCallLine()) {
		t.Errorf("after the alarm: the owed set was not named whole: %s", so)
	}
}

// TestHookStopAlarmEarlyExits: each way out before a verdict keeps the alarm
// as the person's line, records the stop, and holds nothing it could not mark.
func TestHookStopAlarmEarlyExits(t *testing.T) {
	alarmLine := func(t *testing.T, out stopOut, so string) {
		t.Helper()
		if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") {
			t.Errorf("stdout %q; want the stop let go, the alarm as the line", so)
		}
	}
	recorded := func(t *testing.T, root string) {
		t.Helper()
		if stops := readAway(t, root).Stops; len(stops) != 1 || stops[0].Kind != autonomy.StopAlarm {
			t.Errorf("recorded %+v; want one stop of the alarm's kind", stops)
		}
	}
	t.Run("a session id the store cannot key", func(t *testing.T) {
		root, _ := alarmCheckout(t)
		out, so, se := runStop(t, stopHookPayload(t, "../evil", root, false, "Done."))
		alarmLine(t, out, so)
		recorded(t, root)
		if !strings.Contains(se, "session id") {
			t.Errorf("stderr %q", se)
		}
	})
	t.Run("a state that cannot be read", func(t *testing.T) {
		root, _ := alarmCheckout(t)
		prev := stopStateLoader
		stopStateLoader = func(context.Context, string, string) (autonomy.SessionState, error) {
			return autonomy.SessionState{}, errors.New("state file corrupt")
		}
		t.Cleanup(func() { stopStateLoader = prev })
		out, so, se := runStop(t, stopHookPayload(t, "al-2", root, false, "Done."+findingsBlock))
		alarmLine(t, out, so)
		recorded(t, root)
		if !strings.Contains(se, "state file corrupt") || len(sessionOpen(t, root, "al-2")) != 1 {
			t.Errorf("stderr %q; want the fault named and the closing text put", se)
		}
	})
	t.Run("a state that cannot be saved", func(t *testing.T) {
		root, _ := alarmCheckout(t)
		dir := filepath.Join(root, filepath.FromSlash(autonomy.SessionsDir))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		out, so, se := runStop(t, stopHookPayload(t, "al-3", root, false, "Done."))
		alarmLine(t, out, so)
		recorded(t, root)
		if !strings.Contains(se, "could not be saved") {
			t.Errorf("stderr %q", se)
		}
	})
	t.Run("owed work that could not be read is not reached", func(t *testing.T) {
		root, _ := alarmCheckout(t)
		asked := 0
		stopOwedReader = func(context.Context, autonomy.ReadOptions) (autonomy.Owed, error) {
			asked++
			return autonomy.Owed{}, errors.New("no reading")
		}
		out, so, _ := runStop(t, stopHookPayload(t, "al-4", root, false, "Done."))
		if out.Decision != "block" || asked != 0 {
			t.Errorf("held %q, owed read %d times; want the alarm alone", so, asked)
		}
	})
}

// TestSessionStartAfterACompactionForgetsTheWholeText: after a compaction the
// session no longer holds the text it was given, so the next hold gives it
// whole; another start keeps the mark.
func TestSessionStartAfterACompactionForgetsTheWholeText(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	setAwayAt(t, root, stopTestNow, false)
	fakeOwed(t, &autonomy.Owed{Items: []autonomy.OwedItem{behindItem}})
	for _, source := range []string{"startup", "compact"} {
		session := "s-" + source
		if out, so, _ := runStop(t, stopHookPayload(t, session, root, false, "Done.")); out.Decision != "block" || !strings.Contains(out.Reason, autonomy.DeclinedCallLine()) {
			t.Fatalf("%s: the first hold: %s", source, so)
		}
		hookStart(t, root, source)
		out, so, _ := runStop(t, stopHookPayload(t, session, root, false, "Done."))
		if whole := strings.Contains(out.Reason, autonomy.DeclinedCallLine()); out.Decision != "block" || whole != (source == "compact") {
			t.Errorf("%s: the next hold, whole %v: %s", source, whole, so)
		}
	}
}

// TestHookStopAlarmSaysAFailedPut: a closing text whose entries could not be put
// is named to the person beside the alarm, on the held stop and the next.
func TestHookStopAlarmSaysAFailedPut(t *testing.T) {
	root, _ := alarmCheckout(t)
	blocker := abcdhome.Path(os.Getenv("HOME"), "findings", rootSHAOf(t, root))
	if err := os.MkdirAll(filepath.Dir(blocker), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocker, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, active := range []bool{false, true} {
		out, so, se := runStop(t, stopHookPayload(t, "al-5", root, active, "Done."+findingsBlock))
		if (out.Decision == "block") != (i == 0) {
			t.Fatalf("stop %d: %s", i+1, so)
		}
		if !strings.Contains(out.SystemMessage, "finding") || !strings.Contains(se, "finding") {
			t.Errorf("stop %d: the failed put is not named to the person: stdout %q stderr %q", i+1, so, se)
		}
	}
}
