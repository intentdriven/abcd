package cli

// drain_drive_paused.go names a drive paused in another window
// (iss-2612080850202953): a start that finds the checkout's lock held reads
// the holder's process from the drive's state, and where that process is
// stopped by job control it says so, with its pid and the two ways on, rather
// than leaving the person to look for a drive that seems to hold nothing.

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/refusal"
)

// anotherDriveError is what a start that lost the checkout's lock ends on:
// errAnotherDrive, or where the drive that holds it is paused in another
// window, a refusal that names its pid and says fg there resumes it and C-c
// there stops it.
func anotherDriveError(repoRoot string) error {
	st, err := loop.ReadDriveState(repoRoot, time.Now())
	// A state read as stopped is a drive that is gone or ended, whose pid
	// may be another process's by now.
	if err != nil || st.State == loop.DriveStopped || st.Process.PID <= 0 || !driveProcessStopped(st.Process.PID) {
		return errAnotherDrive
	}
	return refused(3, refusal.DrainDrivePaused, fmt.Sprintf("abcd drain --drive: a drive is paused in another window > pid %d; fg there resumes it, C-c there stops it; nothing started, nothing reserved", st.Process.PID))
}

// driveProcessStopped reports whether the process pid is stopped by job
// control, as ps reads its state (T), a seam the tests replace. A process ps
// cannot read is taken as not stopped.
var driveProcessStopped = func(pid int) bool {
	ps := ""
	for _, p := range []string{"/bin/ps", "/usr/bin/ps"} {
		if _, err := exec.LookPath(p); err == nil {
			ps = p
			break
		}
	}
	if ps == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// #nosec G204 -- ps is a fixed path; the pid is a number.
	c := exec.CommandContext(ctx, ps, "-o", "stat=", "-p", strconv.Itoa(pid))
	c.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin"}
	var out bytes.Buffer
	c.Stdout = &out
	if c.Run() != nil {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(out.String()), "T")
}
