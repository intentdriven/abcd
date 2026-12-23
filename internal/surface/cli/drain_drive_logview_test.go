package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

// The log view on the drive's screen: what it reads of the drive's log, and
// how (the security review of 625e395cd2, F4, and its note on host words).

// logViewScreen is a board screen whose log is name in a fresh checkout,
// holding text, with the log view opened by l.
func logViewScreen(t *testing.T, text string) (*driveScreen, *lockedVT, string) {
	t.Helper()
	s, vt := boardScreen(t)
	root := t.TempDir()
	path := filepath.Join(root, "drive.log")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.repoRoot, s.logPath = root, "drive.log"
	s.mu.Unlock()
	return s, vt, path
}

func logViewRefresh(s *driveScreen) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshLogLocked()
	s.last = time.Time{}
	s.drawLocked()
}

// The log keeps a note whole, the words written for a host session among
// them (Full); its view on the drive's screen leaves those words out, as
// every line the drive says does.
func TestTheLogViewLeavesOutWordsWrittenForAHostSession(t *testing.T) {
	const whole = "2026-12-08T08:40:00Z run-2612030000000001 is left as it stands; `abcd implement step --run run-2612030000000001` claims it\n"
	s, vt, _ := logViewScreen(t, whole)
	s.typed([]byte("l"))
	if !screenHolds(vt, "is left as it stands") {
		t.Fatalf("the log view does not show the note:\n%s", strings.Join(vt.screen(), "\n"))
	}
	if screenHolds(vt, "implement step") {
		t.Fatalf("the log view shows words written for a host session:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// While the log view is open it reads only what the log gained: bytes
// already read are not read again.
func TestTheLogViewReadsOnlyWhatTheLogGained(t *testing.T) {
	s, vt, path := logViewScreen(t, "2026-12-08T08:40:00Z first line\n")
	s.typed([]byte("l"))
	if !screenHolds(vt, "first line") {
		t.Fatalf("the log view does not show the log:\n%s", strings.Join(vt.screen(), "\n"))
	}
	// The same bytes rewritten in place, and a line added: a view that read
	// the whole log again would show the rewrite.
	if err := os.WriteFile(path, []byte("2026-12-08T08:40:00Z FIRST LINE\n2026-12-08T08:41:00Z second line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	logViewRefresh(s)
	if !screenHolds(vt, "second line") {
		t.Fatalf("the log view did not take the added line:\n%s", strings.Join(vt.screen(), "\n"))
	}
	if screenHolds(vt, "FIRST LINE") {
		t.Fatalf("the log view read again what it had read:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// The log view never reads the log through a symbolic link.
func TestTheLogViewNeverFollowsALink(t *testing.T) {
	s, vt, path := logViewScreen(t, "")
	elsewhere := filepath.Join(t.TempDir(), "other.log")
	if err := os.WriteFile(elsewhere, []byte("2026-12-08T08:40:00Z a line from elsewhere\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, path); err != nil {
		t.Fatal(err)
	}
	s.typed([]byte("l"))
	if screenHolds(vt, "a line from elsewhere") {
		t.Fatalf("the log view read through a link:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// The log view never waits on a FIFO at the log's path: the screen, its keys
// and its interrupt handling stay live.
func TestTheLogViewNeverWaitsOnAFIFO(t *testing.T) {
	s, vt, path := logViewScreen(t, "")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("no FIFO here: %v", err)
	}
	s.typed([]byte("l"))
	logViewRefresh(s)
	if !screenHolds(vt, "the log has no lines yet") {
		t.Fatalf("the log view over a FIFO:\n%s", strings.Join(vt.screen(), "\n"))
	}
}

// However long the log view stays open on a growing log, it keeps at most
// driveLogBytes of it, the newest lines.
func TestTheLogViewKeepsAtMostItsBytes(t *testing.T) {
	line := "2026-12-08T08:40:00Z " + strings.Repeat("x", 900) + "\n"
	chunk := strings.Repeat(line, 1000)
	s, _, path := logViewScreen(t, chunk)
	s.typed([]byte("l"))
	for i := range 5 {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = f.WriteString(chunk + "2026-12-08T08:41:00Z last of round " + string(rune('a'+i)) + "\n")
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		logViewRefresh(s)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	size := 0
	for _, l := range s.logLines {
		size += len(l)
	}
	if size > driveLogBytes {
		t.Fatalf("the log view holds %d bytes, more than %d", size, driveLogBytes)
	}
	if n := len(s.logLines); n == 0 || !strings.HasSuffix(s.logLines[n-1], "last of round e") {
		t.Fatal("the log view dropped the newest lines")
	}
}

// A line cut inside a quoted text still leaves that text out whole where it
// names a host session's command: the quote the cut left open runs to the end,
// so nothing in it is shown as abcd's own words (iss-2612230954323343).
func TestTheLogViewLeavesOutAQuoteItsCutLeftOpen(t *testing.T) {
	const said = "2026-12-08T08:40:00Z run-1 is stuck, so the next move hands it back"
	line := said + ", the reason recorded " + strconv.Quote("it stopped in implement step; go on, "+strings.Repeat("\"", driveLogHostLine))
	if got := driveHostFreeLogLine(line); got != said {
		t.Fatalf("the view shows %.200q, want %q", got, said)
	}
}

// A line longer than driveLogHostLine is cut to its first driveLogHostLine
// bytes, at a character's start, and that is judged for words written for a
// host session like any other line: the view never shows them, nor more of
// the line.
func TestTheLogViewCutsALongLineBeforeItJudgesIt(t *testing.T) {
	long := "2026-12-08T08:40:00Z run-2612030000000001 is left as it stands; `abcd implement step --run run-2612030000000001` claims it" +
		strings.Repeat(", é", driveLogHostLine/3)
	s, _, _ := logViewScreen(t, long+"\n")
	s.typed([]byte("l"))
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.logLines) != 1 {
		t.Fatalf("the long line read as %d lines", len(s.logLines))
	}
	got := s.logLines[0]
	if strings.Contains(got, "implement step") {
		t.Fatalf("the long line shows words written for a host session: %.160q", got)
	}
	if len(got) > driveLogHostLine || !utf8.ValidString(got) || !strings.HasPrefix(got, "2026-12-08T08:40:00Z run-2612030000000001 is left as it stands") {
		t.Fatalf("the long line is shown as %d bytes, valid %v: %.160q", len(got), utf8.ValidString(got), got)
	}
}
