package autonomy

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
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
	f.mintReceipts()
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
	o.ProcArgs = tb.readArgs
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

// TestFullGateNeedsAReceiptFolder: in a repository that mints no receipts the
// owed step for unpushed commits is the push, not a preflight, so a full gate
// marks nothing.
func TestFullGateNeedsAReceiptFolder(t *testing.T) {
	f := gateFx(t)
	if err := os.RemoveAll(f.mintReceipts()); err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 1, nil)
	if it, ok := find(owed, OwedUnpushed, "feat/other"); !ok || it.Live != nil {
		t.Fatalf("a repository minting no receipts marked a push waiting on the gate: %+v (found %v)", it.Live, ok)
	}
}

// TestFullGateNamesTheFirstRunAndCountsTheRest: with four long branch names
// filling the gate, the mark names the first and says how many more, and stays
// under the 256-character cap the stop's reason is cut at.
func TestFullGateNamesTheFirstRunAndCountsTheRest(t *testing.T) {
	f := gateFx(t)
	long := strings.Repeat("x", 90)
	var runs []liveRun
	var wts []gitutil.Worktree
	tb := &table{procs: map[int]tableProc{}, ppid: map[int]int{}, args: map[int][]string{}}
	for i, n := range []string{"a", "b", "c", "d"} {
		dir := t.TempDir()
		// Each run is a waiter running its command: one unit of work.
		pid := 100 + 2*i
		tb.procs[pid] = tableProc{me(), "abcd", time.Now()}
		tb.args[pid] = []string{"implement", "load", "--wait", "--", "make", "--no-print-directory", "preflight-stages"}
		tb.procs[pid+1] = tableProc{me(), "make", time.Now()}
		tb.ppid[pid+1] = pid
		tb.args[pid+1] = []string{"--no-print-directory", "preflight-stages"}
		runs = append(runs, liveRun{pid: pid, dir: dir, since: time.Now().Add(time.Duration(i) * time.Second)})
		wts = append(wts, gitutil.Worktree{Path: dir, Branch: "refs/heads/" + n + long})
	}
	r := &owedReader{
		ctx: context.Background(), root: f.root, receiptsMinted: true,
		procTable: tb.read, procArgs: tb.readArgs,
		slotsRead: func(string) (int, error) { return 4, nil },
		items:     []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/other", Head: f.head("feat/other")}},
	}
	r.waitOnFullGate([]int{0}, runs, wts)
	live := r.items[0].Live
	if live == nil {
		t.Fatalf("a full gate did not mark the branch")
	}
	if len(live.What) > 256 {
		t.Errorf("Live.What is %d characters, want at most 256: %q", len(live.What), live.What)
	}
	if !strings.Contains(live.What, "a"+long) || !strings.Contains(live.What, "and 3 more") || strings.Contains(live.What, "b"+long) {
		t.Errorf("Live.What = %q, want the first branch and %q", live.What, "and 3 more")
	}
}

// TestFullGateCutsAnOverlongBranchName: a running branch named past the 120
// characters runName allows is cut, and the mark stays under the 256 cap.
func TestFullGateCutsAnOverlongBranchName(t *testing.T) {
	f := gateFx(t)
	name := strings.Repeat("y", 200)
	dir := t.TempDir()
	runs := []liveRun{{pid: 100, dir: dir, since: time.Now()}}
	wts := []gitutil.Worktree{{Path: dir, Branch: "refs/heads/" + name}}
	r := &owedReader{
		ctx: context.Background(), root: f.root, receiptsMinted: true,
		slotsRead: func(string) (int, error) { return 1, nil },
		items:     []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/other", Head: f.head("feat/other")}},
	}
	r.waitOnFullGate([]int{0}, runs, wts)
	live := r.items[0].Live
	if live == nil {
		t.Fatalf("a full gate did not mark the branch")
	}
	if len(live.What) >= 256 {
		t.Errorf("Live.What is %d characters, want under 256", len(live.What))
	}
	if strings.Contains(live.What, name) || !strings.Contains(live.What, strings.Repeat("y", 100)) {
		t.Errorf("Live.What = %q, want the branch name cut", live.What)
	}
}

// TestDefaultSlotsReadIgnoresTheRunsLoweredCeiling: with no PreflightSlots
// set, the reading is the person's own load.preflights. A run/limits.json an
// agent wrote with implement load limit, lowering it to one, must not make a
// single counted run fill a gate the person set to two.
func TestDefaultSlotsReadIgnoresTheRunsLoweredCeiling(t *testing.T) {
	f := gateFx(t)
	t.Setenv("ABCD_LOAD_PREFLIGHTS", "2")
	dir := abcdhome.Path(f.home, "run")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "limits": map[string]any{
		"load.preflights": map[string]any{"value": "1", "set_at": time.Now()},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/limits.json", raw, 0o600); err != nil {
		t.Fatal(err)
	}
	rdir := t.TempDir()
	runs := []liveRun{{pid: 100, dir: rdir, since: time.Now()}}
	wts := []gitutil.Worktree{{Path: rdir, Branch: "refs/heads/running"}}
	r := &owedReader{
		ctx: context.Background(), root: f.root, home: f.home, receiptsMinted: true,
		items: []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/other", Head: f.head("feat/other")}},
	}
	r.waitOnFullGate([]int{0}, runs, wts)
	if r.items[0].Live != nil {
		t.Fatalf("one run marked a branch waiting under the person's allowance of two: %+v", r.items[0].Live)
	}
}

// TestFullGateTellsAQueuedRunFromARunningOne: at one slot, where no arguments
// are read, a waiter with no command of its own beneath it is queued, one
// running git alone included, and the mark does not call the gate full.
func TestFullGateTellsAQueuedRunFromARunningOne(t *testing.T) {
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}, ppid: map[int]int{}}
	queued := "the load gate, shut while feat/live's preflight is queued"
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil || it.Live.What != queued {
		t.Errorf("a queued run: %+v, want %q", it.Live, queued)
	}
	tb.procs[livePID+1] = tableProc{me(), "git", start}
	tb.ppid[livePID+1] = livePID
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil || it.Live.What != queued {
		t.Errorf("a queued run renewing its reservation: %+v, want %q", it.Live, queued)
	}
	tb.procs[livePID+1] = tableProc{me(), "(git)", start}
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil || it.Live.What != queued {
		t.Errorf("a queued run whose git cannot be read: %+v, want %q", it.Live, queued)
	}
	tb.procs[livePID+1] = tableProc{me(), "make", start}
	running := "the load gate, full while feat/live's preflight runs"
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil || it.Live.What != running {
		t.Errorf("a running run: %+v, want %q", it.Live, running)
	}
}

// trackReceipt writes a receipt for head and adds it to the index, which the
// receipt reader refuses: a read that fails for a reason other than the
// check's deadline.
func (f *fx) trackReceipt(head string) {
	f.t.Helper()
	f.receipt(head)
	f.git("add", "-f", ".abcd/.work.local/preflight-receipts/"+head)
}

// TestLiveUnreadReceiptMarksNothing: a receipt read that fails is not "no
// receipt names it": the branch is marked neither as waiting on the gate nor
// by its own run, and a note says why.
func TestLiveUnreadReceiptMarksNothing(t *testing.T) {
	for name, branch := range map[string]string{"waiting on the gate": "feat/other", "its own run": "feat/live"} {
		t.Run(name, func(t *testing.T) {
			f := gateFx(t)
			start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
			f.plantMarker(livePID, start, f.root)
			tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
			f.trackReceipt(f.head(branch))
			owed := f.readGate(tb, 1, nil)
			it, ok := find(owed, OwedUnpushed, branch)
			if !ok {
				t.Fatalf("%s is not owed: %s", branch, describe(owed))
			}
			if it.Live != nil {
				t.Errorf("an unread receipt marked %s: %+v", branch, it.Live)
			}
			if !strings.Contains(strings.Join(owed.Notes, "\n"), "receipt of branch "+branch) {
				t.Errorf("no note names the unread receipt: %v", owed.Notes)
			}
			if owed.Incomplete {
				t.Errorf("a refused receipt read as a spent deadline: %v", owed.Notes)
			}
		})
	}
}

// TestLiveUnsearchableReceiptFolderMarksNothing: a receipt held where the
// folder cannot be searched is not "no receipt names it": the branch, which may
// owe only its push, is not marked waiting on the gate, and one note, naming
// every branch whose lookup failed so, says why.
func TestLiveUnsearchableReceiptFolderMarksNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root searches any folder")
	}
	f := gateFx(t)
	other := filepath.Join(t.TempDir(), "other")
	f.git("worktree", "add", "-q", "--detach", other, "main")
	dir := filepath.Join(other, ".abcd", ".work.local", "preflight-receipts")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, f.head("feat/other")), []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed := f.readGate(tb, 1, nil)
	if it := otherItem(t, owed); it.Live != nil {
		t.Errorf("an unsearchable receipts folder marked feat/other: %+v", it.Live)
	}
	notes := strings.Join(owed.Notes, "\n")
	if !strings.Contains(notes, "the preflight receipts of branches feat/live, feat/other were not read") || strings.Count(notes, "counted as waiting on a run or on the gate") != 1 {
		t.Errorf("no one note names both unread receipts: %v", owed.Notes)
	}
	if owed.Incomplete {
		t.Errorf("an unsearchable folder read as a spent deadline: %v", owed.Notes)
	}
}

// TestUnreadReceiptsAreOneBoundedNote: many branches whose receipts were not
// read are one note, which names three, counts the rest, and keeps every word
// but the cause under the cap a note is cut at.
func TestUnreadReceiptsAreOneBoundedNote(t *testing.T) {
	long := strings.Repeat("x", 100)
	r := &owedReader{receiptUnreadWhy: errors.New(strings.Repeat("y", 400))}
	for _, b := range []string{"a", "b", "c", "d", "e"} {
		r.receiptsUnread = append(r.receiptsUnread, "feat/"+b+long)
	}
	r.noteUnreadReceipts()
	if len(r.notes) != 1 {
		t.Fatalf("%d notes, want one: %v", len(r.notes), r.notes)
	}
	cut := termsafe.CleanProseLine(r.notes[0], maxReasonNote)
	for _, want := range []string{"feat/a", "feat/b", "feat/c", " and 2 more were not read, so none of them is counted", "for the first: y"} {
		if !strings.Contains(cut, want) {
			t.Errorf("the note, cut where the reason cuts it, lacks %q: %q", want, cut)
		}
	}
	if strings.Contains(r.notes[0], "feat/d") {
		t.Errorf("a fourth branch is named: %q", r.notes[0])
	}
}
