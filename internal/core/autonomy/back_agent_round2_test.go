package autonomy

import (
	"errors"
	"testing"
	"time"
)

// back_agent_round2_test.go — the review's round 1 on iss-2612222328489228:
// the answers log takes a step only when the person sees it, once; a step of
// an agent-closed record may be settled; a record carried from an agent's
// close keeps its mark after it lapses. The acknowledgement's hand-back and
// the full queue's words are in back_agent_ack_test.go.

// TestOnlyThePersonsSightHandsAStepBack: an agent's close hands nothing to
// the person; the person's own close of the carried record hands each open
// step back once, and a step the record already marks as shown is not
// handed back again.
func TestOnlyThePersonsSightHandsAStepBack(t *testing.T) {
	root, o := queueThree(t)
	res, err := Back(root, agentCaller, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Queued) != 0 {
		t.Fatalf("an agent's close handed %d steps to the person", len(res.Queued))
	}
	if _, err := SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	res, err = Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Queued) != 3 {
		t.Fatalf("the person's close handed back %d steps, want the three carried", len(res.Queued))
	}
	for _, q := range storedRecord(t, root, o).Queue {
		if !q.ShownToPerson {
			t.Errorf("step %q is not marked shown after the person's close", q.Step)
		}
	}

	// A step already shown is never handed back again.
	root2, o2 := queueThree(t)
	home, err := o2.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Update(func(cur *Record) (*Record, error) {
		cur.Queue[0].ShownToPerson = true
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	res, err = Back(root2, Caller{}, o2)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Queued) != 2 || res.Queued[0].Step != "second step" {
		t.Fatalf("handed back %+v, want the two steps not yet shown", res.Queued)
	}
}

// TestSettleAStepOfAnAgentClosedRecord: the listing shows an agent-closed
// record's handles, and settling one of them is kept; a record the person
// closed still has no queue to settle in.
func TestSettleAStepOfAnAgentClosedRecord(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SettleStep(root, q[0].Handle, "done at the desk", Caller{}, o); err != nil {
		t.Fatalf("settling a step of an agent-closed record: %v", err)
	}
	rec := storedRecord(t, root, o)
	if rec.Queue[0].Settled == nil || !rec.Unacknowledged() {
		t.Fatalf("record after the settle: %+v, want the step settled and the record still waiting", rec)
	}
	root2, o2 := queueThree(t)
	q2 := queueOf(t, root2, o2)
	if _, err := Back(root2, Caller{}, o2); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SettleStep(root2, q2[0].Handle, "done", Caller{}, o2); !errors.Is(err, ErrNotAway) {
		t.Fatalf("settling in a record the person closed: %v, want ErrNotAway", err)
	}
}

// TestALapsedCarriedRecordKeepsTheAgentsClosing: queue, an agent's close,
// the mode set again with an end one second ahead, the clock past it: the
// lapsed record still names the agent's closing for the person, until they
// acknowledge it.
func TestALapsedCarriedRecordKeepsTheAgentsClosing(t *testing.T) {
	root, o := queueThree(t)
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	now := o.now()
	soon := now.Add(time.Second).Format(time.RFC3339)
	rec, err := SetAway(root, soon, false, o)
	if err != nil {
		t.Fatal(err)
	}
	if rec.CarriedFromAgent == nil || rec.AgentClosing(now) != nil {
		t.Fatalf("set again: carried mark %+v, closing shown while it holds %+v", rec.CarriedFromAgent, rec.AgentClosing(now))
	}
	later := now.Add(time.Minute)
	rec = storedRecord(t, root, o)
	if c := rec.AgentClosing(later); c == nil || !c.Agent || c.Session != "sess-1222" || rec.OpenCount() != 3 {
		t.Fatalf("lapsed carried record: closing %+v, %d open, want the agent's closing and the three steps", c, rec.OpenCount())
	}
	o.Now = func() time.Time { return later }
	ack, err := Acknowledge(root, Caller{}, o)
	if err != nil || !ack.Acked || len(ack.Shown) != 3 {
		t.Fatalf("acknowledging the lapsed carried record: %+v, %v", ack, err)
	}
	if c := storedRecord(t, root, o).AgentClosing(later); c != nil {
		t.Fatalf("still shown after the acknowledgement: %+v", c)
	}
}
