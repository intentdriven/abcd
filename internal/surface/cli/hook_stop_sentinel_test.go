package cli

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// TestHookStopSentinelAlarm: the away mode lays a sentinel under abcd's home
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
	if raw, err := os.ReadFile(awayStore(t, root).RecordPath()); err != nil || !strings.Contains(string(raw), `"sentinel_laid": true`) {
		t.Fatalf("the away record does not say a sentinel was laid (%v):\n%s", err, raw)
	}

	// The sentinel in place: an allowed stop says nothing.
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *")); so != "" || strings.Contains(se, "home folder") {
		t.Fatalf("sentinel in place: stdout %q stderr %q; want silence", so, se)
	}

	// The sentinel gone: the allowed stop tells the person, on stderr too.
	if err := os.Remove(sentinel); err != nil {
		t.Fatal(err)
	}
	out, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.", "*/30 * * * *"))
	if out.Decision != "" || !strings.Contains(out.SystemMessage, "home folder may have been deleted") {
		t.Errorf("sentinel gone, stop allowed: stdout %q; want a systemMessage naming the home folder", so)
	}
	if !strings.Contains(se, "home folder may have been deleted") {
		t.Errorf("sentinel gone: stderr %q; want the alarm there too", se)
	}

	// The sentinel gone and work owed: the held stop tells the agent, ahead
	// of the owed work.
	owed = autonomy.Owed{Items: []autonomy.OwedItem{behindItem}}
	out, so, _ = runStop(t, stopHookPayload(t, "s2", root, false, "Done.", "*/10 * * * *"))
	if out.Decision != "block" || !strings.HasPrefix(out.Reason, "abcd: ") ||
		!strings.Contains(out.Reason, "home folder may have been deleted") || !strings.Contains(out.Reason, "feat/behind") {
		t.Errorf("sentinel gone, stop held: %s; want the alarm first, then the owed work", so)
	}

	// The person ends the mode: no alarm, whatever is missing.
	if _, err := autonomy.Back(root, autonomy.Options{Home: os.Getenv("HOME"), Now: func() time.Time { return stopTestNow.Add(time.Minute) }}); err != nil {
		t.Fatal(err)
	}
	owed = autonomy.Owed{}
	if _, so, se := runStop(t, stopHookPayload(t, "s1", root, false, "Done.")); so != "" || strings.Contains(se, "home folder") {
		t.Errorf("after mode back: stdout %q stderr %q; want silence", so, se)
	}
}
