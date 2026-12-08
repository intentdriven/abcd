package cli

// drain_drive_board.go is the drive's board as the person works it (the 8 Dec
// ruling on the live drive screen, dcn-2612080855587672): the keys read from
// the terminal and what each asks of the drive, the plain feed written where
// no region stands, and the pause a suspend makes (iss-2612080850202953).
// drivescreen.Board holds the view and the selection and says what a key
// asks; this file does it.

import (
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
)

// typed takes one read of the terminal from the reader of its answers: its
// keys, by name, go to the board, and a lone Esc is decided once
// drivekeys.EscWait has passed with nothing after it.
func (s *driveScreen) typed(b []byte) {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.keys == nil {
		return
	}
	now := s.now()
	r := s.keys.Feed(b, now)
	if r.Overdue != nil {
		s.takeKeysLocked(*r.Overdue, now)
	}
	s.takeKeysLocked(r, now)
	s.armKeysLocked(now)
}

// armKeysLocked sets the wait for what the key reader holds, if anything. The
// caller holds mu.
func (s *driveScreen) armKeysLocked(now time.Time) {
	if s.keyTimer != nil {
		s.keyTimer.Stop()
		s.keyTimer = nil
	}
	at, ok := s.keys.Deadline()
	if !ok {
		return
	}
	s.keyTimer = time.AfterFunc(max(at.Sub(now), time.Millisecond), func() {
		defer driveRecoverRestoring()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.closed || s.keys == nil {
			return
		}
		// The screen's clock may stand still (a test's); the wait is over
		// when the timer fires.
		now := s.now()
		if at, ok := s.keys.Deadline(); ok && now.Before(at) {
			now = at
		}
		s.takeKeysLocked(s.keys.Expire(now), now)
		s.armKeysLocked(now)
	})
}

// driveMoveKeys are the keys a read of several may still carry: the moves.
var driveMoveKeys = map[string]bool{"up": true, "down": true, "C-p": true, "C-n": true, "k": true, "j": true}

// takeKeysLocked hands r's keys to the board and does what each asks. A read
// that held more than its keys is taken as no key at all, and one that held
// several keys moves the selection only: no run is opened, stopped or
// confirmed on bytes that arrived together. The caller holds mu.
func (s *driveScreen) takeKeysLocked(r drivekeys.Read, now time.Time) {
	if r.Unclean || len(r.Keys) == 0 {
		return
	}
	draw := false
	for _, name := range r.Keys {
		if r.Several && !driveMoveKeys[name] {
			continue
		}
		switch s.board.Key(s.model, name, now) {
		case drivescreen.BoardDraw:
			draw = true
		case drivescreen.BoardLog:
			s.printed = append(s.printed, drivescreen.Line{{Text: s.frame.Mask("the drive's log: " + s.logPath)}})
			draw = true
		case drivescreen.BoardRunLog:
			if run := s.model.Find(s.board.Opened()); run != nil && run.Run != "" {
				s.printed = append(s.printed, drivescreen.Line{{Text: s.frame.Mask("this run's lines: grep " + run.Run + " " + s.logPath)}})
				draw = true
			}
		case drivescreen.BoardStopRun:
			s.stopRunLocked(now)
			draw = true
		}
	}
	if draw {
		// A key is answered at once, whatever the gap since the last write.
		s.last = time.Time{}
		s.drawLocked()
	}
}

// stopRunLocked asks the loop to stop the opened run alone, confirmed on the
// board. A run with no id, or one already asked, is refused and said so. The
// caller holds mu.
func (s *driveScreen) stopRunLocked(now time.Time) {
	issue := s.board.Opened()
	run := s.model.Find(issue)
	if run == nil || run.Run == "" || !s.laneStop.Ask(run.Run, now) {
		s.board.StopTaken(issue)
		s.printed = append(s.printed, drivescreen.Line{{Text: driveLine + "that run could not be asked to stop; the drive goes on with it"}})
		return
	}
	s.logLine(now, driveLine+"the person asked "+run.Run+" ("+issue+") to stop from the drive's screen; it stops at its next step")
}

// feedLocked is the plain feed's part of an event, where no region stands
// (drivescreen.Feed). The caller holds mu.
func (s *driveScreen) feedLocked(ev drivescreen.Event) {
	for _, l := range (drivescreen.Feed{Frame: s.frame, Model: s.model}).Apply(ev) {
		fmt.Fprintln(s.out, s.plainLine(l))
	}
}

// driveSignalLed sends a signal to every lane process group the drive leads, a
// seam the tests count.
var driveSignalLed = procgroup.SignalLed

// pause is the suspend hook (term.OnSuspend): before the drive stops it says
// it is paused, below the region, which is closed, and stops every lane
// process group it leads, which the terminal's stop does not reach; what it
// returns runs once the drive continues, and continues them and says how
// long the drive stood paused.
func (s *driveScreen) pause() func() {
	defer driveRecoverRestoring()
	began := time.Now()
	s.mu.Lock()
	if !s.closed {
		s.pausing = true
		if s.timer != nil {
			s.timer.Stop()
			s.timer = nil
		}
		if s.region && s.live != nil {
			if len(s.printed) > 0 {
				_ = s.live.Draw(s.frame, s.printed, s.regionLines(s.now()))
				s.printed = nil
			}
			_ = s.live.Close()
		}
		for _, l := range s.frame.PausedLines(s.model) {
			fmt.Fprintln(s.out, s.plainLine(l))
		}
		s.logLine(began, driveLine+"paused: the drive and its lanes are stopped until it is continued")
	}
	s.mu.Unlock()
	driveSignalLed(syscall.SIGSTOP)
	return func() {
		driveSignalLed(syscall.SIGCONT)
		s.resumedAfter(time.Since(began))
	}
}

// resumedAfter says the drive runs again after paused: above the region,
// drawn afresh by the key session's continue, or as a line of its own where no
// region stands.
func (s *driveScreen) resumedAfter(paused time.Duration) {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pausing = false
	s.logLine(time.Now(), driveLine+"running again, paused "+paused.Round(time.Second).String())
	if s.closed {
		return
	}
	line := s.frame.RunningAgainLine(paused)
	if !s.region {
		fmt.Fprintln(s.out, s.plainLine(line))
		return
	}
	s.printed = append(s.printed, line)
	if s.term == nil {
		// No key session calls the continue: the region is drawn afresh here.
		s.live.Forget()
		s.started, s.last = false, time.Time{}
		s.drawLocked()
	}
}

// plainLine is l as a line written outside the region: painted in the
// frame's colours where the output is a terminal or a region stands, and as
// its text alone elsewhere, so a file or a pipe takes no escape.
func (s *driveScreen) plainLine(l drivescreen.Line) string {
	if s.painted || s.region {
		return s.frame.Paint(l)
	}
	var b strings.Builder
	for _, sp := range l {
		b.WriteString(sp.Text)
	}
	return b.String()
}
