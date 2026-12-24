package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// mode_back_agent_round2_test.go — the review's round 1 on
// iss-2612222328489228, through the verbs.

// modeBackAnswerLines counts the answers log's mode-back lines.
func modeBackAnswerLines(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(mustGetwd(t), filepath.FromSlash(autonomy.AnswersRelPath)))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Count(raw, []byte(`"verb":"mode-back"`))
}

// TestAnAgentsModeBackLogsNoHandBack: an agent's close logs nothing; the
// person's acknowledgement logs each open step once, and a second
// acknowledgement nothing more.
func TestAnAgentsModeBackLogsNoHandBack(t *testing.T) {
	agentClosedQueue(t)
	if n := modeBackAnswerLines(t); n != 0 {
		t.Fatalf("an agent's mode back logged %d hand-backs, want none", n)
	}
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back", "--ack"); err != nil {
		t.Fatal(err)
	}
	if n := modeBackAnswerLines(t); n != 3 {
		t.Fatalf("the person's --ack logged %d hand-backs, want the three open steps", n)
	}
	if _, err := runCLIErr(t, "mode", "back", "--ack"); err != nil {
		t.Fatal(err)
	}
	if n := modeBackAnswerLines(t); n != 3 {
		t.Fatalf("a second --ack took the log to %d lines, want 3", n)
	}
}

// TestACarriedStepIsLoggedOnceWhenThePersonEndsIt: an agent's close, the
// mode set again, the person's own close: each open step is logged once.
func TestACarriedStepIsLoggedOnceWhenThePersonEndsIt(t *testing.T) {
	agentClosedQueue(t)
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
	if n := modeBackAnswerLines(t); n != 3 {
		t.Fatalf("the log holds %d hand-backs for three carried steps, want 3", n)
	}
}

// TestModeQueueSettleInAnAgentClosedRecord: a handle the listing shows for
// an agent-closed record settles its step.
func TestModeQueueSettleInAnAgentClosedRecord(t *testing.T) {
	agentClosedQueue(t)
	asPersonAtTerminal(t)
	_, _, h := queueListing(t)
	if len(h) != 3 {
		t.Fatalf("handles %v, want three", h)
	}
	if _, err := runCLIErr(t, "mode", "queue", "--settle", h[0], "--by", "done at the desk"); err != nil {
		t.Fatalf("settling a listed step of an agent-closed record: %v", err)
	}
	if steps, _, _ := queueListing(t); strings.Join(steps, "|") != "third|approve the embargo close" {
		t.Errorf("open steps after the settle = %v", steps)
	}
}

// TestModeQueueSettledPrintsTheShedLineOnce: an agent-closed record with
// settled steps let go says so once in the settled listing.
func TestModeQueueSettledPrintsTheShedLineOnce(t *testing.T) {
	agentClosedQueue(t)
	root := mustGetwd(t)
	if _, err := awayStore(t, root).Update(func(cur *autonomy.Record) (*autonomy.Record, error) {
		cur.ShedSettled = 2
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runSplit(t, "", "mode", "queue", "--settled")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(stdout, "settled steps, with no act class"); n != 1 {
		t.Errorf("the shed line is printed %d times, want once:\n%s", n, stdout)
	}
}

// TestALapsedRecordCarriedFromAnAgentStaysInBareMode: the mode set again
// over an agent-closed record and lapsed unread still shows the steps and
// who closed the earlier record in bare `abcd mode`.
func TestALapsedRecordCarriedFromAnAgentStaysInBareMode(t *testing.T) {
	agentClosedQueue(t)
	if _, err := runCLIErr(t, "mode", "autonomous"); err != nil {
		t.Fatal(err)
	}
	root := mustGetwd(t)
	if _, err := awayStore(t, root).Update(func(cur *autonomy.Record) (*autonomy.Record, error) {
		cur.Start = time.Now().Add(-2 * time.Hour).Truncate(time.Second)
		cur.Until = time.Now().Add(-time.Hour).Truncate(time.Second)
		return cur, nil
	}); err != nil {
		t.Fatal(err)
	}
	got := modeClosedRead(t)
	c := got.ClosedByAgent
	if c == nil || c.Queued != 3 || c.Session != "sess-1222" || len(c.Lines) == 0 {
		t.Fatalf("bare mode over a lapsed carried record: %+v, want the three steps and the agent's closing", c)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(runCLI(t, "mode", "--json"), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["away"]; ok {
		t.Errorf("a lapsed record reads as away: %s", raw["away"])
	}
}

// TestTheCloseAndItsLimitAreNamed: an agent's close says what empties a
// carried queue, and the verb's help names the known limit for the close.
func TestTheCloseAndItsLimitAreNamed(t *testing.T) {
	backOut := agentClosedQueue(t)
	if !strings.Contains(backOut, "what empties a carried queue") {
		t.Errorf("an agent's mode back printed %q, want what empties a carried queue", backOut)
	}
	back := findByPath(NewRootCommand(), []string{"mode", "back"})
	if back == nil {
		t.Fatal("no mode back command")
	}
	help := back.Long
	if h := strings.Join(strings.Fields(help), " "); !strings.Contains(h, "not both a terminal, as `abcd decide --reviewed` judges") || !strings.Contains(h, "a process at a terminal with no marker set passes as the person's") {
		t.Errorf("mode back --help does not name the close's known limit:\n%s", help)
	}
}
