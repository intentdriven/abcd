package cli

// drain_drive_board.go is the drive's board as the person works it (the 8 Dec
// ruling on the live drive screen, dcn-2612080855587672): the keys read from
// the terminal and what each asks of the drive, the plain feed written where
// no region stands, and the pause a suspend makes (iss-2612080850202953).
// drivescreen.Board holds the view and the selection and says what a key
// asks; this file does it.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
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
// confirmed, and no stop is asked, set or withdrawn, on bytes that arrived
// together. Where such a read held a key that would have opened the stop
// question or answered it, one line says it was not taken, so it is never
// silent (spc-2611251808081374, "A paste never acts"). The caller holds mu.
func (s *driveScreen) takeKeysLocked(r drivekeys.Read, now time.Time) {
	if len(r.Keys) == 0 {
		return
	}
	if r.Unclean || r.Several {
		for _, name := range r.Keys {
			if s.board.StopKey(s.model, name) {
				if len(r.Keys) == 1 {
					s.printed = append(s.printed, s.frame.KeyAgain(name))
				} else {
					s.printed = append(s.printed, s.frame.KeysIgnored(len(r.Keys)))
				}
				s.last = time.Time{}
				s.drawLocked()
				break
			}
		}
		if r.Unclean {
			return
		}
	}
	draw := false
	for _, name := range r.Keys {
		// A key that may set, make or withdraw a stop is never taken from a
		// read of several, even where it is otherwise a move (k while a stop
		// is set): its line above says it was ignored.
		if r.Several && (!driveMoveKeys[name] || s.board.StopKey(s.model, name)) {
			continue
		}
		switch s.board.Key(s.model, name, now) {
		case drivescreen.BoardDraw:
			draw = true
		case drivescreen.BoardLog:
			s.openLogLocked(nil, "")
			draw = true
		case drivescreen.BoardRunLog:
			if run := s.model.Find(s.board.Opened()); run != nil && run.Run != "" {
				path := []string{"run " + s.frame.ShortID(&s.model.IDs, run.Issue)}
				if run.Lane != "" {
					path = append(path, strings.ReplaceAll(run.Lane, "-", " "))
				}
				s.openLogLocked(append(path, run.Issue), run.Run)
				draw = true
			}
		case drivescreen.BoardStopRun:
			s.stopRunLocked(now)
			draw = true
		case drivescreen.BoardAgain:
			s.printed = append(s.printed, s.frame.KeyAgain(name))
			draw = true
		case drivescreen.BoardStopAfter:
			s.applyStopLocked(driveStopAfter)
			draw = true
		case drivescreen.BoardStopNow:
			s.applyStopLocked(driveStopNow)
			draw = true
		case drivescreen.BoardKeepGoing:
			s.applyStopLocked(driveStopKeepGoing)
			draw = true
		}
	}
	if draw {
		// A key is answered at once, whatever the gap since the last write.
		s.last = time.Time{}
		s.drawLocked()
	}
}

// driveStopper is what the screen's keys stop the drive through: the drive's
// signal handling (driveSignals), which applies every stop the one way
// whichever of the keys, a signal or the headless channel makes it, and opens
// the stop question through the screen on an interrupt while keys are read.
type driveStopper interface {
	applyDriveStop(kind driveStopKind, source loop.AfterLaneSource) (driveStopDone, error)
	attachKeys(keys driveStopAsker)
}

// takeStops hands the screen the drive's stops: where the screen reads keys,
// its answers to the stop question go to st, and an interrupt opens the
// question (attachKeys); where it reads none, st is not attached and an
// interrupt takes the levels where no key is read.
func (s *driveScreen) takeStops(st driveStopper) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.keys == nil || st == nil {
		return
	}
	s.stops = st
	st.attachKeys(s)
}

// dropStopsLocked detaches the screen from the drive's stops, once it reads
// keys no more (the region ended, or the screen closed): an interrupt then
// takes the levels where no key is read. The caller holds mu.
func (s *driveScreen) dropStopsLocked() {
	if s.stops != nil {
		s.stops.attachKeys(nil)
		s.stops = nil
	}
}

// askStop opens the stop question, the seam the signal handling calls for an
// interrupt where keys are read (driveStopAsker). It sets nothing.
func (s *driveScreen) askStop() {
	defer driveRecoverRestoring()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.keys == nil {
		return
	}
	s.board.Ask(s.now())
	s.last = time.Time{}
	s.drawLocked()
}

// applyStopLocked applies a stop of kind from the keys. The loop says what a
// stop after the run in hand, or its withdrawal, did; a stop now is said by the
// signal handling. A stop refused, or one that changed nothing, is said here.
// The caller holds mu; the stops never take it back (lock order: the screen's,
// then the signal handling's).
func (s *driveScreen) applyStopLocked(kind driveStopKind) {
	if s.stops == nil {
		return
	}
	done, err := s.stops.applyDriveStop(kind, loop.AfterLaneKeys)
	switch {
	case err != nil:
		s.printed = append(s.printed, drivescreen.Line{{Text: driveLine + err.Error()}})
	case !done.Changed && kind == driveStopAfter:
		s.printed = append(s.printed, drivescreen.Line{{Text: driveLine + "a stop after the run in hand is already set"}})
	}
}

// stopRunLocked asks the loop to stop the lane the board asked of alone,
// confirmed on the board. A run with no id, or one already asked, is refused
// and said so. The caller holds mu.
func (s *driveScreen) stopRunLocked(now time.Time) {
	issue := s.board.Target()
	run := s.model.Find(issue)
	if run == nil || run.Run == "" || !s.laneStop.Ask(run.Run, now) {
		s.board.StopTaken(issue)
		s.printed = append(s.printed, drivescreen.Line{{Text: driveLine + "that run could not be asked to stop; the drive goes on with it"}})
		return
	}
	s.logLine(now, driveLine+"the person asked "+run.Run+" ("+issue+") to stop from the drive's screen; it stops at its next step")
}

// driveLogMost is the most of the log's tail the screen reads into its pager
// at once; driveLogKeep and driveLogBytes the most lines, and bytes, it keeps
// of it; driveLogHostLine the most of one line it shows, a longer one cut to
// its first driveLogHostLine bytes before it is judged for words written for
// a host session (loop.HostFree), so no line is judged or shown longer.
const (
	driveLogMost     = 1 << 20
	driveLogKeep     = 20000
	driveLogBytes    = 4 << 20
	driveLogHostLine = 4096
)

// openLogLocked opens the log view on the drive's log, its path parts the
// lanes it is of, its lines those that name run where run is not "". The
// caller holds mu.
func (s *driveScreen) openLogLocked(path []string, run string) {
	s.logRun = run
	lines, next, _ := driveReadLog(s.repoRoot, s.logPath, run, -1)
	s.logSize, s.logLines = next, lines
	s.board.ShowLog(path, lines)
}

// refreshLogLocked reads what the log gained while the log view is open: only
// the bytes after the last whole line read, or the tail again where the log
// shrank or gained more than driveLogMost. The caller holds mu.
func (s *driveScreen) refreshLogLocked() {
	if _, open := s.board.LogOpen(); !open || s.logPath == "" {
		return
	}
	info, err := os.Lstat(filepath.Join(s.repoRoot, filepath.FromSlash(s.logPath)))
	if err != nil || !info.Mode().IsRegular() || info.Size() == s.logSize {
		return
	}
	lines, next, whole := driveReadLog(s.repoRoot, s.logPath, s.logRun, s.logSize)
	if next == s.logSize && !whole {
		return
	}
	if whole {
		s.logLines = lines
	} else {
		s.logLines = driveKeepLog(append(s.logLines, lines...))
	}
	s.logSize = next
	s.board.LogLines(s.logLines)
}

// driveOpenLog opens the drive's log, rel in the checkout at root, for
// reading: never through a symbolic link, never waiting on a FIFO or a
// device, and only where it is a regular file.
func driveOpenLog(root, rel string) (*os.File, int64, bool) {
	f, err := os.OpenFile(filepath.Join(root, filepath.FromSlash(rel)), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, 0, false
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, 0, false
	}
	return f, info.Size(), true
}

// driveReadLog reads the drive's log, rel in the checkout at root, from the
// offset from: the whole lines written since, where from is a whole line's
// end within the log and less than driveLogMost behind its end; otherwise
// (from < 0 among them) its tail, at most driveLogMost bytes, the first line
// dropped where the read began part-way through it, and whole is set. Only
// the lines that name run are kept where run is not "", the newest at most
// driveLogKeep lines and driveLogBytes bytes (driveKeepLog), each cut to its
// first driveLogHostLine bytes and with the words written for a host session
// left out (driveHostFreeLogLine), as every line the drive says leaves them
// out. next is the
// end of the last whole line read; a log that cannot be read gives no lines
// and next as from.
func driveReadLog(root, rel, run string, from int64) (lines []string, next int64, whole bool) {
	if rel == "" {
		return nil, from, false
	}
	f, size, ok := driveOpenLog(root, rel)
	if !ok {
		return nil, from, false
	}
	defer f.Close()
	start := from
	if from < 0 || from > size || size-from > driveLogMost {
		start, whole = max(0, size-driveLogMost), true
	}
	buf := make([]byte, size-start)
	n, _ := f.ReadAt(buf, start)
	buf = buf[:n]
	// Only whole lines are taken; a line still being written is read once
	// its end is.
	end := strings.LastIndexByte(string(buf), '\n') + 1
	next = start + int64(end)
	if end == 0 {
		return nil, start, whole
	}
	all := strings.Split(string(buf[:end-1]), "\n")
	if whole && start > 0 {
		all = all[1:]
	}
	for _, l := range all {
		if run != "" && !strings.Contains(l, run) {
			continue
		}
		lines = append(lines, driveHostFreeLogLine(l))
	}
	return driveKeepLog(lines), next, whole
}

// driveKeepLog is the last of lines the log view keeps: at most driveLogKeep
// lines and driveLogBytes bytes, in a slice of its own where it drops any.
func driveKeepLog(lines []string) []string {
	from, size := len(lines), 0
	for from > 0 && len(lines)-from < driveLogKeep && size+len(lines[from-1]) <= driveLogBytes {
		from--
		size += len(lines[from])
	}
	if from == 0 {
		return lines
	}
	return append([]string(nil), lines[from:]...)
}

// driveHostFreeLogLine is one line of the drive's log as its view shows it:
// cut to its first driveLogHostLine bytes, at a character's start, then its
// stamp as written and its words through loop.HostFree.
func driveHostFreeLogLine(l string) string {
	if len(l) > driveLogHostLine {
		cut := driveLogHostLine
		for cut > 0 && !utf8.RuneStart(l[cut]) {
			cut--
		}
		l = l[:cut]
	}
	if head, rest, ok := strings.Cut(l, " "); ok {
		if _, err := time.Parse(time.RFC3339, head); err == nil {
			return head + " " + loop.HostFree(rest)
		}
	}
	return loop.HostFree(l)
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
