package loop

// loop.go is the step interface (spec piece 2; decision 5's default driver):
// Start creates a run after the checks, advance performs the lane's next stage
// and exits, Receipt verifies what an agent stage waited on and advances, and
// Status reads. Each takes the run tier's lock, reads the state first and
// writes it last; a stage that fails leaves the state exactly as it was.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Options are the seams tests set; the zero value is production.
type Options struct {
	// ReceiptOwn, on a drive, says whether a preflight receipt for a head is one
	// the driver's own preflight minted; nil takes any.
	ReceiptOwn func(sha string) bool
	// RunStateWatch has a walled launch compare what the driver wrote with what
	// stands after the launch.
	RunStateWatch bool
	// ClassMapRead, on a drive, is handed the routes of every class map a
	// review set is resolved from (the machine's models.classes over the
	// bundled map, never a repository's or a run's stored state), as each
	// run starts; the drive adds them to the routes its walled launch takes
	// by name (runner.Config.AddClassRoutes). nil does nothing.
	ClassMapRead func(routes []string)
	// Connected is the person's connected review where it is in use
	// (oracle.LoadConnected), nil otherwise.
	Connected *oracle.Connected
	// Codex makes the Codex reviewer a start asks whether it can be used; nil
	// is the one on this computer.
	Codex func(*runner.Config) *runner.CodexCLI
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// AcceptConfig is `implement step --accept-config-change` given with
	// --discard, --release or --restart: a changed git configuration the run
	// tripwire would refuse is accepted in the same write as the move it goes
	// with (acceptWith), so a move refused writes no acceptance either.
	AcceptConfig bool
	// driverIsSelf has a claim on the run name this process, where a drive runs the
	// run itself, rather than the session above it.
	driverIsSelf bool
	// inPassing marks a claim made for one save and let go after it (claimInPassing):
	// it never takes a run from the process the drive's shell runs under (startedUnder).
	inPassing bool
	// afar marks a renewal's save, whose waiter may run a lane's own abcd under the
	// driver's own host session: it is never the run's driver (mayWholeSave).
	afar bool
	// stopHome is the home a stop is read from; "" is the account's own
	// (defaultStopHome). A test names a fixture home.
	stopHome string
	// Minter mints the run id; the zero value is production.
	Minter recordid.Minter
	// Session is the joined session of the shared run state
	// (~/.abcd.noindex/runs/<root-sha>/) a new run is started for. When set, Start
	// claims the intent for it there, so a build of the same intent from any
	// other checkout of the repository sees the run before its lane has moved
	// or claimed anything (iss-2609252050506863). Empty, the run holds no
	// claim and is invisible to another checkout until its lane shows.
	Session string
	// Pace, SubAgents and FixRounds are the --pace, --sub-agents and
	// --fix-rounds flags as typed; nil when the flag was not given. They set a
	// new run's pace over every configured layer.
	Pace, SubAgents, FixRounds *string
	// Roots are where the pace's configuration layers are read; nil reads
	// them at layered.RootsFor(repoRoot).
	Roots *layered.Roots
	// NetworkProbe proves the network back for the shared outage probe a
	// step runs when it is due; nil is implement.RemoteProbe at the checkout.
	NetworkProbe func() (bool, string)
	// OutageSession is the session the shared outage is recorded and probed for
	// when no other is known, and it keeps probing past the schedule's give-up: a
	// terminal drive's under a bound, which has a bound of its own. Unlike Session
	// it claims nothing in the shared run.
	OutageSession string
	// RunnerFailed is told of each launch that failed, with what it showed; nil
	// tells no one. A terminal run reads a limit and keeps its evidence from it.
	RunnerFailed func(role string, fl *runner.Failure)
	// RunnerStarting is told of each agent about to start, by role; nil tells no
	// one. A terminal run says so on its screen and in its log.
	RunnerStarting func(role string)
	// JudgeStarting is told of the drain's judge about to start, with the issue it
	// judges, and JudgeEnded of what came of it, in words a person reads; nil tells no
	// one, and a judge with no JudgeStarting tells RunnerStarting by its role
	// (iss-2612071601127378).
	JudgeStarting func(issue string)
	JudgeEnded    func(issue, said string)
	// RunnerActivity is told of each step a lane's agent takes as its runner
	// reads the harness's stream (runner.Request.OnActivity), with the run, the
	// lane and the role, and RunnerActivityLost of what a launch's callback was
	// not handed whole, once its dispatch has returned (driveevent.go). Nil asks
	// for none, and the launch reads its stream as it always has. Either may be
	// called from the runner's goroutine, and RunnerActivity once after its
	// launch has returned.
	RunnerActivity     func(run, lane, role string, a runner.Activity)
	RunnerActivityLost func(run, lane, role string, lost runner.ActivityLoss)
	// Runners is the runner configuration read before a run is created
	// (LoadRunners). A new run's budget check (budget.go) asks each runner a
	// role of the run is routed to for its remaining quota; nil leaves every
	// role on the host, which reports none.
	Runners *runner.Config
	// Quota asks the named runner for its remaining quota, under ctx's
	// deadline; nil asks Runners.
	Quota func(ctx context.Context, name string) (runner.Quota, bool, error)

	// Tiers is the model-tier routing a step resolves the tier of each role
	// its rounds hand out through (escalate.go; spc-2609251028149555, AC 10):
	// the routing tables and the machine's connections. Nil records no route.
	Tiers *Tiering

	// AutoPlan is `abcd build --auto-plan` (autoplan.go): a draft intent is
	// planned by the run, on adr-2610310235000654's substitute for the
	// sign-off, in place of being refused as not planned. An intent already
	// planned is built as it would be without it; an issue key is refused.
	AutoPlan bool

	// PlanGuard is the front door's rule for a step that writes the intent
	// and spec records in this checkout, as an auto-plan lane's plan does
	// (autoplan.go): it is called under the run's lock immediately before
	// `intent plan` runs, and an error refuses the step as it is, the lane
	// left at its plan and the run's state unwritten. Nil guards nothing.
	PlanGuard func() error

	// Profile is the profile a drive runs on, by name, which a run it starts records
	// (drive_profile.go); "" for anything but a drive.
	Profile string

	// Trial starts the run in the loop's trial mode (trial.go): a model-matrix
	// copy, which takes no reservation and no shared-run claim and lands
	// nothing. A trial resumes only a trial, and a build never resumes one.
	Trial bool
	// Frozen is a trial's frozen commit, the one every lane of the run is cut
	// from: the full id of the checkout's head, its copy's clone in the clone
	// store, which is the only checkout a trial runs in. Only a trial names
	// one.
	Frozen string

	// TakeOver is `abcd build --take-over`: the start's reservation moves
	// this person's own live reservation from another copy to this one. It
	// never moves another person's.
	TakeOver bool

	// reserve is the footprint a new run reserves its key with on origin
	// after its checks pass and before it is created (reservation.go), when
	// the caller has read it: the drain sets it from the issue's found_at.
	// Nil, the start reads it from the run's record (runFootprint). In a
	// checkout with no remote named origin nothing is reserved either way.
	reserve []string
	// noReserve starts a run on an origin without reserving its key: a test
	// fixture that stands a run up and takes its reservation by hand sets it.
	noReserve bool
	// held is the reservation the drain took on the issue before it asked
	// the judgement over it: the lane a no opens starts on it, and
	// reserveStart pushes nothing. Nil, the start reserves as it always has.
	held *heldReservation
	// members are the issues a lane the drain opens on a bundle carries beside
	// its lead, the start's key (spc-2611201455051897 step 4), each on the
	// hold the drain reserved it on before its judgement, as held is the
	// lead's: the start writes each on the new run with that hold and pushes
	// nothing for it. Nil, the run carries no members, as every run but a
	// bundle's.
	members []laneMember
	// plan is the drain plan an issue's start check reads in place of the
	// checkout's ledger: the drain sets it to the plan its move read from
	// origin's default branch (drain_origin.go). Nil, the check reads the
	// checkout's.
	plan *capture.DrainPlan
	// sweepCtx and sweepStop bound the sweep a landing runs on its own
	// (autosweep.go): sweepCtx is the caller's context (Drive's, so the
	// step's, and inside a drive the drive's), nil for none; sweepStop is a
	// drive's stop (TerminalOptions.Stop), nil outside one. Only Drive sets
	// sweepCtx, for the drive's own reads, and no run's start sees it: a
	// build's read of its issue's ledger from origin (readIssueLedger) runs
	// under no context, so procgroup.RunToEOF's start bound alone holds the
	// git it starts through RunToEOF. Held in memory alone, never written.
	sweepCtx  context.Context
	sweepStop <-chan struct{}
	// drain marks a lane start the drain makes: a reservation it pushes backs
	// off a hand-back whose record is unchanged on origin (claim.Request.Drain),
	// and an issue run handed back is over, so a lane the drain opens again
	// on its issue is a new run rather than that run resumed (drain_readmit.go).
	drain bool
	// admitted is the rule a lane the drain opens is admitted under: the rule
	// record drainrule.Load named for the drain's move, by id and path. A new
	// run the drain starts without one is refused, so no records commit can
	// read `Admitted-by: drain` with no id; a run `abcd build` starts takes its
	// spec or issue instead (admission).
	admitted *Admitted
	// pace is the pace a new run starts on in place of the one the flags and
	// configuration resolve: the drain's, so every lane it opens runs on the
	// pace the drain does (spc-2610161044461448 step 16). Nil resolves it.
	pace *Pace
	// judgeCalibrated stands in for itd-81's calibration gate on a review
	// set's judge (reviewset.go): a test hands a calibrated fixture. Nil is
	// production, where no judge agent has cleared the gate yet.
	judgeCalibrated func() (bool, string)
	// runnerRoute names the runner the step hands a role to, and the --route
	// text that put it there; "" for the host. Drive sets it from the runner
	// configuration, so a round's route names the runner it ran on.
	runnerRoute func(role string) (name, override string)
	// codexRoute says which review roles codex is asked for (codex_place.go),
	// nil for none. Drive sets it from the runner configuration, and never for
	// a drive or a trial.
	codexRoute func(role string) *codexAsk
	// asked is the runner configuration Drive read, codex's roles in it; nil
	// for a call that read none. It says who is handed a review.
	asked *runner.Config
	// tellsHost marks a hand-in by hand (Receipt), whose answer may tell the
	// session to make a review still out (leftWithHost).
	tellsHost bool
	// remote is what a drive read when it started (remoteid.go): the
	// settings the run's fingerprint watches, at every scope, with http.proxy
	// and http.sslVerify, the files include settings name and the attributes
	// files, each as the ask of origin and the lane's add and commit read
	// them, and the hooks directory git names at the checkout, at every
	// depth, and info/attributes. The worktree stage of each lane the drive opens
	// reads the settings again before it asks origin anything and once origin
	// has answered, and the hooks directory just before its add, and refuses
	// the lane when a held key or entry differs at that read, within what
	// remoteid.go states it cannot hold; each step compares all of it before
	// its git runs (heldBeforeGit). Nil (a step the host runs, a single
	// build) checks nothing.
	remote *remoteIdentity
}

// StageClaim is the refusal stage of a start whose shared-run claim is refused
// for a reason of the caller's own (a session that has not joined, a bound).
const StageClaim = "claim"

// roots are where the pace's configuration layers are read.
func (o Options) roots(repoRoot string) layered.Roots {
	if o.Roots != nil {
		return *o.Roots
	}
	r, _ := layered.RootsFor(repoRoot)
	return r
}

// startingLaunch tells RunnerStarting of an agent about to start.
func (o Options) startingLaunch(role string) {
	if o.RunnerStarting != nil {
		o.RunnerStarting(role)
	}
}

// startingJudge tells JudgeStarting of the drain's judge about to start over issue,
// or RunnerStarting by role where none is told.
func (o Options) startingJudge(issue string) {
	if o.JudgeStarting != nil {
		o.JudgeStarting(issue)
		return
	}
	o.startingLaunch(RoleDrainJudge)
}

// judgeEnded tells JudgeEnded what came of the judge's launch over issue.
func (o Options) judgeEnded(issue, said string) {
	if o.JudgeEnded != nil {
		o.JudgeEnded(issue, said)
	}
}

// failedLaunch tells RunnerFailed of what a dispatch ended on, an error or a
// failure it fell back from.
func (o Options) failedLaunch(role string, err error, fl *runner.Failure) {
	if o.RunnerFailed == nil {
		return
	}
	if err != nil {
		var f *runner.Failure
		if !errors.As(err, &f) {
			return
		}
		fl = f
	}
	if fl != nil {
		o.RunnerFailed(role, fl)
	}
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now().UTC().Truncate(time.Second)
	}
	return time.Now().UTC().Truncate(time.Second)
}

// Context is what a stage's body is handed: where the checkout and the run
// live, the run as it stood before the stage, and the clock.
type Context struct {
	// receiptOwn, on a drive, says whether a receipt is one its own preflight minted.
	receiptOwn func(sha string) bool
	RepoRoot   string
	// RunDir is the run's directory, relative to RepoRoot.
	RunDir string
	State  State
	Now    time.Time
	// Await is the await a verifier is handed the receipt of; nil for a body.
	Await *Await
	// Route is the route that ran the agent whose receipt a verifier is
	// handed, when a runner ran it, with the model the runner reported; nil
	// for a body, a host-run agent and a placed answer (iss-2611022247103872).
	Route *runner.RouteRecord
	// modelNote, when set, receives a verifier's line for the record about
	// the receipt's model and the runner's: the runner's taken for a receipt
	// that names none, or the receipt's kept over a runner's that differs.
	modelNote *string
	// sheetNote, when set, receives the one line for the record that a
	// verifier's write to the lane's review sheet failed (sheet.go): the
	// receipt is verified and the step goes on whatever the sheet says.
	sheetNote *string
	// widened, when set, receives the run record's lines of the loop's own
	// widening of the lane's hold that an implementer's receipt verifier made
	// (receiptHoldGaps), which the hand-in writes with the receipt it takes.
	widened *[]Entry
	// handedBack, when set, receives each issue a verified receipt of a run
	// with members handed back alone (receipt.go's `handbacks`), which the
	// hand-in records on the run and releases (handBackAlone).
	handedBack *[]issueHandedBack
	// saved, when set, receives what a lane's hand-back kept of its commits and
	// its worktree (discardLane), which the hand-in names in its result and
	// record line.
	saved *handBackSaved
	// inconclusive, when set, receives the run record's line naming an
	// intent-auditor's return the verifier could not read as a verdict its
	// request issued (recordAudit), which the hand-in writes beside its
	// refusal (itd-50, criterion 5).
	inconclusive *string
	// standingReceipt is the bytes of a receipt a step read itself, which the
	// verifier decodes in place of reading the file again; nil for a hand-in.
	standingReceipt []byte
	// router decides the tier each role a round hands out runs at
	// (escalate.go); nil records no route.
	router *roundRouter
	// connectedReturn is the return a connected review's filing wrote, the
	// bytes its verifier judges.
	connectedReturn []byte
	// planGuard is Options.PlanGuard, for the plan stage; nil guards nothing.
	planGuard func() error
	// remote is Options.remote, for the worktree stage; nil checks nothing.
	remote *remoteIdentity
	// judgeGate is Options.judgeGate, asked again as a round's judge launches
	// (judge.go); nil asks production's gate.
	judgeGate func() (bool, string)
}

// Outcome is what a stage's body returns. A body that hands its work to an agent
// returns Await: the lane then waits on the receipt it names and the stage
// completes only when Receipt verifies it.
type Outcome struct {
	Await *Await
	// HandBack stops the lane: it is handed back to the person with what the
	// stage found, and the loop starts nothing further for it (itd-50,
	// criterion 2). Set only with no Await.
	HandBack *HandBack
	// Stay records a step of a stage that takes several invocations (the
	// landing): the lane's changes are written and the record gets the note,
	// and the lane stays at the stage for the next invocation's step. Set only
	// with no Await and no HandBack.
	Stay bool
	// Goto sends the lane back to an earlier stage (the landing's sync sends
	// it to a fresh round); set only with no Await, HandBack or Stay.
	Goto Stage
	// LandLeft is set by a landing body that sends the lane back: the sync,
	// once it has reserved an issue's whole found_at again, before it changed
	// anything locally (reserveOnLeavingLand), so the move does not judge
	// the reservation a second time; and a records round, which takes no fix
	// round and so needs no wider reservation. Reservation is the run record's line for
	// a widening it made, "" when the reservation already covered the found_at.
	LandLeft    bool
	Reservation string
	// Note is the run record's line for the stage.
	Note string
	// unmade, set only with Await, is the receipt of the review handed out that
	// a role's route to codex asked codex for and codex does not make.
	unmade *unmadeReview
	// withdraw, set only with Stay, is the landing's withdrawal of the lane's
	// arming, made once the step's save has written (withdrawAfterWrite),
	// whose own line the record then gets in place of Note.
	withdraw *landWithdrawal
}

// Handler performs one stage for a lane, writing what it made into lane. It
// must be idempotent: a process killed after the body's effect and before the
// state write runs the body again on the next call, so a body finds what it
// made last time rather than making it twice. An error leaves the state as it
// was; a *Refusal error is passed to the caller as the refusal.
type Handler func(c Context, lane *Lane) (Outcome, error)

// Verifier checks the receipt an agent stage waited on. An error refuses the
// receipt and the lane stays where it was.
type Verifier func(c Context, lane *Lane, receipt string) error

// StageDef is one stage of the lane sequence: its name, the spec piece that
// delivers its body, and the body — nil when this build does not carry it.
//
// A stage that hands the lane to several agents in turn (the validators, and the
// fresh implementer their findings go to) sets Repeats: a verified receipt then
// returns the lane to the stage's body rather than completing the stage, and the
// body decides, on the next step, whom it hands the lane to next or that the
// stage is complete.
type StageDef struct {
	Name    Stage
	Piece   int
	Run     Handler
	Verify  Verifier
	Repeats bool
}

// Stages is the lane sequence with its bodies.
type Stages []StageDef

func (s Stages) lookup(name Stage) (StageDef, bool) {
	for _, d := range s {
		if d.Name == name {
			return d, true
		}
	}
	return StageDef{}, false
}

// Sequence is the lane's stages in the order the loop performs them: make the
// lane's worktree, render its brief, hand it to an implementer and take the
// receipt, run the validators, land it. A lane past its last stage is
// StageDone.
var Sequence = []Stage{StageWorktree, StageBrief, StageImplement, StageValidate, StageLand}

// PlanSequence is an auto-plan lane's stages (autoplan.go): its two plan
// reviews, then the plan.
var PlanSequence = []Stage{StagePlanReview, StagePlan}

// after returns the stage that follows name in Sequence, or in PlanSequence
// for an auto-plan lane's stage.
func after(name Stage) Stage {
	for i, n := range PlanSequence {
		if n == name {
			if i+1 < len(PlanSequence) {
				return PlanSequence[i+1]
			}
			return StageDone
		}
	}
	for i, n := range Sequence {
		if n == name && i+1 < len(Sequence) {
			return Sequence[i+1]
		}
	}
	return StageDone
}

// DefaultStages is the lane sequence this build carries, each stage with the
// spec piece that delivers its body: the worktree (lane.go), the brief
// (brief.go), the implement stage with its receipt's verifier (receipt.go) and
// the validators with theirs (validate.go), and the landing (land.go).
func DefaultStages() Stages {
	return Stages{
		{Name: StageWorktree, Piece: 6, Run: worktreeStage},
		{Name: StageBrief, Piece: 5, Run: briefStage},
		{Name: StageImplement, Piece: 7, Run: implementStage, Verify: verifyReceipt},
		{Name: StageValidate, Piece: 8, Run: validateStage, Verify: verifyValidation, Repeats: true},
		{Name: StageLand, Piece: 9, Run: landStage},
		{Name: StagePlanReview, Piece: 11, Run: planReviewStage, Verify: verifyPlanReview, Repeats: true},
		{Name: StagePlan, Piece: 11, Run: planStage},
	}
}

// StartResult is what Start returns.
type StartResult struct {
	RunID string `json:"run_id"`
	// State is the state file, relative to the checkout root.
	State string `json:"state"`
	// Resumed is true when a live run for the key already existed: the call
	// created nothing and names that run.
	Resumed bool          `json:"resumed"`
	Lane    Lane          `json:"lane"`
	Pending []PendingStep `json:"pending"`
	// Checks are the pre-start checks' rows when the call created the run; a
	// resumed start runs none, and carries none.
	Checks []CheckRow `json:"checks"`
	// Claim is the shared-run claim a new run took for Options.Session; nil when
	// no session was named or the start resumed a run, and then null in the
	// JSON, never absent, so the payload says the run holds no claim.
	Claim *implement.ClaimResult `json:"claim"`
	// Pace is the run's pace, each number with the layer that supplied it.
	// Null for a run started before the loop paced a run.
	Pace *Pace `json:"pace"`
	// Review is the run's review set (reviewset.go), each value with the
	// layer that supplied it. Null for a run started before review sets.
	Review *ReviewSet `json:"review"`
	// Diagnostics are the review set's non-fatal reports when the call
	// created the run (a list clamped to the machine's ceiling, a
	// repository's class map skipped), one line each, for the front door to
	// print on stderr; never in the payload.
	Diagnostics []string `json:"-"`
	// ConnectedWarnings are those of Diagnostics the start says about the
	// connected review, for a caller that reads no diagnostics: a drain's move,
	// and --json.
	ConnectedWarnings []string `json:"connected_warnings,omitempty"`
	// HandBack is set when the run's lane stands handed back to the person.
	HandBack *HandBack `json:"hand_back,omitempty"`
	// Reservation is what the start did with the run's reservation on the
	// shared remote (reserved, renewed or took it over, until when, with what
	// footprint); empty when it reserved nothing (no remote named origin, or
	// a resumed run handed back).
	Reservation string `json:"reservation,omitempty"`
	// ReservationWarnings is each warning the start's reservation act gave:
	// a footprint path naming a directory git tracks, with the tracked files
	// beneath it (iss-2610230016544142), reserved all the same. Every act
	// that names the run's footprint gives them, a reserve that renews this
	// copy's own tip included; it is empty when the footprint names no such
	// directory, when a resume renewed the reservation keeping the tip's
	// footprint (a renewal names none), or when nothing was reserved.
	ReservationWarnings []string `json:"reservation_warnings,omitempty"`
	// ForkUnchecked is why the start's reservation could not ask the forge
	// whether origin is a fork, so it went on without the check (claim's
	// Result.ForkUnchecked); "" when it asked, or asked nothing.
	ForkUnchecked string `json:"fork_unchecked,omitempty"`
	// ForkAllowed is the fork, as owner/name, the start's reservation was let
	// through on because reservation.fork_origin names it (claim's
	// Result.ForkAllowed); "" when none was.
	ForkAllowed string `json:"fork_allowed,omitempty"`
	// Lead is the run's lead when the start found the run by a member it
	// carries rather than by its key (a build of a bundle's member resumes
	// the bundle's run); "" on every other start.
	Lead string `json:"lead,omitempty"`
	// Closed is each lane a resumed build closed because its pull request had
	// merged (closeOnResume); empty when it closed none.
	Closed []ClosedLane `json:"closed,omitempty"`
	// Dropped is each lane a resumed build dropped because the spec now marks
	// its step landed and the lane held no work (dropLandedOnResume); empty
	// when it dropped none.
	Dropped []DroppedLane `json:"dropped,omitempty"`
	// Skipped is each pending step a resumed build took off the run's list
	// because the spec now marks it landed; empty when it took none.
	Skipped []SkippedStep `json:"skipped,omitempty"`
	// Finished is true when that closing or dropping left the run nothing to
	// build: the run is complete, and the invocation started nothing more.
	Finished bool   `json:"finished,omitempty"`
	Next     string `json:"next"`
}

// StepResult is what advance and Receipt return.
type StepResult struct {
	// stepNote is what a step of a stage that takes several invocations did, the
	// landing's among them: it moved the lane with no stage finished.
	stepNote string
	RunID    string `json:"run_id"`
	Lane     string `json:"lane,omitempty"`
	// PerformedStage is the stage this call completed; empty when it completed none
	// (the lane awaits a receipt, or the run is complete).
	PerformedStage Stage `json:"performed_stage,omitempty"`
	// Stage is the lane's next stage after the call.
	Stage Stage `json:"stage,omitempty"`
	// Awaiting is what the lane waits on, when it waits on an agent.
	Awaiting *Await `json:"awaiting,omitempty"`
	// Tier is the model tier the round asks the awaited agent to run at
	// (escalate.go), one step up after a round that did not pass; omitted
	// when its route names no tier.
	Tier     oracle.Tier `json:"tier,omitempty"`
	Complete bool        `json:"complete"`
	// NextEligibleAt is set when this call closed the run's window: nothing
	// was performed, and no stage is taken before this time.
	NextEligibleAt *time.Time `json:"next_eligible_at,omitempty"`
	// WaitingUntil is when to look again, where a review of the run waits for
	// its connected model or for Codex (reviewsWaitUntil).
	WaitingUntil *time.Time `json:"waiting_until,omitempty"`
	// HandBack is set when the lane was handed back to the person: this call
	// stopped it, or it stood stopped when the run was started again.
	HandBack *HandBack `json:"hand_back,omitempty"`
	// Slots is the agents the run has out after the call, and Ceiling the most
	// it may have (the run's pace.sub_agents); CeilingReached is set when this
	// call found every slot taken and handed nothing out.
	Slots          int  `json:"slots"`
	Ceiling        int  `json:"ceiling"`
	CeilingReached bool `json:"ceiling_reached,omitempty"`
	// Alive is every lane of the run with anything left, with its stage and
	// each agent it awaits, the held lanes included.
	Alive []AliveLane `json:"alive,omitempty"`
	// Blocked are the landings that waited on the forge's merge this call
	// while another lane moved: each holds only its own lane. Any other refused
	// stage is the call's answer, and no lane moves.
	Blocked []Refusal `json:"blocked,omitempty"`
	// Route is the route that ran the agent when the process driver started
	// it through a runner (Drive); absent when the host is to run it.
	Route *runner.RouteRecord `json:"route,omitempty"`
	// Fallback is the fallback receipt this call recorded when the reviewer
	// route did not return a review and the host is handed it.
	Fallback *runner.FallbackReceipt `json:"fallback,omitempty"`
	// Paused is the lane's role its runner failed to start, with why
	// (Await.Paused): it waits for the runner, and no agent is to be started
	// for it (runner_pause.go). Awaiting is then empty.
	Paused *Await `json:"paused,omitempty"`
	// Retried is the held role this call retried on its runner, with why it
	// was held and, when the runner did not start it again, its pause.
	Retried *Retry `json:"retried,omitempty"`
	// Outage is the run's lost connection while one is open: the lanes that
	// reach the network or an agent wait on its shared probe (Blocked names
	// them) while the others move.
	Outage *OutageInfo `json:"outage,omitempty"`
	// RateLimit is the runner's rate-limit response that ended the run's
	// window early in this call, with the lanes it checkpointed
	// (ratelimit.go); NextEligibleAt is then the pause's end.
	RateLimit *RateLimit `json:"rate_limit,omitempty"`
	// AcceptedConfigChange names each changed git setting or file the call
	// accepted (`implement step --accept-config-change`) before its step:
	// names alone, a URL subsection hidden, never a value (configwatch.go).
	AcceptedConfigChange []string `json:"accepted_config_change,omitempty"`
	// Connected is what came of the connected review this call sent, held or
	// gave back (connected_review.go).
	Connected *ConnectedResult `json:"connected,omitempty"`
	// Bundle is where a discard, a lane's own hand-back included, saved the
	// lane's commits not on origin's default branch before it removed the
	// lane's branch, relative to the checkout root; "" when the branch held none
	// of its own.
	Bundle string `json:"bundle,omitempty"`
	// Kept says that the lane's own hand-back kept its worktree and branch,
	// and why; "" when it removed them.
	Kept string `json:"kept,omitempty"`
	// Released is what became of the run's reservation once a discard left no
	// lane of the run at work or held; "" when it held none to release.
	Released string `json:"released,omitempty"`
	// standing is what the step said of a receipt it read and did not take,
	// carried to whatever answer a later move of the same call gives
	// (carryStanding).
	standing string
	// consumed says the step consumed and counted a receipt it found standing
	// (consumeStopped), so a drive checks the drain's stuck bounds before it
	// retries the role in the same call (stuckAfterConsumed).
	consumed bool
	// RouteUnused is each `implement step --route` the step did not use: a
	// landing ahead of its role moved first (route_use.go). Every other
	// --route the step would not use is refused before anything is written.
	RouteUnused []string `json:"route_unused,omitempty"`
	Next        string   `json:"next"`
	// fixRound is the round of a repeating stage (validate) whose fresh
	// implementer's receipt this call verified, 0 for none: the drive's event
	// for that implementer's start named the stage and this round, and its end
	// names them too (sayStep).
	fixRound int
	// handed is true when this call handed the lane to an agent, false when
	// it re-told an await an earlier call began: only the call that hands the
	// work out may start a runner for it.
	handed bool
	// unmade is the receipt this call wrote of a review it handed out that
	// codex does not make (sayUnmade).
	unmade *runner.FallbackReceipt
	// release is what the release of the reservation of a lane this call
	// handed back came to, made once the save wrote it (releaseAfterWrite).
	release *handBackRelease
	// landed is set when this call took a landing's last step: the lane's pull
	// request merged and its worktree and branch are removed. The call then
	// sweeps on its own once its save has written (autosweep.go).
	landed bool
}

// Start resumes the live run for key, or runs the checks and, when every one
// passes and the budget check (budget.go) finds no runner's quota under the
// run's estimate, creates the run: the state file with one lane at the sequence's first
// stage, the spec's other unlanded steps pending, and the record's first line. A
// refused check writes nothing.
//
// A live run for the same key in this checkout is looked up first, under the
// lock, and resumed — named, not duplicated, and not re-judged. The checks
// judged the record when the run was created; since then the run's own lanes
// change the tree they read (a lane's worktree moves the intent to shipped/, a
// lane claims it), so judging again would refuse the run as its own peer. So
// starting again after a kill loses nothing and repeats nothing, and the checks
// run only when a run is created. Only the key's shape is checked before the
// lookup, so a path is never built from a key that is not an intent id.
//
// With o.Session named, a new run also claims its intent in the shared run
// state for that session, with the run id as the lane and the longest lease a
// claim takes: the peers check then counts that session's own live claim on the
// intent as its own, and a build from another checkout counts it as a peer's. A
// session that has not joined is refused before anything is created; a claim
// refused under the lock (a racing holder, a second session's bound) leaves no
// run behind; and a run whose state cannot be written releases the claim it
// took.
func Start(repoRoot, key string, o Options) (StartResult, error) { return start(repoRoot, key, o, nil) }

// start is Start, carrying the pick `abcd build next` made when pick is not
// nil: the run's state records it, with the entry its first lane commits
// composed from the run id minted here. A picked start never resumes: a live
// run for the key is refused, since the pick is a new run's reason.
func start(repoRoot, key string, o Options, pick *RunPick) (StartResult, error) {
	if err := tierPresent(repoRoot); err != nil {
		return StartResult{}, err
	}
	if row, ok := keyCheck(key); !ok {
		return StartResult{}, CheckResult{Key: key, Checks: []CheckRow{row}}.refusal()
	}
	// A stop opens no run, a resumed one included (stop.go).
	r := o.stopRead(nil)
	if r.Stop != nil {
		return StartResult{}, contend(StageStop, "", "", fmt.Sprintf("a stop set by %s at %s holds, so no run starts",
			termsafe.Sanitize(r.Stop.SetBy), r.Stop.SetAt.UTC().Format(time.RFC3339)),
			"the person's own `abcd implement stop --lift` lifts it")
	} else if r.Held != "" {
		return StartResult{}, heldRefusal(r.Held)
	}
	res, err := startChecked(repoRoot, key, o, pick)
	if note := readingNote(r); note != "" {
		res.Diagnostics = append(res.Diagnostics, note)
	}
	return res, err
}

// StageAdmitted is the run record's stage for the rule the run's lanes were
// admitted under.
const StageAdmitted = "admitted"

// admission is the rule a new run's lanes are admitted under: the drain's rule
// record for a lane the drain opens, else the issue an issue-keyed run fixes or
// the spec an intent's run builds against. Two runs land nothing, so they record
// none: an auto-plan run, which plans a draft that has no spec yet, and a trial
// run, whose land stage lands nothing (trial.go).
func admission(chk CheckResult, o Options) *Admitted {
	switch {
	case o.Trial:
		return nil
	case o.drain:
		a := *o.admitted
		return &a
	case validIssueKey(chk.Key):
		return &Admitted{Kind: landings.KindBuild, Record: chk.Key}
	case chk.autoPlan != nil || chk.Spec == "":
		return nil
	}
	return &Admitted{Kind: landings.KindBuild, Record: chk.Spec}
}

// drainAdmission says why a drain's start carries no admission it may open a
// lane under, or "" when it does or the start is no drain's.
func drainAdmission(o Options) string {
	switch {
	case !o.drain:
		return ""
	case o.admitted == nil:
		return "none was given to this start"
	case o.admitted.Kind != landings.KindDrain:
		return "the admission given to this start is a " + o.admitted.Kind + "'s"
	}
	if why := o.admitted.Check(); why != "" {
		return "the one given to this start is refused: " + why
	}
	return ""
}

// admitResumed records the admission of a resumed run whose state names none,
// as a run begun before runs recorded theirs does: what its own start would
// have written, so the records step it is refused at goes on. It records only
// what it knows. A drain's start gives the drain's rule; `abcd build` gives the
// spec an intent's run builds against, or the issue an issue-keyed run fixes
// unless the drain's state lists the run as its lane, which the drain's next
// move admits instead (admitDrainLane). An auto-plan run and a trial run land
// nothing, so neither is admitted.
func admitResumed(repoRoot, runID string, o Options) error {
	st, err := ReadState(repoRoot, runID)
	if err != nil || st.Admitted != nil || st.autoPlanning() || st.Trial {
		return err
	}
	var a Admitted
	switch {
	case o.drain:
		if drainAdmission(o) != "" {
			return nil
		}
		a = *o.admitted
	case st.Issue() != "":
		if drainsLane(repoRoot, runID) {
			return nil
		}
		a = Admitted{Kind: landings.KindBuild, Record: st.Key}
	case st.Spec != "":
		a = Admitted{Kind: landings.KindBuild, Record: st.Spec}
	default:
		return nil
	}
	return admitLate(repoRoot, runID, a, o.now(), o.saver())
}

// drainsLane reports whether the drain's state lists runID as one of its lanes.
// A drain state that cannot be read lists none.
func drainsLane(repoRoot, runID string) bool {
	d, _, err := readDrain(repoRoot)
	return err == nil && slices.ContainsFunc(d.Lanes, func(l DrainLane) bool { return l.RunID == runID })
}

// admitLate writes a into a run's state that names no admission, with a record
// entry saying it was recorded after the start; a state that names one keeps it.
// save is the frame: saveRun for the run's driver resuming it, a drain's laneSave for
// one of its lanes.
func admitLate(repoRoot, runID string, a Admitted, now time.Time, save saveFrame) error {
	if why := a.Check(); why != "" {
		return fmt.Errorf("admitting run %s: %s", runID, why)
	}
	return save(repoRoot, runID, func(_ *os.Root, st *State) (bool, error) {
		if st.Admitted != nil {
			return false, nil
		}
		st.Admitted = &a
		st.UpdatedAt = now
		st.Record = append(st.Record, Entry{At: now, Stage: StageAdmitted,
			Note: "admitted under " + a.String() + ", recorded as the run resumed: its start recorded none"})
		return true, nil
	})
}

// startChecked is start past the checks that need no run.
func startChecked(repoRoot, key string, o Options, pick *RunPick) (StartResult, error) {
	if o.AutoPlan && validIssueKey(key) {
		return StartResult{}, refuse("check", CheckKey, "", key+" is an issue, and --auto-plan plans a draft intent; an issue has nothing to plan",
			"build the issue without --auto-plan: `abcd build "+key+"`")
	}
	if err := membersCheck(repoRoot, key, o); err != nil {
		return StartResult{}, err
	}
	flags, err := parsePaceFlags(o.Pace, o.SubAgents, o.FixRounds)
	if err != nil {
		return StartResult{}, err
	}
	if err := trialFrozen(repoRoot, o); err != nil {
		return StartResult{}, err
	}
	if res, ok, err := resumeLive(repoRoot, key, o.drain, o.Trial); err != nil || ok {
		lead := res.Lead
		if err == nil && pick != nil {
			err = pickedLive(res)
		}
		if err == nil && flags.set {
			err = resumeWithFlags(res, flags)
		}
		// A resumed run whose file states another version is claimed before
		// anything saves it, so its saves are its driver's: one whose recorded
		// driver is gone, or that names none, is this session's from here, and one
		// another live session drives refuses the start at exit 3 (claimToSave).
		if err == nil {
			err = claimToSave(repoRoot, res.RunID, o)
		}
		// A reservation refused because the record sits finished on origin's
		// default branch (claim.ErrFinished, and that refusal alone) has nothing
		// to reserve: a build whose closing of merged lanes then finishes the run
		// says so, and any other resume of it is refused as before
		// (closeOnResume). Every other refusal of the reservation stands.
		var unreserved error
		if err == nil {
			if err = reserveResumed(repoRoot, &res, o); err != nil {
				if rf, ok := AsRefusal(err); ok && rf.recordFinished {
					unreserved, err = err, nil
				}
			}
		}
		if err == nil {
			res, err = closeOnResume(repoRoot, res, o, unreserved != nil)
			if err == nil && unreserved != nil && !res.Finished {
				err = unreserved
			}
		}
		// A lane on a step the spec has since marked landed, holding no work,
		// is dropped and the next unlanded step opens (iss-2612111527169883).
		if err == nil && unreserved == nil {
			res, err = dropLandedOnResume(repoRoot, res, o)
		}
		// A run the closing finished admits nothing late: it is complete.
		if err == nil && !res.Finished {
			err = admitResumed(repoRoot, res.RunID, o)
		}
		if err != nil {
			if rf, ok := AsRefusal(err); ok && rf.recordMoved {
				if st, rerr := ReadState(repoRoot, res.RunID); rerr == nil {
					if _, derr := dropMovedRun(repoRoot, st, rf.Reason, rf.takeUpIssue, o.now(), o); derr != nil {
						return StartResult{}, derr
					}
				}
			}
			return StartResult{}, err
		}
		// The closing rebuilds the result, keeping its lines, so the lead a
		// member found is named again on what it returns.
		if res.Lead == "" {
			res.Lead = lead
		}
		return res, nil
	}
	if why := drainAdmission(o); why != "" {
		return StartResult{}, refuse("check", "", "", "a lane the drain opens starts only under the repository's drain rule record, and "+why,
			"drain again: the drain passes the rule record drainrule.Load names to every lane it opens, and the bundled baseline is never one")
	}
	var pace Pace
	if o.pace != nil {
		pace = *o.pace
	} else if pace, err = resolvePace(o.roots(repoRoot), flags); err != nil {
		return StartResult{}, err
	}
	review, reviewNotes, err := resolveReviewSet(o.roots(repoRoot), o)
	if err != nil {
		return StartResult{}, err
	}
	// A drive admitted its review set at its start, and each run reads the class
	// map and the review set again: a run whose reviewer the drive's walled runners
	// cannot launch is refused here, before the run writes or reserves anything of
	// its own, rather than at its first review (CheckReviewersLaunch). The drain's
	// move that opened the lane reserved the issue and judged it first; a
	// review-stage refusal stops that move, its reservation released, so no other
	// issue is reserved or judged on it (drain.go). Runners on no walled login are
	// not the drive's launch, and admit nothing to ask.
	if drivenBy(o) {
		if err := reviewersLaunch(o, review, "the run wrote and reserved nothing of its own"); err != nil {
			return StartResult{}, err
		}
	}
	// A run a drive starts on a review set other than the one its question showed
	// says so, in its record and its result (reviewDrift).
	drift := reviewDrift(o, review)
	if drift != "" {
		reviewNotes = append(reviewNotes, drift)
	}
	var shared *implement.Run
	if o.Session != "" && !o.Trial {
		run, err := sharedRunFor(repoRoot, o.Session)
		if err != nil {
			return StartResult{}, err
		}
		shared = run
	}
	// A person's build of an issue judges it from origin's default branch
	// after a fetch, as the drain's move does (readIssueLedger). The fetch is
	// made before the peers are read, so the listing, the claims and the
	// reservations judged are never older than it, as a drain's lane reads
	// them after its move's fetch. A build holds no context, so the read runs
	// under none: procgroup.RunToEOF's start bound alone holds the git it
	// starts through RunToEOF.
	var ledger *peerSnapshot
	if o.plan == nil && validIssueKey(key) {
		ledger = &peerSnapshot{now: o.now()}
		if err := readIssueLedger(context.Background(), repoRoot, ledger); err != nil {
			return StartResult{}, err
		}
	}
	snap, err := readPeers(repoRoot, o.now())
	if err != nil {
		return StartResult{}, err
	}
	snap.takeOver = o.TakeOver
	snap.plan = o.plan
	if ledger != nil {
		snap.plan, snap.aside, snap.origin, snap.originUnread = ledger.plan, ledger.aside, ledger.origin, ledger.originUnread
	}
	planning, err := autoPlans(repoRoot, key, o)
	if err != nil {
		return StartResult{}, err
	}
	var chk CheckResult
	if planning {
		chk, err = autoPlanCheck(repoRoot, CheckResult{Key: key, Checks: []CheckRow{{Name: CheckKey, OK: true, Detail: key + " is an intent"}}}, o.Session, snap)
	} else {
		chk, err = check(repoRoot, key, o.Session, snap)
	}
	if err != nil {
		return StartResult{}, err
	}
	if !chk.OK {
		return StartResult{}, chk.refusal()
	}
	// The person's connected review is judged once the record may start,
	// before anything of the run is written or reserved (connected_start.go).
	connectedNotes, err := connectedStartRefusal(repoRoot, o, review, chk.autoPlan != nil)
	if err != nil {
		return StartResult{}, err
	}
	// A run whose reviews go to codex is judged on the person's two lists here
	// too (codex_place.go).
	if chk.autoPlan == nil {
		if err := codexStartRefusal(repoRoot, o, review); err != nil {
			return StartResult{}, err
		}
	}
	// What the start says of codex, asked before anything of the run is written.
	var unread []string
	if chk.autoPlan == nil {
		unread = codexStartNotes(repoRoot, o, review)
	}
	if o.Trial && len(chk.steps) > 1 {
		return StartResult{}, trialSteps(chk)
	}
	if chk.autoPlan != nil && o.reserve == nil {
		o.reserve = autoPlanFootprint(*chk.autoPlan)
	}
	if snap.origin != nil && o.reserve == nil {
		// The issue was judged from origin's record, so it is reserved with
		// that record's found_at, which this checkout's ledger may not hold.
		// The record is looked up by the id the plan judged it under, as the
		// drain's lane looks it up, not by the key as it was typed.
		id := chk.Key
		if i := slices.IndexFunc(snap.plan.Dispositions, func(v capture.DrainVerdict) bool { return recordid.SameID(v.ID, chk.Key) }); i >= 0 {
			id = snap.plan.Dispositions[i].ID
		}
		if iss, ok := snap.plan.OpenIssue(id); ok {
			fp, ok := issueFootprint(repoRoot, iss)
			if !ok && !o.noReserve && !o.Trial && o.held == nil {
				return StartResult{}, noFoundAtRefusal(chk.Key, "nothing was started")
			}
			o.reserve = fp
		}
	}
	// The budget check runs once the record may start, and writes nothing:
	// a run its estimate exceeds is refused before the run directory exists.
	budget := budgetCheck(chk, o, &review)
	chk.Checks = append(chk.Checks, budget)
	if !budget.OK {
		chk.OK = false
		return StartResult{}, chk.refusal()
	}
	// The run's reservation on the shared remote (reservation.go), once the
	// record may start and before the run exists: another's hold refuses the
	// start, and a run that is then not created releases it.
	rsv, err := reserveStart(repoRoot, chk, o)
	if err != nil {
		return StartResult{}, err
	}
	// keep is set once a run in this checkout holds the reservation: the one
	// created here, or a racing start's run resumed below.
	keep := false
	defer func() {
		if rsv.fresh && !keep {
			releaseKey(repoRoot, chk.Key, o.now())
		}
	}()
	if err := fsutil.EnsureRealDirAll(repoRoot, RunRelDir, dirPerm); err != nil {
		return StartResult{}, fmt.Errorf("creating %s: %w", RunRelDir, err)
	}
	// A build that could not read origin's default branch judged the issue
	// from this checkout's own ledger (readIssueLedger). The eligible row
	// says so, and is not stored, so the run's record says so too, for a
	// later reader of the run.
	judgedHere := snap.judgedHere(chk.Key)
	var res StartResult
	err = withLock(repoRoot, func(root *os.Root) error {
		runs, err := readRuns(root)
		if err != nil {
			return err
		}
		// A start that raced this one past the lookup above created the run
		// while the checks ran: it is resumed, not duplicated.
		if st, ok := liveRun(runs, chk.Key, o.drain, o.Trial); ok {
			res = startResult(st, nil, true)
			byMember(&res, st, chk.Key)
			keep = true
			if pick != nil {
				return pickedLive(res)
			}
			if flags.set {
				return resumeWithFlags(res, flags)
			}
			return nil
		}
		if err := carriedElsewhere(runs, o); err != nil {
			return err
		}
		id, err := freeRunID(root, o.Minter)
		if err != nil {
			return err
		}
		if err := fsutil.EnsureRealDirAll(repoRoot, runRel(id), dirPerm); err != nil {
			return fmt.Errorf("creating %s: %w", runRel(id), err)
		}
		var claim *implement.ClaimResult
		if shared != nil {
			c, err := shared.Claim(implement.ClaimRequest{Session: o.Session, Record: chk.record(), Lane: id, Lease: implement.MaxLease})
			if err != nil {
				_ = root.Remove(runRel(id))
				return claimRefusal(o.Session, chk.record(), err)
			}
			claim = &c
		}
		now := o.now()
		st := State{
			SchemaVersion: SchemaVersion,
			RunID:         id,
			Key:           chk.Key,
			Intent:        chk.Intent,
			Spec:          chk.Spec,
			Driver:        DriverHost,
			Profile:       o.Profile,
			CreatedAt:     createdAt(runs, now),
			UpdatedAt:     now,
			Lanes:         []Lane{},
			Pending:       append([]PendingStep(nil), chk.steps...),
			Record:        []Entry{},
			// The run's first window opens at its start.
			WindowStartedAt: &now,
			Pace:            &pace,
			Review:          &review,
			ReservedAt:      rsv.at,
			Bundle:          bundleMembers(o.members),
			Trial:           o.Trial,
			Frozen:          o.Frozen,
			Admitted:        admission(chk, o),
		}
		if chk.autoPlan != nil {
			if err := openAutoPlanLane(&st, *chk.autoPlan); err != nil {
				_ = root.Remove(runRel(id))
				return err
			}
		} else {
			openNextLane(&st)
		}
		st.Record = append(st.Record, Entry{At: now, Lane: st.Lanes[0].ID, Stage: "start",
			Note: "checks passed; " + st.Lanes[0].ID + " opened for " + laneWork(st, st.Lanes[0])})
		if o.Trial {
			st.Record = append(st.Record, Entry{At: now, Stage: StageTrial, Note: trialNote})
		}
		if o.AutoPlan && chk.autoPlan == nil {
			st.Record = append(st.Record, Entry{At: now, Stage: "start",
				Note: "--auto-plan: " + st.Intent + " is already planned, so there is nothing to plan; the run builds it"})
		}
		st.Record = append(st.Record, Entry{At: now, Stage: StagePace,
			Note: "pace " + pace.String() + "; the first window opens now"})
		st.Record = append(st.Record, Entry{At: now, Stage: StageReview, Note: "review set " + review.String()})
		if drift != "" {
			st.Record = append(st.Record, Entry{At: now, Stage: StageReview, Note: drift})
		}
		if review.Judge != nil {
			st.Record = append(st.Record, Entry{At: now, Stage: StageReview, Note: review.Judge.note()})
		}
		for _, note := range unread {
			st.Record = append(st.Record, Entry{At: now, Stage: StageReview, Note: note})
		}
		st.Record = append(st.Record, Entry{At: now, Stage: CheckBudget, Note: budget.Detail})
		if judgedHere != "" {
			st.Record = append(st.Record, Entry{At: now, Stage: CheckEligible, Note: judgedHere})
		}
		if st.Admitted != nil {
			st.Record = append(st.Record, Entry{At: now, Stage: StageAdmitted, Note: "admitted under " + st.Admitted.String()})
		}
		if rsv.note != "" {
			// The line is the reservation's act, so it carries the time the
			// reservation was claimed at, not the run's creation: a discard
			// reads each logged act's time as a reservation commit's
			// claimed-at (runActs), and a start whose clock moved on since
			// would log a time a later reservation, not the run's, can carry.
			at := now
			if rsv.at != nil {
				at = rsv.at.UTC().Truncate(time.Second)
			}
			lead := Entry{At: at, Stage: StageReservation, Note: rsv.note}
			if st.hasMembers() {
				lead.Issue = st.Key
			}
			st.Record = append(st.Record, lead)
		}
		bundleLines(&st, o.members, now)
		if pick != nil {
			rp := *pick
			rp.Lane = st.Lanes[0].ID
			rp.Entry = intent.PickEntryText(id, now, rp.Pick)
			if rp.Excluded == nil {
				rp.Excluded = []Excluded{}
			}
			st.Pick = &rp
			st.Record = append(st.Record, Entry{At: now, Lane: rp.Lane, Stage: StagePick,
				Note: pickNote(rp)})
		}
		// The run's directory was made for it above, so its file is new and takes no
		// right (wholeSave.covers).
		if err := storeState(root, st, wholeSave{}); err != nil {
			if claim != nil && !claim.Renewed {
				_, _ = shared.Release(o.Session, chk.record())
			}
			return err
		}
		// The shared folder is the run's for its life from its start (stop.go). A
		// write that fails leaves the pin to the run's first check.
		if home := o.stopHomeOf(); home != "" {
			if pin := runstop.PinOf(home); pin != nil {
				_ = writeControl(root, st.RunID, control{Shared: pin})
			}
		}
		res = startResult(st, chk.Checks, false)
		res.Diagnostics = append(append(slices.Clone(reviewNotes), connectedNotes...), unread...)
		res.ConnectedWarnings = connectedNotes
		res.Claim = claim
		res.Reservation, res.ForkUnchecked, res.ForkAllowed = rsv.note, rsv.forkUnchecked, rsv.forkAllowed
		res.ReservationWarnings = rsv.warnings
		keep = true
		return nil
	})
	return res, err
}

// pickedLive refuses a pick whose intent already has a run in progress: the
// pick starts a run, and that run is resumed with `abcd implement step`.
func pickedLive(res StartResult) error {
	return contend(StagePick, "", "", res.RunID+" is already in progress for the intent the pick chose",
		"resume it with `abcd implement step`, or run `abcd build next` again to pick among the rest")
}

// pickNote is the run record's line for the pick: the chosen intent, its
// score table and the runner-up.
func pickNote(p RunPick) string {
	var rows []string
	for _, c := range p.Pick.Candidates {
		rows = append(rows, fmt.Sprintf("%s %d", c.ID, c.Score.Total))
	}
	note := fmt.Sprintf("picked %s from %d candidate(s) (%s), %d excluded; its entry is %s's first commit",
		p.Pick.Chosen.ID, len(p.Pick.Candidates), strings.Join(rows, ", "), len(p.Excluded), p.Lane)
	if p.Pick.TieBrokenByAge {
		note += "; the tie was broken by age"
	}
	return note
}

// sharedRunFor opens the shared run state for session, refusing at the claim
// stage a checkout with no root commit, a session that is not a name, and a run
// the session has not joined, before anything is created.
func sharedRunFor(repoRoot, session string) (*implement.Run, error) {
	sha, err := gitutil.RootCommit(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("reading the repository's root commit to open the shared run: %w", err)
	}
	run, err := implement.OpenJoined(sha, session)
	if err == nil {
		_, err = run.Joined(session)
	}
	if err != nil {
		if errors.Is(err, implement.ErrRefused) {
			return nil, refuse(StageClaim, "", "", withoutSession(err.Error(), session),
				"join the shared run first: `abcd implement join --session <id> --role first|second`")
		}
		return nil, err
	}
	return run, nil
}

// withoutSession is msg, a shared-run refusal, with the session it was given
// named by its flag instead. The loop's refusals reach the --json refusal
// document build writes, which the error boundary's pass does not read, and
// the shared run's refusals name the session as "session <id>" (typed, or as
// %q quotes a value that is not a name), "session record for <id>" and the
// record's path, sessions/<id>.json. Only those phrases are replaced, never
// the id wherever it occurs: an id may be one letter, or a word the refusal
// itself uses. The session is never compiled into a pattern, so no value it
// carries can fail the replacement.
func withoutSession(msg, session string) string {
	if session == "" {
		return msg
	}
	return replacePhrases(msg, [][2]string{
		{"session record for " + session, "session record for the --session given"},
		{"session " + strconv.Quote(session), "the --session given"},
		{"session " + session, "the --session given"},
		{"sessions/" + session + ".json", "sessions/<the --session given>.json"},
	})
}

// replacePhrases replaces, in one pass over msg, each phrase that stands on
// its own: not preceded by a letter or digit, and not followed by a byte a
// session id can carry, so the phrase for one id never matches inside a
// longer one. The first phrase listed that matches at a position wins, and
// replaced text is never read again.
func replacePhrases(msg string, phrases [][2]string) string {
	var b strings.Builder
	for i := 0; i < len(msg); {
		matched := false
		if i == 0 || !isAlnum(msg[i-1]) {
			for _, p := range phrases {
				end := i + len(p[0])
				if strings.HasPrefix(msg[i:], p[0]) && (end == len(msg) || !isNameByte(msg[end])) {
					b.WriteString(p[1])
					i, matched = end, true
					break
				}
			}
		}
		if !matched {
			b.WriteByte(msg[i])
			i++
		}
	}
	return b.String()
}

// isNameByte reports whether c can stand in a session id.
func isNameByte(c byte) bool { return isAlnum(c) || c == '.' || c == '_' || c == '-' }

// isAlnum reports whether c is an ASCII letter or digit.
func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// claimRefusal maps a refused shared-run claim onto the loop's refusal: a
// record another session holds is the peers check's contention, anything else
// the claim stage's refusal.
func claimRefusal(session, record string, err error) error {
	switch {
	case errors.Is(err, implement.ErrContention):
		return contend("check", CheckPeers, "", withoutSession(err.Error(), session),
			"take other work, or coordinate with the peer; `abcd implement` shows what each session holds")
	case errors.Is(err, implement.ErrRefused):
		return refuse(StageClaim, "", "", fmt.Sprintf("the --session given cannot claim %s: %s", record, withoutSession(err.Error(), session)),
			"start the build without --session, or from a session whose bounds allow the lane")
	}
	return err
}

// resumeLive returns the live run for key, under the lock, when this checkout
// has one. A checkout with no run directory has none, and the lookup creates
// nothing; a run directory that is not a real directory is left to the create
// path, which refuses it.
func resumeLive(repoRoot, key string, drain, trial bool) (StartResult, bool, error) {
	if !fsutil.IsRealDir(filepath.Join(repoRoot, filepath.FromSlash(RunRelDir))) {
		return StartResult{}, false, nil
	}
	var res StartResult
	found := false
	err := withLock(repoRoot, func(root *os.Root) error {
		runs, err := readRuns(root)
		if err != nil {
			return err
		}
		if st, ok := liveRun(runs, key, drain, trial); ok {
			res, found = startResult(st, nil, true), true
			byMember(&res, st, key)
		}
		return nil
	})
	return res, found, err
}

// resumeWithFlags holds a resumed start's --pace and --sub-agents to the pace
// the run started on: the pace is set when a run starts, so a flag naming
// other numbers is refused rather than silently ignored, and one naming the
// same numbers resumes.
func resumeWithFlags(res StartResult, f paceFlags) error {
	var want Pace
	if res.Pace != nil {
		want = *res.Pace
	}
	got := want
	if f.work != nil {
		got.WorkMinutes.Value, got.PauseMinutes.Value = *f.work, *f.pause
	}
	if f.subs != nil {
		got.SubAgents.Value = *f.subs
	}
	if f.fix != nil {
		// A run started before the pace carried a cap runs on the bundled one.
		if want.FixRounds.Layer == "" {
			want.FixRounds.Value = BundledFixRounds
		}
		got.FixRounds.Value = *f.fix
	}
	if res.Pace != nil && got.same(want) {
		return nil
	}
	running := "no pace (it started before the loop paced a run)"
	if res.Pace != nil {
		running = "pace " + res.Pace.String()
	}
	typed := strings.Join(strings.Fields(f.paceOrigin+" "+f.subsOrigin+" "+f.fixOrigin), " ")
	return refuse(StagePace, "", "", fmt.Sprintf("%s is in progress on %s; %s names another, and a pace is set when a run starts",
		res.RunID, running, typed),
		"resume without --pace, --sub-agents and --fix-rounds; the run keeps the pace it started on")
}

// laneMember is one member a bundle's start carries (Options.members): the
// issue, the footprint the drain reserved it with, and the hold the drain
// took to judge it, nil only in a checkout with no origin to reserve on.
type laneMember struct {
	issue     string
	footprint []string
	held      *heldReservation
}

// membersCheck refuses members a start cannot carry, before anything is read
// or reserved: members ride only an issue run, never a trial, each an issue
// id other than the lead's and every other member's, each with the footprint
// it was reserved with and, in a checkout with an origin, the hold the drain
// reserved it on, since the start pushes nothing for a member. A start with
// no members passes.
func membersCheck(repoRoot, key string, o Options) error {
	if len(o.members) == 0 {
		return nil
	}
	why := ""
	switch {
	case !validIssueKey(key):
		why = "a run carries members only when an issue leads it"
	case o.Trial:
		why = "a trial copy carries no members"
	}
	seen := []string{key}
	for _, m := range o.members {
		if why != "" {
			break
		}
		switch {
		case !validIssueKey(m.issue):
			why = "a member is not an issue id"
		case slices.ContainsFunc(seen, func(id string) bool { return recordid.SameID(id, m.issue) }):
			why = m.issue + " is named twice among the lead and its members"
		case len(m.footprint) == 0:
			why = m.issue + " names no footprint"
		}
		seen = append(seen, m.issue)
	}
	if why == "" && !o.noReserve && slices.ContainsFunc(o.members, func(m laneMember) bool { return m.held == nil }) {
		ok, err := claim.HasOrigin(repoRoot)
		if err != nil {
			return err
		}
		if ok {
			why = "a member has no hold, and a bundle's start pushes no reservation for a member"
		}
	}
	if why == "" {
		return nil
	}
	return refuse("check", "", "", "the bundle cannot start: "+why+"; nothing was started",
		"drain again: the drain reserves each member before its judgement and hands every hold to the lane it opens")
}

// carriedElsewhere refuses a bundle's start when another live run already
// carries one of its members, naming the member and the run: an issue is
// carried by one run at a time.
func carriedElsewhere(runs []State, o Options) error {
	for _, m := range o.members {
		if st, ok := liveRun(runs, m.issue, o.drain, o.Trial); ok {
			return contend("check", CheckPeers, "", fmt.Sprintf("%s is carried by %s, so no second run takes it; nothing was started", m.issue, st.RunID),
				"drain again: the drain passes over an issue a run in this copy carries")
		}
	}
	return nil
}

// bundleLines are the start's record lines for a run with members: one
// naming the members, and each member's reservation line, naming its issue
// and carrying the drain's note for its hold. A run without members gets
// none.
func bundleLines(st *State, members []laneMember, now time.Time) {
	if len(members) == 0 {
		return
	}
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.issue
	}
	st.Record = append(st.Record, Entry{At: now, Lane: st.Lanes[0].ID, Stage: "start",
		Note: fmt.Sprintf("the run carries %d member(s) beside its lead %s: %s", len(members), st.Key, strings.Join(ids, ", "))})
	for _, m := range members {
		if m.held == nil {
			continue
		}
		st.Record = append(st.Record, Entry{At: m.held.at.UTC().Truncate(time.Second), Stage: StageReservation, Note: m.held.note, Issue: m.issue})
	}
}

// bundleMembers is the run's Bundle for members, each on the time its hold
// was claimed; nil for none, so a run without members writes no bundle key.
func bundleMembers(members []laneMember) []Member {
	var out []Member
	for _, m := range members {
		mb := Member{Issue: m.issue, Footprint: slices.Clone(m.footprint)}
		if m.held != nil {
			t := m.held.at
			mb.ReservedAt = &t
		}
		out = append(out, mb)
	}
	return out
}

// byMember says, on a resumed start, that the run was found by a member it
// carries rather than by its key: the result names the run's lead, and a
// line says which run carries the member. A run found by its key is left as
// it is.
func byMember(res *StartResult, st State, key string) {
	if recordid.SameID(st.Key, key) {
		return
	}
	res.Lead = st.Key
	res.Diagnostics = append(res.Diagnostics, fmt.Sprintf("%s is a member of %s, whose lead is %s; the build resumes that run", key, st.RunID, st.Key))
}

// liveRun returns the run that carries key and is not complete: the run it
// leads, or the run it is a member of (covers), so a build of a bundle's
// member resumes the bundle's run. A member handed back alone, and every
// issue of a run the drain split, is carried by no run, and a run without
// members carries its key alone, as before. For a drain's lane (drain), an
// issue run whose lane was handed back is over too; for any caller, one a
// newer run of the issue has followed is (superseded).
func liveRun(runs []State, key string, drain, trial bool) (State, bool) {
	for i, st := range runs {
		if st.covers(key) && st.Trial == trial && !st.Complete() && !(drain && st.issueHandedBack()) && !superseded(runs, i) {
			return st, true
		}
	}
	return State{}, false
}

// startResult reports a run as Start returns it. checks are the rows the call
// ran: a resumed start runs none.
func startResult(st State, checks []CheckRow, resumed bool) StartResult {
	if checks == nil {
		checks = []CheckRow{}
	}
	res := StartResult{RunID: st.RunID, State: StateRelPath(st.RunID), Resumed: resumed,
		Pending: st.Pending, Checks: checks, Pace: st.Pace, Review: st.Review}
	if i := st.current(); i >= 0 {
		res.Lane = st.Lanes[i]
		res.Next = nextMove(st, st.Lanes[i])
	}
	res.HandBack = res.Lane.HandBack
	if res.Pending == nil {
		res.Pending = []PendingStep{}
	}
	return res
}

// laneWork names what a lane builds, for the run record: a spec step, or the
// issue an issue-keyed run fixes, its title the record's own text and so quoted.
func laneWork(st State, l Lane) string {
	if l.AutoPlan != nil {
		return fmt.Sprintf("the auto-plan of %s (the draft %s, two plan reviews, then the plan)", st.Intent, l.AutoPlan.Draft)
	}
	if st.Issue() != "" {
		return fmt.Sprintf("%s (%q)", st.Issue(), l.StepTitle)
	}
	return fmt.Sprintf("step %d of %s (%q)", l.SpecStep, st.Spec, l.StepTitle)
}

// openNextLane opens a lane for the first pending spec step. It is state-only:
// the lane's first stage is what makes anything.
func openNextLane(st *State) {
	if len(st.Pending) > 0 {
		openLane(st, 0)
	}
}

// openLane opens a lane for the pending step at index k, state-only.
func openLane(st *State, k int) {
	p := st.Pending[k]
	st.Pending = slices.Delete(slices.Clone(st.Pending), k, k+1)
	st.Lanes = append(st.Lanes, Lane{
		ID:        fmt.Sprintf("lane-%d", len(st.Lanes)+1),
		Key:       st.Key,
		SpecStep:  p.Number,
		StepTitle: p.Title,
		Stage:     Sequence[0],
	})
}

// advance performs one move of the run and returns (ruling DR6,
// spc-2609202134341288): a stage the binary performs itself on any lane first,
// which takes no slot, then, while the run's ceiling has a slot free, the first
// piece of work that needs an agent, in the order schedule.go gives. A call
// that finds the ceiling reached hands out nothing, names every lane alive and
// what it awaits, and writes the held work into the run's `waiting`. A run that
// is complete says so; a run paused by its window clock is refused until
// next_eligible_at. A stage whose body this build does not carry is refused
// naming the piece that delivers it. The state is written only after a body
// succeeds, and then once.
//
// The run's lost connection is read first, outside the lock, and its shared
// probe run when due (outage.go); a run that gave up on it is refused at the
// stage `outage`, and a lane whose move needs the connection that is down
// waits on the probe while the others move. An outage a stage met is recorded
// once the lock is released.
func advance(repoRoot, runID string, steps Stages, o Options) (StepResult, error) {
	return advanceWith(repoRoot, runID, steps, o, nil, nil)
}

// advanceWith is advance; routed reports whether a role is started through a
// runner (Drive), which a network outage holds as well as a model one.
func advanceWith(repoRoot, runID string, steps Stages, o Options, routed func(role string) bool, overrides map[string]string) (StepResult, error) {
	// A run a drive stopped on goes nowhere, and is not settled either: what it now
	// says is not known to be the driver's (drive_stop.go).
	if err := markedRefusal(repoRoot, runID, o); err != nil {
		return StepResult{}, err
	}
	// A stop comes next: the run takes it and the call moves nothing, and what
	// it does in git it does only past the run tripwire (stop.go). A stop file the
	// read refused is no stop, and the answer names it.
	stopNote, err := stopCheck(repoRoot, runID, steps, o)
	if err != nil {
		return StepResult{}, err
	}
	afterStopCheck()
	// The run tripwire (configwatch.go) comes before anything that may start
	// git: a program-naming setting changed during the run stops the call.
	if err := configTripwire(repoRoot, runID); err != nil {
		return StepResult{}, err
	}
	// Inside a drive the step also compares what the drive holds, in every
	// environment its git runs in, before the step's git runs: the landing
	// push and a reservation's push or fetch run in the person's own, after
	// the lane's agent has run (heldBeforeGit).
	if err := heldBeforeGit(repoRoot, o.remote); err != nil {
		return StepResult{}, err
	}
	g, err := outageFor(repoRoot, runID, o)
	if err != nil {
		return StepResult{}, err
	}
	g.runner = routed
	// A routed implementer's receipt is read before anything asks for a fresh
	// one (receipt_standing.go): collecting it is the step's move. A step carrying
	// a --route is judged on that route alone, since one the step will not use
	// is refused with nothing written (route_use.go); the next plain step
	// collects.
	var stopped []stoppedReceipt
	standing := ""
	if len(overrides) == 0 {
		collected, took, found := collectStanding(repoRoot, runID, steps, o)
		if took {
			if !collected.Complete {
				collected.Outage = g.info()
			}
			return collected, nil
		}
		stopped = found
		standing = stoppedText(stopped)
	} else {
		standing = standingUnderRoute(repoRoot, runID)
	}
	var res StepResult
	var wait error
	counted := false
	err = saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		// A stop may have come since the check: under the lock nothing acts on a
		// run that took one.
		if c, err := readControl(root, runID); err != nil {
			return false, err
		} else if c.Stop != nil {
			return false, stopRefusal(runID, *c.Stop)
		}
		now := o.now()
		if g.gaveUp() && !st.Complete() {
			return false, g.stopRefusal(*st)
		}
		if st.NextEligibleAt != nil && now.Before(*st.NextEligibleAt) {
			return false, contend("pause", "", "", "the run is paused until "+st.NextEligibleAt.UTC().Format(time.RFC3339),
				"run `abcd implement step` again at or after that time")
		}
		// A --route the step will not use is refused before anything is
		// written (route_use.go).
		unsure := ""
		if len(overrides) > 0 {
			var rerr error
			if unsure, rerr = checkRoutes(*st, overrides, g, now); rerr != nil {
				return false, rerr
			}
		}
		if st.Complete() {
			res = StepResult{RunID: st.RunID, Complete: true, Next: "nothing: every lane of " + st.RunID + " is done"}
			return false, nil
		}
		// The window clock (itd-2609201925079472) is the run's, one for every
		// lane: a pause that has ended opens the next window; a window that has
		// elapsed closes here, and the call starts nothing on any lane.
		changed := false
		if st.NextEligibleAt != nil {
			openWindow(st, now)
			changed = true
		}
		// A drive's receipt refused for the work is consumed in this write, before
		// the window is read, so the step whose window closes here still sets it
		// aside and counts it, and the role starts again in the next window
		// (receipt_standing.go). A receipt left standing would be read again by
		// the next step, so placing this later would delay the consuming, not
		// lose the relaunch.
		//
		// Invariant: once consumeStopped reports a change it may have moved a file
		// and counted it, so every return below writes the state (returns true):
		// one that did not would drop the record's line and the count while the
		// file stays moved. The window's return does, the refusal's path does
		// through consumed, and the success path does through changed.
		consumed, n := consumeStopped(repoRoot, root, st, stopped, now)
		counted = n
		if consumed {
			changed = true
		}
		// The run's reservation is renewed at half its lease before a stage
		// (reservation.go), and by a step that only closes the window, as a
		// drain's move renews before its own window gate: it may be the one move
		// a waiting session makes. A renewal that fails is named and the stage
		// runs.
		// An issue run whose lane is handed back is not renewed here: the
		// issue is a person's again, and a reservation its release left held
		// lapses once nothing renews it, though a load-gate waiter in this
		// copy may still renew it, as gateWaiterRenews says (claim.RenewDue
		// reads no run).
		logged := len(st.Record)
		renewNote := ""
		if !handedBackIssue(*st) {
			renewNote = renewReservation(repoRoot, st, now, nil)
		}
		renewed := len(st.Record) != logged
		if until, ok := windowElapsed(*st, now); ok {
			closeWindow(st, now, until)
			res = idleResult(*st)
			res.NextEligibleAt = &until
			res.Next = joinNext(pausedMove(*st, until), renewNote)
			return true, nil
		}
		// A lane stopped on its receipt is no wait: it counts as a refused
		// step does, and a drain hands it back at the bounds (stuck.go).
		if noteStopped(st, stopped, now) {
			renewed = true
		}
		r, moved, err := move(repoRoot, st, steps.takingReceipts(o.ReceiptOwn), now, g, newRoundRouter(o), o.PlanGuard, o.remote, o.judgeGate)
		if err != nil {
			if rf, ok := AsRefusal(err); ok && renewNote != "" {
				rf.Remedy += "; " + renewNote
			}
			// An issue run's refused step is logged on its lane, which a
			// drain reads to hand a stuck lane back (stuck.go).
			if noteRefusal(st, err, now) {
				moved = true
			}
			if moved || renewed || consumed {
				// The wait, or a later lane's refusal, is the call's answer,
				// and the time a lane began waiting for its full check, or
				// the reservation's renewal, is written with it (ruling
				// DR6d-2).
				wait = err
				return true, nil
			}
			return false, err
		}
		res = r
		if renewNote != "" {
			res.Next += "; " + renewNote
		}
		noted := noteUnusedRoute(st, &res, overrides, unsure, now)
		// The answer may tell the host to make a review an earlier runner
		// was handed and did not make.
		told := st.leftWithHost(repoRoot, o, true)
		return changed || moved || renewed || noted || told, nil
	})
	if err == nil && wait != nil {
		err = wait
	}
	// A landing's withdrawal made after the write (withdrawAfterWrite) is the
	// step's answer: its refusal where it did not take, the arming as it was,
	// and its record line where it did.
	if err == nil && res.release != nil && res.release.atLand {
		if res.release.refused != nil {
			err = res.release.refused
		} else if res.release.arming != "" {
			res.stepNote = res.release.arming
		}
	}
	if err == nil {
		res.consumed = counted
		if n := res.release.next(); n != "" {
			res.Next = joinNext(res.Next, n)
		}
	}
	if len(stopped) > 0 {
		// What a consumed receipt became is said in its own words.
		standing = stoppedText(stopped)
	}
	if standing != "" {
		if r, ok := AsRefusal(err); ok {
			r.Remedy += "; " + standing
		} else if err == nil {
			// The re-told move is false of a lane stopped on its receipt, so
			// that lane's answer is the stop alone.
			if len(stopped) == 1 && stopped[0].whole && res.PerformedStage == "" && res.Lane == stopped[0].lane && res.Slots <= 1 {
				res.Next = standing
			} else {
				res.Next += "; " + standing
			}
			res.standing = carriedText(stopped)
		}
	}
	// The outage a stage met is recorded with the tier lock released, and the
	// answer names it.
	g.record()
	if note := g.recordNote(); note != "" {
		if r, ok := AsRefusal(err); ok {
			r.Remedy += "; " + note
		} else if err == nil {
			res.Next += "; " + note
		}
	}
	if err != nil {
		return StepResult{}, err
	}
	if !res.Complete {
		res.Outage = g.info()
	}
	if stopNote != "" {
		res.Next = joinNext(res.Next, stopNote)
	}
	// A landing that saw its pull request merged sweeps on its own, once the
	// step's save has written the lane done and released the run's lock
	// (autosweep.go): whatever the sweep comes to, the landing stands.
	if res.landed {
		res.Next = joinNext(res.Next, autoSweep(o.sweepCtx, o.sweepStop, repoRoot))
	}
	return res, nil
}

// windowElapsed reports whether a paced run's window has run its working
// minutes by now, and the next_eligible_at a pause starting now ends at. The
// pause runs from the moment the loop closes the window, not from the window's
// nominal end, so an invocation that comes late never shortens it.
func windowElapsed(st State, now time.Time) (time.Time, bool) {
	if st.Pace == nil || st.WindowStartedAt == nil {
		return time.Time{}, false
	}
	end := st.WindowStartedAt.Add(time.Duration(st.Pace.WorkMinutes.Value) * time.Minute)
	if now.Before(end) {
		return time.Time{}, false
	}
	return now.Add(time.Duration(st.Pace.PauseMinutes.Value) * time.Minute), true
}

// closeWindow ends the run's window: next_eligible_at is written and the
// record names the pause.
func closeWindow(st *State, now, until time.Time) {
	st.NextEligibleAt = &until
	st.UpdatedAt = now
	st.Record = append(st.Record, Entry{At: now, Stage: "pause",
		Note: fmt.Sprintf("the %d-minute window opened at %s has elapsed; no stage is taken before %s (a %d-minute pause)",
			st.Pace.WorkMinutes.Value, st.WindowStartedAt.UTC().Format(time.RFC3339), until.UTC().Format(time.RFC3339), st.Pace.PauseMinutes.Value)})
}

// openWindow opens the run's next window once its pause has ended.
func openWindow(st *State, now time.Time) {
	st.NextEligibleAt = nil
	st.WindowStartedAt = &now
	st.UpdatedAt = now
	note := "the pause has ended; a window opens"
	if st.Pace != nil {
		note = fmt.Sprintf("the pause has ended; a %d-minute window opens", st.Pace.WorkMinutes.Value)
	}
	st.Record = append(st.Record, Entry{At: now, Stage: "window", Note: note})
}

// pausedMove is the next move of a run whose window this call closed.
func pausedMove(st State, until time.Time) string {
	at := until.UTC().Format(time.RFC3339)
	if out := st.allAwaits(); len(out) > 0 {
		parts := make([]string, 0, len(out))
		for _, a := range out {
			parts = append(parts, fmt.Sprintf("the %s of %s with `abcd implement receipt %s`", a.Await.Role, a.Lane, a.Await.Receipt))
		}
		return fmt.Sprintf("nothing new before %s: the run's window has elapsed. The agents already started may still hand back their receipts (%s); run `abcd implement step` at or after %s",
			at, strings.Join(parts, "; "), at)
	}
	return fmt.Sprintf("nothing before %s: the run's window has elapsed; run `abcd implement step` at or after %s", at, at)
}

// Receipt hands back the receipt an agent stage waited on. The path is looked
// up among every outstanding await of the run, not only one lane's, and the
// lane that await belongs to is advanced (ruling DR6): a verified receipt frees
// its slot, which the next `implement step` fills. It is refused when no await
// names the path, when this build carries no verifier for the stage, and when
// the verifier refuses it; in every refusal the run stays where it was and the
// agent's slot stays taken. A path a step already collected is the one exception
// to the first (answerCollected). An intent-auditor's return refused as no
// verdict its request issued leaves one line in the run's record naming the
// inconclusive audit, and nothing else (itd-50, criterion 5).
func Receipt(repoRoot, runID, receiptPath string, steps Stages, o Options) (StepResult, error) {
	o.tellsHost = true
	res, err := receipt(repoRoot, runID, receiptPath, steps, o, nil)
	if err != nil {
		return res, err
	}
	// An agent's receipt is collected under a stop, and the lane goes no
	// further: the same call takes the stop as far as it now can.
	if _, serr := stopCheck(repoRoot, runID, steps, o); serr != nil {
		if rf, ok := AsRefusal(serr); ok && rf.Stage == StageStop {
			res.Awaiting = nil
			res.Next = rf.Reason + "; " + rf.Remedy
			return res, nil
		}
		// The receipt is taken whatever stands in the way of the check: the answer
		// says so, and the next move meets it.
		res.Next = joinNext(res.Next, "the receipt was taken, and the stop's check could not be made: "+termsafe.Sanitize(fsutil.RedactHome(serr.Error())))
	}
	return res, nil
}

// receipt is Receipt. A route that is not nil is the runner that ran the
// agent (Drive), or the reviewer route that answered (DriveReview): it is
// stamped on what the verifier recorded from the receipt, and the record names
// it. A nil route is the reviewer route's still when the verifier read, in a
// reviewer's return, the answer the route's step placed (Await.Answered), so a
// hand-back after the step could not verify it records the route; the host's
// own receipt carries none.
func receipt(repoRoot, runID, receipt string, steps Stages, o Options, route *runner.RouteRecord) (StepResult, error) {
	if err := driveStopRefusal(runID); err != nil {
		return StepResult{}, err
	}
	return handInNaming(repoRoot, runID, receipt, steps, o, route, false, true)
}

// judgesWork reports whether a role's return states a verdict the loop records: a
// reviewer's or the auditor's. An implementer's receipt claims commits, which its
// verifier holds to the branch.
func judgesWork(role string) bool {
	_, reviewer := reviewerVerdicts[role]
	return reviewer || role == RoleAuditor || role == RoleJudge
}

// handIn is receipt; stood says a step found the receipt where it stood
// (receipt_standing.go) rather than an agent's hand-in naming it, which the
// record says, with the digest of the bytes it took. A later hand-in at that
// path is read, and answered only while the file is those bytes
// (answerCollected): a step can collect a receipt before its agent's own
// hand-in, or its runner's dispatch, arrives. A return it refuses is never
// named as an inconclusive audit: handIn is also how a step's standing read
// and a stop's or take-over's collection (collectArrived) take a return whose
// agent may still be writing it.
func handIn(repoRoot, runID, receipt string, steps Stages, o Options, route *runner.RouteRecord, stood bool) (StepResult, error) {
	return handInNaming(repoRoot, runID, receipt, steps, o, route, stood, false)
}

// handInNaming is handIn; names says the return is one its agent or its
// runner handed in, finished (receipt), so an intent-auditor's return refused
// as no verdict its request issued is named in the run's record as an
// inconclusive audit (itd-50, criterion 5).
func handInNaming(repoRoot, runID, receipt string, steps Stages, o Options, route *runner.RouteRecord, stood, names bool) (StepResult, error) {
	var res StepResult
	var noted *runner.RouteRecord
	renewNote := ""
	// release is what the release of the reservation of a lane this hand-in
	// hands back came to: it is made after the save's write, under its lock
	// (releaseAfterWrite), never before it; alone is the release of the issues
	// a receipt of a run with members handed back alone (releaseAloneAfterWrite).
	var release *handBackRelease
	var alone *aloneRelease
	aloneNote := ""
	// refused is a verifier's refusal the save writes the record's line of
	// before it is returned (noteInconclusive).
	var refused error
	// went is the dry run of a worktree the verifier removed, named where the
	// run's state is not saved after it.
	went := removalRow{}
	take := func(root *os.Root, st *State) (bool, error) {
		now := o.now()
		release, alone, aloneNote, refused = nil, nil, "", nil
		i, k := st.findAwait(repoRoot, receipt)
		if i < 0 {
			if at, taken, digest, ok := st.collectedAt(repoRoot, receipt); ok {
				var changed bool
				var hb *HandBack
				var err error
				res, hb, changed, err = answerCollected(repoRoot, root, st, at, taken, digest, route, now)
				if hb != nil && changed && err == nil {
					release = releaseAfterWrite(repoRoot, st, st.Lanes[at].ID, now)
				}
				return changed, err
			}
			if rf := st.connectedPlaceRefusal(repoRoot, receipt); rf != nil {
				return false, rf
			}
			return false, unknownReceipt(*st)
		}
		lane := st.Lanes[i]
		await := lane.Awaits[k]
		def, ok := steps.lookup(lane.Stage)
		if !ok || def.Verify == nil {
			return false, refusef("receipt", lane.ID, "use an abcd that carries the verifier; the lane still awaits the receipt",
				"the %s stage's receipt verifier is not built in this abcd (piece %d of %s delivers it)", lane.Stage, def.Piece, specOf(*st))
		}
		modelNote, inconclusive, sheetNote := "", "", ""
		var widened []Entry
		var handed []issueHandedBack
		var saved handBackSaved
		c := Context{RepoRoot: repoRoot, RunDir: runRel(st.RunID), State: *st, Now: now, Await: &await,
			Route: route, modelNote: &modelNote, sheetNote: &sheetNote, widened: &widened, handedBack: &handed, saved: &saved}
		if names && !stood {
			// Only a finished return handed in names an audit inconclusive:
			// one read where it stands may still be being written.
			c.inconclusive = &inconclusive
		}
		took := ""
		if stood {
			// One read: the check here and the verifier work from these bytes,
			// and the record's digest names them.
			data, err := standingBytes(repoRoot, root, await.Receipt)
			if err != nil {
				return false, refuse("receipt", "", lane.ID, err.Error(), "correct what the reason names, then hand the receipt back")
			}
			// A hand-back of the lane, or of any issue alone in a run with
			// members, discards work or releases an issue: a decision, which
			// a step does not take on its own (receipt_standing.go).
			if rc, err := decodeReceipt(repoRoot, data, await.Receipt, lane.ID); err == nil && (rc.HandBack != nil || len(rc.HandBacks) > 0) {
				what, hand := "hands the lane back", "to hand the lane back"
				if rc.HandBack == nil {
					what, hand = "hands issues back in handbacks", "to hand them back"
				}
				rf := refuse("receipt", "", lane.ID, await.Receipt+" "+what+", which a step does not do on its own",
					hand+", run `abcd implement receipt "+await.Receipt+"`")
				rf.handBack = true
				return false, rf
			}
			if gap := noWorkPastRound(c, lane, await); gap != "" {
				return false, refuse("receipt", "", lane.ID, gap, "hand it back with `abcd implement receipt "+await.Receipt+"` if the round's findings needed no change")
			}
			took = answerDigest(data)
			c.standingReceipt = data
		}
		if route != nil && route.StoppedShort() && judgesWork(await.Role) {
			rf := refuse("receipt", "", lane.ID,
				fmt.Sprintf("the %s's launch reports it stopped for %s, so its return at %s may be cut off and counts as no verdict", await.Role, route.FinishReason, await.Receipt),
				"start a fresh "+await.Role+" with the brief "+await.Brief+"; its return fits within what its model may write")
			rf.cutShort = true
			return false, rf
		}
		// The round a fresh implementer of a repeating stage was started in,
		// as its start's event named it (startCall), read before the verifier
		// moves the lane: its end names the same round (sayStep).
		awaitRound := laneRound(lane, lane.Stage)
		if err := def.Verify(c, &lane, await.Receipt); err != nil {
			if _, ok := AsRefusal(err); ok {
				if inconclusive != "" && noteInconclusive(st, lane.ID, latestRound(lane), inconclusive, now) {
					// The refusal stands and the run stays where it was but
					// for the record's line naming the audit (itd-50,
					// criterion 5): no fix round starts and nothing counts
					// against the cap.
					refused = err
					return true, nil
				}
				return false, err
			}
			return false, refuse("receipt", "", lane.ID, err.Error(), "correct what the reason names, then hand the receipt back")
		}
		went = saved.went
		route := route
		if route == nil && await.Answered != nil {
			// Only a reviewer's await carries a placed answer (DriveReview
			// places it), so the route read back is that reviewer's.
			noted = validatorRoute(lane, await.Receipt)
			route = noted
		}
		// Each issue the receipt handed back alone is recorded first, so the
		// renewal below renews only the issues the run still holds.
		aloneNote = handBackAlone(st, lane.ID, handed, now)
		// An agent may have worked past half the lease with no step between:
		// the receipt renews the run's reservation as a step would
		// (reservation.go), and every path below writes the state.
		renewNote = renewReservation(repoRoot, st, now, nil)
		// The loop's own widening of the lane's hold, made before the receipt
		// was judged (receiptHoldGaps), is recorded with it.
		st.Record = append(st.Record, widened...)
		if route != nil {
			stampRoute(&lane, await.Receipt, route)
			note := routeNote(await.Role, *route)
			if modelNote != "" {
				note += "; " + modelNote
			}
			st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: StageRunner, Note: note})
		}
		// The verdict is recorded: the receipt of a review codex did not make
		// names the route that answered. A return handed in by hand, found
		// standing or collected by a stop or a take-over carries none, so what
		// the last hand-out said stands. A claim on the await is not asked: it
		// named its runner as it was taken, and a place a session is then told
		// to take is named the host's there (leftWithHost).
		if _, reviewer := reviewerVerdicts[await.Role]; reviewer && route != nil {
			st.madeBy(now, lane.ID, await.Receipt, route.Ran)
		}
		if lane.HandBack != nil {
			// The lane's own receipt handed the work back: the verifier has
			// discarded it, and the lane ends here, before the validators.
			line := ""
			if saved.said != "" {
				line = joinNext(handBackSummary(keyOf(*st), *lane.HandBack), saved.said)
			}
			handBackLane(st, &lane, *lane.HandBack, line, now)
			release = releaseAfterWrite(repoRoot, st, lane.ID, now)
			st.Lanes[i] = lane
			st.UpdatedAt = now
			res = laneResult(*st, lane, "", nil)
			res.HandBack, res.Bundle, res.Kept = lane.HandBack, saved.bundle, saved.kept
			return true, nil
		}
		if len(handed) > 0 {
			alone = releaseAloneAfterWrite(repoRoot, st, now)
		}
		performed := lane.Stage
		verified := await.Receipt
		lane.Refused = nil
		lane.Awaits = slices.Delete(slices.Clone(lane.Awaits), k, k+1)
		if len(lane.Awaits) == 0 {
			lane.Awaits = nil
		}
		note := "the " + string(performed) + " stage's receipt verified at " + verified
		if def.Repeats {
			// The stage hands the lane to its next agent, or completes, on a
			// later step; the lane's own receipt stays the implementer's.
			if n := validationNote(lane, verified); n != "" {
				note += "; " + n
			}
			if sheetNote != "" {
				note += "; " + sheetNote
			}
			if stood {
				note += collectedNote(took)
			}
			st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: "receipt", Note: note})
			st.Lanes[i] = lane
			st.UpdatedAt = now
			res = laneResult(*st, lane, "", nil)
			if await.Role == RoleImplementer {
				// A fresh implementer's round (a fix, or a sync's) ends here,
				// with no stage done: the drive is told, so what it started
				// for that round it ends.
				res.fixRound = max(awaitRound, 1)
			}
			return true, nil
		}
		lane.Receipt = verified
		if stood {
			note += collectedNote(took)
		}
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: "receipt", Note: note})
		lane.Stage = after(lane.Stage)
		st.Lanes[i] = lane
		st.UpdatedAt = now
		res = laneResult(*st, lane, performed, nil)
		return true, nil
	}
	err := saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		changed, err := take(root, st)
		if err == nil && o.tellsHost && st.leftWithHost(repoRoot, o, false) {
			changed = true
		}
		return changed, err
	})
	if err != nil {
		err = errAfterRemoval(err, went)
	}
	if err == nil && refused != nil {
		return StepResult{}, refused
	}
	if err == nil && noted != nil {
		res.Route = noted
	}
	if err == nil && renewNote != "" {
		res.Next += "; " + renewNote
	}
	if err == nil {
		if n := release.next(); n != "" {
			res.Next = joinNext(res.Next, n)
		}
		if aloneNote != "" && release == nil {
			res.Next = joinNext(res.Next, joinNext(aloneNote, alone.next()))
		}
	}
	return res, err
}

// laneResult reports where a lane stands after a call: the await this call
// handed out when it handed one out, or the lane's first.
func laneResult(st State, lane Lane, performed Stage, handed *Await) StepResult {
	res := StepResult{RunID: st.RunID, Lane: lane.ID, PerformedStage: performed, Stage: lane.Stage, Awaiting: handed,
		Slots: st.slotsInUse(), Ceiling: st.ceiling(), Alive: st.alive(), handed: handed != nil}
	if res.Awaiting == nil {
		res.Awaiting = lane.awaiting()
		if a := res.Awaiting; a != nil && a.Paused != nil {
			// A paused role is the runner's to retry: no agent is started
			// for it, so it is named as paused, never as awaited.
			res.Paused, res.Awaiting = a, nil
		}
	}
	if st.Complete() {
		res.Complete = true
		res.Next = "nothing: every lane of " + st.RunID + " is done"
		if st.autoPlanning() {
			res.Next = autoPlanDoneMove(st)
		}
		return res
	}
	if res.Awaiting != nil {
		res.Tier = roundTier(lane, *res.Awaiting)
	}
	switch {
	case handed != nil:
		res.Next = handedMove(*handed, res.Tier)
	case lane.HandBack != nil:
		res.Next = handBackMove(st, lane)
	default:
		res.Next = nextMove(st, lane)
	}
	return res
}

// handedMove is the one sentence a caller is told when a call handed work to
// an agent.
func handedMove(a Await, tier oracle.Tier) string {
	at := ""
	if tier != "" {
		at = " at model tier " + string(tier)
	}
	if a.Role == RoleJudge {
		// The round's judge (judge.go): asked for its class's model, as a
		// reviewer is, and never confirmed.
		at += fmt.Sprintf(" on %s, the model of the %s class (the round's judge)", a.Model, a.Class)
		if a.Effort != "" {
			at += fmt.Sprintf(", at effort %s, the class's, asked, not confirmed", a.Effort)
		}
	}
	if a.Reviewer != nil {
		// A review set's reviewer: the host is asked for the class's model,
		// which nothing confirms (reviewers.go).
		at += fmt.Sprintf(" on %s, the model of the %s class (reviewer %d of its role)", a.Model, a.Class, *a.Reviewer)
		if a.Effort != "" {
			at += fmt.Sprintf(", at effort %s, the class's, asked, not confirmed", a.Effort)
		}
	}
	return fmt.Sprintf("start a fresh %s agent%s with the brief %s; when it has written its receipt, run `abcd implement receipt %s`",
		a.Role, at, a.Brief, a.Receipt)
}

// nextMove is the one sentence a caller is told to do next.
func nextMove(st State, lane Lane) string {
	if lane.HandBack != nil {
		return handBackMove(st, lane)
	}
	if a := lane.awaiting(); a != nil {
		if a.Paused != nil {
			return pausedRoleMove(lane, *a)
		}
		return handedMove(*a, roundTier(lane, *a))
	}
	if lane.Stage == StageHeld {
		return heldMove(lane)
	}
	return fmt.Sprintf("run `abcd implement step` to take %s's %s stage", lane.ID, lane.Stage)
}

// specOf names the spec a run builds against, for a refusal.
func specOf(st State) string {
	if st.Spec != "" {
		return st.Spec
	}
	return "the spec"
}

// samePath reports whether two paths name the same file, a relative one read
// against the checkout root. Each is compared by its real path, so a checkout
// reached through a symlinked spelling (the caller's working directory) and
// the resolved one git names as the root are the same place
// (iss-2609261534097255).
func samePath(repoRoot, a, b string) bool {
	abs := func(p string) string {
		if !filepath.IsAbs(p) {
			p = filepath.Join(repoRoot, filepath.FromSlash(p))
		}
		return fsutil.RealExistingPath(filepath.Clean(p))
	}
	return a != "" && abs(a) == abs(b)
}

// Runs lists this checkout's runs, oldest first. An absent tier or run
// directory holds none. A state file that cannot be read fails the listing,
// naming it: a run the loop cannot read is not one it may skip past.
func Runs(repoRoot string) ([]State, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("opening the checkout to read the run state: %w", err)
	}
	defer root.Close()
	return readRuns(root)
}

func readRuns(root *os.Root) ([]State, error) {
	ids, err := runIDs(root)
	if err != nil {
		return nil, err
	}
	out := []State{}
	for _, id := range ids {
		st, err := readListedState(root, id)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	slices.SortStableFunc(out, byCreation)
	return out, nil
}

// byCreation orders runs oldest first, by when each was created. A run id is
// the second it was minted in plus four random digits, so two runs minted in
// one second carry ids that sort by chance: the order comes from CreatedAt,
// which createdAt keeps strictly increasing across the runs a checkout mints.
// The id breaks only a tie between runs an older abcd created in one second,
// which nothing they carry can order.
func byCreation(a, b State) int {
	if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
		return c
	}
	return strings.Compare(a.RunID, b.RunID)
}

// createdAt is when a run minted at now, under the run lock, is created: now,
// the second the loop's clock reads, unless a run this checkout holds was
// created in that same second, when it is a nanosecond after the newest of
// them, still inside the second. Two runs minted in one second are then
// listed in the order they started, so a run handed back is listed before
// every run that follows it (superseded), whichever way the ids' random digits
// fall (iss-2612121925217991). A run dated past the second (a clock that was
// set ahead) moves nothing: the new run takes now, and no reader of its
// creation (outages, liveness) inherits the misset date; only the misdated
// run itself is out of order, as it always was.
func createdAt(runs []State, now time.Time) time.Time {
	at, next := now, now.Add(time.Second)
	for _, r := range runs {
		if !r.CreatedAt.Before(at) && r.CreatedAt.Before(next) {
			at = r.CreatedAt.Add(time.Nanosecond)
		}
	}
	return at
}

// Resolve names the run a call addresses. An explicit id is checked for shape
// and presence; no id addresses the one run in this checkout that is not
// complete, and is refused naming them when there are several, or none. An
// issue run handed back that a newer run of the issue has followed
// (superseded) is not counted: the newer run is the issue's.
func Resolve(repoRoot, runID string) (string, error) {
	if runID != "" {
		if _, err := ReadState(repoRoot, runID); err != nil {
			return "", err
		}
		return runID, nil
	}
	runs, err := Runs(repoRoot)
	if err != nil {
		return "", err
	}
	var live []string
	only := ""
	for i, st := range runs {
		if !st.Complete() && !superseded(runs, i) {
			live = append(live, st.RunID+" ("+st.Key+")")
			only = st.RunID
		}
	}
	switch len(live) {
	case 0:
		return "", refuse("state", "", "", "no run in this checkout is in progress", "start one with `abcd build <itd-N>`")
	case 1:
		return only, nil
	}
	return "", refuse("state", "", "", fmt.Sprintf("%d runs are in progress: %v", len(live), live), "name one with --run")
}

// tierPresent refuses a checkout without the local tier, and never creates it:
// only a repository abcd manages has one. A symlink standing in for it is
// refused by the same test.
func tierPresent(repoRoot string) error {
	fi, err := os.Lstat(filepath.Join(repoRoot, filepath.FromSlash(TierRelDir)))
	if err != nil || !fi.IsDir() {
		return refuse("state", "", "", TierRelDir+"/ is not a directory in this checkout, so there is nowhere for a run to live",
			"run abcd in a repository it manages (`abcd ahoy` sets one up); the tier is never created on the way to a write")
	}
	return nil
}

// withLock runs fn holding the run tier's advisory lock, with the checkout
// opened as an os.Root for fn's reads and writes.
func withLock(repoRoot string, fn func(root *os.Root) error) error {
	lock := filepath.Join(repoRoot, filepath.FromSlash(RunRelDir), lockFileName)
	err := fsutil.WithFileLock(lock, lockTimeout, func() error {
		root, err := os.OpenRoot(repoRoot)
		if err != nil {
			return fmt.Errorf("opening the checkout: %w", err)
		}
		defer root.Close()
		return fn(root)
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return contend("state", "", "", "another invocation is changing this checkout's runs", "back off and retry")
	}
	return err
}

// withRun is a save's frame: resolve nothing, check the tier and the run, and
// take the lock. saveRun and saveRecord are what is done under it.
func withRun(repoRoot, runID string, fn func(root *os.Root) error) error {
	if err := tierPresent(repoRoot); err != nil {
		return err
	}
	if !ValidRunID(runID) {
		_, err := ReadState(repoRoot, runID)
		return err
	}
	if !fsutil.IsRealDir(filepath.Join(repoRoot, filepath.FromSlash(runRel(runID)))) {
		return refuse("state", "", "", "no run "+runID+" in this checkout",
			"name a run `abcd implement status` lists, or start one with `abcd build <itd-N>`")
	}
	return withLock(repoRoot, fn)
}

// runIDDraws bounds the redraws freeRunID makes before it refuses.
const runIDDraws = 8

// freeRunID mints a run id whose directory does not exist yet. The mint reads
// no maximum (adr-45), so two starts in one second can draw one suffix; the
// coincidence is absorbed here by redrawing.
func freeRunID(root *os.Root, m recordid.Minter) (string, error) {
	var last string
	for range runIDDraws {
		id, err := m.Mint(RunIDFamily)
		if err != nil {
			return "", err
		}
		if _, err := root.Lstat(runRel(id)); errors.Is(err, os.ErrNotExist) {
			return id, nil
		} else if err != nil {
			return "", fmt.Errorf("checking %s: %w", runRel(id), err)
		}
		last = id
	}
	return "", fmt.Errorf("%d draws in a row named a run directory that already exists (last %s)", runIDDraws, last)
}

// StatusLanes is the state file read the status block's Now takes
// (itd-2609212103568351): one entry per run in progress, naming its intent and
// every lane of it alive (ruling DR6) — each lane's next stage and the roles it
// waits on, a held lane included — or, while no lane is alive and a spec step
// still waits, the run with its stage "pending". A complete run is not in a
// lane. An absent tier or run directory holds none. It is a
// statusblock.LaneReader.
func StatusLanes(repoRoot string) ([]statusblock.Started, error) {
	runs, err := Runs(repoRoot)
	if err != nil {
		return nil, err
	}
	out := []statusblock.Started{}
	for _, st := range runs {
		if st.Complete() {
			continue
		}
		id := st.Intent
		if id == "" {
			id = st.Key
		}
		// A lane's branch is its own record's (build/<run>-<lane>), set once its
		// worktree stage cuts it; the board marks the lane in flight from it.
		branches := map[string]string{}
		for _, l := range st.Lanes {
			branches[l.ID] = l.Branch
		}
		var lanes []statusblock.Lane
		for _, a := range st.alive() {
			lane := statusblock.Lane{Run: st.RunID, Lane: a.Lane, Stage: string(a.Stage), Waiting: a.Waiting, Branch: branches[a.Lane]}
			roles := make([]string, 0, len(a.Awaits))
			for _, aw := range a.Awaits {
				roles = append(roles, aw.Role)
			}
			lane.Awaiting = strings.Join(roles, ", ")
			lanes = append(lanes, lane)
		}
		if len(lanes) == 0 {
			lanes = []statusblock.Lane{{Run: st.RunID, Stage: "pending"}}
		}
		out = append(out, statusblock.Started{Intent: id, Lanes: lanes})
	}
	return out, nil
}

// StatusPeers is the peers read the status block's head takes (ruling CC1 of
// 2026-09-29): build next's own peers check, read once for the block and
// judged per intent, so the board's "next up" passes over exactly the intents
// another checkout holds that the pick passes over. It judges on behalf of no
// session, so every live claim is a peer's. A peer the listing cannot read
// fails closed on each record, as it does for the pick. An intent whose
// start-time footprint shares a path with another copy's live reservation is
// passed over too, by the pick's own overlap judgement (overlapHeld,
// iss-2611182334466021), and so is one whose footprint the spec cannot name, the
// pick's footprint exclusion. It is a
// statusblock.PeerReader.
func StatusPeers(repoRoot string) (statusblock.HeldBy, error) {
	snap, err := readPeers(repoRoot, time.Now())
	if err != nil {
		return nil, err
	}
	return func(r intent.ReadyResult) string {
		if row := peersCheck(r.IntentID, r.Bucket, "", snap, true); !row.OK {
			return row.Detail
		}
		if snap.reserved == nil {
			return ""
		}
		fp, err := runFootprint(repoRoot, r.IntentID, r.SpecID, nil, "the board passes it over")
		if rf, ok := AsRefusal(err); ok {
			return rf.Reason
		}
		if err != nil {
			return ""
		}
		return snap.overlapHeld(r.IntentID, fp)
	}, nil
}

// takingReceipts is s with its landing told which preflight receipts it takes; s
// as it is for nil, which takes any.
func (s Stages) takingReceipts(own func(sha string) bool) Stages {
	if own == nil {
		return s
	}
	out := slices.Clone(s)
	for i := range out {
		if out[i].Name == StageLand {
			run := out[i].Run
			out[i].Run = func(c Context, l *Lane) (Outcome, error) {
				c.receiptOwn = own
				return run(c, l)
			}
		}
	}
	return out
}
