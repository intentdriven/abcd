package cli

// drain_drive_login_test.go is a drive's start on a separate login that has lapsed
// (iss-2612071552382466).

import (
	"context"
	"os"
	"os/exec"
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
		"CLAUDE_CONFIG_DIR=" + abcdhome.Display("profiles", "walled") + " claude", "/login", "API Usage Billing",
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

// TestAProfileWithNoLoginIsRefusedBeforeTheQuestion: the harness answering, from disk,
// that the profile has no login refuses the start before the plan or its question is
// shown, with the profile's own directory and the login steps, on one prefix
// (iss-2612071554438056, iss-2612071554421797).
func TestAProfileWithNoLoginIsRefusedBeforeTheQuestion(t *testing.T) {
	newDriveWorld(t)
	dir, err := exec.LookPath("claude")
	if err != nil {
		t.Fatal(err)
	}
	harness := "#!/bin/sh\ncase \"$*\" in *auth*status*) printf '{\"loggedIn\":false}'; exit 1;; esac\nexit 1\n"
	if err := os.WriteFile(dir, []byte(harness), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive"}, &out, &errb); code != 2 {
		t.Fatalf("exit %d, want 2:\n%s%s", code, out.String(), errb.String())
	}
	text := out.String() + errb.String()
	for _, want := range []string{"no login", "CLAUDE_CONFIG_DIR=" + abcdhome.Display("profiles", "walled") + " claude", "/login",
		"nothing started, nothing reserved"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not name %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Start?") || strings.Contains(text, "no terminal to ask at") || strings.Contains(text, "works through") {
		t.Errorf("the refusal comes before the plan and its question:\n%s", text)
	}
	if !strings.Contains(errb.String(), "\nabcd drain --drive: the check") || strings.Contains(text, "abcd: abcd drain --drive:") {
		t.Errorf("the refusal carries one prefix:\n%s", errb.String())
	}
}
