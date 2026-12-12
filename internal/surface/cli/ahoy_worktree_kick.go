package cli

import (
	"fmt"
	"github.com/intentdriven/abcd/internal/core/runner"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// A lane's start is where the Go build cache's limit is kept (iss-2611041338455722):
// a lane is what fills the cache, every build and drain makes them, and a drive
// that runs for weeks makes them all the way through. Prune is too rare to do it
// and the load gate only refuses. The walk took from 115 to 437 seconds on a very
// large cache, so `ahoy worktree trim-cache` runs detached and the lane does not
// wait; the marker holds it to once an hour (worktree.ClaimCacheTrim).
func init() {
	loop.LaneOpened = func(checkout, lane string) {
		home, err := abcdhome.MachineHome()
		if err != nil {
			fmt.Fprintf(os.Stderr, "abcd: the Go build cache was not trimmed at this lane's start: %s\n", shownCacheTrimText(err.Error()))
			return
		}
		kickCacheTrim(os.Stderr, home, []string{checkout, lane}, time.Now(), spawnCacheTrim)
	}
}

// kickCacheTrim starts a trim when one is due, first saying on errw what the last
// one could not do, which had no terminal of its own to say it on. Nothing it
// meets stops the lane: every failure is one line on errw. held is the checkout
// the lane was opened from and the lane's own worktree, which the trim's go is
// held outside of.
func kickCacheTrim(errw io.Writer, home string, held []string, now time.Time, spawn func(dir string, held []string) error) {
	last, due, err := worktree.ClaimCacheTrim(home, now)
	if err != nil {
		fmt.Fprintf(errw, "abcd: the Go build cache was not trimmed at this lane's start: %s\n", shownCacheTrimText(err.Error()))
		return
	}
	if !due {
		return
	}
	if said := lastCacheTrimProblem(last); said != "" {
		fmt.Fprintf(errw, "abcd: the last trim of the Go build cache: %s\n", shownCacheTrimText(said))
	}
	// The trim runs from a directory that holds no checkout, so a lane that
	// names none to hold its go outside of would run whatever go PATH finds
	// in it: none, or one that is no absolute path, starts no trim
	// (tools.LookPath drops such a guard).
	if !heldAbsolute(held) {
		noTrimStarted(errw, home, now, "the trim did not start: the lane named no checkout to hold its go outside of")
		return
	}
	dir, err := worktree.CacheTrimDir(home)
	if err == nil {
		err = spawn(dir, held)
	}
	if err != nil {
		noTrimStarted(errw, home, now, "the trim could not start: "+shownCacheTrimText(err.Error()))
	}
}

// heldAbsolute reports whether held names at least one checkout and every one
// of them is an absolute path.
func heldAbsolute(held []string) bool {
	for _, h := range held {
		if !filepath.IsAbs(h) {
			return false
		}
	}
	return len(held) > 0
}

// noTrimStarted says on errw why the claimed trim did not start, and records it.
// The claim stands, so the next lane an hour on says this rather than that a
// run which never started did not finish.
func noTrimStarted(errw io.Writer, home string, now time.Time, said string) {
	fmt.Fprintf(errw, "abcd: the Go build cache's %s\n", said)
	if serr := worktree.SaveCacheTrim(home, now, worktree.CacheTrim{Skipped: said}); serr != nil {
		fmt.Fprintf(errw, "abcd: the Go build cache's trim could not be recorded: %s\n", shownCacheTrimText(serr.Error()))
	}
}

// lastCacheTrimProblem is what a run left for the next lane to say, "" for a clean
// run or none at all.
func lastCacheTrimProblem(r worktree.CacheTrimRun) string {
	switch {
	case r.StartedAt.IsZero():
		return ""
	case r.Trim == nil:
		return "the one started at " + r.StartedAt.UTC().Format(time.RFC3339) + " did not finish"
	case r.Trim.Skipped != "" || r.Trim.Failed > 0 || r.Trim.OverLimit:
		return cacheTrimLine(*r.Trim, false)
	}
	return ""
}

// spawnCacheTrim starts `ahoy worktree trim-cache` detached from the lane, in dir.
// Its own session, so it outlives the step that started it and the host's ending
// of that step does not reach it; nothing of the caller's held open, so a caller
// reading the step's output through a pipe is not kept waiting for its end, and it
// says what it found through the marker instead. dir is the trim's own directory
// (worktree.CacheTrimDir), so it holds no checkout a prune may remove and no
// program; held is handed on, so the go it asks is held outside each.
var spawnCacheTrim = func(dir string, held []string) error {
	self, err := cacheTrimBinary()
	if err != nil {
		return err
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer devnull.Close()
	cmd := exec.Command(self, cacheTrimArgs(held)...)
	cmd.Dir = dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, devnull, devnull
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	_, err = startDetached(cmd)
	return err
}

// cacheTrimBinary is the abcd a lane's cache trim starts: the binary this
// process runs, which in a drive is its private copy (runner.SelfBinary), so a
// relink or an update of the file the drive started from is never what a lane
// opening starts (iss-2612111459330396); the started file where no copy is held.
func cacheTrimBinary() (string, error) {
	if self := runner.SelfBinary(); self != "" {
		return self, nil
	}
	return os.Executable()
}

// laneCheckoutFlag hands the detached trim a checkout its go is held outside of,
// once for each. It is a lane's own, so it is hidden.
const laneCheckoutFlag = "lane-checkout"

// cacheTrimArgs is the argv a lane's start runs the trim's verb with: each of
// held, held as well as the directory the verb runs from.
func cacheTrimArgs(held []string) []string {
	args := []string{"ahoy", "worktree", "trim-cache"}
	for _, h := range held {
		args = append(args, "--"+laneCheckoutFlag, h)
	}
	return args
}

// startDetached starts cmd and does not wait for it, returning its pid. It is
// still this process's child, so it is waited on once it ends, on a goroutine of
// its own: a drive kicks a trim at a lane's start once an hour and runs for a
// week, and a child released and never waited on stays in the process table as
// a defunct child of the drive (iss-2612080850213227). A process that exits
// first leaves the child to init, which waits on it.
func startDetached(cmd *exec.Cmd) (int, error) {
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	go func() { _ = cmd.Wait() }()
	return cmd.Process.Pid, nil
}
