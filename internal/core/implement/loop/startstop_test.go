package loop

// startstop_test.go holds a drive's start the person stopped
// (iss-2612131550010961): a git the start runs that died of the person's own
// interrupt or a termination, or a start refused once a stop was asked, ends
// the drive as stopped, never as refused.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// signalledGit is the error of a git ls-remote killed by sig, as the start's
// ask of origin reports it: a real process's exit, wrapped.
func signalledGit(t *testing.T, sig os.Signal) error {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("premise: %v", err)
	}
	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatalf("premise: %v", err)
	}
	err := cmd.Wait()
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("premise: the process did not die of %v: %v", sig, err)
	}
	return fmt.Errorf("asking origin for its default branch: git ls-remote: %w ()", err)
}

// TestAStartThePersonStoppedEndsStoppedNotRefused: the start's ask of origin
// failing because git died of an interrupt or a termination, before the drive
// has closed its stop, ends the drive stopped; with only the stop after the
// lane asked, it ends as that stop ends a drive before its first move; and a
// start refused once a stop was asked ends stopped too. Each records its end
// as stopped. Watched failing: each was refused, the state ending on refused.
func TestAStartThePersonStoppedEndsStoppedNotRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		err     func(t *testing.T) error
		stopped bool
		after   bool
		want    string
	}{
		"git died of the interrupt": {err: func(t *testing.T) error { return signalledGit(t, syscall.SIGINT) }, want: TerminalStopped},
		"git died of a termination": {err: func(t *testing.T) error { return signalledGit(t, syscall.SIGTERM) }, want: TerminalStopped},
		"git died of the interrupt that asked the stop after the lane": {
			err: func(t *testing.T) error { return signalledGit(t, syscall.SIGINT) }, after: true, want: TerminalAfterLane},
		"a refusal once a stop was asked": {
			err:     func(*testing.T) error { return errors.New("fatal: 'origin' does not appear to be a git repository") },
			stopped: true, want: TerminalStopped},
	} {
		t.Run(name, func(t *testing.T) {
			repo, _, _ := hookedOrigin(t)
			failed := tc.err(t)
			was := remoteHeadTip
			t.Cleanup(func() { remoteHeadTip = was })
			remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
				return "", "", failed
			}
			stop := make(chan struct{})
			if tc.stopped {
				close(stop)
			}
			a := NewAfterLane()
			if tc.after {
				if _, _, err := a.Ask(AfterLaneInterrupt, time.Now()); err != nil {
					t.Fatalf("premise: %v", err)
				}
			}
			var last DriveState
			tm := newTerminal(repo.Root(), TerminalOptions{Stages: DefaultStages(), Say: func(string) {}, Stop: stop, AfterLane: a,
				State: func(st DriveState) { last = st }})
			res, err := tm.run(context.Background())
			if err != nil {
				t.Fatalf("the stopped start was refused: %v", err)
			}
			if res.Ended != tc.want {
				t.Fatalf("the start ended on %q, want %q", res.Ended, tc.want)
			}
			if last.State != DriveStopped || last.On != "its end: "+tc.want {
				t.Fatalf("the state recorded: %+v", last)
			}
		})
	}
}
