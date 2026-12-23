package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// configGone is the alarm's words for ~/.config removed.
const configGone = `"~/.config" (gone)`

// TestHookStopWatchesARecordAnAgentClosed: after an agent's session ends
// the away mode, the stop check goes on reading the watched directories
// until the person acknowledges the close (iss-2612201912320408).
func TestHookStopWatchesARecordAnAgentClosed(t *testing.T) {
	root := awayCheckout(t)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, ".config"), 0o700); err != nil {
		t.Fatal(err)
	}
	pinStopClock(t, stopTestNow, time.UTC)
	owed := autonomy.Owed{}
	fakeOwed(t, &owed)
	setAwayAt(t, root, stopTestNow.Add(-time.Hour), false)
	o := autonomy.Options{Home: home, Now: func() time.Time { return stopTestNow.Add(-time.Minute) }}
	if _, err := autonomy.Back(root, autonomy.Caller{Agent: "CLAUDECODE"}, o); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	out, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done."))
	if !strings.Contains(out.SystemMessage, configGone) || !strings.Contains(se, configGone) {
		t.Errorf("agent-closed, ~/.config gone: stdout %q stderr %q; want the alarm naming it", so, se)
	}
	if ack := "`abcd mode back --ack`"; !strings.Contains(out.SystemMessage, ack) || !strings.Contains(se, ack) {
		t.Errorf("agent-closed, ~/.config gone: stdout %q stderr %q; want the command that ends the check named", so, se)
	}
	if _, err := autonomy.Acknowledge(root, autonomy.Caller{}, o); err != nil {
		t.Fatal(err)
	}
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.")); so != "" || strings.Contains(se, "home folder") {
		t.Errorf("acknowledged: stdout %q stderr %q; want silence", so, se)
	}
}

// homeDirsJSON is what the views' --json carry of the watched directories.
type homeDirsJSON struct {
	Away *struct {
		HomeDirsAlarm string `json:"home_dirs_alarm"`
	} `json:"away"`
	ClosedByAgent *struct {
		HomeDirsAlarm string `json:"home_dirs_alarm"`
	} `json:"closed_by_agent"`
}

func homeDirsRead(t *testing.T, args ...string) homeDirsJSON {
	t.Helper()
	var got homeDirsJSON
	if err := json.Unmarshal(runCLI(t, append(args, "--json")...), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// TestModeShowsAMissingHomeDirWhileAway: bare `abcd mode` names a watched
// directory that has gone while the away mode holds.
func TestModeShowsAMissingHomeDirWhileAway(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, ".config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	if got := homeDirsRead(t, "mode"); got.Away == nil || got.Away.HomeDirsAlarm != "" {
		t.Fatalf("all in place: %+v; want the away view with no alarm", got)
	}
	if err := os.Remove(filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	if got := homeDirsRead(t, "mode"); got.Away == nil || !strings.Contains(got.Away.HomeDirsAlarm, configGone) {
		t.Errorf("~/.config gone: --json %+v; want away.home_dirs_alarm naming it", got.Away)
	}
	if text := string(runCLI(t, "mode")); !strings.Contains(text, configGone) {
		t.Errorf("~/.config gone: abcd mode printed %q; want the alarm naming it", text)
	}
}

// TestModeViewsOfAnAgentsCloseNameAMissingHomeDir: while a record an
// agent's session closed waits for the person, bare `abcd mode`, `abcd mode
// queue`, a second `abcd mode back` and the person's `abcd mode back --ack`
// each name the watched directory that had gone; after the acknowledgement
// none does.
func TestModeViewsOfAnAgentsCloseNameAMissingHomeDir(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	home := os.Getenv("HOME")
	if err := os.Mkdir(filepath.Join(home, ".config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runSplit(t, "", "mode", "autonomous"); err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	if err := os.Remove(filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	asAgent(t)
	if stdout, stderr, err := runSplit(t, "", "mode", "back"); err != nil || !strings.Contains(stdout, configGone) {
		t.Fatalf("the agent's mode back: %v stdout %q stderr %q; want the alarm", err, stdout, stderr)
	}
	for _, args := range [][]string{{"mode"}, {"mode", "queue"}} {
		if got := homeDirsRead(t, args...); got.ClosedByAgent == nil || !strings.Contains(got.ClosedByAgent.HomeDirsAlarm, configGone) {
			t.Errorf("%v --json after the agent's close: %+v; want closed_by_agent.home_dirs_alarm naming ~/.config", args, got.ClosedByAgent)
		}
		if text := string(runCLI(t, args...)); !strings.Contains(text, configGone) {
			t.Errorf("%v after the agent's close printed %q; want the alarm naming ~/.config", args, text)
		}
	}
	if stdout, stderr, err := runSplit(t, "", "mode", "back"); err != nil || !strings.Contains(stdout, configGone) {
		t.Errorf("mode back again: %v stdout %q stderr %q; want the alarm still", err, stdout, stderr)
	}
	asPersonAtTerminal(t)
	ack, err := runCLIErr(t, "mode", "back", "--ack")
	if stdout := string(ack); err != nil || !strings.Contains(stdout, configGone) || !strings.Contains(stdout, "When the away mode was closed") {
		t.Errorf("mode back --ack: %v stdout %q; want what was missing at the close and now", err, ack)
	}
	if got := homeDirsRead(t, "mode"); got.ClosedByAgent != nil || got.Away != nil {
		t.Errorf("acknowledged: %+v; want neither view", got)
	}
}
