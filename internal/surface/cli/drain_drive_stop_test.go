package cli

import (
	"context"
	"errors"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// The interrupt, and the one way a stop is applied (spc-2611251808081374 step
// 3; itd-2611150636498012 criteria 4 and 5; dcn-2612022147133051). The exit and
// the clock are seams; a signal is handed to the drive's handling directly
// (driveSignals.signal), as its goroutine hands each one it reads.

// driveStopClock is a fixture clock for the signal handling.
type driveStopClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *driveStopClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *driveStopClock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// pinDriveStopClock pins the signal handling's clock at a fixed instant.
func pinDriveStopClock(t *testing.T) *driveStopClock {
	t.Helper()
	c := &driveStopClock{at: time.Date(2026, 12, 5, 9, 17, 0, 0, time.UTC)}
	was := driveSignalClock
	t.Cleanup(func() { driveSignalClock = was })
	driveSignalClock = c.now
	return c
}

// stopExits records each exit the kill arms, with a short grace.
func driveStopExits(t *testing.T) chan int {
	t.Helper()
	exited := make(chan int, 4)
	wasExit, wasGrace := driveExit, driveKillGrace
	t.Cleanup(func() { driveExit, driveKillGrace = wasExit, wasGrace })
	driveExit = func(code int) {
		select {
		case exited <- code:
		default:
		}
	}
	driveKillGrace = 50 * time.Millisecond
	return exited
}

// fakeStopAsker is a key reader as the signal handling sees it: it counts
// each time it is asked to open the stop question.
type fakeStopAsker struct{ asked chan struct{} }

func newFakeStopAsker() *fakeStopAsker { return &fakeStopAsker{asked: make(chan struct{}, 8)} }

func (f *fakeStopAsker) askStop() { f.asked <- struct{}{} }

// waitAsked waits for the reader to be asked once more.
func (f *fakeStopAsker) waitAsked(t *testing.T) {
	t.Helper()
	select {
	case <-f.asked:
	case <-time.After(5 * time.Second):
		t.Fatal("the key reader was not asked to open the stop question")
	}
}

// notAsked fails where the reader has been asked again.
func (f *fakeStopAsker) notAsked(t *testing.T) {
	t.Helper()
	select {
	case <-f.asked:
		t.Fatal("the key reader was asked to open the stop question")
	case <-time.After(50 * time.Millisecond):
	}
}

// stopDrive runs a drive started with --yes whose stand-in loop is play,
// handed the drive's signal handling and the loop's options, and returns the
// exit and everything the drive said.
func runStoppedDrive(t *testing.T, play func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult) (int, string) {
	t.Helper()
	w := newDriveWorld(t)
	w.passWalls(t)
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		w.terminalCalls++
		if sig == nil {
			t.Fatal("the drive made no signal handling")
		}
		return play(sig, o), nil
	}
	var out, errb strings.Builder
	code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
	if w.terminalCalls != 1 {
		t.Fatalf("the loop ran %d times:\n%s%s", w.terminalCalls, out.String(), errb.String())
	}
	return code, out.String() + errb.String()
}

// askOf is the loop's ask, failing the test where it is set and want is not,
// or the other way about.
func driveAskOf(t *testing.T, o loop.TerminalOptions, want bool) loop.AfterLaneAsk {
	t.Helper()
	if o.AfterLane == nil {
		t.Fatal("the loop was handed no AfterLane, so nothing can ask it to stop after the lane")
	}
	ask, ok := o.AfterLane.Asked()
	if ok != want {
		t.Fatalf("the stop after the lane is set: %v, want %v (%+v)", ok, want, ask)
	}
	return ask
}

func driveStopOpen(t *testing.T, s *driveSignals, want bool) {
	t.Helper()
	if got := !s.stopAsked(); got != want {
		t.Fatalf("stop is open: %v, want %v", got, want)
	}
}

// TestAFirstInterruptWithNoKeyReadStopsAfterTheLane: where no key is read the
// first interrupt sets the ask with the source interrupt, leaves stop open and
// says how to stop now; the drive that then ends after its lane says so, with
// the source, the time and the command to resume, and exits 0.
func TestAFirstInterruptWithNoKeyReadStopsAfterTheLane(t *testing.T) {
	clk := pinDriveStopClock(t)
	at := clk.now()
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		s.signal(syscall.SIGINT)
		ask := driveAskOf(t, o, true)
		if ask.Source != loop.AfterLaneInterrupt || !ask.At.Equal(at) {
			t.Errorf("the ask: %+v, want the source interrupt at %s", ask, at)
		}
		driveStopOpen(t, s, true)
		if s.ctx.Err() != nil {
			t.Error("a first interrupt ended the context")
		}
		return loop.TerminalResult{Ended: loop.TerminalAfterLane}
	})
	if code != 0 {
		t.Fatalf("a drive that stopped after its lane exits %d, want 0:\n%s", code, said)
	}
	for _, want := range []string{
		"stopping after the lane in hand",
		"press Ctrl-C again to stop now",
		"ended: stopped after its lane",
		"the stop was set by an interrupt at 2026-12-05T09:17:00Z",
		"to resume, type:\n    abcd drain --drive",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the drive does not say %q:\n%s", want, said)
		}
	}
	if strings.Contains(said, driveStopNotice) {
		t.Errorf("a first interrupt with no key read says the drive stops now:\n%s", said)
	}
}

// TestASecondInterruptWithNoKeyReadStopsNowAndExits130: the second closes
// stop and says how to kill, the context stays live for the call in flight,
// and the drive exits 130 once its orderly stop is done.
func TestASecondInterruptWithNoKeyReadStopsNowAndExits130(t *testing.T) {
	pinDriveStopClock(t)
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		s.signal(syscall.SIGINT)
		driveStopOpen(t, s, true)
		s.signal(syscall.SIGINT)
		driveStopOpen(t, s, false)
		if s.ctx.Err() != nil {
			t.Error("the stop now ended the context before the call in flight finished")
		}
		driveAskOf(t, o, true)
		return loop.TerminalResult{Ended: loop.TerminalStopped, Run: "run-1", Issue: "iss-1", Lane: "lane-1", Resume: loop.TerminalResumeCommand}
	})
	if code != 130 {
		t.Fatalf("an interrupt that stopped the drive now exits %d, want 130:\n%s", code, said)
	}
	// The stand-in loop made no move, so the stop now is said as one line
	// (driveStopLines).
	for _, want := range []string{driveStopIdle, "ended: stopped", "left on its branch: iss-1"} {
		if !strings.Contains(said, want) {
			t.Errorf("the drive does not say %q:\n%s", want, said)
		}
	}
}

// TestAThirdInterruptWithNoKeyReadKillsInsideTheGrace.
func TestAThirdInterruptWithNoKeyReadKillsInsideTheGrace(t *testing.T) {
	pinDriveStopClock(t)
	exited := driveStopExits(t)
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		s.signal(syscall.SIGINT)
		s.signal(syscall.SIGINT)
		if s.ctx.Err() != nil {
			t.Error("the second interrupt killed")
		}
		s.signal(syscall.SIGINT)
		if s.ctx.Err() == nil {
			t.Error("the third interrupt did not end the context")
		}
		select {
		case c := <-exited:
			if c != 130 {
				t.Errorf("the kill exits %d, want 130", c)
			}
		case <-time.After(driveKillGrace + 5*time.Second):
			t.Error("the kill did not exit inside the grace")
		}
		return loop.TerminalResult{Ended: loop.TerminalKilled}
	})
	if code != 130 {
		t.Fatalf("a killed drive exits %d, want 130:\n%s", code, said)
	}
	if !strings.Contains(said, "killing the running agent's process group") {
		t.Errorf("the kill is not said:\n%s", said)
	}
}

// TestATerminationOrAHangUpStopsNowWithItsOwnExit: the first closes stop,
// sets no ask, and the drive exits 143 or 129.
func TestATerminationOrAHangUpStopsNowWithItsOwnExit(t *testing.T) {
	for name, c := range map[string]struct {
		sig  syscall.Signal
		exit int
	}{"term": {syscall.SIGTERM, 143}, "hup": {syscall.SIGHUP, 129}} {
		t.Run(name, func(t *testing.T) {
			pinDriveStopClock(t)
			code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
				s.signal(c.sig)
				driveStopOpen(t, s, false)
				driveAskOf(t, o, false)
				return loop.TerminalResult{Ended: loop.TerminalStopped}
			})
			if code != c.exit {
				t.Fatalf("exit %d, want %d:\n%s", code, c.exit, said)
			}
		})
	}
}

// TestAFirstInterruptChangesNothingWhereTheAskIsAlreadySet: with the ask set
// (here by the app), the first interrupt sets no second ask and the second
// closes stop.
func TestAFirstInterruptChangesNothingWhereTheAskIsAlreadySet(t *testing.T) {
	clk := pinDriveStopClock(t)
	at := clk.now()
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		if _, err := s.applyDriveStop(driveStopAfter, loop.AfterLaneApp); err != nil {
			t.Fatal(err)
		}
		clk.add(time.Minute)
		s.signal(syscall.SIGINT)
		if ask := driveAskOf(t, o, true); ask.Source != loop.AfterLaneApp || !ask.At.Equal(at) {
			t.Errorf("the first interrupt changed the ask: %+v", ask)
		}
		driveStopOpen(t, s, true)
		s.signal(syscall.SIGINT)
		driveStopOpen(t, s, false)
		return loop.TerminalResult{Ended: loop.TerminalStopped}
	})
	if code != 130 {
		t.Fatalf("exit %d, want 130:\n%s", code, said)
	}
	if !strings.Contains(said, "already stops after the lane in hand, set by the app") {
		t.Errorf("the first interrupt does not say the stop was already set:\n%s", said)
	}
}

// TestAnInterruptBeforeTheLoopIsTheStopItWas: during the live proof there is
// no lane in hand, so the first interrupt is the stop it always was, with its
// exit, its notice naming the live check the drive finishes first.
func TestAnInterruptBeforeTheLoopIsTheStopItWas(t *testing.T) {
	pinDriveStopClock(t)
	w := newDriveWorld(t)
	w.passWalls(t)
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	driveWalls.live = func(context.Context, runner.Profile) error {
		sig.signal(syscall.SIGINT)
		return nil
	}
	driveTerminal = func(_ context.Context, _ string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		select {
		case <-o.Stop:
		default:
			t.Error("the interrupt in the proof did not close stop")
		}
		if o.AfterLane == nil {
			t.Error("the loop was handed no AfterLane")
		} else if ask, ok := o.AfterLane.Asked(); ok {
			t.Errorf("an interrupt before the loop set the stop after the lane: %+v", ask)
		}
		return loop.TerminalResult{Ended: loop.TerminalStopped}, nil
	}
	var out, errb strings.Builder
	code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb)
	said := out.String() + errb.String()
	if code != 3 {
		t.Fatalf("a stop before the loop exits %d, want 3:\n%s", code, said)
	}
	if !strings.Contains(said, driveStopStep+"the live check\n"+driveStopQuit) || !strings.Contains(said, "ended: stopped") {
		t.Fatalf("a stop before the loop does not say what it always said:\n%s", said)
	}
}

// TestAFirstInterruptWithKeysAsksAndSetsNothing: with a key reader attached, a
// first interrupt asks the reader and sets nothing, and a second within two
// seconds closes stop; the drive exits 130.
func TestAFirstInterruptWithKeysAsksAndSetsNothing(t *testing.T) {
	clk := pinDriveStopClock(t)
	keys := newFakeStopAsker()
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		s.attachKeys(keys)
		s.signal(syscall.SIGINT)
		keys.waitAsked(t)
		driveAskOf(t, o, false)
		driveStopOpen(t, s, true)
		clk.add(1500 * time.Millisecond)
		s.signal(syscall.SIGINT)
		driveStopOpen(t, s, false)
		keys.notAsked(t)
		driveAskOf(t, o, false)
		return loop.TerminalResult{Ended: loop.TerminalStopped}
	})
	if code != 130 {
		t.Fatalf("a second interrupt within two seconds exits %d, want 130:\n%s", code, said)
	}
	if strings.Contains(said, "stopping after the lane in hand") {
		t.Errorf("an interrupt with keys read set the stop after the lane:\n%s", said)
	}
}

// TestAnInterruptThreeSecondsAfterTheFirstAsksAgain.
func TestAnInterruptThreeSecondsAfterTheFirstAsksAgain(t *testing.T) {
	clk := pinDriveStopClock(t)
	keys := newFakeStopAsker()
	code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
		s.attachKeys(keys)
		s.signal(syscall.SIGINT)
		keys.waitAsked(t)
		clk.add(3 * time.Second)
		s.signal(syscall.SIGINT)
		keys.waitAsked(t)
		driveStopOpen(t, s, true)
		driveAskOf(t, o, false)
		// The window is the latest ask's: within two seconds of it, now.
		clk.add(time.Second)
		s.signal(syscall.SIGINT)
		driveStopOpen(t, s, false)
		return loop.TerminalResult{Ended: loop.TerminalStopped}
	})
	if code != 130 {
		t.Fatalf("exit %d, want 130:\n%s", code, said)
	}
}

// TestAStopChosenAtTheKeysExitsZero: `n` at the question closes stop and the
// drive exits 0, and so does a stop after the lane set at the keys; once the
// drive is stopping now, an interrupt kills.
func TestAStopChosenAtTheKeysExitsZero(t *testing.T) {
	t.Run("now", func(t *testing.T) {
		pinDriveStopClock(t)
		exited := driveStopExits(t)
		keys := newFakeStopAsker()
		code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
			s.attachKeys(keys)
			s.signal(syscall.SIGINT)
			keys.waitAsked(t)
			done, err := s.applyDriveStop(driveStopNow, loop.AfterLaneKeys)
			if err != nil || !done.Changed {
				t.Fatalf("n at the question: %+v %v", done, err)
			}
			driveStopOpen(t, s, false)
			if s.ctx.Err() != nil {
				t.Error("the stop now ended the context")
			}
			// Stopping now, any interrupt kills.
			s.signal(syscall.SIGINT)
			keys.notAsked(t)
			if s.ctx.Err() == nil {
				t.Error("an interrupt while stopping now did not kill")
			}
			<-exited
			return loop.TerminalResult{Ended: loop.TerminalStopped}
		})
		if code != 0 {
			t.Fatalf("n at the keys exits %d, want 0:\n%s", code, said)
		}
	})
	t.Run("after", func(t *testing.T) {
		pinDriveStopClock(t)
		code, said := runStoppedDrive(t, func(s *driveSignals, o loop.TerminalOptions) loop.TerminalResult {
			s.attachKeys(newFakeStopAsker())
			if _, err := s.applyDriveStop(driveStopAfter, loop.AfterLaneKeys); err != nil {
				t.Fatal(err)
			}
			if ask := driveAskOf(t, o, true); ask.Source != loop.AfterLaneKeys {
				t.Errorf("the ask's source: %q", ask.Source)
			}
			driveStopOpen(t, s, true)
			return loop.TerminalResult{Ended: loop.TerminalAfterLane}
		})
		if code != 0 || !strings.Contains(said, "the stop was set at the keys at 2026-12-05T09:17:00Z") {
			t.Fatalf("a stop after the lane at the keys exits %d, want 0, and says so:\n%s", code, said)
		}
	})
}

// TestADriveThatHeldIssuesBackExits3WhicheverWayItWasStopped.
func TestADriveThatHeldIssuesBackExits3WhicheverWayItWasStopped(t *testing.T) {
	for name, stop := range map[string]func(*driveSignals) string{
		"keys now": func(s *driveSignals) string {
			_, _ = s.applyDriveStop(driveStopNow, loop.AfterLaneKeys)
			return loop.TerminalStopped
		},
		"interrupt now": func(s *driveSignals) string {
			s.signal(syscall.SIGINT)
			s.signal(syscall.SIGINT)
			return loop.TerminalStopped
		},
		"termination": func(s *driveSignals) string {
			s.signal(syscall.SIGTERM)
			return loop.TerminalStopped
		},
		"after the lane": func(s *driveSignals) string {
			s.signal(syscall.SIGINT)
			return loop.TerminalAfterLane
		},
	} {
		t.Run(name, func(t *testing.T) {
			pinDriveStopClock(t)
			code, said := runStoppedDrive(t, func(s *driveSignals, _ loop.TerminalOptions) loop.TerminalResult {
				return loop.TerminalResult{Ended: stop(s), HeldBack: []string{"iss-7"}}
			})
			if code != 3 || !strings.Contains(said, "held back iss-7") {
				t.Fatalf("a drive that held issues back exits %d, want 3:\n%s", code, said)
			}
		})
	}
}

// TestADeclinedStartExitsAsItDoesToday: a no at the question starts nothing,
// reserves nothing and exits 0, whatever the stop's exits are.
func TestADeclinedStartExitsAsItDoesToday(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	withTerminal(t)
	out, err := runCLIPipedStdin(t, "n\n", "drain", "--drive")
	if err != nil || exitCodeOf(err) != 0 {
		t.Fatalf("a declined start exits %d: %v\n%s", exitCodeOf(err), err, out)
	}
	if !strings.Contains(string(out), "nothing started, nothing reserved") || w.terminalCalls != 0 {
		t.Fatalf("a declined start started something:\n%s", out)
	}
}

// armedSignals is a drive's signal handling with the loop begun, on a pinned
// clock.
func armedSignals(t *testing.T) (*driveSignals, *loop.AfterLane, *[]string) {
	t.Helper()
	var mu sync.Mutex
	said := &[]string{}
	s := watchDriveSignals(func() {
		mu.Lock()
		defer mu.Unlock()
		*said = append(*said, "stopping now")
	}, func() {})
	t.Cleanup(s.close)
	after := loop.NewAfterLane()
	s.armAfterLane(after, func(string) {})
	return s, after, said
}

// TestApplyDriveStopHasTheEffectOfEachKindFromEachSource: after asks the loop
// to stop after the lane, naming the source and the time its record line
// carries; keep-going withdraws it; now closes stop with the exit its source
// gives; a kind or a source outside its list is refused with nothing changed.
func TestApplyDriveStopHasTheEffectOfEachKindFromEachSource(t *testing.T) {
	for _, source := range loop.AfterLaneSources {
		t.Run(string(source), func(t *testing.T) {
			clk := pinDriveStopClock(t)
			s, after, _ := armedSignals(t)
			done, err := s.applyDriveStop(driveStopAfter, source)
			if err != nil || !done.Changed {
				t.Fatalf("after: %+v %v", done, err)
			}
			if ask, ok := after.Asked(); !ok || ask.Source != source || !ask.At.Equal(clk.now()) {
				t.Fatalf("after did not set the ask from %s: %+v %v", source, ask, ok)
			}
			if done, err := s.applyDriveStop(driveStopAfter, source); err != nil || done.Changed {
				t.Fatalf("a second after changed something: %+v %v", done, err)
			}
			clk.add(time.Minute)
			done, err = s.applyDriveStop(driveStopKeepGoing, source)
			if err != nil || !done.Changed {
				t.Fatalf("keep-going: %+v %v", done, err)
			}
			if _, ok := after.Asked(); ok {
				t.Fatal("keep-going left the ask set")
			}
			driveStopOpen(t, s, true)
			done, err = s.applyDriveStop(driveStopNow, source)
			if err != nil || !done.Changed || done.Source != source || !done.At.Equal(clk.now()) {
				t.Fatalf("now: %+v %v", done, err)
			}
			driveStopOpen(t, s, false)
			want := 0
			if source == loop.AfterLaneInterrupt {
				want = 130
			}
			if err := driveStopEnd(loop.TerminalResult{Ended: loop.TerminalStopped}, s); exitCodeOf(err) != want {
				t.Fatalf("a stop now from %s exits %d, want %d", source, exitCodeOf(err), want)
			}
			if done, err := s.applyDriveStop(driveStopNow, source); err != nil || done.Changed {
				t.Fatalf("a second now changed something: %+v %v", done, err)
			}
			if _, err := s.applyDriveStop(driveStopAfter, source); !errors.Is(err, errDriveStoppingNow) {
				t.Fatalf("after once stopping now: %v", err)
			}
		})
	}
	t.Run("refused", func(t *testing.T) {
		pinDriveStopClock(t)
		s, after, _ := armedSignals(t)
		for _, c := range []struct {
			kind   driveStopKind
			source loop.AfterLaneSource
			want   error
		}{
			{"later", loop.AfterLaneKeys, errDriveStopKind},
			{"", loop.AfterLaneKeys, errDriveStopKind},
			{driveStopNow, "terminal", errDriveStopSource},
			{driveStopAfter, "", errDriveStopSource},
			{driveStopKeepGoing, "KEYS", errDriveStopSource},
		} {
			if _, err := s.applyDriveStop(c.kind, c.source); !errors.Is(err, c.want) {
				t.Errorf("%q from %q: %v, want %v", c.kind, c.source, err, c.want)
			}
		}
		if _, ok := after.Asked(); ok {
			t.Error("a refused stop set the ask")
		}
		driveStopOpen(t, s, true)
	})
	t.Run("before the loop", func(t *testing.T) {
		pinDriveStopClock(t)
		s := watchDriveSignals(func() {}, func() {})
		t.Cleanup(s.close)
		for _, kind := range []driveStopKind{driveStopAfter, driveStopKeepGoing} {
			if _, err := s.applyDriveStop(kind, loop.AfterLaneKeys); !errors.Is(err, errDriveNoLoop) {
				t.Errorf("%s before the loop: %v", kind, err)
			}
		}
		driveStopOpen(t, s, true)
	})
}
