package runner

// running.go is the record of the drives running on this account
// (iss-2612111527027414). A drive runs from a private copy of the abcd it
// started from (RunFromCopy), so an update of that file never stops it; each
// drive therefore records, while it runs, which file it started from, so that
// `abcd update`, having swapped that file, can name every drive still on the
// version it replaced.
//
// The record holds facts, never a command: what the person is told to type is
// composed by the reader from the end, the profile and the lane cap, so a file
// another process wrote can put no text of its own in front of the person. The
// folder is held as a home declaration's is (fsutil.OpenHomeDeclarationScope).
// A record carries the drive's own start as the process table read it, and
// names a drive only while the process holding its pid started then and its
// copy stands in its checkout with the digest recorded: a drive killed with no
// chance to remove its record, whose pid another process has since taken,
// is not named, nor is any drive while the process table cannot be read.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// DriveCopyRel is the folder of a checkout's local tier that holds its drives'
// private copies of abcd (RunFromCopy).
const DriveCopyRel = ".abcd/.work.local/run/drive-bin"

// RunningDrive is one running drive's record.
type RunningDrive struct {
	PID int `json:"pid"`
	// Checkout is the checkout the drive works in, an absolute path.
	Checkout string `json:"checkout"`
	// StartedFrom is the file the drive started from, and CopySHA256 the
	// digest of the copy it runs, which stands in Checkout's DriveCopyRel.
	StartedFrom string `json:"started_from"`
	CopySHA256  string `json:"copy_sha256"`
	// Until, Profile and MaxLanes are what the command that starts the drive
	// again to the same end is composed from, by its reader.
	Until    time.Time `json:"until,omitzero"`
	Profile  string    `json:"profile,omitempty"`
	MaxLanes int       `json:"max_lanes,omitempty"`
	// StartUnix, SlackMS, StartTicks and BootID are the drive's start as the
	// process table read it when the record was written (sessionname.Host).
	StartUnix  int64  `json:"start_unix"`
	SlackMS    int64  `json:"slack_ms,omitempty"`
	StartTicks int64  `json:"start_ticks,omitempty"`
	BootID     string `json:"boot_id,omitempty"`
}

// host is the record's reading of the drive's process.
func (d RunningDrive) host() sessionname.Host {
	return sessionname.Host{PID: d.PID, StartUnix: d.StartUnix, Slack: time.Duration(d.SlackMS) * time.Millisecond,
		StartTicks: d.StartTicks, BootID: d.BootID}
}

// runningProcs reads the process table once; a seam a test stands one in.
var runningProcs = func() (sessionname.Table, error) { return sessionname.Live().ReadTable() }

// maxDriveCopyBytes bounds the copy a record's digest is checked against: a
// file past it is no abcd a drive copied, and is not read.
const maxDriveCopyBytes = 512 << 20

// runningDrivesRel is where the records stand under the home.
var runningDrivesRel = abcdhome.Rel("run", "drives")

// maxRunningDriveBytes bounds one record as it is read.
const maxRunningDriveBytes = 16 << 10

// RecordRunningDrive writes d, under its process id, to the account's record
// of running drives, with the process's start as the table reads it now, and
// answers what removes it as the drive ends. A process the table does not
// hold is not recorded.
func RecordRunningDrive(home string, d RunningDrive) (remove func(), err error) {
	if home == "" {
		return func() {}, nil
	}
	tab, err := runningProcs()
	if err != nil {
		return nil, err
	}
	h, found := tab.HostOf(d.PID)
	if !found {
		return nil, errors.New("the process table does not hold the drive")
	}
	d.StartUnix, d.SlackMS, d.StartTicks, d.BootID = h.StartUnix, h.Slack.Milliseconds(), h.StartTicks, h.BootID
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	dir, err := fsutil.EnsureHomeDeclarationScope(home, runningDrivesRel, abcdhome.DirMode)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	leaf := strconv.Itoa(d.PID) + ".json"
	if err := fsutil.WriteFileAtomicInRoot(dir, leaf, raw, abcdhome.FileMode); err != nil {
		return nil, err
	}
	return func() {
		if dir, err := fsutil.OpenHomeDeclarationScope(home, runningDrivesRel); err == nil {
			_ = dir.Remove(leaf)
			dir.Close()
		}
	}, nil
}

// RunningDrivesFrom is every drive on record that is running and started from
// the file at path (links followed on both sides), by process id. A drive is
// running while the process holding its pid started when its record says and
// its copy stands in its checkout with the digest its record names. The record
// of a drive whose process is gone, or whose pid another process now holds, is
// removed as it is read. A folder that is linked or that another account could
// write, or a process table that cannot be read, names nothing.
func RunningDrivesFrom(home, file string) []RunningDrive {
	if home == "" || file == "" {
		return nil
	}
	dir, err := fsutil.OpenHomeDeclarationScope(home, runningDrivesRel)
	if err != nil {
		return nil
	}
	defer dir.Close()
	listing, err := dir.Open(".")
	if err != nil {
		return nil
	}
	entries, err := listing.ReadDir(-1)
	listing.Close()
	if err != nil {
		return nil
	}
	tab, err := runningProcs()
	if err != nil {
		return nil
	}
	want := realPath(file)
	var out []RunningDrive
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		pid, err := strconv.Atoi(name)
		if !ok || err != nil || pid <= 1 || !e.Type().IsRegular() {
			continue
		}
		if processGone(pid) {
			_ = dir.Remove(e.Name())
			continue
		}
		d, ok := readRunningDrive(dir, home, e.Name())
		if !ok || d.PID != pid {
			continue
		}
		if !tab.Alive(d.host()) {
			_ = dir.Remove(e.Name())
			continue
		}
		if realPath(d.StartedFrom) != want || !d.copyStands() {
			continue
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// readRunningDrive reads one record in dir with a home declaration's guards:
// a regular file this account owns and no one else can write, within its cap,
// holding one record and nothing after it.
func readRunningDrive(dir *os.Root, home, leaf string) (RunningDrive, bool) {
	raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(dir, home, path.Join(runningDrivesRel, leaf), maxRunningDriveBytes, 0o022)
	if err != nil || refusal != fsutil.DeclarationOK {
		return RunningDrive{}, false
	}
	var d RunningDrive
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return RunningDrive{}, false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return RunningDrive{}, false
	}
	return d, d.StartedFrom != "" && filepath.IsAbs(d.Checkout) && d.MaxLanes >= 0
}

// copyStands reports whether the drive's copy stands in its checkout, a
// regular file holding the bytes its record names.
func (d RunningDrive) copyStands() bool {
	sum, ok := copyDigest(filepath.Join(d.Checkout, filepath.FromSlash(DriveCopyRel), selfCopyPrefix+strconv.Itoa(d.PID)))
	return ok && sum == d.CopySHA256
}

// copyDigest is the hex digest of the regular file at p, read without
// following a link at the leaf or waiting on a pipe there (fsutil.OpenRegular)
// and judged on the descriptor it reads: ok is false for anything else, and
// for a file past maxDriveCopyBytes, which is not read.
func copyDigest(p string) (string, bool) {
	f, fi, err := fsutil.OpenRegular(p)
	if err != nil {
		return "", false
	}
	defer f.Close()
	if fi.Size() > maxDriveCopyBytes {
		return "", false
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxDriveCopyBytes+1))
	if err != nil || n > maxDriveCopyBytes {
		return "", false
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

// realPath is path with its links followed, or as given where they cannot be.
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}
