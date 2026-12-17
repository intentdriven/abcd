package reflect

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// The cut-timing log (iss-2612170911480630): one JSON line for each phase of a
// release cut that abcd itself runs, so two cuts can be compared from their
// start, not only from the release pull request to the tag. Phases abcd does
// not run — the docs review, the fixes, CI, the merge queue, the tag and the
// publish — are not timed; the gaps between the timed phases hold them.
const (
	cutTimingDir  = localtier.RelDir + "/logs/launch"
	cutTimingFile = "cut-timing.jsonl"
	// CutTimingRel is the log, relative to the main checkout's root.
	CutTimingRel = cutTimingDir + "/" + cutTimingFile
	// maxCutTimingBytes bounds the read: a line is ~150 bytes, so this holds
	// thousands of cuts.
	maxCutTimingBytes = 4 << 20
)

// The phases a cut records, in the order a cut runs them.
const (
	PhasePreview   = "preview"   // abcd launch --dry-run
	PhaseEmit      = "emit"      // abcd launch ship, the deterministic emit step
	PhasePreflight = "preflight" // the ingest step's pre-flight gates
	PhaseIngest    = "ingest"    // the ingest step's release record
	PhaseRender    = "render"    // the ingest step's archive or payload render
)

// CutPhase is one timed run of one phase. Base is the release tag the cut is
// measured from ("" for a repository's first release): it is known before any
// phase runs, and it names the cut whatever version the cut derives.
type CutPhase struct {
	Base    string    `json:"base"`
	Phase   string    `json:"phase"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Refused bool      `json:"refused,omitempty"`
}

// PhaseTime is one phase's total across a cut: how often it ran, how often it
// was refused, and the seconds its runs took together.
type PhaseTime struct {
	Phase   string `json:"phase"`
	Runs    int    `json:"runs"`
	Refused int    `json:"refused,omitempty"`
	Seconds int64  `json:"seconds"`
}

// CutTiming is one cut's timing: its first start, its last end, the span
// between them, and each phase's total in the order a cut runs them.
type CutTiming struct {
	Base           string      `json:"base"`
	Start          time.Time   `json:"start"`
	End            time.Time   `json:"end"`
	ElapsedSeconds int64       `json:"elapsed_seconds"`
	Phases         []PhaseTime `json:"phases"`
}

var phaseOrder = []string{PhasePreview, PhaseEmit, PhasePreflight, PhaseIngest, PhaseRender}

// timingRoot is the checkout whose local tier holds the log: the main
// checkout, so a cut made in a linked worktree outlives the worktree's
// removal and a reflect run anywhere reads it (the SCRATCH rule); root itself
// where git names no other.
func timingRoot(root string) string {
	if main, ok := banlist.PrimaryWorktreeRoot(root); ok {
		return main
	}
	return root
}

// CutTimingPath is the cut-timing log of the repository at root, in its main
// checkout, where RecordCutPhase appends.
func CutTimingPath(root string) string {
	return filepath.Join(timingRoot(root), filepath.FromSlash(CutTimingRel))
}

// CutTimingState reads the cut-timing log as RecordCutPhase would reach it,
// through real directories only, creating nothing: its size and whether it
// exists. ok is false where the writer would refuse a level or the file.
func CutTimingState(root string) (size int64, exists, ok bool) {
	main := timingRoot(root)
	present, err := fsutil.ProbeRealDirAll(main, cutTimingDir)
	if err != nil {
		return 0, false, false
	}
	if !present {
		return 0, false, true
	}
	dir, err := fsutil.OpenRealDirIn(main, cutTimingDir)
	if err != nil {
		return 0, false, false
	}
	defer dir.Close()
	fi, err := dir.Lstat(cutTimingFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return 0, false, true
	case err != nil || !fi.Mode().IsRegular():
		return 0, false, false
	}
	return fi.Size(), true, true
}

// RecordCutPhase appends one phase run to the main checkout's cut-timing log.
// A caller treats its error as a note, never a refusal: timing is evidence
// about the cut, not a gate on it.
func RecordCutPhase(root string, p CutPhase) error {
	main := timingRoot(root)
	if err := fsutil.EnsureRealDirAll(main, cutTimingDir, 0o755); err != nil {
		return err
	}
	dir, err := fsutil.OpenRealDirIn(main, cutTimingDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	line, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return fsutil.AppendLineIn(dir, cutTimingFile, line, 0o644)
}

// ReadCutTimingForTest is readCutTiming for a front-door test, which proves a
// cut's phases were logged. Production reads the timing through the seed.
func ReadCutTimingForTest(root, base string) (CutTiming, bool, error) {
	return readCutTiming(root, base)
}

// readCutTiming sums the log's runs for the cut measured from base. ok is
// false when the log holds none; a line that does not parse is skipped.
func readCutTiming(root, base string) (t CutTiming, ok bool, err error) {
	main := timingRoot(root)
	// No log directory is no log: a missing level is nothing to read, and a
	// level that is a link or no directory is refused as the writer refuses it.
	if present, err := fsutil.ProbeRealDirAll(main, cutTimingDir); err != nil || !present {
		return CutTiming{}, false, err
	}
	dir, err := fsutil.OpenRealDirIn(main, cutTimingDir)
	if err != nil {
		return CutTiming{}, false, err
	}
	defer dir.Close()
	data, err := fsutil.ReadGuardedInRoot(dir, cutTimingFile, maxCutTimingBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return CutTiming{}, false, nil
	}
	if err != nil {
		return CutTiming{}, false, err
	}
	totals := map[string]*PhaseTime{}
	t.Base = base
	for _, line := range strings.Split(string(data), "\n") {
		var p CutPhase
		if line == "" || json.Unmarshal([]byte(line), &p) != nil || p.Base != base || p.End.Before(p.Start) {
			continue
		}
		if !ok || p.Start.Before(t.Start) {
			t.Start = p.Start
		}
		if !ok || p.End.After(t.End) {
			t.End = p.End
		}
		ok = true
		pt := totals[p.Phase]
		if pt == nil {
			pt = &PhaseTime{Phase: p.Phase}
			totals[p.Phase] = pt
		}
		pt.Runs++
		if p.Refused {
			pt.Refused++
		}
		pt.Seconds += int64(p.End.Sub(p.Start).Round(time.Second) / time.Second)
	}
	if !ok {
		return CutTiming{}, false, nil
	}
	t.ElapsedSeconds = int64(t.End.Sub(t.Start).Round(time.Second) / time.Second)
	for _, name := range phaseOrder {
		if pt := totals[name]; pt != nil {
			t.Phases = append(t.Phases, *pt)
		}
	}
	return t, true, nil
}
