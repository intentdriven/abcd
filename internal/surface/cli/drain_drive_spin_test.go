package cli

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestDriveScreenSpinsTheWorkingRowOnItsOwnTick: two ticks of the board with
// no event between them draw the working lane's row with two frames of the
// spinner, while a lane that landed and one set aside keep their marks; the
// log holds no frame of it.
func TestDriveScreenSpinsTheWorkingRowOnItsOwnTick(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	vt := newLockedVT(t, 80, 24)
	var log bytes.Buffer
	var raw lockedBuffer
	s := regionScreen(io.MultiWriter(vt, &raw), &log, 80, 24)
	now := yoursAt
	s.now = func() time.Time { return now }
	t.Cleanup(s.finish)
	const working, landed, aside = "iss-2611271403520417", "iss-2611271403520418", "iss-2611271403520419"
	for i, id := range []string{landed, aside, working} {
		run := "run-261128084915622" + string(rune('0'+i))
		s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventOpened, Issue: id, Run: run, Lane: "lane-1", Sentence: "opened"})
	}
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventLanded, Issue: landed, Run: "run-2611280849156220", PR: 7, Sentence: "landed"})
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventSetAside, Issue: aside, Run: "run-2611280849156221", Cause: "c", Sentence: "set aside"})
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventStageStarted, Issue: working, Run: "run-2611280849156222", Lane: "lane-1",
		Stage: "implement", Round: 1, Role: loop.RoleImplementer, Sentence: "started"})
	row := func(id string) string {
		for _, l := range vt.screen() {
			if strings.Contains(l, id) {
				return strings.TrimSpace(l[:strings.Index(l, id)])
			}
		}
		t.Fatalf("no row of %s:\n%s", id, strings.Join(vt.screen(), "\n"))
		return ""
	}
	tick := func() map[string]string {
		s.mu.Lock()
		now = now.Add(100 * time.Millisecond)
		s.mu.Unlock()
		s.tick()
		return map[string]string{working: row(working), landed: row(landed), aside: row(aside)}
	}
	a := tick()
	before := len(raw.String())
	b := tick()
	frame := raw.String()[before:]
	if a[working] == b[working] {
		t.Fatalf("two ticks drew the working row with the same mark %q", a[working])
	}
	for _, id := range []string{landed, aside} {
		if a[id] != b[id] || strings.ContainsAny(a[id], "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏") {
			t.Fatalf("an ended row spins: %q then %q", a[id], b[id])
		}
	}
	if strings.ContainsAny(log.String(), "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏") {
		t.Fatalf("the log holds a spinner frame:\n%s", log.String())
	}
	// The tick's repaint is one synchronized update written over the rows:
	// nothing clears the screen or deletes a row first.
	if strings.Contains(frame, "\x1b[2J") || regexp.MustCompile(`\x1b\[\d*M`).MatchString(frame) ||
		!strings.HasPrefix(frame, "\x1b[?2026h") || !strings.HasSuffix(frame, "\x1b[?2026l") || !strings.Contains(frame, "\x1b[K\r\n") {
		t.Fatalf("the tick's repaint is not written over the rows in one update: %q", frame)
	}
	if !vt.hidden() {
		t.Fatal("the cursor shows while the board stands")
	}
	s.finish()
	if vt.hidden() {
		t.Fatal("the cursor is still hidden once the board ended")
	}
}

// TestDriveScreenShowsTheCursorOnARestoringExit: a drive that ends by the
// restoring path, on a panic or a kill, shows the cursor its board hid.
func TestDriveScreenShowsTheCursorOnARestoringExit(t *testing.T) {
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	vt := newLockedVT(t, 80, 24)
	s := regionScreen(vt, io.Discard, 80, 24)
	was := driveLiveNow.Swap(s.live)
	t.Cleanup(func() { driveLiveNow.Store(was) })
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventOpened, Issue: "iss-2611271403520417", Run: "run-2611280849156220", Lane: "lane-1", Sentence: "opened"})
	if !vt.hidden() {
		t.Fatal("premise: the board hid no cursor")
	}
	s.abandon()
	driveRestoreTerminal()
	if vt.hidden() {
		t.Fatal("the restoring exit left the cursor hidden")
	}
}

// leavingScreen is a region screen whose board has hidden the cursor.
func leavingScreen(t *testing.T) (*lockedVT, *driveScreen) {
	t.Helper()
	wasGap, wasTicks := driveDrawGap, driveScreenTicks
	t.Cleanup(func() { driveDrawGap, driveScreenTicks = wasGap, wasTicks })
	driveDrawGap, driveScreenTicks = 0, false
	vt := newLockedVT(t, 80, 24)
	s := regionScreen(vt, io.Discard, 80, 24)
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventOpened, Issue: "iss-2611271403520417", Run: "run-2611280849156220", Lane: "lane-1", Sentence: "opened"})
	if !vt.hidden() {
		t.Fatal("premise: the board hid no cursor")
	}
	return vt, s
}

// screenClosed reads whether s is closed, under its lock.
func screenClosed(s *driveScreen) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

// TestDriveScreenLeavingShowsTheCursorAndClosesTheScreen: Ctrl-\ ends the
// drive by the key session's relay, which runs no deferred call of the
// drive's, so the key session's Leaving hook is what shows the cursor the
// board hid; it closes the screen first, so no frame drawn after hides it.
func TestDriveScreenLeavingShowsTheCursorAndClosesTheScreen(t *testing.T) {
	vt, s := leavingScreen(t)
	h := s.keyHooks()
	if h.Leaving == nil {
		t.Fatal("the drive's key session has no Leaving hook")
	}
	h.Leaving()
	if vt.hidden() {
		t.Fatal("Leaving left the cursor hidden")
	}
	if !screenClosed(s) {
		t.Fatal("Leaving did not close the screen")
	}
	s.event(loop.DriveEvent{At: yoursAt, Kind: loop.EventOpened, Issue: "iss-2611271403520418", Run: "run-2611280849156220", Lane: "lane-2", Sentence: "opened"})
	if vt.hidden() {
		t.Fatal("a frame drawn after Leaving hid the cursor again")
	}
}

// TestDriveExitRestoringClosesTheScreenBeforeTheExit: the kill's exit closes
// the standing screen under its lock and shows its cursor before the process
// ends, so no frame is part-way written when it does.
func TestDriveExitRestoringClosesTheScreenBeforeTheExit(t *testing.T) {
	vt, s := leavingScreen(t)
	wasScreen, wasLive, wasExit := driveScreenStanding.Swap(s), driveLiveNow.Swap(s.live), driveExit
	t.Cleanup(func() { driveScreenStanding.Store(wasScreen); driveLiveNow.Store(wasLive); driveExit = wasExit })
	var closed, hidden bool
	exited := -1
	driveExit = func(code int) { exited, closed, hidden = code, screenClosed(s), vt.hidden() }
	driveExitRestoring(7)
	if exited != 7 {
		t.Fatalf("the exit was %d, want 7", exited)
	}
	if !closed || hidden {
		t.Fatalf("at the exit the screen was closed %v and the cursor hidden %v; want closed and shown", closed, hidden)
	}
}

// TestDriveScreenLeavingNeverWaitsUnboundedForTheLock: a draw stalled with
// the screen's lock held never holds the way out: leave gives up on the lock
// after driveLeaveWait and shows the cursor all the same.
func TestDriveScreenLeavingNeverWaitsUnboundedForTheLock(t *testing.T) {
	vt, s := leavingScreen(t)
	was := driveLeaveWait
	t.Cleanup(func() { driveLeaveWait = was })
	driveLeaveWait = 20 * time.Millisecond
	s.mu.Lock()
	done := make(chan struct{})
	go func() { s.leave(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		s.mu.Unlock()
		t.Fatal("leave waited on the held lock past its bound")
	}
	s.mu.Unlock()
	if vt.hidden() {
		t.Fatal("leave left the cursor hidden when it could not take the lock")
	}
}
