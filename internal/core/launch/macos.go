package launch

import "errors"

// The macos-suite row (iss-2612021227080192): the macOS suite's latest verdict
// on the default branch, so a cut learns of a red before it starts rather than
// from the release run after its pull request merged. The suite runs nightly and
// on demand; the verdict is read by the caller from what `abcd status` last kept
// of the forge's answer (claim.ReadMacOSSuite: a scheduled or dispatched run of
// the watched workflow, and its jobs), since the claim package reaches this one
// and this package reaches no network (adr-38). The caller hands in the reading;
// the row decides what it does to the cut.
//
// A macOS job that failed, timed out or was cancelled on its runner refuses the
// cut, wherever the run sat on the history: a failing test on the default branch
// is a failing test, and a job past its timeout-minutes arrives as cancelled. Such
// a red under two days old keeps refusing until a run that passed on HEAD's line
// comes after it. A green on HEAD or an ancestor of it, read from an ask of the
// forge under six hours old, passes. Everything else says only that the verdict
// is not known — a job no runner ever took, a run with no verdict or with no
// macOS job that did not succeed, none in two days, a reading that is missing,
// stale or unreadable, a green off HEAD's line, a pass asked for too long ago, a
// newer run still going — and warns, naming how old the reading is and the command that reads it again.
// Those warnings stay warnings where the repository makes the suite strict: the
// forge losing a runner, or a machine that has not asked lately, is no finding
// on the code being cut.

// gateMacOSSuite is the row's name.
const gateMacOSSuite = "macos-suite"

// The kinds of reading the row decides on. Every other kind the reader names
// (runner_lost, no_verdict, no_recent_run, not_on_head, asked_long_ago,
// running, jobs_unread, no_macos_jobs, unknown) is a doubt, and warns.
const (
	// MacOSPassed is a green on HEAD or an ancestor of it.
	MacOSPassed = "passed"
	// MacOSFailed is a macOS job that failed or timed out on its runner.
	MacOSFailed = "failed"
	// MacOSCancelled is a macOS job cancelled on its runner, as one past its
	// timeout-minutes or stopped by hand arrives.
	MacOSCancelled = "cancelled"
	// MacOSOff is no macOS verdict to read: no watched workflow, or none of its
	// jobs on a macOS runner.
	MacOSOff = "off"
)

// ErrMacOSSuiteFailed reports that the macOS suite failed a test, or was stopped,
// on a macOS runner in a run on the default branch under two days old, and no
// run has passed on HEAD's line since.
var ErrMacOSSuiteFailed = errors.New("the macOS suite failed or was stopped on a macOS runner in a recent run on the default branch, and no run has passed on HEAD's line since")

// MacOSSuitePreflight is the macOS suite's latest verdict as the caller read
// it: its kind and the line it is said by, which names the run, its commit and
// the ages the reading rests on.
type MacOSSuitePreflight struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// macOSNotMeasured is the row's detail on a path that reads no verdict.
const macOSNotMeasured = "the macOS suite's verdict is read by `launch --dry-run` and by `launch ship` before it writes; this render reads none"

// macOSSuiteRow is the row for pre, and whether a finding in it refuses: a
// failure refuses at the hard-fail tier, a pass is a hard-fail row with no
// finding, a doubt is a warn row with one, and no reading is a row that did not
// run.
func macOSSuiteRow(pre *MacOSSuitePreflight) (row GateSummary, refuses bool) {
	row = GateSummary{Name: gateMacOSSuite, Status: "ran"}
	switch {
	case pre == nil:
		row.Status, row.Detail = "not_measured", macOSNotMeasured
	case pre.Kind == MacOSOff:
		row.Status, row.Detail = "not_armed", pre.Text
	case pre.Kind == MacOSPassed:
		row.Tier, row.Detail = TierHardFail, pre.Text
	case pre.Kind == MacOSFailed || pre.Kind == MacOSCancelled:
		row.Tier, row.Detail = TierHardFail, pre.Text
		row.Findings = []GateFinding{{Detail: pre.Text}}
		refuses = true
	default:
		row.Tier, row.Detail = TierWarn, pre.Text
		row.Findings = []GateFinding{{Detail: pre.Text}}
	}
	return row, refuses
}
