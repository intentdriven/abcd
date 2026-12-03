package machineload

import (
	"encoding/binary"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"
)

// TestParseLoadavgSysctlBytes reads the 23-byte form syscall.Sysctl returns for
// vm.loadavg (one trailing NUL stripped from the 24-byte struct): three
// fixed-point averages, padding, and the scale.
func TestParseLoadavgSysctlBytes(t *testing.T) {
	full := make([]byte, 24)
	binary.LittleEndian.PutUint32(full[0:], 28242) // 13.79 * 2048
	binary.LittleEndian.PutUint32(full[4:], 37683) // 18.40 * 2048
	binary.LittleEndian.PutUint32(full[8:], 38502) // 18.80 * 2048
	binary.LittleEndian.PutUint64(full[16:], 2048) // the scale, high bytes zero
	stripped := full[:23]                          // syscall.Sysctl drops the trailing NUL

	for name, raw := range map[string][]byte{"stripped": stripped, "full": full} {
		l1, l5, l15, err := parseLoadavgSysctl(raw)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		near := func(got, want float64) bool { return got > want-0.005 && got < want+0.005 }
		if !near(l1, 13.79) || !near(l5, 18.40) || !near(l15, 18.80) {
			t.Fatalf("%s: loads = %v %v %v, want 13.79 18.40 18.80", name, l1, l5, l15)
		}
	}
	if _, _, _, err := parseLoadavgSysctl(full[:12]); err == nil {
		t.Fatal("a 12-byte value parsed as a loadavg struct")
	}
	zeroScale := make([]byte, 24)
	if _, _, _, err := parseLoadavgSysctl(zeroScale); err == nil {
		t.Fatal("a zero scale parsed")
	}
}

// TestParseDarwinPS reads a macOS ps listing: names with spaces, full paths
// reduced to base names, etime with days, and CPU time with minutes past 59.
func TestParseDarwinPS(t *testing.T) {
	out := []byte(`    1     0     1     0 13:43:52  17:56.08 /sbin/launchd
  151 99661 99661   501 13:34:43   1:57.36 /Applications/Some Browser.app/Contents/MacOS/Some Browser Helper
41233     1 41230   501 2-07:00:00 3288:00.00 yes
  900   899   900   502    05:03   114:03.49 zsh
  901   899   900   502  1-00:00:00 1-02:03:04.50 /usr/bin/burner
`)
	procs, err := parseDarwinPS(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(procs) != 5 {
		t.Fatalf("%d processes, want 5", len(procs))
	}
	want := []Proc{
		{PID: 1, PPID: 0, PGID: 1, UID: 0, Age: 13*time.Hour + 43*time.Minute + 52*time.Second, CPU: 17*time.Minute + 56*time.Second + 80*time.Millisecond, Name: "launchd"},
		{PID: 151, PPID: 99661, PGID: 99661, UID: 501, Age: 13*time.Hour + 34*time.Minute + 43*time.Second, CPU: time.Minute + 57*time.Second + 360*time.Millisecond, Name: "Some Browser Helper"},
		{PID: 41233, PPID: 1, PGID: 41230, UID: 501, Age: 55 * time.Hour, CPU: 3288 * time.Minute, Name: "yes"},
		{PID: 900, PPID: 899, PGID: 900, UID: 502, Age: 5*time.Minute + 3*time.Second, CPU: 114*time.Minute + 3*time.Second + 490*time.Millisecond, Name: "zsh"},
		{PID: 901, PPID: 899, PGID: 900, UID: 502, Age: 24 * time.Hour, CPU: 26*time.Hour + 3*time.Minute + 4*time.Second + 500*time.Millisecond, Name: "burner"},
	}
	for i, w := range want {
		g := procs[i]
		// Fractions pass through a float; a millisecond is well inside what matters.
		if d := g.CPU - w.CPU; d > time.Millisecond || d < -time.Millisecond {
			t.Errorf("proc %d CPU = %v, want %v", w.PID, g.CPU, w.CPU)
		}
		g.CPU = w.CPU
		if g != w {
			t.Errorf("proc %d = %+v, want %+v", w.PID, g, w)
		}
	}
	for _, bad := range []string{"1 0 1 0 00:01\n", "x 0 1 0 00:01 0:00.00 a\n", "1 0 1 0 bad 0:00.00 a\n"} {
		if _, err := parseDarwinPS([]byte(bad)); err == nil {
			t.Errorf("parsed a malformed line %q", bad)
		}
	}
}

// TestParseOnlineRange counts the cores in /sys/devices/system/cpu/online.
func TestParseOnlineRange(t *testing.T) {
	for in, want := range map[string]int{"0\n": 1, "0-3\n": 4, "0-3,8-11\n": 8, "0,2,4-5": 4} {
		got, err := parseOnlineRange([]byte(in))
		if err != nil || got != want {
			t.Errorf("parseOnlineRange(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "a-b", "3-1", "-1"} {
		if _, err := parseOnlineRange([]byte(bad)); err == nil {
			t.Errorf("parseOnlineRange(%q) accepted", bad)
		}
	}
}

// linuxStat builds a /proc/<pid>/stat line: comm, then state, ppid, pgrp, and
// zeros up to utime (14), stime (15) and starttime (22).
func linuxStat(pid, comm, state string, ppid, pgrp, utime, stime, start int) string {
	f := []string{pid, "(" + comm + ")", state, strconv.Itoa(ppid), strconv.Itoa(pgrp)}
	for i := 6; i <= 13; i++ {
		f = append(f, "0")
	}
	f = append(f, strconv.Itoa(utime), strconv.Itoa(stime))
	for i := 16; i <= 21; i++ {
		f = append(f, "0")
	}
	f = append(f, strconv.Itoa(start), "0", "0")
	return strings.Join(f, " ") + "\n"
}

// TestParseLinuxProc reads a /proc tree: a comm holding `) (`, a zombie, a
// process that vanished between the listing and the read, the Uid line, and
// AT_CLKTCK from auxv.
func TestParseLinuxProc(t *testing.T) {
	auxv := make([]byte, 48)
	binary.LittleEndian.PutUint64(auxv[0:], 6) // AT_PAGESZ
	binary.LittleEndian.PutUint64(auxv[8:], 4096)
	binary.LittleEndian.PutUint64(auxv[16:], atClkTck)
	binary.LittleEndian.PutUint64(auxv[24:], 250)
	// AT_NULL terminates.
	proc := fstest.MapFS{
		"loadavg":    {Data: []byte("1.50 2.25 3.00 2/345 6789\n")},
		"uptime":     {Data: []byte("10000.00 50000.00\n")},
		"self/auxv":  {Data: auxv},
		"self/stat":  {Data: []byte("not a pid directory")},
		"100/stat":   {Data: []byte(linuxStat("100", "weird) (name", "R", 1, 100, 250*600, 250*300, 250*1000))},
		"100/status": {Data: []byte("Name:\tweird\nUid:\t1000\t1001\t1000\t1000\n")},
		"200/stat":   {Data: []byte(linuxStat("200", "gone", "Z", 1, 200, 0, 0, 0))},
		"200/status": {Data: []byte("Uid:\t0\t0\t0\t0\n")},
		"300/stat":   {Data: []byte(linuxStat("300", "vanished", "S", 1, 300, 0, 0, 0))},
		// 300/status is missing: the process exited between the two reads.
		"sys/stat": {Data: []byte("not numeric")},
	}
	cpu := fstest.MapFS{"online": {Data: []byte("0-3,8-11\n")}}

	snap, err := readProcFS(proc, cpu, 8, binary.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	if !snap.HasLoad || snap.Load1 != 1.5 || snap.Load5 != 2.25 || snap.Load15 != 3 {
		t.Fatalf("loads = %+v", snap)
	}
	if snap.Cores != 8 {
		t.Fatalf("cores = %d, want 8", snap.Cores)
	}
	if !snap.HasProcs || len(snap.Procs) != 1 {
		t.Fatalf("procs = %+v, want only pid 100", snap.Procs)
	}
	p := snap.Procs[0]
	want := Proc{PID: 100, PPID: 1, PGID: 100, UID: 1001, Age: 9000 * time.Second, StartTicks: 250 * 1000, CPU: 900 * time.Second, Name: "weird) (name"}
	if p != want {
		t.Fatalf("proc = %+v, want %+v", p, want)
	}

	// Without an AT_CLKTCK entry the rate is 100.
	delete(proc, "self/auxv")
	proc["100/stat"] = &fstest.MapFile{Data: []byte(linuxStat("100", "n", "R", 1, 100, 100, 0, 100*500))}
	snap, err = readProcFS(proc, cpu, 8, binary.LittleEndian)
	if err != nil || len(snap.Procs) != 1 || snap.Procs[0].Age != 9500*time.Second || snap.Procs[0].CPU != time.Second {
		t.Fatalf("default clock rate: %+v, %v", snap.Procs, err)
	}

	// A process table that cannot be read still reports the load.
	delete(proc, "uptime")
	snap, err = readProcFS(proc, cpu, 8, binary.LittleEndian)
	if err == nil || !snap.HasLoad || snap.HasProcs {
		t.Fatalf("unreadable table: %+v, %v", snap, err)
	}
}

// failingFS is an fs.FS in which opening each named file fails with the error given.
type failingFS struct {
	fs.FS
	fail map[string]error
}

func (f failingFS) Open(name string) (fs.File, error) {
	if err, ok := f.fail[name]; ok {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return f.FS.Open(name)
}

// linuxProcTree is a /proc of three running processes, 100, 200 and 300.
func linuxProcTree() fstest.MapFS {
	tree := fstest.MapFS{
		"loadavg": {Data: []byte("1.50 2.25 3.00 2/345 6789\n")},
		"uptime":  {Data: []byte("10000.00 50000.00\n")},
	}
	for _, pid := range []string{"100", "200", "300"} {
		n, _ := strconv.Atoi(pid)
		tree[pid+"/stat"] = &fstest.MapFile{Data: []byte(linuxStat(pid, "host", "S", 1, n, 0, 0, 100*4000))}
		tree[pid+"/status"] = &fstest.MapFile{Data: []byte("Uid:\t1000\t1000\t1000\t1000\n")}
	}
	return tree
}

// TestALinuxProcessThatEndedIsLeftOutOfTheTable: a process listed in /proc whose stat or
// status is gone by the time it is read (not found), or whose open file the kernel no
// longer holds a process for (no such process), exited between the listing and the read.
// It is left out, and the table is read.
func TestALinuxProcessThatEndedIsLeftOutOfTheTable(t *testing.T) {
	cpu := fstest.MapFS{"online": {Data: []byte("0-3\n")}}
	for name, tc := range map[string]struct {
		fail map[string]error
		want []int
	}{
		"its stat is not found":       {map[string]error{"200/stat": fs.ErrNotExist}, []int{100, 300}},
		"its status is not found":     {map[string]error{"200/status": syscall.ENOENT}, []int{100, 300}},
		"its stat names no process":   {map[string]error{"200/stat": syscall.ESRCH}, []int{100, 300}},
		"its status names no process": {map[string]error{"200/status": syscall.ESRCH}, []int{100, 300}},
		"two ended":                   {map[string]error{"200/stat": syscall.ESRCH, "300/status": fs.ErrNotExist}, []int{100}},
	} {
		t.Run(name, func(t *testing.T) {
			snap, err := readProcFS(failingFS{linuxProcTree(), tc.fail}, cpu, 8, binary.LittleEndian)
			if err != nil || !snap.HasProcs {
				t.Fatalf("the table: %+v, %v", snap, err)
			}
			var got []int
			for _, p := range snap.Procs {
				got = append(got, p.PID)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the table holds %v, want %v", got, tc.want)
			}
		})
	}
}

// TestALinuxProcessThisAccountMayNotReadIsLeftOutOfTheTable: a /proc mounted hidepid=1
// lists every other account's process and refuses its stat and status (operation not
// permitted, or permission denied). Such a process is another account's, so none this
// account's table is asked about: it is left out, as one that ended is, and the table is
// read with the processes this account can read.
func TestALinuxProcessThisAccountMayNotReadIsLeftOutOfTheTable(t *testing.T) {
	cpu := fstest.MapFS{"online": {Data: []byte("0-3\n")}}
	for name, tc := range map[string]struct {
		fail map[string]error
		want []int
	}{
		"its stat is not permitted":        {map[string]error{"200/stat": syscall.EPERM}, []int{100, 300}},
		"its stat is denied":               {map[string]error{"200/stat": syscall.EACCES}, []int{100, 300}},
		"its status is not permitted":      {map[string]error{"200/status": syscall.EPERM}, []int{100, 300}},
		"its status is denied":             {map[string]error{"200/status": syscall.EACCES}, []int{100, 300}},
		"the last listed is not permitted": {map[string]error{"300/stat": fs.ErrPermission}, []int{100, 200}},
		"every other account's is refused": {map[string]error{"100/stat": syscall.EPERM, "300/stat": syscall.EPERM, "300/status": syscall.EPERM}, []int{200}},
	} {
		t.Run(name, func(t *testing.T) {
			snap, err := readProcFS(failingFS{linuxProcTree(), tc.fail}, cpu, 8, binary.LittleEndian)
			if err != nil || !snap.HasProcs {
				t.Fatalf("the table was not read past a process this account may not read: %+v, %v", snap, err)
			}
			var got []int
			for _, p := range snap.Procs {
				got = append(got, p.PID)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the table holds %v, want %v", got, tc.want)
			}
		})
	}
}

// TestAFailedReadStillFailsTheTableBesideAProcessNotPermitted: leaving out a process this
// account may not read leaves every other failure as it was. A process listed after one,
// whose stat or status fails to read for another reason or does not parse, is not known
// to have ended and is not known to be another account's, so the read of the table
// fails and names that file.
func TestAFailedReadStillFailsTheTableBesideAProcessNotPermitted(t *testing.T) {
	cpu := fstest.MapFS{"online": {Data: []byte("0-3\n")}}
	for name, tc := range map[string]struct {
		fail    map[string]error
		replace map[string]string
		names   string
	}{
		"its stat fails to read":      {fail: map[string]error{"200/stat": syscall.EPERM, "300/stat": syscall.EIO}, names: "/proc/300/stat"},
		"its status fails to read":    {fail: map[string]error{"200/status": syscall.EACCES, "300/status": syscall.EIO}, names: "/proc/300/status"},
		"no more files can be opened": {fail: map[string]error{"100/stat": syscall.EPERM, "200/stat": syscall.EMFILE}, names: "/proc/200/stat"},
		"its stat does not parse":     {fail: map[string]error{"200/stat": syscall.EPERM}, replace: map[string]string{"300/stat": "300 host S 1 300\n"}, names: "/proc/300/stat"},
	} {
		t.Run(name, func(t *testing.T) {
			tree := linuxProcTree()
			for file, data := range tc.replace {
				tree[file] = &fstest.MapFile{Data: []byte(data)}
			}
			snap, err := readProcFS(failingFS{tree, tc.fail}, cpu, 8, binary.LittleEndian)
			if err == nil || snap.HasProcs || len(snap.Procs) != 0 {
				t.Fatalf("the table was read without a process that failed to read: %+v, %v", snap.Procs, err)
			}
			if !snap.HasLoad || snap.Load1 != 1.5 {
				t.Fatalf("the load was not reported beside the failure: %+v", snap)
			}
			for _, want := range []string{"could not read the process table", tc.names} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("the error %q lacks %q", err, want)
				}
			}
		})
	}
}

// TestALinuxProcessThatCannotBeReadFailsTheTable: a process listed in /proc whose stat or
// status cannot be read, for any reason but its having ended or this account not being
// permitted to read it, or does not parse, is not known to have ended. A table that left
// it out would say a running process was gone, so the read of the table fails, naming
// the file, and still reports the load.
func TestALinuxProcessThatCannotBeReadFailsTheTable(t *testing.T) {
	cpu := fstest.MapFS{"online": {Data: []byte("0-3\n")}}
	short := "200 (host) S 1 200\n"
	for name, tc := range map[string]struct {
		fail    map[string]error
		replace map[string]string
		names   string
	}{
		"its stat fails to read":         {fail: map[string]error{"200/stat": syscall.EIO}, names: "/proc/200/stat"},
		"no more files can be opened":    {fail: map[string]error{"200/status": syscall.EMFILE}, names: "/proc/200/status"},
		"its stat has no name":           {replace: map[string]string{"200/stat": "200 host S 1 200\n"}, names: "/proc/200/stat"},
		"its stat is cut short":          {replace: map[string]string{"200/stat": short}, names: "/proc/200/stat"},
		"its stat holds no start":        {replace: map[string]string{"200/stat": strings.Replace(linuxStat("200", "host", "S", 1, 200, 0, 0, 77777), "77777", "soon", 1)}, names: "/proc/200/stat"},
		"its status names no account":    {replace: map[string]string{"200/status": "Name:\thost\n"}, names: "/proc/200/status"},
		"its status is empty":            {replace: map[string]string{"200/status": ""}, names: "/proc/200/status"},
		"the last listed cannot be read": {fail: map[string]error{"300/stat": syscall.EIO}, names: "/proc/300/stat"},
	} {
		t.Run(name, func(t *testing.T) {
			tree := linuxProcTree()
			for file, data := range tc.replace {
				tree[file] = &fstest.MapFile{Data: []byte(data)}
			}
			snap, err := readProcFS(failingFS{tree, tc.fail}, cpu, 8, binary.LittleEndian)
			if err == nil {
				t.Fatalf("the table was read without the process: %+v", snap.Procs)
			}
			if snap.HasProcs || len(snap.Procs) != 0 {
				t.Fatalf("a failed read gave a table: %+v", snap.Procs)
			}
			if !snap.HasLoad || snap.Load1 != 1.5 {
				t.Fatalf("the load was not reported beside the failure: %+v", snap)
			}
			for _, want := range []string{"could not read the process table", tc.names} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("the error %q lacks %q", err, want)
				}
			}
		})
	}
}

// TestALinuxProcessKeepsItsStartAcrossReadings: a process's start is read from its stat
// line in ticks of the boot clock, and is the same at every read of it, where its age
// grows with the uptime. A later process given the same id starts at another tick. The
// macOS reader has no such reading, and gives none.
func TestALinuxProcessKeepsItsStartAcrossReadings(t *testing.T) {
	cpu := fstest.MapFS{"online": {Data: []byte("0-3\n")}}
	read := func(uptime string, start int) Proc {
		t.Helper()
		proc := fstest.MapFS{
			"loadavg":     {Data: []byte("1.50 2.25 3.00 2/345 6789\n")},
			"uptime":      {Data: []byte(uptime + " 50000.00\n")},
			"4100/stat":   {Data: []byte(linuxStat("4100", "host", "S", 1, 4100, 0, 0, start))},
			"4100/status": {Data: []byte("Uid:\t1000\t1000\t1000\t1000\n")},
		}
		snap, err := readProcFS(proc, cpu, 8, binary.LittleEndian)
		if err != nil || len(snap.Procs) != 1 {
			t.Fatalf("the reading at uptime %s: %+v, %v", uptime, snap.Procs, err)
		}
		return snap.Procs[0]
	}
	first, later := read("10000.00", 100*4000), read("10090.50", 100*4000)
	if first.StartTicks != 100*4000 || later.StartTicks != first.StartTicks {
		t.Fatalf("one process read twice starts at %d and then %d ticks, want %d both times", first.StartTicks, later.StartTicks, 100*4000)
	}
	if first.Age != 6000*time.Second || later.Age != 6090*time.Second+500*time.Millisecond {
		t.Fatalf("its ages: %s then %s", first.Age, later.Age)
	}
	if reused := read("10090.50", 100*10050); reused.StartTicks == first.StartTicks {
		t.Fatalf("a later process given the id starts at the same tick: %+v", reused)
	}

	procs, err := parseDarwinPS([]byte("  4100     1  4100   501 01:40:00   0:01.00 /usr/bin/host\n"))
	if err != nil || len(procs) != 1 || procs[0].StartTicks != 0 {
		t.Fatalf("the macOS reading: %+v, %v", procs, err)
	}
}
