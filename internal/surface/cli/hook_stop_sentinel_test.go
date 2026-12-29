package cli

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestModeAutonomousSaysWhenTheSentinelIsNotLaid: a sentinel that cannot be
// laid leaves the mode set and the check off, and the person is told so on
// stderr; a sentinel laid says nothing.
func TestModeAutonomousSaysWhenTheSentinelIsNotLaid(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	// A plain file where the sentinels' folder goes: the folder cannot be
	// made, so the sentinel cannot be laid.
	blocker := abcdhome.Path(os.Getenv("HOME"), "away-sentinels")
	if err := os.MkdirAll(abcdhome.Path(os.Getenv("HOME")), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocker, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, stderr, err := runSplit(t, "", "mode", "autonomous", "--until", "09:00")
	if err != nil {
		t.Fatalf("mode autonomous: %v (%s)", err, stderr)
	}
	if !strings.Contains(stderr, "sentinel could not be laid") {
		t.Errorf("sentinel not laid: stderr %q; want one line saying so", stderr)
	}
	if readAway(t, root).SentinelLaid {
		t.Error("the record claims a sentinel that was not laid")
	}

	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err = runSplit(t, "", "mode", "autonomous", "--until", "09:00"); err != nil || strings.Contains(stderr, "sentinel") {
		t.Errorf("sentinel laid: err %v stderr %q; want silence about it", err, stderr)
	}
}

// TestHookStopSentinelAlarm:the away mode lays a sentinel under abcd's home
// as it begins, and the stop check, while the mode holds, says loudly when
// that file has gone: part of the home folder may have been deleted
// (iss-2612170710530084, the retrospective's fix 6). It says so to the person
// on an allowed stop and to the agent on a held one, and never once the
// person has ended the mode.
func TestHookStopSentinelAlarm(t *testing.T) {
	root := awayCheckout(t)
	pinStopClock(t, stopTestNow, time.UTC)
	owed := autonomy.Owed{}
	fakeOwed(t, &owed)
	setAwayAt(t, root, stopTestNow, false)

	sentinel := abcdhome.Path(os.Getenv("HOME"), "away-sentinels", awayStore(t, root).RootSHA())
	if fi, err := os.Lstat(sentinel); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("the away mode laid no sentinel at %s: %v", sentinel, err)
	}
	if rec, err := awayStore(t, root).Read(); err != nil || rec == nil || !rec.SentinelLaid {
		t.Fatalf("the away record does not say a sentinel was laid (%v): %+v", err, rec)
	}

	// The sentinel in place: an allowed stop says nothing.
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *")); so != "" || strings.Contains(se, "home folder") {
		t.Fatalf("sentinel in place: stdout %q stderr %q; want silence", so, se)
	}

	// The sentinel gone: the stop is held once, and the next one goes, the
	// person told, on stderr too.
	if err := os.Remove(sentinel); err != nil {
		t.Fatal(err)
	}
	out, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *"))
	if out.Decision != "block" || !strings.Contains(out.Reason, "home folder may have been deleted") {
		t.Errorf("sentinel gone, the first stop: stdout %q; want it held with the alarm", so)
	}
	out, so, se = runStop(t, stopHookPayload(t, "s1", root, true, "Done.", "*/30 * * * *"))
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") {
		t.Errorf("sentinel gone, the next stop: stdout %q; want a systemMessage naming the home folder", so)
	}
	if !strings.Contains(se, "home folder may have been deleted") {
		t.Errorf("sentinel gone: stderr %q; want the alarm there too", se)
	}

	// The sentinel gone and work owed: the held stop gives the agent the alarm
	// alone, not the owed work.
	owed = autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	out, so, _ = runStop(t, stopHookPayload(t, "s2", root, false, "Done.", "*/10 * * * *"))
	if out.Decision != "block" || !strings.HasPrefix(out.Reason, "abcd: ") ||
		!strings.Contains(out.Reason, "home folder may have been deleted") || strings.Contains(out.Reason, "feat/behind") {
		t.Errorf("sentinel gone, stop held: %s; want the alarm alone", so)
	}

	// The sentinel gone and the check leaving early: an unreadable session
	// state and a session id the store cannot key both allow the stop
	// without judging it, and the alarm still reaches the person.
	prevLoader := stopStateLoader
	stopStateLoader = func(context.Context, string, string) (autonomy.SessionState, error) {
		return autonomy.SessionState{}, errors.New("state file corrupt")
	}
	out, so, se = runStop(t, stopHookPayload(t, "s3", root, false, "Done.", "*/10 * * * *"))
	stopStateLoader = prevLoader
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") || !strings.Contains(se, "state file corrupt") {
		t.Errorf("sentinel gone, session state unreadable: stdout %q stderr %q; want the stop allowed with the alarm as the person's line", so, se)
	}
	out, so, se = runStop(t, stopHookPayload(t, "../evil", root, false, "Done."))
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") || !strings.Contains(se, "session id") {
		t.Errorf("sentinel gone, bad session id: stdout %q stderr %q; want the stop allowed with the alarm as the person's line", so, se)
	}

	// The person ends the mode: no alarm, whatever is missing.
	if _, err := autonomy.Back(root, autonomy.Caller{}, autonomy.Options{Home: os.Getenv("HOME"), Now: func() time.Time { return stopTestNow.Add(time.Minute) }}); err != nil {
		t.Fatal(err)
	}
	owed = autonomy.Owed{}
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.")); so != "" || strings.Contains(se, "home folder") {
		t.Errorf("after mode back: stdout %q stderr %q; want silence", so, se)
	}
}
