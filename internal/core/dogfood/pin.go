package dogfood

// pin.go is the lease a process running a dogfood build holds on it, so the
// store's prune never removes the build from under it
// (iss-2612091906228672). A drive started from a build ran for hours; when the
// reviewed branch moved, the background builder built the new tip and prune
// removed the drive's build with the others past keepBuilds, and the drive's
// wall check, which reads abcd's own binary by content, stopped the drive at
// its next stage boundary because the file was gone.
//
// A pin is one small file in the repository's store, .pins/<commit>.<pid>.json,
// naming the build and the process by its id and its start, as the process
// table read it (sessionname.Host): the same identity a run's driver record and
// a session's occupancy marker keep, so a later process given the same id is
// not taken for it. prune holds every build a live pin names, beside the
// builds a verified-tip record names and outside the keepBuilds cap, and
// removes the pin of a process that has ended, so that build is capped as
// before. A process table that cannot be read keeps every pin: a build is kept
// one round too long rather than removed under a running process. Pin writes
// and prune judges and removes under one short lock, .pins.lock, so a pin
// written while prune runs either holds its build or finds it gone and says
// so, and a dead pin removed by name is the one prune judged.
//
// A pin only keeps a build. It chooses nothing: Resolve still names only the
// recorded tip's build, and a forged pin, which takes write access to a store
// that is this account's alone, can at most keep a directory on disk.

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const (
	// pinsDir holds the pins of one repository's store.
	pinsDir = ".pins"
	// pinSuffix ends every pin's file name.
	pinSuffix = ".json"
	// maxPinBytes caps the read of one pin.
	maxPinBytes = 4 << 10
	// pinsLockName is the lock Pin writes a pin under and prune judges the
	// pins and removes builds under. It is held for moments, never for a
	// build: the store's build lock is held for a whole check and build.
	pinsLockName = ".pins.lock"
)

// pinLockWait is how long Pin and prune wait for the pins lock; a variable for
// tests.
var pinLockWait = 30 * time.Second

// pinRecord is one pin: the build and the process running it.
type pinRecord struct {
	Commit string `json:"commit"`
	PID    int    `json:"pid"`
	// StartUnix, SlackMS, StartTicks and BootID are the process's start as
	// sessionname.Host keeps it.
	StartUnix  int64     `json:"start_unix"`
	SlackMS    int64     `json:"slack_ms,omitempty"`
	StartTicks int64     `json:"start_ticks,omitempty"`
	BootID     string    `json:"boot_id,omitempty"`
	Pinned     time.Time `json:"pinned"`
}

func (p pinRecord) host() sessionname.Host {
	return sessionname.Host{PID: p.PID, StartUnix: p.StartUnix, Slack: time.Duration(p.SlackMS) * time.Millisecond,
		StartTicks: p.StartTicks, BootID: p.BootID}
}

// readProcs reads the process table once; a variable so a test can stand one in.
var readProcs = func() (sessionname.Table, error) { return sessionname.Live().ReadTable() }

// pinsJudged runs once prune has judged the pins and before it removes anything; a
// test stands a concurrent Pin in it.
var pinsJudged = func() {}

// pinName is the file a process's pin of commit is kept in.
func pinName(commit string, pid int) string {
	return commit + "." + strconv.Itoa(pid) + pinSuffix
}

// Pin records that the process pid runs bin, when bin is a build in home's
// dogfood store, so that no prune removes the build while that process lives.
// release removes the pin; it is safe to call more than once. A bin outside
// the store pins nothing and reads no process table, and release is then a
// no-op. note is a whole line for stderr, "" when the pin was written or none
// was owed: a build that could not be pinned still runs, and a later build may
// remove it.
func Pin(home, bin string, pid int) (release func(), note string) {
	release = func() {}
	root, commit, ok := storeBuild(home, bin)
	if !ok {
		return release, ""
	}
	failed := func(why string) (func(), string) {
		return release, "abcd dogfood: this process runs the build of " + short(commit) + " but could not pin it (" + why +
			"), so a later build may remove it while it runs"
	}
	if !storeAlone(home, root) {
		return failed(abcdhome.Display("dogfood", root) + " is not this account's alone")
	}
	tab, err := readProcs()
	if err != nil {
		return failed("the process table could not be read")
	}
	h, found := tab.HostOf(pid)
	if !found {
		return failed("the process table does not hold it")
	}
	r, err := fsutil.EnsureHomeScope(home, path.Join(StoreRelPath, root, pinsDir), abcdhome.DirMode)
	if err != nil {
		return failed("its pins folder could not be made")
	}
	rec := pinRecord{Commit: commit, PID: h.PID, StartUnix: h.StartUnix, SlackMS: h.Slack.Milliseconds(),
		StartTicks: h.StartTicks, BootID: h.BootID, Pinned: now().UTC()}
	body, err := json.Marshal(rec)
	if err != nil {
		r.Close()
		return failed(err.Error())
	}
	name := pinName(commit, pid)
	storeAbs := filepath.Join(home, filepath.FromSlash(path.Join(StoreRelPath, root)))
	// The pin is written, and its build looked for, under the pins lock prune
	// judges the pins and removes builds under: a prune that read the pins
	// before this one was written has finished removing by the time the lock
	// is had, so a build still standing is held, and one gone is said.
	why := ""
	lerr := fsutil.WithFileLock(filepath.Join(storeAbs, pinsLockName), pinLockWait, func() error {
		if err := fsutil.WriteFileAtomicInRoot(r, name, append(body, '\n'), abcdhome.FileMode); err != nil {
			why = "its pin could not be written"
			return nil
		}
		if fi, err := os.Lstat(filepath.Join(storeAbs, commit, BinaryName)); err != nil || !fi.Mode().IsRegular() {
			_ = r.Remove(name)
			why = "a newer build's prune removed it as it was pinned"
			return nil
		}
		// A process that pinned another build of this store before (a drive
		// that re-executed itself on another binary keeps its id) runs that
		// one no more.
		if entries, err := listRoot(r); err == nil {
			for _, e := range entries {
				if n := e.Name(); n != name && strings.HasSuffix(n, "."+strconv.Itoa(pid)+pinSuffix) && e.Type().IsRegular() {
					_ = r.Remove(n)
				}
			}
		}
		return nil
	})
	if lerr != nil {
		why = "the store's pins lock was not had within " + pinLockWait.String()
	}
	if why != "" {
		r.Close()
		return failed(why)
	}
	return func() {
		if r == nil {
			return
		}
		_ = r.Remove(name)
		r.Close()
		r = nil
	}, ""
}

// listRoot lists the folder r holds.
func listRoot(r *os.Root) ([]os.DirEntry, error) {
	d, err := r.Open(".")
	if err != nil {
		return nil, err
	}
	defer d.Close()
	return d.ReadDir(-1)
}

// BuildOf names the store's build bin is, where it is one: the commit it was
// built at, and the branch the store's verified-tip records name for that
// commit, "" where none does or two disagree. It reads the store alone, never
// the remote, so a header can say which build runs (iss-2612111525367881).
func BuildOf(home, bin string) (branch, commit string, ok bool) {
	root, commit, ok := storeBuild(home, bin)
	if !ok {
		return "", "", false
	}
	if !storeAlone(home, root) {
		return "", commit, true
	}
	storeAbs := filepath.Join(home, filepath.FromSlash(path.Join(StoreRelPath, root)))
	entries, err := os.ReadDir(storeAbs)
	if err != nil {
		return "", commit, true
	}
	for _, rec := range tipRecords(storeAbs, entries) {
		if rec.Commit != commit {
			continue
		}
		if branch != "" && branch != rec.Branch {
			return "", commit, true
		}
		branch = rec.Branch
	}
	return branch, commit, true
}

// storeBuild reports whether bin is the binary of a build in home's dogfood
// store, <store>/<root-sha>/<commit>/abcd, and names the two. Either spelling
// of each path counts, as given and with its links resolved, since the system
// may name a running binary either way.
func storeBuild(home, bin string) (root, commit string, ok bool) {
	if home == "" || !filepath.IsAbs(bin) {
		return "", "", false
	}
	base := filepath.Join(home, filepath.FromSlash(StoreRelPath))
	bases, bins := []string{base}, []string{filepath.Clean(bin)}
	if b, err := filepath.EvalSymlinks(base); err == nil && b != base {
		bases = append(bases, b)
	}
	if b, err := filepath.EvalSymlinks(bin); err == nil && b != bins[0] {
		bins = append(bins, b)
	}
	for _, s := range bases {
		for _, b := range bins {
			rel, err := filepath.Rel(s, b)
			if err != nil {
				continue
			}
			parts := strings.Split(filepath.ToSlash(rel), "/")
			if len(parts) == 3 && gitutil.IsFullSHA(parts[0]) && gitutil.IsFullSHA(parts[1]) && parts[2] == BinaryName {
				return parts[0], parts[1], true
			}
		}
	}
	return "", "", false
}

// livePins is the commits the store's pins hold for a process still running.
// The pin of a process that has ended, and a file in the pins folder that
// does not read as a pin, are removed. It runs under the pins lock, which Pin
// writes under, so a pin removed by its name is the pin that was judged. With no pin the process table is not
// read; when it cannot be read every pin is kept and holds its build.
func livePins(storeAbs string) map[string]bool {
	held := map[string]bool{}
	dir := filepath.Join(storeAbs, pinsDir)
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() {
		return held
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return held
	}
	type pin struct {
		name string
		rec  pinRecord
	}
	var pins []pin
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() {
			continue
		}
		// A pin being written stands under a temporary name until its rename;
		// one a writer killed part way left goes once it is plainly stale.
		if !strings.HasSuffix(name, pinSuffix) {
			if fi, err := e.Info(); err == nil && now().Sub(fi.ModTime()) > buildTimeout {
				_ = os.Remove(filepath.Join(dir, name))
			}
			continue
		}
		rec, err := readPin(filepath.Join(dir, name))
		if err != nil || name != pinName(rec.Commit, rec.PID) {
			_ = os.Remove(filepath.Join(dir, name))
			continue
		}
		pins = append(pins, pin{name, rec})
	}
	if len(pins) == 0 {
		return held
	}
	tab, err := readProcs()
	pinsJudged()
	for _, p := range pins {
		if err != nil || tab.Alive(p.rec.host()) {
			held[p.rec.Commit] = true
			continue
		}
		_ = os.Remove(filepath.Join(dir, p.name))
	}
	return held
}

// readPin reads one pin, refusing a file that is not one Pin wrote.
func readPin(p string) (pinRecord, error) {
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return pinRecord{}, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxPinBytes+1))
	if err != nil {
		return pinRecord{}, err
	}
	var rec pinRecord
	if len(raw) > maxPinBytes || json.Unmarshal(raw, &rec) != nil || !gitutil.IsFullSHA(rec.Commit) || rec.PID <= 1 {
		return pinRecord{}, errors.New("not a pin")
	}
	return rec, nil
}
