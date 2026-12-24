package matrix

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// The tests in this file are iss-2612222330295177 in a run's records: opencode
// prints nothing of what a sub-agent spends, so a stream that shows a task call
// ends a capped copy, and marks a copy's cost as a floor.

// taskCall is opencode's run mode showing its task tool's finished call.
const taskCall = `{"type":"tool_use","sessionID":"ses_1","part":{"type":"tool","tool":"task","state":{"status":"completed"}}}`

// TestACappedCopyWhoseStreamShowsATaskCallIsEnded: a task call with a parent
// that reports a step far under the cap ends the copy, which did not run, its
// cost a floor.
func TestACappedCopyWhoseStreamShowsATaskCallIsEnded(t *testing.T) {
	r, home, m, rec, _ := checkLab(t)
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	l := testLauncher(r, home, m, launchCell(t, home, "#!/bin/sh\necho '"+spentStep+"'\necho '"+taskCall+"'\nexec /bin/sleep 300\n"))
	l.limit = 30 * time.Second
	if _, err := l.launch(context.Background(), rec.RunID, &key, nil); err != nil {
		t.Fatal(err)
	}
	got, ok := trialOf(t, r, m, rec, key)
	if !ok || got.Status != StatusNotStarted || !strings.Contains(got.Reason, "sub-agent") || !strings.Contains(asJSONText(t, got), `"cost_floor":true`) {
		t.Fatalf("the copy that gave work to a sub-agent = %s; want it ended by the cap, saying why, its cost a floor", asJSONText(t, got))
	}
}

// TestACopyWhoseStreamShowsATaskCallSaysItsCostIsAFloor: a copy that ran to its
// end with a task call in its transcript says its cost is a floor.
func TestACopyWhoseStreamShowsATaskCallSaysItsCostIsAFloor(t *testing.T) {
	r, home, m, rec, _ := checkLab(t)
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	out := servedOutcome()
	out.Receipt.Route.Ran = runner.OpenCode
	f := &fakeCell{outs: []runner.Outcome{out}, answer: []byte(`{"schema_version": 1, "outcome": "failed", "reason": "no"}`),
		transcript: func(runner.Request) string { return taskCall + "\n" }}
	if _, err := launchOne(t, testLauncher(r, home, m, f.dispatch), rec, key); err != nil {
		t.Fatal(err)
	}
	got, ok := trialOf(t, r, m, rec, key)
	if !ok || !strings.Contains(asJSONText(t, got), `"cost_floor":true`) {
		t.Fatalf("the copy that gave work to a sub-agent = %s; want its cost a floor", asJSONText(t, got))
	}
}

// TestACopyThatEndedInsideAStepSaysItsCostIsAFloor: a transcript whose last
// step has no end shows a step no one reported the cost of, however the copy
// ended.
func TestACopyThatEndedInsideAStepSaysItsCostIsAFloor(t *testing.T) {
	r, home, m, rec, _ := checkLab(t)
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	out := servedOutcome()
	out.Receipt.Route.Ran = runner.OpenCode
	f := &fakeCell{outs: []runner.Outcome{out}, answer: []byte(`{"schema_version": 1, "outcome": "failed", "reason": "no"}`),
		transcript: func(runner.Request) string { return stepBegun + "\n" + spentStep + "\n" + stepBegun + "\n" }}
	if _, err := launchOne(t, testLauncher(r, home, m, f.dispatch), rec, key); err != nil {
		t.Fatal(err)
	}
	got, ok := trialOf(t, r, m, rec, key)
	if !ok || !strings.Contains(asJSONText(t, got), `"cost_floor":true`) {
		t.Fatalf("the copy that ended inside a step = %s; want its cost a floor", asJSONText(t, got))
	}
}
