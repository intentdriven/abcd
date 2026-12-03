package procgroup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"time"
)

// ErrStartStalled is what a command's start answers when it had not returned
// within its bound (startBounded): the command was abandoned, and is never
// read or waited for by the caller.
var ErrStartStalled = errors.New("start abandoned")

// startBound bounds the wait for a command's start where the context does not
// end sooner. A fork and exec returns in milliseconds, but a child that never
// reaches exec holds its parent inside os.StartProcess, reading the child's
// status pipe, and exec.Cmd watches its context only once Start has returned:
// on 2 Dec one git start held a drain test 70 minutes there
// (iss-2612022354309162). Two minutes is far past any start that will return,
// and short of any test's timeout. A var so a test can lower it.
var startBound = 2 * time.Minute

// start is the start startBounded waits for, (*exec.Cmd).Start: a var so a
// test can stand one that never returns in its place.
var start = (*exec.Cmd).Start

// abandonedEnded is called once an abandoned start has returned and what it
// started was stopped and reaped: a var so a test can tell when.
var abandonedEnded = func(*exec.Cmd) {}

// abandonedStarts counts the starts startBounded abandoned.
var abandonedStarts atomic.Int64

// errStallReleased is what a start StallStartsForTest stalled answers once
// released: it started nothing.
var errStallReleased = errors.New("a stalled start was released and started nothing")

// StallStartsForTest makes each start RunToEOF waits for that stalls reports
// true for (every start when stalls is nil) one that does not return until the
// returned release is called, and sets the start bound to bound, so a test can
// prove a caller's start is bounded without a fork whose child never reaches
// exec, which a test cannot provoke. Any other start runs as it would, so a
// test stalls only the start it is about, never a probe that runs first under
// the same bound. release lets each stalled start return errStallReleased,
// starting nothing, and restores the start and the bound. It is exported
// because the starts it proves bounded are made in other packages (gitutil,
// claim). Tests only: never called in production code, and never safe to call
// from a parallel test.
func StallStartsForTest(bound time.Duration, stalls func(*exec.Cmd) bool) (release func()) {
	gate := make(chan struct{})
	prevStart, prevBound := start, startBound
	start = func(c *exec.Cmd) error {
		if stalls != nil && !stalls(c) {
			return prevStart(c)
		}
		<-gate
		return errStallReleased
	}
	startBound = bound
	var once sync.Once
	return func() {
		once.Do(func() {
			close(gate)
			start, startBound = prevStart, prevBound
		})
	}
}

// AbandonedStarts is how many command starts this process abandoned
// (ErrStartStalled) since it began.
func AbandonedStarts() int64 { return abandonedStarts.Load() }

// startBounded starts cmd and waits for the start until ctx ends or startBound
// passes, whichever comes first. A start still running then is abandoned: it
// is counted, and ErrStartStalled is returned, wrapping ctx's error when ctx
// ended the wait. From then on cmd belongs to the goroutine running the start,
// and the caller must not touch it: should the start succeed after all, that
// goroutine kills the group the command leads (Kill), or the command alone
// when it leads none, through cmd's own handle, and waits for it, so nothing
// it started is left running or unreaped.
//
// A context that has already ended does not end the wait: exec refuses at
// once to start a command whose context has ended, and that refusal is the
// answer, as it was before the start was bounded. Whether it has ended is
// read before the start begins, so a context that ends once it has begun
// always ends the wait, however the two are scheduled.
func startBounded(ctx context.Context, cmd *exec.Cmd) error {
	run, ended, limit, name := start, abandonedEnded, startBound, filepath.Base(cmd.Path)
	var ctxEnd <-chan struct{}
	if ctx.Err() == nil {
		ctxEnd = ctx.Done()
	}
	started := make(chan error)
	abandon := make(chan struct{})
	go func() {
		err := run(cmd)
		select {
		case started <- err:
		case <-abandon:
			if err == nil {
				stopAbandoned(cmd)
			}
			ended(cmd)
		}
	}()
	bound := time.NewTimer(limit)
	defer bound.Stop()
	var why error
	select {
	case err := <-started:
		return err
	case <-ctxEnd:
		why = ctx.Err()
	case <-bound.C:
	}
	// A start that returned as the wait ended is answered, not abandoned.
	select {
	case err := <-started:
		return err
	default:
	}
	close(abandon)
	abandonedStarts.Add(1)
	if why != nil {
		return fmt.Errorf("%s: %w: its context ended first: %w", name, ErrStartStalled, why)
	}
	return fmt.Errorf("%s: %w: it had not returned after %s", name, ErrStartStalled, limit)
}

// stopAbandoned kills what an abandoned start started, the group it leads or
// the command alone, and waits for it.
func stopAbandoned(cmd *exec.Cmd) {
	if a := cmd.SysProcAttr; a != nil && a.Setpgid && a.Pgid == 0 {
		_ = Kill(cmd)
	} else {
		_ = cmd.Process.Kill()
	}
	_ = cmd.Wait()
}

// RunToEOF runs cmd, built with exec.CommandContext(ctx, …), and copies its
// standard output to stdout and its standard error to stderr, reading each
// through a pipe to EOF before it calls Wait. A writer that is an *os.File is
// handed to the command as it is, a nil one is the null device, one writer
// given for both streams gets one pipe, as exec gives it one descriptor, and
// a cmd.Stdin that is not a file is fed through a pipe of its own. That stdin
// is read to its end, so it must be one whose reads do not block (an
// in-memory reader): nothing bounds a feed that waits on its source. A writer
// that fails is not written again, the rest of its stream is drained so the
// command is not left blocked on a full pipe, and its error is returned when
// the command otherwise succeeded.
//
// exec copies into any other writer on goroutines Wait waits for, and under a
// WaitDelay that wait is timed from the moment Wait sees the command exit,
// even one that exited on its own: on a loaded machine the copy of an answer
// the command had already written could miss it, and Wait reported
// exec.ErrWaitDelay over a command that succeeded, its output cut
// (iss-2610272041031418). Read here, nothing is left for exec to copy or to
// time, so a command that exits 0 is read whole, however late its output
// closes.
//
// A process the command started that holds a pipe open therefore holds the
// read until ctx ends. Then Wait is called at once: the command is stopped
// through its Cancel (exec kills it by default; Bound kills its group) and
// Wait closes the pipes, so the holder cannot keep the caller past ctx. The
// command's WaitDelay is left to bound only a command that does not exit
// once stopped. Output cut short by ctx is never answered as the command's,
// nor is a failure Wait reports once ctx has ended, however the read ended:
// the error then wraps ctx's own, with what Wait said in its text.
//
// The start itself is bounded (startBounded), since exec watches ctx only
// once Start has returned: a start that has not returned when ctx ends or the
// start bound passes, a fork whose child never reached exec, is abandoned and
// answered as ErrStartStalled, and a command it starts late is stopped and
// reaped there, never read (iss-2612022354309162). ErrStartStalled does not
// prove the command never ran: a start that returns late has run it, if only
// for the instant before it is killed. And a caller that passed an *os.File
// writer must keep that file open after ErrStartStalled: the start still
// running took its descriptor number, and a file closed and its number
// reused would hand the late command another file.
func RunToEOF(ctx context.Context, cmd *exec.Cmd, stdout, stderr io.Writer) error {
	var reads []func() error
	pipe := func(w io.Writer, set *io.Writer, open func() (io.ReadCloser, error)) error {
		if f, ok := w.(*os.File); ok || w == nil {
			if ok {
				*set = f
			}
			return nil
		}
		r, err := open()
		if err != nil {
			return err
		}
		reads = append(reads, func() error {
			_, err := io.Copy(w, r)
			if err != nil {
				_, _ = io.Copy(io.Discard, r)
			}
			return err
		})
		return nil
	}
	if err := pipe(stdout, &cmd.Stdout, cmd.StdoutPipe); err != nil {
		return err
	}
	if sameWriter(stdout, stderr) {
		cmd.Stderr = cmd.Stdout
	} else if err := pipe(stderr, &cmd.Stderr, cmd.StderrPipe); err != nil {
		return err
	}
	var feed func()
	if in := cmd.Stdin; in != nil {
		if _, ok := in.(*os.File); !ok {
			cmd.Stdin = nil
			w, err := cmd.StdinPipe()
			if err != nil {
				return err
			}
			// A command that stops reading early fails the write; what it
			// read is its business, and its exit status says how it went.
			feed = func() { _, _ = io.Copy(w, in); _ = w.Close() }
		}
	}
	if err := startBounded(ctx, cmd); err != nil {
		return err
	}
	fed := make(chan struct{})
	go func() {
		defer close(fed)
		if feed != nil {
			feed()
		}
	}()
	drained := make(chan struct{})
	copyErrs := make([]error, len(reads))
	var wg sync.WaitGroup
	for i, read := range reads {
		wg.Go(func() { copyErrs[i] = read() })
	}
	go func() { wg.Wait(); close(drained) }()

	select {
	case <-drained:
	case <-ctx.Done():
	}
	cut := true
	select {
	case <-drained:
		cut = false
	default:
	}
	err := cmd.Wait()
	// The kill that stops a command when ctx ends closes its pipes, so the
	// read can end before the wait above sees ctx end: a command that failed
	// once ctx had ended is ctx's too (iss-2610310054494441).
	if err != nil && ctx.Err() != nil {
		cut = true
	}
	<-drained
	<-fed
	switch {
	case !cut && err == nil:
		return errors.Join(copyErrs...)
	case !cut:
		return err
	case err == nil:
		return fmt.Errorf("%s exited, but its output was still open when its context ended: %w",
			filepath.Base(cmd.Path), ctx.Err())
	}
	return fmt.Errorf("%s was stopped when its context ended (%v): %w", filepath.Base(cmd.Path), err, ctx.Err())
}

// sameWriter reports whether a and b are one writer, which exec would give
// one descriptor: a non-file writer compared only when its type allows it.
func sameWriter(a, b io.Writer) bool {
	if a == nil || b == nil {
		return false
	}
	ta := reflect.TypeOf(a)
	return ta == reflect.TypeOf(b) && ta.Comparable() && a == b
}
