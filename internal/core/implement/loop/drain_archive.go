package loop

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// The ended drains a drive keeps (spc-2611251810508418 step 4). Before a new
// drain overwrites drain.json, the drive's move copies the ended drain's state
// into run/drains/, for a postmortem; nothing reads a copy back. The folder
// keeps the newest twenty.
const (
	// drainArchiveRel is the folder the copies are kept in, in the local tier.
	drainArchiveRel = RunRelDir + "/drains"
	// drainArchiveKeep is how many copies the folder keeps.
	drainArchiveKeep = 20
	// drainArchiveStamp is the fixed UTC form of a copy's name.
	drainArchiveStamp = "20060102T150405Z"
	// maxDrainArchiveClash bounds the counter a copy takes when another copy
	// already holds its second's name.
	maxDrainArchiveClash = 99
	// maxDrainArchiveScan bounds the entries the pruning lists: a folder
	// holding more was not left by the drive, and nothing is removed from it.
	maxDrainArchiveScan = 4096
)

// drainArchiveName is a copy's name: drain-<stamp>.json, or
// drain-<stamp>-<n>.json for the nth copy made in one second, n from 2.
var drainArchiveName = regexp.MustCompile(`^drain-([0-9]{8}T[0-9]{6}Z)(?:-([2-9]|[1-9][0-9]))?\.json$`)

// drainWorthKeeping reports whether an ended drain did anything a postmortem
// reads: it opened a lane, asked or took a judgement, or handed an issue
// back. A drain that found nothing is not worth a copy, so a quiet night of
// empty looks (step 5) adds nothing to the folder. A state with no start is
// no drain at all.
func drainWorthKeeping(st DrainState) bool {
	if st.StartedAt.IsZero() {
		return false
	}
	return len(st.Lanes) > 0 || len(st.HandBacks) > 0 || len(st.Judgements) > 0 ||
		st.Judging != nil || len(st.Lapsed) > 0
}

// errDrainArchiveUnpruned marks an archive whose copy was written and whose
// folder could not then be pruned: the copy stands, and the error names it, so
// a caller can tell a postmortem folder it could not tidy from a copy that
// failed, and need not end a move over it.
var errDrainArchiveUnpruned = errors.New("the ended drain was copied and its folder was not pruned")

// archiveEndedDrain copies the ended drain st into drainArchiveRel and prunes
// the folder to its newest drainArchiveKeep copies, returning the copy's path
// relative to repoRoot. It returns "" and no error when st is no drain at all
// (no start: the checkout's first drain has nothing before it) or is not
// worth keeping, and refuses a drain still in progress.
//
// The copy's name comes from now, the move's own clock, in a fixed UTC form,
// never from a field of the state: a state's time is whatever its file says,
// and no file the drive reads chooses where the drive writes. A second copy
// in the same second takes a counter. Every level of the folder is proved a
// real directory before anything is written, so a symlinked parent is
// refused, and the copy is created through the checkout's root without
// replacing anything that holds its name.
//
// The folder is listed before the copy is made: one holding more than
// maxDrainArchiveScan entries was not left by the drive, takes no copy and
// has nothing removed, so the drive never grows a folder past its bound.
//
// The prune never removes the copy this call made, whatever the other names'
// stamps say, and a name stamped after now, planted ahead of the clock or
// left by a clock since stepped back, is among the first to go: it never
// outranks a copy made at a real time. When the prune fails the copy still
// stands, and the call returns "" with an error wrapping
// errDrainArchiveUnpruned that names it, never a path beside an error.
func archiveEndedDrain(repoRoot string, st DrainState, now time.Time) (string, error) {
	if st.StartedAt.IsZero() {
		return "", nil
	}
	if st.Stopped == "" {
		return "", fmt.Errorf("the drain started %s is in progress; only an ended drain is copied to %s",
			st.StartedAt.UTC().Format(time.RFC3339), drainArchiveRel)
	}
	if !drainWorthKeeping(st) {
		return "", nil
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encoding the ended drain's state: %w", err)
	}
	data = append(data, '\n')
	if err := fsutil.EnsureRealDirAll(repoRoot, drainArchiveRel, dirPerm); err != nil {
		return "", fmt.Errorf("creating %s: %w", drainArchiveRel, err)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	copies, err := listDrainArchive(root)
	if err != nil {
		return "", err
	}
	stamp := now.UTC().Format(drainArchiveStamp)
	for n := 1; n <= maxDrainArchiveClash; n++ {
		name := "drain-" + stamp + ".json"
		if n > 1 {
			name = fmt.Sprintf("drain-%s-%d.json", stamp, n)
		}
		rel := drainArchiveRel + "/" + name
		err := fsutil.CreateExclusiveIn(root, rel, data, filePerm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("copying the ended drain to %s: %w", rel, err)
		}
		if err := pruneDrainArchive(root, copies, name, stamp); err != nil {
			return "", fmt.Errorf("%w: the copy stands at %s; %w", errDrainArchiveUnpruned, rel, err)
		}
		return rel, nil
	}
	return "", fmt.Errorf("%s already holds %d copies made at %s; none was added", drainArchiveRel, maxDrainArchiveClash, stamp)
}

// archivedDrain is one copy's name, read as the instant it was made and its
// counter within that second.
type archivedDrain struct {
	name  string
	stamp string
	n     int
}

// listDrainArchive is every regular file in the folder whose name is a
// copy's; anything else in the folder is left out. A folder holding more than
// maxDrainArchiveScan entries is refused whole, before anything is added to
// it or removed from it.
func listDrainArchive(root *os.Root) ([]archivedDrain, error) {
	dir, err := root.Open(drainArchiveRel)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", drainArchiveRel, err)
	}
	defer dir.Close()
	var copies []archivedDrain
	seen := 0
	for {
		entries, err := dir.ReadDir(256)
		for _, e := range entries {
			if seen++; seen > maxDrainArchiveScan {
				return nil, fmt.Errorf("%s holds more than %d entries, which the drive did not leave; no copy was added and nothing was pruned", drainArchiveRel, maxDrainArchiveScan)
			}
			m := drainArchiveName.FindStringSubmatch(e.Name())
			if m == nil || !e.Type().IsRegular() {
				continue
			}
			n := 1
			if m[2] != "" {
				n, _ = strconv.Atoi(m[2])
			}
			copies = append(copies, archivedDrain{name: e.Name(), stamp: m[1], n: n})
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", drainArchiveRel, err)
		}
	}
	return copies, nil
}

// pruneDrainArchive keeps the copy named keep, the one this call made at the
// stamp now, and the newest drainArchiveKeep-1 of the others listed before it
// was made, and removes the rest. The others are ranked by the instant and
// counter their names carry, except that a name stamped after now ranks below
// every name that is not: a stamp ahead of the clock is no evidence that its
// copy is recent, so it goes first, and the copies made at real times stand.
func pruneDrainArchive(root *os.Root, listed []archivedDrain, keep, now string) error {
	copies := slices.DeleteFunc(slices.Clone(listed), func(c archivedDrain) bool { return c.name == keep })
	others := drainArchiveKeep - 1
	if len(copies) <= others {
		return nil
	}
	ahead := func(c archivedDrain) bool { return c.stamp > now }
	slices.SortFunc(copies, func(a, b archivedDrain) int {
		if aa, ba := ahead(a), ahead(b); aa != ba {
			if aa {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.stamp, b.stamp), cmp.Compare(a.n, b.n))
	})
	for _, c := range copies[:len(copies)-others] {
		if err := root.Remove(drainArchiveRel + "/" + c.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("pruning %s: %w", drainArchiveRel, err)
		}
	}
	return nil
}
