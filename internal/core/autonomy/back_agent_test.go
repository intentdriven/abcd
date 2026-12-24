package autonomy

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// back_agent_test.go — iss-2612222328489228: an agent's session that ends the
// away mode can hide nothing. The closing names the session and whether an
// agent's marker was set, setting the mode again carries what such a record
// held until the person acknowledges it, and the acknowledgement is the
// person's alone.

// agentCaller is a caller an agent's session makes: its marker and its id.
var agentCaller = Caller{Agent: "CLAUDECODE", Session: "sess-1222"}

func storedRecord(t *testing.T, root string, o Options) *Record {
	t.Helper()
	home, err := o.home()
	if err != nil {
		t.Fatal(err)
	}
	st, err := openStore(home, root)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

// TestBackStampsTheSessionAndAgentThatCloseTheRecord: the closing records
// the session id and the agent's marker, as a settling does; a person's own
// terminal records neither and needs no acknowledgement.
func TestBackStampsTheSessionAndAgentThatCloseTheRecord(t *testing.T) {
	root, o := queueThree(t)
	res, err := Back(root, agentCaller, o)
	if err != nil {
		t.Fatal(err)
	}
	c := res.Record.Closed
	if c == nil || !c.Agent || c.Session != "sess-1222" {
		t.Fatalf("closing = %+v, want the agent's marker and the session stamped", c)
	}
	if !res.Record.Unacknowledged() {
		t.Fatal("a record an agent's session closed reads as acknowledged")
	}
	if got := storedRecord(t, root, o).Closed; got == nil || !got.Agent || got.Session != "sess-1222" {
		t.Fatalf("stored closing = %+v, want the stamp kept", got)
	}
	if !strings.Contains(c.Provenance(), "agent marker set") || !strings.Contains(c.Provenance(), "sess-1222") {
		t.Errorf("provenance %q, want the marker and the session", c.Provenance())
	}

	root2, o2 := queueThree(t)
	res, err = Back(root2, Caller{}, o2)
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Record.Closed; c == nil || c.Agent || c.Session != "" {
		t.Fatalf("closing from the person's terminal = %+v, want no marker and no session", c)
	}
	if res.Record.Unacknowledged() {
		t.Error("a record the person closed asks for an acknowledgement")
	}
}

// TestSettingAgainCarriesAnAgentClosedRecordUntilAcknowledged: begin carries
// an unacknowledged agent-closed record's queue, settled steps included, as
// it carries an unclosed one; a record the person closed, or one they have
// acknowledged, is not carried.
func TestSettingAgainCarriesAnAgentClosedRecordUntilAcknowledged(t *testing.T) {
	root, o := queueThree(t)
	q := queueOf(t, root, o)
	if _, _, err := SettleStep(root, q[1].Handle, "dcn-2612221200000001", agentCaller, o); err != nil {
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
	if ok, err := st.RecordHandBack("feat/handed", "0123456789abcdef", "", o.now()); err != nil || !ok {
		t.Fatalf("record a hand-back: %v %v", ok, err)
	}
	if ok, err := st.RecordStop(Stop{Kind: StopWorkOwed, Detail: "feat/stopped-on"}, o.now()); err != nil || !ok {
		t.Fatalf("record a stop: %v %v", ok, err)
	}
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	rec, err := SetAway(root, "", false, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Queue) != 3 || rec.OpenCount() != 2 || len(rec.SettledSteps()) != 1 {
		t.Fatalf("set again over an agent-closed record: queue %+v, want its three steps (two open, one settled) carried", rec.Queue)
	}
	if len(rec.HandedBack) != 1 || rec.HandedBack[0].Branch != "feat/handed" || len(rec.Stops) != 1 || rec.Stops[0].Detail != "feat/stopped-on" {
		t.Fatalf("set again over an agent-closed record: hand-backs %+v, stops %+v, want both carried", rec.HandedBack, rec.Stops)
	}

	// Closed by the person: nothing is carried.
	if _, err := Back(root, Caller{}, o); err != nil {
		t.Fatal(err)
	}
	if rec, err = SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	if len(rec.Queue) != 0 {
		t.Fatalf("set again over a record the person closed carried %+v", rec.Queue)
	}

	// Closed by an agent, then acknowledged: nothing is carried.
	if _, err := queueStep(root, "fourth step", o); err != nil {
		t.Fatal(err)
	}
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	if ack, err := Acknowledge(root, Caller{}, o); err != nil || !ack.Acked {
		t.Fatalf("acknowledge: acked %v, err %v", ack.Acked, err)
	}
	if rec, err = SetAway(root, "", false, o); err != nil {
		t.Fatal(err)
	}
	if len(rec.Queue) != 0 {
		t.Fatalf("set again over an acknowledged record carried %+v", rec.Queue)
	}
}

// TestAcknowledgeIsThePersonsAlone: an agent's caller is refused, writing
// nothing; the person's acknowledgement is kept with who, from where and
// when; a second acknowledgement, and one with nothing to acknowledge,
// change nothing.
func TestAcknowledgeIsThePersonsAlone(t *testing.T) {
	root, o := queueThree(t)
	if ack, err := Acknowledge(root, Caller{}, o); err != nil || ack.Acked {
		t.Fatalf("acknowledge with the record holding: acked %v, err %v, want nothing to acknowledge", ack.Acked, err)
	}
	if _, err := Back(root, agentCaller, o); err != nil {
		t.Fatal(err)
	}
	if _, err := Acknowledge(root, agentCaller, o); !errors.Is(err, ErrAckAgent) {
		t.Fatalf("an agent's acknowledgement: err = %v, want ErrAckAgent", err)
	}
	if !storedRecord(t, root, o).Unacknowledged() {
		t.Fatal("an agent's refused acknowledgement was written")
	}
	o.Now = func() time.Time { return time.Now().Add(time.Hour).Truncate(time.Second) }
	ack, err := Acknowledge(root, Caller{}, o)
	if err != nil || !ack.Acked {
		t.Fatalf("the person's acknowledgement: acked %v, err %v", ack.Acked, err)
	}
	a := ack.Record.Closed.Acknowledged
	if a == nil || a.By != "alice" || a.From != root || a.At.IsZero() {
		t.Fatalf("acknowledgement = %+v, want who, from where and when", a)
	}
	if storedRecord(t, root, o).Unacknowledged() {
		t.Fatal("the acknowledgement was not kept")
	}
	if ack, err := Acknowledge(root, Caller{}, o); err != nil || ack.Acked {
		t.Fatalf("a second acknowledgement: acked %v, err %v, want nothing to acknowledge", ack.Acked, err)
	}
}
