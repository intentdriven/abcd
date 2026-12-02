package testtiming

import (
	"strings"
	"testing"
	"time"
)

// TestALimitIsTheRatioOfTheReferenceAndNeverUnderTheFloor: the limit follows
// the reference by the ratio, so a runner that slows the reference slows the
// limit alike, and a reference of a few microseconds still leaves the floor.
func TestALimitIsTheRatioOfTheReferenceAndNeverUnderTheFloor(t *testing.T) {
	b := Bound{Ratio: 20, Floor: 500 * time.Millisecond}
	for _, c := range []struct{ reference, want time.Duration }{
		{time.Microsecond, 500 * time.Millisecond},
		{25 * time.Millisecond, 500 * time.Millisecond},
		{100 * time.Millisecond, 2 * time.Second},
		{3 * time.Second, time.Minute},
	} {
		if got := b.Limit(c.reference); got != c.want {
			t.Errorf("the limit for a reference of %v is %v, want %v", c.reference, got, c.want)
		}
	}
	if got := CutShort.Limit(time.Minute); got != 30*time.Second {
		t.Errorf("a run cutting a minute's work short may take %v, want half of it", got)
	}
}

// TestACheckPassesWithinTheLimitAndNamesEveryFigureOverIt: a run at its limit
// passes; one over it is refused with what it took, the limit, the ratio, the
// reference and the floor, so a failure on a slow runner says how slow.
func TestACheckPassesWithinTheLimitAndNamesEveryFigureOverIt(t *testing.T) {
	b := Bound{Ratio: 4, Floor: time.Second}
	if err := b.Check("the scan", 2*time.Second, 500*time.Millisecond); err != nil {
		t.Errorf("a run at its limit: %v", err)
	}
	err := b.Check("the scan", 3*time.Second, 500*time.Millisecond)
	if err == nil {
		t.Fatal("a run over its limit passed")
	}
	for _, want := range []string{"the scan took 3s", "bound of 2s", "4 times the reference of 500ms", "never under 1s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal %q does not say %q", err, want)
		}
	}
}

// TestCPUDoesNotChargeWaiting: the clock a cost is read off charges work, not
// waiting. A wall-clock ceiling charged the time a loaded machine kept a scan
// off a core, so a gate run could fail on linear code with nothing wrong
// (iss-2609240046582859); a sleep stands in for that wait here, and the clock
// must not see it.
func TestCPUDoesNotChargeWaiting(t *testing.T) {
	start := CPU()
	time.Sleep(300 * time.Millisecond)
	if spent := CPU() - start; spent > 100*time.Millisecond {
		t.Fatalf("the clock charged %s across a 300ms wait; it counts time off the core, which load inflates", spent)
	}

	// And it charges work, or every bound read off it would pass a quadratic scan.
	start = CPU()
	deadline := time.Now().Add(30 * time.Second)
	sink := 0
	for CPU()-start < 50*time.Millisecond {
		if time.Now().After(deadline) {
			t.Fatalf("30s of spinning charged %s; the clock does not count work", CPU()-start)
		}
		for i := range 100000 {
			sink += i
		}
	}
	_ = sink
}
