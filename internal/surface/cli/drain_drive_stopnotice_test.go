package cli

// drain_drive_stopnotice_test.go holds what the first interrupt says
// (iss-2612071556025819): its notice comes before the end the stop brings, and is
// sized to what has started.

import (
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

// TestTheStopNoticeComesBeforeTheEnd: the first signal's notice is said before the
// stop takes effect, so a drive that ends at once on the stop says its end after the
// notice, however slow the notice is to write.
func TestTheStopNoticeComesBeforeTheEnd(t *testing.T) {
	var mu sync.Mutex
	var said []string
	write := func(l string) {
		mu.Lock()
		defer mu.Unlock()
		said = append(said, l)
	}
	slow := make(chan struct{})
	s := watchDriveSignals(func() {
		<-slow
		write("stopping")
	}, func() {})
	defer s.close()
	s.ch <- syscall.SIGINT
	select {
	case <-s.stop:
		t.Fatal("the stop took effect before its notice was said")
	case <-time.After(200 * time.Millisecond):
	}
	close(slow)
	<-s.stop
	write("ended")
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(said, ",") != "stopping,ended" {
		t.Fatalf("the notice comes before the end: %q", said)
	}
}

// TestTheStopNoticeFitsAWindow: each line of the notice is short enough for a window
// of 80 columns.
func TestTheStopNoticeFitsAWindow(t *testing.T) {
	if n := utf8.RuneCountInString(driveStopNotice); n >= 80 {
		t.Fatalf("the notice is a paragraph of %d columns: %q", n, driveStopNotice)
	}
}

// TestTheStopNoticeIsSizedToWhatStarted: before any move one line says the drive is
// stopping and how to quit now, and nothing of lanes or reservations; in the middle of
// a step before it, two short lines name the step it finishes first and how to quit
// now; after one, two short lines say how the agents finish and how to quit now.
func TestTheStopNoticeIsSizedToWhatStarted(t *testing.T) {
	idle := driveStopLines(false, "")
	if len(idle) != 1 || !strings.Contains(idle[0], "stopping") || !strings.Contains(idle[0], "Ctrl-C again") ||
		strings.Contains(idle[0], "lane") || strings.Contains(idle[0], "reservation") {
		t.Fatalf("with nothing started, one line: %q", idle)
	}
	step := driveStopLines(false, "the drive's start")
	if len(step) != 2 || step[0] != driveStopStep+"the drive's start" || step[1] != driveStopQuit {
		t.Fatalf("in the middle of a step, two lines naming it: %q", step)
	}
	moved := driveStopLines(true, "iss-1")
	if len(moved) != 2 || !strings.Contains(moved[0], "after each agent's call") || !strings.Contains(moved[1], "Ctrl-C again") {
		t.Fatalf("with lanes in work, two lines: %q", moved)
	}
	for _, l := range append(append(idle, step...), moved...) {
		if !strings.HasPrefix(l, driveLine) || utf8.RuneCountInString(l) >= 80 {
			t.Errorf("a line of the notice: %q", l)
		}
	}
}
