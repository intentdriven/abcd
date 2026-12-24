package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/mode"
)

// hook_away_start_test.go — iss-2612231859162549: a session given the away
// block at its start is told of the mode's end as one sent it by a prompt is.

const awayEnded = "The away mode has ended in this repository"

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

// refusedHook runs a hook with an output that takes nothing.
func refusedHook(t *testing.T, verb, payload string) {
	t.Helper()
	var se bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetOut(closedWriter{})
	cmd.SetErr(&se)
	cmd.SetIn(strings.NewReader(payload))
	cmd.SetArgs([]string{"hook", verb})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("%s: %v\n%s", verb, err, se.String())
	}
}

// anotherCheckout is a second repository abcd manages under the test's home.
func anotherCheckout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitInitAt(t, root)
	root = realPath(t, root)
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(mode.TierRelPath)), 0o700); err != nil {
		t.Fatal(err)
	}
	gitCommitAt(t, root, "the seed of another repository")
	gitAt(t, root, "config", "--local", "user.name", "Alice")
	return root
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

// TestTheEndIsToldOnlyInTheRepositoryOfTheBlock: a session that moves to a
// repository with no away record is not told there that the mode has ended, and
// is told once at home when it has, whatever the other repository's own mode.
func TestTheEndIsToldOnlyInTheRepositoryOfTheBlock(t *testing.T) {
	for _, given := range []string{"a start", "a prompt"} {
		t.Run(given, func(t *testing.T) {
			root := awayCheckout(t)
			other := anotherCheckout(t)
			if a, b := awayStore(t, root).RootSHA(), awayStore(t, other).RootSHA(); a == b {
				t.Fatalf("both repositories have the root commit %s", a)
			}
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			if given == "a start" {
				startUnderAway(t, "g7", root, "startup")
			} else {
				wantWholeBlock(t, "the prompt", promptText(t, "g7", root, "one"))
			}
			elsewhere := func(where string) {
				t.Helper()
				if got := promptText(t, "g7", other, "elsewhere"); strings.Contains(got, awayEnded) || strings.Contains(got, "## AWAY") {
					t.Errorf("%s, in the other repository, the session is told:\n%s", where, got)
				}
			}
			elsewhere("while the mode holds")
			back := promptText(t, "g7", root, "back")
			if given == "a start" {
				wantWholeBlock(t, "back at home", back)
			} else {
				wantStandingLine(t, "back at home", back)
			}

			// The other repository's own mode, set and ended, leaves this one's.
			t.Chdir(other)
			setAway(t)
			wantWholeBlock(t, "the other repository's own block", promptText(t, "g7", other, "two"))
			t.Chdir(root)
			personEndsTheMode(t)
			wantStandingLine(t, "the other repository's, after this one's end", promptText(t, "g7", other, "three"))
			wantEndedOnce(t, "g7", root)
			t.Chdir(other)
			personEndsTheMode(t)
			wantEndedOnce(t, "g7", other)
		})
	}
}

// TestTheBackstopInAnotherRepositoryIsNotLost: where the backstop's prompt comes
// while the session stands in a second repository, the next one at home carries
// the block whole, whatever interval the second one sets.
func TestTheBackstopInAnotherRepositoryIsNotLost(t *testing.T) {
	for name, config := range map[string]string{
		"the default interval":   "",
		"an interval of its own": `{"rules": {"force_refresh_every_n": 7}}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := awayCheckout(t)
			other := anotherCheckout(t)
			if config != "" {
				if err := os.WriteFile(filepath.Join(other, ".abcd", "config.json"), []byte(config), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			wantWholeBlock(t, "prompt 1", promptText(t, "g10", root, "hello"))
			for n := 2; n <= 14; n++ {
				wantStandingLine(t, "prompt "+itoa(n), promptText(t, "g10", root, "hello"))
			}
			if got := promptText(t, "g10", other, "hello"); strings.Contains(got, "## AWAY") || strings.Contains(got, awayEnded) {
				t.Errorf("prompt 15, in the other repository, gives the session:\n%s", got)
			}
			wantWholeBlock(t, "prompt 16, back at home", promptText(t, "g10", root, "hello"))
			wantStandingLine(t, "prompt 17", promptText(t, "g10", root, "hello"))
		})
	}
}

// TestAPromptThatNamesNoRepositoryKeepsTheMarkUnsigned: after a prompt outside
// every repository the next one at home carries the block whole, and the end is
// still told once.
func TestAPromptThatNamesNoRepositoryKeepsTheMarkUnsigned(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	outside := t.TempDir()
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "g9", root, "one"))
	for _, when := range []string{"while the mode holds", "after its end"} {
		if got := promptText(t, "g9", outside, "elsewhere"); strings.Contains(got, awayEnded) || strings.Contains(got, "## AWAY") {
			t.Errorf("%s, outside every repository, the session is told:\n%s", when, got)
		}
		if when == "after its end" {
			break
		}
		wantWholeBlock(t, "back at home", promptText(t, "g9", root, "two"))
		personEndsTheMode(t)
	}
	wantEndedOnce(t, "g9", root)
}

// TestABlockNotDeliveredKeepsAnEarlierOnesMark: where a prompt's block could
// not be written, a session given one before is still told of the end, and one
// that never had one is not, whether a prompt or its start failed to give it.
func TestABlockNotDeliveredKeepsAnEarlierOnesMark(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	startUnderAway(t, "g4", root, "startup")
	refusedHook(t, "prompt-router", awayPromptPayload("g4", root, "one"))
	refusedHook(t, "prompt-router", awayPromptPayload("g5", root, "one"))
	refusedHook(t, "session-start", awayStartPayload("g8", root, "startup"))
	personEndsTheMode(t)
	wantEndedOnce(t, "g4", root)
	for _, session := range []string{"g5", "g8"} {
		if got := promptText(t, session, root, "two"); strings.Contains(got, awayEnded) {
			t.Errorf("%s: a session no block reached is told the mode ended:\n%s", session, got)
		}
	}
}
