package cli

// drain_drive_stopstart_test.go holds a drive the person stopped while it was
// still starting (iss-2612131550010961): it ends stopped, never refused, and
// while the stop waits on the step in hand, the notice names that step.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/gittest"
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
func stoppedThenStarted(t *testing.T, w *driveWorld) (int, string, string) {
	t.Helper()
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveTerminal = func(ctx context.Context, root string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		sig.signal(syscall.SIGINT)
		sig.signal(syscall.SIGINT)
		return loop.RunTerminal(ctx, root, o)
	}
	var out, errb strings.Builder
	code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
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
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	writeAt(t, w.repo, ".gitattributes", "*.bin filter=boom\n", 0o644)
	gitAt(t, w.repo, "add", "-A")
	gitAt(t, w.repo, "commit", "-q", "-m", "attributes")
	gitAt(t, w.repo, "remote", "add", "origin", bare)
	gitAt(t, w.repo, "push", "-q", "origin", "main")
	gitAt(t, w.repo, "fetch", "-q", "origin")
	gitAt(t, w.repo, "config", "filter.boom.smudge", "false")
	gitAt(t, w.repo, "config", "filter.boom.required", "true")
	peer := filepath.Join(t.TempDir(), "peer")
	gitAt(t, w.repo, "clone", "-q", bare, peer)
	writeAt(t, peer, "a.txt", "a\n", 0o644)
	writeAt(t, peer, "z.bin", "z\n", 0o644)
	gitAt(t, peer, "add", "-A")
	gitAt(t, peer, "commit", "-q", "-m", "landed elsewhere")
	gitAt(t, peer, "push", "-q", "origin", "main")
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
