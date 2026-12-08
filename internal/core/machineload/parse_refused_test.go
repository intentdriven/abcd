//go:build darwin || linux

package machineload

import (
	"encoding/binary"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
)

// Stat answers the stat of a directory named in owner with that uid as its owner, and
// fails the stat of one named in nostat with the error given. Any other stat is the
// tree's own, which carries no owner.
func (f failingFS) Stat(name string) (fs.FileInfo, error) {
	if err, ok := f.nostat[name]; ok {
		return nil, &fs.PathError{Op: "stat", Path: name, Err: err}
	}
	info, err := fs.Stat(f.FS, name)
	if err != nil {
		return nil, err
	}
	if uid, ok := f.owner[name]; ok {
		return ownedInfo{FileInfo: info, uid: uid}, nil
	}
	return info, nil
}

// ownedInfo is a FileInfo whose stat names uid as the owner.
type ownedInfo struct {
	fs.FileInfo
	uid uint32
}

func (o ownedInfo) Sys() any { return &syscall.Stat_t{Uid: o.uid} }

// thisAccount is the uid the reader takes for its own.
func thisAccount() uint32 { return uint32(os.Geteuid()) }

// anotherAccount is a uid the reader does not take for its own.
func anotherAccount() uint32 { return thisAccount() + 1 }

// readTable reads proc's table and wants it read, answering the pids it holds.
func readTable(t *testing.T, proc fs.FS) []int {
	t.Helper()
	snap, err := readProcFS(proc, fstest.MapFS{"online": {Data: []byte("0-3\n")}}, 8, binary.LittleEndian)
	if err != nil || !snap.HasProcs {
		t.Fatalf("the table was not read: %+v, %v", snap, err)
	}
	var pids []int
	for _, p := range snap.Procs {
		pids = append(pids, p.PID)
	}
	return pids
}

// failTable reads proc's table and wants the read to fail with no table, the load still
// reported, and each of wants in the error.
func failTable(t *testing.T, proc fs.FS, wants ...string) {
	t.Helper()
	snap, err := readProcFS(proc, fstest.MapFS{"online": {Data: []byte("0-3\n")}}, 8, binary.LittleEndian)
	if err == nil {
		t.Fatalf("the table was read without the process: %+v", snap.Procs)
	}
	if snap.HasProcs || len(snap.Procs) != 0 {
		t.Fatalf("a failed read gave a table: %+v", snap.Procs)
	}
	if !snap.HasLoad || snap.Load1 != 1.5 {
		t.Fatalf("the load was not reported beside the failure: %+v", snap)
	}
	for _, want := range append([]string{"could not read the process table"}, wants...) {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the error %q lacks %q", err, want)
		}
	}
}

// TestAnotherAccountsRefusedLinuxProcessIsLeftOutOfTheTable: a /proc mounted hidepid=1
// lists every other account's process and refuses its stat and status (operation not
// permitted, or permission denied), while the stat of /proc/<pid> itself still answers
// with the owner. A refused process another uid owns is none this account's table is
// asked about: it is left out, as one that ended is, and the table is read with the
// processes this account can read.
func TestAnotherAccountsRefusedLinuxProcessIsLeftOutOfTheTable(t *testing.T) {
	another := anotherAccount()
	for name, tc := range map[string]struct {
		fail  map[string]error
		owner map[string]uint32
		want  []int
	}{
		"its stat is not permitted":        {map[string]error{"200/stat": syscall.EPERM}, map[string]uint32{"200": another}, []int{100, 300}},
		"its stat is denied":               {map[string]error{"200/stat": syscall.EACCES}, map[string]uint32{"200": another}, []int{100, 300}},
		"its status is not permitted":      {map[string]error{"200/status": syscall.EPERM}, map[string]uint32{"200": another}, []int{100, 300}},
		"its status is denied":             {map[string]error{"200/status": syscall.EACCES}, map[string]uint32{"200": another}, []int{100, 300}},
		"the last listed is not permitted": {map[string]error{"300/stat": fs.ErrPermission}, map[string]uint32{"300": another}, []int{100, 200}},
		"every other account's is refused": {
			map[string]error{"100/stat": syscall.EPERM, "300/stat": syscall.EPERM, "300/status": syscall.EPERM},
			map[string]uint32{"100": another, "300": another + 1}, []int{200},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := readTable(t, failingFS{FS: linuxProcTree(), fail: tc.fail, owner: tc.owner})
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the table holds %v, want %v", got, tc.want)
			}
		})
	}
}

// TestThisAccountsRefusedLinuxProcessFailsTheTable: /proc refuses an account some of its
// own processes as it refuses another account's: one running under another group, one
// that is not dumpable, one the host's access policy denies. Such a process is listed,
// its stat or status is refused, and /proc/<pid> is this account's. It may be the live
// driver a reader asks after, so it is not left out: the read of the table fails, naming
// the file, and still reports the load.
func TestThisAccountsRefusedLinuxProcessFailsTheTable(t *testing.T) {
	me, another := thisAccount(), anotherAccount()
	for name, tc := range map[string]struct {
		fail  map[string]error
		owner map[string]uint32
		names string
	}{
		"its stat is not permitted":        {map[string]error{"200/stat": syscall.EPERM}, map[string]uint32{"200": me}, "/proc/200/stat"},
		"its stat is denied":               {map[string]error{"200/stat": syscall.EACCES}, map[string]uint32{"200": me}, "/proc/200/stat"},
		"its status is not permitted":      {map[string]error{"200/status": syscall.EPERM}, map[string]uint32{"200": me}, "/proc/200/status"},
		"its status is denied":             {map[string]error{"200/status": syscall.EACCES}, map[string]uint32{"200": me}, "/proc/200/status"},
		"the last listed is not permitted": {map[string]error{"300/stat": fs.ErrPermission}, map[string]uint32{"300": me}, "/proc/300/stat"},
		"it is listed after another account's": {
			map[string]error{"100/stat": syscall.EPERM, "200/stat": syscall.EPERM},
			map[string]uint32{"100": another, "200": me}, "/proc/200/stat",
		},
	} {
		t.Run(name, func(t *testing.T) {
			failTable(t, failingFS{FS: linuxProcTree(), fail: tc.fail, owner: tc.owner}, tc.names, "this account's own")
		})
	}
}

// TestARefusedLinuxProcessWhoseOwnerCannotBeToldFailsTheTable: whose a refused process is,
// the stat of /proc/<pid> says. Where that stat is refused too, fails, or carries no
// owner, the process is not known to be another account's, so it is not left out: the
// read of the table fails, naming the file whose read was refused, and still reports the
// load.
func TestARefusedLinuxProcessWhoseOwnerCannotBeToldFailsTheTable(t *testing.T) {
	another := anotherAccount()
	for name, tc := range map[string]struct {
		fail   map[string]error
		owner  map[string]uint32
		nostat map[string]error
		names  string
	}{
		"the stat of its directory is not permitted": {
			fail: map[string]error{"200/stat": syscall.EPERM}, nostat: map[string]error{"200": syscall.EPERM}, names: "/proc/200/stat",
		},
		"the stat of its directory is denied": {
			fail: map[string]error{"200/status": syscall.EACCES}, nostat: map[string]error{"200": syscall.EACCES}, names: "/proc/200/status",
		},
		"the stat of its directory fails": {
			fail: map[string]error{"200/stat": syscall.EPERM}, nostat: map[string]error{"200": syscall.EIO}, names: "/proc/200/stat",
		},
		"the stat of its directory carries no owner": {
			fail: map[string]error{"200/stat": syscall.EPERM}, names: "/proc/200/stat",
		},
		"it is listed after another account's": {
			fail:  map[string]error{"100/stat": syscall.EPERM, "300/stat": syscall.EPERM},
			owner: map[string]uint32{"100": another}, nostat: map[string]error{"300": syscall.EPERM}, names: "/proc/300/stat",
		},
	} {
		t.Run(name, func(t *testing.T) {
			proc := failingFS{FS: linuxProcTree(), fail: tc.fail, owner: tc.owner, nostat: tc.nostat}
			failTable(t, proc, tc.names, "whose process it is could not be told")
		})
	}
}

// TestARefusedLinuxProcessGoneBeforeItsOwnerIsAskedIsLeftOut: a process may end between
// the refused read of its stat or status and the stat of /proc/<pid>. That stat then
// finds no such file, or no such process: the process has ended, and is left out as one
// that ended between any two reads of it is.
func TestARefusedLinuxProcessGoneBeforeItsOwnerIsAskedIsLeftOut(t *testing.T) {
	for name, tc := range map[string]struct {
		fail   map[string]error
		nostat map[string]error
	}{
		"its stat was refused and its directory is not found":       {map[string]error{"200/stat": syscall.EPERM}, map[string]error{"200": fs.ErrNotExist}},
		"its status was refused and its directory is not found":     {map[string]error{"200/status": syscall.EACCES}, map[string]error{"200": syscall.ENOENT}},
		"its stat was refused and its directory names no process":   {map[string]error{"200/stat": syscall.EPERM}, map[string]error{"200": syscall.ESRCH}},
		"its status was refused and its directory names no process": {map[string]error{"200/status": syscall.EPERM}, map[string]error{"200": syscall.ESRCH}},
	} {
		t.Run(name, func(t *testing.T) {
			got := readTable(t, failingFS{FS: linuxProcTree(), fail: tc.fail, nostat: tc.nostat})
			if want := []int{100, 300}; !slices.Equal(got, want) {
				t.Fatalf("the table holds %v, want %v", got, want)
			}
		})
	}
}

// TestAFailedReadStillFailsTheTableBesideAnotherAccountsRefusedProcess: leaving out another
// account's refused process leaves every other failure as it was. A process listed
// beside one, whose stat or status fails to read for another reason or does not parse,
// is not known to have ended and is not known to be another account's, so the read of
// the table fails and names that file.
func TestAFailedReadStillFailsTheTableBesideAnotherAccountsRefusedProcess(t *testing.T) {
	another := anotherAccount()
	for name, tc := range map[string]struct {
		fail    map[string]error
		owner   map[string]uint32
		replace map[string]string
		names   string
	}{
		"its stat fails to read": {
			fail: map[string]error{"200/stat": syscall.EPERM, "300/stat": syscall.EIO}, owner: map[string]uint32{"200": another}, names: "/proc/300/stat",
		},
		"its status fails to read": {
			fail: map[string]error{"200/status": syscall.EACCES, "300/status": syscall.EIO}, owner: map[string]uint32{"200": another}, names: "/proc/300/status",
		},
		"no more files can be opened": {
			fail: map[string]error{"100/stat": syscall.EPERM, "200/stat": syscall.EMFILE}, owner: map[string]uint32{"100": another}, names: "/proc/200/stat",
		},
		"its stat does not parse": {
			fail: map[string]error{"200/stat": syscall.EPERM}, owner: map[string]uint32{"200": another},
			replace: map[string]string{"300/stat": "300 host S 1 300\n"}, names: "/proc/300/stat",
		},
	} {
		t.Run(name, func(t *testing.T) {
			tree := linuxProcTree()
			for file, data := range tc.replace {
				tree[file] = &fstest.MapFile{Data: []byte(data)}
			}
			failTable(t, failingFS{FS: tree, fail: tc.fail, owner: tc.owner}, tc.names)
		})
	}
}
