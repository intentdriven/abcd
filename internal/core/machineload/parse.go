package machineload

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// The parsers below are pure functions over bytes or an fs.FS, and carry no build
// tag, so both platforms' parsers are exercised on every platform the tests run
// on. Only read_darwin.go and read_linux.go touch the real machine.

// parseLoadavgSysctl reads macOS's `vm.loadavg` sysctl value: the kernel's
// struct loadavg, three uint32 fixed-point averages, four bytes of padding, then
// an int64 scale, little-endian. syscall.Sysctl returns it as a string with one
// trailing NUL stripped (23 bytes where the struct is 24), so the stripped bytes
// are restored as zeros before the scale is read.
func parseLoadavgSysctl(raw []byte) (l1, l5, l15 float64, err error) {
	const size = 24
	if len(raw) < 20 || len(raw) > size {
		return 0, 0, 0, fmt.Errorf("vm.loadavg is %d bytes, not the %d-byte loadavg struct", len(raw), size)
	}
	b := make([]byte, size)
	copy(b, raw)
	scale := int64(binary.LittleEndian.Uint64(b[16:24]))
	if scale <= 0 {
		return 0, 0, 0, fmt.Errorf("vm.loadavg carries a scale of %d", scale)
	}
	f := func(off int) float64 { return float64(binary.LittleEndian.Uint32(b[off:off+4])) / float64(scale) }
	return f(0), f(4), f(8), nil
}

// parseDarwinPS reads `/bin/ps -axo pid=,ppid=,pgid=,uid=,etime=,time=,comm=`.
// The first six fields split on whitespace; comm is the rest of the line, so a
// name with spaces survives, and it is reduced to its base name because macOS
// prints the executable's full path, which can carry a home directory.
func parseDarwinPS(out []byte) ([]Proc, error) {
	var procs []Proc
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var fields [6]string
		rest := line
		for i := range fields {
			rest = strings.TrimLeft(rest, " \t")
			cut := strings.IndexAny(rest, " \t")
			if cut < 0 {
				return nil, fmt.Errorf("ps line %d has fewer than seven fields", n)
			}
			fields[i], rest = rest[:cut], rest[cut:]
		}
		comm := strings.TrimSpace(rest)
		if comm == "" {
			return nil, fmt.Errorf("ps line %d has no command name", n)
		}
		var ints [4]int
		for i := range ints {
			v, err := strconv.Atoi(fields[i])
			if err != nil || v < 0 {
				return nil, fmt.Errorf("ps line %d: field %d is not a number", n, i+1)
			}
			ints[i] = v
		}
		age, err := parseClock(fields[4])
		if err != nil {
			return nil, fmt.Errorf("ps line %d: elapsed time: %w", n, err)
		}
		cpu, err := parseClock(fields[5])
		if err != nil {
			return nil, fmt.Errorf("ps line %d: CPU time: %w", n, err)
		}
		procs = append(procs, Proc{
			PID: ints[0], PPID: ints[1], PGID: ints[2], UID: uint32(ints[3]),
			Age: age, CPU: cpu, Name: path.Base(comm),
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return procs, nil
}

// parseClock reads the two clock forms ps prints: etime, `[[dd-]hh:]mm:ss`, and
// time, `[dd-][hh:]mm:ss.cc`, where the leading unit may run past its usual
// range (`114:03.49` is 114 minutes). The rightmost field is seconds, with an
// optional fraction; each field to its left is sixty times the one after it, up
// to hours; a `dd-` prefix adds days.
func parseClock(s string) (time.Duration, error) {
	var days int
	if d, rest, ok := strings.Cut(s, "-"); ok {
		v, err := strconv.Atoi(d)
		if err != nil || v < 0 {
			return 0, fmt.Errorf("%q has no day count before its '-'", s)
		}
		days, s = v, rest
	}
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, fmt.Errorf("%q is not [hh:]mm:ss", s)
	}
	secText := parts[len(parts)-1]
	whole, frac, _ := strings.Cut(secText, ".")
	sec, err := strconv.Atoi(whole)
	if err != nil || sec < 0 {
		return 0, fmt.Errorf("%q has no seconds", s)
	}
	total := time.Duration(sec) * time.Second
	if frac != "" {
		f, err := strconv.ParseFloat("0."+frac, 64)
		if err != nil {
			return 0, fmt.Errorf("%q has a malformed fraction", s)
		}
		total += time.Duration(f * float64(time.Second))
	}
	unit := time.Minute
	for i := len(parts) - 2; i >= 0; i-- {
		v, err := strconv.Atoi(parts[i])
		if err != nil || v < 0 {
			return 0, fmt.Errorf("%q has a malformed field", s)
		}
		total += time.Duration(v) * unit
		unit *= 60
	}
	return total + time.Duration(days)*24*time.Hour, nil
}

// parseOnlineRange counts the cores in a Linux cpu range list such as
// `0-3,8-11`, the format of /sys/devices/system/cpu/online, which is what glibc's
// sysconf(_SC_NPROCESSORS_ONLN) reads.
func parseOnlineRange(raw []byte) (int, error) {
	s := strings.TrimSpace(string(raw))
	if s == "" {
		return 0, errors.New("the online cpu list is empty")
	}
	n := 0
	for _, part := range strings.Split(s, ",") {
		lo, hi, isRange := strings.Cut(part, "-")
		a, err := strconv.Atoi(lo)
		if err != nil || a < 0 {
			return 0, fmt.Errorf("the online cpu list %q is malformed", s)
		}
		b := a
		if isRange {
			if b, err = strconv.Atoi(hi); err != nil || b < a {
				return 0, fmt.Errorf("the online cpu list %q is malformed", s)
			}
		}
		n += b - a + 1
	}
	return n, nil
}

// atClkTck is the auxiliary-vector key for the clock-tick rate.
const atClkTck = 17

// defaultClkTck is the clock-tick rate when the auxiliary vector does not carry
// one: USER_HZ on every Linux architecture that ships today.
const defaultClkTck = 100

// parseAuxvClkTck reads AT_CLKTCK out of /proc/self/auxv: pairs of native words,
// key then value, ending at AT_NULL. wordSize and order are the reading
// process's own, since auxv is the process's own vector.
func parseAuxvClkTck(raw []byte, wordSize int, order binary.ByteOrder) int {
	word := func(b []byte) uint64 {
		if wordSize == 4 {
			return uint64(order.Uint32(b))
		}
		return order.Uint64(b)
	}
	for i := 0; i+2*wordSize <= len(raw); i += 2 * wordSize {
		key := word(raw[i:])
		if key == 0 {
			break
		}
		if key == atClkTck {
			if v := word(raw[i+wordSize:]); v > 0 && v < 1<<20 {
				return int(v)
			}
		}
	}
	return defaultClkTck
}

// readProcFS reads a Linux machine from its /proc tree (proc) and its
// /sys/devices/system/cpu tree (cpu). It is the Linux reader's whole logic, kept
// here without a build tag so an fstest.MapFS exercises it on every platform.
//
// A process that exits between the listing and the read is skipped, not an
// error, and so are a zombie and another account's process whose files this
// account is refused; a listed process that cannot be read for any other
// reason, a refused one this account owns among them, fails the table
// (readProcPID). The effective uid comes from the `Uid:` line of status. The
// owner of /proc/<pid> is that uid too, and is asked only where the files
// beneath it are refused (procOwner).
func readProcFS(proc, cpu fs.FS, wordSize int, order binary.ByteOrder) (Snapshot, error) {
	var snap Snapshot
	raw, err := fs.ReadFile(proc, "loadavg")
	if err != nil {
		return snap, fmt.Errorf("could not read the load average (/proc/loadavg: %w)", err)
	}
	f := strings.Fields(string(raw))
	if len(f) < 3 {
		return snap, errors.New("could not read the load average (/proc/loadavg is malformed)")
	}
	var loads [3]float64
	for i := range loads {
		if loads[i], err = strconv.ParseFloat(f[i], 64); err != nil || loads[i] < 0 {
			return snap, errors.New("could not read the load average (/proc/loadavg is malformed)")
		}
	}
	snap.Load1, snap.Load5, snap.Load15, snap.HasLoad = loads[0], loads[1], loads[2], true

	if online, err := fs.ReadFile(cpu, "online"); err == nil {
		if n, err := parseOnlineRange(online); err == nil && n > 0 {
			snap.Cores = n
		}
	}

	procs, err := readProcTable(proc, wordSize, order)
	if err != nil {
		return snap, fmt.Errorf("could not read the process table (%w)", err)
	}
	snap.Procs, snap.HasProcs = procs, true
	snap.BootID = readBootID(proc)
	return snap, nil
}

// maxBootIDBytes bounds the read of the boot id: the kernel writes a UUID, 36
// characters and a newline.
const maxBootIDBytes = 64

// readBootID is the boot the table was read in, from sys/kernel/random/boot_id
// under proc: a UUID the kernel draws at boot. A file that does not read, or
// does not hold a lowercase UUID, gives "", which no reader matches on: the
// process table reads without it, and its StartTicks are judged with no boot.
func readBootID(proc fs.FS) string {
	f, err := proc.Open("sys/kernel/random/boot_id")
	if err != nil {
		return ""
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxBootIDBytes+1))
	if err != nil || len(raw) > maxBootIDBytes {
		return ""
	}
	id := strings.TrimSpace(string(raw))
	if !bootIDRe.MatchString(id) {
		return ""
	}
	return id
}

// bootIDRe is the shape the kernel writes a boot id in.
var bootIDRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// readProcTable reads every numeric /proc/<pid>.
func readProcTable(proc fs.FS, wordSize int, order binary.ByteOrder) ([]Proc, error) {
	upRaw, err := fs.ReadFile(proc, "uptime")
	if err != nil {
		return nil, fmt.Errorf("/proc/uptime: %w", err)
	}
	upFields := strings.Fields(string(upRaw))
	if len(upFields) < 1 {
		return nil, errors.New("/proc/uptime is malformed")
	}
	uptime, err := strconv.ParseFloat(upFields[0], 64)
	if err != nil || uptime < 0 {
		return nil, errors.New("/proc/uptime is malformed")
	}
	hz := defaultClkTck
	if auxv, err := fs.ReadFile(proc, "self/auxv"); err == nil {
		hz = parseAuxvClkTck(auxv, wordSize, order)
	}
	entries, err := fs.ReadDir(proc, ".")
	if err != nil {
		return nil, fmt.Errorf("/proc: %w", err)
	}
	var procs []Proc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		p, ok, err := readProcPID(proc, e.Name(), pid, uptime, hz)
		if err != nil {
			return nil, err
		}
		if ok {
			procs = append(procs, p)
		}
	}
	return procs, nil
}

// procEnded reports whether err, from reading a file of /proc/<pid>, says the
// process has ended: the file is no longer there (ENOENT), or the kernel no
// longer holds the process the open file named (ESRCH).
func procEnded(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH)
}

// procNotPermitted reports whether err, from reading a file of /proc/<pid>,
// says this account is not permitted to read the process (EACCES or EPERM). A
// /proc mounted hidepid=1, or a unit run under ProtectProc=noaccess, lists
// every other account's process and refuses each of its files so. It refuses
// some of this account's own processes the same way (readProcPID).
func procNotPermitted(err error) bool {
	return errors.Is(err, fs.ErrPermission)
}

// procOwner is the uid that owns the listed process dir: the owner of
// /proc/<dir> itself. The kernel reports the process's effective uid there,
// whether or not the process is dumpable, and answers the stat where it refuses
// every file beneath (hidepid=1). An owner the platform's stat does not carry
// is an error.
func procOwner(proc fs.FS, dir string) (uint32, error) {
	info, err := fs.Stat(proc, dir)
	if err != nil {
		return 0, err
	}
	uid, ok := ownerUID(info)
	if !ok {
		return 0, fmt.Errorf("/proc/%s: its owner is not reported", dir)
	}
	return uid, nil
}

// readProcPID reads one listed process. ok is false, with no error, for a
// process known to have ended: one that exited between the listing and a read
// of it (procEnded), and a zombie. It is false too for another account's
// process whose files this account is refused (procNotPermitted). A table that
// failed on one would never be read where /proc refuses other accounts'
// processes. The readers that judge one process's liveness (a session, a run's
// driver, a run's agent) ask after this account's own; the load gate also
// counts other accounts' runs, and on such a host it does not see them. Whose a
// refused process is, the owner of /proc/<pid> says (procOwner); one gone by
// the time its owner is asked has ended.
//
// A refused process this account owns fails the table, and so does one whose
// owner cannot be told. The kernel refuses an account some of its own
// processes too: one running under another group (a session started from a
// newgrp or sg shell), one that is not dumpable, and one the host's access
// policy (SELinux, AppArmor) denies. Any of them may be the live driver a
// reader asks after, and a table that left it out would say it had ended. A
// /proc mounted hidepid=2 or hidepid=4 (ptraceable) does not list a process it
// refuses, so there such a process is absent from the table and reads as ended:
// nothing in /proc tells it from one that has.
//
// A process that is listed and cannot be read for any other reason, or whose
// stat or status does not parse, is an error and fails the table as well: a
// table that left it out would say a running process had ended, and every
// reader takes the table at its word.
func readProcPID(proc fs.FS, dir string, pid int, uptime float64, hz int) (p Proc, ok bool, err error) {
	unread := func(file string, err error) (Proc, bool, error) {
		if procEnded(err) {
			return Proc{}, false, nil
		}
		if !procNotPermitted(err) {
			return Proc{}, false, fmt.Errorf("/proc/%s/%s: %w", dir, file, err)
		}
		owner, ownerErr := procOwner(proc, dir)
		switch {
		case ownerErr == nil && owner != uint32(os.Geteuid()):
			return Proc{}, false, nil
		case ownerErr == nil:
			return Proc{}, false, fmt.Errorf("/proc/%s/%s: %w (the process is this account's own, so it is not passed over)", dir, file, err)
		case procEnded(ownerErr):
			return Proc{}, false, nil
		default:
			return Proc{}, false, fmt.Errorf("/proc/%s/%s: %w (whose process it is could not be told: %v)", dir, file, err, ownerErr)
		}
	}
	malformed := func(file string) (Proc, bool, error) {
		return Proc{}, false, fmt.Errorf("/proc/%s/%s is malformed", dir, file)
	}
	stat, err := fs.ReadFile(proc, dir+"/stat")
	if err != nil {
		return unread("stat", err)
	}
	s := string(stat)
	open, closing := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || closing < open {
		return malformed("stat")
	}
	name := s[open+1 : closing]
	f := strings.Fields(s[closing+1:])
	// Fields after the name, zero-based: 0 state, 1 ppid, 2 pgrp, 11 utime,
	// 12 stime, 19 starttime (proc(5) fields 3, 4, 5, 14, 15 and 22).
	if len(f) < 20 {
		return malformed("stat")
	}
	if f[0] == "Z" {
		return Proc{}, false, nil
	}
	num := func(i int) (int64, bool) {
		v, err := strconv.ParseInt(f[i], 10, 64)
		return v, err == nil && v >= 0
	}
	ppid, ok1 := num(1)
	pgrp, ok2 := num(2)
	utime, ok3 := num(11)
	stime, ok4 := num(12)
	start, ok5 := num(19)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return malformed("stat")
	}
	status, err := fs.ReadFile(proc, dir+"/status")
	if err != nil {
		return unread("status", err)
	}
	uid, ok := effectiveUID(status)
	if !ok {
		return malformed("status")
	}
	ticks := float64(hz)
	age := uptime - float64(start)/ticks
	if age < 0 {
		age = 0
	}
	// Age is the uptime less the start, both on the boot clock; the start itself
	// is kept as read (StartTicks), for a reader that tells one process from
	// another by it.
	return Proc{
		PID: pid, PPID: int(ppid), PGID: int(pgrp), UID: uid,
		Age:        time.Duration(age * float64(time.Second)),
		StartTicks: start,
		CPU:        time.Duration(float64(utime+stime) / ticks * float64(time.Second)),
		Name:       name,
	}, true, nil
}

// effectiveUID reads the second field of status's `Uid:` line (real, effective,
// saved, filesystem).
func effectiveUID(status []byte) (uint32, bool) {
	for _, line := range strings.Split(string(status), "\n") {
		rest, ok := strings.CutPrefix(line, "Uid:")
		if !ok {
			continue
		}
		f := strings.Fields(rest)
		if len(f) < 2 {
			return 0, false
		}
		v, err := strconv.ParseUint(f[1], 10, 32)
		if err != nil {
			return 0, false
		}
		return uint32(v), true
	}
	return 0, false
}

// parseDarwinArgs reads `/bin/ps -o pid=,args= -p <pids>`: a pid, then the
// process's argv joined by single spaces. ps cannot say where one argument ends
// and the next begins, so the words are split on whitespace, and the program's
// own words are dropped through the first whose base name is go, make or abcd
// (an install path with a space in it is several words). The waiter asks only
// about processes the kernel records as executing one of those, and reads only
// a go command's subcommand and whether an exact -race word follows it, a
// make's goals, and abcd's verb path and --wait, so a split argument can add
// words but never turn another subcommand into `test`. A line that does not
// start with a pid is skipped, and so is one ps had no arguments for
// (isPSPlaceholder): its pid is left out, as one that has exited is.
func parseDarwinArgs(out []byte) map[int][]string {
	got := map[int][]string{}
	for _, line := range strings.Split(string(out), "\n") {
		words := strings.Fields(line)
		if len(words) < 2 || len(words) == 2 && isPSPlaceholder(words[1]) {
			continue
		}
		pid, err := strconv.Atoi(words[0])
		if err != nil || pid <= 0 {
			continue
		}
		argv := words[1:]
		cut := 1
		for i, w := range argv {
			if isProgramWord(w) {
				cut = i + 1
				break
			}
		}
		got[pid] = append([]string{}, argv[cut:]...)
	}
	return got
}

// isPSPlaceholder reports whether word, the whole of what ps printed for a
// process's arguments, stands for none read: `<defunct>` for a process that
// has ended, or the process's name in parentheses.
func isPSPlaceholder(word string) bool {
	return word == "<defunct>" || strings.HasPrefix(word, "(") && strings.HasSuffix(word, ")")
}

// readCmdlines reads /proc/<pid>/cmdline for each pid: the exact argv,
// NUL-separated, with the program dropped. A process gone between the listing
// and the read, or one whose cmdline is empty (a kernel thread, a zombie), is
// skipped.
func readCmdlines(proc fs.FS, pids []int) map[int][]string {
	got := map[int][]string{}
	for _, pid := range pids {
		raw, err := fs.ReadFile(proc, strconv.Itoa(pid)+"/cmdline")
		if err != nil || len(raw) == 0 {
			continue
		}
		argv := strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
		got[pid] = append([]string{}, argv[1:]...)
	}
	return got
}
