package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestASessionSentTheBlockIsToldTheModeEnded: once the person ends the mode, a
// session that was sent the away block is told so on its next prompt, once;
// a session never sent it is told nothing.
func TestASessionSentTheBlockIsToldTheModeEnded(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "x1", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "x1", root, "two"))
	asPersonAtTerminal(t)
	if _, err := runCLIErr(t, "mode", "back"); err != nil {
		t.Fatal(err)
	}
	if got := promptText(t, "x1", root, "three"); !strings.Contains(got, "The away mode has ended") || strings.Contains(got, "stands unchanged") {
		t.Errorf("the prompt after the end gives the session:\n%s", got)
	}
	for where, got := range map[string]string{
		"the prompt after that":    promptText(t, "x1", root, "four"),
		"a session never sent one": promptText(t, "x2", root, "one"),
	} {
		if strings.Contains(got, "The away mode has ended") {
			t.Errorf("%s is told the mode ended:\n%s", where, got)
		}
	}
}

// TestAnUnreadableAwayRecordIsSaidAtThePrompt: with a side file unreadable,
// the prompt tells the person and the session so. The session is not told the
// mode ended by a read that failed; it gets the block whole once the record
// reads again, and is told of an end that comes later.
func TestAnUnreadableAwayRecordIsSaidAtThePrompt(t *testing.T) {
	for _, name := range []string{autonomy.ExtrasFile, autonomy.SettledFile} {
		t.Run(name, func(t *testing.T) {
			root := awayCheckout(t)
			ownHookBudgets(t, 10*time.Second)
			setAway(t)
			wantWholeBlock(t, "the first prompt", promptText(t, "u1", root, "one"))
			path := filepath.Join(awayStore(t, root).Dir(), name)
			held, readErr := os.ReadFile(path)
			unreadable := func(prompt string) {
				t.Helper()
				if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
					t.Fatal(err)
				}
				so, stderr, err := runSplit(t, awayPromptPayload("u1", root, prompt), "hook", "prompt-router")
				if err != nil {
					t.Fatalf("prompt-router: %v\n%s", err, stderr)
				}
				got := decodePromptHook(t, so)
				if !strings.Contains(got.Context, "cannot be read") || !strings.Contains(got.Context, "do not hold") || strings.Contains(got.Context, "has ended") {
					t.Errorf("an unreadable record gives the session:\n%s", got.Context)
				}
				if !strings.Contains(got.Message, "cannot be read") || !strings.Contains(got.Message, "`abcd mode back`") {
					t.Errorf("an unreadable record shows the person %q", got.Message)
				}
				if readErr == nil {
					err = os.WriteFile(path, held, 0o600)
				} else {
					err = os.Remove(path)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			unreadable("two")
			wantWholeBlock(t, "the record reads again", promptText(t, "u1", root, "three"))
			unreadable("four")
			asPersonAtTerminal(t)
			if _, err := runCLIErr(t, "mode", "back"); err != nil {
				t.Fatal(err)
			}
			if got := promptText(t, "u1", root, "five"); !strings.Contains(got, "The away mode has ended") {
				t.Errorf("the end after an unreadable read is not told:\n%s", got)
			}
		})
	}
}
