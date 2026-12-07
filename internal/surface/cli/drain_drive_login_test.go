package cli

// drain_drive_login_test.go is a drive's start on a separate login that has lapsed
// (iss-2612071552382466).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestALapsedLoginAtTheLiveCheckEndsTheStartOnOneLine: the live check's login wall is
// not waited out, under an end time a month away: the start ends at once, its one line
// naming the profile, the login step and the command that carries the drive on, in the
// log as on the terminal, and nothing starts.
func TestALapsedLoginAtTheLiveCheckEndsTheStartOnOneLine(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	proofs, _ := limitedProof(t, 0, nil)
	driveWalls.live = func(context.Context, runner.Profile) error {
		*proofs++
		return &runner.WallError{Wall: runner.WallLogin, Detail: "the harness answered that the login failed to authenticate"}
	}
	at := time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339)
	text := refusedDrive(t, "drain", "--drive", "--yes", "--until", at)
	wants := []string{"the profile walled", "authentication_failed",
		"CLAUDE_CONFIG_DIR=" + abcdhome.Display("profiles", "walled") + " claude", "the harness's own login step",
		"abcd drain --drive --until " + at}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}
	if *proofs != 1 || w.terminalCalls != 0 {
		t.Fatalf("nothing waits and nothing starts: %d proofs, %d calls", *proofs, w.terminalCalls)
	}
	logged := driveLogText(t, w.repo)
	if !strings.Contains(logged, wants[2]) || strings.Contains(logged, "outage:") || strings.Contains(logged, "trying again") || strings.Contains(logged, "no verdict") {
		t.Fatalf("the log names the login step, and no wait:\n%s", logged)
	}
}
