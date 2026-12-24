package autonomy

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// livework_test.go: the owed reading marks a capped item with the live work
// standing for it: the preflight's whole test run of this account, queued at
// the load gate or running, in the worktree the item's branch is checked out
// in, its marker written at the item's head, while no receipt names that head.

const livePID = 4242

// liveFx is a fixture whose own branch feat/live, with commits not pushed,
// is checked out in the fixture's own working copy.
func liveFx(t *testing.T) *fx {
	t.Helper()
	f := newFx(t)
	f.git("checkout", "-q", "-b", "feat/live")
	f.commitOn("feat/live", "work", "")
	return f
}

// plantMarker writes the preflight's marker for pid under the fixture's
// home, written in dir at feat/live's head as it stands.
func (f *fx) plantMarker(pid int, start time.Time, dir string) {
	f.t.Helper()
	f.plant(f.marker(pid, start, dir))
}

// marker is plantMarker's marker, to edit before planting.
func (f *fx) marker(pid int, start time.Time, dir string) implement.WholeRunMarker {
	f.t.Helper()
	preflight := true
	return implement.WholeRunMarker{SchemaVersion: 2, PID: pid, StartUnix: start.Unix(), Dir: dir, Head: f.head("feat/live"),
		Preflight: &preflight, Kind: implement.WholeRunKind, Began: start}
}

// plant writes m under the fixture's home.
func (f *fx) plant(m implement.WholeRunMarker) {
	f.t.Helper()
	d := abcdhome.Path(f.home, implement.WholeRunsLeaf)
	if err := os.MkdirAll(d, 0o700); err != nil {
		f.t.Fatal(err)
	}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(d, strconv.Itoa(m.PID)+".json"), raw, 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// table is a process table holding procs, each aged from its start at the
// moment the table is read, and how many times it was read.
type table struct {
	procs  map[int]tableProc
	reads  int
	broken error
	// ppid is a process's parent where it is not init, and args a process's
	// arguments, after the program name, for the gate's reading of the table.
	ppid map[int]int
	args map[int][]string
}

// readArgs is the arguments of the pids asked for that the table has.
func (tb *table) readArgs(pids []int) (map[int][]string, error) {
	out := map[int][]string{}
	for _, pid := range pids {
		if a, ok := tb.args[pid]; ok {
			out[pid] = a
		}
	}
	return out, nil
}

type tableProc struct {
	uid   uint32
	name  string
	start time.Time
}

func (tb *table) read(ctx context.Context) (machineload.Snapshot, error) {
	tb.reads++
	if err := ctx.Err(); err != nil {
		return machineload.Snapshot{}, err
	}
	if tb.broken != nil {
		return machineload.Snapshot{}, tb.broken
	}
	snap := machineload.Snapshot{HasProcs: true, HasLoad: true}
	for pid, p := range tb.procs {
		ppid := 1
		if pp, ok := tb.ppid[pid]; ok {
			ppid = pp
		}
		snap.Procs = append(snap.Procs, machineload.Proc{PID: pid, PPID: ppid, PGID: pid, UID: p.uid, Age: time.Since(p.start), Name: p.name})
	}
	return snap, nil
}

func me() uint32 { return uint32(os.Geteuid()) }

// readLive is ReadOwed while away with tb as the process table.
func (f *fx) readLive(tb *table) Owed {
	f.t.Helper()
	o := f.opts()
	o.Record = f.awayRecord(false)
	o.ProcTable = tb.read
	// The gate's allowance is pinned high enough that no run fills it, so
	// these tests read the run's own mark and not the machine's configuration.
	o.PreflightSlots = func(string) (int, error) { return implement.MaxPreflightSlots, nil }
	return f.readWith(o)
}

func liveItem(t *testing.T, o Owed) OwedItem {
	t.Helper()
	it, ok := find(o, OwedUnpushed, "feat/live")
	if !ok {
		t.Fatalf("feat/live is not owed: %s", describe(o))
	}
	return it
}

// TestLiveWholeRunMarksTheItem: a live whole run of this account, named
// abcd, with the marker's start time, in the worktree feat/live is checked
// out in at its head, marks the item with what is running and since when.
func TestLiveWholeRunMarksTheItem(t *testing.T) {
	f := liveFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	before := time.Now()
	it := liveItem(t, f.readLive(tb))
	reading := time.Since(before)
	if it.Live == nil {
		t.Fatal("a whole run live for the item's head did not mark it")
	}
	if !strings.Contains(it.Live.What, "abcd process 4242") || !strings.Contains(it.Live.What, "queued or started at "+shortHead(f.head("feat/live"))) ||
		!strings.Contains(it.Live.What, "commit its stages test is not known") {
		t.Errorf("Live.What = %q, want the process and the commit it was queued or started at named, and the stages' commit said unknown", it.Live.What)
	}
	// The table ages the process to the moment it is read, inside the
	// reading, while the reader dates the table from just before it asked:
	// the start it gives is early by the time between the two, which the
	// reading's own length bounds however slow the runner, and never late. A
	// second either way is the wall clock's own adjustments.
	early := it.Live.Since.Sub(start)
	if err := (testtiming.Bound{Ratio: 1, Floor: time.Second}).Check("how early Live.Since is", -early, reading); err != nil || early > time.Second {
		t.Errorf("Live.Since = %s, want %s, the process's start, or earlier by at most the reading's %s: %v", it.Live.Since, start, reading, err)
	}
	if tb.reads != 1 {
		t.Errorf("the process table was read %d times, want once", tb.reads)
	}
}

// TestLiveWholeRunCountsOnlyItsOwn: a marker counts for nothing when its pid
// is another account's process, is not abcd, started at another time, or is
// gone; when it names another worktree; when its command is not the
// preflight's stages; or when a receipt names the head.
func TestLiveWholeRunCountsOnlyItsOwn(t *testing.T) {
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	cases := map[string]func(f *fx) *table{
		"another account's process": func(f *fx) *table {
			f.plantMarker(livePID, start, f.root)
			return &table{procs: map[int]tableProc{livePID: {me() + 1, "abcd", start}}}
		},
		"a process not named abcd": func(f *fx) *table {
			f.plantMarker(livePID, start, f.root)
			return &table{procs: map[int]tableProc{livePID: {me(), "zsh", start}}}
		},
		"a pid now held by a later process": func(f *fx) *table {
			f.plantMarker(livePID, start.Add(-time.Hour), f.root)
			return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
		},
		"a pid that is gone": func(f *fx) *table {
			f.plantMarker(livePID, start, f.root)
			return &table{procs: map[int]tableProc{}}
		},
		"a run in another worktree": func(f *fx) *table {
			other := filepath.Join(t.TempDir(), "other")
			f.git("worktree", "add", "-q", "--detach", other, "main")
			f.plantMarker(livePID, start, other)
			return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
		},
		"a whole-form command that is not the preflight": func(f *fx) *table {
			m, no := f.marker(livePID, start, f.root), false
			m.Preflight = &no
			f.plant(m)
			return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
		},
		// This case pins behaviour the reader already had: a start ten
		// seconds early was outside the tolerance before the slack existed,
		// so it was not watched fail. TestLiveWholeRunStartWithinItsSlack
		// holds the slack's wiring.
		"a marker its read's slack does not cover": func(f *fx) *table {
			f.plantMarker(livePID, start.Add(-10*time.Second), f.root)
			return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
		},
		"a head a receipt names": func(f *fx) *table {
			f.receipt(f.head("feat/live"))
			f.plantMarker(livePID, start, f.root)
			return &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
		},
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			f := liveFx(t)
			tb := setup(f)
			if it := liveItem(t, f.readLive(tb)); it.Live != nil {
				t.Fatalf("%s marked the item live: %+v", name, it.Live)
			}
		})
	}
}

// TestLiveWorkReadsNothingItNeedNot: present, with no marker, or with no
// capped item on a branch, the process table is not read.
func TestLiveWorkReadsNothingItNeedNot(t *testing.T) {
	start := time.Now().Add(-time.Minute)
	f := liveFx(t)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	if f.readLive(tb); tb.reads != 0 {
		t.Errorf("with no marker the table was read %d times", tb.reads)
	}
	f.plantMarker(livePID, start, f.root)
	o := f.opts()
	o.ProcTable = tb.read
	if owed := f.readWith(o); tb.reads != 0 || liveItem(t, owed).Live != nil {
		t.Errorf("present, the table was read %d times", tb.reads)
	}
}

// TestLiveWorkUnreadIsANote: a process table that cannot be read, and a
// marker folder that is refused (a symlink), are notes, and the item is not
// live: today's rule.
func TestLiveWorkUnreadIsANote(t *testing.T) {
	start := time.Now().Add(-time.Minute)
	f := liveFx(t)
	f.plantMarker(livePID, start, f.root)
	owed := f.readLive(&table{broken: errors.New("ps failed")})
	if liveItem(t, owed).Live != nil || owed.Incomplete || !strings.Contains(strings.Join(owed.Notes, "\n"), "whole test run") {
		t.Fatalf("an unread table: %+v", owed)
	}

	f = liveFx(t)
	real := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(f.home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, abcdhome.Path(f.home, implement.WholeRunsLeaf)); err != nil {
		t.Fatal(err)
	}
	f.plantMarker(livePID, start, f.root) // lands in real, through the link
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	owed = f.readLive(tb)
	if liveItem(t, owed).Live != nil || tb.reads != 0 || !strings.Contains(strings.Join(owed.Notes, "\n"), "whole test run") {
		t.Fatalf("a symlinked marker folder was read: %+v, table reads %d", owed, tb.reads)
	}
}

// TestLiveWorkSpentStartsNothing: once the check's deadline has ended the
// live-work read reads no marker and no process table, and marks the reading
// cut short.
func TestLiveWorkSpentStartsNothing(t *testing.T) {
	f := liveFx(t)
	f.plantMarker(livePID, time.Now(), f.root)
	spent, cancel := context.WithCancel(context.Background())
	cancel()
	tb := &table{}
	r := &owedReader{ctx: spent, root: f.root, home: f.home, away: true, procTable: tb.read,
		items: []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/live", Head: f.head("feat/live")}}}
	r.readLiveWork()
	if !r.cut || tb.reads != 0 || r.items[0].Live != nil {
		t.Fatalf("a spent deadline: cut %v, table reads %d, live %+v; want cut short with nothing read", r.cut, tb.reads, r.items[0].Live)
	}
}

// TestLiveWholeRunHeadMovedUnderIt: a run whose marker was written at one
// commit does not count for the next commit made on the branch while it runs:
// it can never mint a receipt for it.
func TestLiveWholeRunHeadMovedUnderIt(t *testing.T) {
	f := liveFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	if it := liveItem(t, f.readLive(tb)); it.Live == nil {
		t.Fatal("the run did not count for the head it was written at")
	}
	f.commitOn("feat/live", "more work", "")
	if it := liveItem(t, f.readLive(tb)); it.Live != nil {
		t.Fatalf("a run written at the old head counted for the new one: %+v", it.Live)
	}
}

// TestLiveWholeRunStartWithinItsSlack: a marker's start is early by up to the
// length of the table read it came from, which it records as its slack, and
// counts within that slack, as sessionname.Table judges a host.
func TestLiveWholeRunStartWithinItsSlack(t *testing.T) {
	f := liveFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	m := f.marker(livePID, start.Add(-10*time.Second), f.root)
	m.StartSlack = 10 * time.Second
	f.plant(m)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	if it := liveItem(t, f.readLive(tb)); it.Live == nil {
		t.Fatal("a marker early by its own read's slack did not count")
	}
}

// liveReader is an owed reader of f's feat/live item under ctx, with a marker
// for a live run planted and tb as the table.
func liveReader(t *testing.T, f *fx, ctx context.Context, tb func(context.Context) (machineload.Snapshot, error)) *owedReader {
	t.Helper()
	return &owedReader{ctx: ctx, root: f.root, home: f.home, away: true, procTable: tb,
		items: []OwedItem{{Kind: OwedUnpushed, Capped: true, Branch: "feat/live", Head: f.head("feat/live")}}}
}

// TestLiveWorkDeadlineInTheTableRead: a deadline that ends while the process
// table is read, the read answering its ctx's error, marks the reading cut
// short and marks no item live.
func TestLiveWorkDeadlineInTheTableRead(t *testing.T) {
	f := liveFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := liveReader(t, f, ctx, func(ctx context.Context) (machineload.Snapshot, error) {
		cancel()
		return machineload.Snapshot{}, ctx.Err()
	})
	r.readLiveWork()
	if !r.cut || r.items[0].Live != nil {
		t.Fatalf("a deadline in the table read: cut %v, live %+v; want cut short, nothing live", r.cut, r.items[0].Live)
	}
}

// TestLiveWorkDeadlineBeforeTheWorktreeListing: a deadline that ends after
// the table answered with the run live, before the worktrees are listed,
// marks the reading cut short and marks no item live.
func TestLiveWorkDeadlineBeforeTheWorktreeListing(t *testing.T) {
	f := liveFx(t)
	start := time.Now().Add(-30 * time.Minute).Truncate(time.Second)
	f.plantMarker(livePID, start, f.root)
	tb := &table{procs: map[int]tableProc{livePID: {me(), "abcd", start}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := liveReader(t, f, ctx, func(c context.Context) (machineload.Snapshot, error) {
		snap, err := tb.read(c)
		cancel()
		return snap, err
	})
	r.readLiveWork()
	if !r.cut || r.items[0].Live != nil {
		t.Fatalf("a deadline before the worktree listing: cut %v, live %+v; want cut short, nothing live", r.cut, r.items[0].Live)
	}
}
