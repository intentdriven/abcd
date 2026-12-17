package matrix

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// files is a stateReader over a map of record names to their text.
type files map[string]string

func (f files) ReadState(rel string) ([]byte, error) {
	if s, ok := f[rel]; ok {
		return []byte(s), nil
	}
	return nil, fs.ErrNotExist
}

func (f files) ListState(rel string) ([]string, error) {
	seen := map[string]bool{}
	for k := range f {
		if rest, ok := strings.CutPrefix(k, rel+"/"); ok {
			seen[strings.SplitN(rest, "/", 2)[0]] = true
		}
	}
	if len(seen) == 0 {
		return nil, fs.ErrNotExist
	}
	var out []string
	for n := range seen {
		out = append(out, n)
	}
	slices.Sort(out)
	return out, nil
}

func (f files) group(run, what, name, stage string, g groupRecord) {
	raw, _ := json.Marshal(g)
	f[groupRel(run, what, name, stage)] = string(raw)
}

// fixedTable holds the process table for the duration of a test.
func fixedTable(t *testing.T, at time.Time, procs ...machineload.Proc) {
	t.Helper()
	fixedTableOfBoot(t, at, "", procs...)
}

// fixedTableOfBoot is fixedTable read in the boot boot.
func fixedTableOfBoot(t *testing.T, at time.Time, boot string, procs ...machineload.Proc) {
	t.Helper()
	was, wasGrace, wasPoll := readProcessTable, groupGrace, groupPoll
	readProcessTable = func(context.Context) (processTable, error) {
		return processTable{procs: procs, at: at, bootID: boot}, nil
	}
	groupGrace, groupPoll = 150*time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { readProcessTable, groupGrace, groupPoll = was, wasGrace, wasPoll })
}

func began(leader int, at time.Time) groupRecord {
	return groupRecord{SchemaVersion: groupSchema, Run: "mx-1", Leader: leader, StartedAt: at}
}

// A group is the run's only where its leader started when the record says: a
// number held by another program is not taken for the run's, and a group with
// an end record, or none of whose processes remain, is gone.
func TestAGroupIsTheRunsOnlyWhereItsLeaderStartedWhenRecorded(t *testing.T) {
	now := time.Now()
	files := files{}
	files.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(4242, now.Add(-time.Minute)))
	for name, c := range map[string]struct {
		procs []machineload.Proc
		live  bool
	}{
		"the leader there, as recorded":          {[]machineload.Proc{{PID: 4242, PGID: 4242, Age: time.Minute, Name: "opencode"}}, true},
		"a number another program holds":         {[]machineload.Proc{{PID: 4242, PGID: 100, Age: 3 * time.Hour, Name: "other"}}, false},
		"a number started after the group":       {[]machineload.Proc{{PID: 4242, PGID: 100, Age: time.Second, Name: "other"}}, false},
		"the leader gone, a member there":        {[]machineload.Proc{{PID: 4300, PGID: 4242, Age: time.Minute, Name: "sleep"}}, true},
		"neither the leader nor a member":        {[]machineload.Proc{{PID: 1, PGID: 1, Age: time.Hour, Name: "init"}}, false},
		"another program's group of that number": {[]machineload.Proc{{PID: 4242, PGID: 100, Age: 3 * time.Hour, Name: "other"}, {PID: 4300, PGID: 4242, Age: time.Minute, Name: "sleep"}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			fixedTable(t, now, c.procs...)
			err := proveGroupsGone(context.Background(), files, "mx-1")
			switch {
			case c.live && !errors.Is(err, ErrGroupsLive):
				t.Errorf("a group that lives was proved gone: %v", err)
			case c.live && !strings.Contains(err.Error(), "4242"):
				t.Errorf("the refusal does not name the group: %v", err)
			case !c.live && err != nil:
				t.Errorf("a group that is gone was refused: %v", err)
			}
		})
	}
}

// A group with an end record is gone whatever the table holds, a record that
// does not read refuses by name, and a table that cannot be read proves nothing.
func TestGroupRecordsThatEndedOrCannotBeReadAreJudgedByName(t *testing.T) {
	now := time.Now()
	f := files{}
	f.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(4242, now))
	f.group("mx-1", "copy t/c/1", "aaaa", groupEnded, began(4242, now))
	fixedTable(t, now, machineload.Proc{PID: 4242, PGID: 4242, Age: 0})
	if err := proveGroupsGone(context.Background(), f, "mx-1"); err != nil {
		t.Errorf("an ended group was refused: %v", err)
	}

	bad := files{path.Join("mx-1", "groups", "copy x", "bbbb."+groupBegan+".json"): `{"schema_version":1}`}
	if err := proveGroupsGone(context.Background(), bad, "mx-1"); !errors.Is(err, ErrGroupsLive) || !strings.Contains(err.Error(), "bbbb") {
		t.Errorf("a record that does not read: %v; want a refusal naming it", err)
	}

	open := files{}
	open.group("mx-1", "copy t/c/1", "cccc", groupBegan, began(4242, now))
	was := readProcessTable
	t.Cleanup(func() { readProcessTable = was })
	readProcessTable = func(context.Context) (processTable, error) { return processTable{}, errors.New("no table") }
	if err := proveGroupsGone(context.Background(), open, "mx-1"); !errors.Is(err, ErrGroupsLive) || !strings.Contains(err.Error(), "4242") {
		t.Errorf("an unreadable table: %v; want a refusal naming the group", err)
	}
}

// With a real process in a group of its own: the proof refuses by name while it
// lives, never signals it, takes a recorded number held by an unrelated live
// process for none of the run's, and passes once the process is gone.
func TestARealGroupIsRefusedWhileItLivesAndNeverSignalled(t *testing.T) {
	cmd := exec.Command("sleep", "600")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	started := time.Now().Add(-time.Second)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
	})
	pid := cmd.Process.Pid
	groupGrace, groupPoll = 300*time.Millisecond, 50*time.Millisecond
	t.Cleanup(func() { groupGrace, groupPoll = 10*time.Second, 200*time.Millisecond })

	mine := files{}
	mine.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(pid, started))
	if err := proveGroupsGone(context.Background(), mine, "mx-1"); !errors.Is(err, ErrGroupsLive) || !strings.Contains(err.Error(), "process ") {
		t.Errorf("a live group was not refused by name: %v", err)
	}
	if !alive(pid) {
		t.Error("the proof ended the group")
	}

	// The same number, recorded as started an hour before the process, where only
	// the wall clock can tell: on Linux, whose ages are the boot clock's, the
	// process leads a group of its own, so it cannot be told from the run's own
	// after a clock step, and is refused by name and left alone. Elsewhere an age
	// is measured against the wall clock the read uses, so the miss is no artefact
	// of a set clock: the number is another program's and the group is gone.
	other := files{}
	other.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(pid, started.Add(-time.Hour)))
	err := proveGroupsGone(context.Background(), other, "mx-1")
	if runtime.GOOS == "linux" {
		if !errors.Is(err, ErrGroupsLive) || !strings.Contains(err.Error(), "process ") {
			t.Errorf("a number that leads its own group and misses the wall clock was not refused by name: %v", err)
		}
	} else if err != nil {
		t.Errorf("a number another program holds, missing the wall clock where ages are wall-clock, was refused: %v", err)
	}
	if !alive(pid) {
		t.Error("the process another program holds was ended")
	}

	_ = syscall.Kill(-pid, syscall.SIGKILL)
	<-done
	if err := proveGroupsGone(context.Background(), mine, "mx-1"); err != nil {
		t.Errorf("a group that ended was refused: %v", err)
	}
}

// What changed since the first yes is named: the commit, the check, a route, a
// price and the cap.
func TestChangesBetweenNamesWhatChanged(t *testing.T) {
	base := Plan{FrozenCommit: "aaa", Cells: []PlannedCell{{Cell: "c1", Route: "r1", Model: "m"}},
		Cost: []SourceCost{{}}, SpendCap: &Money{Amount: 25, Unit: "usd"}}
	for want, edit := range map[string]func(p *Plan){
		"the commit":             func(p *Plan) { p.FrozenCommit = "bbb" },
		"the check":              func(p *Plan) { p.DeclaredCheck = &DeclaredCheckConsent{} },
		"the route of c1":        func(p *Plan) { p.Cells = []PlannedCell{{Cell: "c1", Route: "r2", Model: "m"}} },
		"the price of a copy":    func(p *Plan) { p.Cost = []SourceCost{{Expected: &Money{Amount: 1, Unit: "usd"}}} },
		"the spending cap":       func(p *Plan) { p.SpendCap = &Money{Amount: 5, Unit: "usd"} },
		"c1 is no longer in":     func(p *Plan) { p.Cells = nil },
		"the model c2 is new":    func(p *Plan) { p.Cells = append(p.Cells, PlannedCell{Cell: "c2"}) },
		"the plan's own figures": func(p *Plan) { p.Digest = "x" },
	} {
		now := base
		now.Cells = slices.Clone(base.Cells)
		edit(&now)
		got := strings.Join(changesBetween(base, now), "; ")
		if !strings.Contains(got, want) {
			t.Errorf("a change in %q is named %q", want, got)
		}
	}
	if got := changesBetween(base, base); len(got) != 0 {
		t.Errorf("an unchanged plan names %v", got)
	}
}

// A copy's records made again are told apart from its first: names carry the
// count, and the latest is the one read.
func TestMadeAgainRecordNamesAreTold(t *testing.T) {
	for name, want := range map[string]struct {
		repeat, again int
		ok            bool
	}{"3": {3, 0, true}, "3.again2": {3, 2, true}, "again": {0, 0, false}, "3.again": {0, 0, false}, "x": {0, 0, false}} {
		r, a, ok := parseAgainName(name)
		if r != want.repeat || a != want.again || ok != want.ok {
			t.Errorf("%q reads as %d, %d, %v; want %+v", name, r, a, ok, want)
		}
	}
	if got := latestAgain([]string{"1.json", "1.again1.json", "1.again3.json", "2.again7.json"}, ".json", 1); got != 3 {
		t.Errorf("the latest of repeat 1 is %d, want 3", got)
	}
}

// Where the platform records a leader's start on the boot clock, that is what is
// compared, whatever the wall clock did since the record: the run's own leader is
// still alive after the wall clock stepped by minutes, a number another program
// holds is gone however near the wall-clock time looks, and a reboot ends every
// group.
func TestAGroupIsJudgedByTheBootClockWhereTheRecordHasOne(t *testing.T) {
	now := time.Now()
	const boot = "boot-a"
	rec := func(ticks int64, bootID string) groupRecord {
		g := began(4242, now.Add(-time.Minute))
		g.StartTicks, g.BootID = ticks, bootID
		return g
	}
	for name, c := range map[string]struct {
		g     groupRecord
		table string
		proc  machineload.Proc
		live  bool
	}{
		"the same start, the wall clock stepped an hour": {rec(1000, boot), boot, machineload.Proc{PID: 4242, PGID: 4242, Age: 3 * time.Hour, StartTicks: 1000, Name: "opencode"}, true},
		"another start, the wall clock agreeing":         {rec(1000, boot), boot, machineload.Proc{PID: 4242, PGID: 4242, Age: time.Minute, StartTicks: 2000, Name: "other"}, false},
		"another boot":                                   {rec(1000, boot), "boot-b", machineload.Proc{PID: 4242, PGID: 4242, Age: time.Minute, StartTicks: 1000, Name: "other"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := files{}
			f.group("mx-1", "copy t/c/1", "aaaa", groupBegan, c.g)
			fixedTableOfBoot(t, now, c.table, c.proc)
			err := proveGroupsGone(context.Background(), f, "mx-1")
			switch {
			case c.live && !errors.Is(err, ErrGroupsLive):
				t.Errorf("a group that lives was proved gone: %v", err)
			case !c.live && err != nil:
				t.Errorf("a group that is gone was refused: %v", err)
			}
		})
	}
}

// Where only the wall-clock comparison exists and it misses, a number that still
// leads its own group cannot be told from the run's own after a clock step, so
// it is refused by name; one that leads none is another program's, and the group
// is gone.
func TestAWallClockMissOnAProcessThatLeadsItsOwnGroupIsRefusedByName(t *testing.T) {
	now := time.Now()
	f := files{}
	f.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(4242, now.Add(-time.Minute)))
	fixedTable(t, now, machineload.Proc{PID: 4242, PGID: 4242, Age: 3 * time.Hour, Name: "other"})
	ageFromBootClock(t)
	if err := proveGroupsGone(context.Background(), f, "mx-1"); !errors.Is(err, ErrGroupsLive) || !strings.Contains(err.Error(), "4242") || !strings.Contains(err.Error(), "cannot be told") {
		t.Errorf("a miss on a process that leads its own group ended with %v; want a refusal naming it", err)
	}
	fixedTable(t, now, machineload.Proc{PID: 4242, PGID: 100, Age: 3 * time.Hour, Name: "other"})
	ageFromBootClock(t)
	if err := proveGroupsGone(context.Background(), f, "mx-1"); err != nil {
		t.Errorf("a miss on a process that leads no group was refused: %v", err)
	}
}

// ageFromBootClock makes the table fixedTable set one whose ages are worked out
// from the boot clock, as Linux's are: a wall clock set since the record then
// moves the start read from it.
func ageFromBootClock(t *testing.T) {
	t.Helper()
	was := readProcessTable
	readProcessTable = func(ctx context.Context) (processTable, error) {
		tab, err := was(ctx)
		tab.ageFromBootClock = true
		return tab, err
	}
	t.Cleanup(func() { readProcessTable = was })
}

// Where the table's ages are measured against the wall clock the read uses (macOS),
// a miss is never a clock artefact: a recorded number another program holds, even
// one that leads a group of its own, is that program's, so the group is gone and
// the resume is not held for as long as it runs.
func TestAWallClockMissWhereAgesAreWallClockIsAnotherProgramsEvenWhenItLeadsAGroup(t *testing.T) {
	now := time.Now()
	f := files{}
	f.group("mx-1", "copy t/c/1", "aaaa", groupBegan, began(4242, now.Add(-time.Minute)))
	fixedTable(t, now, machineload.Proc{PID: 4242, PGID: 4242, Age: 3 * time.Hour, Name: "launchd-child"})
	if err := proveGroupsGone(context.Background(), f, "mx-1"); err != nil {
		t.Errorf("a number another program holds was refused as the run's or unknown: %v", err)
	}
}

// Where the platform has no start on the boot clock, a group is still recorded
// with the boot it began in, so a reboot, which ends every group, is told and a
// number the new boot hands another program is none of the run's.
func TestAGroupIsRecordedWithTheBootWhereThereIsNoBootClockStart(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("a boot identity without a boot clock start is macOS's")
	}
	if ticks, boot := leaderBootStart(context.Background(), os.Getpid()); ticks != 0 || boot == "" {
		t.Errorf("the start of a leader reads as %d in boot %q; want no ticks and the boot's identity", ticks, boot)
	}
}

// A group recorded in another boot is gone, whatever now holds its number.
func TestAGroupOfAnotherBootIsGoneWithoutBootClockTicks(t *testing.T) {
	now := time.Now()
	g := began(4242, now.Add(-time.Minute))
	g.BootID = "boot-a"
	f := files{}
	f.group("mx-1", "copy t/c/1", "aaaa", groupBegan, g)
	fixedTableOfBoot(t, now, "boot-b", machineload.Proc{PID: 4242, PGID: 4242, Age: time.Minute, Name: "opencode"})
	if err := proveGroupsGone(context.Background(), f, "mx-1"); err != nil {
		t.Errorf("a group of another boot was refused: %v", err)
	}
}

// A group is recorded with its leader's start on the boot clock where the
// platform reads one.
func TestAGroupIsRecordedWithItsLeadersBootClockStart(t *testing.T) {
	was := leaderBootStart
	t.Cleanup(func() { leaderBootStart = was })
	leaderBootStart = func(_ context.Context, pid int) (int64, string) {
		if pid != 4242 {
			t.Errorf("the start of process %d was read", pid)
		}
		return 777, "boot-a"
	}
	at := time.Now().UTC()
	g := newGroupRecord(context.Background(), "mx-1", 4242, at)
	if g.StartTicks != 777 || g.BootID != "boot-a" || g.Leader != 4242 || g.Run != "mx-1" || !g.StartedAt.Equal(at) {
		t.Errorf("the record is %+v; want the leader's boot-clock start in it", g)
	}
	leaderBootStart = func(context.Context, int) (int64, string) { return 0, "" }
	if g := newGroupRecord(context.Background(), "mx-1", 4242, at); g.StartTicks != 0 || g.BootID != "" {
		t.Errorf("a platform with no boot clock start recorded %+v", g)
	}
}

// A group record's path is built from folder names, so what a refusal says of a
// record that does not read is masked as the other names in it are: no escape or
// control byte reaches a terminal.
func TestARefusalNamingAGroupRecordMasksItsPath(t *testing.T) {
	name := "copy \x1b[31mred\x1b[0m‮"
	bad := files{path.Join("mx-1", "groups", name, "bbbb."+groupBegan+".json"): `{"schema_version":1}`}
	err := proveGroupsGone(context.Background(), bad, "mx-1")
	if !errors.Is(err, ErrGroupsLive) {
		t.Fatalf("a record that does not read ended with %v; want a refusal", err)
	}
	if got := err.Error(); strings.ContainsAny(got, "\x1b‮") || !strings.Contains(got, "bbbb") {
		t.Errorf("the refusal is %q; want the record named with no escape in it", got)
	}
}
