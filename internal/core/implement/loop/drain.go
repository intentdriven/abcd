package loop

// drain.go is the drain run (itd-82; spc-2609212015054359 scope 4, 5 and 7): a
// loop over the ordered eligible set that hands each issue to the implement
// loop's issue key through Start, one lane at a time, reads each lane's
// outcome, routes every hand-back by its kind, and is bounded by the pace
// rule's window and by --max.
//
// The loop is driven by the host session (decision 5 on the parent), so a
// drain is too: each `abcd drain` performs one move and exits. It routes what
// the lane it opened last has come to, then opens the next issue's lane, or
// says why it opens none: the lane is still in progress (drive it with `abcd
// implement step`, adopt its pull request with `abcd implement adopt` when its
// work landed outside the loop, or end it with `--discard`), the window has elapsed (next_eligible_at is written), the
// cap is reached, or nothing eligible is left. The drain's own state is one
// file beside the runs, `.abcd/.work.local/run/drain.json`; each lane is an
// ordinary run the loop's own verbs drive.
//
// The classification is re-derived every invocation from the ledger
// (decision 8), so a field hand-back is flagged afresh each time and written
// nowhere; what the drain records is what it did: the lanes it opened and the
// lanes' hand-backs it routed, with the record change each made.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/github"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spotcheck"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DrainStateRel is the drain's state file, beside the runs. Its name is not a
// run id, so the run listing never reads it as one.
const DrainStateRel = RunRelDir + "/drain.json"

// drainFencedJudgeRel marks the awaited request as one a fenced run ended: it
// names the issue and the remedy's digest, so it marks that request alone. It
// is a file beside the state, because a hook may run a release that refuses a
// whole drain.json over a key it does not know.
const drainFencedJudgeRel = RunRelDir + "/drain-judge-fenced"

// maxFencedMarkBytes bounds drainFencedJudgeRel.
const maxFencedMarkBytes = 4096

// fencedMarkWait bounds what the read of drainFencedJudgeRel asks git: a hook
// reads the drain's state, so this question of it ends.
const fencedMarkWait = 10 * time.Second

func fencedMarkOf(j DrainJudging) string { return j.Issue + " " + j.RemedySHA256 + "\n" }

// writeFencedMark marks j as a fenced judge's request.
func writeFencedMark(repoRoot string, j DrainJudging) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, drainFencedJudgeRel, []byte(fencedMarkOf(j)), filePerm); err != nil {
		return fmt.Errorf("writing %s: %w", drainFencedJudgeRel, err)
	}
	return nil
}

// drainLockRel is the lock one drain invocation holds from its first read to
// its last write, so two drains never open two lanes. It is not the runs'
// lock, which Start takes inside it.
const drainLockRel = RunRelDir + "/drain.lock"

// DrainSchemaVersion is the newest drain state's shape, and the highest one
// this abcd reads. It is not the version every state is written at: that is
// writtenVersion's, the lowest one holding what the state carries.
//
// Version 2 added a route's pins and override to a routed judge's stored
// route: a judgement's route carries the pin and sealed configuration's
// SHA-256 of a pinned opencode run (`provider_pin`, `pin_config_sha256`), a
// route to a model on this machine its local pin, what its server reported
// and that it is local (`local_pin`, `local_served`, `local`), and the
// route record's `override`, as the run state's version 16 does. The field
// comes with the route record the two share; no drain flag sets it. Version
// 1 is its strict subset, read as a drain whose judge was pointed at no pin
// and carries no override, and written back at version 2; a file of version
// 1 carrying any of them is not one its version wrote, and is refused naming
// the key. v0.15.1 reads no version first, so it refuses a version-2 file as
// one that does not parse; releases after it that write version 1 refuse it
// as a newer abcd's before any strict decode.
//
// Version 3 added a judge fallback receipt's `spent`, as the run state's
// version 19 does (iss-2611021751406429): what a judge's launch killed past
// its time spent. Versions 1 and 2 are its strict subsets, read as a drain no
// killed judge fell back from, and written back at version 3; a file of
// version 2 or lower carrying it is refused naming it. Releases that write
// version 2 refuse a version-3 file as a newer abcd's before any strict
// decode.
//
// Version 4 is a drain that bundles issues (itd-2611201450052326), defined
// whole at once so no later step raises it again: the drain's `bundle_max`,
// the cap it started with, with its layer and origin; a lane's `bundle`, the
// members it took, and `split`, a bundle the drain split; the drain's
// `forming`, the bundle its moves are forming; and a lane's `ci_minutes`, the
// time its pull request's checks ran. Each is written only by the step that
// uses it. Version 3 and lower are its strict subsets, read as a drain that
// started with the bundled cap, its layer recorded as `bundled`, and opened
// no bundle, and written back at version 4; a file of version 3 or lower
// carrying any of them is refused naming it. Releases that write version 3
// refuse a version-4 file as a newer abcd's before any strict decode.
//
// Version 5 is a drain that holds its lanes in work to a limit
// (itd-2611251809580662 decision 2): the drain's `in_work_max`, the limit it
// started with, with its layer and origin (drain_inwork.go). Version 4 and
// lower are its strict subsets, read as a drain that started with the bundled
// limit of one lane in work, its layer recorded as `bundled`, and written back
// at version 5; a file of version 4 or lower carrying it is refused naming
// it. Releases that write version 4 refuse a version-5 file as a newer abcd's
// before any strict decode.
//
// Version 6 is a drain that waits on a connected review
// (spc-2612281014127771): `waiting` says `review`. It is written only while
// the state carries that wait; every other state is written at version 5, as
// before (dcn-2612300440314542), so the installed release, which refuses a
// later version before any strict decode, still reads it. A file of version 5
// or lower saying `review` is refused naming it; a version-6 file without the
// wait is read, and written back at 5.
const DrainSchemaVersion = 6

// drainSchemaVersionUnreviewed is the drain state's version without a wait on
// a connected review: what every state but one with that wait is written at.
const drainSchemaVersionUnreviewed = 5

// drainSchemaVersionUnworked is the drain state's version before the limit on
// lanes in work: read, never written.
const drainSchemaVersionUnworked = 4

// drainSchemaVersionUnbundled is the drain state's version before bundles:
// read, never written.
const drainSchemaVersionUnbundled = 3

// drainSchemaVersionUnspent is the drain state's version before a judge
// fallback receipt's spend: read, never written.
const drainSchemaVersionUnspent = 2

// drainSchemaVersionUnpinned is the drain state's version before a judge
// route's pins: read, never written.
const drainSchemaVersionUnpinned = 1

// maxDrainStateBytes caps the drain state read.
const maxDrainStateBytes = 4 << 20

// StageDrain is the refusal stage of the drain run.
const StageDrain = "drain"

// Why a drain ended.
const (
	// DrainStoppedCap: the drain opened --max lanes.
	DrainStoppedCap = "cap"
	// DrainStoppedEmpty: no eligible issue is left that this drain has not
	// taken, held by another or not; with held work left the drain waits
	// (drain_wait.go).
	DrainStoppedEmpty = "empty"
	// DrainStoppedOutage (outage.go): the run gave up on a lost connection.
	// DrainStoppedOrigin (drain_origin.go): the drain gave up waiting on
	// origin, which no move could read through the outage schedule.
)

// The outcomes of a lane the drain opened, as the drain reads its run.
const (
	DrainLaneInProgress = "in-progress"
	// DrainLanePullRequest: the landing opened the lane's pull request and
	// armed it or left it open; the merge is a person's gate.
	DrainLanePullRequest = "pull-request"
	DrainLaneHandedBack  = "handed-back"
	// DrainLaneDone: the run is complete.
	DrainLaneDone = "done"
	// DrainLaneHalted is a lane a person's stop halted, which a drive passed over: it
	// waits for an explicit take-over, and the drain goes on to other work.
	DrainLaneHalted = "halted"
	// DrainLaneTakenOver is such a lane once a person has taken its run over: the run is
	// theirs to drive, and the drain leaves it to them.
	DrainLaneTakenOver = "taken-over"
)

// The routes a hand-back takes, by kind (scope 5).
const (
	// RoutePromoted: a user moment an earlier release's drain promoted to an
	// intent draft with `capture promote`. A drain now promotes nothing
	// (dcn-2612161143490004, dcn-2612161203110730): a user moment routes home with what to look at
	// written as the open issue's handed_back:. The route is kept so a
	// drain's state an earlier release wrote still reads.
	RoutePromoted = "promoted"
	// RouteDecisionRecord: a rule about trust or safety, flagged as needing a
	// decision record with the question stated, in the summary and as the
	// `decision_needed:` marker on the open issue (itd-82 decision 10), which
	// is the only write; nothing is minted.
	RouteDecisionRecord = "decision-record"
	// RouteRule: above the rule's severity, outside its categories, or held
	// by another of its rules; flagged naming the rule.
	RouteRule = "rule"
	// RouteHome: anything else, flagged with the home the decision belongs in.
	RouteHome = "home"
)

// DrainState is one drain, between invocations.
type DrainState struct {
	SchemaVersion int       `json:"schema_version"`
	StartedAt     time.Time `json:"started_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	// Rule is the decision record the rule was read from when the drain began.
	Rule string `json:"rule"`
	// Max is the cap on lanes the drain opens; 0 is all (the default).
	Max int `json:"max"`
	// Pace is the pace the drain started on; its window and pause bound the
	// drain as they bound a run.
	Pace            *Pace        `json:"pace"`
	WindowStartedAt *time.Time   `json:"window_started_at,omitempty"`
	NextEligibleAt  *time.Time   `json:"next_eligible_at,omitempty"`
	Lanes           []DrainLane  `json:"lanes"`
	HandBacks       []DrainRoute `json:"hand_backs"`
	// Judging is the host judgement the drain awaits before it opens the next
	// issue's lane (scope 3), and Judgements every answer it has taken.
	Judging    *DrainJudging    `json:"judging,omitempty"`
	Judgements []DrainJudgement `json:"judgements,omitempty"`
	// JudgeFallbacks are the receipts of every routed judgement a runner did
	// not answer, each left to the host's request (drain_judge.go). None names
	// a `place`, which a lane's review's receipt alone does (judgePlaced).
	JudgeFallbacks []runner.FallbackReceipt `json:"judge_fallbacks,omitempty"`
	// Lapsed are the judgement requests dropped unanswered once the hold the
	// drain took for them lapsed, the latest last; their issues are asked
	// again only once a cool-down has passed, and then only after the
	// drain's other eligible work (drain_hold.go).
	Lapsed []DrainLapse `json:"lapsed,omitempty"`
	// PendingHandBacks are the hand-backs a yes routed whose tombstone the
	// move could not publish (drain_pending.go); each is published over the
	// issue's next release on origin, and carried into the next drain.
	PendingHandBacks []DrainPendingHandBack `json:"pending_hand_backs,omitempty"`
	// Stopped says why the drain ended, and EndedAt when; empty while it runs.
	Stopped string     `json:"stopped,omitempty"`
	EndedAt *time.Time `json:"ended_at,omitempty"`
	// OriginWait is the wait on origin a move that could not read it began
	// (drain_origin.go); nil while origin answers.
	OriginWait *DrainOriginWait `json:"origin_wait,omitempty"`
	// WaitingUntil is when a drain waiting at its holder's cap, on work others
	// hold alone or on a connected review looks again, and Waiting which of
	// those it waits on (DrainWaitCap, DrainWaitHeld, DrainWaitReview); both
	// empty otherwise. It is kept apart from NextEligibleAt, so a wait never
	// resets the pace window (drain_wait.go).
	WaitingUntil *time.Time `json:"waiting_until,omitempty"`
	Waiting      string     `json:"waiting,omitempty"`
	// Skips are the issues and paths a person holds back for now, each with
	// its reason; the list clears when the drain ends, unless a drive carries
	// it into its next drain (drain_skip.go, drainGoesOn).
	Skips []DrainSkip `json:"skips,omitempty"`
	// BundleMax is drain.bundle_max as the drain started with it, the layer
	// and origin it came from: the most issues one lane takes. A running
	// drain keeps it, whatever the files say by then (drain_bundle.go). Nil
	// reads as the bundled cap.
	BundleMax *PaceValue `json:"bundle_max,omitempty"`
	// InWorkMax is drain.in_work_max, or --in-work, as the drain started
	// with it, the layer and origin it came from: the most lanes the drain
	// holds in work at once. A running drain keeps it, whatever the files
	// say by then (drain_inwork.go). Nil reads as the bundled one.
	InWorkMax *PaceValue `json:"in_work_max,omitempty"`
	// Forming is the bundle the drain's moves are forming, its lead and the
	// members judged so far, each with its hold; nil while none forms.
	Forming *DrainForming `json:"forming,omitempty"`
}

// DrainForming is a bundle the drain is forming across its moves: the lead,
// whose judgement answered no, and each member a judgement has taken since,
// with the hold the drain took on each to judge it.
type DrainForming struct {
	Lead    string               `json:"lead"`
	Hold    *DrainHold           `json:"hold,omitempty"`
	Members []DrainFormingMember `json:"members"`
}

// DrainFormingMember is one member of a forming bundle and its hold.
type DrainFormingMember struct {
	Issue string     `json:"issue"`
	Hold  *DrainHold `json:"hold,omitempty"`
}

// DrainLane is one issue the drain handed to a lane.
type DrainLane struct {
	Issue    string    `json:"issue"`
	RunID    string    `json:"run_id"`
	OpenedAt time.Time `json:"opened_at"`
	Outcome  string    `json:"outcome"`
	PR       int       `json:"pr,omitempty"`
	// Bundle is the members the lane took beside its issue, the lead; empty
	// for a lane of one issue. Split marks a bundle the drain split after it
	// failed, its issues taken up again alone.
	Bundle []string `json:"bundle,omitempty"`
	Split  bool     `json:"split,omitempty"`
	// CIMinutes is the time the lane's merged pull request's checks ran, in
	// minutes; nil until it is read.
	CIMinutes *float64 `json:"ci_minutes,omitempty"`
}

// DrainRoute is one hand-back and where it went.
type DrainRoute struct {
	Issue string `json:"issue"`
	// From is "lane" for a lane's hand-back, "judgement" for the host
	// judgement's before any lane opened, "reservation" for an issue the
	// drain could not reserve (its found_at names no path), "field" for the
	// rule's.
	From  string `json:"from"`
	Kind  string `json:"kind"`
	Route string `json:"route"`
	// Draft is the intent draft an earlier release's promotion made; Question the question a
	// decision-record flag states; Rule the rule a field hand-back names; Home
	// the home a flag names.
	Draft    string `json:"draft,omitempty"`
	Question string `json:"question,omitempty"`
	Rule     string `json:"rule,omitempty"`
	Home     string `json:"home,omitempty"`
	Reason   string `json:"reason"`
	// Wrote is the record change the route made, in words; "nothing" for a
	// flag.
	Wrote string     `json:"wrote"`
	At    *time.Time `json:"at,omitempty"`
	// Blob is the blob id of the issue's record on origin's default branch
	// when the hand-back was routed, "" without origin: once that record
	// changes, the drain takes the issue up again (drain_readmit.go).
	Blob string `json:"blob,omitempty"`
}

// DrainOptions are the drain's own flags.
type DrainOptions struct {
	// Max is --max as typed; 0 when not given, which is all.
	Max int
	// InWork is --in-work as typed: the most lanes a drain beginning now
	// holds in work, 1 to MaxInWorkMax; 0 when not given, which reads the
	// repository's figure (drain_inwork.go).
	InWork int
	// Judgement is --judgement: the path of the host's answer to the
	// judgement the drain awaits; empty when not given.
	Judgement string
	// Transcripts is where a routed judge's transcript lands
	// (drain_judge.go); nil leaves the judgement on the host's request,
	// routed or not.
	Transcripts runner.TranscriptStore
	// JudgeTimeout bounds one routed judgement; drainJudgeTimeout when zero.
	JudgeTimeout time.Duration
	// Context ends the move's routed judge: the front door ends it on an
	// interrupt or a termination. context.Background when nil.
	Context context.Context
	// PassOver says why an issue, given its id and found_at, is passed over
	// rather than opened; "" opens it. Nil passes nothing over.
	PassOver func(id, foundAt string) string
	// JudgeOutcome, when set, receives what became of a routed judgement.
	JudgeOutcome *JudgeOutcome
	// AskJudgeAgain asks the routed judge once per move rather than once per
	// request: a terminal drive has no host for the request to fall to, so a
	// judge that did not answer is asked again (terminal.go).
	AskJudgeAgain bool
	// KeepWaiting keeps waiting on origin, and on an outage the shared run gave
	// up on, for as long as the caller lasts: a drive under --until has a bound
	// of its own, so neither ends the drain (terminal.go).
	KeepWaiting bool
	// Skip are --skip's targets, issue ids or paths, held back for now with
	// SkipReason, --reason; Unskip are --unskip's, taken off the list
	// (drain_skip.go).
	Skip       []string
	SkipReason string
	Unskip     []string
	// PassedLanes are the run ids of lanes a drive passed over this run, each a run
	// whose file states another schema version that the drive may not save
	// (terminal.go): the move writes nothing for such a lane, neither halting it
	// under a stop, admitting, pacing, renewing, finishing nor handing it back as
	// stuck, never picks it as the lane in progress, and does not stop the drain at
	// its cap or as empty while one is in progress, so a later drive takes it up.
	// The outage and origin stops end the drain as before. Held in the drive's
	// memory alone, never written.
	PassedLanes []string
	// LeftToSession are the run ids among PassedLanes of lanes whose connected
	// review a session sends (connected_drive.go). Held in the drive's memory
	// alone.
	LeftToSession []string
	// SetAside are the run ids among PassedLanes of lanes the drive set aside, since each
	// waited the stuck bound's minutes on what the drive cannot end (terminal.blocked),
	// rather than for its file's version: the move names them so, as lanes the drive
	// tries again, not as lanes it may not save. Held in the drive's memory alone.
	SetAside []string
	// PassedLeads are the leads of bundles whose start was refused this run of
	// a drive, each with why: every move after passes such a lead over before
	// anything is pushed or asked over it, and forms no bundle with it, as the
	// move that passed it did (DrainResult.passedLeads). A lead another held
	// counts as held work, so the drain waits on it as the single path does,
	// and the drive takes it off once that wait ends, so the move after looks
	// again (retryHeldLeads). Held in the drive's memory alone, never written.
	PassedLeads []DrainPassedLead
	// RecordsOutside keeps the move's hand-back records outside the checkout
	// (spc-2611251808377435 step 3): a user moment's handed_back: line and a
	// trust rule's decision_needed: marker are each written as a note in the
	// account's own abcd folder instead, and routed home (drain_notes.go).
	// The drive's front door sets it; a move made without it, a person's own
	// or their host session's, takes those notes in.
	RecordsOutside bool
	// NoNewLanes is set by a drive asked to stop after the lane in hand
	// (TerminalOptions.AfterLane): the move opens no lane, asks no new
	// judgement and begins no drain, and goes on driving the lane in work. It
	// neither changes the drain's state for the ask nor ends the drain, so
	// the next drive carries it on; a move that holds no lane in work says so
	// by naming none (DrainResult.Lane), as at the drive's cap. Held in the
	// drive's memory alone, as PassedLanes is, never written.
	NoNewLanes bool
	// driveEnds is set by a terminal drive, which sweeps on its own at its
	// own end (terminal.go), so a move that ends the drain does not sweep
	// for it as well (autosweep.go).
	driveEnds bool
	// driveCapped is set by a drive whose lanes have reached its own cap
	// (TerminalOptions.MaxLanes): the move opens no lane, and once no lane is
	// in work the drain ends at its cap, which ends the drive.
	driveCapped bool
	// paceNewOnly gives the pace flags (Options.Pace, SubAgents, FixRounds)
	// to a drain this move begins, and none to a drain in progress: a drive
	// keeps the flags its start was given for every drain it begins, and
	// must not repace a drain whose pace a person may have changed since.
	paceNewOnly bool
	// carrySkips has a drain this move begins take the skip list the ended
	// drain's state left: a drive's skips last for the drive, not the drain
	// (spc-2611251810508418 step 4). Set only by the drive that ended it.
	carrySkips bool
	// waitsOnEmpty is set by a drive with an end time, which waits on an
	// empty ledger and begins the next drain itself rather than end
	// (spc-2611251810508418 step 5).
	waitsOnEmpty bool
}

// driveAliveLockRel is the lock a drive holds from before it writes its first
// state to its end (RunTerminal). The kernel lets it go when the drive's process
// ends however it ends, and at a re-execution, so a move that cannot take it at
// once knows a drive is alive in the checkout, and asks no process table.
const driveAliveLockRel = RunRelDir + "/drive-alive.lock"

// drainKeptRel names the ended drain whose skip list a drive keeps: that drain's
// start, written under the drain's lock by the move that ended it with the list
// kept (drainGoesOn, or a drain that took a kept list), so it is in place before
// any other move can read the ended state. The next drive removes it as it
// starts (retireDrainKept).
const drainKeptRel = RunRelDir + "/drain-kept"

// writeDrainKept names the drain that started at startedAt as the one whose
// skip list a drive keeps (drainKeptRel).
func writeDrainKept(repoRoot string, startedAt time.Time) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	return fsutil.WriteFileAtomicInRoot(root, drainKeptRel, []byte(startedAt.UTC().Format(time.RFC3339Nano)+"\n"), filePerm)
}

// startDrainLockWaitLine is the line a drive's start says, once, when another
// move holds the drain's lock as it would retire the marker.
const startDrainLockWaitLine = "another move holds this checkout's drain lock; the drive waits for it to finish before it starts"

// startRetireMax bounds how long a drive's start waits on the drain's lock to
// retire the marker. A move holds that lock across its fetch of origin and its
// pushes, which take seconds; one that holds it this long is stuck.
const startRetireMax = 30 * time.Minute

// retireDrainKept removes drainKeptRel under the drain's lock as a drive
// starts, before the drive takes its own lock (driveAliveLockRel), and only
// when no drive is alive in the checkout. The marker names a drain a drive
// before this one went on past, ended or dead since, and the new drive carries
// no list of it, so until one of its own drains ends no ended drain is its to
// keep. A move that takes the drain's lock after it finds no marker, so none
// reads an earlier drive's marker over the drive that then takes its lock. A
// drive alive here keeps its marker, and left reports it: a start that then
// wins the drive's lock, that drive having ended since, retires again before it
// runs (RunTerminal). A move from another terminal holding the drain's lock is
// waited out, the wait said once, until the lock is let go, the context ends, a
// stop comes, or the drive's end time or startRetireMax passes. It returns the
// drive's end when the wait ended it before it started, and "" when the start
// goes on. A marker it cannot remove, and a drain lock that is not a plain
// file, are refused with what to do.
func retireDrainKept(ctx context.Context, repoRoot string, o TerminalOptions) (ended string, left bool, err error) {
	deadline := o.Options.now().Add(startRetireMax)
	if !o.Until.IsZero() && o.Until.Before(deadline) {
		deadline = o.Until
	}
	said := false
	for {
		left = false
		err := fsutil.WithFileLock(filepath.Join(repoRoot, filepath.FromSlash(drainLockRel)), lockTimeout, func() error {
			if driveAlive(repoRoot) {
				left = true
				return nil
			}
			root, err := os.OpenRoot(repoRoot)
			if err != nil {
				return fmt.Errorf("opening the checkout: %w", err)
			}
			defer root.Close()
			if err := root.Remove(drainKeptRel); err != nil && !errors.Is(err, os.ErrNotExist) {
				return refuse(StageDrain, "", "", fmt.Sprintf("the drive cannot remove %s, which names the drain an earlier drive kept: %v", drainKeptRel, err),
					"remove "+drainKeptRel+" from the checkout; the drive writes it as a file")
			}
			return nil
		})
		if errors.Is(err, fsutil.ErrLockPathUnsafe) {
			return "", false, refuse(StageDrain, "", "", "the drive cannot take the drain's lock: "+err.Error(), unsafeLockRemedy(drainLockRel))
		}
		if !errors.Is(err, fsutil.ErrLockContention) {
			return "", left, err
		}
		if !said && (o.Say != nil || o.Event != nil) {
			sayBeforeStart(o, startDrainLockWaitLine)
			said = true
		}
		select {
		case <-ctx.Done():
			return TerminalKilled, false, nil
		case <-o.Stop:
			return TerminalStopped, false, nil
		default:
		}
		if now := o.Options.now(); !now.Before(deadline) {
			if !o.Until.IsZero() && !now.Before(o.Until) {
				return TerminalUntil, false, nil
			}
			return "", false, contend(StageDrain, "", "", fmt.Sprintf("another move held this checkout's drain lock for the %s a drive's start waits on it", startRetireMax), "back off and retry")
		}
	}
}

// unsafeLockRemedy is the remedy for a lock at rel that is a link or not a
// plain file: abcd makes each lock itself, so whatever stands there goes.
func unsafeLockRemedy(rel string) string {
	return "remove the link at " + rel + " (or whatever is there that is not a plain file); abcd makes the lock itself"
}

// drainKeptFor reports whether drainKeptRel names the drain that started at
// startedAt. A file that is absent or unreadable names none.
func drainKeptFor(repoRoot string, startedAt time.Time) bool {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false
	}
	defer root.Close()
	data, err := fsutil.ReadGuardedInRoot(root, drainKeptRel, 128)
	if err != nil {
		return false
	}
	at, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(data)))
	return err == nil && at.Equal(startedAt)
}

// driveAlive reports whether a drive holds driveAliveLockRel: the lock cannot
// be taken at once. A lock taken is let go at once; one that cannot be opened
// is no drive's.
func driveAlive(repoRoot string) bool {
	err := fsutil.WithFileLock(filepath.Join(repoRoot, filepath.FromSlash(driveAliveLockRel)), 0, func() error { return nil })
	return errors.Is(err, fsutil.ErrLockContention)
}

// keptSkipMove is a --skip or --unskip made over an ended drain whose skip
// list a drive alive in the checkout keeps for the next drain it begins
// (drainKeptRel, driveAlive): the move changes that list in the ended state and
// begins no drain, plans nothing and pushes nothing, so the drive's next drain
// takes the list as it now stands.
func keptSkipMove(repoRoot string, st DrainState, d DrainOptions, now time.Time) (DrainResult, error) {
	if _, err := applySkips(&st, d, now); err != nil {
		return DrainResult{}, err
	}
	if err := writeDrain(repoRoot, st); err != nil {
		return DrainResult{}, err
	}
	targets := make([]string, 0, len(st.Skips))
	for _, s := range st.Skips {
		targets = append(targets, s.Target)
	}
	held := "it now holds nothing back"
	if len(targets) > 0 {
		held = "it now holds back " + strings.Join(targets, ", ")
	}
	res := DrainResult{State: DrainStateRel, Rule: st.Rule, Max: st.Max, Pace: st.Pace, Lanes: st.Lanes, HandBacks: st.HandBacks,
		Judgements: st.Judgements, Routed: []DrainRoute{}, Passed: []Excluded{}, Finished: []DrainFinished{}, Parked: []DrainParked{},
		Stopped: st.Stopped, Complete: true, PendingHandBacks: st.PendingHandBacks, Skips: st.Skips,
		Next: fmt.Sprintf("the drain ended (%s) and the drive running in this checkout keeps its skip list for the next drain it begins, so this move changed that list and began no drain: %s", st.Stopped, held)}
	if res.Judgements == nil {
		res.Judgements = []DrainJudgement{}
	}
	return res, nil
}

// clearKeptSkips clears the skip list an ended drain's state kept for a drive
// that went on past it (drainGoesOn), as that drive ends: the list lasts for
// the drive, so the next start holds no skip it was not given. A drain in
// progress keeps its list, which clears when that drain ends, as any drain's
// does. It takes the drain's lock, which the drive's end never holds: the
// drive ends between its moves, each of which takes and lets go of the lock
// inside Drain. A move from another terminal holding it leaves the list, which
// no later move takes once the drive is gone (driveAlive).
func clearKeptSkips(repoRoot string) error {
	err := fsutil.WithFileLock(filepath.Join(repoRoot, filepath.FromSlash(drainLockRel)), lockTimeout, func() error {
		st, live, err := readDrain(repoRoot)
		if err != nil || live || st.Stopped == "" || len(st.Skips) == 0 {
			return err
		}
		st.Skips = nil
		return writeDrain(repoRoot, st)
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return contend(StageDrain, "", "", "another drain is moving in this checkout", "back off and retry")
	}
	return err
}

// drainGoesOn reports whether a drive goes on past a drain that ends as
// stopped says, beginning the next itself, so the ended drain keeps its skip
// list for the next to take: at its own cap, or with nothing eligible under
// the drive's end time, while the drive's cap is not reached (terminal.go).
func (d DrainOptions) drainGoesOn(stopped string) bool {
	if !d.driveEnds || d.driveCapped {
		return false
	}
	return stopped == DrainStoppedCap || (stopped == DrainStoppedEmpty && d.waitsOnEmpty)
}

// passedLane reports whether the drive passed the lane of runID over this run.
func (d DrainOptions) passedLane(runID string) bool {
	return slices.Contains(d.PassedLanes, runID)
}

// withoutPassed is st less the lanes the drive passed over, for the acts over its
// lanes in progress that save: the drain's own record keeps them.
func (st DrainState) withoutPassed(d DrainOptions) DrainState {
	if len(d.PassedLanes) == 0 {
		return st
	}
	st.Lanes = slices.DeleteFunc(slices.Clone(st.Lanes), func(l DrainLane) bool { return d.passedLane(l.RunID) })
	return st
}

// unrenewed are the lanes the drive passed over whose reservations it renews no
// further: every one but a lane left to a session for its connected review
// (LeftToSession), which the drive renews like its other lanes.
func (d DrainOptions) unrenewed() []string {
	return slices.DeleteFunc(slices.Clone(d.PassedLanes), func(id string) bool { return slices.Contains(d.LeftToSession, id) })
}

// withoutUnrenewed is st less those lanes, for the renewal of its lanes in
// progress: the drain's own record keeps them.
func (st DrainState) withoutUnrenewed(d DrainOptions) DrainState {
	left := d.unrenewed()
	if len(left) == 0 {
		return st
	}
	st.Lanes = slices.DeleteFunc(slices.Clone(st.Lanes), func(l DrainLane) bool { return slices.Contains(left, l.RunID) })
	return st
}

// DrainPassedLead is a bundle's lead whose start was refused, as a drive keeps
// it passed over: the pass-over, and whether another's hold refused it.
type DrainPassedLead struct {
	Excluded
	Contention bool
}

// passedLead is the pass-over the drive keeps for id as a bundle's lead, and
// whether it keeps one (DrainOptions.PassedLeads).
func (d DrainOptions) passedLead(id string) (DrainPassedLead, bool) {
	i := slices.IndexFunc(d.PassedLeads, func(e DrainPassedLead) bool { return e.ID == id })
	if i < 0 {
		return DrainPassedLead{}, false
	}
	return d.PassedLeads[i], true
}

// passLeads keeps the leads res passed over in d, for every move after, and
// returns those it did not keep already.
func (d *DrainOptions) passLeads(res DrainResult) []DrainPassedLead {
	var out []DrainPassedLead
	for _, p := range res.passedLeads {
		if _, ok := d.passedLead(p.ID); !ok {
			d.PassedLeads = append(d.PassedLeads, p)
			out = append(out, p)
		}
	}
	return out
}

// retryHeldLeads takes off d the leads another held, once the drive's wait on
// held work has ended: the move after looks again and takes such a lead up if
// it was freed, as the single path's does (drain_wait.go).
func (d *DrainOptions) retryHeldLeads() {
	d.PassedLeads = slices.DeleteFunc(d.PassedLeads, func(p DrainPassedLead) bool { return p.Contention })
}

// passedInProgress are the lanes of st in progress that the drive passed over.
func passedInProgress(st DrainState, d DrainOptions) []DrainLane {
	var out []DrainLane
	for _, l := range st.Lanes {
		if l.Outcome == DrainLaneInProgress && d.passedLane(l.RunID) {
			out = append(out, l)
		}
	}
	return out
}

// DrainResult is one drain invocation's summary.
type DrainResult struct {
	State string `json:"state"`
	// Started is true when this invocation began a new drain.
	Started  bool     `json:"started"`
	Rule     string   `json:"rule"`
	Loosened []string `json:"loosened"`
	Order    string   `json:"order"`
	Max      int      `json:"max"`
	Pace     *Pace    `json:"pace"`
	// Lanes are every lane the drain opened, with its outcome as last read.
	Lanes []DrainLane `json:"lanes"`
	// Lane is the lane in progress after this call, if any.
	Lane *DrainLane `json:"lane"`
	// Start is the run this call started, when it opened a lane.
	Start *StartResult `json:"start"`
	// Routed are the hand-backs this call routed; HandBacks every one the
	// drain has routed; Flags the rule's hand-backs over the ledger as this
	// call read it, each naming its rule, written nowhere, less the issues
	// this drain marked itself, or an earlier release's drain promoted
	// (fieldFlags).
	Routed    []DrainRoute `json:"routed"`
	HandBacks []DrainRoute `json:"hand_backs"`
	Flags     []DrainRoute `json:"flags"`
	// Judging is the host judgement the drain awaits after this call, if any;
	// Judged the answer this call took; Judgements every answer the drain
	// has taken, each with whether it decided the issue's disposition.
	Judging    *DrainJudging    `json:"judging"`
	Judged     *DrainJudgement  `json:"judged,omitempty"`
	Judgements []DrainJudgement `json:"judgements"`
	// Passed are eligible issues this call did not take, each with why.
	Passed         []Excluded             `json:"passed"`
	Dispositions   []capture.DrainVerdict `json:"dispositions"`
	NextEligibleAt *time.Time             `json:"next_eligible_at"`
	// WaitingUntil is when a drain waiting at the cap, on held work alone or on
	// a connected review looks again, and Waiting which it waits on
	// (drain_wait.go).
	WaitingUntil *time.Time `json:"waiting_until"`
	Waiting      string     `json:"waiting,omitempty"`
	Stopped      string     `json:"stopped,omitempty"`
	Complete     bool       `json:"complete"`
	// Finished are the merged lanes this call took the landing's last step
	// for, outside the window clock (drain_finish.go).
	Finished []DrainFinished `json:"finished"`
	// Parked are the lanes parked at land whose head is not on the default
	// branch, each as its pull request read (drain_finish.go).
	Parked []DrainParked `json:"parked"`
	// Counts are the drain's totals as this call leaves it (scope 8).
	Counts DrainCounts `json:"counts"`
	Next   string      `json:"next"`
	// Origin is the view of origin's default branch this move planned from,
	// and OriginWait the wait a move that could not read it is in
	// (drain_origin.go); both nil in a checkout with no remote named origin.
	Origin     *DrainOrigin     `json:"origin,omitempty"`
	OriginWait *DrainOriginWait `json:"origin_wait,omitempty"`
	// PendingHandBacks are the hand-backs routed and not yet published on
	// origin, as this call leaves them (drain_pending.go).
	PendingHandBacks []DrainPendingHandBack `json:"pending_hand_backs,omitempty"`
	// Skips is the drain's skip list as this call leaves it: empty once the
	// drain has ended, which clears it (drain_skip.go).
	Skips []DrainSkip `json:"skips"`
	// Connected are the lanes whose connected review waits or is held, which
	// take no place among the lanes in work (connected_drain.go).
	Connected []DrainConnected `json:"connected,omitempty"`
	// InWork is the drain's lanes in work against its limit as this call
	// leaves them, and Held the person's live reservations against their
	// ceiling, when the move's view could tell them (nil otherwise)
	// (drain_inwork.go).
	InWork LanesInWork `json:"in_work"`
	Held   *HeldCount  `json:"held,omitempty"`
	// passedOnly are the lanes in progress a drive passed over, set when they are
	// all the drain has left: it would have stopped at its cap or as empty, and
	// stays open for them instead (DrainOptions.PassedLanes).
	passedOnly []DrainLane
	// passedLeads are the leads of the bundles this move passed over when
	// their start was refused, each with why, which a drive keeps
	// (DrainOptions.PassedLeads); a lead whose found_at moved is not among
	// them, since the next move reserves it again on its new path.
	passedLeads []DrainPassedLead
	// TakenIn are the routes among Routed this move made from the hand-back
	// notes a drive kept outside the checkout, and NotesLeft one line for
	// each note it left unread, which the front door says on stderr
	// (drain_notes.go); neither is in the JSON, which names the routes in
	// routed.
	TakenIn   []DrainRoute `json:"-"`
	NotesLeft []string     `json:"-"`
}

// DrainCounts are the drain's totals (itd-82 scope 8): its lanes by outcome,
// the pull requests they opened, its hand-backs by route, the rule's flags,
// the host judgements, the issues this call passed over, and the spend.
type DrainCounts struct {
	LanesOpened int `json:"lanes_opened"`
	InProgress  int `json:"in_progress"`
	// PullRequests are the lanes whose landing opened a pull request, done
	// or not; whether one merged is a person's gate, and not counted.
	PullRequests    int `json:"pull_requests"`
	LanesHandedBack int `json:"lanes_handed_back"`
	// Promotions, DecisionRecords and Homes are the hand-backs the drain
	// routed, from its lanes and from the host judgement, by route.
	// Promotions counts only what an earlier release's drain promoted: a
	// drain now routes a user moment home (dcn-2612161143490004, dcn-2612161203110730).
	Promotions      int `json:"promotions"`
	DecisionRecords int `json:"decision_records"`
	Homes           int `json:"homes"`
	// RuleFlags are the rule's hand-backs over the ledger as this call read it,
	// less the issues this drain marked itself, which DecisionRecords counts,
	// and those an earlier release's drain promoted, which Promotions counts.
	RuleFlags  int        `json:"rule_flags"`
	Judgements int        `json:"judgements"`
	Passed     int        `json:"passed"`
	Spend      DrainSpend `json:"spend"`
	// HandBacksByPR are the hand-backs per pull request the drain's lanes
	// opened (itd-2610301750162657): one entry for each pull request, in the
	// order its lane opened, none left out for having no hand-back.
	// HandBacksNoPR counts the hand-backs no pull request carries: the
	// judgement's, a reservation's, a field hand-back's, and a lane's that
	// opened none.
	HandBacksByPR []DrainPRHandBacks `json:"hand_backs_by_pr"`
	HandBacksNoPR int                `json:"hand_backs_without_pr"`
}

// DrainPRHandBacks is one pull request's hand-backs: its lane's issue, how
// many hand-backs its lane routed and their kinds, each named once, in the
// order first routed.
type DrainPRHandBacks struct {
	PR        int      `json:"pr"`
	Issue     string   `json:"issue"`
	HandBacks int      `json:"hand_backs"`
	Kinds     []string `json:"kinds"`
}

// DrainSpend is what the drain's lanes have spent, in agent runs, the unit the
// budget check estimates a run in: each implementer's receipt the loop
// verified (the implement stage's, each fix round's, a hand-back's) and each
// validator's return it parsed a verdict from. No runner reports tokens or
// money, so neither is counted. Unread names a lane's run whose state could
// not be read, which makes the counts a floor.
type DrainSpend struct {
	AgentRuns    int      `json:"agent_runs"`
	Implementers int      `json:"implementers"`
	Validators   int      `json:"validators"`
	Unread       []string `json:"unread"`
}

// Drain performs one move of the drain run: it begins a drain when none is in
// progress, honours the window clock, routes the last lane's outcome, and
// opens the next eligible issue's lane, or says why it opens none. A drain
// without the repository's rule is refused before anything is written.
//
// A move that finished a merged lane (finishMerged), or that ended the drain,
// then sweeps on its own once (autosweep.go), the sweep's line joining the
// move's Next; a drive's move that ends the drain leaves that to the drive's
// own end. A refused move sweeps nothing, and the sweep never refuses one.
func Drain(repoRoot string, o Options, d DrainOptions) (DrainResult, error) {
	res, err := drainOnce(repoRoot, o, d)
	if err != nil {
		return res, err
	}
	finished := slices.ContainsFunc(res.Finished, func(f DrainFinished) bool { return f.Done })
	if finished || (res.Complete && !d.driveEnds) {
		res.Next = joinNext(res.Next, autoSweep(d.Context, o.sweepStop, repoRoot))
	}
	return res, nil
}

// drainOnce is Drain's one move, under the drain's lock, before any sweep.
func drainOnce(repoRoot string, o Options, d DrainOptions) (DrainResult, error) {
	if d.Max < 0 {
		return DrainResult{}, refuse(StageDrain, "", "", fmt.Sprintf("--max %d is not a number of lanes", d.Max),
			"give --max a whole number of lanes, 1 or more, or leave it out to drain all")
	}
	if d.InWork != 0 {
		if err := checkInWorkMax(d.InWork); err != nil {
			return DrainResult{}, refuse(StageDrain, "", "", fmt.Sprintf("--in-work %d: %v", d.InWork, err), inWorkMaxForm)
		}
	}
	flags, err := parsePaceFlags(o.Pace, o.SubAgents, o.FixRounds)
	if err != nil {
		return DrainResult{}, err
	}
	if err := checkSkips(d); err != nil {
		return DrainResult{}, err
	}
	// The rule first: a repository without its own record is refused before
	// anything else is read or written (criterion 11). The ledger is read
	// under the lock, from origin's default branch (drain_origin.go).
	rule, err := drainrule.Load(repoRoot)
	if err != nil {
		return DrainResult{}, err
	}
	if err := tierPresent(repoRoot); err != nil {
		return DrainResult{}, err
	}
	if err := fsutil.EnsureRealDirAll(repoRoot, RunRelDir, dirPerm); err != nil {
		return DrainResult{}, fmt.Errorf("creating %s: %w", RunRelDir, err)
	}
	var res DrainResult
	err = fsutil.WithFileLock(filepath.Join(repoRoot, filepath.FromSlash(drainLockRel)), lockTimeout, func() error {
		var err error
		res, err = drainMove(repoRoot, o, d, flags, rule)
		return err
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return DrainResult{}, contend(StageDrain, "", "", "another drain is moving in this checkout", "back off and retry")
	}
	return res, err
}

// drainView and startLane are claim.View and Start, seams a test replaces to
// make the move's view unreadable or its lane's start fail.
var (
	drainView = claim.View
	startLane = Start
	// drainFinish is finishMerged, a seam a test replaces to read a lane as
	// merged without a forge.
	drainFinish = finishMerged
)

// drainMove is Drain under the drain's lock.
func drainMove(repoRoot string, o Options, d DrainOptions, flags paceFlags, rule drainrule.Rule) (_ DrainResult, err error) {
	now := o.now()
	st, live, err := readDrain(repoRoot)
	if err != nil {
		return DrainResult{}, err
	}
	// A drive asked to stop after the lane in hand begins no drain: with none
	// in progress it holds no lane, and the move writes nothing.
	if d.NoNewLanes && !live {
		return DrainResult{State: DrainStateRel, Lanes: []DrainLane{}, Routed: []DrainRoute{}, HandBacks: []DrainRoute{}, Flags: []DrainRoute{},
			Judgements: []DrainJudgement{}, Passed: []Excluded{}, Finished: []DrainFinished{}, Parked: []DrainParked{}, Skips: []DrainSkip{},
			Next: "no drain is in progress, and none begins: the drive stops after the lane in hand"}, nil
	}
	// An ended drain whose list the move that ended it kept for a drive
	// (drainKeptRel, written under this lock in that same move), while that
	// drive is alive (driveAlive: it holds its lock), left its skip list,
	// whatever the list holds, to the drive: the drive begins the next drain
	// itself, takes the list, and clears it as it ends, unless that drain is
	// still in progress, when the list clears as that drain ends
	// (clearKeptSkips). A
	// --skip or --unskip from another terminal changes that list and begins
	// no drain, so the drive's next drain takes the whole of it
	// (keptSkipMove). Neither read is the drive's state, so neither depends
	// on the word that state shows. A list a drive left by dying is no one's,
	// and a move over it begins a drain without it, as over any ended drain.
	keptSkips := !d.driveEnds && !live && st.Stopped != "" && drainKeptFor(repoRoot, st.StartedAt) && driveAlive(repoRoot)
	if keptSkips && (len(d.Skip) > 0 || len(d.Unskip) > 0) {
		return keptSkipMove(repoRoot, st, d, now)
	}
	// tookKept is whether the drain this move begins took a kept list:
	// such a drain keeps it if it ends in the same move, whoever moves it,
	// so a bare move from another terminal does not undo the drive's list.
	tookKept := false
	// The drain's judgement holds this move knows (drain_hold.go): each it
	// leaves unused is released on the way out, on every path the process
	// lives through, a panic included. persisted is the judgement awaited as
	// the state on disk records it: a move that fails, or panics, before its
	// write leaves the one read, which keeps its hold, and every other hold
	// the move took on which no lane opened is released. Releasing is
	// idempotent, so the settle here after finish's own pushes nothing more.
	// A process killed outright runs no defer: its hold lapses after one
	// lease.
	holds := &judgeHolds{repoRoot: repoRoot, now: now}
	if j := st.Judging; j != nil {
		holds.add(j.Issue, j.Hold, false)
	}
	// A bundle forming keeps its holds across moves as the judgement awaited
	// does: persistedForming is the bundle as the state on disk records it
	// (drain_form.go).
	holds.addForming(st.Forming)
	persisted, persistedForming := st.Judging, st.Forming.clone()
	defer func() {
		r := recover()
		holds.settle(persisted, persistedForming)
		if r != nil {
			panic(r)
		}
	}()
	// A stop comes before the plan is read: the lanes take it and the move
	// opens nothing (stop.go). A judgement awaited is let go with its hold.
	stopNote, serr := drainStop(repoRoot, &st, o, d.PassedLanes)
	if serr != nil {
		persisted = st.Judging
		return DrainResult{}, serr
	}
	started := false
	// repaced is what this move's new pace came to, "" when it took none;
	// repace is the new pace the lanes in progress take once the move's
	// state is written, and stillPace the pace the drain ran on before it,
	// which a refused move puts back.
	repaced := ""
	// bundleIgnored names a repository's drain.bundle_max above the cap
	// it may only lower, when a new drain ignored one (drain_bundle.go).
	bundleIgnored := ""
	// endedBefore is the ended drain a new one replaces, copied aside when
	// the new state is first written, and archiveNote what a copy that
	// failed came to (drain_archive.go).
	var endedBefore *DrainState
	archiveNote := ""
	// inWorkNote says why a new drain read no repository figure for
	// drain.in_work_max where it could not, or that a drive narrowed the
	// limit of the drain it took up to its one lane (drain_inwork.go).
	inWorkNote := ""
	// beside are the lanes in work a move went on past, below the limit, to
	// ask or open another, and besideNamed whether its next step named them
	// already (drain_inwork.go).
	var beside []inWorkLane
	besideNamed := false
	var repace *drainRepace
	stillPace := st.Pace
	// A drive holds one lane in work whatever the limit, and takes no other
	// (driveInWorkMax).
	if d.driveEnds && d.InWork > 1 {
		return DrainResult{}, refuse(StageDrain, "", "", fmt.Sprintf("--in-work %d names more than one lane in work, and %s", d.InWork, driveInWorkOrigin),
			"drive without --in-work; a drive holds one lane in work, until its pull request is queued or it is handed back")
	}
	if !live {
		pace, err := resolvePace(o.roots(repoRoot), flags)
		if err != nil {
			return DrainResult{}, err
		}
		// The cap on a bundle is read once, as the pace is, and kept: a
		// running drain takes no new one from the files (drain_bundle.go).
		var bundleMax PaceValue
		if bundleMax, bundleIgnored, err = resolveBundleMax(o.roots(repoRoot)); err != nil {
			return DrainResult{}, err
		}
		// So is the limit on lanes in work, at origin's default branch
		// (drain_inwork.go).
		// A drive's drain holds the drive's one, reading no figure; the
		// machine's file is still refused for carrying one.
		var inWorkMax PaceValue
		if d.driveEnds {
			if err = refuseMachineInWork(o.roots(repoRoot)); err != nil {
				return DrainResult{}, err
			}
			inWorkMax = driveInWorkMax()
		} else if inWorkMax, inWorkNote, err = resolveInWorkMax(repoRoot, o.roots(repoRoot), d.InWork); err != nil {
			return DrainResult{}, err
		}
		// A hand-back an ended drain could not publish is still a person's,
		// so the new drain keeps it pending (drain_pending.go).
		pending := st.PendingHandBacks
		// A drive's skips last for the drive: the drain it begins takes the
		// list the ended drain's state left, as it left it.
		var skips []DrainSkip
		if (d.carrySkips || keptSkips) && st.Stopped != "" {
			skips, tookKept = st.Skips, keptSkips
		}
		// The ended drain's state is copied aside as the new one is first
		// written over it (save, below), for a postmortem.
		if st.Stopped != "" {
			prev := st
			endedBefore = &prev
		}
		st = DrainState{SchemaVersion: DrainSchemaVersion, StartedAt: now, UpdatedAt: now, Rule: rule.Record,
			Max: d.Max, Pace: &pace, WindowStartedAt: &now, Lanes: []DrainLane{}, HandBacks: []DrainRoute{},
			PendingHandBacks: pending, BundleMax: &bundleMax, InWorkMax: &inWorkMax, Skips: skips}
		started = true
	} else {
		if d.Max != 0 && d.Max != st.Max {
			return DrainResult{}, refuse(StageDrain, "", "", fmt.Sprintf("the drain started %s is in progress with %s; --max %d names another, and a cap is set when a drain starts",
				st.StartedAt.Format(time.RFC3339), capPhrase(st.Max), d.Max),
				"drain again without --max; the drain keeps the cap it started with")
		}
		if c := st.inWorkCap(); d.InWork != 0 && d.InWork != c.Value {
			return DrainResult{}, refuse(StageDrain, "", "", fmt.Sprintf("the drain started %s is in progress holding %d %s in work (%s); --in-work %d names another, and the limit is set when a drain starts",
				st.StartedAt.Format(time.RFC3339), c.Value, plural(c.Value, "lane", "lanes"), c.Origin, d.InWork),
				"drain again without --in-work; the drain keeps the limit it started with")
		}
		// A drive that takes up a drain holds it to one lane in work from
		// this move on, for the rest of the drain's life (driveInWorkMax).
		if c := st.inWorkCap(); d.driveEnds && c.Layer != driveInWorkLayer {
			if c.Value > 1 {
				inWorkNote = fmt.Sprintf("%s, so this drain now holds 1 lane in work, not the %d it started with (%s)", driveInWorkOrigin, c.Value, c.Origin)
			}
			v := driveInWorkMax()
			st.InWorkMax = &v
		}
		// A running drain takes a new pace rather than refusing it
		// (drain_pace.go), unless the flags are a drive's kept for the drains
		// it begins.
		if flags.set && !d.paceNewOnly {
			if repace, repaced, err = repaceDrain(repoRoot, &st, o, flags); err != nil {
				return DrainResult{}, err
			}
		}
	}
	// The skip list takes this move's --skip and --unskip before the plan
	// is read, so the move passes over what it holds back (drain_skip.go).
	skipped, err := applySkips(&st, d, now)
	if err != nil {
		return DrainResult{}, err
	}
	// The ledger as origin's default branch holds it, fetched now, before any
	// judgement or reservation: a move that cannot read it plans nothing and
	// waits (drain_origin.go).
	plan, origin, wait, recovered, probed, err := movePlan(ctxOr(d.Context), repoRoot, &st, rule, now, d.KeepWaiting)
	if err != nil {
		return DrainResult{}, err
	}
	// blobs are the issues' record blobs on origin's default branch as this
	// move planned from it, read once when a hand-back is routed or a
	// handed-back issue is considered again (drain_readmit.go).
	blobs := &originBlobs{repoRoot: repoRoot, origin: origin}
	res := DrainResult{State: DrainStateRel, Started: started, Rule: plan.Record, Loosened: plan.Loosened,
		Order: plan.Order, Dispositions: plan.Dispositions, Routed: []DrainRoute{}, Passed: []Excluded{},
		Flags: fieldFlags(plan, st.HandBacks), Finished: []DrainFinished{}, Parked: []DrainParked{}, Origin: origin}
	// viewUnread is why the reservations this move fetched could not be read,
	// and lapse what became of a judgement request whose hold lapsed;
	// leaseNotes are the renewals of the lane in progress that failed or
	// found the hold another's (drain_lease.go).
	viewUnread, lapse := "", ""
	var leaseNotes []string
	// published is what became of the pending hand-backs this move ended.
	var published []string
	// notesLine is what the move says of the hand-back notes a drive kept
	// outside the checkout, and hr routes its hand-backs: as such notes for
	// a drive (drain_notes.go).
	notesLine := ""
	// endedUnread names the ended lanes' worktrees the move passed over unread.
	endedUnread := ""
	hr := handBackRouter{outside: d.RecordsOutside}
	// The wait the drain was in is taken off before the move decides anything:
	// a move leaves a wait only where it writes one itself (waitMove), so a
	// move that drives a lane in work, or pauses, names no time left from an
	// earlier one.
	prevWait := waitFrom(&st)
	finish := func(write bool) (DrainResult, error) {
		if stopNote != "" {
			res.Next = joinNext(res.Next, stopNote)
		}
		// A drain that ends awaits nothing, and every judgement hold the move
		// leaves unused is released once the state is written, below.
		if st.Stopped != "" && st.Judging != nil {
			st.Judging, write = nil, true
		}
		// A drain that ends forms no bundle: its holds are released plainly
		// below, with no tombstone (drain_form.go).
		if st.Stopped != "" && st.Forming != nil {
			res.Next = joinNext(res.Next, endForming(st.Forming))
			st.Forming, write = nil, true
		}
		if skipped != "" {
			res.Next = joinNext(skipped, res.Next)
			write = true
		}
		// A drain that ends clears its skip list: a hold for now never
		// outlives the drain it was given to, unless a drive goes on past
		// the end, whose next drain takes it (drainGoesOn).
		if st.Stopped != "" && len(st.Skips) > 0 && !d.drainGoesOn(st.Stopped) && !tookKept {
			res.Next = joinNext(res.Next, fmt.Sprintf("the skip list's %d entr%s cleared with the drain's end", len(st.Skips), plural(len(st.Skips), "y is", "ies are")))
			st.Skips, write = nil, true
		}
		// A drain that ends with its list kept for a drive is named as such
		// before this lock is let go, so no move from another terminal reads
		// the ended state without it (drainKeptRel).
		if st.Stopped != "" && (d.drainGoesOn(st.Stopped) || tookKept) {
			if err := writeDrainKept(repoRoot, st.StartedAt); err != nil {
				return DrainResult{}, fmt.Errorf("naming the ended drain's skip list as the drive's: %w", err)
			}
		}
		if repaced != "" {
			res.Next = joinNext(repaced, res.Next)
			write = true
		}
		if bundleIgnored != "" {
			res.Next = joinNext(res.Next, bundleIgnored)
		}
		if endedUnread != "" {
			res.Next = joinNext(res.Next, endedUnread)
		}
		// The lanes in work a move went on past are named beside what it
		// asked or opened (drain_inwork.go).
		if len(beside) > 0 && !besideNamed {
			res.Next = joinNext(res.Next, besideNext(beside, st.inWorkCap().Value, res.Held))
		}
		if inWorkNote != "" {
			res.Next = joinNext(res.Next, inWorkNote)
		}
		res.Connected = st.drainConnected(repoRoot, d, o.roots(repoRoot), o.now())
		for _, s := range res.Connected {
			res.Next = joinNext(res.Next, s.said())
		}
		res.Next = joinNext(res.Next, st.outSaid(repoRoot, d, o.roots(repoRoot), o.now()))
		// The state is written before any hold is released over the network
		// (iss-2611260523161723): no push sits between a new lane's run
		// write and the drain state's, and a move killed in a release's push
		// leaves the state as the move ends it.
		written := false
		save := func() error {
			if written {
				return nil
			}
			st.UpdatedAt = now
			// A copy made only as the new state overwrites the old one is
			// made once, however often a move refused before its write is
			// tried again; one that fails is said and costs the move nothing.
			if endedBefore != nil {
				if _, aerr := archiveEndedDrain(repoRoot, *endedBefore, now); aerr != nil {
					archiveNote = "the ended drain's state was not copied in full to " + drainArchiveRel + ": " + aerr.Error()
				}
				endedBefore = nil
			}
			if err := writeDrain(repoRoot, st); err != nil {
				return err
			}
			persisted, persistedForming, written = st.Judging, st.Forming.clone(), true
			return nil
		}
		clauses, settleErr := holds.settleAfter(st.Judging, st.Forming, save)
		if settleErr != nil {
			return DrainResult{}, settleErr
		}
		if len(clauses) > 0 {
			res.Next = joinNext(append([]string{res.Next}, clauses...)...)
			write = true
		}
		if lapse != "" {
			res.Next = joinNext(res.Next, lapse)
			write = true
		}
		if len(published) > 0 {
			res.Next = joinNext(append([]string{res.Next}, published...)...)
			write = true
		}
		if viewUnread != "" {
			res.Next = joinNext(res.Next, viewUnread)
		}
		if notesLine != "" {
			res.Next = joinNext(res.Next, notesLine)
		}
		if len(leaseNotes) > 0 {
			res.Next = joinNext(append([]string{res.Next}, leaseNotes...)...)
		}
		if diags := drainRouterDiagnostics(repoRoot, o); len(diags) > 0 {
			res.Next = joinNext(append([]string{res.Next}, diags...)...)
		}
		if write {
			if err := save(); err != nil {
				return DrainResult{}, err
			}
		}
		if archiveNote != "" {
			res.Next = joinNext(res.Next, archiveNote)
		}
		// The spot-check's record of what the drain decided alone: written
		// from the state as the move leaves it, never failing the move
		// (spotcheckRecords).
		if note := spotcheckRecords(d.Context, repoRoot, st); note != "" {
			res.Next = joinNext(res.Next, note)
		}
		// The spot-check observes origin's default branch as this move
		// fetched it, the third observing site (spc-2610301925429250
		// approach 3); its note is the move's to read, and nothing of the
		// move waits on it. A move that could not read origin observes
		// nothing.
		if origin != nil {
			def := strings.TrimPrefix(origin.Ref, claim.Remote+"/")
			if sc := observeLanding(ctxOr(d.Context), spotcheck.Observed{Root: repoRoot, Default: def, Site: spotcheck.SiteDrain}); sc != "" {
				res.Next = joinNext(res.Next, sc)
			}
		}
		// The lanes in progress take a new pace only once the move has
		// written it, so a move refused before here takes none.
		if repace != nil {
			left, err := repace.lanes(repoRoot, st.withoutPassed(d), now, o.laneSave(true))
			if err != nil {
				return DrainResult{}, fmt.Errorf("the drain took its new pace, but a lane in progress did not: %w; give the pace again", err)
			}
			res.Next = joinNext(append([]string{res.Next}, left...)...)
		}
		res.Max, res.Pace, res.Lanes, res.HandBacks = st.Max, st.Pace, st.Lanes, st.HandBacks
		res.Judging, res.Judgements = st.Judging, st.Judgements
		if res.Judgements == nil {
			res.Judgements = []DrainJudgement{}
		}
		res.NextEligibleAt, res.Stopped, res.Complete = st.NextEligibleAt, st.Stopped, st.Stopped != ""
		res.WaitingUntil, res.Waiting = st.WaitingUntil, st.Waiting
		if note := parkedNote(res.Parked); note != "" {
			res.Next = joinNext(note, res.Next)
		}
		if note := finishedNote(res.Finished); note != "" {
			res.Next = joinNext(note, res.Next)
		}
		if recovered != "" {
			res.Next = joinNext(recovered, res.Next)
		}
		res.OriginWait = st.OriginWait
		res.PendingHandBacks = st.PendingHandBacks
		res.Skips = st.Skips
		if res.Skips == nil {
			res.Skips = []DrainSkip{}
		}
		res.Counts = drainCounts(repoRoot, st, res.Flags, res.Passed)
		res.InWork = st.lanesInWork(repoRoot, d)
		// The normal ending is claimed only once every lane has ended: an
		// outage stop is taken before the lane in progress is read, so a
		// drain can stop with a lane still mid-flight.
		if res.Complete && res.Counts.PullRequests == 0 && res.Counts.LanesOpened > 0 && res.Counts.InProgress == 0 {
			res.Next = joinNext(res.Next, "no lane ended in a pull request, which is a normal ending: every lane's outcome and hand-back is above")
		}
		// The lane a drive takes up is the one the move names: a lane in
		// progress only for the withdrawal its hand-back owes (owedArming)
		// comes after any other, as in the move's loop below.
		pick, standing := -1, -1
		for i, l := range st.Lanes {
			if l.Outcome != DrainLaneInProgress || d.passedLane(l.RunID) {
				continue
			}
			if k := slices.IndexFunc(res.Connected, func(s DrainConnected) bool { return s.RunID == l.RunID }); k >= 0 {
				if standing < 0 && res.Connected[k].due(o.now()) {
					standing = i
				}
				continue
			}
			if pick < 0 {
				pick = i
			}
			if run, err := ReadState(repoRoot, l.RunID); err == nil && owedArming(run) > 0 {
				continue
			}
			pick = i
			break
		}
		if pick < 0 {
			pick = standing
		}
		if pick >= 0 {
			l := st.Lanes[pick]
			res.Lane = &l
		}
		return res, nil
	}
	// refuseMoved is a refusal once the move has done anything: what it
	// already did, a judgement it took, a lane it finished, a hand-back it
	// routed, is written to a live drain first, so the next move does not do
	// it again, and the refusal says what was finished and whether the answer
	// given was taken. The judgement awaited as written is the one the
	// move's clean-up keeps the hold of (persisted), so a hold the written
	// state no longer records is released. A drain this move began writes
	// nothing.
	refuseMoved := func(err error) (DrainResult, error) {
		// A refused move takes no new pace (drain_pace.go).
		tookPace := repaced != ""
		st.Pace = stillPace
		if live {
			st.UpdatedAt = now
			if werr := writeDrain(repoRoot, st); werr != nil {
				return DrainResult{}, werr
			}
			persisted, persistedForming = st.Judging, st.Forming.clone()
		}
		var notes []string
		if live {
			if note := spotcheckRecords(d.Context, repoRoot, st); note != "" {
				notes = append(notes, note)
			}
		}
		if note := finishedNote(res.Finished); note != "" {
			notes = append(notes, "before refusing, this move "+note)
		}
		if res.Judged != nil {
			notes = append(notes, "the judgement answer given was taken and recorded before the refusal, so it is not to be given again")
		}
		if clause := takenInClause(res.TakenIn); clause != "" {
			notes = append(notes, clause)
		}
		if tookPace {
			notes = append(notes, "the new pace given was not taken: give it again once this is settled")
		}
		// The notes the move left unread are still the front door's to say,
		// and a judgement it took and wrote is still the answers log's.
		left := DrainResult{NotesLeft: res.NotesLeft}
		if live {
			left.Judged = res.Judged
		}
		if len(notes) == 0 {
			return left, err
		}
		if r, ok := AsRefusal(err); ok {
			r.Reason += "; " + strings.Join(notes, "; ")
			takenInWrote(r, res.TakenIn)
			return left, err
		}
		return left, fmt.Errorf("%w; %s", err, strings.Join(notes, "; "))
	}

	// A move that could not read origin plans nothing: no judgement is taken,
	// no lane is read or opened, and the answer given waits for the next move.
	if wait != "" {
		res.Next = wait
		if d.Judgement != "" {
			res.Next += "; the judgement answer given was not taken: give it again with --judgement once origin answers"
		}
		return finish(started || probed)
	}

	// The hand-back notes a drive kept outside the checkout, once the move
	// has its plan and before it judges, reserves or opens anything: a move
	// outside a drive takes in each this checkout can hold, and every move
	// clears those the ledger no longer needs (drain_notes.go).
	var taken []DrainRoute
	taken, notesLine, res.NotesLeft = handBackNotesMove(repoRoot, d.RecordsOutside, started, plan, origin, now)
	for i := range taken {
		taken[i].Blob = blobs.of(taken[i].Issue)
	}
	res.TakenIn = taken
	res.Routed = append(res.Routed, taken...)

	// The reservations as this move's fetch brought them (drain_origin.go):
	// every hold below is judged on this one view, so passing over held work
	// fetches nothing more. Nil without origin, and when the view cannot be
	// read, where each reservation act's own fetch still judges the hold.
	var view *claim.Snapshot
	if origin != nil {
		if snap, err := drainView(repoRoot, now); err == nil {
			view, holds.view = &snap, &snap
		} else {
			viewUnread = "the reservations this move fetched could not be read (" + termsafe.Sanitize(fsutil.RedactHome(err.Error())) +
				"), so held work was judged by each reservation act alone, and the drain's own judgement hold by the commit it records"
		}
	}
	// The cap is the person's, as the repository sets it at origin's default
	// branch and this machine may lower it (reservation.max_live,
	// claim.MaxLiveFor), read with no network act at the branch origin
	// last named to a reservation act here, so a branch this checkout merely
	// tracks does not hold the drain at a wait; where no act here has saved
	// that name, or the setting cannot be read, no figure is read and the
	// count is left to the reservation act, which asks origin and decides.
	// capHolder is the holder this copy reserves as (claim.ReaderSelf:
	// unknown when neither a holder id nor a login can be read here, where
	// each reservation act counts it instead), and also the reader the
	// pass-over below judges for (Snapshot.Contention): this copy's own
	// reservations are those made under a holder it owns, as the reservation
	// act reads them (iss-2611190011141331). The move's view of the person's
	// holds against the cap is named in its wait sentences (res.Held).
	var capHolder claim.Self
	capLimit, capLayer, capErr := claim.MaxLive, "", error(nil)
	if view != nil {
		capHolder = claim.ReaderSelf(repoRoot, claimOptions(now))
		capLimit, capLayer, capErr = claim.MaxLiveFor(repoRoot, claimOptions(now))
		if capHolder.Known() && capErr == nil {
			res.Held = &HeldCount{Live: len(view.LiveHeldBy(capHolder, "")), Limit: capLimit, Layer: capLayer}
		}
	}

	// The host's answer to the judgement the drain awaits (scope 3): taken
	// before anything else moves, so a refusal writes nothing but what the
	// take-in above wrote, which it names (withTakenIn). A yes routes the
	// issue as a lane's hand-back of its kind is routed, and releases the
	// reservation the drain took before it asked, and no other; a no lets the
	// lane open below, on that reservation.
	//
	// answered is the hold the answer was asked on: the lane a no opens on it
	// names the fork check its reservation could not make or waived, as a
	// lane that reserved for itself does (step 10).
	//
	// take applies a judgement over the request st awaits, the host's or a
	// routed judge's (drain_judge.go), and records it.
	take := func(j DrainJudgement) error {
		if j.Applied && j.Answer == JudgementYes {
			r, err := hr.route(repoRoot, j.Issue, DrainFromJudgement, HandBack{Kind: j.Kind, Reason: j.Reason}, nil, origin, now)
			if err != nil {
				// Nothing is taken: the answer waits on disk, with its hold.
				if rf, ok := AsRefusal(err); ok {
					if p := st.Judging; p != nil && p.FencedEnd {
						rf.Reason += "; the judge's answer was not taken: run `abcd drain` again once this is settled, which asks the judge again"
					} else {
						rf.Reason += "; the judgement answer given was not taken: give it again with --judgement once this is settled"
					}
				}
				return err
			}
			// The release publishes the hand-back on origin, so no other
			// account's drain judges the issue again while its record stands
			// (spc-2610161044461448 step 3). One the move cannot publish, its
			// hold having moved on or never been the drain's, is kept pending
			// and published over the issue's next release (drain_pending.go).
			clause, pending, known := holds.release(j.Issue, j.Kind)
			if clause != "" {
				r.Wrote += "; " + clause
			}
			if !known && origin != nil {
				pending = "the drain took no reservation of its own to judge " + j.Issue + ": this person held it live from this copy"
			}
			if pending != "" {
				r.Wrote += "; " + pend(&st, j.Issue, j.Kind, judgedBlob(repoRoot, j.Issue, origin), pending, now)
			}
			r.Blob = blobs.of(j.Issue)
			if note := keepWordings(repoRoot, st, r, j.wordings); note != "" {
				r.Wrote += "; " + note
			}
			st.HandBacks = append(st.HandBacks, r)
			res.Routed = append(res.Routed, r)
		} else if !j.Applied {
			// The issue left the eligible set since the request, so no lane
			// opens on the reservation taken for it.
			if clause, _, _ := holds.release(j.Issue, ""); clause != "" {
				j.Note += "; " + clause
			}
		}
		st.Judgements = append(st.Judgements, j)
		st.Judging = nil
		res.Judged = &j
		pruneLapse(&st, j.Issue)
		// With eligibility-residual in shadow, the decision adapter is asked
		// beside the answer just taken and the pair is recorded in the newest
		// lab home; it changes nothing the move does (drain_decide.go).
		shadowDrainJudgement(d.Context, repoRoot, o, j, plan)
		return nil
	}
	// The mark of a fenced judge's request stands only while the judge is
	// fenced and routed to a runner (fencedJudge).
	if j := st.Judging; j != nil && j.FencedEnd && !fencedJudge(o) {
		j.FencedEnd = false
	}
	if d.Judgement != "" {
		if j := st.Judging; live && j != nil && j.FencedEnd {
			return DrainResult{NotesLeft: res.NotesLeft}, withTakenIn(refuse("fence", "", "",
				"a fenced run ended the judgement over "+j.Issue+" with no answer taken, and no answer is taken by hand while the judge is fenced",
				"run `abcd drain` again, which asks the judge again"),
				res.TakenIn)
		}
		// A refusal here leaves the drain's state as it was read, so the
		// answer is given again; it names what the take-in already wrote.
		j, err := takeJudgement(repoRoot, d.Judgement, st, live, plan, now)
		if err != nil {
			return DrainResult{NotesLeft: res.NotesLeft}, withTakenIn(err, res.TakenIn)
		}
		// The judgement keeps the hold it was asked on, so the lane a no
		// opens on it names the fork check its reservation could not make or
		// waived, in this move or a later one (step 10).
		j.Hold = st.Judging.Hold
		if err := take(j); err != nil {
			return DrainResult{NotesLeft: res.NotesLeft}, withTakenIn(err, res.TakenIn)
		}
	}

	// The drain takes its judgement hold once per request (drain_hold.go): a
	// request whose hold has lapsed unanswered is dropped and the hold
	// released at once, before anything else in the move can reach the
	// issue, and its issue is asked again neither in this move nor before a
	// cool-down of the take-over margin, and then only after the drain's
	// other eligible work, so a host that polls without answering never
	// holds the issue past one lease, and another account has a window to
	// take it (dcn-2610161315385888, refined by dcn-2610161420314313).
	if j := st.Judging; j != nil && j.Hold != nil && !now.Before(j.Hold.ExpiresAt) {
		l := DrainLapse{Issue: j.Issue, RequestedAt: j.RequestedAt, LapsedAt: j.Hold.ExpiresAt, DroppedAt: now}
		pruneLapse(&st, j.Issue)
		st.Lapsed = append(st.Lapsed, l)
		lapse = fmt.Sprintf("the judgement over %s was not answered before the reservation the drain took for it lapsed at %s, so the request is dropped; %s is asked again no sooner than %s, and only after the drain's other eligible work",
			j.Issue, stamp(j.Hold.ExpiresAt), j.Issue, stamp(l.coolDownEnds()))
		if clause, _, _ := holds.release(j.Issue, ""); clause != "" {
			lapse += "; " + clause
		}
		st.Judging = nil
	}

	// A request a fenced run ended is no host's to answer, so one over an
	// issue the skip list now holds back is let go with its hold, here, since
	// a move may end before it walks the queue.
	if j := st.Judging; j != nil && j.FencedEnd {
		if iss, ok := plan.OpenIssue(j.Issue); ok {
			if _, held := skipOf(repoRoot, st, iss); held {
				if clause, _, _ := holds.release(j.Issue, ""); clause != "" {
					lapse = joinNext(lapse, clause)
				}
				st.Judging = nil
			}
		}
	}

	// A hand-back a yes could not publish is published over the issue's next
	// release on origin, as this move's view shows it (drain_pending.go).
	if published = publishPending(repoRoot, &st, view, now); len(published) > 0 {
		syncRouted(&res, st)
	}

	// A run that gave up on a lost connection has stopped (iss-2610080620372731),
	// and the drain stops with it: it opens no lane while the outage stands.
	if cur, err := CurrentOutage(repoRoot); err != nil {
		return refuseMoved(outageUnreadable(err))
	} else if cur != nil && cur.Status == implement.OutageGaveUp {
		if d.KeepWaiting {
			return refuseMoved(contend(StageOutage, "", "", fmt.Sprintf("the run gave up on the %s outage open since %s, so the drain opens nothing until its probes answer or a person closes it with `abcd implement outage clear --session <id> --reason <why>`",
				strings.Join(cur.Services, " and "), cur.StartedAt.UTC().Format(time.RFC3339)), "close the outage once the connection is back"))
		}
		st.Stopped, st.EndedAt = DrainStoppedOutage, &now
		res.Next = fmt.Sprintf("the run gave up on the %s outage open since %s after %d probe(s), so the drain stops here with %d lane(s) opened; once the connection is back, close the outage with `abcd implement outage clear --session <id> --reason <why>`, then `abcd drain` begins a new drain",
			strings.Join(cur.Services, " and "), cur.StartedAt.UTC().Format(time.RFC3339), len(cur.Probes), len(st.Lanes))
		return finish(true)
	}

	// Merged lanes are finished before the window clock is read: the cleanup
	// does no new work, so the pace does not hold it (iss-2610090936460789).
	if res.Finished, res.Parked, err = drainFinish(repoRoot, st.Lanes, now, o, d.PassedLanes); err != nil {
		return refuseMoved(err)
	}
	// A lane read at its pull request whose run has since handed it back with
	// the pull request still armed (by a step at its landing, the person's or
	// the finish's) is not finished: it is in progress again, so this move
	// renews it and the drain drives it until the forge reports no arming.
	owing := false
	for i := range st.Lanes {
		if st.Lanes[i].Outcome != DrainLanePullRequest || d.passedLane(st.Lanes[i].RunID) {
			continue
		}
		if run, err := ReadState(repoRoot, st.Lanes[i].RunID); err == nil && owedArming(run) > 0 {
			st.Lanes[i].Outcome, owing = DrainLaneInProgress, true
		}
	}
	// The lane in progress is renewed at half its lease on every move,
	// waiting or not, before the window gate (drain_lease.go).
	leaseNotes = renewInProgress(repoRoot, st.withoutUnrenewed(d), view, now)
	// A bundle forming keeps its holds alive the same way (drain_lease.go).
	formNotes, formRenewed := renewForming(repoRoot, &st, holds, view, now)
	leaseNotes = append(leaseNotes, formNotes...)
	finished := owing || formRenewed
	for _, f := range res.Finished {
		for i := range st.Lanes {
			if f.Done && st.Lanes[i].RunID == f.RunID {
				// A member handed back alone that no move routed before the
				// lane merged is routed now (drain_form.go).
				alone, err := routeAloneFinished(repoRoot, hr, st, st.Lanes[i], origin, blobs, now)
				if err != nil {
					return refuseMoved(err)
				}
				st.HandBacks = append(st.HandBacks, alone...)
				res.Routed = append(res.Routed, alone...)
				st.Lanes[i].Outcome, st.Lanes[i].PR, finished = DrainLaneDone, f.PR, true
			}
		}
	}
	// A parked lane whose pull request was closed unmerged was handed back as
	// closed, its reservation released, by finishMerged; a lane of this
	// drain's is routed here as a lane's hand-back is (step 8).
	for _, p := range res.Parked {
		// A parked lane that went back through its sync is driven again, as
		// the lane in progress is (step 13).
		if p.State == ParkedSyncing {
			for i := range st.Lanes {
				if st.Lanes[i].RunID == p.RunID && st.Lanes[i].Outcome == DrainLanePullRequest {
					st.Lanes[i].Outcome, finished = DrainLaneInProgress, true
				}
			}
			continue
		}
		if p.State != ParkedClosed {
			continue
		}
		for i := range st.Lanes {
			if st.Lanes[i].RunID != p.RunID || st.Lanes[i].Outcome == DrainLaneHandedBack {
				continue
			}
			run, err := ReadState(repoRoot, p.RunID)
			if err != nil {
				return refuseMoved(err)
			}
			outcome, _, hb := laneOutcome(run)
			if outcome != DrainLaneHandedBack {
				continue
			}
			// Every issue the lane still holds is routed, a bundle's members
			// with its lead, each route keeping the record it judged, so a
			// change to it on origin is a new question this drain takes up
			// again, as every route keeps (drain_form.go). The issues are the
			// run's, not the parked lane's issue, which names none once its
			// lead was handed back alone.
			routes, err := routeLaneHandBack(repoRoot, hr, st, st.Lanes[i], run, *hb, origin, blobs, now)
			if err != nil {
				return refuseMoved(err)
			}
			st.HandBacks = append(st.HandBacks, routes...)
			res.Routed = append(res.Routed, routes...)
			st.Lanes[i].Outcome, finished = DrainLaneHandedBack, true
		}
	}

	// A lane passed over for its take-over reads as halted only while its run is.
	for i := range st.Lanes {
		if st.Lanes[i].Outcome != DrainLaneHalted {
			continue
		}
		if c, err := runControl(repoRoot, st.Lanes[i].RunID); err == nil && c.Stop == nil {
			st.Lanes[i].Outcome, finished = DrainLaneTakenOver, true
		}
	}

	// The window clock, as a run keeps it: before next_eligible_at nothing
	// moves; a pause that has ended opens the next window; a window that has
	// elapsed closes here, and the call opens nothing. A drive asked to stop
	// after the lane in hand (DrainOptions.NoNewLanes) is held by no window
	// and opens none: the window only precedes a lane that will now never
	// open, so the move reads the lane in hand, and a pause still ahead stays
	// in the state, and so in the result, as that lane's wait.
	paused := st.NextEligibleAt != nil && now.Before(*st.NextEligibleAt)
	if paused && !d.NoNewLanes {
		at := st.NextEligibleAt.UTC().Format(time.RFC3339)
		res.Next = "nothing before " + at + ": the drain's window has elapsed; run `abcd drain` again at or after " + at
		// A judgement taken this move was applied above (a yes already
		// routed), so it is recorded even though nothing else moves, and
		// so is a wait on origin this move cleared.
		return finish(res.Judged != nil || finished || probed)
	}
	if st.NextEligibleAt != nil && !paused {
		st.NextEligibleAt, st.WindowStartedAt = nil, &now
	}
	if st.Pace != nil && st.WindowStartedAt != nil && !d.NoNewLanes {
		if end := st.WindowStartedAt.Add(time.Duration(st.Pace.WorkMinutes.Value) * time.Minute); !now.Before(end) {
			until := now.Add(time.Duration(st.Pace.PauseMinutes.Value) * time.Minute)
			st.NextEligibleAt = &until
			at := until.UTC().Format(time.RFC3339)
			res.Next = fmt.Sprintf("nothing before %s: the drain's %d-minute window has elapsed (a %d-minute pause); a lane in progress may still be driven with `abcd implement step`; run `abcd drain` again at or after %s",
				at, st.Pace.WorkMinutes.Value, st.Pace.PauseMinutes.Value, at)
			return finish(true)
		}
	}

	// The lane the drain opened last: route what it has come to, or wait on it.
	// A lane in progress that is stuck, refusing past the bounds the pace's
	// layers set or in a way that cannot change, is handed back as stuck here,
	// its reservation released with the tombstone, and the move takes up the
	// next issue (stuck.go).
	//
	// A lane in progress only for the withdrawal its hand-back owes
	// (owedArming) holds up no other: the lanes after it are driven first, and
	// it is named once none of them is.
	var bounds *stuckBounds
	var owed *DrainLane
	var owedRun State
	// working are the lanes in work (drain_inwork.go): every lane in
	// progress but one owing only its withdrawal, which is not counted.
	var working []inWorkLane
	standingLanes := 0
	for i := range st.Lanes {
		l := &st.Lanes[i]
		// A lane the drive passed over is not read for its outcome: it is the later
		// drive's that takes it up.
		if l.Outcome != DrainLaneInProgress || d.passedLane(l.RunID) {
			continue
		}
		run, err := ReadState(repoRoot, l.RunID)
		if err != nil {
			return refuseMoved(err)
		}
		if run.Admitted == nil {
			admitted, err := admitDrainLane(repoRoot, st, run, rule, now, o.laneSave(true))
			if left, ok := leftAtVersion(err); ok {
				res.Next = leftToItsDriver(*l, left)
				return finish(true)
			}
			if err != nil {
				return refuseMoved(err)
			}
			run = admitted
		}
		// A member of a bundle handed back alone is routed as the drain reads
		// the lane, while the lane goes on with the rest (drain_form.go).
		if outcome, _, _ := laneOutcome(run); outcome != DrainLaneHandedBack {
			alone, err := routeAlone(repoRoot, hr, st, *l, run, origin, blobs, now)
			if err != nil {
				return refuseMoved(err)
			}
			st.HandBacks = append(st.HandBacks, alone...)
			res.Routed = append(res.Routed, alone...)
		}
		outcome, pr, hb := laneOutcome(run)
		// A lane whose connected review waits or is held refuses no step by
		// number or by time, and is not handed back (connected_drain.go).
		_, _, _, stands := connectedStanding(run)
		stands = stands && !d.driveEnds
		if outcome == DrainLaneInProgress && !stands {
			if bounds == nil {
				b, err := resolveStuckBounds(o.roots(repoRoot))
				if err != nil {
					return refuseMoved(err)
				}
				bounds = &b
			}
			if stuckReason(run, *bounds) != "" {
				handed, err := handBackStuck(repoRoot, l.RunID, *bounds, now, o.laneSave(true))
				if left, ok := leftAtVersion(err); ok {
					res.Next = leftToItsDriver(*l, left)
					return finish(true)
				}
				if err != nil {
					return refuseMoved(err)
				}
				run = handed
				outcome, pr, hb = laneOutcome(run)
			}
		}
		switch outcome {
		case DrainLaneInProgress:
			if owedArming(run) > 0 {
				if owed == nil {
					owed, owedRun = l, run
				}
				continue
			}
			if stands {
				standingLanes++
				continue
			}
			working = append(working, inWorkLane{lane: *l, run: run})
			continue
		case DrainLaneHandedBack:
			// A bundle that failed as a whole is split, not routed: the issues
			// it still held, released plainly by the step that handed it
			// back, are taken up again each on its own, and only the issues
			// handed back alone are routed (drain_split.go).
			if splits(run, *hb) {
				routes, note, err := splitLane(repoRoot, hr, st, *l, run, *hb, origin, blobs, now, o.laneSave(true))
				if left, ok := leftAtVersion(err); ok {
					res.Next = leftToItsDriver(*l, left)
					return finish(true)
				}
				if err != nil {
					return refuseMoved(err)
				}
				st.HandBacks = append(st.HandBacks, routes...)
				res.Routed = append(res.Routed, routes...)
				leaseNotes = append(leaseNotes, note)
				l.Split = true
				break
			}
			// The issue is a person's again: its reservation is released
			// rather than left to hold others off until it lapses. A lane
			// whose receipt handed every issue back routes each by its own.
			routes, err := routeLaneHandBack(repoRoot, hr, st, *l, run, *hb, origin, blobs, now)
			if err != nil {
				return refuseMoved(err)
			}
			st.HandBacks = append(st.HandBacks, routes...)
			res.Routed = append(res.Routed, routes...)
		}
		l.Outcome, l.PR = outcome, pr
	}
	// The gate on the next lane (drain_inwork.go): the move goes on to ask
	// or open another only while its lanes in work are below the drain's
	// limit. A lane owing only the withdrawal its hand-back owes is not
	// counted, but it is settled before any new lane opens, as it always
	// has been: a drive drives the lane the move names, and a new lane beside
	// it would leave its pull request armed.
	inWorkLimit := st.inWorkCap().Value
	if owed != nil || len(working) >= inWorkLimit {
		// The lanes in work are named first and alone, as the lane a drive
		// takes up; the owed lane is named once none is in work.
		if len(working) == 0 {
			res.Next = owedNext(*owed, owedRun, *bounds, now)
		} else {
			res.Next = joinNext(inHandNext(working, inWorkLimit, res.Held, *bounds), st.driveHolds())
		}
		return finish(true)
	}
	beside = working
	// inHand ends a move that went on past its lanes in work and opened
	// nothing more, why saying why: it neither stops nor waits while a lane
	// is in work, and names each with both counts. ok is false with none in
	// work, where the move ends as it would without the gate.
	inHand := func(why string) (bool, DrainResult, error) {
		if len(working) == 0 {
			return false, DrainResult{}, nil
		}
		res.Next = joinNext(inHandNext(working, inWorkLimit, res.Held, *bounds), res.Next, "it opens no other lane: "+why, st.driveHolds())
		besideNamed = true
		r, err := finish(true)
		return true, r, err
	}

	// A drive asked to stop after the lane in hand (DrainOptions.NoNewLanes)
	// opens nothing more and leaves the drain open: with no lane in work the
	// move names none, which ends the drive, ahead of a cap that would end the
	// drain.
	if d.NoNewLanes {
		if ok, r, err := inHand("the drive stops after the lane in hand"); ok {
			return r, err
		}
		res.Next = joinNext(res.Next, "it opens no lane and the drain stays open: the drive stops after the lane in hand, and the next drive carries the drain on")
		return finish(true)
	}

	// The drain's own cap, or a drive's whose lanes have reached its cap
	// (DrainOptions.driveCapped): no lane opens past either.
	capWhy, capEnd := "", ""
	switch {
	case st.Max > 0 && len(st.Lanes) >= st.Max:
		capWhy = fmt.Sprintf("the cap is reached: --max %d, and the drain opened %d lane(s)", st.Max, len(st.Lanes))
		capEnd = "it stops here. `abcd drain` again begins a new drain"
	case d.driveCapped:
		capWhy = fmt.Sprintf("the drive's lane cap is reached, and this drain opened %d lane(s)", len(st.Lanes))
		capEnd = "it stops here, and so does the drive"
	}
	if capWhy != "" {
		if ok, r, err := inHand(capWhy); ok {
			return r, err
		}
		if passed := passedInProgress(st, d); len(passed) > 0 {
			return finish(passedOnlyMove(&res, passed, d, "the cap is reached"))
		}
		if standingLanes > 0 {
			waitOnStanding(&st, &res, st.drainConnected(repoRoot, d, o.roots(repoRoot), now), prevWait,
				capWhy+"; "+connectedStaysOpen, now, time.Time{})
			return finish(true)
		}
		st.Stopped, st.EndedAt = DrainStoppedCap, &now
		res.Next = capWhy + "; " + capEnd
		return finish(true)
	}

	// With connectedStandingMax lanes standing, no further one opens.
	if standingLanes >= connectedStandingMax {
		why := fmt.Sprintf("%d lanes have a connected review waiting or held, and the drain opens no lane while %d or more do", standingLanes, connectedStandingMax)
		if ok, r, err := inHand(why); ok {
			return r, err
		}
		waitOnStanding(&st, &res, st.drainConnected(repoRoot, d, o.roots(repoRoot), now), prevWait,
			"it opens no lane: "+why+"; "+connectedStaysOpen, now, time.Time{})
		return finish(true)
	}

	// A peer this checkout cannot read refuses the move once, here, where
	// per-issue contention begins, rather than holding every issue (step 9):
	// the housekeeping above, which no peer's holding bears on, is done first.
	if endedUnread, err = unreadablePeers(repoRoot); err != nil {
		return refuseMoved(err)
	}

	// The next eligible issue in the drain order, less any this drain has
	// taken or handed back and any this checkout already has a run for. Its
	// lane opens only once the host judgement over its remedy has answered no
	// for the remedy as it stands; until then the drain asks and opens nothing.
	// An issue, or a footprint, another copy holds in the move's view is
	// passed over before anything is pushed or asked; any other is reserved
	// before its judgement is asked, so the push is the compare-and-swap
	// between accounts, and the lane a no opens starts on that reservation
	// (spc-2610161044461448 step 2; dcn-2610161040368890).
	runs, err := Runs(repoRoot)
	if err != nil {
		return refuseMoved(err)
	}
	// In a checkout with a remote named origin, each issue is reserved there
	// as its lane starts, with its found_at path as the footprint (C37);
	// without one there is nowhere to reserve, and nothing is.
	reserving, err := claim.HasOrigin(repoRoot)
	if err != nil {
		return refuseMoved(err)
	}
	// cooling is the earliest a lapsed issue's cool-down this move waited
	// out ends, zero when none: a drain left with only such issues waits
	// for it rather than ending.
	var cooling time.Time
	// The wait this move may end in (drain_wait.go): the cap, counted in the
	// move's view before any reservation or judgement for the holder this
	// copy reserves as (capHolder, above), and the issues passed over
	// because another holds them.
	var capped, held []string
	// visited are the issues this move has walked, each walked once, but for
	// one the walk stopped at for the reservation cap, walked again should a
	// refused bundle free holds later in the move; released are those whose
	// holds it released when a bundle's start was refused, which its view,
	// fetched before, still shows held. A lead passed over, by this move or by
	// the drive, joins no bundle.
	visited := map[string]bool{}
	var released []string
	passedLead := func(id string) bool {
		_, ok := d.passedLead(id)
		return ok || slices.ContainsFunc(res.passedLeads, func(e DrainPassedLead) bool { return e.ID == id })
	}
	liveMine := func(id string) []string {
		return slices.DeleteFunc(view.LiveHeldBy(capHolder, id), func(r string) bool { return slices.Contains(released, r) })
	}
	// A bundle forming takes its candidates rather than the drain's order,
	// the rest of this move and each move after it, until its lane opens
	// (drain_form.go).
	form := former{repoRoot: repoRoot, st: &st, plan: plan, area: planArea(repoRoot, plan), passed: passedLead}
	queue := lapsedLast(plan.Dispositions, st.Lapsed)
	if st.Forming != nil {
		fq, note, ok := form.queue()
		if note != "" {
			leaseNotes = append(leaseNotes, note)
		}
		if ok {
			queue = fq
		}
	}
	// startAsked says the move has asked what would refuse a lane's start
	// whatever its issue (drainStartRefusal).
	startAsked := false
walk:
	for qi := 0; qi < len(queue); qi++ {
		v := queue[qi]
		if v.Outcome != capture.DrainEligible || visited[v.ID] {
			continue
		}
		visited[v.ID] = true
		// An issue this drain has in hand is left; one it handed back is
		// taken up again once its record has changed on origin
		// (drain_readmit.go).
		if st.taken(v.ID, blobs) {
			if i := slices.IndexFunc(runs, func(r State) bool { return r.covers(v.ID) && !r.issueHandedBack() }); i >= 0 {
				if why := waitsUntakenTo(repoRoot, runs[i], o.driverIsSelf); why != "" {
					res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckNeedsPerson, Reason: why})
				}
			}
			continue
		}
		// An issue the skip list holds back is passed over before anything
		// is pushed or asked over it (drain_skip.go).
		if iss, ok := plan.OpenIssue(v.ID); ok {
			if s, ok := skipOf(repoRoot, st, iss); ok {
				res.Passed = append(res.Passed, skipPassed(v.ID, s))
				continue
			}
			if d.PassOver != nil {
				if why := d.PassOver(v.ID, iss.FoundAt); why != "" {
					res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckNeedsPerson, Reason: termsafe.Sanitize(why)})
					continue
				}
			}
			// So is one still to be judged whose fenced judge has failed over
			// it as often as it is given.
			if fencedJudge(o) && judgementFor(st, v.ID, remedyDigest(iss.Remedy)) == nil {
				n, err := judgeFailures(repoRoot, v.ID, remedyDigest(iss.Remedy))
				if err != nil {
					return refuseMoved(err)
				}
				if n >= judgeFailureLimit {
					res.Passed = append(res.Passed, judgeGaveUpPassed(v.ID))
					continue
				}
			}
		}
		// A bundle's lead whose start was refused earlier in the drive is
		// passed over for the rest of it, as the move that refused it did; one
		// another held counts as held work, as the single path's does, until
		// the drive's wait on it ends.
		if p, ok := d.passedLead(v.ID); ok {
			reason := "the drive passed it over for the rest of this run: " + p.Reason
			if p.Contention {
				reason = "another held it when its bundle's start was refused, and the drive looks again once its wait ends: " + p.Reason
				held = append(held, reason)
			}
			res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: p.Check, Reason: reason})
			continue
		}
		if l, ok := lapseOf(st, v.ID); ok && now.Before(l.coolDownEnds()) {
			ends := l.coolDownEnds()
			if cooling.IsZero() || ends.Before(cooling) {
				cooling = ends
			}
			res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckLapsed,
				Reason: fmt.Sprintf("its judgement request lapsed unanswered at %s, and it is asked again no sooner than %s, so another account has a window to take it",
					stamp(l.LapsedAt), stamp(ends))})
			continue
		}
		// A run of the issue here that was not handed back passes it over,
		// in progress or complete: a complete one landed its pull request,
		// which may still be open, and a second run would open a second.
		// One handed back does too without origin, where nothing says
		// whether its record has changed since; on origin the hand-back's
		// tombstone and this drain's routes say so (drain_readmit.go).
		if i := slices.IndexFunc(runs, func(r State) bool { return r.covers(v.ID) && !r.issueHandedBack() }); i >= 0 {
			if why := waitsUntakenTo(repoRoot, runs[i], o.driverIsSelf); why != "" {
				res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckNeedsPerson, Reason: why})
				continue
			}
			reason := "this checkout already has run " + runs[i].RunID + " for it; drive or finish that run"
			if runs[i].Complete() {
				reason = "this checkout's run " + runs[i].RunID + " for it is complete, and what it landed settles the issue, so no second run opens for it"
			}
			res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckRun, Reason: reason})
			continue
		}
		if i := slices.IndexFunc(runs, func(r State) bool { return r.covers(v.ID) }); i >= 0 && origin == nil {
			res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckRun,
				Reason: "this checkout's run " + runs[i].RunID + " for it was handed back, and with no remote named " + claim.Remote +
					" the drain cannot tell whether its record has changed since; it is a person's"})
			continue
		}
		iss, ok := plan.OpenIssue(v.ID)
		if !ok {
			continue
		}
		// An issue with no found_at path cannot be reserved: it is handed
		// back before any judgement is asked over it, and the drain moves on.
		var footprint []string
		if reserving {
			if footprint, ok = issueFootprint(repoRoot, iss); !ok {
				r := noFoundAtHandBack(v.ID, now)
				r.Blob = blobs.of(v.ID)
				st.HandBacks = append(st.HandBacks, r)
				res.Routed = append(res.Routed, r)
				continue
			}
		}
		if view != nil {
			// A hand-back published on origin, by any copy, stands until a
			// person changes the issue's record there: the drain passes it
			// over before anything is pushed or asked (spc-2610161044461448
			// step 3).
			if why := view.HandBack(v.ID, now); why != "" {
				res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckReservation,
					Reason: termsafe.Sanitize(why) + "; passed over with nothing pushed and no judgement asked: it is a person's until its record changes"})
				continue
			}
			// Under --take-over, this person's own reservation from another
			// copy holds nothing off: the reservation act below takes it over
			// (spc-2610161044461448 step 15). A hosted session that restarted
			// lost its local tier, so its earlier copy is another copy; it is
			// still this person's only when its holder id is (claim.Self): kept
			// across sessions by ABCD_HOLDER_ID, or declared in holder-ids. A
			// restart that minted a fresh id reads its earlier holds as another
			// person's, which no take-over moves.
			if why := view.Contention(v.ID, footprint, now, capHolder, o.TakeOver); why != "" {
				// The reason quotes what another writer chose (a reserved
				// footprint), and the agent driving the drain reads it.
				why = termsafe.Sanitize(why) + "; passed over with nothing pushed and no judgement asked"
				if r, ok := view.Lookup(v.ID); ok && r.State == claim.StateLive && r.Copy != claim.CopyThis && capHolder.Owns(r.Holder) {
					why += "; it is your own reservation from another copy: to move it to this one, run `abcd drain --take-over`"
				}
				res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: CheckReservation, Reason: why})
				held = append(held, termsafe.Sanitize(why))
				continue
			}
		}
		if !startAsked {
			startAsked = true
			if err := drainStartRefusal(repoRoot, drainLaneOptions(o, st, footprint, &plan, rule)); err != nil {
				if r, ok := AsRefusal(err); ok {
					reviewStopped(r)
					// A hold an earlier move took for this issue's judgement
					// is given up with the move.
					if clause, _, _ := holds.release(v.ID, ""); clause != "" {
						r.Reason += "; " + clause
					}
				}
				return refuseMoved(err)
			}
		}
		hold, owned := ownHold(view, v.ID, footprint)
		if slices.Contains(released, v.ID) {
			hold, owned = claim.Reservation{}, false
		}
		judged := judgementFor(st, v.ID, remedyDigest(iss.Remedy))
		// routedHold is the hold a routed judge's no was asked on in this
		// move, which the move's view, fetched before it was taken, cannot
		// show: the lane opens on it as on one the view shows.
		var routedHold *DrainHold
		if j := judged; j == nil || j.Answer != JudgementNo {
			// The drain's hold is taken once per request: a request awaited
			// over this issue keeps the one it took, and a poll never renews
			// it (dcn-2610161315385888). It is kept only while the move's view
			// still shows its commit at the tip: one released or renewed by
			// hand since, or released by a move whose state write then
			// failed, is no hold any longer, so the issue is reserved again
			// (or, renewed by hand, left on the person's own reservation)
			// before the judgement is asked.
			var judgeHold *DrainHold
			if p := st.Judging; p != nil && p.Issue == v.ID {
				judgeHold = p.Hold
				if judgeHold != nil && view != nil {
					if r, ok := view.Lookup(v.ID); !ok || r.Commit != judgeHold.Commit {
						holds.forget(v.ID, judgeHold.Commit)
						judgeHold = nil
					}
				}
			}
			if reserving && !owned && judgeHold == nil {
				// At the cap no reservation is made and no judgement asked:
				// the drain waits for a pull request to merge.
				if capHolder.Known() && capErr == nil {
					if mine := liveMine(v.ID); len(mine) >= capLimit {
						capped = mine
						delete(visited, v.ID)
						break
					}
				}
				h, err := reserveForJudgement(repoRoot, v.ID, footprint, o.TakeOver, now)
				if err != nil {
					if r, ok := AsRefusal(err); ok && r.capped != nil {
						capped = r.capped
						delete(visited, v.ID)
						break
					}
					if r, ok := AsRefusal(err); ok && r.Contention {
						res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: r.Check, Reason: termsafe.Sanitize(r.Reason)})
						held = append(held, termsafe.Sanitize(r.Reason))
						continue
					}
					return refuseMoved(err)
				}
				holds.add(v.ID, h, true)
				judgeHold = h
			}
			judging, err := requestJudgement(repoRoot, iss, v, st.Judging, now)
			if err != nil {
				return refuseMoved(err)
			}
			judging.Hold = judgeHold
			st.Judging = &judging
			pruneLapse(&st, v.ID)
			// The decision adapter, when eligibility-residual is turned on,
			// and then a judge routed to a runner answer in this move, taken
			// as the host's answer is; one that does not answer leaves the
			// host's request standing, and is not asked again for it
			// (drain_decide.go, drain_judge.go). Each is marked asked alone,
			// and only once it was: a runner that never started is started
			// by a later move, whatever the adapter did.
			var taken *DrainJudgement
			clause := ""
			if judging.AdapterAsked {
				clause = adapterAskedClause(v.ID)
			} else {
				var adapterAsked bool
				if taken, clause, adapterAsked, err = adapterJudgement(d.Context, repoRoot, o, judging, plan, &st, now); err != nil {
					return refuseMoved(err)
				}
				if taken == nil && adapterAsked {
					st.Judging.AdapterAsked = true
				}
			}
			if taken == nil {
				// A fenced judge's request is asked of it again by any move:
				// no other may answer it.
				if judging.RoutedAsked && !judging.FencedEnd && !d.AskJudgeAgain {
					clause = joinNext(clause, judgeAskedClause(v.ID))
				} else {
					var routed string
					var started bool
					if taken, routed, started, err = routedJudgement(repoRoot, iss, v, judging, plan, &st, o, d, now); err != nil {
						var gave *judgeGaveUp
						if !errors.As(err, &gave) {
							return refuseMoved(err)
						}
						// The issue is passed over, its request and its hold let
						// go, and the walk takes the next one.
						p := judgeGaveUpPassed(v.ID)
						res.Passed = append(res.Passed, p)
						note := v.ID + " is passed over: " + p.Reason
						if said, _, _ := holds.release(v.ID, ""); said != "" {
							note += "; " + said
						}
						leaseNotes = append(leaseNotes, note)
						st.Judging = nil
						continue
					}
					clause = joinNext(clause, routed)
					if taken == nil && started {
						st.Judging.RoutedAsked = true
					}
				}
			}
			if taken == nil {
				res.Next = joinNext(judgementMove(*st.Judging), clause)
				return finish(true)
			}
			taken.Hold = judging.Hold
			if err := take(*taken); err != nil {
				return refuseMoved(err)
			}
			if taken.Answer != JudgementNo || !taken.Applied {
				continue
			}
			judged, routedHold = &st.Judgements[len(st.Judgements)-1], judging.Hold
		}
		st.Judging = nil
		// A no over a lead with candidates under a cap above 1 forms a bundle
		// rather than opening the lead's lane, and the move goes on to its
		// candidates; a no over a candidate joins the bundle, which opens
		// once it reaches the cap (drain_form.go).
		// A reservation this person made or renewed by hand is never the
		// drain's: such a candidate is left as it stands and the bundle
		// forms without it, and such a lead's lane opens alone, on it.
		fh, byHand := formingHold(hold, owned, view != nil, judged, routedHold)
		// An issue whose no is recorded but whose hold is gone (released
		// when a window closed after the answer, or lapsed) is reserved
		// again before it forms or joins a bundle, under the same cap a
		// judgement's reservation counts against; one that cannot be
		// reserved does not join, and at the cap the bundle opens as it
		// stands.
		if !byHand && fh == nil && reserving && form.forms(v.ID) {
			if capHolder.Known() && capErr == nil {
				if mine := liveMine(v.ID); len(mine) >= capLimit {
					capped = mine
					delete(visited, v.ID)
					break
				}
			}
			h, err := reserveForJudgement(repoRoot, v.ID, footprint, o.TakeOver, now)
			if err != nil {
				if r, ok := AsRefusal(err); ok && r.capped != nil {
					capped = r.capped
					delete(visited, v.ID)
					break
				}
				if r, ok := AsRefusal(err); ok && r.Contention {
					res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: r.Check, Reason: termsafe.Sanitize(r.Reason)})
					held = append(held, termsafe.Sanitize(r.Reason))
					continue
				}
				return refuseMoved(err)
			}
			if h == nil {
				// This person's own live reservation, renewed: never the
				// drain's.
				byHand = true
			} else {
				holds.add(v.ID, h, true)
				fh = h
			}
		}
		if byHand && st.Forming != nil {
			res.Passed = append(res.Passed, handHeldPassOver(v.ID, st.Forming.Lead))
			continue
		}
		if !byHand {
			if lead, full := form.join(v.ID, fh); lead {
				queue, _, _ = form.queue()
				qi = -1
				continue
			} else if st.Forming != nil {
				if full {
					break
				}
				continue
			}
		}
		// Every lane runs on the drain's pace, not on what the configuration
		// resolves when it opens, and is admitted under the rule this move
		// loaded and judged the issue by (drainLaneOptions).
		lane := drainLaneOptions(o, st, footprint, &plan, rule)
		if owned {
			lane.held = &heldReservation{at: hold.ClaimedAt, note: fmt.Sprintf("reserved %s on %s for this copy until %s before its judgement, footprint: %s",
				v.ID, claim.Remote, stamp(hold.EffectiveExpiry), strings.Join(hold.Footprint, ", "))}
			// The fork check the hold's reservation could not make or waived
			// is the recorded judgement's, whichever move opens the lane.
			if h := judged.Hold; h != nil && h.Commit == hold.Commit {
				lane.held.forkUnchecked, lane.held.forkAllowed = h.ForkUnchecked, h.ForkAllowed
				if h.ForkUnchecked != "" {
					lane.held.note += "; " + claim.ForkUncheckedLine(h.ForkUnchecked)
				}
				if h.ForkAllowed != "" {
					lane.held.note += "; " + claim.ForkAllowedLine(h.ForkAllowed)
				}
			}
		} else if h := routedHold; h != nil {
			lane.held = heldOn(v.ID, *h, footprint)
		}
		holds.starting(v.ID)
		if drainBeforeStart != nil {
			drainBeforeStart(v.ID)
		}
		started, err := startLane(repoRoot, v.ID, lane)
		if err != nil {
			r, ok := AsRefusal(err)
			// At the cap the lane's own reservation is not made: the drain
			// waits for a pull request to merge, the judgement kept.
			if ok && r.capped != nil {
				if clause, _, _ := holds.release(v.ID, ""); clause != "" {
					res.Next = joinNext(res.Next, clause)
				}
				capped = r.capped
				break
			}
			// A reservation refused for a reason of this checkout's own (no
			// username, origin not answering, the reservations unreadable
			// here) stops the drain's move; another's hold passes over the
			// issue. Either way the judgement taken above is kept.
			if !ok || (r.Stage == StageReservation && !r.Contention) {
				return refuseMoved(err)
			}
			// A review set the start refused (one that does not resolve, or a
			// reviewer a drive's runners cannot launch) is the machine's or the
			// repository's, not this issue's: it would refuse every issue after
			// this one, each reserved and judged first, so it stops the move,
			// the judgement's reservation released, and a drive ends on its
			// reason and remedy.
			if r.Stage == StageReview {
				reviewStopped(r)
				if clause, _, _ := holds.release(v.ID, ""); clause != "" {
					r.Reason += "; " + clause
				}
				return refuseMoved(err)
			}
			// A peer the start's own check could not read, there since the
			// move's check above, stops the move with the move's refusal:
			// it would hold every issue after this one as well.
			if err := unreadableRefusal(repoRoot, r.unjudged); err != nil {
				return refuseMoved(err)
			}
			// The reason may quote what another writer chose (a reserved
			// footprint), and the agent driving the drain reads it.
			reason := termsafe.Sanitize(r.Reason)
			// A reservation the drain took for the judgement is no lane's now.
			if clause, _, _ := holds.release(v.ID, ""); clause != "" {
				reason += "; " + clause
			}
			res.Passed = append(res.Passed, Excluded{ID: v.ID, Check: r.Check, Reason: reason})
			if r.Contention {
				held = append(held, reason)
			}
			continue
		}
		holds.keep(v.ID)
		st.Lanes = append(st.Lanes, DrainLane{Issue: v.ID, RunID: started.RunID, OpenedAt: now, Outcome: DrainLaneInProgress})
		res.Start = &started
		res.Next = fmt.Sprintf("drive %s's lane, run %s: %s; run `abcd drain` again once it is handed back or its pull request is open",
			v.ID, started.RunID, started.Next)
		return finish(true)
	}
	st.Judging = nil
	// A bundle forming opens once no candidate is left, or the person's
	// live reservations are at the cap: it opens as it stands rather than
	// waiting (drain_form.go).
	if st.Forming != nil {
		opened := openBundle(repoRoot, o, &st, &plan, rule, holds, view, now)
		if opened.left != "" {
			leaseNotes = append(leaseNotes, opened.left)
		}
		switch {
		case opened.err != nil:
			return refuseMoved(opened.err)
		case opened.start != nil:
			res.Start = opened.start
			res.Next = bundleNext(st.Lanes[len(st.Lanes)-1], *opened.start)
			return finish(true)
		case opened.passed != nil && opened.moved:
			// A lead whose found_at moved since the drain reserved it is
			// reserved again on its new path by the next move, which forms
			// the bundle again; its holds are released on the move's way out.
			res.Passed = append(res.Passed, *opened.passed)
			res.Next = "the bundle's lane did not open: " + opened.passed.Reason + "; run `abcd drain` again, which reserves " + opened.passed.ID + " on its new path and forms the bundle again"
			return finish(true)
		case opened.passed != nil:
			// A bundle whose start is refused is passed over as a single
			// lane's lead is, and the move goes on in the drain's order: its
			// holds are released now, its lead is passed over for the rest of
			// the move (and of a drive, DrainOptions.PassedLeads), and its
			// members go back among the eligible issues, each reserved again
			// before it opens or forms.
			res.Passed = append(res.Passed, *opened.passed)
			res.passedLeads = append(res.passedLeads, DrainPassedLead{Excluded: *opened.passed, Contention: opened.contention})
			if opened.contention {
				held = append(held, opened.passed.Reason)
			}
			for _, id := range opened.issues {
				if clause, _, _ := holds.release(id, ""); clause != "" {
					leaseNotes = append(leaseNotes, clause)
				}
				released = append(released, id)
				// The lead is walked no more in this move, whichever queue
				// it came by; each member is walked again.
				visited[id] = id == opened.passed.ID
			}
			queue, capped = lapsedLast(plan.Dispositions, st.Lapsed), nil
			goto walk
		}
		capped = opened.capped
	}
	// At the cap, or with only work others hold left, the drain waits and
	// keeps its judgements; it stops as empty only when nothing eligible is
	// left, held or not (drain_wait.go).
	if capped != nil {
		capHeld := res.Held
		if capHeld != nil {
			c := *capHeld
			c.Live = len(capped)
			capHeld = &c
		}
		why := capWaitText(capped, runs, countsPhrase(len(working), inWorkLimit, capHeld))
		if ok, r, err := inHand(why); ok {
			// Prior waits are not kept: the move drives the lanes in work.
			return r, err
		}
		return finish(waitMove(&st, &res, prevWait, DrainWaitCap, why, now, time.Time{}))
	}
	if len(held) > 0 {
		if ok, r, err := inHand(heldWaitText(held, len(st.Judgements))); ok {
			return r, err
		}
		return finish(waitMove(&st, &res, prevWait, DrainWaitHeld, heldWaitText(held, len(st.Judgements)), now, cooling))
	}
	if ok, r, err := inHand("nothing else eligible is left to open beside it"); ok {
		return r, err
	}
	var standing []DrainConnected
	if standingLanes > 0 {
		standing = st.drainConnected(repoRoot, d, o.roots(repoRoot), now)
	}
	if !cooling.IsZero() {
		// A review a step may move is looked at again no later than the
		// lapsed request is asked again.
		if slices.ContainsFunc(standing, DrainConnected.steppable) {
			waitOnStanding(&st, &res, standing, prevWait,
				"a lapsed judgement request's issue is asked again once its cool-down has passed; "+connectedStaysOpen, now, cooling)
			return finish(true)
		}
		at := stamp(cooling)
		res.Next = fmt.Sprintf("nothing to ask before %s: the only eligible work left is a lapsed judgement request's issue, asked again once its cool-down has passed; run `abcd drain` again at or after %s", at, at)
		return finish(true)
	}
	if passed := passedInProgress(st, d); len(passed) > 0 {
		return finish(passedOnlyMove(&res, passed, d, "nothing eligible is left"))
	}
	if standingLanes > 0 {
		waitOnStanding(&st, &res, standing, prevWait, "nothing eligible is left; "+connectedStaysOpen, now, time.Time{})
		return finish(true)
	}
	st.Stopped, st.EndedAt = DrainStoppedEmpty, &now
	res.Next = fmt.Sprintf("nothing eligible is left: the drain opened %d lane(s) and ends here", len(st.Lanes))
	return finish(true)
}

// admitDrainLane records the drain's rule on its lane in progress whose run
// names no admission, as a lane opened before runs recorded theirs does, so the
// records step that refused it goes on (admitResumed). Only the rule the drain
// began under is the one that admitted the lane: a move whose rule is another
// record leaves the run as it is, and its records step stays refused. The admission
// saves the run whole, through save (Options.laneSave).
func admitDrainLane(repoRoot string, st DrainState, run State, rule drainrule.Rule, now time.Time, save saveFrame) (State, error) {
	if rule.Record == "" || recordid.CanonADRID(st.Rule) != rule.Record {
		return run, nil
	}
	if err := admitLate(repoRoot, run.RunID, Admitted{Kind: landings.KindDrain, Record: rule.Record, Path: rule.Path}, now, save); err != nil {
		return run, err
	}
	return ReadState(repoRoot, run.RunID)
}

// passedOnlyMove is a move whose only lanes left are the drive passed over: the drain
// would have stopped, why, and stays open instead, so a later drive takes them up through
// its own claim and judge; the move names each lane and writes the drain's state as any
// move does. A lane the drive set aside (d.SetAside) is named as set aside, which the drive
// tries again, one whose connected review is a session's (d.LeftToSession) as that, and one
// passed over for its file's version as one it may not save.
func passedOnlyMove(res *DrainResult, passed []DrainLane, d DrainOptions, why string) bool {
	res.passedOnly = passed
	var names, aside, session []string
	for _, l := range passed {
		name := fmt.Sprintf("%s's lane, run %s", l.Issue, l.RunID)
		switch {
		case slices.Contains(d.SetAside, l.RunID):
			aside = append(aside, name)
		case slices.Contains(d.LeftToSession, l.RunID):
			session = append(session, name)
		default:
			names = append(names, name)
		}
	}
	var parts []string
	if len(names) > 0 {
		parts = append(parts, fmt.Sprintf("ones this drive passed over, since it may not save them: %s; a drive that may save them takes them up",
			strings.Join(names, "; ")))
	}
	if len(aside) > 0 {
		parts = append(parts, fmt.Sprintf("ones this drive set aside, each blocked past the stuck bound on what the drive cannot end: %s; the drive tries them again once an hour, and a later drive takes them up",
			strings.Join(aside, "; ")))
	}
	if len(session) > 0 {
		parts = append(parts, fmt.Sprintf("ones whose connected review is a session's to send: %s; `abcd implement step` in a session goes on with each",
			strings.Join(session, "; ")))
	}
	res.Next = fmt.Sprintf("%s, and the only lanes left in progress are %s; the drain stays open", why, strings.Join(parts, "; and "))
	return true
}

// leftToItsDriver is a move's next over a lane in progress whose run another session
// drives at another version (mayWholeSave): the lane is left to that session and the
// move ends as it does over any lane in progress, without refusing, so each move says it
// once and the drain goes on once the lane is handed back or its pull request opens.
func leftToItsDriver(l DrainLane, left *Refusal) string {
	return fmt.Sprintf("%s's lane, run %s, is left as its file stands: %s; %s; run `abcd drain` again once it is handed back or its pull request is open",
		l.Issue, l.RunID, fsutil.RedactHome(left.Reason), fsutil.RedactHome(left.Remedy))
}

// joinNext joins the clauses of a move's next step that are not empty with
// "; ", so a step that was empty never starts or ends with the separator.
func joinNext(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "; ")
}

// ownHold is this copy's live reservation of id in view, when its footprint
// covers footprint: the one the drain took before it asked the judgement
// over id. False with no view.
func ownHold(view *claim.Snapshot, id string, footprint []string) (claim.Reservation, bool) {
	if view == nil {
		return claim.Reservation{}, false
	}
	r, ok := view.Lookup(id)
	if !ok || r.Copy != claim.CopyThis || r.State != claim.StateLive || !covers(r.Footprint, footprint) {
		return claim.Reservation{}, false
	}
	return r, true
}

// capPhrase names a drain's cap.
func capPhrase(max int) string {
	if max == 0 {
		return "no cap (all)"
	}
	return fmt.Sprintf("--max %d", max)
}

// owedNext is the drain's next for l, whose run's lane is in progress only for
// the withdrawal its hand-back owes (owedArming): the step that tries it again,
// or, past the stuck bound's minutes since the lane began owing it (owedPast),
// that a person withdraws the arming or decides the lane, the reservation kept
// and renewed all the while.
func owedNext(l DrainLane, run State, b stuckBounds, now time.Time) string {
	lane := run.Lanes[run.current()]
	if mins, tried, past := owedPast(run, lane, b, now); past {
		return fmt.Sprintf("%s's lane, run %s, needs a person: %s; run `abcd drain` again routes the hand-back once the forge reports no arming",
			l.Issue, l.RunID, owedToPerson(lane, mins, tried, b))
	}
	// Each clause stands alone, the host session's step in a clause of its
	// own, so a drive's wait that leaves the step out keeps the rest whole
	// (inHandNext; dcn-2612050649549997, reversed).
	return joinNext(fmt.Sprintf("%s's lane, run %s, is handed back with pull request #%d still armed", l.Issue, l.RunID, lane.PR),
		fmt.Sprintf("drive it with `abcd implement step --run %s`", l.RunID),
		"each step of it tries the withdrawal again and the drain renews its reservation",
		"run `abcd drain` again routes the hand-back once the forge reports no arming")
}

// laneOutcome reads what an issue run has come to: handed back (with the
// hand-back), a pull request opened (armed or left open), done, or in
// progress. A lane handed back whose pull request is still armed (armingOwed)
// is in progress: it is not finished until the forge reports no arming, so the
// drain's moves and `drain --drive` keep stepping it (each step tries the
// withdrawal again) and renewing its reservation, and route the hand-back
// only once it has been withdrawn.
func laneOutcome(run State) (string, int, *HandBack) {
	i := run.current()
	if run.Complete() || i < 0 {
		// A lane done before the drain read it keeps its pull request.
		pr := 0
		for _, l := range run.Lanes {
			if l.PR > 0 {
				pr = l.PR
			}
		}
		return DrainLaneDone, pr, nil
	}
	l := run.Lanes[i]
	switch {
	case armingOwed(l):
		return DrainLaneInProgress, 0, nil
	case l.HandBack != nil:
		return DrainLaneHandedBack, 0, l.HandBack
	case landedAwaitingMerge(l):
		return DrainLanePullRequest, l.PR, nil
	}
	return DrainLaneInProgress, 0, nil
}

// landedAwaitingMerge reports whether a run's current lane l has landed and
// waits only for a person to merge its pull request: the landing opened it
// and armed it or left it open, and nothing was handed back or is owed. The
// drain and build next's series both read this one predicate, so a lane in
// this state counts as done for each and neither waits on the merge, which is
// a person's gate (iss-2610111014218303).
func landedAwaitingMerge(l Lane) bool {
	return !armingOwed(l) && l.HandBack == nil && l.Landing != nil && l.Landing.Merge != ""
}

// awaitingMerge is landedAwaitingMerge over run's current lane, false for a
// complete run or one with no current lane.
func awaitingMerge(run State) bool {
	i := run.current()
	return !run.Complete() && i >= 0 && landedAwaitingMerge(run.Lanes[i])
}

// drainCounts totals the drain as st holds it (scope 8), with the rule's flags
// and the issues passed over as this call read them. The spend reads each
// lane's run; a run whose state cannot be read is named, not refused, since a
// summary that will not render is worse than one that says it is a floor.
func drainCounts(repoRoot string, st DrainState, flags []DrainRoute, passed []Excluded) DrainCounts {
	c := DrainCounts{LanesOpened: len(st.Lanes), RuleFlags: len(flags), Judgements: len(st.Judgements), Passed: len(passed),
		Spend: DrainSpend{Unread: []string{}}}
	for _, l := range st.Lanes {
		switch l.Outcome {
		case DrainLaneInProgress:
			c.InProgress++
		case DrainLaneHandedBack:
			c.LanesHandedBack++
		}
		if l.PR > 0 {
			c.PullRequests++
		}
		run, err := ReadState(repoRoot, l.RunID)
		if err != nil {
			c.Spend.Unread = append(c.Spend.Unread, l.RunID)
			continue
		}
		for _, rl := range run.Lanes {
			c.Spend.Implementers += len(rl.Receipts)
			for _, round := range rl.Validation {
				for _, v := range round.Validators {
					if v.Verdict != "" {
						c.Spend.Validators++
					}
				}
			}
		}
	}
	c.Spend.AgentRuns = c.Spend.Implementers + c.Spend.Validators
	c.HandBacksByPR = []DrainPRHandBacks{}
	at := map[int]int{}
	for _, l := range st.Lanes {
		if _, seen := at[l.PR]; l.PR > 0 && !seen {
			at[l.PR] = len(c.HandBacksByPR)
			c.HandBacksByPR = append(c.HandBacksByPR, DrainPRHandBacks{PR: l.PR, Issue: l.Issue, Kinds: []string{}})
		}
	}
	for _, r := range st.HandBacks {
		switch r.Route {
		case RoutePromoted:
			c.Promotions++
		case RouteDecisionRecord:
			c.DecisionRecords++
		case RouteHome:
			c.Homes++
		}
		l, ok := routedLane(st, r)
		i, opened := at[l.PR]
		if !ok || l.PR <= 0 || !opened {
			c.HandBacksNoPR++
			continue
		}
		e := &c.HandBacksByPR[i]
		e.HandBacks++
		if !slices.Contains(e.Kinds, r.Kind) {
			e.Kinds = append(e.Kinds, r.Kind)
		}
	}
	return c
}

// fieldFlags are the rule's hand-backs over the ledger: each open issue the
// rule hands back, flagged naming the rule that did. They are written nowhere
// (decision 8: the classification is re-derived every run). An issue an
// earlier release's drain promoted, among routed in the state it wrote, reads
// as promoted on every move after, and that is the drain's own hand-back,
// counted once among routed's promotions; it is not flagged as the rule's as
// well. A drain now mints nothing for a user moment (dcn-2612161143490004,
// dcn-2612161203110730), so no new promotion is ever routed. So, alike, is an issue
// the drain marked decision_needed: on its own trust-rule hand-back, which
// reads as decision-needed on every move after and is counted once among
// routed's decision records (spc-2609212015054359 step 6). A flag says which it
// is by its fields: `from` is "field" and `route` is "rule", with the rule in
// `rule`, where an earlier release's routed promotion has `route` "promoted"
// and its draft.
func fieldFlags(plan capture.DrainPlan, routed []DrainRoute) []DrainRoute {
	out := []DrainRoute{}
	for _, v := range plan.Dispositions {
		if v.Outcome != capture.DrainHandBack {
			continue
		}
		if v.Rule == capture.RulePromoted && slices.ContainsFunc(routed, func(r DrainRoute) bool {
			return r.Route == RoutePromoted && r.Issue == v.ID
		}) {
			continue
		}
		if v.Rule == capture.RuleDecisionNeeded && slices.ContainsFunc(routed, func(r DrainRoute) bool {
			return r.Route == RouteDecisionRecord && r.Issue == v.ID
		}) {
			continue
		}
		out = append(out, DrainRoute{Issue: v.ID, From: "field", Kind: string(v.Rule), Route: RouteRule, Rule: string(v.Rule),
			Reason: v.Reason, Wrote: "nothing: a flag in this summary"})
	}
	return out
}

// routeHandBack routes a hand-back by its kind (scope 5), from a lane or from
// the host judgement before one opened, and makes the one record change a
// route makes. A hand-back mints nothing, no intent and no issue
// (dcn-2612161143490004, dcn-2612161203110730): it returns the issue to the product thinker or the
// technical facilitator, who decides what becomes of it. A user moment is
// routed home with what to look at written onto the open issue as its
// handed_back: line and nothing else (markUserVisible); a trust rule is
// flagged and marked, `decision_needed:` holding its question written onto
// the open issue and nothing else (markDecisionNeeded); every other kind is a
// flag and writes nothing. A line or a marker a killed call already wrote is
// found, not written twice.
//
// A move planned from origin (origin not nil) writes only onto an issue this
// checkout holds as origin's default branch does: one absent here, or held
// here as another record, is not written here, and the route says why. The
// hand-back is still published on origin by the release that follows
// (spc-2610161044461448 step 3), so a person whose checkout holds the record
// takes it up.
//
// A drive's move, its records kept outside the checkout, comes here for
// either of the two kinds that write only in a checkout with no remote named
// origin: elsewhere handBackRouter keeps each as a note instead
// (drain_notes.go), and a later move outside a drive takes the note in
// through this function.
func routeHandBack(repoRoot, issue, from string, hb HandBack, origin *DrainOrigin, now time.Time) (DrainRoute, error) {
	r := DrainRoute{Issue: issue, From: from, Kind: hb.Kind, Reason: hb.Reason, Wrote: "nothing: a flag in this summary", At: &now}
	switch hb.Kind {
	case HandBackUserVisible:
		r.Route, r.Home = RouteHome, userVisibleHome(issue)
		wrote, here, err := markUserVisible(repoRoot, issue, from, userVisibleNeed(hb.Reason), origin)
		if err != nil {
			return DrainRoute{}, err
		}
		if !here {
			r.Home = "a checkout that holds " + issue + " as " + claim.Remote + "'s default branch does, where a person, or the technical facilitator under facilitator.mode auto, decides what becomes of it"
		}
		r.Wrote = wrote
	case HandBackTrustRule:
		r.Route, r.Question = RouteDecisionRecord, hb.Reason
		wrote, err := markDecisionNeeded(repoRoot, issue, from, hb.Reason, origin)
		if err != nil {
			return DrainRoute{}, err
		}
		r.Wrote = wrote
	case HandBackDesignFinding, HandBackSecondPackage:
		r.Route, r.Home = RouteHome, hb.Home
	case HandBackStuck, HandBackClosed:
		// The lane kept refusing (stuck.go), or its pull request was closed
		// unmerged (drain_finish.go): the issue stays open for a person, and
		// the hand-back names the discard of its run.
		r.Route, r.Home = RouteHome, hb.Home
	default:
		// The lane stopped after its fix rounds (itd-50): the issue stays open
		// with the last findings, a person's to judge.
		r.Route, r.Kind, r.Home = RouteHome, "unachievable", "the issue stays open for a person, with the lane's last findings"
		r.Reason = handBackSummary(issue, hb)
	}
	return r, nil
}

// markDecisionNeeded writes the decision-record marker a trust-rule
// hand-back leaves on the open issue (itd-82 decision 10;
// spc-2609212015054359 step 6): `decision_needed:` holding the question, and
// nothing else in the record changed; no decision record is minted. It
// returns the route's Wrote. A marker a killed call already wrote is found,
// not written twice. A move planned from origin marks only an issue this
// checkout holds as origin's default branch does, as a handed_back: line is
// written only there; the hand-back is still flagged in the summary and published on
// origin, and the route says why the marker is not written here. A drive's
// move, its records kept outside the checkout, writes it only in a checkout
// with no remote named origin, where no note could be judged
// (handBackRouter); elsewhere it keeps a note instead.
func markDecisionNeeded(repoRoot, issue, from, question string, origin *DrainOrigin) (string, error) {
	written := "decision_needed: on " + issue + "'s open record, holding the question; no decision record is minted"
	if held, err := capture.DecisionNeededHolds(repoRoot, issue, question); err == nil && held {
		return written, nil
	}
	why, err := notHeldAsOrigin(repoRoot, issue, origin)
	if err != nil {
		return "", err
	}
	if why != "" {
		return "nothing here: " + why + ", so the decision_needed: marker is not written here; a flag in this summary", nil
	}
	marked, err := capture.MarkDecisionNeeded(capture.DecisionNeededRequest{RepoRoot: repoRoot, ID: issue, Question: question})
	switch {
	case errors.Is(err, capture.ErrUnknownIssueID) || errors.Is(err, capture.ErrTransitionConflict):
		// Resolved, won't-fixed or gone here since the move planned: there
		// is no open issue to mark, and the flag in the summary stands.
		return "nothing: " + issue + " is no longer open in this checkout, so the decision_needed: marker is not written; a flag in this summary", nil
	case err != nil:
		return "", refuse(StageDrain, "", "", "writing the decision_needed: marker onto "+issue+" refused routing its "+from+"'s hand-back: "+fsutil.RedactHome(err.Error()),
			"settle what the capture store names, then run `abcd drain` again; the hand-back is routed then")
	}
	return written + redactedNote(marked.Redacted), nil
}

// userVisibleNeed is the handed_back: line a user moment's hand-back writes:
// what the person, or the technical facilitator on auto, must look at. The
// reason is masked and bounded as a drive's note keeps it, so a hand-back
// routed here and one a drive kept as a note and a later move took in write
// the same line.
func userVisibleNeed(reason string) string {
	return "a user-visible change for a person to look at: " + maskNoteText(reason)
}

// userVisibleHome is where a user moment's hand-back goes: to a person, or to
// the technical facilitator under facilitator.mode auto, who decides what
// becomes of it (dcn-2612161143490004, dcn-2612161203110730).
func userVisibleHome(issue string) string {
	return "a person, or the technical facilitator under facilitator.mode auto: what to look at is on " + issue +
		"'s open record as its handed_back:, and they fix it, reword its remedy, promote it or close it"
}

// markUserVisible writes need onto issue's open record as its handed_back:
// (markHandedBack), the one write a user moment's hand-back makes, and returns
// the route's Wrote and whether it stands in this checkout. A line a killed
// call already wrote is found first: it has changed this checkout's record,
// which origin's no longer matches. A move planned from origin writes it only
// onto an issue this checkout holds as origin's default branch does, as the
// decision-record marker is written only there (markDecisionNeeded).
func markUserVisible(repoRoot, issue, from, need string, origin *DrainOrigin) (string, bool, error) {
	if held, err := capture.HandedBackHolds(repoRoot, issue, need); err == nil && held {
		return handedBackWrote(issue), true, nil
	}
	why, err := notHeldAsOrigin(repoRoot, issue, origin)
	if err != nil {
		return "", false, err
	}
	if why != "" {
		return "nothing here: " + why + ", so handed_back: is not written here; a flag in this summary", false, nil
	}
	wrote, err := markHandedBack(repoRoot, issue, from, need)
	return wrote, err == nil && wrote == handedBackWrote(issue), err
}

// readDrain reads the drain's state; live is false when there is none, or the
// one there has ended.
func readDrain(repoRoot string) (DrainState, bool, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return DrainState{}, false, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	data, err := localtier.ReadInRoot(root, DrainStateRel, maxDrainStateBytes)
	if errors.Is(err, os.ErrNotExist) {
		return DrainState{}, false, nil
	}
	if rf := tierRefusal(StageDrain, "", err); rf != nil {
		return DrainState{}, false, rf
	}
	if err != nil {
		return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s cannot be read as the drain's state: %v", DrainStateRel, err),
			"the drain writes a regular file in a real directory; restore that, or remove "+DrainStateRel)
	}
	// A newer abcd's drain state is refused as that before any strict decode,
	// as the run state's is (decodeState): a field the newer version added is
	// never read as a file that does not parse, whose remedy would throw the
	// newer run's drain away (iss-2610230223231843).
	var peek struct {
		SchemaVersion int `json:"schema_version"`
	}
	if json.Unmarshal(data, &peek) == nil && peek.SchemaVersion > DrainSchemaVersion {
		return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d, which a newer abcd wrote; this abcd reads version %d",
			DrainStateRel, peek.SchemaVersion, DrainSchemaVersion),
			newerWriterRemedy("do not remove the drain state, which holds the drain"))
	}
	var st DrainState
	if err := jsonstrict.Decode(data, &st); err != nil || st.SchemaVersion < drainSchemaVersionUnpinned || st.SchemaVersion > DrainSchemaVersion {
		why := fmt.Sprintf("schema_version %d (this abcd reads %d to %d)", st.SchemaVersion, drainSchemaVersionUnpinned, DrainSchemaVersion)
		if err != nil {
			why = err.Error()
		}
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" does not parse as the drain's state: "+why,
			"the drain is the file's only writer; restore it or remove it")
	}
	if st.SchemaVersion == drainSchemaVersionUnpinned {
		if p := cmp.Or(st.pinned(), st.overridden()); p != "" {
			return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d but carries %s, which version %d never wrote",
				DrainStateRel, st.SchemaVersion, p, st.SchemaVersion),
				"the drain is the file's only writer; restore it or remove it")
		}
	}
	if st.SchemaVersion <= drainSchemaVersionUnspent {
		if p := st.judgeSpent(); p != "" {
			return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d but carries %s, which version %d never wrote",
				DrainStateRel, st.SchemaVersion, p, st.SchemaVersion),
				"the drain is the file's only writer; restore it or remove it")
		}
	}
	// version is the file's own, before an older one is read as the current.
	version := st.SchemaVersion
	if version <= drainSchemaVersionUnworked && st.InWorkMax != nil {
		return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d but carries `in_work_max`, which version %d never wrote",
			DrainStateRel, version, version),
			"the drain is the file's only writer; restore it or remove it")
	}
	if version <= drainSchemaVersionUnreviewed && st.Waiting == DrainWaitReview {
		return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d but carries `waiting: %s`, which version %d never wrote",
			DrainStateRel, version, DrainWaitReview, version),
			"the drain is the file's only writer; restore it or remove it")
	}
	if st.SchemaVersion <= drainSchemaVersionUnbundled {
		if p := st.bundled(); p != "" {
			return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s is schema version %d but carries %s, which version %d never wrote",
				DrainStateRel, st.SchemaVersion, p, st.SchemaVersion),
				"the drain is the file's only writer; restore it or remove it")
		}
		// A drain before bundles started with the bundled cap.
		bundled := bundledBundleMax()
		st.BundleMax = &bundled
		// Read as the current version; a write sets the one it stores by the
		// wait the state holds (writtenVersion), not this one.
		st.SchemaVersion = DrainSchemaVersion
	}
	if version <= drainSchemaVersionUnworked {
		// A drain before the limit held one lane in work at a time.
		limit := bundledInWorkMax()
		st.InWorkMax = &limit
	}
	if version <= drainSchemaVersionUnreviewed {
		st.SchemaVersion = DrainSchemaVersion
	}
	if !inWorkMaxWritten(st.InWorkMax) {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a limit on lanes in work the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if !st.bundlesWritten() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a bundle or a bundle cap the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if p := st.judgePlaced(); p != "" {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" carries "+p+", which the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	// The stored pace names the layers and origins the resolver writes, so no
	// other text reaches the drain's --json payload or the refusal of a move
	// typed with another pace (iss-2610121206163414).
	if st.Pace != nil && !st.Pace.written() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a pace the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	// The stored lane, hand-back and judgement text carries no control, bidi
	// or zero-width rune, so none reaches the drain's --json payload; the
	// refusal does not echo it (iss-2610121505153157).
	if !st.OriginWait.written() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a wait on origin the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if !st.textWritten() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" carries text the drain never writes: a control, bidi or zero-width character in its rule, a lane, a hand-back or a judgement",
			"the drain is the file's only writer; restore it or remove it")
	}
	if !st.waitWritten() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a wait the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if !st.skipsWritten() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a skip-list entry the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if !st.pendingWritten() {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a pending hand-back the drain never writes",
			"the drain is the file's only writer; restore it or remove it")
	}
	if slices.ContainsFunc(st.Judgements, func(j DrainJudgement) bool { return j.Hold != nil && !gitutil.IsFullSHA(j.Hold.Commit) }) {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a judgement hold that is not a reservation commit",
			"the drain is the file's only writer; restore it or remove it")
	}
	if slices.ContainsFunc(st.Lapsed, func(l DrainLapse) bool { return !validIssueKey(l.Issue) }) {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a lapsed judgement request that is not an issue",
			"the drain is the file's only writer; restore it or remove it")
	}
	if j := st.Judging; j != nil && j.Hold != nil && !gitutil.IsFullSHA(j.Hold.Commit) {
		return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a judgement hold that is not a reservation commit",
			"the drain is the file's only writer; restore it or remove it")
	}
	for _, l := range st.Lanes {
		if !validIssueKey(l.Issue) || !ValidRunID(l.RunID) {
			return DrainState{}, false, refuse(StageDrain, "", "", DrainStateRel+" names a lane that is not an issue and a run",
				"the drain is the file's only writer; restore it or remove it")
		}
	}
	if j := st.Judging; j != nil {
		ctx, cancel := context.WithTimeout(context.Background(), fencedMarkWait)
		defer cancel()
		mark, err := localtier.ReadInRootContext(ctx, root, drainFencedJudgeRel, maxFencedMarkBytes)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			if rf := tierRefusal(StageDrain, "", err); rf != nil {
				return DrainState{}, false, rf
			}
			return DrainState{}, false, refuse(StageDrain, "", "", fmt.Sprintf("%s cannot be read: %v", drainFencedJudgeRel, err),
				"the drain writes a regular file there; remove "+drainFencedJudgeRel)
		}
		j.FencedEnd = err == nil && string(mark) == fencedMarkOf(*j)
	}
	return st, st.Stopped == "", nil
}

// judgeSpent reports the first judge fallback receipt, in a drain state, that
// carries a killed launch's `spent`, which only version 3 and later write, or
// "".
func (s DrainState) judgeSpent() string {
	for i, f := range s.JudgeFallbacks {
		if f.Spent != nil {
			return fmt.Sprintf("`spent` on judge fallback receipt %d", i)
		}
	}
	return ""
}

// judgePlaced reports the first judge fallback receipt, in a drain state, that
// names a `place`, or "". No drain writes one: the key is a lane's review's
// (codex_place.go), and the installed release refuses the whole drain state
// over it.
func (s DrainState) judgePlaced() string {
	for i, f := range s.JudgeFallbacks {
		if f.Place != "" {
			return fmt.Sprintf("`place` on judge fallback receipt %d", i+1)
		}
	}
	return ""
}

// bundled reports the first of version 4's fields a drain state carries,
// which only version 4 and later write, or "".
func (s DrainState) bundled() string {
	switch {
	case s.BundleMax != nil:
		return "`bundle_max`"
	case s.Forming != nil:
		return "`forming`"
	}
	for i, l := range s.Lanes {
		switch {
		case l.Bundle != nil:
			return fmt.Sprintf("`bundle` on lane %d (%s)", i+1, l.Issue)
		case l.Split:
			return fmt.Sprintf("`split` on lane %d (%s)", i+1, l.Issue)
		case l.CIMinutes != nil:
			return fmt.Sprintf("`ci_minutes` on lane %d (%s)", i+1, l.Issue)
		}
	}
	return ""
}

// bundlesWritten reports whether version 4's fields are ones the drain
// writes: a cap resolveBundleMax writes, issue ids for a lane's members and a
// forming bundle's lead and members, and a non-negative, finite CI time.
func (s DrainState) bundlesWritten() bool {
	if !bundleMaxWritten(s.BundleMax) {
		return false
	}
	if f := s.Forming; f != nil {
		if !validIssueKey(f.Lead) || !formingHoldWritten(f.Hold) {
			return false
		}
		for _, m := range f.Members {
			if !validIssueKey(m.Issue) || !formingHoldWritten(m.Hold) {
				return false
			}
		}
	}
	for _, l := range s.Lanes {
		for _, m := range l.Bundle {
			if !validIssueKey(m) {
				return false
			}
		}
		if c := l.CIMinutes; c != nil && (*c < 0 || math.IsInf(*c, 0) || math.IsNaN(*c)) {
			return false
		}
	}
	return true
}

// formingHoldWritten reports whether a forming bundle's hold is one the drain
// writes: none, or a reservation commit by its full object name, the fork
// check it could not make in words with no control, bidi or zero-width rune,
// and the fork it was let through on as one plain owner and name.
func formingHoldWritten(h *DrainHold) bool {
	if h == nil {
		return true
	}
	return gitutil.IsFullSHA(h.Commit) &&
		len(h.ForkUnchecked) <= maxForkUnchecked && plainStored(h.ForkUnchecked) && termsafe.Sanitize(h.ForkUnchecked) == h.ForkUnchecked &&
		(h.ForkAllowed == "" || plainOwnerName(h.ForkAllowed))
}

// maxForkUnchecked bounds the words a stored hold gives for a fork check it
// could not make.
const maxForkUnchecked = 1024

// plainOwnerName reports whether s is one plain GitHub owner and one plain
// name joined by a slash, the fork a reservation names when it was let
// through on the fork the repository allows.
func plainOwnerName(s string) bool {
	owner, name, ok := strings.Cut(s, "/")
	return ok && github.PlainName(owner) && github.PlainName(name)
}

// pinned reports the first judgement, in a drain state, whose route carries a
// pin or names its model as local, which only version 2 and later write, or
// "". A judgement's route is the one route record the drain state stores.
func (s DrainState) pinned() string {
	for i, j := range s.Judgements {
		if k := pinKey(j.Route); k != "" {
			return fmt.Sprintf("`%s` on judgement %d's route (%s)", k, i+1, j.Issue)
		}
	}
	return ""
}

// overridden reports the first judgement, in a drain state, whose route
// carries `override`, which only version 2 and later write, or "".
func (s DrainState) overridden() string {
	for i, j := range s.Judgements {
		if j.Route != nil && j.Route.Override != "" {
			return fmt.Sprintf("`override` on judgement %d's route (%s)", i+1, j.Issue)
		}
	}
	return ""
}

// writeDrain writes the drain's state atomically.
func writeDrain(repoRoot string, st DrainState) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	data, err := encodeDrain(st)
	if err != nil {
		return fmt.Errorf("encoding the drain's state: %w", err)
	}
	// The mark is written before the state and removed after it, so for one
	// request a write that fails leaves it marked. The file holds one mark:
	// this order says nothing of a request another's mark has replaced.
	marked := st.Judging != nil && st.Judging.FencedEnd
	if marked {
		if err := writeFencedMark(repoRoot, *st.Judging); err != nil {
			return err
		}
	}
	if err := fsutil.WriteFileAtomicInRoot(root, DrainStateRel, data, filePerm); err != nil {
		return err
	}
	if !marked {
		if err := root.Remove(drainFencedJudgeRel); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("removing %s: %w", drainFencedJudgeRel, err)
		}
	}
	// The count of a judge's failures is this drain's, and ends with it.
	if st.Stopped != "" {
		if err := root.Remove(drainJudgeFailedRel); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("removing %s: %w", drainJudgeFailedRel, err)
		}
	}
	return nil
}

// writtenVersion is the schema_version st is stored at: version 6 only while it
// carries the wait on a connected review, which no earlier version wrote, and
// version 5 otherwise.
func (s DrainState) writtenVersion() int {
	if s.Waiting == DrainWaitReview {
		return DrainSchemaVersion
	}
	return drainSchemaVersionUnreviewed
}

// encodeDrain is st as a drain state is stored, at writtenVersion's version
// whatever version it was read at. A state naming a receipt's `place` is not
// encoded, so the key reaches neither drain.json nor the copy kept of it.
func encodeDrain(st DrainState) ([]byte, error) {
	if p := st.judgePlaced(); p != "" {
		return nil, fmt.Errorf("the state carries %s, which a drain never writes", p)
	}
	st.SchemaVersion = st.writtenVersion()
	// The mark of a fenced end is kept beside the state, never in it.
	if j := st.Judging; j != nil && j.FencedEnd {
		unmarked := *j
		unmarked.FencedEnd = false
		st.Judging = &unmarked
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// inWords is an agent's text as a line of abcd's own carries it: quoted, and
// named as by's words. Each run of spaces is made one first, so the check for a
// host session's command (hostWords) reads the words as they were.
func inWords(by, text string) string {
	return fmt.Sprintf("in %s words, %q", by, strings.Join(strings.Fields(text), " "))
}

// routeAuthor names whose words a route's question and reason are, and its home
// for the kinds that name one: the implementer of the lane that handed the
// issue back, or the judgement, which an agent or the decision adapter gave
// (drain_decide.go) and the route does not say which. "" is a route abcd worded
// itself.
func routeAuthor(r DrainRoute) string {
	switch r.Kind {
	case HandBackUserVisible, HandBackTrustRule, HandBackDesignFinding, HandBackSecondPackage:
	default:
		return ""
	}
	switch r.From {
	case "lane":
		return "its implementer's"
	case DrainFromJudgement:
		return "the judgement's"
	}
	return "an agent's"
}

// DrainSummaryLine is a route in one line, for the text surfaces. A session
// acts on the line, so what an agent wrote into the route stands quoted and
// named as that agent's words, as a lane's own summary has it
// (handBackSummary).
func DrainSummaryLine(r DrainRoute) string {
	by := routeAuthor(r)
	words := func(label, text string, agents bool) string {
		if by == "" || !agents || text == "" {
			return label + text
		}
		return label + inWords(by, text)
	}
	named := slices.Contains(homeKinds(), "`"+r.Kind+"`")
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s, %s): ", r.Issue, r.From, r.Kind)
	switch r.Route {
	case RoutePromoted:
		fmt.Fprintf(&b, "promoted to %s", r.Draft)
	case RouteDecisionRecord:
		b.WriteString(words("needs a decision record; the question: ", r.Question, true))
	case RouteRule:
		fmt.Fprintf(&b, "a person's by the rule %s: %s", r.Rule, r.Reason)
	case RouteHome:
		b.WriteString(words("a person's, its home: ", r.Home, named))
	}
	switch {
	case r.Route == RouteRule || r.Reason == "" || r.Route == RouteDecisionRecord:
	case r.Kind == HandBackStuck:
		// It repeats a refusal, which can carry what git, a hook or the
		// forge printed.
		fmt.Fprintf(&b, " (the reason recorded: %q)", r.Reason)
	default:
		b.WriteString(words(" (", r.Reason, true) + ")")
	}
	fmt.Fprintf(&b, "; wrote %s", r.Wrote)
	return b.String()
}

// syncRouted brings each route this call routed up to date with the drain's
// record of it, which a pending hand-back published later in the move adds
// to.
func syncRouted(res *DrainResult, st DrainState) {
	for i, r := range res.Routed {
		for _, h := range st.HandBacks {
			if h.Issue == r.Issue && h.From == r.From && h.At != nil && r.At != nil && h.At.Equal(*r.At) {
				res.Routed[i] = h
			}
		}
	}
}

// drainStartRefusal is what would refuse, over the person's connected review
// or their lists for codex, the start of a lane a drain's move opens with lane,
// whatever its issue: the
// move asks it before it reserves anything or asks a judgement, and Start asks
// it again. Nil where the review set cannot be resolved, which the start
// refuses with its own reason.
func drainStartRefusal(repoRoot string, lane Options) error {
	review, _, err := resolveReviewSet(lane.roots(repoRoot), lane)
	if err != nil {
		return nil
	}
	// What the start warns of comes back with the lane's own start
	// (StartResult.ConnectedWarnings), which the drain's front door says.
	if _, err := connectedStartRefusal(repoRoot, lane, review, false); err != nil {
		return err
	}
	return codexStartRefusal(repoRoot, lane, review)
}

// reviewStopped is a review-stage refusal of a start as a drain's move stops on it.
// Its remedy was written for a start that writes nothing, and the move reserved and
// judged before the start, so the remedy no longer says nothing was written; what
// became of the move's reservation is said in the reason once its release has run
// (a lane's), or as the move ends (a bundle's).
func reviewStopped(r *Refusal) {
	r.Remedy = strings.TrimSuffix(r.Remedy, "; nothing was written")
}
