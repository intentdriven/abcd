package loop

// drive_login_test.go is a drive whose separate login lapses (iss-2612071552382466):
// the harness answers authentication_failed at a judge or a stage, and the drive
// ends at once on one line naming the profile, the login step and the command that
// carries it on, rather than wait it out as an outage until its end time.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestALapsedLoginEndsTheDriveWithNoWait: under a bound a week away, a launch the
// harness refused the login of, a stage's or a judge's, ends the run on the login's
// line with nothing slept for it, nothing handed back, and no further launch.
func TestALapsedLoginEndsTheDriveWithNoWait(t *testing.T) {
	for name, script := range map[string][]string{
		"a stage": {"shape", "authfails", "authfails", "authfails"},
		"a judge": {"authfails", "authfails", "authfails"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newTerminalWorld(t, script...)
			o := w.bounded(t, 7*24*time.Hour)
			o.Options.Profile = "drive"
			o.Runners.Timeout, o.Drain.JudgeTimeout = ordinaryLaunchLimit, ordinaryLaunchLimit
			probes := 0
			o.Probe = func(context.Context, string, string) (bool, *runner.Failure) {
				probes++
				return false, &runner.Failure{Runner: runner.Claude, Reason: runner.Reason("login"), Detail: "the login failed"}
			}
			res, err := RunTerminal(context.Background(), w.repo.Root(), o)
			if err != nil {
				t.Fatal(err)
			}
			if res.Ended != TerminalWall {
				t.Fatalf("the run ends on the login, not as %q:\n%s", res.Ended, w.said())
			}
			for _, want := range []string{"the profile drive", "authentication_failed",
				"CLAUDE_CONFIG_DIR=" + abcdhome.Display("profiles", "drive") + " claude", "the harness's own login step",
				"abcd drain --drive --until " + o.Until.UTC().Format(time.RFC3339)} {
				if !strings.Contains(res.Why, want) {
					t.Errorf("the line does not name %q: %q", want, res.Why)
				}
			}
			if strings.Contains(w.said(), "outage") {
				t.Fatalf("a lapsed login is no outage:\n%s", w.said())
			}
			if got := slept(w.sleeps); got >= time.Minute {
				t.Fatalf("nothing waits out a lapsed login: %v slept, %v\n%s", got, w.sleeps, w.said())
			}
			if n := w.env.launches(t, "claude"); n != len(script)-2 {
				t.Fatalf("no launch follows the one refused: %d launches\n%s", n, w.said())
			}
			if probes != 0 {
				t.Fatalf("no probe asks after a login refused: %d", probes)
			}
			st, _, _ := readDrain(w.repo.Root())
			if len(st.HandBacks) != 0 {
				t.Fatalf("a lapsed login hands nothing back: %+v", st.HandBacks)
			}
		})
	}
}
