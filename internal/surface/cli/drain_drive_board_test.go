package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// The live drive screen as the drive works it (the 8 Dec ruling,
// dcn-2612080855587672): the board's keys, the stop of one run, the plain
// feed, the pause and the start that finds a drive paused elsewhere.

// boardScreen is a region screen with the board's keys read, its clock moved
// a second on each read of it, so no two keys read as one burst.
func boardScreen(t *testing.T) (*driveScreen, *lockedVT) {
	t.Helper()
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	vt := newLockedVT(t, 90, 30)
	s := regionScreen(vt, &bytes.Buffer{}, 90, 30)
	var mu sync.Mutex
	clock := time.Date(2026, 12, 8, 8, 40, 0, 0, time.UTC)
	s.now = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		clock = clock.Add(time.Second)
		return clock
	}
	s.begun = clock.Add(-16 * time.Hour)
	s.keys = drivekeys.NewReader(ask.NewKeyStream())
	s.laneStop = &loop.LaneStop{}
	s.logPath = "/drive.log"
	t.Cleanup(func() { s.finish(); vt.close() })
	return s, vt
}

// boardRun opens a run in hand on s, at its implementer's call.
func boardRun(s *driveScreen, issue, run, title string) {
	at := s.now()
	s.event(loop.DriveEvent{At: at, Kind: loop.EventOpened, Issue: issue, Run: run, Lane: "lane-1", Title: title})
	s.event(loop.DriveEvent{At: at, Kind: loop.EventStageStarted, Issue: issue, Run: run, Lane: "lane-1", Stage: "implement", Round: 1})
}

func screenHolds(vt *lockedVT, want string) bool {
	return slices.ContainsFunc(vt.screen(), func(l string) bool { return strings.Contains(l, want) })
}

// TestTheDrivesBoardOpensARunAndStopsItAloneOnAConfirm: the region is the
// board, a row per run; Enter opens the selected run's detail, s asks the
// confirm and y asks the loop to stop that run alone; Esc goes back. A run
// that ended is a row of the board, not a line above it.
func TestTheDrivesBoardOpensARunAndStopsItAloneOnAConfirm(t *testing.T) {
	s, vt := boardScreen(t)
	boardRun(s, "iss-2610262038041", "run-2612080800000006", "05-intent names the phase plan")
	if !screenHolds(vt, "Landed 0 > ! Yours 0 > ◦ Queued 0") || !screenHolds(vt, "↑↓ select  ⏎ open  y yours  e ended  l log  C-c stop") {
		t.Fatalf("the region is not the board:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.typed([]byte("\r"))
	if !screenHolds(vt, "iss-2610262038041 > lane 1") || !screenHolds(vt, "⎋ back  l this run's log  s stop this run") {
		t.Fatalf("Enter did not open the run:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.typed([]byte("s"))
	if !screenHolds(vt, "y stops it") {
		t.Fatalf("s did not ask the confirm:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.typed([]byte("y"))
	if _, ok := s.laneStopTaken("run-2612080800000006"); !ok {
		t.Fatal("the confirmed stop was not asked of the loop")
	}
	s.typed([]byte("\x1b"))
	time.Sleep(4 * drivekeys.EscWait)
	if !screenHolds(vt, "↑↓ select") {
		t.Fatalf("Esc did not go back to the board:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.event(loop.DriveEvent{At: s.now(), Kind: loop.EventLanded, Issue: "iss-2610262038041", Run: "run-2612080800000006", PR: 2031})
	if !screenHolds(vt, "Ended") || !screenHolds(vt, "✓ 8041  05-intent names the phase plan") {
		t.Fatalf("the landed run is no row of the board:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// TestAStopAskedOfOneRunIsRefusedForAnyOtherKey: any key but y keeps the run,
// and no stop is asked.
func TestAStopAskedOfOneRunIsRefusedForAnyOtherKey(t *testing.T) {
	s, _ := boardScreen(t)
	boardRun(s, "iss-2610262038041", "run-2612080800000006", "05-intent")
	for _, k := range []string{"\r", "s", "n"} {
		s.typed([]byte(k))
	}
	if _, ok := s.laneStopTaken("run-2612080800000006"); ok {
		t.Fatal("a stop was asked on a key that was not y")
	}
}

// TestKeysThatArriveTogetherOpenAndStopNothing: Enter, s and y in one read
// stop no run.
func TestKeysThatArriveTogetherOpenAndStopNothing(t *testing.T) {
	s, _ := boardScreen(t)
	boardRun(s, "iss-2610262038041", "run-2612080800000006", "05-intent")
	s.typed([]byte("\rsy"))
	if _, ok := s.laneStopTaken("run-2612080800000006"); ok {
		t.Fatal("a stop was asked on bytes that arrived together")
	}
	if s.board.View() != drivescreen.ViewBoard {
		t.Fatalf("a run was opened on bytes that arrived together: view %v", s.board.View())
	}
}

// laneStopTaken reads and forgets the screen's ask to stop runID, through the
// loop's own holder: a second Ask of it is refused while it is held.
func (s *driveScreen) laneStopTaken(runID string) (time.Time, bool) {
	if s.laneStop.Ask(runID, time.Now()) {
		return time.Time{}, false
	}
	return time.Time{}, true
}

// TestThePlainFeedIsOneLinePerEndedRunWithTheTitleUnder: where no region
// stands, a run that ended or was handed back is a line and its title under
// it; its stages and the state are the log's.
func TestThePlainFeedIsOneLinePerEndedRunWithTheTitleUnder(t *testing.T) {
	var out, log bytes.Buffer
	s := &driveScreen{out: &out, log: &log, model: &drivescreen.Model{}, now: time.Now, laneStop: &loop.LaneStop{}}
	s.frame = drivescreen.Frame{UTF8: true}
	s.plain = drivescreen.Plain{Frame: s.frame, Model: s.model}
	at := time.Date(2026, 12, 8, 8, 9, 0, 0, time.Local)
	s.event(loop.DriveEvent{At: at, Kind: loop.EventOpened, Issue: "iss-2610262030813059", Run: "run-2612080700000003", Lane: "lane-1", Title: "Out-of-scope list holds itd-85"})
	s.event(loop.DriveEvent{At: at, Kind: loop.EventStageStarted, Issue: "iss-2610262030813059", Run: "run-2612080700000003", Lane: "lane-1", Stage: "implement", Round: 1})
	s.state(loop.DriveState{Version: loop.DriveStateVersion, State: loop.DriveWorking, Written: at})
	if out.Len() != 0 {
		t.Fatalf("a run in hand or a state wrote to the feed:\n%s", out.String())
	}
	s.event(loop.DriveEvent{At: at, Kind: loop.EventLanded, Issue: "iss-2610262030813059", Run: "run-2612080700000003", PR: 2030})
	want := "08:09 ✓ landed  iss-…3059 > #2030\n      Out-of-scope list holds itd-85\n"
	if out.String() != want {
		t.Fatalf("the feed is\n%q\nwant\n%q", out.String(), want)
	}
}

// TestASuspendPausesTheLanesAndAContinueSaysHowLong: the suspend hook writes
// the paused lines and stops every lane process group the drive leads; what it
// returns continues them and writes the running-again line.
func TestASuspendPausesTheLanesAndAContinueSaysHowLong(t *testing.T) {
	var sent []syscall.Signal
	was := driveSignalLed
	t.Cleanup(func() { driveSignalLed = was })
	driveSignalLed = func(sig syscall.Signal) int { sent = append(sent, sig); return 1 }
	s, vt := boardScreen(t)
	boardRun(s, "iss-2610262038041", "run-2612080800000006", "05-intent")
	resumed := s.pause()
	if !screenHolds(vt, "‖ The drive and run 8041 are paused.") || !screenHolds(vt, "fg  resume") {
		t.Fatalf("the paused lines were not written:\n%s", strings.Join(vt.screen(), "\n"))
	}
	if !slices.Equal(sent, []syscall.Signal{syscall.SIGSTOP}) {
		t.Fatalf("the lanes were sent %v before the stop", sent)
	}
	resumed()
	s.continued()
	if !slices.Equal(sent, []syscall.Signal{syscall.SIGSTOP, syscall.SIGCONT}) {
		t.Fatalf("the lanes were sent %v", sent)
	}
	if !screenHolds(vt, "▸ Running again > paused 0m") {
		t.Fatalf("the running-again line was not written:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// TestAStartAgainstAPausedDriveNamesItsPid: a start that finds the lock held by
// a drive whose process is stopped says a drive is paused in another window,
// with its pid, and what fg and C-c there do; one whose holder runs gets the
// plain refusal.
func TestAStartAgainstAPausedDriveNamesItsPid(t *testing.T) {
	repo := t.TempDir()
	p := thisProcess(t)
	storeDriveState(t, repo, workingAt(p, time.Now()))
	was := driveProcessStopped
	t.Cleanup(func() { driveProcessStopped = was })
	driveProcessStopped = func(pid int) bool { return pid == p.PID }
	err := anotherDriveError(repo)
	var e *exitError
	if !errors.As(err, &e) || e.Code != 3 || !strings.Contains(e.Msg, "a drive is paused in another window > pid ") ||
		!strings.Contains(e.Msg, "fg there resumes it, C-c there stops it") {
		t.Fatalf("the refusal is %v", err)
	}
	driveProcessStopped = func(int) bool { return false }
	if err := anotherDriveError(repo); err != errAnotherDrive {
		t.Fatalf("a running holder is refused as %v", err)
	}
}

// TestAStoppedProcessReadsAsStopped: the process state is read from the
// process table: a child stopped by SIGSTOP reads stopped, and running again
// does not.
func TestAStoppedProcessReadsAsStopped(t *testing.T) {
	c := exec.Command("/bin/sleep", "30")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	_ = c.Process.Signal(syscall.SIGSTOP)
	until := time.Now().Add(5 * time.Second)
	for !driveProcessStopped(c.Process.Pid) {
		if time.Now().After(until) {
			t.Fatal("a stopped child does not read as stopped")
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = c.Process.Signal(syscall.SIGCONT)
	for driveProcessStopped(c.Process.Pid) {
		if time.Now().After(until) {
			t.Fatal("a continued child still reads as stopped")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if driveProcessStopped(os.Getpid()) {
		t.Fatal("this running test reads as stopped")
	}
}
