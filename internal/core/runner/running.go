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
// folder is held as a home declaration's is (fsutil.OpenHomeDeclarationScope),
// and a record names a drive only while that drive's copy stands in its
// checkout with the digest recorded, so a process that merely took a gone
// drive's pid is never named.

import (
	"bytes"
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
}

// runningDrivesRel is where the records stand under the home.
var runningDrivesRel = abcdhome.Rel("run", "drives")

// maxRunningDriveBytes bounds one record as it is read.
const maxRunningDriveBytes = 16 << 10

// RecordRunningDrive writes d, under its process id, to the account's record
// of running drives, and answers what removes it as the drive ends.
func RecordRunningDrive(home string, d RunningDrive) (remove func(), err error) {
	if home == "" {
		return func() {}, nil
	}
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
// running while its process lives and its copy stands in its checkout with
// the digest its record names. The record of a drive whose process is gone is
// removed as it is read. A folder that is linked or that another account could
// write names nothing.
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
		if !ok || d.PID != pid || realPath(d.StartedFrom) != want || !d.copyStands() {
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
	p := filepath.Join(d.Checkout, filepath.FromSlash(DriveCopyRel), selfCopyPrefix+strconv.Itoa(d.PID))
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	sum := fileSum(p)
	return sum != [32]byte{} && hex.EncodeToString(sum[:]) == d.CopySHA256
}

// realPath is path with its links followed, or as given where they cannot be.
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}
