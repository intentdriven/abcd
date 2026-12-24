package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestLapsedRecordViewsNameAMissingHomeDir: a record that ended by its time,
// not closed, stops the stop check's watch; bare `abcd mode`, `abcd mode
// queue` and the prompt hook's lapsed line still tell the person that a
// watched directory has gone (iss-2612201912320408).
func TestLapsedRecordViewsNameAMissingHomeDir(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, watchedDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	lapseHere(t)
	so, _, _ := runSplit(t, awayPromptPayload("l1", root, "one"), "hook", "prompt-router")
	if msg := decodePromptHook(t, so).Message; msg != "" {
		t.Fatalf("lapsed, all in place: the person is told %q, want nothing", msg)
	}
	if err := os.Remove(filepath.Join(home, watchedDir)); err != nil {
		t.Fatal(err)
	}
	so, _, _ = runSplit(t, awayPromptPayload("l1", root, "two"), "hook", "prompt-router")
	msg := decodePromptHook(t, so).Message
	if !strings.Contains(msg, "home-folder directories reported missing") || !strings.Contains(msg, "`abcd mode back`") {
		t.Errorf("lapsed with the watched folder gone: the person is told %q; want the lapsed line saying so", msg)
	}
	for _, args := range [][]string{{"mode"}, {"mode", "--list"}, {"mode", "queue"}, {"mode", "queue", "--settled"}} {
		if text := string(runCLI(t, args...)); !strings.Contains(text, watchedGone) {
			t.Errorf("%v on a lapsed record printed %q; want the alarm naming the watched folder", args, text)
		}
		if text := string(runCLI(t, append(args, "--json")...)); !strings.Contains(text, `"home_dirs_alarm"`) {
			t.Errorf("%v --json on a lapsed record printed %q; want home_dirs_alarm", args, text)
		}
	}
}

// TestModeSetAndCloseLinesSayHowTheWatchEnds: the line `abcd mode
// autonomous` prints over a carried watch names how the person ends it, and
// the line an agent's close prints says the watch goes on.
func TestModeSetAndCloseLinesSayHowTheWatchEnds(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, watchedDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	asAgent(t)
	stdout, stderr, err := runSplit(t, "", "mode", "back")
	if err != nil || !strings.Contains(stdout, "watching the home folder") {
		t.Errorf("the agent's mode back: %v stdout %q stderr %q; want it to say the watch goes on", err, stdout, stderr)
	}
	o := autonomy.Options{Home: home, Now: time.Now}
	if err := os.Remove(filepath.Join(home, watchedDir)); err != nil {
		t.Fatal(err)
	}
	_, stderr, err = runSplit(t, "", "mode", "autonomous")
	if err != nil {
		t.Fatalf("mode autonomous again: %v (%s)", err, stderr)
	}
	if !strings.Contains(stderr, "the person's own `abcd mode back`, then setting the mode again") {
		t.Errorf("set over a carried watch: stderr %q; want it to name the way out", stderr)
	}
	// That way out ends the watch.
	if _, err := autonomy.Back(root, autonomy.Caller{}, o); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err = runSplit(t, "", "mode", "autonomous"); err != nil || strings.Contains(stderr, watchedGone) {
		t.Errorf("set after the person's back: %v stderr %q; want nothing carried", err, stderr)
	}
}
