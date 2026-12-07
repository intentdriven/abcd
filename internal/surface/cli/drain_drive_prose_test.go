package cli

// drain_drive_prose_test.go holds the lines a drive's screen opens with after the
// yes (iss-2612071558432120): the drain in short facts with its times here, and the
// approval prompts' notice as one short line, whole in the log.

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestTheDriveScreenOpensWithShortLines: a drive over a drain in progress says the
// drain after the yes with no raw instant and in under 52 columns past its prefix,
// and says the approval prompts are refused in one short line, the full notice kept
// in the log alone.
func TestTheDriveScreenOpensWithShortLines(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	w := newDriveWorld(t)
	w.passWalls(t)
	writeDriveDrain(t, w.repo, drainWithLanes(now.Add(-50*time.Hour), now.Add(-3*time.Hour), 12, 200))
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	text := out.String() + errb.String()
	instant := regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z`)
	drain := ""
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "abcd drain --drive: drain") {
			drain = l
		}
	}
	if facts := strings.TrimPrefix(drain, "abcd drain --drive: "); drain == "" || instant.MatchString(drain) || len(facts) >= 52 ||
		!strings.Contains(drain, "12 lanes") {
		t.Errorf("the drain line after the yes: %q", drain)
	}
	if strings.Contains(text, "While this runs") {
		t.Errorf("the approval notice is a paragraph on the screen:\n%s", text)
	}
	if !strings.Contains(text, "approval prompts are refused while the drive runs") {
		t.Errorf("no short approval line:\n%s", text)
	}
	if !strings.Contains(driveLogText(t, w.repo), "While this runs") {
		t.Errorf("the log lacks the approval notice whole")
	}
}
