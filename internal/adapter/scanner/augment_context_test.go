package scanner

import (
	"context"
	"testing"
	"time"
)

// slowAug is an augmenter that can be told to stop: ScanContext waits for its
// context to end, or for hold, and Scan, which has no context, for hold.
type slowAug struct {
	hold    time.Duration
	sawStop bool
}

func (a *slowAug) Available() error { return nil }

func (a *slowAug) Scan(text, file string) []Finding {
	time.Sleep(a.hold)
	return nil
}

func (a *slowAug) ScanContext(ctx context.Context, text, file string) []Finding {
	select {
	case <-ctx.Done():
		a.sawStop = true
	case <-time.After(a.hold):
	}
	return nil
}

// TestRunContextStopsTheAugmentersRun: a scanner built with a run context
// hands it to an augmenter that can be told to stop, so a run still going when
// the context ends returns then, and the scanner, which did not get the whole
// run's findings, is degraded rather than trusted.
func TestRunContextStopsTheAugmentersRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	a := &slowAug{hold: 10 * time.Second}
	sc, err := New(t.TempDir(), WithAugmenter(a), WithRunContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	sc.ScanText("alpha", "doc.md")
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("ScanText took %s; the run context ended after 100ms", took)
	}
	if !a.sawStop {
		t.Error("the augmenter's run was not handed the run context")
	}
	if bad, _ := sc.Unavailable(); !bad {
		t.Error("a run stopped before it finished left the scanner trusted")
	}
}

// TestNoRunContextLeavesTheAugmenterUnbound: without a run context the
// augmenter is called as before, through Scan, and a run that finishes
// leaves the scanner trusted.
func TestNoRunContextLeavesTheAugmenterUnbound(t *testing.T) {
	a := &slowAug{}
	sc := newAug(t, a)
	sc.ScanText("alpha", "doc.md")
	if a.sawStop {
		t.Error("a scanner with no run context stopped its augmenter")
	}
	if bad, why := sc.Unavailable(); bad {
		t.Errorf("a finished run degraded the scanner: %s", why)
	}
}
