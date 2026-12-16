package experiment

// report.go reads runs back: the report of one run, wherever in the
// repository's labs it was recorded, and whether a try could be scored here at
// all. It writes nothing. The figures are the lab's own report's
// (matrix.BuildReport); what is added is which check decided each task.

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// ErrNoRun is a report asked of a run the repository's labs do not hold.
var ErrNoRun = errors.New("no such run")

// CheckSetting is the committed setting that names the command a try is scored
// by where its task has no hidden tests.
const CheckSetting = "experiment.check"

// The kinds of check a task's tries were scored by, as the report says them.
const (
	checkHiddenTests = "hidden tests"
	checkNotRecorded = "not recorded"
)

// TaskCheck is the kind of check that decided whether a task's tries passed.
type TaskCheck struct {
	Task  string `json:"task"`
	Check string `json:"check"`
}

// Report is one run read back.
type Report struct {
	// Latest is whether the run is the latest one, none being named.
	Latest bool `json:"latest"`
	// UnreadLabs counts the labs whose runs could not be listed, so a run may
	// stand in one of them.
	UnreadLabs int         `json:"unread_labs"`
	Checks     []TaskCheck `json:"checks"`
	// Run is the lab's own report of the run.
	Run matrix.Report `json:"run"`
}

// runID is a run's id. Its digits are the run's UTC start, so ids sort by time.
var runID = regexp.MustCompile(`^mx-[0-9]{12}-[0-9a-f]{4}$`)

// runRecord is the file that makes a folder of a lab's records a run's.
const runRecord = "run.json"

// ReadReport is the report of run, found in any of the repository's labs, or of
// the latest run where run is "". A run in a lab a gate holds halted is refused
// as the lab's own report refuses it (lab.ErrHalted), never passed over for an
// earlier one.
func ReadReport(repoRoot, run string) (Report, error) {
	if run != "" && !runID.MatchString(run) {
		return Report{}, fmt.Errorf("%w: what was given is not a run id (mx-<yymmddHHMMSS>-<4 hex>)", ErrNoRun)
	}
	in, found := "", ""
	unread, err := eachRun(repoRoot, func(labID, id string) {
		if id == run || run == "" && id > found {
			in, found = labID, id
		}
	})
	if err != nil {
		return Report{}, err
	}
	if found == "" {
		why := "no run is recorded in this repository's labs"
		if run != "" {
			why = "no run of that id is recorded in this repository's labs"
		}
		if unread > 0 {
			why += fmt.Sprintf(", and %s could not be read", count(unread, "lab"))
		}
		return Report{}, fmt.Errorf("%w: %s", ErrNoRun, why)
	}
	rep, err := matrix.BuildReport(repoRoot, in, found)
	if err != nil {
		return Report{}, err
	}
	d, err := declarationOf(repoRoot, in, found)
	if err != nil {
		return Report{}, err
	}
	out := Report{Latest: run == "", UnreadLabs: unread, Checks: []TaskCheck{}, Run: rep}
	for _, c := range rep.Code {
		out.Checks = append(out.Checks, TaskCheck{Task: c.Task, Check: checkOf(d, c)})
	}
	return out, nil
}

// checkOf is the kind of check c's tries were scored by. No trial records one, so
// it is read from what the run does hold: a task d, the run's declaration, gives
// hidden tests, or a result abcd measured or the host reported, which is a hidden
// tests' result. A task with none of these has no kind recorded.
func checkOf(d matrix.Declaration, c matrix.CodeReport) string {
	for _, t := range d.Tasks {
		if t.ID == c.Task && t.HiddenTests != "" {
			return checkHiddenTests
		}
	}
	for _, cell := range c.Cells {
		if cell.AbcdRan > 0 || cell.HostReported > 0 {
			return checkHiddenTests
		}
	}
	return checkNotRecorded
}

// eachRun calls visit with every run recorded in the repository's labs, and
// counts the labs that could not be listed. A repository with no commit has none.
func eachRun(repoRoot string, visit func(labID, run string)) (unread int, err error) {
	if has, err := hasCommit(repoRoot); err != nil || !has {
		return 0, err
	}
	ls, err := lab.List(repoRoot)
	if err != nil {
		return 0, err
	}
	unread = ls.Unparsed
	for _, l := range ls.Labs {
		if l.Missing {
			continue // its home is gone, and its runs with it
		}
		runs, err := lab.RecordFolders(repoRoot, l.ID, runRecord)
		if err != nil {
			unread++
			continue
		}
		for _, r := range runs {
			if runID.MatchString(r) {
				visit(l.ID, r)
			}
		}
	}
	return unread, nil
}

// hasCommit reports whether HEAD reaches a commit; a git that does not answer is
// an error, never read as none.
func hasCommit(repoRoot string) (bool, error) {
	sha, err := gitutil.RootCommit(repoRoot)
	return sha != "", err
}

// maxConfigBytes bounds the committed configuration file read for the setting.
const maxConfigBytes = 1 << 20

// HasCheck reports whether a try could be scored here: the configuration
// committed at HEAD sets experiment.check, or an earlier run had hidden tests.
// What the setting holds is read where a run is prepared, not here. A repository
// with no commit has neither.
func HasCheck(repoRoot string) (bool, error) {
	if has, err := hasCommit(repoRoot); err != nil || !has {
		return false, err
	}
	raw, ok, err := guard.FileAtCommit(repoRoot, "HEAD", ".abcd/config.json", maxConfigBytes)
	if err != nil {
		return false, fmt.Errorf("cannot read the configuration committed at HEAD: %w", err)
	}
	if ok {
		var c struct {
			Experiment struct {
				Check any `json:"check"`
			} `json:"experiment"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			return false, fmt.Errorf("the configuration committed at HEAD does not parse: %w", err)
		}
		if c.Experiment.Check != nil {
			return true, nil
		}
	}
	hidden := false
	_, err = eachRun(repoRoot, func(labID, run string) {
		if hidden {
			return
		}
		// A run that cannot be read has none that a task could be given.
		d, err := declarationOf(repoRoot, labID, run)
		hidden = err == nil && slices.ContainsFunc(d.Tasks, func(t matrix.Task) bool { return t.HiddenTests != "" })
	})
	return hidden, err
}

// declarationOf is the declaration run was started from, as the lab keeps it.
func declarationOf(repoRoot, labID, run string) (matrix.Declaration, error) {
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return matrix.Declaration{}, err
	}
	defer proc.Close()
	raw, err := proc.ReadState(run + "/declaration.json")
	if err != nil {
		return matrix.Declaration{}, err
	}
	var d matrix.Declaration
	if err := json.Unmarshal(raw, &d); err != nil {
		return matrix.Declaration{}, fmt.Errorf("the declaration of the run %s does not parse: %w", run, err)
	}
	return d, nil
}
