package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// mode_back_agent_test.go — iss-2612222328489228: `abcd mode back` from an
// agent's session is not refused, but the record it closes stays in front of
// the person, in bare `abcd mode` and `abcd mode queue`, and is carried by a
// new `abcd mode autonomous`, until the person runs `abcd mode back --ack` at
// their own terminal.

// closedByAgentView is what bare `abcd mode --json` and `abcd mode queue
// --json` carry of a record an agent's session closed.
type closedByAgentView struct {
	ClosedBy   string `json:"closed_by"`
	ClosedFrom string `json:"closed_from"`
	Session    string `json:"session"`
	Queued     int    `json:"queued"`
	Steps      []struct {
		Step string `json:"step"`
		Act  string `json:"act"`
	} `json:"steps"`
	Settled []struct {
		Step string `json:"step"`
		By   string `json:"by"`
	} `json:"settled"`
	// Lines are every line `abcd mode back` printed of the record: its
	// steps, hand-backs and stops.
	Lines []string `json:"lines"`
}

type modeClosedJSON struct {
	Away          json.RawMessage    `json:"away"`
	ClosedByAgent *closedByAgentView `json:"closed_by_agent"`
}

type queueClosedJSON struct {
	Queued        int      `json:"queued"`
	Steps         []string `json:"steps"`
	Acts          []string `json:"acts"`
	ClosedByAgent *struct {
		ClosedBy string `json:"closed_by"`
		Session  string `json:"session"`
	} `json:"closed_by_agent"`
}

func modeClosedRead(t *testing.T) modeClosedJSON {
	t.Helper()
	var got modeClosedJSON
	if err := json.Unmarshal(runCLI(t, "mode", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func queueClosedRead(t *testing.T) queueClosedJSON {
	t.Helper()
	var got queueClosedJSON
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--json"), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// agentClosedQueue sets the mode, queues three steps and one under an act
// from an agent's session, settles the second, and ends the mode from that
// session.
func agentClosedQueue(t *testing.T) (backOut string) {
	t.Helper()
	awayForQueue(t)
	autoQueueMode(t, false)
	asAgent(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-1222")
	h := queueThree(t)
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[1], "--by", "dcn-2612221200000001"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIErr(t, "mode", "queue", "approve the embargo close", "--act", "embargo-approve"); err != nil {
		t.Fatal(err)
	}
	// A hand-back and a stop, which the record holds beside its steps.
	root := mustGetwd(t)
	st := awayStore(t, root)
	now := time.Now()
	if ok, err := st.RecordHandBack("feat/handed", "0123456789abcdef", "the forge's conflict", now); err != nil || !ok {
		t.Fatalf("record a hand-back: %v %v", ok, err)
	}
	if ok, err := st.RecordStop(autonomy.Stop{Kind: autonomy.StopWorkOwed, Detail: "feat/stopped-on"}, now); err != nil || !ok {
		t.Fatalf("record a stop: %v %v", ok, err)
	}
	stdout, stderr, err := runSplit(t, "", "mode", "back")
	if err != nil {
		t.Fatalf("mode back from an agent's session is refused: %v\n%s", err, stderr)
	}
	return stdout
}

// TestModeBackFromAnAgentLeavesItsStepsInFrontOfThePerson: the in-session
// `abcd mode back` still ends the mode, and says the record waits for the
// person's acknowledgement; bare `abcd mode` and `abcd mode queue` then show
// its open, classed and settled steps and who closed it, and setting the
// mode again carries the steps.
func TestModeBackFromAnAgentLeavesItsStepsInFrontOfThePerson(t *testing.T) {
	backOut := agentClosedQueue(t)
	if !strings.Contains(backOut, "queued: first") || !strings.Contains(backOut, "abcd mode back --ack") {
		t.Errorf("mode back from an agent's session printed %q, want the steps and the acknowledgement it waits for", backOut)
	}

	got := modeClosedRead(t)
	c := got.ClosedByAgent
	if c == nil {
		t.Fatalf("bare mode --json carries no closed_by_agent after an agent's mode back")
	}
	if c.ClosedBy != "Alice" || c.ClosedFrom == "" || c.Session != "sess-1222" || c.Queued != 3 || len(c.Steps) != 3 || len(c.Settled) != 1 {
		t.Errorf("closed_by_agent = %+v, want Alice, a copy, the session, three open steps and one settled", c)
	}
	if len(c.Steps) == 3 && c.Steps[2].Act != "embargo-approve" {
		t.Errorf("the classed step lost its class: %+v", c.Steps)
	}
	if len(c.Settled) == 1 && (c.Settled[0].Step != "second" || c.Settled[0].By != "dcn-2612221200000001") {
		t.Errorf("settled = %+v", c.Settled)
	}
	stdout, _, err := runSplit(t, "", "mode")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"first", "second", "third", "approve the embargo close", "Alice", "abcd mode back --ack",
		"handed back: feat/handed", "the forge's conflict", "stopped with work owed: feat/stopped-on"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("bare mode misses %q:\n%s", want, stdout)
		}
	}
	if !slices.ContainsFunc(c.Lines, func(l string) bool { return strings.HasPrefix(l, "handed back: feat/handed") }) ||
		!slices.ContainsFunc(c.Lines, func(l string) bool { return strings.HasPrefix(l, "stopped with work owed: feat/stopped-on") }) {
		t.Errorf("closed_by_agent.lines = %q, want the hand-back and the stop", c.Lines)
	}

	q := queueClosedRead(t)
	if q.Queued != 3 || strings.Join(q.Steps, "|") != "first|third|approve the embargo close" || q.ClosedByAgent == nil || q.ClosedByAgent.Session != "sess-1222" {
		t.Errorf("mode queue --json = %+v, want the three open steps and who closed the record", q)
	}
	var settled struct {
		Count int `json:"count"`
	}
	if err := json.Unmarshal(runCLI(t, "mode", "queue", "--settled", "--json"), &settled); err != nil {
		t.Fatal(err)
	}
	if settled.Count != 1 {
		t.Errorf("mode queue --settled counts %d, want the settled step shown", settled.Count)
	}
	stdout, _, err = runSplit(t, "", "mode", "queue")
	if err != nil || !strings.Contains(stdout, "first") || !strings.Contains(stdout, "abcd mode back --ack") ||
		!strings.Contains(stdout, "handed back: feat/handed") || !strings.Contains(stdout, "stopped with work owed: feat/stopped-on") {
		t.Errorf("mode queue %q, err %v, want the steps, the hand-back, the stop and the acknowledgement", stdout, err)
	}

	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	q = queueClosedRead(t)
	if q.Queued != 3 || q.ClosedByAgent != nil {
		t.Errorf("set again over the agent-closed record: %+v, want its three open steps carried into the record that holds", q)
	}
	rec := readAway(t, mustGetwd(t))
	if len(rec.HandedBack) != 1 || rec.HandedBack[0].Branch != "feat/handed" || len(rec.Stops) != 1 || rec.Stops[0].Detail != "feat/stopped-on" {
		t.Errorf("set again: hand-backs %+v, stops %+v, want the agent-closed record's carried", rec.HandedBack, rec.Stops)
	}
}

// TestModeBackAckIsThePersonsAtTheirOwnTerminal: `abcd mode back --ack`
// from an agent's session, or a run stage, exits 3 and writes nothing; from
// the person's terminal it acknowledges the record, which then shows no
// more, and setting the mode again starts an empty queue.
func TestModeBackAckIsThePersonsAtTheirOwnTerminal(t *testing.T) {
	agentClosedQueue(t)
	_, err := runCLIErr(t, "mode", "back", "--ack")
	if err == nil || exitCodeOf(err) != 3 || !strings.Contains(err.Error(), "CLAUDECODE") {
		t.Fatalf("an agent's --ack: err = %v, want exit 3 naming the marker", err)
	}
	asPerson(t)
	t.Setenv("ABCD_STAGE_EXAMPLE", "1")
	if _, err := runCLIErr(t, "mode", "back", "--ack"); err == nil || exitCodeOf(err) != 3 {
		t.Fatalf("a stage's --ack: err = %v, want exit 3", err)
	}
	if modeClosedRead(t).ClosedByAgent == nil {
		t.Fatal("a refused --ack acknowledged the record")
	}

	asPersonAtTerminal(t)
	stdout, stderr, err := runSplit(t, "", "mode", "back", "--ack")
	if err != nil {
		t.Fatalf("the person's --ack: %v\n%s", err, stderr)
	}
	if !strings.Contains(stdout, "acknowledged") || !strings.Contains(stdout, "first") {
		t.Errorf("--ack printed %q, want the acknowledged record's steps", stdout)
	}
	if got := modeClosedRead(t); got.ClosedByAgent != nil {
		t.Errorf("bare mode still shows an acknowledged record: %+v", got.ClosedByAgent)
	}
	if q := queueClosedRead(t); q.Queued != 0 || q.ClosedByAgent != nil {
		t.Errorf("mode queue after the acknowledgement = %+v, want none", q)
	}
	stdout, _, err = runSplit(t, "", "mode", "back", "--ack")
	if err != nil || !strings.Contains(stdout, "nothing to acknowledge") {
		t.Errorf("a second --ack: %q, err %v, want nothing to acknowledge", stdout, err)
	}
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	if q := queueClosedRead(t); q.Queued != 0 {
		t.Errorf("set again after the acknowledgement carried %d steps", q.Queued)
	}
}

// TestModeBackByThePersonNeedsNoAck: a record the person closed at their
// own terminal shows nothing afterwards and asks for no acknowledgement.
func TestModeBackByThePersonNeedsNoAck(t *testing.T) {
	awayForQueue(t)
	autoQueueMode(t, false)
	asPersonAtTerminal(t)
	queueThree(t)
	stdout, _, err := runSplit(t, "", "mode", "back")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stdout, "--ack") {
		t.Errorf("the person's own mode back asks for an acknowledgement:\n%s", stdout)
	}
	if got := modeClosedRead(t); got.ClosedByAgent != nil {
		t.Errorf("bare mode shows a record the person closed: %+v", got.ClosedByAgent)
	}
	if q := queueClosedRead(t); q.Queued != 0 || q.ClosedByAgent != nil {
		t.Errorf("mode queue after the person's mode back = %+v, want none", q)
	}
}
