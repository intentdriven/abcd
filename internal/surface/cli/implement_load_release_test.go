package cli

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// releaseGateWorld is a release reserved by one person's checkout, p, and
// fetched by another's, q, under a fake machine holding beside the waiter's
// own chain whatever marked says: a run of the holder queued at the gate. The
// clock starts at the real time, the one the reservation is dated by.
func releaseGateWorld(t *testing.T, marked bool) (p, q string, advance func(time.Duration)) {
	t.Helper()
	var procs []machineload.Proc
	if marked {
		procs = []machineload.Proc{{PID: 90000, PPID: 1, PGID: 90000, UID: uint32(os.Geteuid()) + 1, Age: 500 * time.Millisecond, Name: "abcd"}}
	}
	waitFixture(t, machine(3, 3, 3, procs...))
	loadArgsReader = func([]int) (map[int][]string, error) {
		return map[int][]string{90000: {"implement", "load", "--wait", "--release-run=v0.16.0"}}, nil
	}
	var mu sync.Mutex
	now := time.Now().UTC().Truncate(time.Second)
	loadNow = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	loadSleep = func(d time.Duration) { mu.Lock(); defer mu.Unlock(); now = now.Add(d) }
	w := newReserveWorld(t)
	p = w.clone(t, "p", "1001+pat-example@users.noreply.github.com")
	q = w.clone(t, "q", "1002+quinn-example@users.noreply.github.com")
	if code, out, errOut := reserveRun(t, p, "reserve", "rel-v0.16.0"); code != 0 {
		t.Fatalf("reserve: exit %d\n%s%s", code, out, errOut)
	}
	gitCmd(t, q, "fetch", "-q", "origin")
	return p, q, func(d time.Duration) { loadSleep(d) }
}

var waitForTheRelease = []string{"implement", "load", "--wait", "--timeout", "1m"}

// TestImplementLoadWaitHoldsAnotherRunWhileTheReleaseRuns: another person's
// full run waits while the holder has a run at the gate, naming the release,
// its holder and when the reservation ends.
func TestImplementLoadWaitHoldsAnotherRunWhileTheReleaseRuns(t *testing.T) {
	p, q, _ := releaseGateWorld(t, true)
	code, out, errOut := reserveRun(t, q, waitForTheRelease...)
	if code != 1 {
		t.Fatalf("exit %d, want the wait to time out:\n%s%s", code, out, errOut)
	}
	want := "waiting for capacity: release v0.16.0 is being cut by " + heldBy(t, p) + " (claimed), until "
	if !strings.Contains(out, want) || !strings.Contains(out, "a run marked as the release's is at the gates here (pid 90000), so this full run waits") {
		t.Fatalf("output lacks %q or the holder's run:\n%s", want, out)
	}
}

// pastTheHold is longer than an opened wait without a command holds the gate,
// so the next wait of the same test is not shut by the one before it.
const pastTheHold = 3 * time.Minute

// TestImplementLoadWaitSaysARunSlowsTheRelease: with no run of the holder at
// the gates the full run starts, and says it slows the release; a lapsed
// reservation says nothing.
func TestImplementLoadWaitSaysARunSlowsTheRelease(t *testing.T) {
	p, q, advance := releaseGateWorld(t, false)
	holder := heldBy(t, p)
	code, out, errOut := reserveRun(t, q, waitForTheRelease...)
	want := "release v0.16.0 is being cut by " + holder + " (claimed), until "
	if code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "no run of another account marked as the release's was found at the gates here, so this full run starts") {
		t.Fatalf("exit %d, output:\n%s%s", code, out, errOut)
	}
	advance(pastTheHold)
	code, out, errOut = reserveRun(t, q, append(slices.Clone(waitForTheRelease), "--json")...)
	var res implement.WaitResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("exit %d, not one JSON document: %v\n%s", code, err, out)
	}
	if len(res.ReleaseCuts) != 1 || res.ReleaseCuts[0].Release != "v0.16.0" || !strings.Contains(errOut, "so this full run starts") {
		t.Fatalf("release cuts %+v, stderr:\n%s", res.ReleaseCuts, errOut)
	}
	advance(48 * time.Hour)
	if code, out, errOut := reserveRun(t, q, waitForTheRelease...); code != 0 || strings.Contains(out+errOut, "v0.16.0") {
		t.Fatalf("a lapsed reservation: exit %d\n%s%s", code, out, errOut)
	}
}

// TestImplementLoadWaitTheHoldersOwnRunStartsAsBefore: the holder's full run
// is not held by another run of the release, prints no release line, and
// marks itself for the other accounts' gates.
func TestImplementLoadWaitTheHoldersOwnRunStartsAsBefore(t *testing.T) {
	p, _, advance := releaseGateWorld(t, true)
	reexec := reexecFixture(t)
	code, out, errOut := reserveRun(t, p, waitForTheRelease...)
	if code != 0 || strings.Contains(out, "v0.16.0") {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if !slices.Contains(*reexec, "--release-run=v0.16.0") {
		t.Fatalf("the waiter did not mark itself: %v", *reexec)
	}
	// The mark it could not take is said, and the run goes on unmarked.
	if !strings.Contains(errOut, "could not mark this waiter as release v0.16.0's run") {
		t.Fatalf("stderr:\n%s", errOut)
	}
	// Once marked it does not replace itself again.
	*reexec = nil
	ownWords(t, "--release-run=v0.16.0")
	advance(pastTheHold)
	if code, out, errOut := reserveRun(t, p, append(slices.Clone(waitForTheRelease), "--release-run=v0.16.0")...); code != 0 || *reexec != nil {
		t.Fatalf("exit %d, reexec %v\n%s%s", code, *reexec, out, errOut)
	}
}

// ownWords sets what the waiter reads as its own arguments.
func ownWords(t *testing.T, extra ...string) {
	t.Helper()
	prev := loadArgv
	argv := append([]string{"abcd", "implement", "load", "--wait", "--timeout", "1m"}, extra...)
	loadArgv = func() []string { return argv }
	t.Cleanup(func() { loadArgv = prev })
}

// TestImplementLoadWaitAWrongMarkGivesWayToTheRightOne: a mark for another tag
// among the holder's words does not stand in for the release's own.
func TestImplementLoadWaitAWrongMarkGivesWayToTheRightOne(t *testing.T) {
	p, _, _ := releaseGateWorld(t, false)
	reexecFixture(t) // restores loadReexec; the calls are all kept here
	var calls [][]string
	loadReexec = func(argv []string) error {
		calls = append(calls, argv)
		return errors.New("recorded")
	}
	ownWords(t, "--release-run=v9.9.9")
	if code, out, errOut := reserveRun(t, p, append(slices.Clone(waitForTheRelease), "--release-run=v9.9.9")...); code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	// First the right mark in place of the wrong one. That replacement fails
	// here, so the wrong mark stays and the first look takes it off.
	want := [][]string{
		{"abcd", "implement", "load", "--wait", "--timeout", "1m", "--release-run=v0.16.0"},
		{"abcd", "implement", "load", "--wait", "--timeout=1m0s"},
	}
	if !slices.EqualFunc(calls, want, slices.Equal[[]string]) {
		t.Fatalf("the waiter replaced itself with %q, want %q", calls, want)
	}
}

// TestImplementLoadWaitTakesOffAMarkThatIsNotItsOwn: a marked waiter whose
// account does not hold the release replaces itself without the mark, keeping
// the time it has left, and says so.
func TestImplementLoadWaitTakesOffAMarkThatIsNotItsOwn(t *testing.T) {
	_, q, _ := releaseGateWorld(t, false)
	reexec := reexecFixture(t)
	ownWords(t, "--release-run=v0.16.0")
	code, out, errOut := reserveRun(t, q, append(slices.Clone(waitForTheRelease), "--release-run=v0.16.0")...)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	want := []string{"abcd", "implement", "load", "--wait", "--timeout=1m0s"}
	if !slices.Equal(*reexec, want) {
		t.Fatalf("the waiter replaced itself with %q, want %q", *reexec, want)
	}
	if !strings.Contains(errOut, "takes its mark off") || !strings.Contains(errOut, "could not take release v0.16.0's mark off") {
		t.Fatalf("stderr:\n%s", errOut)
	}
}

// A replaced process drops the goroutine renewing beside the wait, perhaps
// between a push and the note of it, so the renewal is stopped first; where the
// replacement fails the wait goes on, and so does the renewal.
func TestImplementLoadWaitStopsTheRenewalBeforeItReplacesItself(t *testing.T) {
	_, q, _ := releaseGateWorld(t, false)
	var rounds atomic.Int64
	renewFixture(t, func(string) ([]claim.Renewal, error) {
		rounds.Add(1)
		return nil, nil
	})
	reexecFixture(t) // restores loadReexec, replaced here
	var before, during int64
	loadReexec = func([]string) error {
		before = rounds.Load()
		time.Sleep(50 * time.Millisecond)
		during = rounds.Load()
		return errors.New("recorded")
	}
	ownWords(t, "--release-run=v0.16.0")
	code, out, errOut := reserveRun(t, q, append(slices.Clone(waitForTheRelease), "--release-run=v0.16.0")...)
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if during != before {
		t.Fatalf("%d renewal rounds began while the process was being replaced, want none", during-before)
	}
	if got := rounds.Load(); got == during {
		t.Fatalf("no renewal round came after the replacement failed (%d in all)", got)
	}
}

// TestWithReleaseMark: the mark goes among the waiter's own words, before the
// command's.
func TestWithReleaseMark(t *testing.T) {
	got := withReleaseMark([]string{"abcd", "implement", "load", "--wait", "--", "make", "x"}, "v1.2.3")
	want := []string{"abcd", "implement", "load", "--wait", "--release-run=v1.2.3", "--", "make", "x"}
	if !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
	got = withReleaseMark([]string{"abcd", "implement", "load", "--race-gate"}, "v1.2.3")
	if want := []string{"abcd", "implement", "load", "--race-gate", "--release-run=v1.2.3"}; !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
}
