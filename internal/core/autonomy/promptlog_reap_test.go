package autonomy

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// scanStall is how long a fake scan here runs when nothing ends it.
const scanStall = time.Minute

// cleaningAug is a secret scan that does not finish on its own for a minute
// and, once told to stop, takes a moment to clean up after itself before it
// returns, as the gitleaks run removes its scratch directory after its process
// is killed. It keeps the deadline it was given.
type cleaningAug struct {
	cleaned atomic.Bool
	stopBy  atomic.Int64 // the scan's deadline in Unix nanoseconds, 0 for none
}

func (a *cleaningAug) Available() error { return nil }

func (a *cleaningAug) Scan(text, file string) []scanner.Finding {
	return a.ScanContext(context.Background(), text, file)
}

func (a *cleaningAug) ScanContext(ctx context.Context, text, file string) []scanner.Finding {
	if d, ok := ctx.Deadline(); ok {
		a.stopBy.Store(d.UnixNano())
	}
	select {
	case <-ctx.Done():
	case <-time.After(scanStall):
	}
	time.Sleep(50 * time.Millisecond)
	a.cleaned.Store(true)
	return nil
}

// TestPermissionPromptRecordWaitsForAStoppedScan: the scan is told to stop
// before the record's own deadline, and the record waits for it to return,
// cleaned up, before it writes the line. The command is recorded by its
// length.
//
// The deadline the scan was given is read, not timed, and the record is judged
// against the minute a scan nothing stopped would run (testtiming.CutShort): a
// bound of the one-second deadline itself left a loaded runner the half second
// after the scan's stop to clean up, write and return in
// (iss-2612022218392055). The record ending by its deadline is held in two
// halves instead: this test holds that the scan is told to stop before it, and
// TestPermissionPromptRecordEndsWithItsContext that the record does not wait
// for a scan past it. A record that stopped the scan late and waited for it
// fails both; what neither holds is a write after the scan that a loaded runner
// takes long over, which is the flake, or a slip of under half the scan's
// minute (dcn-2612022252475157).
func TestPermissionPromptRecordWaitsForAStoppedScan(t *testing.T) {
	root, _ := managedCopy(t)
	a := &cleaningAug{}
	augmenttest.Install(t, a)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	const command = "echo a command the scan does not finish"
	start := time.Now()
	err := RecordPermissionPrompt(ctx, root, PermissionPrompt{Decision: PermissionDecisionNone, Command: command}, time.Now())
	took := time.Since(start)
	if !a.cleaned.Load() {
		t.Error("the record returned before the stopped scan had cleaned up")
	}
	if by := a.stopBy.Load(); by == 0 || !time.Unix(0, by).Before(deadline) {
		t.Errorf("the scan was told to stop at %s, not before the record's deadline %s", time.Unix(0, by).Format(time.StampMilli), deadline.Format(time.StampMilli))
	}
	if err := testtiming.CutShort.Check("the record with a scan nothing stopped", took, scanStall); err != nil {
		t.Error(err)
	}
	if !errors.Is(err, ErrRedactionBudget) {
		t.Errorf("err = %v, want ErrRedactionBudget", err)
	}
	got := readPermissionPrompts(t, root)
	if len(got) != 1 || got[0].Command != termsafe.DescribeRefused(command) {
		t.Errorf("record = %+v, want one line with the command's length description", got)
	}
}

// ignoringAug is a secret scan that ignores its context: once started it
// returns only after scanStall, or when its test ends.
type ignoringAug struct {
	started atomic.Bool
	end     chan struct{}
}

func (a *ignoringAug) Available() error { return nil }

func (a *ignoringAug) Scan(text, file string) []scanner.Finding {
	return a.ScanContext(context.Background(), text, file)
}

func (a *ignoringAug) ScanContext(context.Context, string, string) []scanner.Finding {
	a.started.Store(true)
	select {
	case <-a.end:
	case <-time.After(scanStall):
	}
	return nil
}

// TestPermissionPromptRecordEndsWithItsContext: a scan that does not stop when
// told does not hold the record past its context. The record returns when its
// context ends, the command recorded by its length, and leaves the scan to
// finish unread (redactWithin). It is judged against the minute the scan runs
// (testtiming.CutShort), so a record that waits for the scan fails on any
// runner. The context's five seconds give the scanner time to start the scan
// before it is told to stop, so the test holds the wait, not the start.
func TestPermissionPromptRecordEndsWithItsContext(t *testing.T) {
	root, _ := managedCopy(t)
	a := &ignoringAug{end: make(chan struct{})}
	augmenttest.Install(t, a)
	t.Cleanup(func() { close(a.end) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const command = "echo a command the scan does not let go of"
	start := time.Now()
	err := RecordPermissionPrompt(ctx, root, PermissionPrompt{Decision: PermissionDecisionNone, Command: command}, time.Now())
	if judged := testtiming.CutShort.Check("the record with a scan that ignores its context", time.Since(start), scanStall); judged != nil {
		t.Error(judged)
	}
	if !a.started.Load() {
		t.Error("premise: the scan was never started, so nothing held the record")
	}
	if !errors.Is(err, ErrRedactionBudget) {
		t.Errorf("err = %v, want ErrRedactionBudget", err)
	}
	got := readPermissionPrompts(t, root)
	if len(got) != 1 || got[0].Command != termsafe.DescribeRefused(command) {
		t.Errorf("record = %+v, want one line with the command's length description", got)
	}
}
