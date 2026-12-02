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
)

// cleaningAug is a secret scan that never finishes on its own and, once told
// to stop, takes a moment to clean up after itself before it returns, as the
// gitleaks run removes its scratch directory after its process is killed.
type cleaningAug struct{ cleaned atomic.Bool }

func (a *cleaningAug) Available() error { return nil }

func (a *cleaningAug) Scan(text, file string) []scanner.Finding {
	return a.ScanContext(context.Background(), text, file)
}

func (a *cleaningAug) ScanContext(ctx context.Context, text, file string) []scanner.Finding {
	<-ctx.Done()
	time.Sleep(50 * time.Millisecond)
	a.cleaned.Store(true)
	return nil
}

// TestPermissionPromptRecordWaitsForAStoppedScan: the scan is told to stop
// before the record's own deadline, and the record waits for it to return,
// cleaned up, before it writes the line, still within the deadline. The
// command is recorded by its length.
func TestPermissionPromptRecordWaitsForAStoppedScan(t *testing.T) {
	root, _ := managedCopy(t)
	a := &cleaningAug{}
	augmenttest.Install(t, a)
	const budget = time.Second
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	const command = "echo a command the scan does not finish"
	start := time.Now()
	err := RecordPermissionPrompt(ctx, root, PermissionPrompt{Decision: PermissionDecisionNone, Command: command}, time.Now())
	took := time.Since(start)
	if !a.cleaned.Load() {
		t.Error("the record returned before the stopped scan had cleaned up")
	}
	if took >= budget {
		t.Errorf("the record took %s, past its %s deadline", took, budget)
	}
	if !errors.Is(err, ErrRedactionBudget) {
		t.Errorf("err = %v, want ErrRedactionBudget", err)
	}
	got := readPermissionPrompts(t, root)
	if len(got) != 1 || got[0].Command != termsafe.DescribeRefused(command) {
		t.Errorf("record = %+v, want one line with the command's length description", got)
	}
}
