package cli

// drain_drive_stopstart_test.go holds a drive the person stopped while it was
// still starting (iss-2612131550010961): it ends stopped, never refused, and
// while the stop waits on the step in hand, the notice names that step.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// stopTwice is the person's two interrupts where no key is read: the first
// asks the stop after the lane, the second stops the drive now. It waits for
// the stop to take effect, once its notice is said.
func stopTwice(s *driveSignals, o loop.TerminalOptions) {
	s.signal(syscall.SIGINT)
	s.signal(syscall.SIGINT)
	<-o.Stop
}

// writeAt writes body at rel under dir with mode.
func writeAt(t *testing.T, dir, rel, body string, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

// stoppedThenStarted runs the drive with the real loop, the person having
// stopped it now (twice, where no key is read) just before the loop begins,
// and returns its exit, everything it said, and the state file it left.
func stoppedThenStarted(t *testing.T, w *driveWorld, args ...string) (int, string, string) {
	t.Helper()
	return startedAfter(t, w, func(s *driveSignals) {
		s.signal(syscall.SIGINT)
		s.signal(syscall.SIGINT)
	}, args...)
}

// startedAfter runs the drive with the real loop, stop having been done to
// its signal handling just before the loop begins, with args (a plain start
// with --yes where none), and returns its exit, everything it said, and the
// state file it left.
func startedAfter(t *testing.T, w *driveWorld, stop func(*driveSignals), args ...string) (int, string, string) {
	t.Helper()
	if len(args) == 0 {
		args = []string{"drain", "--drive", "--yes"}
	}
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveTerminal = func(ctx context.Context, root string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		stop(sig)
		return loop.RunTerminal(ctx, root, o)
	}
	var out, errb strings.Builder
	code := Run(args, &out, &errb)
	state, err := os.ReadFile(filepath.Join(w.repo, filepath.FromSlash(loop.DriveStateRel)))
	if err != nil {
		t.Fatalf("the drive left no state: %v\n%s%s", err, out.String(), errb.String())
	}
	return code, out.String() + errb.String(), string(state)
}

// TestAStartStoppedNowIsNotReportedAsRefused: a drive whose start is refused
// once the person stopped it now (its hooks cannot be compared with an origin
// it cannot ask) ends as the stop, with the stop's exit, says nothing of the
// refusal, and records its end as stopped. It runs the real loop. Watched
// failing: the loop recorded the end as refused, though the terminal said
// stopped.
func TestAStartStoppedNowIsNotReportedAsRefused(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	writeAt(t, w.repo, ".githooks/pre-commit", "#!/bin/sh\nexit 0\n", 0o755)
	writeAt(t, w.repo, "Makefile", "preflight:\n\t@true\n", 0o644)
	gitAt(t, w.repo, "add", "-A")
	gitAt(t, w.repo, "commit", "-q", "-m", "hooks")
	gitAt(t, w.repo, "config", "core.hooksPath", ".githooks")
	gitAt(t, w.repo, "remote", "add", "origin", filepath.Join(t.TempDir(), "no-such-origin.git"))
	code, said, state := stoppedThenStarted(t, w)
	if code != driveKilledExit {
		t.Fatalf("a start stopped now exits %d, want %d:\n%s", code, driveKilledExit, said)
	}
	for _, refused := range []string{"cannot start", "settle what git reports"} {
		if strings.Contains(said, refused) {
			t.Errorf("the stopped start says it was refused (%q):\n%s", refused, said)
		}
	}
	if !strings.Contains(said, "ended: stopped") {
		t.Errorf("the stopped start does not end stopped:\n%s", said)
	}
	if !strings.Contains(state, `"its end: stop"`) {
		t.Errorf("the state does not record the stop:\n%s", state)
	}
}

// TestAFastForwardAStopCutShortIsStillRefused: a start whose fast-forward of
// the checkout stops part-way, once the person stopped the drive now, is
// refused all the same, naming what the merge wrote and sending the person to
// git status, and does not exit as a stop: a stop does not hide a checkout
// left part-way. Watched failing: the drive ended stopped, exit 130.
func TestAFastForwardAStopCutShortIsStillRefused(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	cutShortRepo(t, w.repo)
	code, said, state := stoppedThenStarted(t, w)
	if code == driveKilledExit {
		t.Fatalf("a fast-forward left part-way exits as a stop:\n%s", said)
	}
	if !strings.Contains(said, "did not finish") || !strings.Contains(said, "git status") {
		t.Fatalf("the refusal of a fast-forward left part-way is not said:\n%s", said)
	}
	if !strings.Contains(state, `"its end: refused"`) {
		t.Errorf("the state does not record the refusal:\n%s", state)
	}
}

// cutShortRepo makes repo's start fast-forward stop part-way: origin's tip
// brings a file whose required smudge filter fails.
func cutShortRepo(t *testing.T, repo string) {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	writeAt(t, repo, ".gitattributes", "*.bin filter=boom\n", 0o644)
	writeAt(t, repo, "Makefile", "preflight:\n\t@true\n", 0o644)
	gitAt(t, repo, "add", "-A")
	gitAt(t, repo, "commit", "-q", "-m", "attributes")
	gitAt(t, repo, "remote", "add", "origin", bare)
	gitAt(t, repo, "push", "-q", "origin", "main")
	gitAt(t, repo, "fetch", "-q", "origin")
	gitAt(t, repo, "config", "filter.boom.smudge", "false")
	gitAt(t, repo, "config", "filter.boom.required", "true")
	peer := filepath.Join(t.TempDir(), "peer")
	gitAt(t, repo, "clone", "-q", bare, peer)
	// A clone does not carry the fixture repository's identity, and a runner
	// with no global one refuses the commit below (CI did).
	gitAt(t, peer, "config", "user.name", "Pat Example")
	gitAt(t, peer, "config", "user.email", "pat@example.invalid")
	writeAt(t, peer, "a.txt", "a\n", 0o644)
	writeAt(t, peer, "z.bin", "z\n", 0o644)
	gitAt(t, peer, "add", "-A")
	gitAt(t, peer, "commit", "-q", "-m", "landed elsewhere")
	gitAt(t, peer, "push", "-q", "origin", "main")
}

// TestAResumingDriveKeepsAFastForwardAStopCutShort: a resuming drive (one
// going on after an update, or after a release it could not start) whose
// start's fast-forward stops part-way once the person stopped it now says the
// refusal the loop kept, not the stop, and does not exit as a stop. Only a
// drive going on after an update has a release to go back to, so only it says
// how to go back. Watched failing: it said the stop ended it with nothing
// restored, exit 130; then, after a refused release, it said to go back to an
// empty version ("to go back to , run abcd update ,").
func TestAResumingDriveKeepsAFastForwardAStopCutShort(t *testing.T) {
	for _, c := range []struct {
		name   string
		args   []string
		goBack bool
	}{
		{"after a refused release", []string{"drain", "--drive", "--yes", "--update-refused", updTo}, false},
		{"after an update", earlierResumeArgs(), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			pinDriveStopClock(t)
			w := newUpdateWorld(t)
			if c.goBack {
				w.useRelease(updTo) // the release the update moved to
			}
			w.passWalls(t)
			cutShortRepo(t, w.repo)
			w.liveDrain(t, 3)
			code, said, state := stoppedThenStarted(t, w.driveWorld, c.args...)
			if code == driveKilledExit {
				t.Fatalf("a resuming drive's fast-forward left part-way exits as a stop:\n%s", said)
			}
			if !strings.Contains(said, "did not finish") || !strings.Contains(said, "git status") {
				t.Fatalf("the refusal of a fast-forward left part-way is not said:\n%s", said)
			}
			if !strings.Contains(state, `"its end: refused"`) {
				t.Errorf("the state does not record the refusal:\n%s", state)
			}
			if got := strings.Contains(said, "go back to"); got != c.goBack {
				t.Errorf("says how to go back: %v, want %v:\n%s", got, c.goBack, said)
			}
			if len(w.reexecs) != 0 {
				t.Errorf("a stopped drive went back on its own: %+v", w.reexecs)
			}
		})
	}
}

// TestAKeyReadInterruptOnAResumingDriveGoesNowhere: where keys are read, the
// person's one Ctrl-C during a resuming drive's start, whose fast-forward then
// stops part-way, is the stop for what follows the refusal: the start is not
// tried again over the part-way checkout and nothing goes back on its own;
// the refusal is said with how to go back. Watched failing: the start was
// tried again and the kept copy put back.
func TestAKeyReadInterruptOnAResumingDriveGoesNowhere(t *testing.T) {
	pinDriveStopClock(t)
	w := newUpdateWorld(t)
	w.useRelease(updTo) // the release the update moved to
	w.passWalls(t)
	cutShortRepo(t, w.repo)
	w.liveDrain(t, 3)
	keys := newFakeStopAsker()
	code, said, state := startedAfter(t, w.driveWorld, func(s *driveSignals) {
		s.attachKeys(keys)
		s.signal(syscall.SIGINT)
		keys.waitAsked(t)
	}, earlierResumeArgs()...)
	if len(w.startWaits) != 0 || len(w.reexecs) != 0 {
		t.Fatalf("after the person's Ctrl-C the start was tried again (%v) or went back (%+v):\n%s", w.startWaits, w.reexecs, said)
	}
	if code == driveKilledExit || !strings.Contains(said, "did not finish") || !strings.Contains(state, `"its end: refused"`) {
		t.Fatalf("the refusal of a fast-forward left part-way is not said (exit %d):\n%s\n%s", code, said, state)
	}
	if !strings.Contains(said, "go back to") {
		t.Errorf("the refusal does not say how to go back:\n%s", said)
	}
}

// TestAKeyReadInterruptIsTheStop: where keys are read, the person's one
// Ctrl-C opens the stop question and asks no stop, yet it is theirs: the
// git of the start's it killed ends the start stopped, never refused as a
// signal from elsewhere. Watched failing: the start was refused, saying no
// stop of the drive's was asked.
func TestAKeyReadInterruptIsTheStop(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	gitAt(t, w.repo, "remote", "add", "origin", filepath.Join(t.TempDir(), "origin.git"))
	died := gitKilledBy(t, syscall.SIGINT)
	t.Cleanup(loop.StartAskForTest(func() (string, string, error) { return "", "", died }))
	keys := newFakeStopAsker()
	code, said, state := startedAfter(t, w, func(s *driveSignals) {
		s.attachKeys(keys)
		s.signal(syscall.SIGINT)
		keys.waitAsked(t)
	})
	if code == 2 || strings.Contains(said, "no stop of the drive's was asked") {
		t.Fatalf("the person's own interrupt was refused as a signal from elsewhere (exit %d):\n%s", code, said)
	}
	if !strings.Contains(said, "ended: stopped") || !strings.Contains(state, `"its end: stop"`) {
		t.Fatalf("the start did not end stopped (exit %d):\n%s\n%s", code, said, state)
	}
}

// gitKilledBy is the error of a git ls-remote killed by sig, as the start's
// ask of origin reports it: a real process's exit, wrapped.
func gitKilledBy(t *testing.T, sig os.Signal) error {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("premise: %v", err)
	}
	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatalf("premise: %v", err)
	}
	err := cmd.Wait()
	if !procgroup.Interrupted(err) {
		t.Fatalf("premise: the process did not die of %v: %v", sig, err)
	}
	return fmt.Errorf("asking origin for its default branch: git ls-remote: %w ()", err)
}

// TestAStopNamesTheStepTheDriveFinishes: a stop now while the loop works on a
// step says the drive stops once it finishes that step, naming it, and how to
// quit now. Watched failing: the notice said only that the drive was stopping.
func TestAStopNamesTheStepTheDriveFinishes(t *testing.T) {
	pinDriveStopClock(t)
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		o.State(loop.DriveState{State: loop.DriveWorking, On: "the drive's start"})
		stopTwice(s, o)
		return loop.TerminalResult{Ended: loop.TerminalStopped}
	})
	if code != driveKilledExit {
		t.Fatalf("exit %d, want %d:\n%s", code, driveKilledExit, said)
	}
	if !strings.Contains(said, driveLine+"stopping once it finishes the drive's start") || !strings.Contains(said, driveStopQuit) {
		t.Fatalf("the stop does not name the step it waits on:\n%s", said)
	}
}

// TestAStoppedStartSaysTheCheckoutMoved: the end of a start the person stopped
// after its fast-forward moved the checkout says so, naming the tip. Watched
// failing with the line taken out of renderDriveEnd.
func TestAStoppedStartSaysTheCheckoutMoved(t *testing.T) {
	tip := strings.Repeat("a", 40)
	var b strings.Builder
	renderDriveEnd(&b, loop.TerminalResult{Ended: loop.TerminalStopped, FastForwarded: tip})
	if !strings.Contains(b.String(), "  the start had fast-forwarded the checkout to "+tip[:12]+"\n") {
		t.Fatalf("the end does not say the checkout moved:\n%s", b.String())
	}
}

// lateNoticeTerminal takes standard output and standard error together, in
// the order their writes land, as a terminal does; a write of the stop's
// notice lands late, as one behind the screen's lock does.
type lateNoticeTerminal struct {
	mu   sync.Mutex
	b    strings.Builder
	late time.Duration
}

func (w *lateNoticeTerminal) Write(p []byte) (int, error) {
	if strings.Contains(string(p), driveLine+"stopping") {
		time.Sleep(w.late)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *lateNoticeTerminal) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}

// TestTheStopNoticeStandsAboveTheEnd: a loop that ends on a stop now as soon
// as it reads it, before the stop's notice is said, still has the notice
// said above the drive's end. Watched failing: the end was said first and the
// notice landed below it.
func TestTheStopNoticeStandsAboveTheEnd(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveTerminal = func(context.Context, string, loop.TerminalOptions) (loop.TerminalResult, error) {
		sig.signal(syscall.SIGINT)
		sig.signal(syscall.SIGINT)
		return loop.TerminalResult{Ended: loop.TerminalStopped}, nil
	}
	tty := &lateNoticeTerminal{late: 300 * time.Millisecond}
	code := Run([]string{"drain", "--drive", "--yes"}, tty, tty)
	said := tty.String()
	notice, end := strings.Index(said, driveLine+"stopping"), strings.Index(said, "ended: stopped")
	if code != driveKilledExit || notice < 0 || end < 0 {
		t.Fatalf("premise: exit %d, want %d, with the notice and the end said:\n%s", code, driveKilledExit, said)
	}
	if notice > end {
		t.Fatalf("the stop's notice landed below the end:\n%s", said)
	}
}
