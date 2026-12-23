package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// hook_away_start_test.go — iss-2612231859162549: a session given the away
// block at its start is told of the mode's end as one sent it by a prompt is.

const awayEnded = "The away mode has ended"

// startUnderAway runs the two hooks of a session's start in the order
// hooks/session-start.sh runs them, the reset last, and returns the first's
// output.
func startUnderAway(t *testing.T, session, root, source string) string {
	t.Helper()
	payload := awayStartPayload(session, root, source)
	so, stderr, err := runSplit(t, payload, "hook", "session-start")
	if err != nil {
		t.Fatalf("session-start: %v\n%s", err, stderr)
	}
	if _, stderr, err := runSplit(t, payload, "hook", "prompt-router-reset"); err != nil {
		t.Fatalf("prompt-router-reset: %v\n%s", err, stderr)
	}
	return so
}

// refusedPrompt runs the prompt hook with an output that takes nothing.
func refusedPrompt(t *testing.T, session, root, prompt string) {
	t.Helper()
	var se bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(closedWriter{})
	cmd.SetErr(&se)
	cmd.SetIn(strings.NewReader(awayPromptPayload(session, root, prompt)))
	cmd.SetArgs([]string{"hook", "prompt-router"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("prompt-router: %v\n%s", err, se.String())
	}
}

func personEndsTheMode(t *testing.T) {
	t.Helper()
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
}

// wantEndedOnce checks that the session's next prompt says the mode has ended
// and the one after it does not.
func wantEndedOnce(t *testing.T, session, root string) {
	t.Helper()
	if got := promptText(t, session, root, "after the end"); !strings.Contains(got, awayEnded) {
		t.Errorf("%s: the first prompt after the end does not say so:\n%s", session, got)
	}
	if got := promptText(t, session, root, "later"); strings.Contains(got, awayEnded) {
		t.Errorf("%s: the end is told a second time:\n%s", session, got)
	}
}

// TestASessionGivenTheBlockAtItsStartIsToldTheModeEnded: the person ends the
// mode between a session's start and its first prompt.
func TestASessionGivenTheBlockAtItsStartIsToldTheModeEnded(t *testing.T) {
	for _, source := range []string{"startup", "resume", "compact"} {
		t.Run(source, func(t *testing.T) {
			root := awayCheckout(t)
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			if source != "startup" {
				wantWholeBlock(t, "a prompt before the start", promptText(t, "g1", root, "one"))
			}
			if source == "compact" {
				payload, _ := json.Marshal(map[string]string{"session_id": "g1", "cwd": root, "hook_event_name": "PreCompact"})
				if _, _, err := runSplit(t, string(payload), "hook", "prompt-router-reset"); err != nil {
					t.Fatal(err)
				}
			}
			assertAwayBlock(t, "the start", startUnderAway(t, "g1", root, source))
			personEndsTheMode(t)
			wantEndedOnce(t, "g1", root)
		})
	}
}

// TestAResetAfterTheEndStillLeavesItToBeTold: the person ends the mode, and the
// session a prompt sent the block is resumed or compacted before its next one.
func TestAResetAfterTheEndStillLeavesItToBeTold(t *testing.T) {
	for _, source := range []string{"resume", "compact"} {
		t.Run(source, func(t *testing.T) {
			root := awayCheckout(t)
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			wantWholeBlock(t, "the prompt", promptText(t, "g6", root, "one"))
			personEndsTheMode(t)
			if source == "compact" {
				payload, _ := json.Marshal(map[string]string{"session_id": "g6", "cwd": root, "hook_event_name": "PreCompact"})
				if _, _, err := runSplit(t, string(payload), "hook", "prompt-router-reset"); err != nil {
					t.Fatal(err)
				}
			}
			startUnderAway(t, "g6", root, source)
			wantEndedOnce(t, "g6", root)
		})
	}
}

// TestASessionStartedInTheModeStillGetsTheBlockWhole: the start's mark signs no
// block, so the first prompt carries it whole and the second names it.
func TestASessionStartedInTheModeStillGetsTheBlockWhole(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	startUnderAway(t, "g2", root, "startup")
	wantWholeBlock(t, "the first prompt", promptText(t, "g2", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "g2", root, "two"))
}

// TestASessionStartedAfterTheEndIsToldNothing: a start that gave no block
// leaves no mark.
func TestASessionStartedAfterTheEndIsToldNothing(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	personEndsTheMode(t)
	startUnderAway(t, "g3", root, "startup")
	if got := promptText(t, "g3", root, "one"); strings.Contains(got, awayEnded) {
		t.Errorf("a session never given the block is told the mode ended:\n%s", got)
	}
}

// TestABlockNotDeliveredKeepsAnEarlierOnesMark: where a prompt's block could
// not be written, a session given one before is still told of the end, and one
// that never had one is not.
func TestABlockNotDeliveredKeepsAnEarlierOnesMark(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	startUnderAway(t, "g4", root, "startup")
	refusedPrompt(t, "g4", root, "one")
	refusedPrompt(t, "g5", root, "one")
	personEndsTheMode(t)
	wantEndedOnce(t, "g4", root)
	if got := promptText(t, "g5", root, "two"); strings.Contains(got, awayEnded) {
		t.Errorf("a session no block reached is told the mode ended:\n%s", got)
	}
}
