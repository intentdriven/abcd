package scanner

import (
	"context"
	"strings"
	"testing"
	"time"
)

// slowAug is an augmenter that can be told to stop: ScanContext waits for its
// context to end, or for hold, and Scan, which has no context, for hold. When
// started is set, ScanContext closes it on entry, so a test can end the
// context once the run has begun rather than on a timer that a slow runner
// can spend before the run starts.
type slowAug struct {
	hold    time.Duration
	started chan struct{}
	sawStop bool
}

func (a *slowAug) Available() error { return nil }

func (a *slowAug) Scan(text, file string) []Finding {
	time.Sleep(a.hold)
	return nil
}

func (a *slowAug) ScanContext(ctx context.Context, text, file string) []Finding {
	if a.started != nil {
		close(a.started)
	}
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
// run's findings, is degraded rather than trusted. The context ends once the
// run has started, so the test holds on any runner, however slow.
func TestRunContextStopsTheAugmentersRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &slowAug{hold: 10 * time.Second, started: make(chan struct{})}
	sc, err := New(t.TempDir(), WithAugmenter(a), WithRunContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		<-a.started
		cancel()
	}()
	start := time.Now()
	sc.ScanText("alpha", "doc.md")
	if took := time.Since(start); took >= a.hold {
		t.Fatalf("ScanText took %s; the run context ended as the run started", took)
	}
	if !a.sawStop {
		t.Error("the augmenter's run was not handed the run context")
	}
	if bad, _ := sc.Unavailable(); !bad {
		t.Error("a run stopped before it finished left the scanner trusted")
	}
}

// TestARunContextEndedBeforeTheRunSkipsTheAugmenter: a run context that has
// already ended when the scan comes starts no augmenter run, and the scanner,
// which got none of the run's findings, is degraded rather than trusted.
func TestARunContextEndedBeforeTheRunSkipsTheAugmenter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a := &slowAug{hold: 10 * time.Second, started: make(chan struct{})}
	sc, err := New(t.TempDir(), WithAugmenter(a), WithRunContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	sc.ScanText("alpha", "doc.md")
	select {
	case <-a.started:
		t.Error("an augmenter run was started after the run context had ended")
	default:
	}
	if bad, why := sc.Unavailable(); !bad {
		t.Error("a run that never started left the scanner trusted")
	} else if !strings.Contains(why, "ran out before it was run") {
		t.Errorf("the scanner was degraded for another reason: %s", why)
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

// countingAug is an augmenter that can be told to stop and counts its runs.
type countingAug struct{ runs int }

func (a *countingAug) Available() error { return nil }

func (a *countingAug) Scan(text, file string) []Finding {
	a.runs++
	return nil
}

func (a *countingAug) ScanContext(ctx context.Context, text, file string) []Finding {
	a.runs++
	return nil
}

// TestSpentRunContextStartsNoAugmenterRun: a scanner whose run context has
// already ended never starts its augmenter, and is degraded, so a caller
// that fails closed on a degraded scanner describes the text rather than
// quoting it.
func TestSpentRunContextStartsNoAugmenterRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &countingAug{}
	sc, err := New(t.TempDir(), WithAugmenter(a), WithRunContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	sc.ScanText("alpha", "doc.md")
	if a.runs != 0 {
		t.Errorf("the augmenter ran %d time(s) after its run context had ended", a.runs)
	}
	if bad, _ := sc.Unavailable(); !bad {
		t.Error("a scanner whose run context had ended is trusted")
	}
}
