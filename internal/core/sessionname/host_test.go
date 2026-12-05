package sessionname

import (
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// readAt is the fixed moment every fixture table was read at.
var readAt = time.Unix(1_800_000_000, 0)

// proc is one fixture process that has existed for age.
func proc(pid, ppid int, name string, age time.Duration) machineload.Proc {
	return machineload.Proc{PID: pid, PPID: ppid, Name: name, Age: age}
}

// hookChain is the live ancestry seen on 2026-10-15 (findings.md, probe 9):
// the host under a terminal multiplexer, the hook's sh, and abcd itself, with
// a second shell between them as a wrapper might add.
func hookChain() Table {
	return Table{ReadAt: readAt, Procs: []machineload.Proc{
		proc(1, 0, "launchd", 100*time.Hour),
		proc(50, 1, "tmux", 10*time.Hour),
		proc(100, 50, "claude", time.Hour),
		proc(200, 100, "sh", time.Second),
		proc(210, 200, "-zsh", time.Second),
		proc(300, 210, "abcd-darwin-arm64", time.Second),
	}}
}

// TestFindHostSkipsShellsAndAbcd is the spec's host process: the first
// ancestor of the hook that is neither a shell nor abcd, and its start time
// as the read time minus its age.
func TestFindHostSkipsShellsAndAbcd(t *testing.T) {
	for _, from := range []int{300, 210, 200} {
		h, err := FindHost(hookChain(), from)
		if err != nil {
			t.Fatalf("FindHost from %d: %v", from, err)
		}
		if h.PID != 100 || h.StartUnix != readAt.Add(-time.Hour).Unix() {
			t.Fatalf("FindHost from %d = %+v, want pid 100 started an hour before the read", from, h)
		}
	}
}

// TestFindHostRefusesAWalkThatFindsNoHost: a walk that leaves the table, that
// reaches the machine's first process, or that loops names no host, so no
// register entry can be keyed on launchd or on a process abcd cannot see.
func TestFindHostRefusesAWalkThatFindsNoHost(t *testing.T) {
	for name, tab := range map[string]Table{
		"absent": {ReadAt: readAt, Procs: []machineload.Proc{proc(5, 1, "claude", time.Hour)}},
		"only shells to init": {ReadAt: readAt, Procs: []machineload.Proc{
			proc(1, 0, "launchd", time.Hour), proc(300, 1, "sh", time.Second)}},
		"a loop": {ReadAt: readAt, Procs: []machineload.Proc{
			proc(300, 301, "sh", time.Second), proc(301, 300, "bash", time.Second)}},
	} {
		if h, err := FindHost(tab, 300); err == nil {
			t.Errorf("%s: FindHost = %+v, want an error", name, h)
		}
	}
}

// TestAliveTellsAReusedProcessIDFromTheSession is C9: an entry is live only
// while its process id is in the table AND that process started when the
// entry says, within two seconds. A pid reused by a later process, or gone,
// has ended.
func TestAliveTellsAReusedProcessIDFromTheSession(t *testing.T) {
	tab := hookChain()
	start := readAt.Add(-time.Hour).Unix()
	for name, c := range map[string]struct {
		h    Host
		want bool
	}{
		"same process":            {Host{PID: 100, StartUnix: start}, true},
		"within the tolerance":    {Host{PID: 100, StartUnix: start + 2}, true},
		"within it, earlier":      {Host{PID: 100, StartUnix: start - 2}, true},
		"a reused pid, later":     {Host{PID: 100, StartUnix: start - 600}, false},
		"just past the tolerance": {Host{PID: 100, StartUnix: start + 3}, false},
		"gone":                    {Host{PID: 4242, StartUnix: start}, false},
		"no pid":                  {Host{PID: 0, StartUnix: start}, false},
	} {
		if got := tab.Alive(c.h); got != c.want {
			t.Errorf("%s: Alive(%+v) = %v, want %v", name, c.h, got, c.want)
		}
	}
}

// TestAliveWidensForTheReadThatRecordedTheHost: a start time read from a slow
// table is early by up to the read's length, so an entry recorded from a
// three-second read is alive when a fast later reading puts its start three
// seconds later. Without the read's length (an entry written before it was
// recorded) the tolerance is unchanged, and the same start is a different
// process. The widening is capped, so a recorded length past the cap cannot
// keep a reused id alive.
func TestAliveWidensForTheReadThatRecordedTheHost(t *testing.T) {
	tab := hookChain()
	start := readAt.Add(-time.Hour).Unix()
	for name, c := range map[string]struct {
		h    Host
		want bool
	}{
		"recorded 3s early by a 3s read":     {Host{PID: 100, StartUnix: start - 3, Slack: 3 * time.Second}, true},
		"recorded 3s early, no read length":  {Host{PID: 100, StartUnix: start - 3}, false},
		"recorded 5s early by a 3s read":     {Host{PID: 100, StartUnix: start - 5, Slack: 3 * time.Second}, true},
		"recorded 6s early by a 3s read":     {Host{PID: 100, StartUnix: start - 6, Slack: 3 * time.Second}, false},
		"later than the reading, 3s read":    {Host{PID: 100, StartUnix: start + 3, Slack: 3 * time.Second}, false},
		"a reused pid, an hour-long read":    {Host{PID: 100, StartUnix: start - 600, Slack: time.Hour}, false},
		"just inside the cap, past it early": {Host{PID: 100, StartUnix: start - 2 - int64(maxReadSlack/time.Second), Slack: time.Hour}, true},
	} {
		if got := tab.Alive(c.h); got != c.want {
			t.Errorf("%s: Alive(%+v) = %v, want %v", name, c.h, got, c.want)
		}
	}
}

// thisBoot and nextBoot are the boot ids of two boots of one machine, as Linux's reader
// gives them.
const (
	thisBoot = "6f1c2a4e-1d1b-4c3a-9a6e-0b7f8e2d4c11"
	nextBoot = "a3d9e0b2-77c4-4f0e-8b51-c2e6f1a90d37"
)

// readingAt is one reading of the process table through readTable in thisBoot, its
// moment taken from a wall clock that reads wall.
func readingAt(t *testing.T, wall time.Time, procs ...machineload.Proc) Table {
	t.Helper()
	return bootReadingAt(t, wall, thisBoot, procs...)
}

// bootReadingAt is readingAt in the boot boot names, "" for a reader that gives none.
func bootReadingAt(t *testing.T, wall time.Time, boot string, procs ...machineload.Proc) Table {
	t.Helper()
	tab, err := readTable(func() (machineload.Snapshot, error) {
		return machineload.Snapshot{HasProcs: true, Procs: procs, BootID: boot}, nil
	}, func() time.Time { return wall })
	if err != nil {
		t.Fatal(err)
	}
	return tab
}

// TestAStepOfTheWallClockLeavesAProcessItself: where the reader gives a process's start
// on the boot clock, two readings of the process agree on it whatever the wall clock did
// between them, so a host recorded before the wall clock was set is alive after, forward
// or back; and a later process given the same id is another process, though the clock was
// set so that its start time reads as the recorded one. The wall clock is stood in, and
// the ages are what the boot clock measured.
func TestAStepOfTheWallClockLeavesAProcessItself(t *testing.T) {
	// The host started 4000s after boot and was first read an hour later.
	const hz, startedAt = 100, 4000
	host := func(age time.Duration) machineload.Proc {
		return machineload.Proc{PID: 100, PPID: 1, Name: "claude", Age: age, StartTicks: hz * startedAt}
	}
	first := readingAt(t, readAt, host(time.Hour))
	h, ok := first.HostOf(100)
	if !ok || h.StartTicks != hz*startedAt || h.BootID != thisBoot || h.StartUnix != readAt.Add(-time.Hour).Unix() {
		t.Fatalf("the first reading of the host: %+v, %v", h, ok)
	}
	if found, err := FindHost(first, 100); err != nil || found != h {
		t.Fatalf("the host walk's reading: %+v, %v; want %+v", found, err, h)
	}

	// Five seconds on by the boot clock, with the wall clock set meanwhile.
	for name, wall := range map[string]time.Time{
		"not set":         readAt.Add(5 * time.Second),
		"an hour forward": readAt.Add(time.Hour + 5*time.Second),
		"a day back":      readAt.Add(-24*time.Hour + 5*time.Second),
	} {
		later := readingAt(t, wall, host(time.Hour+5*time.Second))
		if !later.Alive(h) {
			t.Errorf("the wall clock %s: the host reads as gone", name)
		}
		if again, _ := later.HostOf(100); !SameHost(again, h) || !SameHost(h, again) {
			t.Errorf("the wall clock %s: the two readings name different processes: %+v and %+v", name, h, again)
		}
	}

	// The host ended and the id came round: a process started 7700s after boot, read
	// 100s later, with the wall clock set back so that its start time is the host's.
	reused := machineload.Proc{PID: 100, PPID: 1, Name: "claude", Age: 100 * time.Second, StartTicks: hz * 7700}
	later := readingAt(t, time.Unix(h.StartUnix, 0).Add(100*time.Second), reused)
	if again, _ := later.HostOf(100); again.StartUnix != h.StartUnix {
		t.Fatalf("the fixture's later process reads as started at %d, want the host's %d", again.StartUnix, h.StartUnix)
	}
	if later.Alive(h) {
		t.Error("a later process given the host's id reads as the host")
	}
}

// TestAReadingWithNoBootStartIsJudgedByItsStartTime: a reading that holds no start on the
// boot clock, macOS's and a record written without one, is judged by its start time as
// it was, against a table that holds one too.
func TestAReadingWithNoBootStartIsJudgedByItsStartTime(t *testing.T) {
	start := readAt.Add(-time.Hour).Unix()
	plain := readingAt(t, readAt, machineload.Proc{PID: 100, PPID: 1, Name: "claude", Age: time.Hour})
	ticked := readingAt(t, readAt, machineload.Proc{PID: 100, PPID: 1, Name: "claude", Age: time.Hour, StartTicks: 400000})
	for name, c := range map[string]struct {
		tab  Table
		h    Host
		want bool
	}{
		"neither holds one, same start":              {plain, Host{PID: 100, StartUnix: start}, true},
		"neither holds one, another start":           {plain, Host{PID: 100, StartUnix: start - 600}, false},
		"the record holds none, same start":          {ticked, Host{PID: 100, StartUnix: start + 2}, true},
		"the record holds none, another start":       {ticked, Host{PID: 100, StartUnix: start - 600}, false},
		"the table holds none, same start":           {plain, Host{PID: 100, StartUnix: start, StartTicks: 400000}, true},
		"the table holds none, another start":        {plain, Host{PID: 100, StartUnix: start + 3, StartTicks: 400000}, false},
		"the record's is below zero, same start":     {ticked, Host{PID: 100, StartUnix: start, StartTicks: -400000}, true},
		"the record's is below zero, another start":  {ticked, Host{PID: 100, StartUnix: start - 600, StartTicks: -400000}, false},
		"both hold one, another id":                  {ticked, Host{PID: 101, StartUnix: start, StartTicks: 400000, BootID: thisBoot}, false},
		"both hold one, the same, start times apart": {ticked, Host{PID: 100, StartUnix: start - 600, StartTicks: 400000, BootID: thisBoot}, true},
		"both hold one, another, start times alike":  {ticked, Host{PID: 100, StartUnix: start, StartTicks: 400001, BootID: thisBoot}, false},
	} {
		if got := c.tab.Alive(c.h); got != c.want {
			t.Errorf("%s: Alive(%+v) = %v, want %v", name, c.h, got, c.want)
		}
	}
}

// TestTicksAreTrustedOnlyWithinOneBoot: a start on the boot clock counts from a boot and
// names none, so two readings are judged by it only where both name the same boot. A
// record kept across a restart names the boot before it, and a process the next boot gave
// the same id at the same tick is judged by its start time, which tells it from the
// recorded one; so is a record that names no boot (one written before the boot id was
// kept), against a table in one boot or a reader that gives none.
func TestTicksAreTrustedOnlyWithinOneBoot(t *testing.T) {
	const ticks = 400000
	start := readAt.Add(-time.Hour).Unix()
	proc := machineload.Proc{PID: 100, PPID: 1, Name: "claude", Age: time.Hour, StartTicks: ticks}
	booted := readingAt(t, readAt, proc)
	if h, _ := booted.HostOf(100); h.BootID != thisBoot || h.StartTicks != ticks {
		t.Fatalf("the reading does not carry the table's boot: %+v", h)
	}
	unbooted := bootReadingAt(t, readAt, "", proc)
	for name, c := range map[string]struct {
		tab  Table
		h    Host
		want bool
	}{
		"one boot, same ticks, start times apart":           {booted, Host{PID: 100, StartUnix: start - 600, StartTicks: ticks, BootID: thisBoot}, true},
		"one boot, other ticks, start times alike":          {booted, Host{PID: 100, StartUnix: start, StartTicks: ticks + 1, BootID: thisBoot}, false},
		"the boot before, same ticks, start times apart":    {booted, Host{PID: 100, StartUnix: start - 600, StartTicks: ticks, BootID: nextBoot}, false},
		"the boot before, other ticks, start times alike":   {booted, Host{PID: 100, StartUnix: start, StartTicks: ticks + 1, BootID: nextBoot}, true},
		"the record names none, same ticks, apart":          {booted, Host{PID: 100, StartUnix: start - 600, StartTicks: ticks}, false},
		"the record names none, other ticks, alike":         {booted, Host{PID: 100, StartUnix: start, StartTicks: ticks + 1}, true},
		"the table names none, same ticks, apart":           {unbooted, Host{PID: 100, StartUnix: start - 600, StartTicks: ticks, BootID: thisBoot}, false},
		"the table names none, other ticks, alike":          {unbooted, Host{PID: 100, StartUnix: start, StartTicks: ticks + 1, BootID: thisBoot}, true},
		"neither names one, same ticks, start times apart":  {unbooted, Host{PID: 100, StartUnix: start - 600, StartTicks: ticks}, false},
		"neither names one, other ticks, start times alike": {unbooted, Host{PID: 100, StartUnix: start, StartTicks: ticks + 1}, true},
	} {
		if got := c.tab.Alive(c.h); got != c.want {
			t.Errorf("%s: Alive(%+v) = %v, want %v", name, c.h, got, c.want)
		}
	}
}

// TestAWalkSaysHowItEnded: only one that reached the machine's first process finished; one
// the table cut short names where, and one with no end says neither.
func TestAWalkSaysHowItEnded(t *testing.T) {
	proc := func(pid, ppid int) machineload.Proc {
		return machineload.Proc{PID: pid, PPID: ppid, Name: "zsh", Age: time.Hour}
	}
	tab := Table{ReadAt: time.Now(), Procs: []machineload.Proc{proc(700, 600), proc(600, 1), proc(500, 400), proc(300, 200), proc(200, 300)}}
	for _, c := range []struct {
		from, hosts, missing int
		finished             bool
	}{
		{700, 2, 0, true},
		{1, 0, 0, true},
		{0, 0, 0, true},
		{500, 1, 400, false},
		{999, 0, 999, false},
		{300, maxWalk, 0, false},
	} {
		w := Ancestors(tab, c.from)
		if len(w.Hosts) != c.hosts || w.Missing != c.missing || w.Finished != c.finished {
			t.Errorf("from %d: %d hosts, missing %d, finished %v; want %+v", c.from, len(w.Hosts), w.Missing, w.Finished, c)
		}
		if got := Lineage(tab, c.from); len(got) != c.hosts {
			t.Errorf("from %d: the lineage holds %d", c.from, len(got))
		}
	}
}

// TestIsShellIsTheWalksShellList: IsShell answers yes for each shell the host walk passes
// over, a login shell's dash included, and no for abcd, which the walk passes over too, and
// for any other program.
func TestIsShellIsTheWalksShellList(t *testing.T) {
	for _, name := range append(append([]string{}, shells...), "-zsh", "-bash") {
		if !IsShell(name) {
			t.Errorf("IsShell(%q) = false", name)
		}
	}
	for _, name := range []string{"abcd", "abcd-darwin-arm64", "login", "tmux", "claude", "vim", "", "-"} {
		if IsShell(name) {
			t.Errorf("IsShell(%q) = true", name)
		}
	}
}
