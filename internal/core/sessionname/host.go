package sessionname

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// Host is the process a session's hooks run under: the host program itself,
// not the shell a hook command starts in. A register entry is keyed on it, so
// its liveness is the session's (decision 4).
type Host struct {
	// PID is the host process's id.
	PID int
	// StartUnix is when it started, in Unix seconds: the table's read time
	// minus the process's age. With the pid it tells the process apart from a
	// later one the kernel gave the same id.
	StartUnix int64
	// Slack is how far StartUnix may be early: the length of the table read
	// it came from, capped at maxReadSlack. The read's moment is taken before
	// the read and each age somewhere inside it, so a start time is early by
	// up to the read's length and never late. Zero is a fast read, and an
	// entry written before the length was recorded.
	Slack time.Duration
	// StartTicks is when it started in clock ticks since the machine booted,
	// where the table's reader has one (machineload.Proc.StartTicks, on
	// Linux), and zero where it has none or the reading was recorded without
	// it. On Linux StartUnix is a moment of the wall clock less an age the
	// boot clock measured, so setting the wall clock between two readings
	// moves it; this is the boot clock's reading alone, the same at every
	// read of one process, and two readings that both hold one are told
	// apart by it (sameHost).
	StartTicks int64
	// BootID names the boot StartTicks counts from (machineload.Snapshot.BootID),
	// "" where the table's reader has none or the reading was recorded without
	// it. StartTicks names no boot, so two readings are told apart by them only
	// where both hold the same BootID (sameHost).
	BootID string
}

// Table is one reading of the process table and the moment the read began,
// which is what a process's age is measured from.
type Table struct {
	Procs  []machineload.Proc
	ReadAt time.Time
	// Took is how long the read took: how far, at most, a start time computed
	// from the table is early.
	Took time.Duration
	// BootID names the boot the table was read in, "" where the reader has none
	// (machineload.Snapshot.BootID).
	BootID string
}

// startTolerance is how far two readings of one process's start time may
// differ and still name the same process: machineload.StartTolerance, the one
// tolerance every start-time comparison uses (the load gate's queue orders by
// it too). A different process given the same id starts at least the time it
// took the old one to end and the id to come round, which is far longer.
const startTolerance = machineload.StartTolerance

// maxReadSlack caps how far a start time is allowed to be early for a slow
// read. It sits above the twenty seconds macOS's ps run is given before it is
// killed (a read that long fails and names nothing), so no read that names a
// session is cut short; and it bounds how long after a host's recorded start a
// different process given the same id can still pass for it, which takes the
// host ending and the id coming round inside that window.
const maxReadSlack = 30 * time.Second

// readSlack is the slack a read of length took gives: took, kept within zero
// and maxReadSlack.
func readSlack(took time.Duration) time.Duration {
	return min(max(took, 0), maxReadSlack)
}

// slackSecs is a slack in whole seconds, rounded up: start times are whole
// seconds.
func slackSecs(slack time.Duration) int64 {
	slack = readSlack(slack)
	return int64((slack + time.Second - 1) / time.Second)
}

// shells are the programs a hook command runs in. The host walk passes over
// them: they are the plumbing between the host and abcd, and a shell started
// for one hook is gone the moment the hook ends.
var shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish"}

// maxWalk bounds the host walk. A real chain is three or four deep; a table
// whose parent links loop would otherwise never end it.
const maxWalk = 64

// FindHost walks up from the process from (the hook process's parent) to the
// first process that is not a shell and not abcd, and returns it with its
// start time. A walk that leaves the table, loops, or reaches the machine's
// first process (pid 1, launchd or init) names no host: keyed on pid 1, an
// entry would never end.
func FindHost(t Table, from int) (Host, error) {
	byPID := make(map[int]machineload.Proc, len(t.Procs))
	for _, p := range t.Procs {
		byPID[p.PID] = p
	}
	pid := from
	for range maxWalk {
		if pid <= 1 {
			return Host{}, errors.New("no host process was found above the hook: the walk reached the machine's first process")
		}
		p, ok := byPID[pid]
		if !ok {
			return Host{}, fmt.Errorf("no host process was found above the hook: process %d is not in the process table", pid)
		}
		if !passOver(p.Name) {
			return t.host(p), nil
		}
		pid = p.PPID
	}
	return Host{}, errors.New("no host process was found above the hook: its parent links do not end")
}

// Lineage is every process from from upward in the table, nearest first: a program
// standing between a host and its child is no shell, so FindHost stops at it and
// a question about any ancestor asks here.
func Lineage(t Table, from int) []Host { return Ancestors(t, from).Hosts }

// Ancestry is a walk upward through the table and how it ended.
type Ancestry struct {
	// Hosts is every process the walk passed, nearest first.
	Hosts []Host
	// Finished says the walk reached the machine's first process.
	Finished bool
	// Missing is the process the table did not hold where the walk stopped, 0 when it
	// did not stop at one. Neither Finished nor Missing says its parent links do not end.
	Missing int
}

// Ancestors is Lineage with how the walk ended, for a caller that must not read a walk
// cut short as one that went all the way up.
func Ancestors(t Table, from int) Ancestry {
	byPID := make(map[int]machineload.Proc, len(t.Procs))
	for _, p := range t.Procs {
		byPID[p.PID] = p
	}
	var out Ancestry
	pid := from
	for range maxWalk {
		if pid <= 1 {
			out.Finished = true
			return out
		}
		p, ok := byPID[pid]
		if !ok {
			out.Missing = pid
			return out
		}
		out.Hosts = append(out.Hosts, t.host(p))
		pid = p.PPID
	}
	return out
}

// passOver reports whether the walk passes over a process of this name: a
// shell (a login shell's name carries a leading dash) or abcd itself, under
// its plain name or a release asset's (abcd-darwin-arm64).
func passOver(name string) bool {
	if IsShell(name) {
		return true
	}
	name = strings.TrimPrefix(name, "-")
	return name == "abcd" || strings.HasPrefix(name, "abcd-")
}

// IsShell reports whether a process of this name is one of the shells the host walk
// passes over (shells), a login shell's leading dash dropped. abcd, which the walk
// also passes over, is not a shell.
func IsShell(name string) bool {
	return slices.Contains(shells, strings.TrimPrefix(name, "-"))
}

// host is the table's reading of p: its start time measured back from the
// moment the read began, early by up to the read's length, and its start on
// the boot clock, with the boot it counts from, where the reader gave them.
func (t Table) host(p machineload.Proc) Host {
	return Host{PID: p.PID, StartUnix: t.ReadAt.Add(-p.Age).Unix(), Slack: readSlack(t.Took), StartTicks: p.StartTicks, BootID: t.BootID}
}

// HostOf is the table's reading of the process pid, as a Host a later reading
// can judge (Alive, SameHost); ok is false when the table does not hold it.
func (t Table) HostOf(pid int) (h Host, ok bool) {
	for _, p := range t.Procs {
		if p.PID == pid {
			return t.host(p), true
		}
	}
	return Host{}, false
}

// Alive reports whether h is running: its process id is in the table, and the
// process holding it started when h says (C9), as sameHost judges two
// readings: on the boot clock where both hold a start on it, and otherwise
// within startTolerance widened by each reading's slack.
func (t Table) Alive(h Host) bool {
	if h.PID <= 1 {
		return false
	}
	for _, p := range t.Procs {
		if p.PID != h.PID {
			continue
		}
		return sameHost(t.host(p), h)
	}
	return false
}

// SameHost reports whether two readings name one process, each read a second or
// so apart from the other: sameHost, for a reader outside this package.
func SameHost(a, b Host) bool { return sameHost(a, b) }

// sameHost reports whether two readings name one process: the same id, and the
// same start. It is the one place two readings of a process are compared.
//
// Where both readings hold the start on the boot clock (StartTicks) and name
// the same boot (BootID) they name one process when those starts are equal, and
// the start times are not consulted: a process's start on the boot clock is the
// same at every read of it. Only a reading of a Linux table holds one, and of
// the readings kept in a record only these carry it: a run's driver, launch and
// drive-state records (internal/core/implement/loop) and a session's occupancy
// marker (internal/core/occupancy), each where the reading it was written from
// held one. The count is of ticks since the machine booted and names no boot,
// so it is consulted only beside a boot id both readings hold: a record that
// outlived a restart names another boot, and is judged by its start time, which
// tells it from a process given the same id at the same tick after it.
//
// Every other pair is compared by start time: within startTolerance of each
// other, widened by each reading's slack on the side it can err. A reading is
// early by up to its slack and never late, so a may sit below b by up to a's
// slack, and above it by up to b's. That is every pair on macOS, whose reader
// gives no ticks, and on Linux every pair in which a reading was recorded
// without them or without a boot id, or whose boot ids differ: a session-name
// register entry, a launch-ledger entry, a load-gate marker, and a driver,
// launch, drive-state or occupancy record that holds none.
//
// The start times of a pair are on one clock on macOS only, where ps measures
// an age on the clock the read's moment is taken from. On Linux a start time
// is the wall clock's moment of a read less an age the boot clock measured,
// so setting the wall clock between the two readings moves one and not the
// other, and a live process reads as another.
func sameHost(a, b Host) bool {
	if a.PID != b.PID {
		return false
	}
	// A reader gives a count of ticks, so a value that is not above zero is no
	// reading, whoever wrote it into a record.
	if sameBoot(a.StartTicks, a.BootID, b.StartTicks, b.BootID) {
		return a.StartTicks == b.StartTicks
	}
	d := a.StartUnix - b.StartUnix
	return d >= -(startTolerance+slackSecs(a.Slack)) && d <= startTolerance+slackSecs(b.Slack)
}

// SameBoot reports whether two readings' starts on the boot clock are one
// clock's, so that they, and not the start times, say whether the readings name
// one process: both are counts above zero, and both readings name the same boot.
// A count names no boot, so without a boot id on each side, or with two that
// differ, the start times decide. It is sameHost's rule, for a reader outside
// this package that keeps the fields in a record of its own.
func SameBoot(aTicks int64, aBoot string, bTicks int64, bBoot string) bool {
	return sameBoot(aTicks, aBoot, bTicks, bBoot)
}

func sameBoot(aTicks int64, aBoot string, bTicks int64, bBoot string) bool {
	return aTicks > 0 && bTicks > 0 && aBoot != "" && aBoot == bBoot
}
