package testtiming

import (
	"os"
	"path/filepath"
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

// TestAnAllowanceIsAddedToTheScaledReference: a part of a run that a timer
// bounds takes no longer on a slow runner, so it is added to the scaled
// reference rather than scaled with it, and the floor still holds under both;
// a check over the limit names the allowance (iss-2612130829585719).
func TestAnAllowanceIsAddedToTheScaledReference(t *testing.T) {
	b := Bound{Ratio: 1, Allowance: 750 * time.Millisecond, Floor: time.Second}
	for _, c := range []struct{ reference, want time.Duration }{
		{100 * time.Millisecond, time.Second},
		{250 * time.Millisecond, time.Second},
		{500 * time.Millisecond, 1250 * time.Millisecond},
	} {
		if got := b.Limit(c.reference); got != c.want {
			t.Errorf("the limit for a reference of %v is %v, want %v", c.reference, got, c.want)
		}
	}
	err := b.Check("the hook", 1300*time.Millisecond, 500*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "plus 750ms") {
		t.Errorf("a run over a bound with an allowance: %v; want the allowance named", err)
	}
}

// TestAReportReachesTheJobSummary: a time a test reports is logged, and on a
// hosted runner also added to the job summary, since go test drops a passing
// package's output and a time creeping toward its bound would show nowhere.
func TestAReportReachesTheJobSummary(t *testing.T) {
	summary := filepath.Join(t.TempDir(), "summary.md")
	t.Setenv("GITHUB_STEP_SUMMARY", summary)
	Report(t, "try %d took %v", 1, 900*time.Millisecond)
	Report(t, "try %d took %v", 2, time.Second)
	got, err := os.ReadFile(summary)
	if err != nil {
		t.Fatal(err)
	}
	want := t.Name() + ": try 1 took 900ms\n" + t.Name() + ": try 2 took 1s\n"
	if string(got) != want {
		t.Errorf("the job summary holds %q, want %q", got, want)
	}
	t.Setenv("GITHUB_STEP_SUMMARY", "")
	Report(t, "off a hosted runner, %s", "only logged")
}

// TestPatienceEndsBeforeTheDeadlineAndGrowsWithIt: a wait ends before the
// binary's own deadline, so it fails with its own message, and is at least
// half the time left, so a slow run's longer deadline lengthens it.
func TestPatienceEndsBeforeTheDeadlineAndGrowsWithIt(t *testing.T) {
	dl, ok := t.Deadline()
	if !ok {
		if got := Patience(t); got != NoDeadlinePatience {
			t.Fatalf("with no deadline the wait is %v, want %v", got, NoDeadlinePatience)
		}
		return
	}
	got := Patience(t)
	if end := time.Now().Add(got); !end.Before(dl) {
		t.Errorf("a wait of %v ends %v past the deadline", got, end.Sub(dl))
	}
	if left := time.Until(dl); got < left/2 {
		t.Errorf("a wait of %v with %v left; want at least half", got, left)
	}
}

// TestAwaitReturnsOnTheSignAndAsksUntilIt: Await returns as soon as the sign
// shows, however many asks that takes, and asks no more after it.
func TestAwaitReturnsOnTheSignAndAsksUntilIt(t *testing.T) {
	asks := 0
	if !Await(t, time.Millisecond, func() bool { asks++; return asks == 3 }) {
		t.Fatal("Await gave up on a sign that showed")
	}
	if asks != 3 {
		t.Errorf("Await asked %d times, want 3: it stops at the sign", asks)
	}
}

// TestAwaitWithinGivesUpAtItsLimit: a sign that never shows is given up on
// once the limit has passed, and not before, so a wait bounded by the
// alternative a fault would also end in fails rather than outlasting it.
func TestAwaitWithinGivesUpAtItsLimit(t *testing.T) {
	const limit = 50 * time.Millisecond
	start := time.Now()
	if AwaitWithin(limit, time.Millisecond, func() bool { return false }) {
		t.Fatal("AwaitWithin reported a sign that never showed")
	}
	// A lower bound: a slow runner only lengthens the wait.
	if took := time.Since(start); took < limit {
		t.Errorf("AwaitWithin gave up after %v, before its limit of %v", took, limit)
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
