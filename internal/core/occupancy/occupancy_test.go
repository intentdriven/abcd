package occupancy

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// table is a process table read at now holding the given pids, each started
// an hour before it.
func table(now time.Time, pids ...int) sessionname.Table {
	t := sessionname.Table{ReadAt: now}
	for _, pid := range pids {
		t.Procs = append(t.Procs, machineload.Proc{PID: pid, PPID: 1, Name: "claude", Age: time.Hour})
	}
	return t
}

func read(t sessionname.Table) func() (sessionname.Table, error) {
	return func() (sessionname.Table, error) { return t, nil }
}

func hostOf(t sessionname.Table, pid int) sessionname.Host {
	for _, p := range t.Procs {
		if p.PID == pid {
			return sessionname.Host{PID: pid, StartUnix: t.ReadAt.Add(-p.Age).Unix()}
		}
	}
	panic("no such pid")
}

// TestSharersCountsLiveSessionsInOneCheckout: two running sessions that
// started in one checkout share it; a session elsewhere does not count, and a
// session whose host has ended stops counting and loses its marker.
func TestSharersCountsLiveSessionsInOneCheckout(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	tab := table(now, 101, 102, 103, 104)
	main := filepath.Join(home, "src", "repo")
	other := filepath.Join(home, "src", "other")
	for _, n := range []struct {
		id      string
		where   string
		hostPID int
	}{{"a", main, 101}, {"b", main, 102}, {"c", other, 103}, {"d", main, 104}} {
		if err := Note(home, n.id, n.where, hostOf(tab, n.hostPID), tab); err != nil {
			t.Fatal(err)
		}
	}

	later := table(now, 101, 102, 103) // d's host has ended
	got, err := sharers(home, main, read(later))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("sharers of the main checkout = %v, want [a b]", got)
	}
	if _, err := os.Stat(abcdhome.Path(home, dirLeaf, "d.json")); !os.IsNotExist(err) {
		t.Errorf("an ended session's marker must be removed: %v", err)
	}
}

// TestSharersIgnoresAReusedPID: a process given an ended host's pid later is
// a different process, and does not keep the marker alive.
func TestSharersIgnoresAReusedPID(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	tab := table(now, 201, 202)
	for id, pid := range map[string]int{"a": 201, "b": 202} {
		if err := Note(home, id, "/w", hostOf(tab, pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	later := now.Add(2 * time.Hour)
	reused := sessionname.Table{ReadAt: later, Procs: []machineload.Proc{
		{PID: 201, PPID: 1, Name: "claude", Age: time.Minute},             // a new process on a's pid
		{PID: 202, PPID: 1, Name: "claude", Age: time.Hour + 2*time.Hour}, // b, still running
	}}
	got, err := sharers(home, "/w", read(reused))
	if err != nil || !slices.Equal(got, []string{"b"}) {
		t.Errorf("a reused pid must not count: %v %v", got, err)
	}
}

// testBoot and nextTestBoot are two boots' ids, as Linux's reader gives them.
const (
	testBoot     = "6f1c2a4e-1d1b-4c3a-9a6e-0b7f8e2d4c11"
	nextTestBoot = "a3d9e0b2-77c4-4f0e-8b51-c2e6f1a90d37"
)

// bootTable is a process table as Linux's reader gives one: read at wall once
// on has passed, by the boot clock, since the first reading, and holding the
// given pids, each started an hour before that first reading and carrying its
// start on the boot clock, in the boot testBoot names.
func bootTable(wall time.Time, on time.Duration, pids ...int) sessionname.Table {
	const hz = 100
	up := 10000*time.Second + on
	t := sessionname.Table{ReadAt: wall, BootID: testBoot}
	for _, pid := range pids {
		age := time.Hour + on
		t.Procs = append(t.Procs, machineload.Proc{PID: pid, PPID: 1, Name: "claude", Age: age,
			StartTicks: int64((up-age)/time.Second) * hz})
	}
	return t
}

// TestASessionStaysOnItsHostOnceTheWallClockIsSet: a host's start time is the
// wall clock's moment of a read less an age the boot clock measured, so
// setting the wall clock between two readings moves it. A marker written from
// a reading that gave the host's start on the boot clock is matched by that:
// after the wall clock is set its session is still found on its host, still
// counts as live and as sharing its checkout, and keeps its marker. A later
// process given the host's id, which started at another tick, is not the
// host.
func TestASessionStaysOnItsHostOnceTheWallClockIsSet(t *testing.T) {
	for name, set := range map[string]time.Duration{"forward an hour": time.Hour, "back a day": -24 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			main := filepath.Join(home, "src", "repo")
			first := time.Now()
			tab := bootTable(first, 0, 901, 902)
			for id, pid := range map[string]int{"a": 901, "b": 902} {
				h, ok := tab.HostOf(pid)
				if !ok || h.StartTicks == 0 {
					t.Fatalf("the fixture's reading of %d: %+v", pid, h)
				}
				if err := Note(home, id, main, h, tab); err != nil {
					t.Fatal(err)
				}
			}

			const on = 5 * time.Second
			later := bootTable(first.Add(set+on), on, 901, 902)
			h, _ := later.HostOf(901)
			if s, err := ReadSessionOn(home, h); s != "a" || err != nil {
				t.Fatalf("the session on its host once the wall clock was set: %q, %v", s, err)
			}
			live, err := Live(home, read(later))
			if want := []Session{{ID: "a", Checkout: main}, {ID: "b", Checkout: main}}; err != nil || !slices.Equal(live, want) {
				t.Fatalf("Live = %v (%v), want %v", live, err, want)
			}
			if got, err := sharers(home, main, read(later)); err != nil || !slices.Equal(got, []string{"a", "b"}) {
				t.Fatalf("sharers = %v (%v), want [a b]", got, err)
			}
			for _, id := range []string{"a", "b"} {
				if _, err := os.Stat(abcdhome.Path(home, dirLeaf, id+".json")); err != nil {
					t.Fatalf("a live session's marker was removed: %v", err)
				}
			}

			// The machine restarted, and its next boot gave the host's id to a process
			// at the host's tick: a start on the boot clock names no boot, so the marker
			// is matched by the start time, which tells the two apart.
			restarted := later
			restarted.BootID = nextTestBoot
			if again, _ := restarted.HostOf(901); again.StartTicks != h.StartTicks {
				t.Fatalf("the fixture's next boot starts the process at %d, want the host's %d", again.StartTicks, h.StartTicks)
			} else if s := SessionOn(home, again); s != "" {
				t.Fatalf("a process of the next boot at the host's id and tick reads as session %q", s)
			}

			reused := later
			reused.Procs = slices.Clone(later.Procs)
			// Started a second before this reading, 10004 seconds after boot.
			reused.Procs[0] = machineload.Proc{PID: 901, PPID: 1, Name: "claude", Age: time.Second, StartTicks: 10004 * 100}
			other, _ := reused.HostOf(901)
			if s := SessionOn(home, other); s != "" {
				t.Fatalf("a later process given the host's id reads as session %q", s)
			}
			if got, err := sharers(home, main, read(reused)); err != nil || !slices.Equal(got, []string{"b"}) {
				t.Fatalf("a reused pid must not count: %v (%v)", got, err)
			}
		})
	}
}

// TestSharersReadsNoTableForOneSession: a checkout one session works in is
// never shared, and costs no process-table read.
func TestSharersReadsNoTableForOneSession(t *testing.T) {
	home := t.TempDir()
	tab := table(time.Now(), 501)
	if err := Note(home, "a", "/w", hostOf(tab, 501), tab); err != nil {
		t.Fatal(err)
	}
	got, err := sharers(home, "/w", func() (sessionname.Table, error) {
		t.Fatal("the process table was read for one marker")
		return sessionname.Table{}, nil
	})
	if err != nil || len(got) != 0 {
		t.Errorf("one session shares nothing: %v %v", got, err)
	}
}

// TestNoteReplacesAndForgetRemoves: a session noted twice counts once, where
// it was noted last, and Forget takes it out.
func TestNoteReplacesAndForgetRemoves(t *testing.T) {
	home := t.TempDir()
	tab := table(time.Now(), 301, 302)
	if err := Note(home, "b", "/two", hostOf(tab, 302), tab); err != nil {
		t.Fatal(err)
	}
	if err := Note(home, "a", "/one", hostOf(tab, 301), tab); err != nil {
		t.Fatal(err)
	}
	if err := Note(home, "a", "/two", hostOf(tab, 301), tab); err != nil {
		t.Fatal(err)
	}
	if got, _ := sharers(home, "/two", read(tab)); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("the session must count where it was noted last: %v", got)
	}
	if err := Forget(home, "a"); err != nil {
		t.Fatal(err)
	}
	if got, _ := sharers(home, "/two", read(tab)); len(got) != 0 {
		t.Errorf("with a forgotten, one session is left and nothing is shared: %v", got)
	}
}

// TestNoteRefusesAnUnsafeSessionID: a session id is a file name here, so one
// that could leave the directory is refused.
func TestNoteRefusesAnUnsafeSessionID(t *testing.T) {
	home := t.TempDir()
	h := sessionname.Host{PID: 401, StartUnix: 1}
	for _, id := range []string{"", "..", "../x", "a/b"} {
		if err := Note(home, id, "/w", h, sessionname.Table{}); err == nil {
			t.Errorf("session id %q must be refused", id)
		}
	}
}

// TestMainWorkingTree tells a main working tree (a .git directory) from a
// linked worktree (a .git file).
func TestMainWorkingTree(t *testing.T) {
	main, linked := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: /x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !mainWorkingTree(main) || mainWorkingTree(linked) || mainWorkingTree(t.TempDir()) {
		t.Error("mainWorkingTree must hold only for a .git directory")
	}
}

// TestNoteReplacesAnotherMarkerUnderTheSameHost: one host runs one session at
// a time, so a /clear or a resume whose SessionEnd never ran leaves no second
// marker counting against a person working alone.
func TestNoteReplacesAnotherMarkerUnderTheSameHost(t *testing.T) {
	home := t.TempDir()
	tab := table(time.Now(), 601, 602)
	for _, n := range []struct {
		id  string
		pid int
	}{{"before-clear", 601}, {"other", 602}, {"after-clear", 601}} {
		if err := Note(home, n.id, "/w", hostOf(tab, n.pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	got, err := sharers(home, "/w", read(tab))
	if err != nil || !slices.Equal(got, []string{"after-clear", "other"}) {
		t.Errorf("sharers = %v (%v), want [after-clear other]", got, err)
	}
	if _, err := os.Stat(abcdhome.Path(home, dirLeaf, "before-clear.json")); !os.IsNotExist(err) {
		t.Errorf("the replaced session's marker must be gone: %v", err)
	}
}

// TestNotePrunesEndedSessionsEverywhere: markers outside any shared checkout
// are pruned too, so the folder does not grow with every crashed session.
func TestNotePrunesEndedSessionsEverywhere(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	old := table(now, 701)
	if err := Note(home, "crashed", "/elsewhere", hostOf(old, 701), old); err != nil {
		t.Fatal(err)
	}
	cur := table(now, 702)
	if err := Note(home, "new", "/w", hostOf(cur, 702), cur); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abcdhome.Path(home, dirLeaf, "crashed.json")); !os.IsNotExist(err) {
		t.Errorf("an ended session's marker must be pruned at the next note: %v", err)
	}
}

// TestSharersSkipsAMarkerAnotherAccountCanWrite: a marker writable by others
// is not necessarily this account's, and is not counted.
func TestSharersSkipsAMarkerAnotherAccountCanWrite(t *testing.T) {
	home := t.TempDir()
	tab := table(time.Now(), 801, 802)
	for id, pid := range map[string]int{"a": 801, "b": 802} {
		if err := Note(home, id, "/w", hostOf(tab, pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(abcdhome.Path(home, dirLeaf, "b.json"), 0o666); err != nil {
		t.Fatal(err)
	}
	got, err := sharers(home, "/w", read(tab))
	if err != nil || len(got) != 0 {
		t.Errorf("a world-writable marker must not count: %v %v", got, err)
	}
}

// TestCheckRefusesOnlyASharedMainWorkingTree: the one judgement every writer
// makes. A main tree two live sessions share is refused; the same markers
// naming a linked worktree are not.
func TestCheckRefusesOnlyASharedMainWorkingTree(t *testing.T) {
	home := t.TempDir()
	main, linked := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: /x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tab4 := table(time.Now(), 901, 902, 903, 904)
	for _, n := range []struct {
		id    string
		where string
		pid   int
	}{{"m1", main, 901}, {"m2", main, 902}, {"l1", linked, 903}, {"l2", linked, 904}} {
		if err := Note(home, n.id, n.where, hostOf(tab4, n.pid), tab4); err != nil {
			t.Fatal(err)
		}
	}
	var shared *SharedError
	if err := Check(home, main, read(tab4)); !errors.As(err, &shared) || shared.Sessions != 2 {
		t.Errorf("a main tree two live sessions share must be refused; got %v", err)
	}
	if err := Check(home, linked, read(tab4)); err != nil {
		t.Errorf("a linked worktree must never be refused; got %v", err)
	}
}

// TestTreeOfWalksUpToTheNearestGit: a file's working tree is found by
// walking up to the nearest .git, directory or file, with no git
// subprocess, so the file tools' hook stays cheap. A file not yet written,
// in a folder not yet made, still names the tree it would land in; a path
// in no checkout names none.
func TestTreeOfWalksUpToTheNearestGit(t *testing.T) {
	// The temporary folder may sit behind a link (/var on macOS), which the
	// walk resolves, so the expected roots are spelt resolved.
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(base, "main")
	linked := filepath.Join(base, "linked")
	for _, d := range []string{filepath.Join(main, ".git"), filepath.Join(main, "a", "b"), linked, filepath.Join(base, "loose")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, want string
		ok         bool
	}{
		{filepath.Join(main, "a", "b", "file.go"), main, true},
		{filepath.Join(main, "new", "deeper", "file.md"), main, true},
		{filepath.Join(main, ".git", "config"), main, true},
		{filepath.Join(linked, "file.go"), linked, true},
		{filepath.Join(base, "loose", "file.go"), "", false},
	} {
		got, ok := treeOf(tc.path)
		if ok != tc.ok || got != tc.want {
			t.Errorf("treeOf(%s) = %q, %v; want %q, %v", tc.path, got, ok, tc.want, tc.ok)
		}
	}
}

// TestCheckPathJudgesTheTreeAFileLandsIn: CheckPath is Check on the working
// tree a file would be written into (iss-2610280051498465): refused in a
// main checkout two live sessions share, not in a linked worktree of it, and
// not outside any checkout.
func TestCheckPathJudgesTheTreeAFileLandsIn(t *testing.T) {
	home := t.TempDir()
	base := t.TempDir()
	main := filepath.Join(base, "main")
	linked := filepath.Join(base, "linked")
	for _, d := range []string{filepath.Join(main, ".git"), linked} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	tab := table(now, 101, 102)
	for id, pid := range map[string]int{"s1": 101, "s2": 102} {
		if err := Note(home, id, main, hostOf(tab, pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	var shared *SharedError
	if err := CheckPath(home, filepath.Join(main, "x", "f.go"), read(tab)); !errors.As(err, &shared) || shared.Sessions != 2 {
		t.Errorf("a file in a shared main checkout: want a SharedError for 2 sessions, got %v", err)
	}
	if err := CheckPath(home, filepath.Join(linked, "f.go"), read(tab)); err != nil {
		t.Errorf("a file in a linked worktree must not be refused: %v", err)
	}
	if err := CheckPath(home, filepath.Join(base, "f.go"), read(tab)); err != nil {
		t.Errorf("a file in no checkout must not be refused: %v", err)
	}
	// The local tier is ignored and kept for this checkout alone, so a file
	// written there lands in no peer's index; the SCRATCH rule sends a linked
	// worktree's handovers and helper scripts there.
	for _, rel := range []string{".abcd/.work.local/scratch/handover.md", ".abcd/.work.local/new/deeper/x.sh"} {
		if err := CheckPath(home, filepath.Join(main, filepath.FromSlash(rel)), read(tab)); err != nil {
			t.Errorf("a file in the shared checkout's local tier (%s) must not be refused: %v", rel, err)
		}
	}
	if err := CheckPath(home, filepath.Join(main, ".abcd", "work", "x.md"), read(tab)); !errors.As(err, &shared) {
		t.Errorf("a file in the shared checkout's committed tier must still be refused, got %v", err)
	}
}

// TestCheckPathJudgesWhereAWriteLandsNotHowItIsSpelt: the local tier's
// exemption and the tree a file lands in are judged by where the write lands,
// never by the path's spelling. A ".." after a symlink is resolved as the
// kernel resolves it, a symlink whose target is not yet made by where writing
// through it creates the file, a nested or differently cased tier is not the
// main checkout's tier, and a checkout root spelt in another case on a
// case-insensitive filesystem is the same checkout.
func TestCheckPathJudgesWhereAWriteLandsNotHowItIsSpelt(t *testing.T) {
	home := t.TempDir()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(base, "main")
	linked := filepath.Join(base, "linked")
	tier := filepath.Join(main, ".abcd", ".work.local")
	for _, d := range []string{filepath.Join(main, ".git"), filepath.Join(main, "internal"), tier, linked} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{
		filepath.Join(tier, "into"):     filepath.Join(main, "internal"),
		filepath.Join(tier, "dangling"): filepath.Join(main, "internal", "new.go"),
		filepath.Join(tier, "rel"):      "../../internal",
		filepath.Join(tier, "out"):      outside,
		filepath.Join(tier, "loop1"):    filepath.Join(tier, "loop2"),
		filepath.Join(tier, "loop2"):    filepath.Join(tier, "loop1"),
		filepath.Join(main, "loop1"):    filepath.Join(main, "loop2"),
		filepath.Join(main, "loop2"):    filepath.Join(main, "loop1"),
		filepath.Join(main, "out"):      outside,
		filepath.Join(linked, "into"):   filepath.Join(main, "internal"),
		filepath.Join(linked, "main"):   main,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	tab := table(now, 101, 102)
	for id, pid := range map[string]int{"s1": 101, "s2": 102} {
		if err := Note(home, id, main, hostOf(tab, pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(filepath.Separator)
	denied := []string{
		tier + sep + ".." + sep + ".." + sep + "internal" + sep + "x.go",
		tier + sep + "into" + sep + "x.go",
		tier + sep + "into" + sep + ".." + sep + "x.go",
		tier + sep + "rel" + sep + "x.go",
		tier + sep + "dangling",
		linked + sep + "into" + sep + ".." + sep + "x.go",
		main + sep + ".abcd" + sep + ".WORK.LOCAL" + sep + "x.md",
		main + sep + "sub" + sep + ".abcd" + sep + ".work.local" + sep + "x.md",
		linked + sep + "main" + sep + "x.go",
		main + sep + "loop1" + sep + "x.go", // a loop the walk gives up on still names this tree
	}
	if other := filepath.Join(base, "MAIN"); other != main {
		if fi, err := os.Stat(other); err == nil && fi.IsDir() {
			denied = append(denied, other+sep+"x.go") // a case-insensitive filesystem
		}
	}
	for _, p := range denied {
		var shared *SharedError
		if err := CheckPath(home, p, read(tab)); !errors.As(err, &shared) {
			t.Errorf("CheckPath(%s): the write lands in the shared checkout's tree, want a SharedError, got %v", p, err)
		}
	}
	for _, p := range []string{
		tier + sep + "scratch" + sep + "x.md",
		tier + sep + "a" + sep + ".." + sep + "b.md",
		tier + sep + "loop1" + sep + "x.md", // the kernel refuses it (too many links); it lands nowhere else
		tier + sep + "out" + sep + "x.go",
		main + sep + "out" + sep + "x.go",
	} {
		if err := CheckPath(home, p, read(tab)); err != nil {
			t.Errorf("CheckPath(%s): the write lands in the local tier or in no checkout, want nil, got %v", p, err)
		}
	}
}

// TestReadingASessionTellsNoneFromUnreadable: no marker says none; markers that cannot be
// read say so to the caller that asks, and read as none to the one that does not.
func TestReadingASessionTellsNoneFromUnreadable(t *testing.T) {
	host := sessionname.Host{PID: 500, StartUnix: 1}
	if s, err := ReadSessionOn(t.TempDir(), host); s != "" || err != nil {
		t.Fatalf("no folder: %q, %v", s, err)
	}
	home := t.TempDir()
	p := abcdhome.Path(home, dirLeaf)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := ReadSessionOn(home, host)
	if s != "" || err == nil || !strings.Contains(err.Error(), abcdhome.Display(dirLeaf)) {
		t.Fatalf("a folder that cannot be read: %q, %v", s, err)
	}
	if s := SessionOn(home, host); s != "" {
		t.Fatalf("SessionOn over it: %q", s)
	}
}

// TestACountedReadingNamesTheMarkersItPassedOver: in a folder that lists, a marker that
// does not parse, one another account can write and one that is no regular file are each
// counted as passed over, beside the session a readable marker names, and the first of
// their names in byte order is given, cleaned; ReadSessionOn over the same folder still
// answers as before, and a folder holding only readable markers counts and names none.
func TestACountedReadingNamesTheMarkersItPassedOver(t *testing.T) {
	home := t.TempDir()
	tab := table(time.Now(), 801, 802)
	for id, pid := range map[string]int{"a": 801, "b": 802} {
		if err := Note(home, id, "/w", hostOf(tab, pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	if s, passed, err := ReadSessionOnCounted(home, hostOf(tab, 801)); s != "a" || passed != (PassedOver{}) || err != nil {
		t.Fatalf("readable markers only: %q, %+v, %v", s, passed, err)
	}
	if err := os.WriteFile(abcdhome.Path(home, dirLeaf, "c.json"), []byte("not a marker\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, passed, err := ReadSessionOnCounted(home, hostOf(tab, 801)); s != "a" || passed != (PassedOver{Count: 1, First: "c.json"}) || err != nil {
		t.Fatalf("one marker that does not parse: %q, %+v, %v", s, passed, err)
	}
	if err := os.Chmod(abcdhome.Path(home, dirLeaf, "b.json"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(abcdhome.Path(home, dirLeaf, "d.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abcdhome.Path(home, dirLeaf, "notes.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, passed, err := ReadSessionOnCounted(home, hostOf(tab, 802))
	if s != "" || passed != (PassedOver{Count: 3, First: "b.json"}) || err != nil {
		t.Fatalf("three passed over, the host's own among them: %q, %+v, %v", s, passed, err)
	}
	if s, err := ReadSessionOn(home, hostOf(tab, 802)); s != "" || err != nil {
		t.Fatalf("ReadSessionOn over the same folder: %q, %v", s, err)
	}
	// A name carrying an escape sequence is given cleaned.
	if err := os.WriteFile(abcdhome.Path(home, dirLeaf, "a\x1b[31m.json"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, passed, err := ReadSessionOnCounted(home, hostOf(tab, 802)); err != nil || passed.Count != 4 || strings.ContainsRune(passed.First, 0x1b) || !strings.HasPrefix(passed.First, "a") {
		t.Fatalf("a name with an escape sequence: %+v, %v", passed, err)
	}
}

// TestLiveNamesRunningSessionsAndWritesNothing: Live names each session whose
// host still runs, with the checkout it started in, sorted by id; a session
// whose host has ended is left out but keeps its marker (pruning is Note's);
// with no marker at all the table is never read, and no folder is none.
func TestLiveNamesRunningSessionsAndWritesNothing(t *testing.T) {
	home := t.TempDir()
	never := func() (sessionname.Table, error) {
		t.Fatal("the process table was read with no marker to judge")
		return sessionname.Table{}, nil
	}
	if got, err := Live(home, never); got != nil || err != nil {
		t.Fatalf("no folder: %v, %v", got, err)
	}
	now := time.Now()
	tab := table(now, 301, 302, 303)
	main := filepath.Join(home, "src", "repo")
	wt := filepath.Join(home, "wt", "lane")
	for _, n := range []struct {
		id, where string
		pid       int
	}{{"zed", main, 301}, {"amy", wt, 302}, {"gone", main, 303}} {
		if err := Note(home, n.id, n.where, hostOf(tab, n.pid), tab); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Live(home, read(table(now, 301, 302)))
	if err != nil {
		t.Fatal(err)
	}
	want := []Session{{ID: "amy", Checkout: wt}, {ID: "zed", Checkout: main}}
	if !slices.Equal(got, want) {
		t.Fatalf("Live = %v, want %v", got, want)
	}
	if _, err := os.Stat(abcdhome.Path(home, dirLeaf, "gone.json")); err != nil {
		t.Fatalf("Live writes nothing, so an ended session's marker stays for Note to prune: %v", err)
	}
	if _, err := Live(home, func() (sessionname.Table, error) { return sessionname.Table{}, errors.New("no ps") }); err == nil {
		t.Fatal("a table that cannot be read must be an error, never read as no live session")
	}
}

// TestCheckAgentRefusesOnlyAnAgentInAMainWorkingTree (iss-2612111035265445):
// an agent's session is refused a main working tree with no session counted at
// all, a person's own use (no marker) is not, and a linked worktree is never
// refused; the refusal names the worktree command, abcd's own script in a
// source checkout of abcd.
func TestCheckAgentRefusesOnlyAnAgentInAMainWorkingTree(t *testing.T) {
	main, linked := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var agent *AgentError
	if err := CheckAgent(main, "CLAUDECODE"); !errors.As(err, &agent) ||
		!strings.Contains(err.Error(), "CLAUDECODE is set") || !strings.Contains(err.Error(), "`abcd ahoy worktree add <name>`") {
		t.Errorf("an agent in a main working tree: want the refusal naming the marker and the command, got %v", err)
	}
	if err := CheckAgent(main, ""); err != nil {
		t.Errorf("a person's own use must not be refused: %v", err)
	}
	if err := CheckAgent(linked, "CLAUDECODE"); err != nil {
		t.Errorf("a linked worktree must not be refused: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(main, "cmd", "abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(main, "cmd", "abcd", "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(main, "AI_AGENT"); err == nil || !strings.Contains(err.Error(), "`scripts/abcd.sh ahoy worktree add <name>`") {
		t.Errorf("in a source checkout of abcd the refusal must name its script: %v", err)
	}
}

// TestCheckRecordPathJudgesTheRecordFamiliesInAMainWorkingTree: a path under a
// record family's folder in a main working tree is refused, spelt in any case
// and through a "..", while another file there, the local tier and a record
// in a linked worktree are not.
func TestCheckRecordPathJudgesTheRecordFamiliesInAMainWorkingTree(t *testing.T) {
	main, linked := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(main, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(main, ".abcd", "work", "issues", "open"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(main, ".abcd", "work", "issues", "open", "iss-1-x.md"),
		filepath.Join(main, ".abcd", "work", "decisions", "dcn-1-x.md"),
		filepath.Join(main, ".abcd", "development", "intents", "drafts", "itd-1-x.md"),
		filepath.Join(main, ".abcd", "development", "specs", "open", "spc-1-x.md"),
		filepath.Join(main, ".abcd", "development", "decisions", "adrs", "1-x.md"),
		filepath.Join(main, ".ABCD", "Work", "Issues", "open", "iss-2-x.md"),
		filepath.Join(main, "docs", "..", ".abcd", "work", "issues", "iss-3-x.md"),
		// A long s (U+017F) folds to s, and a Kelvin sign (U+212A) to k: a
		// case-insensitive volume opens the family folder by either spelling.
		filepath.Join(main, ".abcd", "work", "i\u017f\u017fues", "open", "iss-4-x.md"),
		filepath.Join(main, ".abcd", "wor\u212a", "issues", "open", "iss-5-x.md"),
		filepath.Join(main, ".abcd", "wor\u212a", "decisions", "dcn-2-x.md"),
	} {
		var agent *AgentError
		if err := CheckRecordPath(p); !errors.As(err, &agent) || agent.Record == "" {
			t.Errorf("%s: want the record refusal, got %v", p, err)
		}
	}
	for _, p := range []string{
		filepath.Join(main, "README.md"),
		filepath.Join(main, ".abcd", "work", "CONTEXT.md"),
		filepath.Join(main, ".abcd", ".work.local", "scratch", "iss-1.md"),
		filepath.Join(main, ".abcd", "work", "issues-old", "x.md"),
		filepath.Join(linked, ".abcd", "work", "issues", "open", "iss-1-x.md"),
		filepath.Join(t.TempDir(), ".abcd", "work", "issues", "open", "iss-1-x.md"),
		filepath.Join(".abcd", "work", "issues", "open", "iss-1-x.md"),
	} {
		if err := CheckRecordPath(p); err != nil {
			t.Errorf("%s: want no refusal, got %v", p, err)
		}
	}
}

// TestALabSnapshotIsNotAPersonsMainCheckout (dcn-2612111810220872): a lab's
// snapshot is a standalone clone under the lab store, so it has a .git
// directory, but it is no person's checkout: an agent probing a pinned build
// there is neither refused a record verb nor a record's path.
func TestALabSnapshotIsNotAPersonsMainCheckout(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	snap := abcdhome.Path(home, "lab", strings.Repeat("a", 40), "lab-1", "snapshot")
	if err := os.MkdirAll(filepath.Join(snap, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(snap, "CLAUDECODE"); err != nil {
		t.Errorf("an agent in a lab's snapshot must not be refused: %v", err)
	}
	if err := CheckRecordPath(filepath.Join(snap, ".abcd", "work", "issues", "open", "iss-1-x.md")); err != nil {
		t.Errorf("a record in a lab's snapshot must not be refused: %v", err)
	}
	// The same layout outside the lab store is a person's main checkout.
	other := filepath.Join(home, "projects", "app")
	if err := os.MkdirAll(filepath.Join(other, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(other, "CLAUDECODE"); err == nil {
		t.Error("a main checkout outside the lab store must be refused to an agent")
	}
	// Nor is the lab store's own folder, or a sibling spelt to look like it,
	// taken for a snapshot.
	sibling := abcdhome.Path(home, "lab-other", "app")
	if err := os.MkdirAll(filepath.Join(sibling, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(sibling, "CLAUDECODE"); err == nil {
		t.Error("a folder beside the lab store must not be taken for a snapshot")
	}
}
