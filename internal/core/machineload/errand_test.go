package machineload

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// A waiter's child is its gated command or an errand of its own, told apart by
// what the child is (iss-2612042056121798). On 2026-12-23 two queued
// preflights each read the other as running, because a `go env` the waiter
// starts for itself, and macOS's "(git)" and "(ps)" for a child whose
// arguments it cannot read, counted as the gated command.

type waiterChild struct {
	name string
	args []string // nil: the arguments were not read
}

// errandChildren are children a queued waiter has that are not its command.
var errandChildren = map[string]waiterChild{
	"ps":                   {name: "ps"},
	"git":                  {name: "git"},
	"gh":                   {name: "gh"},
	"go env GOCACHE":       {name: "go", args: []string{"env", "GOCACHE"}},
	"go -C dir env":        {name: "go", args: []string{"-C", "/w", "env", "GOFLAGS"}},
	"go -C=dir env":        {name: "go", args: []string{"-C=/w", "env", "GOFLAGS"}},
	"unread ps":            {name: "(ps)"},
	"unread git":           {name: "(git)"},
	"unread gh":            {name: "(gh)"},
	"unread fork of abcd":  {name: "(abcd)"},
	"unread plugin binary": {name: "(abcd-darwin-arm)"},
	"zombie":               {name: "<defunct>"},
}

// commandChildren are children that mark a waiter as running its command,
// those the gate cannot judge included.
var commandChildren = map[string]waiterChild{
	"go test":        {name: "go", args: []string{"test", "./internal/x"}},
	"go -C dir test": {name: "go", args: []string{"-C", "/w", "test", "./x"}},
	"go run":         {name: "go", args: []string{"run", "./cmd/env"}},
	"go test of env": {name: "go", args: []string{"test", "env"}},
	// macOS ps prints no quotes, so `go -C "/w/my env" test` is read as words
	// that skip "/w/my" and find env.
	"go test in a folder named env":         {name: "go", args: []string{"-C", "/w/my", "env", "test", "./..."}},
	"go test in a folder named env GOCACHE": {name: "go", args: []string{"-C", "/w/my", "env", "GOCACHE", "test", "./..."}},
	"go env alone":                          {name: "go", args: []string{"env"}},
	"go env of something else":              {name: "go", args: []string{"env", "GOPATH"}},
	"go, arguments unread":                  {name: "go"},
	"unread go":                             {name: "(go)"},
	"the mark":                              {name: "sleep"},
	"unread mark":                           {name: "(sleep)"},
	"make":                                  {name: "make", args: []string{"preflight-stages"}},
	"unread make":                           {name: "(make)"},
	"a script":                              {name: "bash", args: []string{"./scripts/x.sh"}},
	"a program unknown here":                {name: "sometool"},
}

// laterPeerWith is this waiter (two minutes old) and another account's waiter
// that started later, with child beneath it.
func laterPeerWith(child waiterChild) (Snapshot, map[int][]string) {
	procs, args := waiterChain()
	procs[3].Age = 2 * time.Minute
	w, wArgs := peerWaiter(90001, 1, otherUID)
	args = merge(args, wArgs)
	procs = append(procs, w...)
	procs = append(procs, Proc{PID: 90002, PPID: 90001, PGID: 90000, UID: otherUID, Name: child.name})
	if child.args != nil {
		args[90002] = child.args
	}
	return Snapshot{HasLoad: true, Cores: 16, Procs: procs, HasProcs: true}, args
}

func TestAWaiterWithOnlyErrandChildrenIsQueued(t *testing.T) {
	for label, child := range errandChildren {
		t.Run(label, func(t *testing.T) {
			snap, args := laterPeerWith(child)
			if got := QueueAhead(snap, waiter, args); len(got.Waiters) != 0 || len(got.Busy) != 0 {
				t.Errorf("a later waiter with %s beneath it is ahead, as if running its command: %+v", label, got)
			}
			if got := JustOpened(snap, waiter, args, 4*time.Second, false); len(got) != 0 {
				t.Errorf("a waiter with %s beneath it reads as just opened: %v", label, got)
			}
			if got := QueuedUnder(snap, 90000, args); !slices.Contains(got, 90001) {
				t.Errorf("a runner reads a waiter with %s beneath it as running: %v", label, got)
			}
		})
	}
}

func TestAWaiterWithItsCommandIsRunning(t *testing.T) {
	for label, child := range commandChildren {
		t.Run(label, func(t *testing.T) {
			snap, args := laterPeerWith(child)
			if got := QueueAhead(snap, waiter, args); !reflect.DeepEqual(got.Busy, []int{90001}) {
				t.Errorf("a waiter with %s beneath it takes no slot: %+v", label, got)
			}
			// Beside an errand, it is still running.
			snap.Procs = append(snap.Procs, Proc{PID: 90003, PPID: 90001, Name: "(git)"})
			if got := QueueAhead(snap, waiter, args); !reflect.DeepEqual(got.Busy, []int{90001}) {
				t.Errorf("an errand beside %s hides it: %+v", label, got)
			}
		})
	}
}

// wholeRun is one `make preflight` of uid at pid, started age ago, with its
// waiter at pid+2; children go beneath the waiter.
func wholeRun(pid int, uid uint32, age time.Duration, children ...waiterChild) ([]Proc, map[int][]string) {
	procs := []Proc{
		{PID: pid, PPID: 1, PGID: pid, UID: uid, Age: age, Name: "make"},
		{PID: pid + 1, PPID: pid, PGID: pid, UID: uid, Age: age, Name: "go"},
		{PID: pid + 2, PPID: pid + 1, PGID: pid, UID: uid, Age: age, Name: "abcd"},
	}
	args := map[int][]string{
		pid:     {"preflight"},
		pid + 1: {"run", "./cmd/abcd", "implement", "load", "--wait"},
		pid + 2: {"implement", "load", "--wait", "--timeout", "12h", "--", "make", "preflight-stages"},
	}
	for i, c := range children {
		p := pid + 3 + i
		procs = append(procs, Proc{PID: p, PPID: pid + 2, PGID: pid, UID: uid, Name: c.name, Age: time.Second})
		if c.args != nil {
			args[p] = c.args
		}
	}
	return procs, args
}

// recordsRun is one records-only `make preflight` of uid at pid: the make, the
// make of its records goal directly beneath it, and a test line beneath that,
// waiting at the narrow gate.
func recordsRun(pid int, uid uint32, age time.Duration) ([]Proc, map[int][]string) {
	procs := []Proc{
		{PID: pid, PPID: 1, PGID: pid, UID: uid, Age: age, Name: "make"},
		{PID: pid + 1, PPID: pid, PGID: pid, UID: uid, Age: age, Name: "make"},
		{PID: pid + 2, PPID: pid + 1, PGID: pid, UID: uid, Age: time.Minute, Name: "go"},
		{PID: pid + 3, PPID: pid + 2, PGID: pid, UID: uid, Age: time.Minute, Name: "abcd"},
	}
	args := map[int][]string{
		pid:     {"preflight"},
		pid + 1: {"--no-print-directory", "preflight-records"},
		pid + 2: {"run", "./cmd/abcd", "implement", "load", "--wait", "--narrow"},
		pid + 3: {"implement", "load", "--wait", "--narrow", "--", "go", "test", "./internal/core/lint"},
	}
	return procs, args
}

func table(parts ...func() ([]Proc, map[int][]string)) (Snapshot, map[int][]string) {
	snap := Snapshot{HasLoad: true, Cores: 16, HasProcs: true}
	args := map[int][]string{}
	for _, part := range parts {
		p, a := part()
		snap.Procs = append(snap.Procs, p...)
		args = merge(args, a)
	}
	return snap, args
}

func run(pid int, uid uint32, age time.Duration, children ...waiterChild) func() ([]Proc, map[int][]string) {
	return func() ([]Proc, map[int][]string) { return wholeRun(pid, uid, age, children...) }
}

func records(pid int, uid uint32, age time.Duration) func() ([]Proc, map[int][]string) {
	return func() ([]Proc, map[int][]string) { return recordsRun(pid, uid, age) }
}

var stages = waiterChild{name: "make", args: []string{"--no-print-directory", "preflight-stages"}}

// TestTwoQueuedRunsDoNotShutEachOtherOut is the table of 2026-12-23: three
// places, two real runs, two queued runs, each at a `go env` or a git of its
// own. The earlier queued run has a free place, and the later waits on the
// earlier alone.
func TestTwoQueuedRunsDoNotShutEachOtherOut(t *testing.T) {
	for _, errands := range [][2]waiterChild{
		{errandChildren["go env GOCACHE"], errandChildren["go env GOCACHE"]},
		{errandChildren["unread git"], errandChildren["unread ps"]},
	} {
		snap, args := table(
			run(100, callerUID, time.Hour, stages),
			run(200, otherUID, 50*time.Minute, stages),
			run(300, callerUID, 30*time.Minute, errands[0]),
			run(400, otherUID, 20*time.Minute, errands[1]),
		)
		first := QueueAhead(snap, Self{PID: 302, UID: callerUID}, args)
		if preflight, waiter := first.Shut(3); preflight || waiter {
			t.Errorf("%s: the earlier queued run is shut (preflight %v, waiter %v) with a place free: %+v", errands[1].name, preflight, waiter, first)
		}
		second := QueueAhead(snap, Self{PID: 402, UID: otherUID}, args)
		if !reflect.DeepEqual(second.Queued, []int{302}) || !reflect.DeepEqual(second.Busy, []int{100, 200}) {
			t.Errorf("%s: the later queued run sees %+v, want 302 queued ahead and 100 and 200 running", errands[0].name, second)
		}
		if !reflect.DeepEqual(second.Preflights, []int{100, 200}) {
			t.Errorf("%s: a queued run is named as a running preflight: %v", errands[0].name, second.Preflights)
		}
	}
}

// TestARecordsOnlyRunHoldsNoPlace: a records-only preflight runs its records
// goal as a make directly beneath it, which every account reads from the table,
// and no gate counts it as a whole run. Its test lines are narrow runs and are
// counted at the narrow gate.
func TestARecordsOnlyRunHoldsNoPlace(t *testing.T) {
	snap, args := table(
		run(100, callerUID, time.Hour, stages),
		run(200, callerUID, 50*time.Minute, stages),
		records(500, otherUID, 2*time.Hour),
		run(300, callerUID, time.Minute),
	)
	self := Self{PID: 302, UID: callerUID}
	got := QueueAhead(snap, self, args)
	if !reflect.DeepEqual(got.Preflights, []int{100, 200}) || !reflect.DeepEqual(got.Busy, []int{100, 200}) {
		t.Fatalf("ahead = %+v, want the two full runs and no records-only run", got)
	}
	if preflight, waiter := got.Shut(3); preflight || waiter {
		t.Fatalf("a records-only run takes the third place: %+v", got)
	}
	if running, _, _ := NarrowAhead(snap, self, args); !reflect.DeepEqual(running, []int(nil)) {
		t.Fatalf("the records run's queued narrow run reads as running: %v", running)
	}
	if _, _, queued := NarrowAhead(snap, self, args); !reflect.DeepEqual(queued, []int{503}) {
		t.Fatalf("the records run's narrow run is not in the narrow queue: %v", queued)
	}
}

// TestOnlyARecordsMakeDirectlyBeneathThePreflightFreesItsPlace: anything the
// gate cannot read as that exact shape is counted, so a full run is never taken
// for a records-only one.
func TestOnlyARecordsMakeDirectlyBeneathThePreflightFreesItsPlace(t *testing.T) {
	for label, change := range map[string]func(snap *Snapshot, args map[int][]string){
		"no records make (an older Makefile)": func(s *Snapshot, args map[int][]string) {
			s.Procs = slices.DeleteFunc(s.Procs, func(p Proc) bool { return p.PID != 500 })
		},
		"another goal":         func(_ *Snapshot, args map[int][]string) { args[501] = []string{"preflight-stages"} },
		"a second goal":        func(_ *Snapshot, args map[int][]string) { args[501] = []string{"preflight-records", "build"} },
		"a flag":               func(_ *Snapshot, args map[int][]string) { args[501] = []string{"-C", "/x", "preflight-records"} },
		"arguments not read":   func(_ *Snapshot, args map[int][]string) { delete(args, 501) },
		"a name not read":      func(s *Snapshot, _ map[int][]string) { s.Procs[1].Name = "(make)" },
		"not directly beneath": func(s *Snapshot, _ map[int][]string) { s.Procs[1].PPID = 510 },
		// `make -j2 preflight test` runs `go test ./...` under the same make.
		"another goal beside preflight": func(_ *Snapshot, args map[int][]string) { args[500] = []string{"-j2", "preflight", "test"} },
	} {
		t.Run(label, func(t *testing.T) {
			snap, args := table(records(500, otherUID, time.Hour))
			// A shell between, for the case that moves the make beneath it.
			snap.Procs = append(snap.Procs, Proc{PID: 510, PPID: 500, UID: otherUID, Name: "sh"})
			change(&snap, args)
			if got := QueueAhead(snap, waiter, args); !reflect.DeepEqual(got.Preflights, []int{500}) {
				t.Errorf("%s: ahead = %+v, want the preflight 500 counted", label, got)
			}
		})
	}
}

// wrappedRecords is `implement load --wait -- make preflight` over a
// records-only change, as drain --drive and the cloud collect script start it:
// the waiter of uid at pid, its make preflight, the records make beneath that,
// and a test line waiting at the narrow gate.
func wrappedRecords(pid int, uid uint32, age time.Duration) ([]Proc, map[int][]string) {
	procs, args := recordsRun(pid+1, uid, age)
	procs = append(procs, Proc{PID: pid, PPID: 1, PGID: pid, UID: uid, Age: age, Name: "abcd"})
	procs[0].PPID = pid
	args[pid] = []string{"implement", "load", "--wait", "--", "make", "preflight"}
	return procs, args
}

// TestAWrappedRecordsOnlyRunHoldsNoPlace: a waiter whose only command is a
// records-only preflight counts at no gate of whole runs, neither as running
// nor as queued. Anything the gate cannot read as exactly that counts.
func TestAWrappedRecordsOnlyRunHoldsNoPlace(t *testing.T) {
	const wrapper, outer, records = 500, 501, 502
	read := func(change func(*Snapshot, map[int][]string)) (Snapshot, map[int][]string) {
		snap, args := table(
			run(100, callerUID, time.Hour, stages),
			run(200, callerUID, 50*time.Minute, stages),
			func() ([]Proc, map[int][]string) { return wrappedRecords(wrapper, otherUID, time.Second) },
			run(300, callerUID, time.Minute),
		)
		if change != nil {
			change(&snap, args)
		}
		return snap, args
	}
	named := func(s *Snapshot, pid int) *Proc {
		return &s.Procs[slices.IndexFunc(s.Procs, func(p Proc) bool { return p.PID == pid })]
	}
	self := Self{PID: 302, UID: callerUID}
	for label, change := range map[string]func(*Snapshot, map[int][]string){
		"as the drive starts it": nil,
		"with -C, as the cloud collect script starts it": func(_ *Snapshot, args map[int][]string) {
			args[outer] = []string{"-C", "/w/tree", "preflight"}
		},
		"renewing its reservation": func(s *Snapshot, _ map[int][]string) {
			s.Procs = append(s.Procs, Proc{PID: 590, PPID: wrapper, UID: otherUID, Name: "git"})
		},
	} {
		snap, args := read(change)
		got := QueueAhead(snap, self, args)
		if !reflect.DeepEqual(got.Waiters, []int{102, 202}) || !reflect.DeepEqual(got.Busy, []int{100, 200}) || !reflect.DeepEqual(got.Preflights, []int{100, 200}) {
			t.Errorf("%s: ahead = %+v, want the two full runs alone", label, got)
		}
		if preflight, waiter := got.Shut(3); preflight || waiter {
			t.Errorf("%s: the wrapped records-only run takes the third place: %+v", label, got)
		}
		if opened := JustOpened(snap, self, args, time.Hour, false); slices.Contains(opened, wrapper) {
			t.Errorf("%s: the wrapper reads as just opened beside a full run: %v", label, opened)
		}
	}
	for label, change := range map[string]func(*Snapshot, map[int][]string){
		"a full run": func(s *Snapshot, _ map[int][]string) {
			s.Procs = slices.DeleteFunc(s.Procs, func(p Proc) bool { return p.PID == records })
		},
		"a second command child": func(s *Snapshot, _ map[int][]string) {
			s.Procs = append(s.Procs, Proc{PID: 590, PPID: wrapper, UID: otherUID, Name: "sleep"})
		},
		"a make not read":     func(_ *Snapshot, args map[int][]string) { delete(args, outer) },
		"a make name unread":  func(s *Snapshot, _ map[int][]string) { named(s, outer).Name = "(make)" },
		"the sub-make unread": func(_ *Snapshot, args map[int][]string) { delete(args, records) },
		"another goal":        func(_ *Snapshot, args map[int][]string) { args[outer] = []string{"-j2", "preflight", "test"} },
		"not a preflight":     func(_ *Snapshot, args map[int][]string) { args[outer] = []string{"check"} },
	} {
		snap, args := read(change)
		if got := QueueAhead(snap, self, args); !slices.Contains(got.Waiters, wrapper) || !slices.Contains(got.Busy, wrapper) {
			t.Errorf("%s: ahead = %+v, want the wrapper %d counted as running", label, got, wrapper)
		}
	}
}

// olderReading is a waiter's reading as abcd v0.19 makes it: any child but
// ps, git or gh marks a waiter as running, and every make preflight with no
// queued waiter beneath it is a running preflight.
func olderReading(snap Snapshot, self Self, args map[int][]string) Ahead {
	abcd := map[int]bool{}
	for _, p := range snap.Procs {
		abcd[p.PID] = isAbcdName(p.Name)
	}
	// The records make is left out: the older code gives it no meaning.
	kept := slices.DeleteFunc(slices.Clone(snap.Procs), func(p Proc) bool {
		return p.Name == "make" && slices.Contains(args[p.PID], "preflight-records")
	})
	for i, p := range kept {
		// Any other child of an abcd marks it running: it is renamed to one
		// no reading takes for an errand.
		if abcd[p.PPID] && !slices.Contains([]string{"ps", "git", "gh"}, p.Name) {
			kept[i].Name = "other"
		}
	}
	snap.Procs = kept
	return QueueAhead(snap, self, args)
}

// TestOlderAndNewerWaitersInOneTable reads one table as a newer and as an older
// abcd each would. The newer never counts a running run as free, and never
// waits on a queued waiter that started later, so no wait it takes can close a
// cycle; the older still counts a records-only run, the cautious side.
func TestOlderAndNewerWaitersInOneTable(t *testing.T) {
	for label, errand := range errandChildren {
		snap, args := table(
			run(100, callerUID, time.Hour, stages, errand),
			records(500, otherUID, 2*time.Hour),
			run(300, callerUID, 30*time.Minute),
			run(400, otherUID, 20*time.Minute, errand),
		)
		early, late := Self{PID: 302, UID: callerUID}, Self{PID: 402, UID: otherUID}
		newEarly, newLate := QueueAhead(snap, early, args), QueueAhead(snap, late, args)
		if !reflect.DeepEqual(newEarly.Busy, []int{100}) || len(newEarly.Queued) != 0 {
			t.Errorf("%s: the newer earlier waiter sees %+v, want the run 100 alone", label, newEarly)
		}
		if !reflect.DeepEqual(newLate.Busy, []int{100}) || !reflect.DeepEqual(newLate.Queued, []int{302}) {
			t.Errorf("%s: the newer later waiter sees %+v, want 100 running and 302 queued ahead", label, newLate)
		}
		oldLate := olderReading(snap, late, args)
		if !slices.Contains(oldLate.Busy, 100) || !slices.Contains(oldLate.Busy, 500) || !slices.Contains(oldLate.Queued, 302) {
			t.Errorf("%s: the older later waiter sees %+v, want 100 and the records run 500 running and 302 queued ahead", label, oldLate)
		}
		// The older earlier waiter may read the later one's errand as running
		// while that child lives. The newer later one waits on it, never the
		// other way once the child is gone.
		gone := snap
		gone.Procs = slices.DeleteFunc(slices.Clone(snap.Procs), func(p Proc) bool { return p.PPID == 402 })
		if oldEarly := olderReading(gone, early, args); slices.Contains(oldEarly.Waiters, 402) {
			t.Errorf("%s: with the errand gone the older earlier waiter still waits on 402: %+v", label, oldEarly)
		}
	}
}
