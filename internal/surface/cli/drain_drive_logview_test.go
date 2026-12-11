package cli

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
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
