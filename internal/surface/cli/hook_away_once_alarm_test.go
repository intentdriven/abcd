package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestAwayAlarmAfterTheBlockWasSentOnce: the away block goes whole once and is
// then named in one line, and that holds back no alarm of a watched
// home-folder directory gone (iss-2612201912320408). While the window holds,
// the stop check raises it at the end of the turn it is found in; once the
// window has ended, the next prompt carries the lapsed lines, though the
// block was sent only three prompts before.
func TestAwayAlarmAfterTheBlockWasSentOnce(t *testing.T) {
	root := awayCheckout(t)
	ownHookBudgets(t, 10*time.Second)
	dir := filepath.Join(os.Getenv("HOME"), ".config")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	owed := autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	fakeOwed(t, &owed)
	setAway(t)
	wantWholeBlock(t, "the first prompt", promptText(t, "a1", root, "one"))
	wantStandingLine(t, "the second prompt", promptText(t, "a1", root, "two"))

	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	out, so, _ := runStop(t, stopHookPayload(t, "a1", root, false, "Done."))
	if out.Decision != "block" || !strings.Contains(out.Reason, `"~/.config" (gone)`) {
		t.Errorf("the turn's end after the directory went: %s; want the alarm in the held reason", so)
	}
	wantStandingLine(t, "the third prompt, the window holding", promptText(t, "a1", root, "three"))

	if _, err := awayStore(t, root).Update(func(r *autonomy.Record) (*autonomy.Record, error) {
		r.Until, r.OpenEnded = time.Now().Add(-time.Second), false
		return r, nil
	}); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := runSplit(t, awayPromptPayload("a1", root, "four"), "hook", "prompt-router")
	if err != nil {
		t.Fatalf("prompt-router: %v\n%s", err, stderr)
	}
	got := decodePromptHook(t, stdout)
	if !strings.Contains(got.Context, "The away window ended at ") || strings.Contains(got.Context, "stands unchanged") {
		t.Errorf("the prompt after the window ended gives the session:\n%s", got.Context)
	}
	if !strings.Contains(got.Message, "watched home-folder directories reported missing") {
		t.Errorf("the prompt after the window ended shows the person %q; want the missing directories named", got.Message)
	}
}
