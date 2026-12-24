package autonomy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// back_agent_round3_test.go — the review's round 2 on iss-2612222328489228:
// acknowledging a lapsed carried record empties it, so the marks it takes
// never meet a queue's budget again, and the answers log takes a step's line
// before the record marks the step shown.

// lapsedCarried is three queued steps, an agent's close, the mode set again
// with an end one second ahead (carrying them), and a clock a minute past
// that end, so the carried record has lapsed unread; the options run at that
// clock.
func lapsedCarried(t *testing.T, root string, o Options) Options {
	t.Helper()
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	now := o.now()
	if _, err := SetAway(root, now.Add(time.Second).Format(time.RFC3339), false, o); err != nil {
		t.Fatal(err)
	}
	later := now.Add(time.Minute)
	o.Now = func() time.Time { return later }
	return o
}

// TestAcknowledgingALapsedCarriedRecordEmptiesIt: the person's
// acknowledgement of a lapsed record carried from an agent's close closes it
// as the person's, so nothing of it is shown any longer and setting the mode
// again starts an empty queue.
func TestAcknowledgingALapsedCarriedRecordEmptiesIt(t *testing.T) {
	root, o := queueThree(t)
	o = lapsedCarried(t, root, o)
	ack, err := Acknowledge(root, Caller{}, o)
	if err != nil || !ack.Acked {
		t.Fatalf("acknowledging the lapsed carried record: %+v, %v", ack, err)
	}
	rec := storedRecord(t, root, o)
	if rec.Closed == nil || rec.Closed.Agent || rec.Closed.By != "alice" {
		t.Fatalf("closing after the acknowledgement %+v, want the record closed as the person's", rec.Closed)
	}
	if c := rec.AgentClosing(o.now()); c != nil {
		t.Fatalf("still shown after the acknowledgement: %+v", c)
	}
	next, err := SetAway(root, "", false, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Queue) != 0 || next.CarriedFromAgent != nil {
		t.Fatalf("setting the mode again carried %d steps and closing %+v, want none", len(next.Queue), next.CarriedFromAgent)
	}
}

// TestAMarkedQueueNeverMeetsItsBudgetAgain: a queue filled to its budget,
// closed by an agent, carried, lapsed and acknowledged is kept within the
// record's bound, and the mode set again takes a new step: the steps the
// acknowledgement marks shown are never carried into a queue that counts
// them against its budget.
func TestAMarkedQueueNeverMeetsItsBudgetAgain(t *testing.T) {
	root, o := awayFor(t)
	for i := 0; ; i++ {
		_, err := queueStep(root, strings.Repeat(string(rune('a'+i%26)), MaxStepLen-4)+" "+string(rune('a'+i/26)), o)
		if errors.Is(err, ErrQueueFull) {
			break
		}
		if err != nil || i > 400 {
			t.Fatalf("filling the queue: step %d, %v", i, err)
		}
	}
	o = lapsedCarried(t, root, o)
	if _, err := Acknowledge(root, Caller{}, o); err != nil {
		t.Fatal(err)
	}
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(home, st.Rel(), RecordFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > MaxFileBytes {
		t.Fatalf("the acknowledged record holds %d bytes, past its %d", len(raw), MaxFileBytes)
	}
	if _, err := SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	if _, err := queueStep(root, "a step after the acknowledgement", o); err != nil {
		t.Fatalf("the mode set again refuses a new step: %v", err)
	}
}

// TestTheAnswersLineComesBeforeTheMark: a person's close whose record cannot
// be written has already logged the steps it read, so no step is ever
// marked shown with no line; the steps stay unmarked, and the close that
// then succeeds hands them back again rather than never.
func TestTheAnswersLineComesBeforeTheMark(t *testing.T) {
	root, o := queueThree(t)
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, st.Rel())
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if _, err := Back(root, Caller{}, o); err == nil {
		t.Fatal("a close whose record cannot be written reported no error")
	}
	if n := handedBack(t, root); n != 3 {
		t.Fatalf("the failed close left %d lines in the answers log, want the three steps it read", n)
	}
	for _, q := range storedRecord(t, root, o).Queue {
		if q.ShownToPerson {
			t.Fatalf("step %q is marked shown by a close that was not written", q.Step)
		}
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Back(root, Caller{}, o); err != nil {
		t.Fatal(err)
	}
	if n := handedBack(t, root); n != 6 {
		t.Fatalf("the close that succeeded took the log to %d lines, want each step handed back again", n)
	}
}
