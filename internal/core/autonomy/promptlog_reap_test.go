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

// scanStall is how long cleaningAug's scan runs when nothing tells it to stop.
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
// (iss-2612022218392055). That the record ends by its deadline is its context's
// to keep; what this test holds is that it stops the scan in time to wait for
// it.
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
