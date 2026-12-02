package cli

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/adapter/scanner/augmenttest"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// stuckAugmenter is a repository's augmenter whose run does not finish: it
// waits until its context ends, or for the hold when it is given none.
type stuckAugmenter struct {
	hold      time.Duration
	once      sync.Once
	cancelled chan struct{}
}

func newStuckAugmenter(hold time.Duration) *stuckAugmenter {
	return &stuckAugmenter{hold: hold, cancelled: make(chan struct{})}
}

func (a *stuckAugmenter) Available() error { return nil }

func (a *stuckAugmenter) Scan(text, file string) []scanner.Finding {
	time.Sleep(a.hold)
	return nil
}

func (a *stuckAugmenter) ScanContext(ctx context.Context, text, file string) []scanner.Finding {
	select {
	case <-ctx.Done():
		a.once.Do(func() { close(a.cancelled) })
	case <-time.After(a.hold):
	}
	return nil
}

// TestPermissionRequestRecordKeepsToItsBudget: the record's redaction runs
// under a short budget, so a repository's augmenter that does not finish
// never holds the person's approval prompt. When the budget runs out the
// command is recorded by its length, the run is told to stop, one line on
// stderr says so, and the hook still exits 0 with its decision unchanged.
func TestPermissionRequestRecordKeepsToItsBudget(t *testing.T) {
	root := managedCheckout(t)
	stuck := newStuckAugmenter(10 * time.Second)
	augmenttest.Install(t, stuck)
	prev := permissionRecordBudget
	permissionRecordBudget = 300 * time.Millisecond
	t.Cleanup(func() { permissionRecordBudget = prev })

	const command = "echo hello from a stuck scan"
	start := time.Now()
	stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, command, ""))
	took := time.Since(start)
	if code != 0 || stdout != "" {
		t.Fatalf("nobody away: exit %d stdout %q (stderr %q); want exit 0 and no decision", code, stdout, stderr)
	}
	if took > 5*time.Second {
		t.Fatalf("the hook took %s with a stuck augmenter; the record's budget is %s", took, permissionRecordBudget)
	}
	recs := promptRecord(t, root)
	if len(recs) != 1 {
		t.Fatalf("got %d lines, want 1", len(recs))
	}
	if want := termsafe.DescribeRefused(command); recs[0].Command != want {
		t.Errorf("command = %q, want the length description %q", recs[0].Command, want)
	}
	if !strings.Contains(stderr, "by its length") {
		t.Errorf("stderr does not say the command was recorded by its length: %q", stderr)
	}
	select {
	case <-stuck.cancelled:
	case <-time.After(5 * time.Second):
		t.Error("the augmenter's run was not told to stop when the budget ran out")
	}
}
