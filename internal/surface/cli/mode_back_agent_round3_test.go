package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// mode_back_agent_round3_test.go — the review's round 2 on
// iss-2612222328489228, through the verbs: an acknowledgement empties a
// lapsed carried record, a process with no terminal closes as an agent's
// session and cannot acknowledge, and --ack while a carried record holds
// says what ends it.

// atOwnTerminal makes standard input and standard output read as a
// terminal, as at the person's own; a test's streams are buffers, which
// read as none.
func atOwnTerminal(t *testing.T) {
	t.Helper()
	was := connectIsTerminal
	t.Cleanup(func() { connectIsTerminal = was })
	connectIsTerminal = func(any) bool { return true }
}

// asPersonAtTerminal is asPerson at the person's own terminal.
func asPersonAtTerminal(t *testing.T) {
	t.Helper()
	asPerson(t)
	atOwnTerminal(t)
}

// lapseHere moves the record that holds in this checkout an hour past its
// end, unclosed.
func lapseHere(t *testing.T) {
	t.Helper()
	if _, err := awayStore(t, mustGetwd(t)).Update(func(cur *autonomy.Record) (*autonomy.Record, error) {
		cur.Start = time.Now().Add(-2 * time.Hour).Truncate(time.Second)
		cur.Until = time.Now().Add(-time.Hour).Truncate(time.Second)
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
}

// TestAckOfALapsedCarriedRecordEmptiesTheQueue: an agent's close, the mode
// set again and lapsed unread, the person's --ack: `abcd mode queue` lists
// nothing, bare `abcd mode` shows no closing, and setting the mode again
// carries nothing.
func TestAckOfALapsedCarriedRecordEmptiesTheQueue(t *testing.T) {
	agentClosedQueue(t)
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	lapseHere(t)
	asPersonAtTerminal(t)
	stdout, stderr, err := runSplit(t, "", "mode", "back", "--ack")
	if err != nil || !strings.Contains(stdout, "acknowledged") {
		t.Fatalf("--ack over the lapsed carried record: %q, err %v\n%s", stdout, err, stderr)
	}
	if q := queueClosedRead(t); q.Queued != 0 || len(q.Steps) != 0 || q.ClosedByAgent != nil {
		t.Errorf("mode queue after the acknowledgement = %+v, want nothing listed", q)
	}
	if got := modeClosedRead(t); got.ClosedByAgent != nil {
		t.Errorf("bare mode still shows the acknowledged record: %+v", got.ClosedByAgent)
	}
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	if q := queueClosedRead(t); q.Queued != 0 || len(q.Steps) != 0 {
		t.Errorf("set again after the acknowledgement carried %+v, want an empty queue", q)
	}
	if rec := readAway(t, mustGetwd(t)); len(rec.Queue) != 0 || len(rec.HandedBack) != 0 || len(rec.Stops) != 0 || rec.CarriedFromAgent != nil {
		t.Errorf("set again after the acknowledgement: %+v, want nothing carried", rec)
	}
}

// TestModeBackWithNoTerminalIsAnAgentsClose: with no marker set but no
// terminal on standard input and output, `abcd mode back` is recorded as an
// agent's close, kept in front of the person, and `abcd mode back --ack`
// exits 3 and writes nothing; at the person's terminal --ack passes.
func TestModeBackWithNoTerminalIsAnAgentsClose(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asPerson(t)
	queueThree(t)
	stdout, _, err := runSplit(t, "", "mode", "back")
	if err != nil {
		t.Fatal(err)
	}
	if rec := readAway(t, mustGetwd(t)); rec.Closed == nil || !rec.Closed.Agent {
		t.Fatalf("a close with no terminal: closing %+v, want it recorded as an agent's", rec.Closed)
	}
	if !strings.Contains(stdout, "not both a terminal") || !strings.Contains(stdout, "abcd mode back --ack") {
		t.Errorf("a close with no terminal printed %q, want why it counts as an agent's and what it waits for", stdout)
	}
	if got := modeClosedRead(t); got.ClosedByAgent == nil {
		t.Error("bare mode does not show a record closed with no terminal")
	}
	_, err = runCLIErr(t, "mode", "back", "--ack")
	if err == nil || exitCodeOf(err) != 3 || !strings.Contains(err.Error(), "not both a terminal") {
		t.Fatalf("--ack with no terminal: err = %v, want exit 3 naming the terminal", err)
	}
	if got := modeClosedRead(t); got.ClosedByAgent == nil {
		t.Fatal("a refused --ack acknowledged the record")
	}
	atOwnTerminal(t)
	if _, err := runCLIErr(t, "mode", "back", "--ack"); err != nil {
		t.Fatalf("--ack at the person's terminal: %v", err)
	}
	if got := modeClosedRead(t); got.ClosedByAgent != nil {
		t.Errorf("bare mode still shows the acknowledged record: %+v", got.ClosedByAgent)
	}
}

// TestAckWhileACarriedRecordHoldsNamesTheBack: --ack while the mode holds a
// record carried from an agent's close acknowledges nothing and says the
// person's own `abcd mode back` ends it, in its --json too.
func TestAckWhileACarriedRecordHoldsNamesTheBack(t *testing.T) {
	agentClosedQueue(t)
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	asPersonAtTerminal(t)
	stdout, _, err := runSplit(t, "", "mode", "back", "--ack")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "carries a record an agent's session closed") || !strings.Contains(stdout, "your own `abcd mode back` ends it") {
		t.Errorf("--ack while a carried record holds printed %q, want it to name the carried record and the back that ends it", stdout)
	}
	var out struct {
		Acknowledged bool `json:"acknowledged"`
		CarriedHolds bool `json:"carried_holds"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "back", "--ack", "--json"), &out); err != nil || out.Acknowledged || !out.CarriedHolds {
		t.Errorf("--ack --json while a carried record holds = %+v, err %v, want carried_holds and nothing acknowledged", out, err)
	}
	if q := queueClosedRead(t); q.Queued != 3 {
		t.Errorf("the --ack changed the record that holds: %+v", q)
	}
}
