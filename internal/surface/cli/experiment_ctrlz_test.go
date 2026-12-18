package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const typeCtrlZ = "\x1a"

// stoppedWithin reports whether the process is stopped (job control's T)
// at any look within d: a bounded poll, so a stop that never comes ends the
// test in d, not in a hang.
func stoppedWithin(pid int, d time.Duration) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
		if err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "T") {
			return true
		}
	}
	return false
}

// pressesCtrlZ types Ctrl-Z and fails by name if the command is stopped by it.
func (s *experimentSession) pressesCtrlZ() {
	s.t.Helper()
	s.pty.Type(s.t, typeCtrlZ)
	if stoppedWithin(s.pid, 1500*time.Millisecond) {
		_ = syscall.Kill(s.pid, syscall.SIGCONT)
		s.t.Fatal("Ctrl-Z in the middle of a try stopped abcd, and left its tries running on")
	}
}

// Ctrl-Z in the middle of a try does nothing: the run goes on and ends as it
// would have, and Ctrl-C still stops everything.
func TestCtrlZInTheMiddleOfARunDoesNothing(t *testing.T) {
	t.Run("the run goes on and ends as it would", func(t *testing.T) {
		w := newExperimentWorld(t)
		if err := os.WriteFile(filepath.Join(w.bin, "gate"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		s := w.startUnder(t, underAJobShell, 80, 40)
		s.toStart()
		s.presses("y")
		for deadline := time.Now().Add(experimentWait); ; time.Sleep(20 * time.Millisecond) {
			if raw, _ := os.ReadFile(filepath.Join(w.bin, "tries")); len(raw) > 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("the first try never began; the terminal shows:\n%q", s.pty.Output())
			}
		}
		s.pressesCtrlZ()
		if err := os.WriteFile(filepath.Join(w.bin, "open"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		s.exitsWith(0)
		if rows := strings.Join(s.screen().Rows(), "\n"); !strings.Contains(rows, "✓ Finished") {
			t.Errorf("the end is\n%s\nwant Finished", rows)
		}
	})
	t.Run("Ctrl-C still stops everything", func(t *testing.T) {
		w := newExperimentWorld(t)
		w.holdAfter(t, 1)
		s := w.startUnder(t, underAJobShell, 80, 40)
		s.toStart()
		s.presses("y")
		var pids []int
		for deadline := time.Now().Add(experimentWait); len(pids) != 2; time.Sleep(20 * time.Millisecond) {
			raw, _ := os.ReadFile(filepath.Join(w.bin, "pids"))
			for _, f := range strings.Fields(string(raw)) {
				n, err := strconv.Atoi(f)
				if err != nil {
					t.Fatal(err)
				}
				pids = append(pids, n)
			}
			if time.Now().After(deadline) {
				t.Fatalf("the second try never began; the terminal shows:\n%q", s.pty.Output())
			}
		}
		s.pressesCtrlZ()
		s.pty.Type(t, typeCtrlC)
		s.exitsWith(130)
		for _, pid := range pids {
			gone(t, pid)
		}
	})
}

// A child of the run still stops on SIGTSTP: nothing in the run's process
// ignores the signal for the children it starts, so a check that tests job
// control behaves as in a shell. Two things are judged. Where /proc says it
// (Linux), the stand-in builder reports the signals it inherited as ignored, and
// SIGTSTP is not among them. Everywhere, a grandchild that sends itself the
// signal stops; but a shell that resets the signal in the children it forks
// (macOS's sh) hides an ignore from that, so on macOS, which has no way to read
// the ignored signals of a process, only the first judgement can catch it, and
// it is not made there.
func TestAChildOfTheRunStillStopsOnSIGTSTP(t *testing.T) {
	w := newExperimentWorld(t)
	if err := os.WriteFile(filepath.Join(w.bin, "tstp"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// Under a job-control shell: in the leader's own group the kernel would
	// discard the stop and the test would prove nothing.
	s := w.startUnder(t, underAJobShell, 80, 40)
	s.toStart()
	s.presses("y")
	s.exitsWith(0)
	if raw, err := os.ReadFile(filepath.Join(w.bin, "ignored")); err == nil {
		mask, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 16, 64)
		if err != nil {
			t.Fatalf("the ignored signals %q are not a mask: %v", raw, err)
		}
		if mask&(1<<(syscall.SIGTSTP-1)) != 0 {
			t.Errorf("the try inherited SIGTSTP as ignored (mask %x): the run ignores the signal for what it starts", mask)
		}
	} else if runtime.GOOS == "linux" {
		t.Fatalf("the try never said which signals it inherited as ignored: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(w.bin, "tstpresult"))
	if err != nil {
		t.Fatalf("the try never said what its child did with SIGTSTP: %v", err)
	}
	if strings.TrimSpace(string(got)) != "stopped" {
		t.Errorf("a child that sent itself SIGTSTP %s, want stopped", strings.TrimSpace(string(got)))
	}
}
