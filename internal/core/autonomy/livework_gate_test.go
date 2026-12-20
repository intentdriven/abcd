package autonomy

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// livework_gate_test.go: an owed branch whose next step is its preflight, while
// the counted whole runs of this account fill the allowance the load gate
// admits at once, is waiting on the gate (livework.go, waitOnFullGate).

// gateFx is liveFx with a second own branch, feat/other, with commits not
// pushed and no receipt: its owed step is its preflight. feat/live stays
// checked out in the fixture's own working copy.
func gateFx(t *testing.T) *fx {
	t.Helper()
	f := liveFx(t)
	f.git("branch", "feat/other", "main")
	f.commitOn("feat/other", "other work", "")
	f.git("checkout", "-q", "feat/other")
	f.git("checkout", "-q", "feat/live")
	return f
}

// readGate is readLive with the account's allowance read as slots, err.
func (f *fx) readGate(tb *table, slots int, err error) Owed {
	f.t.Helper()
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.ProcTable = tb.read
	o.PreflightSlots = func(string) (int, error) { return slots, err }
	return f.readWith(o)
}

func otherItem(t *testing.T, o Owed) OwedItem {
	t.Helper()
	it, ok := find(o, OwedUnpushed, "feat/other")
	if !ok {
		t.Fatalf("feat/other is not owed: %s", describe(o))
	}
	return it
}

// TestFullGateMarksTheBranchWaitingOnIt: one counted run for feat/live and an
// allowance of one: feat/other, whose step is its preflight, is live, and
// says whose run fills the gate and since when.
func TestFullGateMarksTheBranchWaitingOnIt(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 1, nil)
	it := otherItem(t, owed)
	if it.Live == nil {
		t.Fatalf("a full gate did not mark the branch waiting on it: %s", describe(owed))
	}
	if !strings.Contains(it.Live.What, "the load gate") || !strings.Contains(it.Live.What, "feat/live") {
		t.Errorf("Live.What = %q, want the load gate and the branch whose preflight runs named", it.Live.What)
	}
	if d := it.Live.Since.Sub(start); d > time.Second || d < -time.Minute {
		t.Errorf("Live.Since = %s, want the run's start %s", it.Live.Since, start)
	}
	if own := liveItem(t, owed); own.Live == nil || !strings.Contains(own.Live.What, "abcd process 4242") {
		t.Errorf("the running branch's own mark changed: %+v", own.Live)
	}
}

// TestFullGateNeedsTheAllowanceFilled: an allowance of two with one counted
// run leaves a slot, so the branch is not waiting.
func TestFullGateNeedsTheAllowanceFilled(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live != nil {
		t.Fatalf("a gate with a free slot marked the branch: %+v", it.Live)
	}
}

// TestFullGateNeedsACountedRun: a marker whose process is gone counts for
// nothing, so nothing fills the gate.
func TestFullGateNeedsACountedRun(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{}}
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live != nil {
		t.Fatalf("a stale marker filled the gate: %+v", it.Live)
	}
	tb = &table{procs: map[int]tableProc{livePID: {me() + 1, "abcd", start}}}
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live != nil {
		t.Fatalf("another account's run filled the gate: %+v", it.Live)
	}
}

// TestFullGateWaitsOnlyForAPreflight: a branch whose receipt names its head
// owes the push, not the preflight, and is not waiting on the gate.
func TestFullGateWaitsOnlyForAPreflight(t *testing.T) {
	f := gateFx(t)
	f.receipt(f.head("feat/other"))
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 1, nil)
	if it, ok := find(owed, OwedUnpushed, "feat/other"); !ok || it.Live != nil {
		t.Fatalf("a branch owing its push was marked waiting on the gate: %+v (found %v)", it.Live, ok)
	}
}

// TestFullGateUnreadAllowanceIsANote: an allowance that cannot be read counts
// nothing and is a note.
func TestFullGateUnreadAllowanceIsANote(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 0, errors.New("load.preflights is 9"))
	if it := otherItem(t, owed); it.Live != nil {
		t.Fatalf("an unread allowance marked the branch: %+v", it.Live)
	}
	if !strings.Contains(strings.Join(owed.Notes, "\n"), "load gate admits") {
		t.Errorf("no note names the unread allowance: %v", owed.Notes)
	}
}
