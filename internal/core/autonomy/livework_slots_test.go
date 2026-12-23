package autonomy

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// livework_slots_test.go: above one slot, the full gate is counted as the load
// gate counts it (machineload.Ahead.TakingSlots), not by the markers alone.

// runBase is the first pid of run i's process tree in slotsFx.
func runBase(i int) int { return 7000 + i*20 }

// stagesPID is the pid of run i's `make preflight-stages`, the waiter's child.
func stagesPID(i int) int { return runBase(i) + 4 }

// slotsFx is gateFx with n live whole runs in other checkouts, each as the
// machine holds one: `make preflight`, beneath it `go run` precheck-audits,
// and beneath that the waiter that wrote the marker (pid livePID+i, running
// `make --no-print-directory preflight-stages`). With drive set an outer
// waiter, `abcd implement load --wait -- make preflight`, wraps all of it.
func slotsFx(t *testing.T, n int, drive bool) (*fx, *table) {
	t.Helper()
	f := gateFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	tb := &table{procs: map[int]tableProc{}, ppid: map[int]int{}, args: map[int][]string{}}
	for i := 1; i <= n; i++ {
		other := filepath.Join(t.TempDir(), "other")
		f.git("worktree", "add", "-q", "--detach", other, "main")
		m := f.marker(livePID+i, start, other)
		m.Head = f.head("main")
		f.plant(m)
		b := runBase(i)
		add := func(pid, ppid int, name string, args ...string) {
			tb.procs[pid] = tableProc{me(), name, start}
			tb.ppid[pid] = ppid
			tb.args[pid] = args
		}
		parent := 1
		if drive {
			add(b+10, 1, "abcd", "implement", "load", "--wait", "--", "make", "preflight")
			parent = b + 10
		}
		add(b, parent, "make", "preflight")
		add(b+1, b, "go", "run", "./cmd/precheck-audits")
		add(b+2, b+1, "precheck-audits")
		add(b+3, b+2, "go", "run", "./cmd/abcd", "implement", "load", "--wait")
		add(livePID+i, b+3, "abcd", "implement", "load", "--wait", "--timeout", "12h", "--", "make", "--no-print-directory", "preflight-stages")
		add(stagesPID(i), livePID+i, "make", "--no-print-directory", "preflight-stages")
	}
	return f, tb
}

// TestLiveGateCountsHoldersAsTheGateDoes: two runs, one parked at its race
// gate, leave a slot free above one slot, so the gate is not full; the same
// two runs both running their commands fill it. With one slot a run parked at
// its race gate still holds it.
func TestLiveGateCountsHoldersAsTheGateDoes(t *testing.T) {
	f, tb := slotsFx(t, 2, false)
	tb.procs[9500] = tableProc{me(), "abcd", time.Now().Add(-30 * time.Minute)}
	tb.ppid[9500] = stagesPID(2)
	tb.args[9500] = []string{"implement", "load", "--race-gate", "--", "go", "test"}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live != nil {
		t.Fatalf("two runs, one parked at its race gate, filled two slots: %+v", it.Live)
	}
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil {
		t.Fatal("a run parked at its race gate did not hold the one slot")
	}
	delete(tb.procs, 9500)
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Fatal("two runs running their commands did not fill two slots")
	}
}

// TestLiveGateDriveNesting: the same holds when a drive's outer waiter wraps
// the run; the run's marker is the inner waiter, beneath the unit the gate
// counts.
func TestLiveGateDriveNesting(t *testing.T) {
	f, tb := slotsFx(t, 2, true)
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Fatal("two drives' runs holding two slots did not mark the item waiting")
	}
	tb.procs[9500] = tableProc{me(), "abcd", time.Now().Add(-30 * time.Minute)}
	tb.ppid[9500] = stagesPID(2)
	tb.args[9500] = []string{"implement", "load", "--race-gate", "--", "go", "test"}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live != nil {
		t.Fatalf("a drive's run parked at its race gate held a slot: %+v", it.Live)
	}
}

// TestLiveGateCountsEachUnitOnce: two markers beneath one `make preflight` are
// one unit of work and fill one slot, never two.
func TestLiveGateCountsEachUnitOnce(t *testing.T) {
	f, tb := slotsFx(t, 1, false)
	start := time.Now().Add(-20 * time.Minute).Truncate(time.Second)
	second := livePID + 5
	m := f.marker(second, start, f.root)
	m.Head = f.head("main")
	f.plant(m)
	tb.procs[second] = tableProc{me(), "abcd", start}
	tb.ppid[second] = runBase(1) + 3
	tb.args[second] = []string{"implement", "load", "--wait", "--", "make", "--no-print-directory", "preflight-stages"}
	tb.procs[9900] = tableProc{me(), "make", start} // its stages, so it runs its command too
	tb.ppid[9900] = second
	tb.args[9900] = []string{"--no-print-directory", "preflight-stages"}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live != nil {
		t.Fatalf("two markers under one make filled two slots: %+v", it.Live)
	}
	// Control: the same two markers do hold the one slot of a one-slot gate.
	if it := otherItem(t, f.readGate(tb, 1, nil)); it.Live == nil {
		t.Fatal("two markers under one make did not hold the one slot")
	}
}

// TestLiveGateArgsReadOncePerCheckUnderCtx: the processes' arguments are read
// once for a check, however many items ask, only above one slot; arguments that
// cannot be read mark nothing and leave a note.
func TestLiveGateArgsReadOncePerCheckUnderCtx(t *testing.T) {
	f, tb := slotsFx(t, 2, false)
	reads := 0
	read := func(pids []int) (map[int][]string, error) { reads++; return tb.readArgs(pids) }
	check := func(slots int, ctx context.Context) Owed {
		reads = 0
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.ProcTable = tb.read
		o.ProcArgs = read
		o.PreflightSlots = func(string) (int, error) { return slots, nil }
		owed, err := ReadOwed(ctx, o)
		if err != nil && ctx.Err() == nil {
			t.Fatal(err)
		}
		return owed
	}
	if it := otherItem(t, check(2, context.Background())); it.Live == nil || reads != 1 {
		t.Errorf("above one slot: live %+v, %d argument reads; want the gate full and one read", it.Live, reads)
	}
	if it := otherItem(t, check(1, context.Background())); it.Live == nil || reads != 0 {
		t.Errorf("at one slot: live %+v, %d argument reads; want the gate full and none read", it.Live, reads)
	}
	read = func([]int) (map[int][]string, error) { reads++; return nil, context.DeadlineExceeded }
	owed := check(2, context.Background())
	if it := otherItem(t, owed); it.Live != nil || len(owed.Notes) == 0 {
		t.Errorf("unreadable arguments: live %+v, notes %v; want nothing marked and a note", it.Live, owed.Notes)
	}
}

// TestLiveGateArgumentReadUnderEndedCtx: a ctx that ends after the process
// table is read starts no argument read, and one that ends during the read
// abandons its answer: either way nothing is marked.
func TestLiveGateArgumentReadUnderEndedCtx(t *testing.T) {
	run := func(t *testing.T, endBeforeRead bool) (OwedItem, int) {
		f, tb := slotsFx(t, 2, false)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var reads atomic.Int32
		release := make(chan struct{})
		time.AfterFunc(2*time.Second, func() { close(release) })
		o := f.opts()
		o.Record = f.awayRecord(false)
		o.ProcTable = tb.read
		o.ProcArgs = func(pids []int) (map[int][]string, error) {
			reads.Add(1)
			if !endBeforeRead {
				cancel()
				<-release // the read outlasts the ctx
			}
			return tb.readArgs(pids)
		}
		o.PreflightSlots = func(string) (int, error) {
			if endBeforeRead {
				cancel() // after the table and the markers, before the argument read
			}
			return 2, nil
		}
		owed, err := ReadOwed(ctx, o)
		if err != nil && ctx.Err() == nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond) // a read the guard let start has had time to run
		return otherItem(t, owed), int(reads.Load())
	}
	if it, reads := run(t, true); it.Live != nil || reads != 0 {
		t.Errorf("ctx ended before the argument read: live %+v, %d reads; want nothing marked and no read", it.Live, reads)
	}
	if it, reads := run(t, false); it.Live != nil || reads != 1 {
		t.Errorf("ctx ended during the argument read: live %+v, %d reads; want the answer abandoned after one read", it.Live, reads)
	}
}

// TestLiveGateCountsARunQueuedAtItsFirstGate: two slots, one run running its
// stages and one queued at its first gate (a waiter with no child): the queued
// run shuts the gate for a later starter, so the gate is full.
func TestLiveGateCountsARunQueuedAtItsFirstGate(t *testing.T) {
	f, tb := slotsFx(t, 2, false)
	delete(tb.procs, stagesPID(2))
	delete(tb.ppid, stagesPID(2))
	delete(tb.args, stagesPID(2))
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Fatal("one running and one queued run did not fill two slots")
	}
}

// queueRun makes run i a waiter queued at its first gate: no child process.
func queueRun(tb *table, i int) {
	delete(tb.procs, stagesPID(i))
	delete(tb.ppid, stagesPID(i))
	delete(tb.args, stagesPID(i))
}

// parkRun parks run i at its race gate with a race waiter beneath its stages.
func parkRun(tb *table, i, pid int) {
	tb.procs[pid] = tableProc{me(), "abcd", time.Now().Add(-30 * time.Minute)}
	tb.ppid[pid] = stagesPID(i)
	tb.args[pid] = []string{"implement", "load", "--race-gate", "--", "go", "test"}
}

// TestLiveGateQueuedRunShutsTheGateBesideAParkedOne: a queued counted run shuts
// the gate for a later starter whatever the slot count (machineload
// Ahead.Shut), so a run parked at its race gate, which holds no slot, does not
// excuse it: one running, one parked, one queued fill three slots, and one
// parked beside one queued fill two.
func TestLiveGateQueuedRunShutsTheGateBesideAParkedOne(t *testing.T) {
	f, tb := slotsFx(t, 2, false)
	parkRun(tb, 1, 9500)
	queueRun(tb, 2)
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Fatal("one parked and one queued run did not fill two slots")
	}
	f, tb = slotsFx(t, 3, false)
	parkRun(tb, 1, 9500)
	queueRun(tb, 3)
	if it := otherItem(t, f.readGate(tb, 3, nil)); it.Live == nil {
		t.Fatal("one running, one parked and one queued run did not fill three slots")
	}
}

// TestLiveGateQueuedRunShutsTheGateBelowTheSlots: fewer counted runs than
// slots, one of them queued at its first gate: the gate is shut for a later
// starter, so it is full.
func TestLiveGateQueuedRunShutsTheGateBelowTheSlots(t *testing.T) {
	f, tb := slotsFx(t, 1, false)
	queueRun(tb, 1)
	if it := otherItem(t, f.readGate(tb, 3, nil)); it.Live == nil {
		t.Fatal("a queued run below the slots did not shut the gate")
	}
}

// TestLiveGateAnotherAccountsQueuedWaiterExcusesNothing: a waiter of another
// account queued at the gate shuts it for a starter, but it is no run of this
// person's, so with their runs below the slots nothing is marked.
func TestLiveGateAnotherAccountsQueuedWaiterExcusesNothing(t *testing.T) {
	f, tb := slotsFx(t, 1, false)
	tb.procs[9600] = tableProc{me() + 1, "abcd", time.Now().Add(-10 * time.Minute)}
	tb.ppid[9600] = 1
	tb.args[9600] = []string{"implement", "load", "--wait", "--", "make", "--no-print-directory", "preflight-stages"}
	snap, err := tb.read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	args, _ := tb.readArgs(machineload.GateCandidates(snap, machineload.Self{}))
	if q := machineload.QueueAhead(snap, machineload.Self{}, args).Queued; !slices.Contains(q, 9600) {
		t.Fatalf("the other account's waiter is not queued (%v), so the case proves nothing", q)
	}
	if it := otherItem(t, f.readGate(tb, 3, nil)); it.Live != nil {
		t.Fatalf("another account's queued waiter marked an item waiting: %+v", it.Live)
	}
}

// TestLiveGateAMissingArgumentEntryIsUnread: ReadArgs leaves a process it
// could not read out of its answer without an error. One at, above or beneath
// a counted run leaves the holders uncounted, so nothing is marked and a note
// says so: a race waiter whose entry is missing would otherwise leave its run
// holding a slot, and a make whose entry is missing would leave its two
// markers holding two.
func TestLiveGateAMissingArgumentEntryIsUnread(t *testing.T) {
	cases := map[string]func(t *testing.T) (*fx, *table){
		"a race waiter beneath a run": func(t *testing.T) (*fx, *table) {
			f, tb := slotsFx(t, 2, false)
			parkRun(tb, 2, 9500)
			delete(tb.args, 9500)
			return f, tb
		},
		"the run's own process": func(t *testing.T) (*fx, *table) {
			f, tb := slotsFx(t, 2, false)
			delete(tb.args, livePID+2)
			return f, tb
		},
		"a make above two markers": func(t *testing.T) (*fx, *table) {
			f, tb := slotsFx(t, 1, false)
			start := time.Now().Add(-20 * time.Minute).Truncate(time.Second)
			second := livePID + 5
			m := f.marker(second, start, f.root)
			m.Head = f.head("main")
			f.plant(m)
			tb.procs[second] = tableProc{me(), "abcd", start}
			tb.ppid[second] = runBase(1) + 3
			tb.args[second] = []string{"implement", "load", "--wait", "--", "make", "--no-print-directory", "preflight-stages"}
			tb.procs[9900] = tableProc{me(), "make", start}
			tb.ppid[9900] = second
			tb.args[9900] = []string{"--no-print-directory", "preflight-stages"}
			delete(tb.args, runBase(1))
			return f, tb
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			f, tb := build(t)
			owed := f.readGate(tb, 2, nil)
			if it := otherItem(t, owed); it.Live != nil {
				t.Errorf("a missing argument entry marked the item waiting: %+v", it.Live)
			}
			if !strings.Contains(strings.Join(owed.Notes, "\n"), "arguments") {
				t.Errorf("no note names the unread arguments: %v", owed.Notes)
			}
		})
	}
	// Control: a process outside every counted run takes nothing from the
	// count, so its missing entry changes nothing.
	f, tb := slotsFx(t, 2, false)
	tb.procs[9700] = tableProc{me(), "abcd", time.Now().Add(-10 * time.Minute)}
	if it := otherItem(t, f.readGate(tb, 2, nil)); it.Live == nil {
		t.Error("a process outside every counted run stopped a full gate being known")
	}
}

// TestLiveGateSaysShutForAQueuedRunAndFullForARunningOne: the mark says full
// only of runs that run their command; where a queued one is what holds a
// later starter out, it says the gate is shut while that run is queued.
func TestLiveGateSaysShutForAQueuedRunAndFullForARunningOne(t *testing.T) {
	what := func(t *testing.T, f *fx, tb *table, slots int) string {
		t.Helper()
		it := otherItem(t, f.readGate(tb, slots, nil))
		if it.Live == nil {
			t.Fatal("the item is not marked waiting")
		}
		return it.Live.What
	}
	f, tb := slotsFx(t, 3, false)
	delete(tb.procs, runBase(3))
	queueRun(tb, 2)
	queueRun(tb, 3)
	if got := what(t, f, tb, 3); !strings.HasPrefix(got, "the load gate, shut while ") || !strings.HasSuffix(got, " and 1 more are queued") {
		t.Errorf("one running and two queued below three slots: %q", got)
	}
	f, tb = slotsFx(t, 2, false)
	queueRun(tb, 2)
	if got, want := what(t, f, tb, 3), "the load gate, shut while the preflight of abcd process 4244 is queued"; got != want {
		t.Errorf("one running and one queued below three slots: %q, want %q", got, want)
	}
	f, tb = slotsFx(t, 2, false)
	if got := what(t, f, tb, 2); !strings.HasPrefix(got, "the load gate, full while ") || !strings.HasSuffix(got, " and 1 more run") {
		t.Errorf("two running in two slots: %q", got)
	}
}
