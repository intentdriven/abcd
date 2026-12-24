package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// mode_ended_test.go — iss-2612222328489228: what the person and a session are
// told once an agent's session has ended the away mode.

// TestPromptAfterAnAgentEndsTheMode: the line that stands for the away block
// goes no further; every session's prompt says that the away checks no longer
// hold, and the person's line says who ended the mode, when and how many steps
// wait, until the person acknowledges the record.
func TestPromptAfterAnAgentEndsTheMode(t *testing.T) {
	root := awayForQueue(t)
	ownHookBudgets(t, 10*time.Second)
	autoQueueMode(t, false)
	wantWholeBlock(t, "the first prompt", promptText(t, "e1", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "e1", root, "two"))

	asAgent(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "sess-ended")
	for _, args := range [][]string{{"mode", "queue", "approve the thing"}, {"mode", "back"}} {
		if _, err := runCLIErr(t, args...); err != nil {
			t.Fatal(err)
		}
	}
	prompt := func(session string) promptHookOut {
		t.Helper()
		so, stderr, err := runSplit(t, awayPromptPayload(session, root, "after"), "hook", "prompt-router")
		if err != nil {
			t.Fatalf("prompt-router: %v\n%s", err, stderr)
		}
		return decodePromptHook(t, so)
	}
	// The session sent the block, and one that was never sent it.
	for _, session := range []string{"e1", "e2"} {
		got := prompt(session)
		if strings.Contains(got.Context, "stands unchanged") || strings.Contains(got.Context, "## AWAY") {
			t.Errorf("%s: the away block still stands after the end:\n%s", session, got.Context)
		}
		if !strings.Contains(got.Context, "The away mode has ended") || !strings.Contains(got.Context, "no longer hold") {
			t.Errorf("%s: the session is not told the away checks no longer hold:\n%s", session, got.Context)
		}
		for _, want := range []string{"an agent's session", "sess-ended", "ended the away mode at ", "1 step queued", "`abcd mode`"} {
			if !strings.Contains(got.Message, want) {
				t.Errorf("%s: the person's line misses %q: %q", session, want, got.Message)
			}
		}
	}

	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back", "--ack"); err != nil {
		t.Fatal(err)
	}
	if got := prompt("e1"); strings.Contains(got.Context, "The away mode has ended") || strings.Contains(got.Message, "ended the away mode") {
		t.Errorf("after the acknowledgement the prompt still says it ended: %q / %q", got.Message, got.Context)
	}
}

// TestModeBackWithAnUnreadableSideFile: once an agent's session has closed the
// record and a file beside it no longer reads, the person's `abcd mode back`
// prints the open steps and says which file to move out before --ack.
func TestModeBackWithAnUnreadableSideFile(t *testing.T) {
	for _, name := range []string{autonomy.ExtrasFile, autonomy.SettledFile} {
		t.Run(name, func(t *testing.T) {
			agentClosedQueue(t)
			path := filepath.Join(awayStore(t, mustGetwd(t)).Dir(), name)
			if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
				t.Fatal(err)
			}
			asPersonAtTerminal(t)
			stdout, stderr, err := runSplit(t, "", "mode", "back")
			if err != nil {
				t.Fatalf("mode back: %v\n%s", err, stderr)
			}
			for _, want := range []string{"first", "third", "approve the embargo close", "move " + name + " out of ", "then run `abcd mode back --ack`"} {
				if !strings.Contains(stdout, want) {
					t.Errorf("mode back misses %q:\n%s", want, stdout)
				}
			}
			for _, untrue := range []string{"gone or unreadable", "setting the mode again carries"} {
				if strings.Contains(stdout, untrue) {
					t.Errorf("mode back says %q while %s does not read:\n%s", untrue, name, stdout)
				}
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if stdout, stderr, err = runSplit(t, "", "mode", "back", "--ack"); err != nil || !strings.Contains(stdout, "acknowledged") {
				t.Errorf("--ack with %s moved out: %q, err %v\n%s", name, stdout, err, stderr)
			}
		})
	}
}
