package procgroup

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// Signalled names the signal that killed a finished process, and reports
// false for one that exited on its own.
func Signalled(ps *os.ProcessState) (syscall.Signal, bool) {
	if ps == nil {
		return 0, false
	}
	ws, ok := ps.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() {
		return 0, false
	}
	return ws.Signal(), true
}

// Interrupted reports whether err is, or wraps, the end of a process killed by
// one of the signals the drive takes as a stop now (SIGINT, SIGTERM, SIGHUP):
// the person's own stop, or a closed terminal, which reaches a child in the
// terminal's process group as it reaches abcd, never a failure of the child's
// own. A kill by a bound (SIGKILL) is not one.
func Interrupted(err error) bool {
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		return false
	}
	sig, ok := Signalled(ee.ProcessState)
	return ok && (sig == syscall.SIGINT || sig == syscall.SIGTERM || sig == syscall.SIGHUP)
}
