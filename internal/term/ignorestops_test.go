package term

import (
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The stop signal is ignored from the call to the returned restore, and the
// restore puts back what was there; a second call changes nothing.
func TestIgnoreStopsIgnoresUntilRestored(t *testing.T) {
	before := signal.Ignored(syscall.SIGTSTP)
	restore := IgnoreStops()
	if !signal.Ignored(syscall.SIGTSTP) {
		t.Fatal("the stop signal is not ignored after IgnoreStops")
	}
	restore()
	restore()
	if got := signal.Ignored(syscall.SIGTSTP); got != before {
		t.Errorf("the stop signal is ignored = %v after the restore, want %v", got, before)
	}
}

// A stop that was already ignored stays ignored: the restore leaves it.
func TestIgnoreStopsLeavesAStopAlreadyIgnored(t *testing.T) {
	signal.Ignore(syscall.SIGTSTP)
	t.Cleanup(func() { signal.Reset(syscall.SIGTSTP) })
	IgnoreStops()()
	if !signal.Ignored(syscall.SIGTSTP) {
		t.Error("a stop ignored from the start was put back to the default")
	}
}

// What a child does with the ignored stop: it inherits it, as exec keeps what
// was ignored. A shell that stops itself with SIGTSTP goes on.
func TestAChildStartedWhileStopsAreIgnoredInheritsThem(t *testing.T) {
	restore := IgnoreStops()
	defer restore()
	cmd := exec.Command("/bin/sh", "-c", `kill -TSTP $$; echo alive`)
	done := make(chan string, 1)
	go func() { out, _ := cmd.Output(); done <- string(out) }()
	select {
	case out := <-done:
		if !strings.Contains(out, "alive") {
			t.Errorf("the child printed %q, want alive", out)
		}
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("the child that stopped itself never ended: it did not inherit the ignored stop")
	}
}
