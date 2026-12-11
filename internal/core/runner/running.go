package runner

// running.go is the record of the drives running on this account
// (iss-2612111527027414). A drive runs from a private copy of the abcd it
// started from (RunFromCopy), so an update of that file never stops it; each
// drive therefore records, while it runs, which file it started from, so that
// `abcd update`, having swapped that file, can name every drive still on the
// version it replaced and the command that starts each again on the new one.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// RunningDrive is one running drive's record.
type RunningDrive struct {
	PID int `json:"pid"`
	// Checkout is the checkout the drive works in.
	Checkout string `json:"checkout"`
	// StartedFrom is the file the drive started from, and CopySHA256 the
	// digest of the copy it runs.
	StartedFrom string `json:"started_from"`
	CopySHA256  string `json:"copy_sha256"`
	// Resume is the command that starts the drive again to the same end.
	Resume string `json:"resume"`
}

// runningDrivesLeaf is where the records stand under the home.
var runningDrivesLeaf = []string{"run", "drives"}

// maxRunningDriveBytes bounds one record as it is read.
const maxRunningDriveBytes = 16 << 10

// RecordRunningDrive writes d, under its process id, to the account's record
// of running drives, and answers what removes it as the drive ends.
func RecordRunningDrive(home string, d RunningDrive) (remove func(), err error) {
	if home == "" {
		return func() {}, nil
	}
	if err := fsutil.EnsureRealDirAll(home, abcdhome.Rel(runningDrivesLeaf...), abcdhome.DirMode); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(abcdhome.Path(home, runningDrivesLeaf...), strconv.Itoa(d.PID)+".json")
	if err := fsutil.WriteFileAtomic(path, raw, 0o600); err != nil {
		return nil, err
	}
	return func() { _ = os.Remove(path) }, nil
}

// RunningDrivesFrom is every drive on record whose process is alive and which
// started from the file at path (links followed on both sides), by process id.
// The record of a drive no longer running is removed as it is read.
func RunningDrivesFrom(home, path string) []RunningDrive {
	if home == "" || path == "" {
		return nil
	}
	dir := abcdhome.Path(home, runningDrivesLeaf...)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	want := realPath(path)
	var out []RunningDrive
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		pid, err := strconv.Atoi(name)
		if !ok || err != nil || pid <= 1 || !e.Type().IsRegular() {
			continue
		}
		if processGone(pid) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
			continue
		}
		raw, err := fsutil.ReadGuarded(filepath.Join(dir, e.Name()), maxRunningDriveBytes)
		if err != nil {
			continue
		}
		var d RunningDrive
		if json.Unmarshal(raw, &d) != nil || d.PID != pid || d.StartedFrom == "" {
			continue
		}
		if realPath(d.StartedFrom) == want {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PID < out[j].PID })
	return out
}

// realPath is path with its links followed, or as given where they cannot be.
func realPath(path string) string {
	if p, err := filepath.EvalSymlinks(path); err == nil {
		return p
	}
	return filepath.Clean(path)
}
