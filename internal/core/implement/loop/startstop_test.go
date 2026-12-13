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
	"path/filepath"
	"strings"
	"sync/atomic"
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

// stopStart is how a start test stands in the person's stop: asked is what the
// drive's signal handling has recorded (StopAsked), closed whether Stop has
// closed, and after whether the stop after the lane stands. askedNow, where
// set, is read for StopAsked in asked's place; heard is when the handling last
// received a signal (SignalHeard), zero for never; wait is startStopWait, 50ms
// where zero.
type stopStart struct {
	asked, closed, after bool
	askedNow             func() bool
	heard                func() time.Time
	wait                 time.Duration
}

// runStopStart runs a drive's start in repo under st, the wait for a stop held
// short, and returns its result, its error and the last state it recorded.
func runStopStart(t *testing.T, repo string, st stopStart) (TerminalResult, error, DriveState) {
	t.Helper()
	wait := startStopWait
	t.Cleanup(func() { startStopWait = wait })
	startStopWait = 50 * time.Millisecond
	if st.wait > 0 {
		startStopWait = st.wait
	}
	asked := st.askedNow
	if asked == nil {
		asked = func() bool { return st.asked }
	}
	stop := make(chan struct{})
	if st.closed {
		close(stop)
	}
	a := NewAfterLane()
	if st.after {
		if _, _, err := a.Ask(AfterLaneInterrupt, time.Now()); err != nil {
			t.Fatalf("premise: %v", err)
		}
	}
	var last DriveState
	tm := newTerminal(repo, TerminalOptions{Stages: DefaultStages(), Say: func(string) {}, Stop: stop, AfterLane: a,
		StopAsked: asked, SignalHeard: st.heard, State: func(s DriveState) { last = s }})
	res, err := tm.run(context.Background())
	return res, err, last
}

// askFails has the start's ask of origin fail with err.
func askFails(t *testing.T, err error) {
	t.Helper()
	was := remoteHeadTip
	t.Cleanup(func() { remoteHeadTip = was })
	remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
		return "", "", err
	}
}

// TestAStartThePersonStoppedEndsStoppedNotRefused: the start's ask of origin
// failing because git died of an interrupt or a termination the drive recorded
// as a stop, before it closed its stop, ends the drive stopped; with only the
// stop after the lane asked, it ends as that stop ends a drive before its first
// move; and a start refused once a stop was asked, whether its stop has closed
// or is recorded alone while its notice is said, ends stopped too. Each records
// its end as stopped. Watched failing: each was refused, the state ending on
// refused; the stop recorded alone was refused until the loop read StopAsked.
func TestAStartThePersonStoppedEndsStoppedNotRefused(t *testing.T) {
	refused := errors.New("fatal: 'origin' does not appear to be a git repository")
	for name, tc := range map[string]struct {
		err  func(t *testing.T) error
		stop stopStart
		want string
	}{
		"git died of the interrupt": {err: func(t *testing.T) error { return signalledGit(t, syscall.SIGINT) }, stop: stopStart{asked: true}, want: TerminalStopped},
		"git died of a termination": {err: func(t *testing.T) error { return signalledGit(t, syscall.SIGTERM) }, stop: stopStart{asked: true}, want: TerminalStopped},
		"git died of the interrupt that asked the stop after the lane": {
			err: func(t *testing.T) error { return signalledGit(t, syscall.SIGINT) }, stop: stopStart{after: true}, want: TerminalAfterLane},
		"a refusal once a stop was asked":           {err: func(*testing.T) error { return refused }, stop: stopStart{asked: true, closed: true}, want: TerminalStopped},
		"a refusal while the stop's notice is said": {err: func(*testing.T) error { return refused }, stop: stopStart{asked: true}, want: TerminalStopped},
	} {
		t.Run(name, func(t *testing.T) {
			repo, _, _ := hookedOrigin(t)
			askFails(t, tc.err(t))
			res, err, last := runStopStart(t, repo.Root(), tc.stop)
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

// TestASignalNoStopWasAskedForIsRefused: a git of the start's killed by an
// interrupt or a termination that the drive never recorded as a stop (a
// peer's kill, a program git ran signalling it) is no stop: the start is
// refused, naming git's death, and records its end as refused. Watched
// failing: it ended stopped.
func TestASignalNoStopWasAskedForIsRefused(t *testing.T) {
	repo, _, _ := hookedOrigin(t)
	askFails(t, signalledGit(t, syscall.SIGINT))
	res, err, last := runStopStart(t, repo.Root(), stopStart{})
	if err == nil {
		t.Fatalf("a signal nobody asked for ended the start as %q", res.Ended)
	}
	startRefused(t, &terminal{}, err, "signal: interrupt")
	if last.State != DriveStopped || last.On != "its end: "+TerminalRefused {
		t.Fatalf("the state recorded: %+v", last)
	}
}

// TestAFastForwardAStopCutShortStaysRefused: a start whose fast-forward
// stopped part-way, with the stop asked and closed, is refused, naming what the
// merge wrote and sending the person to look, and records its end as refused:
// a stop does not hide a checkout left part-way. Watched failing with the
// guard taken out of startStopped: it ended stopped.
func TestAFastForwardAStopCutShortStaysRefused(t *testing.T) {
	repo, bare := hooksOff(t)
	repo.Write(".gitattributes", "*.bin filter=boom\n")
	repo.Commit("attributes")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("config", "filter.boom.smudge", "false")
	repo.Git("config", "filter.boom.required", "true")
	peerLands(t, repo, bare, map[string]string{"a.txt": "a\n", "z.bin": "z\n"})
	res, err, last := runStopStart(t, repo.Root(), stopStart{asked: true, closed: true})
	if err == nil {
		t.Fatalf("a fast-forward left part-way ended the start as %q", res.Ended)
	}
	r := startRefused(t, &terminal{}, err, "did not finish")
	if !strings.Contains(r.Reason, "a.txt") || !strings.Contains(r.Remedy, "git status") {
		t.Fatalf("the refusal names what the merge wrote and sends the person to look: %+v", r)
	}
	if last.State != DriveStopped || last.On != "its end: "+TerminalRefused {
		t.Fatalf("the state recorded: %+v", last)
	}
}

// TestAStopAfterTheStartMovedTheCheckoutSaysSo: a start refused after its
// fast-forward moved the checkout, with the stop asked, ends stopped and names
// the tip the checkout was fast-forwarded to. Watched failing: the end named
// no move.
func TestAStopAfterTheStartMovedTheCheckoutSaysSo(t *testing.T) {
	repo, merged := behindCheckout(t)
	writeMode(t, filepath.Join(repo.Root(), ".githooks", "notes.txt"), "x\n", 0o644)
	res, err, _ := runStopStart(t, repo.Root(), stopStart{asked: true, closed: true})
	if err != nil {
		t.Fatalf("the stopped start was refused: %v", err)
	}
	headIs(t, repo, merged, "the start fast-forwarded first")
	if res.Ended != TerminalStopped || res.FastForwarded != merged {
		t.Fatalf("the end: %q, fast-forwarded to %q, want %q", res.Ended, res.FastForwarded, merged)
	}
}

// TestAStopRecordedDuringTheWaitIsTheStop: the ordinary order of the
// person's Ctrl-C: git dies of it and its death reaches the loop before the
// drive's signal handling records the stop; the start waits, and ends
// stopped once the stop is recorded. A hang-up, which the drive takes as a
// stop now, waits the same way. Watched failing: the hang-up was refused at
// once; and, with the wait cut to one look, the interrupt was refused too.
func TestAStopRecordedDuringTheWaitIsTheStop(t *testing.T) {
	for name, sig := range map[string]os.Signal{"an interrupt": syscall.SIGINT, "a hang-up": syscall.SIGHUP} {
		t.Run(name, func(t *testing.T) {
			repo, _, _ := hookedOrigin(t)
			died := signalledGit(t, sig)
			var recorded atomic.Bool
			was := remoteHeadTip
			t.Cleanup(func() { remoteHeadTip = was })
			remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
				time.AfterFunc(150*time.Millisecond, func() { recorded.Store(true) })
				return "", "", died
			}
			res, err, last := runStopStart(t, repo.Root(), stopStart{askedNow: recorded.Load, wait: 2 * time.Second})
			if err != nil {
				t.Fatalf("a stop recorded during the wait was refused: %v", err)
			}
			if res.Ended != TerminalStopped || last.On != "its end: "+TerminalStopped {
				t.Fatalf("the start ended on %q, state %+v", res.Ended, last)
			}
		})
	}
}

// TestASignalTheDriveHeardIsTheStop: an interrupt the drive's own signal
// handling received, though it asked no stop (where keys are read it opens
// the stop question), is the person's: a git of the start's it killed ends
// the start stopped. One heard long before the start is no evidence, and the
// start is refused. Watched failing: the interrupt just heard was refused.
func TestASignalTheDriveHeardIsTheStop(t *testing.T) {
	t.Run("just heard", func(t *testing.T) {
		repo, _, _ := hookedOrigin(t)
		killed := signalledGit(t, syscall.SIGINT)
		var heardAt atomic.Int64
		was := remoteHeadTip
		t.Cleanup(func() { remoteHeadTip = was })
		remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
			heardAt.Store(time.Now().UnixNano()) // the handler hears the signal that kills git
			return "", "", killed
		}
		heard := func() time.Time {
			if n := heardAt.Load(); n != 0 {
				return time.Unix(0, n)
			}
			return time.Time{}
		}
		res, err, last := runStopStart(t, repo.Root(), stopStart{heard: heard})
		if err != nil {
			t.Fatalf("the person's own interrupt was refused: %v", err)
		}
		if res.Ended != TerminalStopped || last.On != "its end: "+TerminalStopped {
			t.Fatalf("the start ended on %q, state %+v", res.Ended, last)
		}
	})
	t.Run("heard long before", func(t *testing.T) {
		repo, _, _ := hookedOrigin(t)
		askFails(t, signalledGit(t, syscall.SIGINT))
		if _, err, _ := runStopStart(t, repo.Root(), stopStart{heard: func() time.Time { return time.Now().Add(-time.Hour) }}); err == nil {
			t.Fatal("an interrupt heard an hour ago ended the start as a stop")
		}
	})
}

// TestAHeldSettingChangedBeforeTheMergeStaysRefusedUnderAStop: a held
// setting found changed immediately before the start's merge refuses the
// start even with a stop asked, naming the difference: the next start reads a
// fresh baseline, so a stop that hid it would leave it said nowhere. Watched
// failing: it ended stopped.
func TestAHeldSettingChangedBeforeTheMergeStaysRefusedUnderAStop(t *testing.T) {
	repo, bare := hooksOff(t)
	peerPushes(t, repo, bare)
	repo.Git("fetch", "-q", "origin")
	countAsks(t, func() { repo.Git("config", "filter.x.clean", "cat") })
	res, err, last := runStopStart(t, repo.Root(), stopStart{asked: true, closed: true})
	if err == nil {
		t.Fatalf("a held setting changed before the merge ended the start as %q", res.Ended)
	}
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "before it fast-forwarded the checkout") {
		t.Fatalf("the refusal names the difference before the merge: %+v", r)
	}
	if last.On != "its end: "+TerminalRefused {
		t.Fatalf("the state recorded: %+v", last)
	}
}
