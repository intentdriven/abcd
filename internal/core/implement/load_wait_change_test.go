package implement

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// A waiter's log is the only thing a session reads while it waits, and it
// said what held the gate shut once, at the first look, and that the machine
// looked free once, at the first settle; a waiter whose re-check found a new
// blocker went back to waiting in silence, so its log said the machine looked
// free while other runs went ahead of it (iss-2610230426248185). It now says a
// line each time what holds it shut changes, a settle included.

// waitLog records each line a waiter says, in order: "wait:" and the
// conditions holding it shut, or "settle".
func waitLog(req *WaitRequest) *[]string {
	var lines []string
	req.OnWait = func(r WaitResult) { lines = append(lines, "wait:"+strings.Join(r.Still, ",")) }
	req.OnSettle = func(time.Duration) { lines = append(lines, "settle") }
	return &lines
}

// TestWaitSaysWhenWhatHoldsItShutChanges: a waiter held by the load, then by
// another account's preflight once the load falls, says both, and says each
// only once while it holds.
func TestWaitSaysWhenWhatHoldsItShutChanges(t *testing.T) {
	procs, args := otherAccountsPreflight(80000)
	preflight := poll{load: 3, procs: procs, args: args}
	clock := &fakeClock{now: waitT0}
	req := waitReq(t.TempDir(), 60000, clock, poll{load: 40}, poll{load: 40}, preflight, preflight, poll{load: 3})
	lines := waitLog(&req)
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen {
		t.Fatalf("result %+v, err %v, want open", res, err)
	}
	want := []string{"wait:" + WaitOnLoad, "wait:" + WaitOnPreflight, "settle"}
	if !slices.Equal(*lines, want) {
		t.Fatalf("lines said = %q, want %q", *lines, want)
	}
}

// TestWaitSaysItIsShutAgainAfterASettle: a waiter that found the machine free,
// said so, and whose re-check found it shut again says it is waiting again,
// though the same condition holds it as before; and when it next finds the
// machine free, it says that again too.
func TestWaitSaysItIsShutAgainAfterASettle(t *testing.T) {
	procs, args := otherAccountsPreflight(80000)
	preflight := poll{load: 3, procs: procs, args: args}
	free := poll{load: 3}
	clock := &fakeClock{now: waitT0}
	// Shut; free; shut at the re-check; shut; free; still free at the re-check.
	req := waitReq(t.TempDir(), 60000, clock, preflight, free, preflight, preflight, free, free)
	lines := waitLog(&req)
	res, err := WaitLoad(req)
	if err != nil || res.Status != WaitOpen {
		t.Fatalf("result %+v, err %v, want open", res, err)
	}
	want := []string{"wait:" + WaitOnPreflight, "settle", "wait:" + WaitOnPreflight, "settle"}
	if !slices.Equal(*lines, want) {
		t.Fatalf("lines said = %q, want %q", *lines, want)
	}
}
