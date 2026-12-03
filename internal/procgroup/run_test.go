package procgroup

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var errNeverStarted = errors.New("never started")

// stall is a start stallStarts stood in place of (*exec.Cmd).Start.
type stall struct {
	// release lets the start return.
	release func()
	// ended receives the command an abandoned start has finished with.
	ended <-chan *exec.Cmd
	// entered is closed once the start has begun.
	entered <-chan struct{}
}

// stallStarts stands a start that waits to be released in place of
// (*exec.Cmd).Start, and sets the start bound to bound. Released, the start
// returns errNeverStarted, or, with late, starts the command after all. The
// cleanup releases the start, so no goroutine is left waiting on it.
func stallStarts(t *testing.T, bound time.Duration, late bool) stall {
	t.Helper()
	gate := make(chan struct{})
	done := make(chan *exec.Cmd, 1)
	entered := make(chan struct{})
	var enter sync.Once
	prevStart, prevBound, prevEnded := start, startBound, abandonedEnded
	start = func(c *exec.Cmd) error {
		enter.Do(func() { close(entered) })
		<-gate
		if late {
			return c.Start()
		}
		return errNeverStarted
	}
	startBound = bound
	abandonedEnded = func(c *exec.Cmd) {
		select {
		case done <- c:
		default:
		}
	}
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(func() {
		release()
		start, startBound, abandonedEnded = prevStart, prevBound, prevEnded
	})
	return stall{release: release, ended: done, entered: entered}
}

// runWithin is RunToEOF's answer, failing the test when it has not answered
// within limit.
func runWithin(t *testing.T, ctx context.Context, cmd *exec.Cmd, limit time.Duration) error {
	t.Helper()
	answer := make(chan error, 1)
	go func() { answer <- RunToEOF(ctx, cmd, &bytes.Buffer{}, nil) }()
	select {
	case err := <-answer:
		return err
	case <-time.After(limit):
		t.Fatalf("RunToEOF had not returned after %s, its start still waited on", limit)
		return nil
	}
}

// TestRunToEOFAbandonsAStartThatNeverReturns: a start that never returns, as
// a fork whose child never reaches exec, is abandoned at the start bound and
// answered as ErrStartStalled, and counted, rather than holding its caller as
// one held a drain test 70 minutes (iss-2612022354309162).
func TestRunToEOFAbandonsAStartThatNeverReturns(t *testing.T) {
	_ = stallStarts(t, 100*time.Millisecond, false)
	before := AbandonedStarts()
	err := runWithin(t, context.Background(), shCommand(t, context.Background(), `exit 0`), 5*time.Second)
	if !errors.Is(err, ErrStartStalled) {
		t.Errorf("RunToEOF = %v; want ErrStartStalled", err)
	}
	if got := AbandonedStarts() - before; got != 1 {
		t.Errorf("AbandonedStarts rose by %d; want 1", got)
	}
}

// TestRunToEOFStopsAndReapsAStartThatReturnsAfterItWasAbandoned: a start
// that returns after it was abandoned started a command no one reads: the
// group it leads is killed and the command waited for, so neither it nor a
// process it started is left running or unreaped.
func TestRunToEOFStopsAndReapsAStartThatReturnsAfterItWasAbandoned(t *testing.T) {
	s := stallStarts(t, 100*time.Millisecond, true)
	// Cancelled before the start is released by the cleanup, so a run whose
	// start was never abandoned starts nothing then.
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cmd := shCommand(t, ctx, `sleep 30 & exec sleep 30`)
	Bound(cmd, time.Second)
	if err := runWithin(t, ctx, cmd, 5*time.Second); !errors.Is(err, ErrStartStalled) {
		t.Fatalf("RunToEOF = %v; want ErrStartStalled", err)
	}
	s.release()
	var c *exec.Cmd
	select {
	case c = <-s.ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the abandoned start had not ended 10s after it returned")
	}
	t.Cleanup(func() {
		if c.ProcessState == nil {
			_ = Kill(c)
			_ = c.Wait()
		}
	})
	if c.ProcessState == nil {
		t.Fatal("the command an abandoned start started was left unreaped")
	}
	if ws, ok := c.ProcessState.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGKILL {
		t.Errorf("the command ended as %v; want killed", c.ProcessState)
	}
	group := c.Process.Pid
	for deadline := time.Now().Add(10 * time.Second); syscall.Kill(-group, 0) == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the group %d the command led still had a member 10s after it was stopped", group)
		}
	}
}

// TestRunToEOFAbandonsAStartWhenItsContextEndsFirst: a context that ends
// before the start bound, once the start has begun, ends the wait for the
// start then, answered as ErrStartStalled wrapping the context's own error.
// The context is cancelled only once the start has begun, so no wall clock
// decides whether it had ended before the start was waited for.
func TestRunToEOFAbandonsAStartWhenItsContextEndsFirst(t *testing.T) {
	s := stallStarts(t, time.Hour, false)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-s.entered:
			cancel()
		case <-ctx.Done():
		}
	}()
	before := AbandonedStarts()
	err := runWithin(t, ctx, shCommand(t, ctx, `exit 0`), 5*time.Second)
	if !errors.Is(err, ErrStartStalled) || !errors.Is(err, context.Canceled) {
		t.Errorf("RunToEOF = %v; want ErrStartStalled wrapping context.Canceled", err)
	}
	if got := AbandonedStarts() - before; got != 1 {
		t.Errorf("AbandonedStarts rose by %d; want 1", got)
	}
}

// shCommand is sh -c script under ctx with the short WaitDelay a
// context-bound git runs under, so a wait exec times from the command's exit
// would miss a pipe held a second past it.
func shCommand(t *testing.T, ctx context.Context, script string) *exec.Cmd {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	cmd.WaitDelay = 50 * time.Millisecond
	return cmd
}

// TestRunToEOFReadsACommandWhoseOutputClosesLate: a command that answers and
// exits 0, leaving a process holding its output for a second, is read whole
// and reported as the success it was, its standard input fed whole and its
// standard error read too (iss-2610272041031418).
func TestRunToEOFReadsACommandWhoseOutputClosesLate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := shCommand(t, ctx, `read line; echo "got $line"; echo note >&2; sleep 1 &`)
	cmd.Stdin = strings.NewReader("ask\n")
	var out, errOut bytes.Buffer
	if err := RunToEOF(ctx, cmd, &out, &errOut); err != nil {
		t.Fatalf("RunToEOF = %v; want nil", err)
	}
	if out.String() != "got ask\n" || errOut.String() != "note\n" {
		t.Errorf("read %q and %q; want %q and %q", out.String(), errOut.String(), "got ask\n", "note\n")
	}
}

// TestRunToEOFEndsAtTheContextWhileAPipeIsHeld: a process the command left
// holding its output cannot hold the caller past ctx, and the output read
// before then is answered as ctx's error, never as the command's success.
func TestRunToEOFEndsAtTheContextWhileAPipeIsHeld(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	cmd := shCommand(t, ctx, `echo partial; sleep 5 &`)
	start := time.Now()
	err := RunToEOF(ctx, cmd, &bytes.Buffer{}, nil)
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("returned after %s; the context ended at 300ms", took)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("RunToEOF = %v; want context.DeadlineExceeded", err)
	}
}

// TestRunToEOFStopsACommandThatHangs: a command still running when ctx ends
// is stopped, and its Cancel's answer is returned.
func TestRunToEOFStopsACommandThatHangs(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	cmd := shCommand(t, ctx, `exec sleep 10`)
	start := time.Now()
	err := RunToEOF(ctx, cmd, &bytes.Buffer{}, &bytes.Buffer{})
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("returned after %s; the context ended at 300ms", took)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("RunToEOF = %v; want context.DeadlineExceeded", err)
	}
}

// unseenEnd is the context a command was built with, as RunToEOF's wait
// sees it on a run where the command's pipes close first: its Done never
// closes, and its Err is the command's context's.
type unseenEnd struct{ context.Context }

func (unseenEnd) Done() <-chan struct{} { return nil }

// TestRunToEOFStopsACommandThatHangsWhosePipesCloseFirst: a command its
// context stopped is answered as the context's error even when the pipes the
// kill closed are drained before the wait sees the context end, which under
// load lost the race the other way and returned the bare signal: killed
// (iss-2610310054494441).
func TestRunToEOFStopsACommandThatHangsWhosePipesCloseFirst(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	cmd := shCommand(t, ctx, `exec sleep 10`)
	err := RunToEOF(unseenEnd{ctx}, cmd, &bytes.Buffer{}, &bytes.Buffer{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("RunToEOF = %v; want context.DeadlineExceeded", err)
	}
}

// TestRunToEOFReportsAFailureAsItself: a command that exits non-zero is its
// exit error, with what it wrote read whole.
func TestRunToEOFReportsAFailureAsItself(t *testing.T) {
	cmd := shCommand(t, context.Background(), `echo why >&2; exit 3`)
	var errOut bytes.Buffer
	err := RunToEOF(context.Background(), cmd, nil, &errOut)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || errOut.String() != "why\n" {
		t.Errorf("RunToEOF = %v with stderr %q; want exit 3 and %q", err, errOut.String(), "why\n")
	}
}

// TestRunToEOFGivesOneWriterForBothStreamsOnePipe: a writer given as both
// stdout and stderr is written by one reader, in the order the command
// wrote, as exec's one descriptor for it would be.
func TestRunToEOFGivesOneWriterForBothStreamsOnePipe(t *testing.T) {
	cmd := shCommand(t, context.Background(), `echo a; echo b >&2; echo c`)
	var both bytes.Buffer
	if err := RunToEOF(context.Background(), cmd, &both, &both); err != nil {
		t.Fatal(err)
	}
	if both.String() != "a\nb\nc\n" {
		t.Errorf("read %q; want %q", both.String(), "a\nb\nc\n")
	}
}

// failingWriter refuses every write.
type failingWriter struct{}

var errRefused = errors.New("refused")

func (failingWriter) Write([]byte) (int, error) { return 0, errRefused }

// TestRunToEOFDrainsAndReportsAWriterThatFails: a writer that fails leaves
// the command neither blocked on a full pipe nor reported as a success; the
// rest of its output is drained and the writer's error returned.
func TestRunToEOFDrainsAndReportsAWriterThatFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := shCommand(t, ctx, `i=0; while [ $i -lt 4000 ]; do echo 0123456789012345678901234567890123456789; i=$((i+1)); done`)
	start := time.Now()
	err := RunToEOF(ctx, cmd, failingWriter{}, nil)
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("returned after %s; want the command to finish once drained", took)
	}
	if !errors.Is(err, errRefused) {
		t.Errorf("RunToEOF = %v; want the writer's error", err)
	}
}
