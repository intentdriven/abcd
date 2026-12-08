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
	"github.com/intentdriven/abcd/internal/testtiming"
)

// stuckAugmenter is a repository's augmenter whose run does not finish: it
// waits until its context ends, or for the hold when it is given none. started
// closes as its run begins, cancelled as its run is told to stop.
type stuckAugmenter struct {
	hold        time.Duration
	once, begin sync.Once
	started     chan struct{}
	cancelled   chan struct{}
}

func newStuckAugmenter(hold time.Duration) *stuckAugmenter {
	return &stuckAugmenter{hold: hold, started: make(chan struct{}), cancelled: make(chan struct{})}
}

func (a *stuckAugmenter) Available() error { return nil }

func (a *stuckAugmenter) Scan(text, file string) []scanner.Finding {
	time.Sleep(a.hold)
	return nil
}

func (a *stuckAugmenter) ScanContext(ctx context.Context, text, file string) []scanner.Finding {
	a.begin.Do(func() { close(a.started) })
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
//
// Whether the augmenter starts at all depends on the runner: one whose built-in
// scan spends the whole budget starts no augmenter (487f9e3ac), and both orders
// are legal (iss-2612061207374679). So a started run must be told to stop, and
// an unstarted one must not start once the hook has returned. The budget too
// short for any scan pins the second order, which a test that assumed the
// augmenter started waited five seconds on and failed.
func TestPermissionRequestRecordKeepsToItsBudget(t *testing.T) {
	for _, c := range []struct {
		name   string
		budget time.Duration
	}{
		{"a budget a scan can start in", 300 * time.Millisecond},
		{"a budget spent before any scan starts", time.Nanosecond},
	} {
		t.Run(c.name, func(t *testing.T) { permissionRecordKeepsTo(t, c.budget) })
	}
}

func permissionRecordKeepsTo(t *testing.T, budget time.Duration) {
	root := managedCheckout(t)
	const stuckFor = time.Minute
	stuck := newStuckAugmenter(stuckFor)
	augmenttest.Install(t, stuck)
	prev := permissionRecordBudget
	permissionRecordBudget = budget
	t.Cleanup(func() { permissionRecordBudget = prev })

	const command = "echo hello from a stuck scan"
	start := time.Now()
	stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, command, ""))
	took := time.Since(start)
	if code != 0 || stdout != "" {
		t.Fatalf("nobody away: exit %d stdout %q (stderr %q); want exit 0 and no decision", code, stdout, stderr)
	}
	// Judged against the scan it must not wait out (testtiming.CutShort), not a
	// constant a slow runner's process start can pass (iss-2612022218392055).
	if err := testtiming.CutShort.Check("the hook with a stuck augmenter and a "+budget.String()+" record budget", took, stuckFor); err != nil {
		t.Fatal(err)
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
	case <-stuck.started:
	default:
		// No scan started within the budget; none may start after it.
		select {
		case <-stuck.started:
			t.Error("the augmenter's run started after the hook had returned")
		case <-time.After(100 * time.Millisecond):
		}
		return
	}
	select {
	case <-stuck.cancelled:
	case <-time.After(5 * time.Second):
		t.Error("the augmenter's run was not told to stop when the budget ran out")
	}
}
