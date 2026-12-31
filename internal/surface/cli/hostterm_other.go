//go:build !darwin && !linux

package cli

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

// hostTermExit is how a session on abcd's own terminal ended.
type hostTermExit struct {
	Status     syscall.WaitStatus
	Signal     os.Signal
	Unfinished bool
	Unanswered bool
}

// runHostTerm refuses: running the host on a terminal of abcd's own is built
// for macOS and Linux alone.
func runHostTerm(*exec.Cmd, *os.File, *os.File) (hostTermExit, error) {
	return hostTermExit{}, errors.New("running the host on a terminal of abcd's own is not built for " + runtime.GOOS)
}
