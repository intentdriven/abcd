package cli

import (
	"errors"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/term"
)

// The stop question on the board (dcn-2612080930210919; spc-2611251808081374
// step 4): where the board reads keys, q or the first interrupt only asks
// whether to stop after the run in hand, stop now or keep going, and sets
// nothing until it is answered; a stop after the run can be withdrawn; an
// answer that came too close to the key before it, or with other keys, is
// asked for again.

// fakeStops records what the screen's keys apply and stands in for the
// drive's signal handling.
type fakeStops struct {
	mu       sync.Mutex
	applied  []driveStopKind
	attached []driveStopAsker
	err      error
}

func (f *fakeStops) applyDriveStop(kind driveStopKind, source loop.AfterLaneSource) (driveStopDone, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if source != loop.AfterLaneKeys {
		return driveStopDone{}, errors.New("the keys applied a stop from " + string(source))
	}
	if f.err != nil {
		return driveStopDone{}, f.err
	}
	f.applied = append(f.applied, kind)
	return driveStopDone{Kind: kind, Source: source, Changed: true}, nil
}

func (f *fakeStops) attachKeys(keys driveStopAsker) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.attached = append(f.attached, keys)
}

func (f *fakeStops) kinds() []driveStopKind {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]driveStopKind(nil), f.applied...)
}

// askScreen is a board screen with a run in hand, handed fake stops.
func askScreen(t *testing.T) (*driveScreen, *lockedVT, *fakeStops) {
	t.Helper()
	s, vt := boardScreen(t)
	boardRun(s, "iss-2610262038041", "run-2612080800000006", "05-intent names the phase plan")
	st := &fakeStops{}
	s.takeStops(st)
	if len(st.attached) != 1 || st.attached[0] != driveStopAsker(s) {
		t.Fatalf("the screen that reads keys did not attach itself to the stops: %v", st.attached)
	}
	return s, vt, st
}

// TestQOnTheBoardAsksAndEachAnswerAppliesItsStop: q opens the question and
// sets nothing; y stops all now, a stops after the lanes in hand, and n, k,
// Esc and C-g close the question with nothing set.
func TestQOnTheBoardAsksAndEachAnswerAppliesItsStop(t *testing.T) {
	for _, c := range []struct {
		answer string
		want   []driveStopKind
	}{
		{"a", []driveStopKind{driveStopAfter}},
		{"y", []driveStopKind{driveStopNow}},
		{"n", nil},
		{"k", nil},
		{"\x07", nil},
	} {
		s, vt, st := askScreen(t)
		s.typed([]byte("q"))
		if !screenHolds(vt, "Stop all lanes?") || !screenHolds(vt, "ESC keep going   y stop all") {
			t.Fatalf("q did not open the stop question:\n%s", strings.Join(vt.screen(), "\n"))
		}
		if got := st.kinds(); len(got) != 0 {
			t.Fatalf("q set a stop: %v", got)
		}
		s.typed([]byte(c.answer))
		if got := st.kinds(); strings.Join(driveKindWords(got), ",") != strings.Join(driveKindWords(c.want), ",") {
			t.Errorf("%q applied %v, want %v", c.answer, got, c.want)
		}
		if screenHolds(vt, "Stop all lanes?") {
			t.Errorf("%q left the question open:\n%s", c.answer, strings.Join(vt.screen(), "\n"))
		}
	}
}

func driveKindWords(ks []driveStopKind) []string {
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = string(k)
	}
	return out
}

// TestAnInterruptOpensTheQuestionOverAnOpenedRun: askStop, which the signal
// handling calls for an interrupt, opens the question over whatever view is
// drawn, and a then stops after the run in hand.
func TestAnInterruptOpensTheQuestionOverAnOpenedRun(t *testing.T) {
	s, vt, st := askScreen(t)
	s.typed([]byte("\r"))
	s.askStop()
	if !screenHolds(vt, "Stop all lanes?") {
		t.Fatalf("the interrupt did not open the question over the run:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.typed([]byte("a"))
	if got := st.kinds(); len(got) != 1 || got[0] != driveStopAfter {
		t.Fatalf("a applied %v", got)
	}
}

// TestAStopSetOffersStopNowAndKeepGoingOnTheBoard: while a stop after the run
// in hand is set the board offers n, which opens the stop question; there k
// withdraws the stop and y makes it now. n twice, or k on the lanes list,
// applies nothing.
func TestAStopSetOffersStopNowAndKeepGoingOnTheBoard(t *testing.T) {
	s, vt, st := askScreen(t)
	at := s.now()
	s.mu.Lock()
	s.now = func() time.Time { return at }
	s.mu.Unlock()
	step := func(key string) {
		at = at.Add(time.Second)
		s.typed([]byte(key))
	}
	s.state(loop.DriveState{State: "working", StopAfter: &loop.AfterLaneAsk{Source: loop.AfterLaneKeys, At: at}})
	if !screenHolds(vt, "n stop now or keep going") {
		t.Fatalf("a stop set offers no stop now or keep going:\n%s", strings.Join(vt.screen(), "\n"))
	}
	for _, key := range []string{"k", "n", "n", "n"} {
		step(key)
	}
	if got := st.kinds(); len(got) != 0 {
		t.Fatalf("k, then n three times, applied %v", driveKindWords(got))
	}
	if !screenHolds(vt, "ESC back   y stop all   k keep going") {
		t.Fatalf("n did not open the stop question with k to keep going:\n%s", strings.Join(vt.screen(), "\n"))
	}
	step("k")
	step("n")
	step("y")
	if got := strings.Join(driveKindWords(st.kinds()), ","); got != "keep-going,now" {
		t.Fatalf("k at the question, then n and y, applied %s", got)
	}
}

// TestAPasteNeverWithdrawsOrMakesAStop: while a stop after the run in hand is
// set, a paste that carries k or n among other keys (with no bracketed paste,
// one clean read of several keys) changes no stop, even where k is otherwise
// a move: the stop still holds, its keys are still offered, and the paste is
// said to be ignored.
func TestAPasteNeverWithdrawsOrMakesAStop(t *testing.T) {
	for _, paste := range []string{"on", "jn", "nj", "kn", "nk", "nn"} {
		t.Run(paste, func(t *testing.T) {
			s, vt, st := askScreen(t)
			s.state(loop.DriveState{State: "working", StopAfter: &loop.AfterLaneAsk{Source: loop.AfterLaneKeys, At: s.now()}})
			s.typed([]byte(paste))
			if got := st.kinds(); len(got) != 0 {
				t.Fatalf("the paste %q applied %v", paste, driveKindWords(got))
			}
			if !screenHolds(vt, "n stop now or keep going") {
				t.Fatalf("after the paste %q the stop is no longer offered:\n%s", paste, strings.Join(vt.screen(), "\n"))
			}
			if !screenHolds(vt, "keys came together and were ignored") && !screenHolds(vt, "keys ignored") {
				t.Fatalf("the paste %q was dropped silently:\n%s", paste, strings.Join(vt.screen(), "\n"))
			}
		})
	}
}

// TestAnAnswerTooCloseToTheKeyBeforeItIsAskedForAgain: on a clock that stands
// still, a after q comes sooner than drivescreen.StopKeyGap: it sets nothing,
// the question stays open and one line asks for it again; a second later it
// is taken. Keys that come together with q set nothing and say so.
func TestAnAnswerTooCloseToTheKeyBeforeItIsAskedForAgain(t *testing.T) {
	s, vt, st := askScreen(t)
	at := s.now()
	s.mu.Lock()
	s.now = func() time.Time { return at }
	s.mu.Unlock()
	s.typed([]byte("q"))
	s.typed([]byte("a"))
	if got := st.kinds(); len(got) != 0 {
		t.Fatalf("an answer too soon set %v", got)
	}
	if !screenHolds(vt, "press a again") || !screenHolds(vt, "Stop all lanes?") {
		t.Fatalf("the answer too soon was not asked for again:\n%s", strings.Join(vt.screen(), "\n"))
	}
	s.mu.Lock()
	s.now = func() time.Time { return at.Add(time.Second) }
	s.mu.Unlock()
	s.typed([]byte("a"))
	if got := st.kinds(); len(got) != 1 || got[0] != driveStopAfter {
		t.Fatalf("a in time applied %v", got)
	}
	s.typed([]byte("qa"))
	if got := st.kinds(); len(got) != 1 {
		t.Fatalf("q and a in one read applied %v", got)
	}
	if !screenHolds(vt, "keys came together and were ignored") && !screenHolds(vt, "keys ignored") {
		t.Fatalf("q and a in one read were dropped silently:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// TestAScreenThatStopsReadingKeysDetachesFromTheStops: once the region ends
// for a window too narrow, and at the screen's finish, the screen detaches
// itself, so an interrupt takes the levels where no key is read.
func TestAScreenThatStopsReadingKeysDetachesFromTheStops(t *testing.T) {
	s, _, st := askScreen(t)
	s.finish()
	if n := len(st.attached); n != 2 || st.attached[1] != nil {
		t.Fatalf("the finished screen did not detach from the stops: %v", st.attached)
	}
	plain, _ := boardScreen(t)
	ps := &fakeStops{}
	plain.mu.Lock()
	plain.keys = nil
	plain.mu.Unlock()
	plain.takeStops(ps)
	if len(ps.attached) != 0 {
		t.Fatalf("a screen that reads no key attached itself: %v", ps.attached)
	}
}

// TestTheDrivesKeyModePassesTheFlowControlKeys: the drive enters key mode
// with term.PassControls, so a C-s typed at the board never stops the
// terminal's output and the drive's writes behind it.
func TestTheDrivesKeyModePassesTheFlowControlKeys(t *testing.T) {
	var got []term.KeyOption
	was := driveTermKeys
	t.Cleanup(func() { driveTermKeys = was })
	driveTermKeys = func(_ *os.File, _ term.Hooks, opts ...term.KeyOption) (driveKeys, error) {
		got = opts
		return nil, errors.New("no key mode in a test")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close(); w.Close() })
	_, _ = driveStartKeys(r, term.Hooks{})
	if len(got) != 1 || got[0] != term.PassControls {
		t.Fatalf("key mode was entered with %v, want PassControls", got)
	}
}

// TestAnInterruptAtARealDrivesBoardAsksFirst: through the drive's own start,
// at a terminal whose keys the board reads, the first interrupt opens the
// stop question on the screen and sets nothing, and a typed at the terminal
// then sets the stop after the run in hand from the keys. Watched failing: the
// interrupt set the stop at once, from the interrupt, and asked nothing.
func TestAnInterruptAtARealDrivesBoardAsksFirst(t *testing.T) {
	var sig *driveSignals
	was := driveSignalsMade
	t.Cleanup(func() { driveSignalsMade = was })
	driveSignalsMade = func(s *driveSignals) { sig = s }
	asked := false
	replayDrive(t, replayConfig{cols: 90, rows: 30, at: func(name string, r *replayed) {
		if name != "first-lane-implementing" || asked {
			return
		}
		asked = true
		if sig == nil || sig.after == nil {
			t.Fatal("the drive's signal handling is not armed")
		}
		sig.signal(syscall.SIGINT)
		waitScreen(t, r.vt, "Stop all lanes?")
		if ask, ok := sig.after.Asked(); ok {
			t.Fatalf("the first interrupt set the stop after the lane: %+v", ask)
		}
		r.scr.mu.Lock()
		now := r.scr.now
		r.scr.now = func() time.Time { return now().Add(time.Second) }
		r.scr.mu.Unlock()
		r.vt.typeKeys("a")
		deadline := time.Now().Add(5 * time.Second)
		for {
			if ask, ok := sig.after.Asked(); ok {
				if ask.Source != loop.AfterLaneKeys {
					t.Fatalf("the answer set the stop from %q, want the keys", ask.Source)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("a set no stop after the lane:\n%s", strings.Join(r.vt.screen(), "\n"))
			}
			time.Sleep(5 * time.Millisecond)
		}
	}})
	if !asked {
		t.Fatal("the replay never reached the moment the interrupt is sent at")
	}
}

// waitScreen waits for want on vt's screen.
func waitScreen(t *testing.T, vt *lockedVT, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !screenHolds(vt, want) {
		if time.Now().After(deadline) {
			t.Fatalf("the screen never showed %q:\n%s", want, strings.Join(vt.screen(), "\n"))
		}
		time.Sleep(5 * time.Millisecond)
	}
}
