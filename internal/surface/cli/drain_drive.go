package cli

// drain_drive.go is `abcd drain --drive` (itd-2610222215485265,
// spc-2610230813348813; adr-2610222222326104): its preconditions, each refused
// before anything is reserved and naming what is missing; its consent; and the
// terminal loop started on the walled login. The loop itself is core
// (loop.RunTerminal).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// driveSessionMarkers are the variables a harness sets for what runs inside its
// session. A drive starts only from a command the person typed in a terminal.
var driveSessionMarkers = []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_ENTRYPOINT"}

// driveRoles are the roles a drive starts, each of which must have somewhere to
// run with no host.
var driveRoles = []string{loop.RoleDrainJudge, loop.RoleImplementer, loop.RoleRuthless, loop.RoleSecurity}

// driveWallChecks are the walls a drive proves. static writes nothing it cannot
// write again and spends nothing, and returns the lines to say; live starts one
// short launch, so it runs after the yes.
type driveWallChecks struct {
	static func(ctx context.Context, p runner.Profile) ([]string, error)
	live   func(ctx context.Context, p runner.Profile) error
	// settings checks the settings abcd wrote still stand.
	settings func(p runner.Profile) error
	// binaries holds the binaries to what this process pinned, the harness aside.
	binaries func(p runner.Profile) error
	// login asks the harness, from disk, whether the profile has a login. It writes
	// nothing and spends nothing, so it runs before the question: a profile with no
	// login is refused before the yes is asked for (iss-2612071554438056). nil asks
	// nothing; static asks again after the yes.
	login func(ctx context.Context, p runner.Profile) error
}

// driveWalls is the one precondition the wall checks enter through
// (runner/wall.go). The settings are written at each start, so a new binary
// re-wires them, and a file a person edited is replaced and said.
var driveWalls = driveWallChecks{
	static: func(ctx context.Context, p runner.Profile) ([]string, error) {
		bin := runner.SelfBinary()
		replaced, err := runner.WriteWallSettings(p, bin)
		if err != nil {
			return nil, err
		}
		var lines []string
		if replaced {
			lines = append(lines, "the profile directory's settings were edited, and were replaced with abcd's: a drive's agents hold abcd's settings and nothing else")
		}
		moved, err := runner.SetAsideSyncedSkills(p)
		if moved != "" {
			lines = append(lines, "the harness had synced the account's skills into the profile directory, where every launch would load them; abcd moved them to "+
				moved+" and closed the skills folder so the harness cannot sync them back")
		}
		if err != nil {
			return lines, err
		}
		if note := runner.StageCachesNote(p); note != "" {
			lines = append(lines, note)
		}
		if err := runner.CheckWallSettings(p, bin); err != nil {
			return lines, err
		}
		return lines, runner.CheckLogin(ctx, p)
	},
	live: func(ctx context.Context, p runner.Profile) error {
		return runner.ProveWall(ctx, p, runner.SelfBinary())
	},
	settings: func(p runner.Profile) error { return runner.CheckWallSettings(p, runner.SelfBinary()) },
	binaries: runner.CheckPinnedBinaries,
	login:    runner.CheckLogin,
}

// driveLoginBefore refuses, before the question, a profile the harness answers has
// no login. Only that answer refuses here: a harness that does not answer says
// nothing of the login, and the checks after the yes judge it as before.
func driveLoginBefore(ctx context.Context, p runner.Profile) error {
	if driveWalls.login == nil {
		return nil
	}
	err := driveWalls.login(ctx, p)
	// Nothing was asked: the launch point would not start the harness.
	var fl *runner.Failure
	if errors.As(err, &fl) && fl.Reason == runner.ReasonFenced {
		return driveFenceRefusal(false, fl.Detail)
	}
	var none *runner.NoVerdictError
	var we *runner.WallError
	if err == nil || errors.As(err, &none) || !errors.As(err, &we) || we.Wall != runner.WallLogin {
		return nil
	}
	return driveRefusal("%s", err.Error())
}

// driveLockRel is the lock one drive holds on a checkout from its yes to its end,
// and driveLockWait how long a second drive tries for it.
const (
	driveLockRel  = ".abcd/.work.local/run/drive.lock"
	driveLockWait = 2 * time.Second
)

// driveTerminal is loop.RunTerminal, a seam the tests replace.
var driveTerminal = loop.RunTerminal

// driveLogFrame is the frame the drive's log is written in: plain lines, as
// for a pipe, with text past ASCII kept, since the log is no terminal.
var driveLogFrame = drivescreen.Frame{Look: drivescreen.LookPlain, UTF8: true}

// driveEligible is the count of issues the drain counts eligible, as its next
// move would plan them from origin's default branch as last fetched
// (loop.DrainDryRun, which fetches and writes nothing); the header after the
// yes names it. A seam the tests replace.
var driveEligible = func(repoRoot string, now time.Time) (int, error) {
	pv, err := loop.DrainDryRun(repoRoot, now)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, v := range pv.Dispositions {
		if v.Outcome == capture.DrainEligible {
			n++
		}
	}
	return n, nil
}

// driveLanesElsewhere is loop.LanesOnAnotherProfile, a seam the tests replace.
var driveLanesElsewhere = loop.LanesOnAnotherProfile

// driveProofWait are the clock and the sleep a wait at the live proof runs on, nil
// for the real ones: seams the tests replace.
var driveProofWait struct {
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration)
}

// driveSelfName names the running binary, a variable so a test can say what it reads.
var driveSelfName = runner.SelfBinary

// drivePreflightProgram is what a lane's preflight starts; a variable so a test
// can read the environment it is given.
var drivePreflightProgram = func() (string, []string, error) {
	self := driveSelfName()
	if self == "" {
		return "", nil, errors.New("abcd cannot name its own binary")
	}
	return self, []string{"implement", "load", "--wait", "--", "make", "preflight"}, nil
}

// drivePreflightBound is how much running is counted against a lane's preflight
// once its load gate has let it through, its waits for a turn left out
// (preflightClock). A variable so a test can shorten it.
var drivePreflightBound = landing.PreflightAdmittedBound

// drivePreflightWaitDelay bounds the wait for a preflight's output once the
// preflight has exited or been killed, for a process that left its group and
// still holds it (exec.Cmd.WaitDelay). A variable so a test can shorten it.
var drivePreflightWaitDelay = 10 * time.Second

// driveOriginGit runs a lane preflight's ask of origin, the networked git the
// loop's asks of origin run through; a variable so a test can say what origin
// answers.
var driveOriginGit landing.GitFunc = gitutil.Net

// recordsOnlyBaseEnv names, for scripts/records-only.sh, the commit a lane's
// preflight takes its merge base with: the tip origin reports for its default
// branch, read by the drive itself.
const recordsOnlyBaseEnv = "ABCD_RECORDS_ONLY_BASE"

// recordsOnlyUnverified is what the drive passes in recordsOnlyBaseEnv when it
// could not read origin's tip: not a commit id, so the preflight takes its full
// rule rather than a local remote-tracking ref.
const recordsOnlyUnverified = "unverified"

// originDefaultTip is the commit origin's default branch is at, as origin
// reports it to `git ls-remote --symref origin HEAD` run in repoRoot, the
// drive's own checkout, or
// recordsOnlyUnverified when the ask fails, or its answer names no branch as
// origin's HEAD (a detached HEAD) or no full commit id as its tip. The answer
// is read as the facilitator mode's read of the same ask reads it
// (landing.readFetchedFacilitator).
//
// The ask goes through gitutil.Net, which in a drive first compares what the
// drive holds, origin's identity and every URL rewrite among it, with what the
// repository's settings say now (gitutil.SetBeforeHookedGitAt, set by the
// drive's terminal to its heldBeforeGitIn): a lane that pointed origin
// elsewhere has the ask refused, and the preflight is passed
// recordsOnlyUnverified. The ask runs in the drive's own checkout rather than
// in the preflight's: every scope of settings git reads there is one the
// comparison reads, while a linked checkout's own worktree scope
// (config.worktree, where extensions.worktreeConfig is on) is one it does not.
func originDefaultTip(repoRoot string) string {
	out, err := driveOriginGit(repoRoot, "ls-remote", "--symref", landing.Remote, "HEAD")
	if err != nil {
		return recordsOnlyUnverified
	}
	branch, tip := "", ""
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimRight(l, "\r")
		if rest, ok := strings.CutPrefix(l, "ref: "); ok {
			if target, name, ok := strings.Cut(rest, "\t"); ok && name == "HEAD" {
				branch, _ = strings.CutPrefix(target, "refs/heads/")
				if branch == target {
					branch = ""
				}
			}
		} else if sha, name, ok := strings.Cut(l, "\t"); ok && name == "HEAD" {
			tip = sha
		}
	}
	if branch == "" || branch == "HEAD" || !gitutil.IsFullSHA(tip) {
		return recordsOnlyUnverified
	}
	return tip
}

// hooksPathRemedy is what a person does about a hooks path that cannot be
// read, which holds a lane's landing (driveGateCheck) and passes over every
// issue (drivePassOver).
const hooksPathRemedy = "look at what git answers for the setting with `git config --show-scope --show-origin --get-all core.hooksPath` in the repository, settle the value it names (a path git cannot expand, such as one under a home that does not exist, cannot be read), then start the drive again"

// maxLaneChangeList is the most the gate check reads of a lane's change list,
// one name after another; a longer list is not read whole, and holds the
// landing as one that could not be read.
const maxLaneChangeList = 16 << 20

// driveGateCheck says whether a lane's landing may go on: not over a lane that
// changes what judges it, which a person's own session handles, and not when what
// the lane changed cannot be read. What the lane changed is read from the
// repository at repoRoot, from base to head, the commit its landing lands, and
// never from what the lane's worktree has checked out, which anything run there
// can move. It is read as stored, so no replace ref or graft stands another
// commit or tree in for either end: the landing pushes the stored head, and the
// change judged is the one it pushes. The hooks path is placed both in the lane's
// worktree and in the checkout at repoRoot, since a value that names a directory
// inside that checkout is where git runs hooks from whichever worktree it runs
// in, and the lane's change reaches it there once landed; each place is the same
// path relative to its tree, so it is read against the lane's change list as it
// stands.
func driveGateCheck(repoRoot string) func(worktree, base, head string) error {
	return func(worktree, base, head string) error {
		if !gitutil.IsFullSHA(base) || !gitutil.IsFullSHA(head) {
			return &loop.PreflightRefused{Reason: "the lane records no base and head to read what it changed, so its landing does not go on"}
		}
		out, err := gitutil.RunCappedAsStored(repoRoot, maxLaneChangeList, "diff", "--name-only", "-z", "--no-renames", base, head, "--")
		if err != nil {
			return &loop.PreflightRefused{Reason: "what the lane changed could not be read, so its landing does not go on"}
		}
		var hooks []string
		for _, dir := range []string{worktree, repoRoot} {
			h, err := loop.DriveHooksPaths(dir)
			if err != nil {
				return &loop.PreflightRefused{Reason: "the hooks path the lane's repository configures could not be read, so its landing does not go on: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; " + hooksPathRemedy}
			}
			hooks = append(hooks, h...)
		}
		for _, path := range strings.Split(out, "\x00") {
			if loop.DriveGate(path, hooks...) {
				return &loop.PreflightRefused{Reason: "the lane changes " + strconv.Quote(termsafe.Sanitize(path)) + ", a gate file, so it needs a person's own session and its landing does not go on: review the branch there"}
			}
		}
		return nil
	}
}

// drivePassOver says why an issue is passed over rather than opened: its own path
// is one of the gates, so a lane on it could only be handed back.
//
// A hooks path that cannot be read passes over every issue, saying so: which
// paths are gates cannot then be told.
func drivePassOver(repoRoot string) func(id, foundAt string) string {
	hooks, err := loop.DriveHooksPaths(repoRoot)
	if err != nil {
		why := "the hooks path the repository configures could not be read, so whether its path is a gate cannot be told: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; " + hooksPathRemedy
		return func(string, string) string { return why }
	}
	return func(_, foundAt string) string {
		path, ok := capture.FoundAtPath(foundAt)
		if !ok {
			path, _, _ = strings.Cut(foundAt, ":")
		}
		if !loop.DriveGate(path, hooks...) {
			return ""
		}
		return "it needs a person's own session, since it changes a gate file: " + strconv.Quote(termsafe.Sanitize(path))
	}
}

// driveFlags are what `abcd drain --drive` was given.
type driveFlags struct {
	yes bool
	// unchecked is why the start could not check for a preflight target, "" where
	// it saw the word or did not ask (driveLandGate).
	unchecked string
	// tools is the reading of the programs the preflight runs, taken once as the
	// drive begins in this process and held to before each preflight and each
	// re-execution (driveTools).
	tools *driveTools
	// maxLanes is --max, the drive's own cap on the lanes it opens across the
	// drains it works; zero for none, when only its end time ends it.
	maxLanes int
	// opened and drainNumber are the hidden --opened and --drain-number a
	// drive's own re-execution passes, so its count and its drain's number go
	// on (seriesGiven says either was given, which only a resuming start may).
	opened, drainNumber int
	seriesGiven         bool
	// counts is the hidden --drive-counts as given (countsGiven says it was,
	// which only a resuming start may), and carried what it reads.
	counts      string
	countsGiven bool
	carried     loop.DrainCounts
	// reviewSet is the hidden --drive-review-set as given (reviewSetGiven says it
	// was, which only a resuming start may), and heldReview the set it reads: the one
	// the drive's question showed, which each run is compared with (loop.reviewDrift).
	reviewSet      string
	reviewSetGiven bool
	heldReview     *loop.ReviewSet
	takeOver       bool
	// profile is the --profile name, "" for none given.
	profile string
	skips   drainSkips
	// pace, subAgents and fixRounds are the flags as given, nil for one not.
	pace, subAgents, fixRounds *string
	// until is the run's bound: the --until given, or on a start the person typed
	// with none, the default end its consent fixed (drive_bound.go). Only a
	// resuming start given none has a zero one, and reads no default.
	until time.Time
	// plan is the full plan the consent showed, which heads the drive's log; nil on a
	// resuming start, which asks nothing.
	plan *drivescreen.Plan
	// head is what the start-up found before the board is drawn (the drain's
	// history, the login check, the command that carries the drive on), which
	// the board's start-up steps and its title name.
	head drivescreen.BoardHead
	// log is the drive's one log in this process, which runDrive holds and closes.
	log *driveLogHolder
	// noSelfUpdate is --no-self-update.
	noSelfUpdate bool
	// look is --accessible: how the drive draws.
	look drivescreen.Look
	// afterUpdate is the hidden --after-update <from>=<to> a drive's own re-execution
	// passes, "" for none; refused the hidden --update-refused tags.
	afterUpdate string
	refused     []string
	// self is the running file, read once at the start.
	self update.SelfTarget
	// reached is set once the loop has made a move, and lanes beside it, read by
	// the signal handling, which runs beside the loop.
	reached *bool
	lanes   *atomic.Bool
	// step is the step in hand before the first move, which a stop now names
	// while the drive finishes it, read by the signal handling too.
	step *driveStep
	// said is set once a resuming drive has said what it resumes from; a failed start
	// tried again does not say it twice.
	said *bool
	// stopped is set once a stop was asked for during a resuming start, which outlives a
	// try that fails.
	stopped *bool
	// began is what a resuming process began on beside the installed file, which each
	// attempt after a failed one is held to before it pins anything.
	began runner.StartPins
	// startedOn is the installed file's digest as this resuming process began, and retried
	// says this is an attempt after a failed one.
	startedOn string
	retried   bool
}

// parseDriveUntil reads --until: an RFC 3339 instant, or a date, read as the end of
// that day on this machine's clock. "" is none given: a start the person typed then
// takes the default end before its consent (driveFixEnd), and a resuming start reads
// no default. A refusal never repeats the value given.
func parseDriveUntil(given string, now time.Time) (time.Time, error) {
	if given == "" {
		return time.Time{}, nil
	}
	at, err := time.Parse(time.RFC3339, given)
	if err != nil {
		day, derr := time.ParseInLocation(time.DateOnly, given, time.Local)
		if derr != nil {
			return time.Time{}, driveRefusal("--until is not a date (YYYY-MM-DD) or an RFC 3339 instant (the value given is not repeated here)")
		}
		at = time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 0, time.Local)
	}
	if !at.After(now) {
		return time.Time{}, driveRefusal("--until names a time already past, so the run would end before its first move")
	}
	return at, nil
}

// driveRefusal is a precondition's refusal, naming that nothing was started.
func driveRefusal(format string, args ...any) error {
	return &exitError{Code: 2, Msg: "abcd drain --drive: " + termsafe.Sanitize(fsutil.RedactHome(fmt.Sprintf(format, args...))) + " (nothing started, nothing reserved)"}
}

// driveFenceRefusal is a start the fence refused, a refusal of its own kind
// (exitError.fence). resumed is a drive that started itself again, whose run
// had begun before.
func driveFenceRefusal(resumed bool, why string) error {
	what := " (nothing started, nothing reserved)"
	if resumed {
		what = " (the drive ends here: it starts no further agent, and no older abcd is put back)"
	}
	return &exitError{Code: 2, fence: true, Msg: "abcd drain --drive: " + termsafe.Sanitize(fsutil.RedactHome(why)) + what}
}

// drivePreconditions refuses what a drive cannot start on, in the order the
// person can act on it, and answers the configuration and the profile.
func drivePreconditions(ctx context.Context, cmd *cobra.Command, repoRoot string, roots layered.Roots, f driveFlags) (*runner.Config, runner.Profile, error) {
	var p runner.Profile
	for _, k := range driveSessionMarkers {
		if os.Getenv(k) != "" {
			return nil, p, driveRefusal("%s is set, so this is an agent's own session; a drive starts only from a command the person types in a plain terminal", k)
		}
	}
	if held := runner.HeldCredentials(); len(held) > 0 {
		return nil, p, driveRefusal("%s is set in the environment, and a drive runs on a subscription alone until %s covers how a key reaches the harness and what it may spend; unset it",
			strings.Join(held, ", "), runner.BudgetIntent)
	}
	cfg, err := loadRunners(cmd, roots)
	if err != nil {
		if f.resuming() {
			// The release loaded the configuration before it was taken
			// (drivesRunners), so this is taken for a setting's fault: it ends as
			// the fence's refusal does and no older abcd is put back.
			return nil, p, driveFenceRefusal(true, err.Error())
		}
		return nil, p, driveRefusal("%s", err.Error())
	}
	if _, ok := cfg.Runner(runner.Claude); !ok {
		return nil, p, driveRefusal("the claude runner is not enabled on this machine; set runner.claude in %s", layered.Config.MachineOrigin())
	}
	if err := runner.AdmitClaude(repoRoot); err != nil {
		return nil, p, driveRefusal("%s", err.Error())
	}
	if cfg.JudgeOnOpenCode() {
		return nil, p, driveRefusal("the drain's judge is routed to opencode, which cannot be held to the judge's tools; route roles.%s.runner to claude, or remove it", loop.RoleDrainJudge)
	}
	if pinned := cfg.PinnedToHost(driveRoles); len(pinned) > 0 {
		return nil, p, driveRefusal("%s pinned to the host, which has nowhere to run with no host session; remove the pin", strings.Join(pinned, ", "))
	}
	// Before the profile is read, its login asked and the question put; every
	// role of a drive runs on a runner. --yes and a drive that started itself
	// again install nothing. Each process says anew what holds for the fence,
	// since the switch may have changed since the drive started.
	cfg, no := fenceRun(cmd, cfg, fenceAsk{prefix: "abcd drain --drive", repo: repoRoot, noOffer: f.yes || f.resuming(), checks: true, tests: true, walled: true})
	if no != nil {
		return nil, p, driveFenceRefusal(f.resuming(), no.reason+"; "+no.remedy)
	}
	if p, err = runner.DriveProfile(roots.Home, f.profile); err != nil {
		return nil, p, driveRefusal("%s", err.Error())
	}
	p = cfg.FenceProfile(p.ForCheckout(repoRoot))
	p.Ledger = cfg.Ledger()
	// Every reviewer the review set names must be one a route here can launch,
	// asked of the walled configuration the drive's lanes launch on, never the
	// unwalled one read above; one that cannot would wait at review for ever
	// (iss-2611080057001367).
	walled, err := driveWalled(cfg, p, roots)
	if err != nil {
		return nil, p, driveRefusal("%s", err.Error())
	}
	if err := loop.CheckReviewersLaunch(loop.Options{Roots: &roots, Runners: walled}, repoRoot); err != nil {
		return nil, p, driveRefusal("%s", err.Error())
	}
	return cfg, p, nil
}

// driveWalled is cfg for this drive: every role on the claude harness on p
// (runner.Config.Walled), holding the routes the machine's class map resolves
// as the only ones the launch takes by name (iss-2611080057001367).
func driveWalled(cfg *runner.Config, p runner.Profile, roots layered.Roots) (*runner.Config, error) {
	routes, err := loop.ClassRoutes(roots)
	if err != nil {
		return nil, err
	}
	return cfg.Walled(p).WithClassRoutes(routes), nil
}

// driveHoldsToProfile refuses a drive that would go on with a lane on another profile
// than the one it started on, which is another subscription: before the question, so
// nothing is spent or reserved. The loop holds to the same rule for a lane that comes
// back later (drive_profile.go). A state that cannot be read is the first move's to
// refuse, in its own words.
func driveHoldsToProfile(repoRoot, profile string) error {
	lanes, err := driveLanesElsewhere(repoRoot, profile)
	if err != nil || len(lanes) == 0 {
		return nil
	}
	return driveRefusal("%s", loop.OnAnotherProfile(lanes[0], profile))
}

// driveBeforeStage is the check before each stage: the walls, and where the file the run
// proved is gone, a new file held to the run's signing team and the one proof of it. A limit,
// a launch with no verdict, or a file that has gone for now waits as the first proof's does,
// renewing what the run holds, with the walls beside the harness checked at each turn; that
// wait's own end is what the run ends on, and a wall that fails in it is the reason given. A
// file that goes after this check is the launch's own full check to refuse, which starts
// nothing, and the next turn finds the proof owed.
func driveBeforeStage(sig *driveSignals, repoRoot string, p runner.Profile, o loop.Options, until time.Time, say func(string)) func() error {
	return func() error {
		bin := runner.SelfBinary()
		if runner.HarnessOwed(p) {
			line, err := runner.ReproveHarness(sig.ctx, p, bin)
			var limit *runner.LimitError
			var none *runner.NoVerdictError
			if sig.ctx.Err() == nil && (errors.As(err, &limit) || errors.As(err, &none)) {
				o.Now = driveProofWait.now
				var wall error
				ended, werr := loop.WaitOutProof(sig.ctx, repoRoot, loop.TerminalOptions{Options: o, Until: until, Stop: sig.stop, Say: say, Sleep: driveProofWait.sleep,
					BeforeStage: func() error {
						if wall = runner.CheckWallSettingsBesideHarness(p, bin); wall != nil {
							return &loop.WallEnded{Ended: loop.TerminalWall}
						}
						return nil
					}},
					err, func(ctx context.Context) error {
						var perr error
						line, perr = runner.ReproveHarness(ctx, p, bin)
						return perr
					})
				if wall != nil {
					return wall
				}
				if ended != "" {
					return &loop.WallEnded{Ended: ended}
				}
				err = werr
			}
			if sig.ctx.Err() != nil {
				return &loop.WallEnded{Ended: loop.TerminalKilled}
			}
			if err != nil {
				return err
			}
			if line != "" {
				say(line)
			}
		}
		return runner.CheckWallSettingsBesideHarness(p, bin)
	}
}

// driveConsent shows what the drive will do and asks; --yes is the scripted
// answer, and with no terminal nothing else answers. The start is six short
// lines and the question (drivescreen.StartLines), and `?` shows the full
// plan, wrapped to the window, and asks again (itd-2611141610192096 criterion
// 1). b is the end the start fixed, note why no repository figure for it was
// read ("" when one was), and holds the full plan's holds line. It returns
// the full plan for the head of the drive's log, whichever way the drive was
// started.
func driveConsent(starting context.Context, cmd *cobra.Command, w io.Writer, f driveFlags, runs int, review loop.ReviewSet, p runner.Profile, b driveBound, note, holds, found string, drain loop.DrainProgress) (bool, *drivescreen.Plan, error) {
	if !f.yes && !connectIsTerminal(cmd.InOrStdin()) {
		return false, nil, driveRefusal("there is no terminal to ask at; `abcd drain --drive --yes` is the scripted yes")
	}
	gates := "a change to the Makefile, scripts/ or the hooks is not a drive's: it needs a person's own session; every lane lands through `make preflight`, which must write a receipt"
	if f.unchecked != "" {
		gates += "; the target could not be checked: " + f.unchecked
	}
	rows := []drivescreen.Row{
		{Label: "cap", Text: driveCapLine(f.maxLanes, drain)},
		{Label: "estimate", Text: driveEstimateLine(f.maxLanes, runs)},
		{Label: "bound", Text: "ends " + b.endsPlanLine() + "; a time, not a limit on what it spends"},
		{Label: "drain", Text: strings.TrimPrefix(found, "drain: ")},
	}
	if note != "" {
		rows = append(rows, drivescreen.Row{Label: "default", Text: note})
	}
	name := termsafe.Sanitize(p.Name())
	rows = append(rows,
		drivescreen.Row{Label: "restart", Text: b.restartLine(f.profile, f.maxLanes)},
		drivescreen.Row{Label: "holds", Text: holds},
		// The pair each review runs, with each class's model and effort, so what
		// a review round costs is one key away before the yes, and in the log
		// (itd-2611101419006280; itd-2611141610192096 decision 4).
		drivescreen.Row{Label: "review", Text: termsafe.Sanitize(review.Pair())},
		drivescreen.Row{Label: "runner", Text: "claude"},
		drivescreen.Row{Label: "route", Text: "the subscription logged in there, on the separate login " + abcdhome.Display("profiles", name)},
		// abcd does not read whether credits are in use. The start's last row says
		// before the yes that they may be billed, and this row says the rest
		// (iss-2612240537541421).
		drivescreen.Row{Label: driveCreditsLabel, Text: driveCreditsText},
		drivescreen.Row{Label: "profile", Text: name + ", a separate login and settings on this one account; a stage's shell reads what this account can"},
		drivescreen.Row{Label: "gates", Text: gates},
		drivescreen.Row{Label: "first", Text: "one short live launch checks the tools, the guard and the shell, on the same subscription"},
		// What a change to the machine's configuration reaches during the drive
		// (iss-2611110527425474): the runner settings, the provider blocks and the
		// denylist are read once, before this text; the class map and the review
		// set are read again as each run starts.
		drivescreen.Row{Label: "settings", Text: "this machine's runner settings, provider blocks and denylist are read now and hold until the drive ends; the class map and the review set are read again as each run starts"},
		drivescreen.Row{Label: "updates", Text: "a harness update during the run carries on only where the new file has the same signing team and passes one more such launch; elsewhere the run stops"},
		drivescreen.Row{Label: "releases", Text: fsutil.RedactHome(driveReleaseLine(f))})
	if !f.noSelfUpdate && f.self.Refusal == nil {
		rows = append(rows, drivescreen.Row{Label: "others", Text: "any other drive on this profile ends when this one moves to a new release, whatever flags it has"})
	}
	// What an interrupt and the keys do, in both cases, so the plan and the
	// log say it whichever way the drive reads its terminal.
	rows = append(rows, drivescreen.Row{Label: drivescreen.StopPlanLabel, Text: drivescreen.StopPlanText},
		// The start's own keys, n among them, which its key line leaves off.
		drivescreen.Row{Label: "keys", Text: "where the start reads keys, y starts, ESC or n cancels and ? shows this plan; where the answer is typed, y starts, ? shows this plan and anything else cancels"})
	roles := make([]string, 0, len(review.Roles))
	for _, r := range review.Roles {
		roles = append(roles, r.Role)
	}
	plan := drivescreen.Plan{Cap: f.maxLanes, Runs: runs, End: b.end.In(time.Local), EndSource: b.sourceWord(),
		Runner: "claude", Profile: name, Reviewers: roles, Version: driveVersion(), Rows: rows}
	full := &plan
	frame := driveFrame(w, cmd.InOrStdin(), f.look)
	// At a terminal the plan is a painted tree and the question one line of
	// keys under it, read a key at a time; elsewhere both are plain lines and
	// the answer is typed.
	screen := !frame.Plain()
	for _, l := range drivescreen.StartLines(plan, frame) {
		fmt.Fprintln(w, frame.Print(l))
	}
	if f.yes {
		return true, full, nil
	}
	if screen {
		fmt.Fprintln(w)
		if yes, asked := driveAskKeys(starting, w, cmd.InOrStdin(), cmd.ErrOrStderr(), frame, plan); asked {
			return yes, full, nil
		}
	}
	// One reader serves every answer; at a terminal each is a line typed at the
	// question, never ahead of it (ask.Lines). The question is an answer loop,
	// so no key mode stands while it asks (driveAnswering).
	in := ask.NewLines(cmd.InOrStdin())
	yes := false
	err := driveAnswering(func() error {
		for {
			line, err := in.Ask(w, "  "+drivescreen.Question+" ")
			if err != nil && !errors.Is(err, io.EOF) {
				return err
			}
			switch a := strings.ToLower(line); a {
			case "?":
				for _, l := range drivescreen.PlanLines(plan, frame) {
					fmt.Fprintln(w, l)
				}
				if screen {
					fmt.Fprintln(w)
				}
				if err != nil {
					// The input ended on the `?`: nothing more answers.
					return nil
				}
			case "y", "yes":
				yes = true
				return nil
			default:
				return nil
			}
		}
	})
	if err != nil {
		return false, nil, err
	}
	return yes, full, nil
}

// driveKeysLineGone, written with the cursor under the start's key line,
// goes back up to it and deletes it, so the plan stays and the keys go.
const driveKeysLineGone = "\x1b[1A\r\x1b[1M"

// driveAskKeys asks the start's question a key at a time, where key mode can
// be entered on in: the key line (drivescreen.LaunchKeys) under the plan, ESC
// or n cancels, y starts, ? shows the full plan and the keys again under it,
// and any other key does nothing, nor do keys that came together (a paste).
// What the terminal held unread as key mode began is discarded, and a key
// answers under the rule every approval has (ask.KeyGate), so a key typed
// ahead never does; where the input cannot be discarded the start is declined
// and a line says so. An end of starting (the first interrupt or
// termination) cancels, with the key line gone and the terminal restored.
// It reports asked false, having drawn nothing, where key mode cannot be
// entered: the typed question asks then. Key mode ends before it returns, and
// the board's own key session enters it again; the reader of the terminal it
// started is the one the board takes (sharedDriveAnswers).
func driveAskKeys(starting context.Context, w io.Writer, in io.Reader, errOut io.Writer, frame drivescreen.Frame, plan drivescreen.Plan) (yes, asked bool) {
	t := &driveTerm{in: in, tell: driveTermLine(errOut, nil)}
	if !t.enter() {
		return false, false
	}
	defer t.restore()
	if err := driveFlushInput(in); err != nil {
		fmt.Fprintln(errOut, "abcd drain --drive: the terminal's waiting input could not be cleared, so the drive does not start: "+wholeField(summaryFrame(errOut, false), err.Error()))
		return false, true
	}
	a := sharedDriveAnswers(driveAnswerInput(in))
	reads := make(chan []byte, 16)
	a.onKeys(func(b []byte) {
		select {
		case reads <- b:
		default:
		}
	})
	defer a.onKeys(nil)
	keys := drivekeys.NewReader(ask.NewKeyStream())
	fmt.Fprintln(w, frame.Print(drivescreen.LaunchKeys(frame)))
	// What was typed before the key line last appeared can still reach the
	// reader, at once: the gate admits no key that soon.
	var gate ask.KeyGate
	gate.Open()
	// answer is what one read of keys came to: a decision, or none.
	answer := func(r drivekeys.Read) (decided, start bool) {
		if r.Unclean || r.Several {
			return false, false
		}
		for _, name := range r.Keys {
			key := ask.Key{Kind: ask.KeyRune}
			if name == "ESC" {
				key.Kind = ask.KeyEscape
			}
			if !gate.Admits(key) {
				continue
			}
			switch name {
			case "y":
				return true, true
			case "ESC", "n":
				return true, false
			case "?":
				fmt.Fprint(w, driveKeysLineGone)
				for _, l := range drivescreen.PlanLines(plan, frame) {
					fmt.Fprintln(w, l)
				}
				fmt.Fprintln(w)
				fmt.Fprintln(w, frame.Print(drivescreen.LaunchKeys(frame)))
				gate.Open()
				return false, false
			}
		}
		return false, false
	}
	for {
		var expire <-chan time.Time
		var timer *time.Timer
		if at, ok := keys.Deadline(); ok {
			timer = time.NewTimer(max(time.Until(at), time.Millisecond))
			expire = timer.C
		}
		var got []drivekeys.Read
		ended := false
		select {
		case b := <-reads:
			r := keys.Feed(b, time.Now())
			if r.Overdue != nil {
				got = append(got, *r.Overdue)
			}
			got = append(got, r)
		case <-expire:
			got = append(got, keys.Expire(time.Now()))
		case <-a.done:
			// The input ended with no answer: a no.
			ended = true
		case <-starting.Done():
			// An interrupt or a termination at the question: a no, and
			// the terminal restored before anything else is said.
			ended = true
		}
		if timer != nil {
			timer.Stop()
		}
		if ended {
			fmt.Fprint(w, driveKeysLineGone)
			return false, true
		}
		for _, r := range got {
			if decided, start := answer(r); decided {
				fmt.Fprint(w, driveKeysLineGone)
				return start, true
			}
		}
	}
}

// driveCapLine is the full plan's `cap` line after its label: the drive's own
// cap across the drains it works, or none, when only its end time ends it, and
// the cap of the drain in progress where it has one. That cap holds: the drive
// gives a drain in progress no cap of its own, so the drain stops at its cap and
// the drive begins the next drain itself (iss-2612071552396111).
func driveCapLine(maxLanes int, drain loop.DrainProgress) string {
	line := "none: the drive opens lanes until its end time, beginning each next drain itself"
	if maxLanes > 0 {
		line = fmt.Sprintf("%d lane(s) in all, across the drains this drive works (--max)", maxLanes)
	}
	if !drain.Live || drain.Max <= 0 {
		return line
	}
	held := fmt.Sprintf("the drain in progress keeps its cap of %d lanes, %d of them left", drain.Max, max(drain.Max-drain.Lanes, 0))
	if drain.Lanes >= drain.Max {
		held = fmt.Sprintf("the drain in progress has reached its cap of %d lanes, so it ends at the first move", drain.Max)
	}
	if maxLanes > 0 {
		return line + "; " + held + ", and the drive begins the next drain itself"
	}
	return "none of the drive's own: " + held + ", then the drive begins each next drain itself, with no cap, until its end time"
}

// driveEstimateLine is the full plan's `estimate` line after its label: the
// agent runs of the cap's lanes, or of one lane where the drive has no cap.
func driveEstimateLine(maxLanes, runs int) string {
	if maxLanes > 0 {
		return fmt.Sprintf("about %d agent run(s) if nothing fails; retries through failures and short probes of a limit add to it", runs)
	}
	return fmt.Sprintf("about %d agent run(s) a lane if nothing fails, for each lane it opens until its end time; retries through failures and short probes of a limit add to it", runs)
}

// driveFixEnd is the end a start the person typed runs to, fixed once, before the
// consent: the --until given, which wins and is held to no default, or the
// default days from now (loop.ResolveDriveDays), with the note saying why no
// repository figure was read where none was.
func driveFixEnd(starting context.Context, repoRoot string, roots layered.Roots, until time.Time) (driveBound, string, error) {
	if !until.IsZero() {
		return driveBoundUntil(until), "", nil
	}
	days, note, err := driveResolveDays(starting, repoRoot, roots)
	if err != nil {
		return driveBound{}, "", err
	}
	return driveBoundFromDays(time.Now(), days), note, nil
}

// driveResolveDays reads the default length, a seam the tests stand a signal in with.
// The read asks origin and may take a while: starting is the start's own context, which
// a first interrupt ends, and the start reads it as soon as the read returns.
var driveResolveDays = func(_ context.Context, repoRoot string, roots layered.Roots) (loop.PaceValue, string, error) {
	return loop.ResolveDriveDays(repoRoot, roots)
}

// driveClock is what the end's way on is judged against, a seam the tests move.
var driveClock = time.Now

// drivePinBuild pins the dogfood build a drive runs from (dogfood.Pin), a seam the
// tests watch.
var drivePinBuild = dogfood.Pin

// driveRunFromCopy runs the drive from a copy of its binary in the account's
// copy folder under home (runner.RunFromCopy), answering what ends its hold
// as the drive ends. A seam: the tests stand a no-op in, so each drive a test
// starts does not copy the test binary, and the test of the copy itself puts
// it back.
var driveRunFromCopy = func(home string) (release func(), err error) {
	_, release, err = runner.RunFromCopy(home)
	return release, err
}

// writeDrivePlan writes the plan the consent showed at the head of a log the start
// opens, each line stamped, so a drive nobody watched start says what its yes covered.
func writeDrivePlan(log io.Writer, plan *drivescreen.Plan) {
	if plan == nil {
		return
	}
	stamp := time.Now().UTC().Format(time.RFC3339)
	for _, l := range drivescreen.PlanLines(*plan, driveLogFrame) {
		fmt.Fprintln(log, stamp+" "+l)
	}
}

// errAnotherDrive is what a drive that lost the checkout's lock ends on. Holding it is
// no fault of a release, so a re-executed start does not go back over it.
var errAnotherDrive = &exitError{Code: 3, Msg: "abcd drain --drive: another drive holds this checkout; nothing started, nothing reserved"}

// runDrive is the verb, and what a re-executed drive does when it cannot go on: a failed
// start is tried again on a short schedule, since a passing failure is no verdict on the
// release; one that repeats before its first move goes back to the kept copy, and past
// that move names the copy.
func runDrive(cmd *cobra.Command, asJSON bool, repoRoot string, f driveFlags) error {
	// A drive started from a dogfood build pins it, so the build of a newer
	// reviewed tip never prunes it from under the drive, whose wall would then
	// stop at the next stage on abcd's binary gone (iss-2612091906228672). A
	// re-execution keeps the process, whose next start pins the new binary.
	unpin, pinNote := drivePinBuild(dogfoodHome(), runner.SelfBinary(), os.Getpid())
	defer unpin()
	if pinNote != "" {
		fmt.Fprintln(cmd.ErrOrStderr(), wholeField(summaryFrame(cmd.ErrOrStderr(), false), fsutil.RedactHome(pinNote)))
	}
	// Every stage, hook and abcd call the drive makes runs from a private,
	// read-only copy of the binary it started from, which is the one the drive
	// pins, so a relink of a source checkout's shared build or an update of the
	// installed file changes nothing the drive runs (iss-2612111459330396). It is
	// made before anything names the running binary: the runner's approver is
	// named as the configuration is read.
	releaseCopy, copyErr := driveRunFromCopy(dogfoodHome())
	if copyErr != nil {
		return driveRefusal("%s", copyErr.Error())
	}
	defer releaseCopy()
	reached, said, stopped := false, false, false
	f.reached, f.said, f.stopped = &reached, &said, &stopped
	f.lanes = &atomic.Bool{}
	f.step = &driveStep{}
	f.log = &driveLogHolder{in: cmd.InOrStdin(), look: f.look}
	defer f.log.close()
	f.tools = &driveTools{}
	if f.resuming() {
		f.startedOn = driveFileDigest(f.self.Path)
		runner.PinPrograms(repoRoot, drivePrograms...)
		roots, _ := layered.RootsFor(repoRoot)
		f.began = runner.PinStart(roots.Home)
	}
	err := startGuarded(cmd, asJSON, repoRoot, f)
	if f.resuming() {
		for i, wait := range driveStartRetries {
			if err == nil || reached || stopped || !driveStartFailed(err) {
				break
			}
			if killed := driveWaitToStartAgain(cmd.ErrOrStderr(), repoRoot, f, err, wait, i); killed != nil {
				return killed
			}
			f.retried = true
			err = startGuarded(cmd, asJSON, repoRoot, f)
		}
	}
	if err != nil && stopped && !reached && driveStartFailed(err) {
		if !driveKeptOverStop(err) {
			return driveStoppedStarting()
		}
		// A refusal the loop kept over the stop (a fast-forward left part-way)
		// is said as the refusal it is; nothing goes back, since a stop was
		// asked, and going back is left to the person, where an update gave
		// the drive a release to go back to.
		if f.afterUpdate != "" {
			driveKeptNote(cmd.ErrOrStderr(), f)
		}
		return driveSayRefused(err)
	}
	if err == nil || f.afterUpdate == "" {
		return driveSayRefused(err)
	}
	switch failed := driveStartFailed(err); {
	case driveEndedOnWall(err), failed && reached:
		driveKeptNote(cmd.ErrOrStderr(), f)
		return err
	case !failed:
		return err
	}
	back := driveGoBack(cmd.ErrOrStderr(), repoRoot, f, err)
	if back == nil {
		return nil
	}
	// The kept copy did not take over, so the answer for this attempt is still owed.
	answer := driveSayRefused(err)
	if back == err {
		return answer
	}
	return back
}

// driveHeldRefusal is a failure on a resuming start before its first move: another attempt
// or the way back may follow, so what it says to its reader waits until none does.
type driveHeldRefusal struct {
	end error
	say func() error
	// kept is a refusal the loop keeps over a stop (loop.KeptOverStop).
	kept bool
}

func (e *driveHeldRefusal) Error() string { return e.end.Error() }

// driveFail says how the loop's err ended the run, unless a further attempt may yet answer
// for it; res is the run's result, when it got as far as having one.
func driveFail(cmd *cobra.Command, asJSON bool, f driveFlags, res *loop.TerminalResult, err error) error {
	say := func() error {
		if res != nil && res.Ended != "" {
			renderDriveEnd(cmd.ErrOrStderr(), *res)
		}
		return loopFail(cmd.OutOrStdout(), asJSON, "abcd drain", err)
	}
	if f.resuming() && !*f.reached {
		if end := loopFail(io.Discard, false, "abcd drain", err); driveStartFailed(end) {
			return &driveHeldRefusal{end: end, say: say, kept: loop.KeptOverStop(err)}
		}
	}
	return say()
}

// driveKeptOverStop reports whether err, held or not, is a refusal the loop
// keeps over a stop.
func driveKeptOverStop(err error) bool {
	var held *driveHeldRefusal
	if errors.As(err, &held) {
		return held.kept
	}
	return loop.KeptOverStop(err)
}

// driveSayRefused says what a held refusal held, once, when no attempt comes after it.
func driveSayRefused(err error) error {
	var held *driveHeldRefusal
	if errors.As(err, &held) {
		return held.say()
	}
	return err
}

// startGuarded is startDrive, with a panic before a resuming drive's first move read as
// a failed start, so it reaches the same tries and the same verified way back. Past that
// move, and on a start a person typed, a panic stays a panic.
func startGuarded(cmd *cobra.Command, asJSON bool, repoRoot string, f driveFlags) (err error) {
	defer func() {
		if !f.resuming() || *f.reached {
			return
		}
		if r := recover(); r != nil {
			err = fmt.Errorf("it panicked: %v", r)
		}
	}()
	return startDrive(cmd, asJSON, repoRoot, f)
}

// startDrive takes the checkout and starts the run. Before the yes a signal ends the
// start, with nothing started: a typed start reads it before its question, a resuming
// one at its yes; from the yes on it is a stop (drain_drive_signal.go).
func startDrive(cmd *cobra.Command, asJSON bool, repoRoot string, f driveFlags) error {
	ctx, stopAsking := drainSignalContext()
	defer stopAsking()
	roots, notes := layered.RootsFor(repoRoot)
	for _, n := range notes {
		fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
	}
	cfg, p, err := drivePreconditions(ctx, cmd, repoRoot, roots, f)
	if err != nil {
		return err
	}
	// Not asked of a drive that started itself again: a refusal there would read
	// as a release that cannot start, and put the older one back.
	if !f.resuming() {
		if f.unchecked, err = driveLandGate(ctx, repoRoot); err != nil {
			return err
		}
	}
	if err := fsutil.EnsureRealDirAll(repoRoot, filepath.ToSlash(filepath.Dir(driveLockRel)), 0o700); err != nil {
		return driveRefusal("%s", err.Error())
	}
	// One drive per checkout, from before it writes anything to its end: one
	// stopping after a hang-up must not release a claim under the next.
	err = fsutil.WithFileLock(filepath.Join(repoRoot, filepath.FromSlash(driveLockRel)), driveLockWait, func() error {
		return runDriveLocked(ctx, cmd, asJSON, repoRoot, roots, cfg, p, f, stopAsking)
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return anotherDriveError(repoRoot)
	}
	return err
}

// drivePrograms are the program names a drive fixes the meaning of.
var drivePrograms = []string{"git", "make", "gh", "claude"}

// driveAtYes is called in the window before the drive's own signal handling starts, a seam
// the tests stand a signal in with.
var driveAtYes = func(context.Context) {}

// runDriveLocked is the drive holding the checkout's drive lock, up to its yes.
func runDriveLocked(starting context.Context, cmd *cobra.Command, asJSON bool, repoRoot string, roots layered.Roots, cfg *runner.Config, p runner.Profile, f driveFlags, stopAsking func()) (tried error) {
	if f.resuming() {
		p.Began = &f.began
	}
	walled, err := driveWalled(cfg, p, roots)
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	// Each run's start reads the class map again, and what it reads joins the
	// routes the walled launch takes by name.
	o := loop.Options{Roots: &roots, Runners: walled, ClassMapRead: walled.AddClassRoutes, TakeOver: f.takeOver, Pace: f.pace,
		SubAgents: f.subAgents, FixRounds: f.fixRounds, Profile: p.Name()}
	// A re-executed drive asks no question, so the review set the first one showed comes
	// in its arguments, held before any run reads another (iss-2612092119094959).
	if f.resuming() && f.heldReview != nil {
		loop.HoldCarriedReviewSet(o, *f.heldReview)
	}
	if err := driveHoldsToProfile(repoRoot, p.Name()); err != nil {
		return err
	}
	// The drain the start finds, named with its age, so a stale one is seen
	// before it is driven: a drain in progress goes on, to its own cap if it
	// has one, and an ended one is followed by a new drain.
	read := time.Now()
	found, err := loop.DrainAgeLine(repoRoot, driveClock())
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	// After the yes the drain is said in short facts; the full line stays in the plan.
	short, err := loop.DrainShortLine(repoRoot, driveClock())
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	// The plan's cap line names the cap of the drain in progress, which holds.
	drain, err := loop.ReadDrainProgress(repoRoot)
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	f.head.History = drivescreen.Step{Done: true, Took: time.Since(read)}
	f.head.Lanes, f.head.Since, f.head.History.Note = driveHistory(drain)
	// With no cap of its own the drive opens lanes until its end time, so its
	// estimate is a lane's; with one it is the cap's.
	lanes := max(f.maxLanes, 1)
	// A re-executed drive asks nothing: the yes was given once, and covered this, and
	// it reads no default: its end is the one its arguments carry.
	if !f.resuming() {
		if err := driveLoginBefore(starting, p); err != nil {
			return err
		}
		b, note, err := driveFixEnd(starting, repoRoot, roots, f.until)
		if err != nil {
			return driveFail(cmd, asJSON, f, nil, err)
		}
		f.until = b.end
		// A ceiling no act here has asked origin for yet is said to be read at the first move.
		ceiling, layer, _ := claim.MaxLiveFor(repoRoot, claim.Options{})
		runs, err := loop.EstimateRuns(o, repoRoot, lanes)
		if err != nil {
			return driveFail(cmd, asJSON, f, nil, err)
		}
		review, err := loop.ReviewSetFor(o, repoRoot)
		if err != nil {
			return driveFail(cmd, asJSON, f, nil, err)
		}
		asked := cmd.OutOrStdout()
		if asJSON {
			asked = cmd.ErrOrStderr()
		}
		// A first interrupt during the reads above, the ask of origin for the default
		// among them, ends a start the person typed here, before its question: a read it
		// cut short falls back to the bundled days, and a scripted yes must not take that.
		if starting.Err() != nil {
			return &exitError{Code: driveKilledExit, Msg: driveLine + "interrupted before the question (nothing started, nothing reserved)"}
		}
		yes, plan, err := driveConsent(starting, cmd, asked, f, runs, review, p, b, note, driveHoldsLine(ceiling, layer), found, drain)
		if err != nil {
			return err
		}
		if !yes {
			fmt.Fprintln(asked, "abcd drain --drive: nothing started, nothing reserved")
			return nil
		}
		f.plan = plan
		if plan != nil {
			// The run's screen names each reviewer of the review on a row of its own.
			f.head.Reviewers = plan.Reviewers
		}
		// Every title line names the abcd that runs (iss-2612111525367881).
		f.head.Version = driveVersion()
		// Nothing starts a drive again after a reboot, a logout or a crash, so the one
		// command that carries it on to this end is said once, after the yes: where the
		// board is drawn it stands under the start-up's steps and in its help, and
		// elsewhere it is a line of its own, with the drain's history.
		if !driveDrawsBoard(asked, cmd.InOrStdin(), f.look) {
			fmt.Fprintln(asked, driveLine+"to carry on after a reboot, a logout or a crash, type "+loop.DriveResumeCommand(f.until, f.profile, f.maxLanes))
			fmt.Fprintln(asked, driveLine+short)
		}
	}
	f.head.Resume = loop.DriveResumeCommand(f.until, f.profile, f.maxLanes)
	driveAtYes(starting)
	// Ending the start's own handling ends its context too, so what it heard is read first.
	heard := starting.Err() != nil
	stopAsking()
	// What a program name means is fixed now, hooks the driver's git runs get only
	// what a stage carries, and only the push keeps the person's credentials.
	runner.PinPrograms(repoRoot, drivePrograms...)
	gitutil.SetHookedEnv(runner.HookedEnv(p))
	defer gitutil.SetHookedEnv(nil)
	// The signal handling says what each signal did while the drive writes,
	// through the drive's standard error, which a region at the same terminal
	// takes above itself (driveStderr).
	// A start tried again in the same process keeps the first start's, so the
	// standard error is wrapped once and still known for the terminal it is.
	errw, again := cmd.ErrOrStderr().(*driveStderr)
	if !again {
		errw = &driveStderr{w: sharedStderr(cmd.ErrOrStderr())}
		cmd.SetErr(errw)
	}
	sig := watchDriveSignals(func() {
		for _, l := range driveStopLines(f.lanes != nil && f.lanes.Load(), f.step.said()) {
			fmt.Fprintln(errw, l)
		}
	}, func() {
		fmt.Fprintln(errw, "abcd drain --drive: killing the running agent's process group and exiting")
	})
	defer sig.close()
	// The notice names the step that stood when the stop was made, though it is said
	// once that step may have ended.
	sig.atStopNow(f.step.hold)
	// A stop outlives a try that fails, and the window before this handling began counts.
	// So does a signal the handling heard where the try ends on a refusal kept over a
	// stop: where keys are read the person's Ctrl-C asks no stop, yet a start is not
	// tried again, nor the release gone back from, over a checkout it left part-way.
	if f.resuming() {
		defer func() {
			if sig.stopAsked() || (!sig.heardAt().IsZero() && driveKeptOverStop(tried)) {
				*f.stopped = true
			}
		}()
		if heard {
			*f.stopped = true
			return driveStoppedStarting()
		}
	}
	if f.retried {
		if err := driveStillOnItsBinaries(p, f); err != nil {
			return err
		}
	}
	// Only a yes writes anything: another drive on this login reads these files.
	lines, err := driveWalls.static(sig.ctx, p)
	said := make([]string, 0, len(lines))
	for _, l := range lines {
		l = "abcd drain --drive: " + termsafe.Sanitize(fsutil.RedactHome(l))
		said = append(said, l)
		fmt.Fprintln(errw, l)
	}
	if err != nil {
		if sig.ctx.Err() != nil {
			return &exitError{Code: driveKilledExit, Msg: "abcd drain --drive: killed during the proof (nothing started, nothing reserved)"}
		}
		var team *runner.HarnessTeamError
		if errors.As(err, &team) {
			return &exitError{Code: 2, wall: true, Msg: driveLine + termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
		}
		return driveRefusal("%s", err.Error())
	}
	// The programs the preflight runs are read once the walls have written the
	// stage's files and named the person's Go caches, so no Go ask looks in the
	// stage's own home, and before the proof's agent or anything else runs. A
	// first reading that is not the one handed over ends the start here.
	if f.tools == nil {
		f.tools = &driveTools{}
	}
	f.tools.take(sig.ctx, p, repoRoot, driveOwnFiles(f.self.Path))
	if stop := f.tools.stopped(); stop != nil {
		return &exitError{Code: 2, wall: true, Msg: driveLine + termsafe.Sanitize(fsutil.RedactHome(stop.Error()))}
	}
	// The drive's one log (itd-2611141610192096 criterion 4), opened once the start's own
	// checks hold, unless an earlier attempt's wait opened it, and handed to the proof's
	// wait and to the run, its path said once (driveLogHolder). It opens on the plan the
	// yes covered, then what the start said before it opened.
	out := cmd.OutOrStdout()
	if asJSON {
		out = errw.w
	}
	lg := f.log.on(repoRoot, out, f.plan)
	stamp := time.Now().UTC().Format(time.RFC3339)
	for _, l := range said {
		fmt.Fprintln(lg.detail, stamp+" "+l)
	}
	// A release moved onto passed the live proof moments ago, from the file now installed.
	// A kept copy going on after a refused start did not, and proves itself: it is rare and
	// costs one launch. Nor did an attempt after a wait, whose harness may have changed in it.
	if f.afterUpdate == "" || f.retried {
		// The proof is an agent, and none starts after a stop.
		if f.resuming() && sig.stopAsked() {
			return driveStoppedStarting()
		}
		proved := time.Now()
		ended, err := driveProve(sig, cmd, repoRoot, p, o, f, lg)
		if err != nil {
			return err
		}
		if ended {
			return nil
		}
		f.head.Login = drivescreen.Step{Done: true, Took: time.Since(proved), Note: "claude answered on login " + termsafe.Sanitize(p.Name())}
	} else {
		f.head.Login = drivescreen.Step{Done: true, Note: "checked as the release moved on"}
	}
	// The cap is the drive's (loop.TerminalOptions.MaxLanes): a drain the drive
	// begins has none of its own, and one in progress keeps the cap it began with.
	d := loop.DrainOptions{Transcripts: &lazyHistoryStore{cmd: cmd}, PassOver: drivePassOver(repoRoot),
		Skip: f.skips.skip, SkipReason: f.skips.reason, Unskip: f.skips.unskip}
	// A drive's hand-back records stay outside the checkout (drain_notes.go).
	d.RecordsOutside = true
	return driveRun(sig, cmd, asJSON, repoRoot, roots, p, o, d, f, lg)
}

// driveProve runs the live proof. A limit it meets is no failed check, and nor is a
// launch that came to no verdict on any: a start the person typed always has an end
// (driveFixEnd), so it waits on the schedule any limit or outage does and proves again.
// A resuming start has nobody at the terminal to run it again, so a limit waits there
// even with no bound given. Only a verdict, or the harness's absence, is refused then.
// Its wait says its lines through the drive's one log, lg. It reports true when the
// wait ended the drive cleanly, before anything started.
func driveProve(sig *driveSignals, cmd *cobra.Command, repoRoot string, p runner.Profile, o loop.Options, f driveFlags, lg driveLogged) (bool, error) {
	killed := &exitError{Code: driveKilledExit, Msg: "abcd drain --drive: killed during the proof (nothing started, nothing reserved)"}
	// A stop now waits on the proof's launch, which it names.
	f.step.set("the live check")
	defer f.step.set("")
	err := driveWalls.live(sig.ctx, p)
	var limit *runner.LimitError
	var none *runner.NoVerdictError
	isLimit := errors.As(err, &limit)
	_, lapsed := loop.LoginRefused(err)
	if ((isLimit && f.resuming()) || ((isLimit || errors.As(err, &none)) && !f.until.IsZero()) || lapsed) && sig.ctx.Err() == nil {
		o.Now = driveProofWait.now
		var ended string
		ended, err = loop.WaitOutProof(sig.ctx, repoRoot, loop.TerminalOptions{Options: o, Until: f.until, Stop: sig.stop, Say: lg.say,
			Sleep: driveProofWait.sleep, Probe: o.Runners.ProbeLimit, BeforeStage: func() error { return driveWalls.settings(p) }},
			err, func(ctx context.Context) error { return driveWalls.live(ctx, p) })
		switch ended {
		case "":
		case loop.TerminalKilled:
			return false, killed
		case loop.TerminalWall:
			return false, &exitError{Code: 2, Msg: "abcd drain --drive: a check no longer held (nothing started, nothing reserved)", wall: true}
		default:
			if f.resuming() && ended == loop.TerminalStopped {
				return false, driveStoppedStarting()
			}
			if f.resuming() && ended != loop.TerminalUntil {
				return false, &exitError{Code: 3, Msg: "abcd drain --drive: stopped short: " + driveEndWords(ended) + " (nothing started on this binary)"}
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "abcd drain --drive: ended: %s (nothing started, nothing reserved)\n", driveEndWords(ended))
			return true, nil
		}
	}
	if err != nil {
		if sig.ctx.Err() != nil {
			// The second signal killed the proof's launch, which says nothing
			// about the wall it was proving.
			return false, killed
		}
		// A login the harness refused is never waited out: one line names the profile,
		// the login step and the command that carries the drive on, and no later
		// attempt or way back follows it, since it says nothing of the release
		// (iss-2612071552382466).
		if _, lapsed := loop.LoginRefused(err); lapsed {
			line := loop.LoginLapsed(p.Name(), loop.DriveResumeCommand(f.until, f.profile, f.maxLanes))
			lg.say(line)
			return false, &exitError{Code: 2, wall: true, Msg: driveLine + termsafe.Sanitize(fsutil.RedactHome(line)) + " (nothing started, nothing reserved)"}
		}
		return false, driveRefusal("%s", err.Error())
	}
	return false, nil
}

// driveRun runs the terminal loop and says how it ended, its lines through the drive's
// one log, lg.
func driveRun(sig *driveSignals, cmd *cobra.Command, asJSON bool, repoRoot string, roots layered.Roots, p runner.Profile, o loop.Options, d loop.DrainOptions, f driveFlags, lg driveLogged) error {
	until := f.until
	// The programs the preflight runs were read as the start began (runDriveLocked);
	// a start that reached here another way reads them now, before the loop starts.
	if f.tools == nil {
		f.tools = &driveTools{}
	}
	f.tools.take(sig.ctx, p, repoRoot, driveOwnFiles(f.self.Path))
	toolsNote := f.tools.noteOnce()
	review, err := loop.LoadReviewRoute(roots, agentPrompt)
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	tiers, diags, err := loop.LoadTiering(roots, review)
	if err != nil {
		return driveFail(cmd, asJSON, f, nil, err)
	}
	for _, line := range diags {
		fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize(fsutil.RedactHome(line)))
	}
	o.Tiers = tiers
	// The drive's one writer from here to its end (driveScreen): a region at
	// a terminal, plain lines elsewhere, and the log beside either. Its end
	// draws the last region, writes the closing summary below it and ends
	// key mode, on every way out (driveRestoreTerminal).
	out, errOut := cmd.OutOrStdout(), cmd.ErrOrStderr()
	errw, routed := errOut.(*driveStderr)
	if routed {
		errOut = errw.w
	}
	if asJSON {
		out = errOut
	}
	scr := newDriveScreen(driveScreenConfig{out: out, err: errOut, inReader: cmd.InOrStdin(), log: lg.detail, look: f.look, now: driveScreenNow,
		repoRoot: repoRoot, logPath: lg.path, issues: lg.issues, until: until, head: f.head})
	if driveScreenMade != nil {
		driveScreenMade(scr, cmd.ErrOrStderr())
	}
	if routed {
		errw.route(scr)
		defer errw.route(nil)
	}
	// Key mode is ended last on every way out, whatever the finish below does.
	defer driveRestoreTerminal()
	defer func() {
		if r := recover(); r != nil {
			// The screen is closed first, so no draw of its own writes to
			// the terminal once key mode is ended (iss-2612090343325344).
			scr.abandon()
			driveRestoreTerminal()
			panic(r)
		}
		scr.finish()
	}()
	say, detail := scr.say, lg.detail
	// What the reading could not read is said where the drive's lines go, and the drive goes on.
	if toolsNote != "" {
		say(driveLine + termsafe.Sanitize(fsutil.RedactHome(toolsNote)))
	}
	// The approval prompts' notice is one short line here, and whole in the log
	// (iss-2612071558432120).
	fmt.Fprintln(detail, time.Now().UTC().Format(time.RFC3339)+" "+driveLine+unattendedRefusalNotice)
	say(driveLine + driveApprovalLine)
	switch {
	case *f.said:
	case f.afterUpdate != "":
		from, to, _ := parseAfterUpdate(f.afterUpdate)
		say(driveLine + update.UpdatedLine(from, to))
	case f.resuming():
		say(driveLine + f.refused[len(f.refused)-1] + " could not start, so the drive is going on with " + f.self.Version)
	}
	// A drive moved by a release that carried no review set compares its runs with the
	// first set read after the move, and says so once.
	if f.resuming() && f.heldReview == nil && !*f.said {
		say(driveLine + "the review set the drive's question showed did not come across this move, so each run from here is compared with the first set read after it")
	}
	*f.said = true
	updates := newDriveUpdate(repoRoot, p, f, sig.stop, say, detail)
	updates.reviews = func() string { return loop.CarriedReviewSet(o) }
	terminal := loop.TerminalOptions{
		Options:          o,
		Drain:            d,
		Runners:          loop.Runners{Config: o.Runners, Transcripts: d.Transcripts},
		Review:           review,
		Preflight:        drivePreflight(detail, p, repoRoot, f.tools),
		PreflightAllowed: driveGateCheck(repoRoot),
		Disk:             driveDiskLook(detail, p),
		OutputLog:        lg.path,
		Say:              say,
		Event:            scr.event,
		State:            func(st loop.DriveState) { f.step.from(st); scr.state(st) },
		Guard:            driveRecoverRestoring,
		Stop:             sig.stop,
		StopAsked:        sig.stopAsked,
		SignalHeard:      sig.heardAt,
		Until:            until,
		Probe:            o.Runners.ProbeLimit,
		BeforeStage:      f.tools.beforeStage(driveBeforeStage(sig, repoRoot, p, o, until, say)),
		Resumed:          f.resuming(),
		Moved:            f.moved,
		MaxLanes:         f.maxLanes,
		Opened:           f.opened,
		DrainNumber:      f.drainNumber,
		Counted:          updates.counted,
		Carried:          f.carried,
		Folded:           updates.folded,
	}
	// A drive runs on the version it started on, from its copy, and says once
	// in grey when a newer abcd stands where it would start now.
	newer := newDriveNewer(dogfoodHome(), repoRoot, runner.SelfStarted(), runner.SelfBinary(), driveRunningRelease(f),
		loop.DriveResumeCommand(f.until, f.profile, f.maxLanes), scr.sayGrey)
	terminal.Moved = func() {
		f.moved()
		newer.check()
	}
	// While it runs, the drive is on the account's record of running drives,
	// so an update that swaps the file it started from names it.
	defer driveRecordRunning(cmd.ErrOrStderr(), runner.RunningDrive{Checkout: repoRoot, CopySHA256: newer.runningSum, Until: f.until, Profile: f.profile, MaxLanes: f.maxLanes})()
	// A run that takes no release has no check to hold, and nothing to say waits for one.
	if !f.noSelfUpdate && f.self.Refusal == nil {
		terminal.BoundaryCeiling, terminal.AtBoundary = driveCheckEvery, updates.atBoundary
	}
	// From here an interrupt where no key is read asks the drive to stop after
	// the lane in hand, and the keys and the headless channel set or withdraw
	// that ask through applyDriveStop (drain_drive_stop.go).
	after := loop.NewAfterLane()
	terminal.AfterLane = after
	// A run is stopped alone, from its detail on the board (lanestop.go).
	terminal.LaneStop = scr.laneStop
	sig.armAfterLane(after, func(line string) { fmt.Fprintln(cmd.ErrOrStderr(), line) })
	// Where the board reads keys, q or an interrupt opens the stop question,
	// and its answers apply the stop the one way (dcn-2612080930210919).
	scr.takeStops(sig)
	res, err := driveTerminal(sig.ctx, repoRoot, terminal)
	// The loop ends on a stop now as soon as it is asked (StopAsked), which can be
	// before the stop's notice is said; the notice stands above the end all the same.
	sig.awaitStopNotice()
	// The last region and the closing summary stand before anything renders
	// the end below them.
	scr.finish()
	// Going on takes what was typed to choose the profile, and the end this start
	// fixed: the one command the start printed. Past that end it names none, since a
	// start refuses an end already past and a new one fixes its own. A drive that
	// stopped after its lane leaves its drain open, so the next drive carries it on.
	if res.Ended == loop.TerminalAfterLane && res.Resume == "" {
		res.Resume = loop.TerminalResumeCommand
	}
	if res.Resume != "" {
		end := until
		if !driveClock().Before(end) {
			end = time.Time{}
		}
		res.Resume = loop.DriveResumeCommand(end, f.profile, f.maxLanes)
	}
	if err != nil {
		return driveFail(cmd, asJSON, f, &res, err)
	}
	ask, asked := after.Asked()
	if rerr := render(cmd.OutOrStdout(), asJSON, res, func(w io.Writer) {
		renderDriveEnd(w, res)
		if res.Ended == loop.TerminalAfterLane && asked {
			renderDriveAfterLane(w, ask)
		}
	}); rerr != nil {
		return rerr
	}
	return driveStopEnd(res, sig)
}

// driveEndExit is the exit of a drive that ended as res says, once its end is rendered.
func driveEndExit(res loop.TerminalResult) error {
	if len(res.HeldBack) > 0 && res.Ended != loop.TerminalKilled && res.Ended != loop.TerminalWall {
		err := driveHeldBackExit(res.HeldBack)
		// A drive that also ended on the lanes it passed over names both.
		if res.Ended == loop.TerminalPassedLanes {
			err.Msg += "; and " + driveEndWords(res.Ended)
		}
		return err
	}
	switch res.Ended {
	case loop.TerminalKilled:
		return &exitError{Code: driveKilledExit, Msg: "abcd drain --drive: killed"}
	case loop.TerminalWall:
		return &exitError{Code: 2, Msg: "abcd drain --drive: " + driveEndWords(res.Ended) + driveWhy(res), wall: true}
	case loop.TerminalStopped, loop.TerminalOutage, loop.TerminalLimited, loop.TerminalWaited, loop.TerminalHalted, loop.DrainStoppedOutage, loop.DrainStoppedOrigin,
		loop.TerminalPassedLanes:
		return &exitError{Code: 3, Msg: "abcd drain --drive: stopped short: " + driveEndWords(res.Ended) + driveWhy(res)}
	}
	return nil
}

// driveHeldBackExit is the exit of a run that held issues back.
func driveHeldBackExit(held []string) *exitError {
	return &exitError{Code: 3, Msg: "abcd drain --drive: stopped short: it held back " + termsafe.Sanitize(strings.Join(held, ", "))}
}

// driveCreditsLabel and driveCreditsText are the full plan's credits line, and,
// where a drive starts with no plan, the log's, or the output's where no log
// opens (iss-2612240537541421).
const (
	driveCreditsLabel = "credits"
	driveCreditsText  = "where usage credits are switched on in the provider's account (Settings > Usage), " +
		"work the plan does not cover, such as work past its limit, is billed to them; " +
		"switch them off or cap them there, or ask whoever manages the account"
)

// driveLogDir is the local tier's folder the drive's logs are kept in.
const driveLogDir = ".abcd/.work.local/logs"

// driveLogClock names a drive's log by the instant it opens, a seam the tests pin.
var driveLogClock = time.Now

// driveLogOpening, when set, runs between the drive's proof of its log folder and
// the folder's open. It is a test seam, nil outside tests: it lets a test swap a
// level for a link in the window a racer would.
var driveLogOpening func()

// driveLogUnopened says a drive's log could not be opened.
const driveLogUnopened = "abcd drain --drive: the drive's log could not be opened under " + driveLogDir + "; its lines print here alone"

// driveLogNames is how many names a drive's log tries after its first, -001 to -099,
// where another file or a link already holds one.
const driveLogNames = 99

// driveLogged is the drive's one log as said on one output: say writes a line to the
// output and, stamped, to the log; detail is the log alone.
type driveLogged struct {
	say    func(string)
	detail io.Writer
	// path is the log's path in the checkout, "" where none opened.
	path string
	// issues is the count of eligible issues the header named; below
	// zero where none was read.
	issues int
}

// driveLogHolder is the drive's one log for the life of its process
// (itd-2611141610192096 criterion 4): opened by whichever needs it first, the start
// once its own checks hold, a start tried again or the way back to a kept copy, its
// path said then and only then, and handed to every attempt, the live proof's wait and
// the run after; runDrive closes it. A re-executed drive is a new process with a log of
// its own, and says that log's path.
type driveLogHolder struct {
	opened bool
	file   *os.File
	rel    string
	issues int
	// in and look are the drive's input and look, which decide the frame the
	// head of the log's path is drawn in.
	in   io.Reader
	look drivescreen.Look
}

// on is the drive's log said on w: opened the first time, with plan at its head, and
// the same log after.
func (h *driveLogHolder) on(repoRoot string, w io.Writer, plan *drivescreen.Plan) driveLogged {
	if !h.opened {
		h.file, h.rel, h.issues = openDriveLog(repoRoot, w, h.in, h.look, plan)
		h.opened = true
	}
	say, detail := driveLogWriters(h.file, w)
	return driveLogged{say: say, detail: detail, path: h.rel, issues: h.issues}
}

// close closes the log, where one was opened.
func (h *driveLogHolder) close() {
	if h.file != nil {
		_ = h.file.Close()
		h.file = nil
	}
}

// openDriveLog opens the drive's one log and heads w with the drive's start: the logo
// where the window draws it (driveLogo), the header with the issues the drain counts
// eligible and the start's clock, and the log's path, once, in one line where it fits
// and two where it does not (drivescreen.LogLines). It writes plan, the full plan the
// yes covered, and the header at the log's head. Where no log can be opened it says so,
// wrapped to the window and never cut, and prints the full plan on w instead, or with
// no plan the credits line, so what the yes covered is kept where the person reads
// it; it returns nil then. It returns
// the log's path in the checkout beside it, and the count the header named.
func openDriveLog(repoRoot string, w io.Writer, in io.Reader, look drivescreen.Look, plan *drivescreen.Plan) (*os.File, string, int) {
	at := driveLogClock()
	log, rel := driveLogFile(repoRoot, at)
	frame := driveFrame(w, in, look)
	issues, err := driveEligible(repoRoot, at)
	if err != nil {
		issues = -1
	}
	// Where the board is drawn, its title and the start-up's steps say what the
	// header and the log's path said, and l opens the log itself: the head is
	// written to the log alone. Elsewhere it is written on w too.
	board := driveDrawsBoard(w, in, look)
	if !board {
		fmt.Fprintln(w, drivescreen.HeaderLine(frame, driveVersion(), issues, at))
	}
	if log == nil {
		for _, l := range frame.Fold(driveLogUnopened, frame.Room()) {
			fmt.Fprintln(w, l)
		}
		if plan != nil {
			for _, l := range drivescreen.PlanLines(*plan, frame) {
				fmt.Fprintln(w, l)
			}
		} else {
			for _, l := range frame.Fold(driveCreditsLabel+": "+driveCreditsText, frame.Room()) {
				fmt.Fprintln(w, l)
			}
		}
		fmt.Fprintln(w, driveInterruptLine(w, in, look))
		return nil, "", issues
	}
	interrupt := driveInterruptLine(w, in, look)
	if !board {
		for _, l := range drivescreen.LogLines(frame, rel) {
			fmt.Fprintln(w, l)
		}
		fmt.Fprintln(w, interrupt)
	}
	writeDrivePlan(log, plan)
	stamp := at.UTC().Format(time.RFC3339) + " "
	fmt.Fprintln(log, stamp+drivescreen.HeaderLine(driveLogFrame, driveVersion(), issues, at))
	if plan == nil {
		// A start with no plan, a re-executed drive's, still says both cases,
		// and what usage credits may be billed.
		fmt.Fprintln(log, stamp+drivescreen.StopPlanLabel+": "+drivescreen.StopPlanText)
		fmt.Fprintln(log, stamp+driveCreditsLabel+": "+driveCreditsText)
	}
	fmt.Fprintln(log, stamp+interrupt)
	return log, rel, issues
}

// driveDrawsBoard reports whether the drive draws its board at out, read from
// in: where driveWindow reports a region may be drawn.
func driveDrawsBoard(out io.Writer, in io.Reader, look drivescreen.Look) bool {
	_, _, _, region := driveWindow(out, in, look.String(), os.Getenv)
	return region
}

// driveHistory is the drain's history as the board's title and its start-up
// step name it: the lanes of the drain in progress and since when, and the
// step's note; no lanes and a zero time where no drain is in progress.
func driveHistory(drain loop.DrainProgress) (int, time.Time, string) {
	since := drain.Since
	if !drain.Live || since.IsZero() {
		return 0, time.Time{}, "a new drain begins"
	}
	word := " lanes since "
	if drain.Lanes == 1 {
		word = " lane since "
	}
	return drain.Lanes, since.In(time.Local), strconv.Itoa(drain.Lanes) + word + since.In(time.Local).Format("2 Jan")
}

// driveInterruptLine is the line after the yes that says what an interrupt
// does (drivescreen.InterruptLine): its wording turns on whether the drive
// reads keys at out and in, which it does only where driveWindow reports a
// region, the board, may be drawn.
func driveInterruptLine(out io.Writer, in io.Reader, look drivescreen.Look) string {
	_, _, _, region := driveWindow(out, in, look.String(), os.Getenv)
	return drivescreen.InterruptLine(region)
}

// driveLogFile makes a new drive log under the local tier, returning it and its path in
// the checkout, or nil where none can be made. The folder is opened by a walk down from
// the checkout's root that follows no link at any level, so it is a real directory under
// real directories when the file is made, and the file is created in it, never opened
// (O_EXCL, O_NOFOLLOW): a name another file or a link already holds is passed over for
// the next, -001 and on, so a log is never written through a link or into a file the
// drive did not make.
func driveLogFile(repoRoot string, at time.Time) (*os.File, string) {
	if err := fsutil.EnsureRealDirAll(repoRoot, driveLogDir, 0o700); err != nil {
		return nil, ""
	}
	if driveLogOpening != nil {
		driveLogOpening()
	}
	dir, err := fsutil.OpenRealDirIn(repoRoot, driveLogDir)
	if err != nil {
		return nil, ""
	}
	defer dir.Close()
	if !driveOwnFolder(dir) {
		return nil, ""
	}
	stem := "drain-drive-" + at.UTC().Format("20060102T150405Z")
	for n := 0; n <= driveLogNames; n++ {
		name := stem + ".log"
		if n > 0 {
			name = fmt.Sprintf("%s-%03d.log", stem, n)
		}
		log, err := dir.OpenFile(name, os.O_WRONLY|os.O_APPEND|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
		if err == nil {
			return log, driveLogDir + "/" + name
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, ""
		}
	}
	return nil, ""
}

// driveApprovalLine is the drive's short notice that the host's approval prompts
// are refused while it runs; the log keeps unattendedRefusalNotice whole.
const driveApprovalLine = "approval prompts are refused while the drive runs"

// driveStopNotice and driveStopQuit are what the first interrupt says once the loop
// has made a move: how the drive stops, and that a second interrupt quits it now.
// Before any move, driveStopIdle alone, since nothing is started or held: the end
// below it says so (iss-2612071556025819); or, where the drive is in the middle of a
// step it finishes first, driveStopStep naming that step, then driveStopQuit
// (iss-2612131550010961). Neither says a reservation is always
// released: a run the stop cannot be applied to keeps its reservation, and the end
// names that run, when its reservation lapses and who may renew it (sayKept).
const (
	driveStopNotice = driveLine + "stopping after each agent's call; the end says what is kept"
	driveStopQuit   = driveLine + "press Ctrl-C again to quit now"
	driveStopIdle   = driveLine + "stopping; press Ctrl-C again to quit now"
	driveStopStep   = driveLine + "stopping once it finishes "
)

// moved notes the loop has made a move.
func (f driveFlags) moved() {
	*f.reached = true
	if f.lanes != nil {
		f.lanes.Store(true)
	}
}

// driveStopLines is the first interrupt's notice, moved whether the loop has made a
// move, and step the step before it that the drive finishes first, "" for none.
func driveStopLines(moved bool, step string) []string {
	switch {
	case moved:
		return []string{driveStopNotice, driveStopQuit}
	case step != "":
		return []string{driveStopStep + termsafe.Sanitize(step), driveStopQuit}
	}
	return []string{driveStopIdle}
}

// driveStep is the step a drive is in the middle of before its first move, as a
// stop now names it while the drive finishes it (iss-2612131550010961): the live
// check while it runs, then what the loop's state says it works on. A wait names
// none, since a stop ends a wait at once. The stop holds the step that stood as it
// was made (hold), for its notice to name (said). Its methods take a nil step as
// none.
type driveStep struct {
	mu   sync.Mutex
	on   string
	held *string
}

// hold keeps the step in hand as the stop now is made.
func (s *driveStep) hold() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	on := s.on
	s.held = &on
}

// said is the step the stop's notice names: the one held as the stop was made,
// else the one in hand.
func (s *driveStep) said() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.held != nil {
		return *s.held
	}
	return s.on
}

// set names the step in hand, "" for none.
func (s *driveStep) set(on string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.on = on
}

// from takes the step from the loop's state: what it works on, none while it waits.
func (s *driveStep) from(st loop.DriveState) {
	if st.State == loop.DriveWorking {
		s.set(st.On)
		return
	}
	s.set("")
}

// driveEuid is this account's user id, a seam the tests stand another owner
// in with.
var driveEuid = os.Geteuid

// driveOwnFolder reports whether dir, opened, is a folder this account owns
// that no other account can write: a log, and the yours file beside it, hold
// what the drive said, and a folder another can write lets that other swap a
// name under the drive or read what it may not. A folder its group can write
// is refused too, even the account's own group: on macOS every account's
// primary group is the one staff group, so a group-writable folder is one
// every account on the machine can write.
func driveOwnFolder(dir *os.Root) bool {
	fi, err := dir.Stat(".")
	if err != nil || !fi.IsDir() || fi.Mode().Perm()&0o022 != 0 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == driveEuid()
}

// driveLogWriters are a drive's writers over log, nil where none could be opened: say
// writes a line to w and, stamped, to the log; detail is the log alone, which also takes
// a preflight's output.
func driveLogWriters(log *os.File, w io.Writer) (say func(string), detail io.Writer) {
	var mu sync.Mutex
	detail = io.Discard
	if log != nil {
		detail = log
	}
	return func(line string) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintln(w, line)
		if log != nil {
			fmt.Fprintln(log, time.Now().UTC().Format(time.RFC3339)+" "+line)
		}
	}, detail
}

// driveDisk is the drive's own reading of the disk
// (loop.TerminalOptions.Disk): what is short of the floor a lane's preflight is
// judged by and above bytes more, the zero value for room, and for a disk that
// cannot be read. A preflight is not handed the environment's count of runs,
// so the floor is the config's (implement.DiskFloorFromConfig).
func driveDisk(look loop.DiskLook) loop.DiskShort {
	act, need := driveDiskCheck(look).Shortage()
	return loop.DiskShort{Act: act, Need: need}
}

// driveDiskCheck is the reading behind driveDisk. A preflight builds into a
// cache made under abcd's home, so every look but the one before an agent
// judges that volume alone. A reading that does not answer reads as unknown,
// which holds nothing up.
func driveDiskCheck(look loop.DiskLook) implement.DiskCheck {
	floor := implement.DiskFloorFromConfig("") + look.Above
	read := implement.ReadDisk
	d, answered := driveWithin(driveDiskLimit, &driveDiskReading, func() implement.DiskCheck { return read("", floor) })
	if !answered {
		d = implement.DiskCheck{Status: implement.DiskUnknown, FloorBytes: floor}
	}
	if !look.Agent {
		d = d.AtHome()
	}
	return d
}

// driveDiskLimit is the longest one reading of the disk is waited for, and
// driveTmpLimit the question about the temporary folder; driveDiskReading and
// driveTmpAsking hold while one of each is out.
var (
	driveDiskLimit   = time.Minute
	driveTmpLimit    = time.Minute
	driveDiskReading atomic.Bool
	driveTmpAsking   atomic.Bool
)

// driveWithin is ask's answer waited for at most limit, since it runs on the
// drive's loop. answered is false where none came in time, and while an
// earlier one is still out, which out says, ask is not asked again.
func driveWithin[T any](limit time.Duration, out *atomic.Bool, ask func() T) (answer T, answered bool) {
	if !out.CompareAndSwap(false, true) {
		return answer, false
	}
	got := make(chan T, 1)
	go func() {
		defer driveRecoverRestoring()
		a := ask()
		out.Store(false)
		got <- a
	}()
	late := time.NewTimer(limit)
	defer late.Stop()
	select {
	case a := <-got:
		return a, true
	case <-late.C:
		return answer, false
	}
}

// driveDiskLook is the drive's reading as its loop asks it before a preflight
// or an agent. Where it finds the disk short, what the drive itself left under
// its stage root is cleared, the Go folders of earlier preflights and then
// everything in the stage's home but its git configuration, and the disk is
// read once more: the next start clears both before it runs, so a short disk
// that kept that start back would leave the drive waiting on its own leftovers.
// The clearing writes nothing, since there may be no space to write into.
// Nothing of the drive runs at a look, and a checkout's stage root is one
// drive's at a time. Where the volume of abcd's home stays short and also holds
// the person's temporary folder, where the drive removes nothing, the act says
// to look there.
func driveDiskLook(w io.Writer, p runner.Profile) func(loop.DiskLook) loop.DiskShort {
	return func(look loop.DiskLook) loop.DiskShort {
		if driveDisk(look) == (loop.DiskShort{}) {
			return loop.DiskShort{}
		}
		for _, err := range []error{runner.RemoveLeftPreflightGo(p), runner.EmptyStageHome(p)} {
			if err != nil {
				// Errors joined into one stand on one line.
				said := strings.ReplaceAll(fsutil.RedactHome(err.Error()), "\n", "; ")
				fmt.Fprintln(w, "clearing what the drive left, the disk being short: "+wholeField(summaryFrame(w, false), said))
			}
		}
		d := driveDiskCheck(look)
		act, need := d.Shortage()
		if d.AtHome().Status == implement.DiskLow {
			tmp, same := filepath.Clean(os.TempDir()), driveSameVolume
			if shared, _ := driveWithin(driveTmpLimit, &driveTmpAsking, func() bool { return same(tmp, p.StageRoot) }); shared {
				act += "; look under " + fsutil.RedactHome(tmp) + " too, which the drive does not clear"
			}
		}
		return loop.DiskShort{Act: act, Need: need}
	}
}

// driveSameVolume is sameVolume, for a test to stand in for.
var driveSameVolume = sameVolume

// sameVolume reports whether a and b are both there and on one device.
func sameVolume(a, b string) bool {
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	if aerr != nil || berr != nil {
		return false
	}
	as, aok := ai.Sys().(*syscall.Stat_t)
	bs, bok := bi.Sys().(*syscall.Stat_t)
	return aok && bok && as.Dev == bs.Dev
}

// drivePreflight runs the repository's preflight in checkout, the drive's own
// checkout of a lane's head, whose full commit id is head, behind the load gate, as a process group of its
// own, so the terminal's interrupt does not reach it, and with only what a
// stage carries of the environment, since the lane's own files decide what it
// runs (preflightGoEnv). Its Go build cache and GOPATH are made for it alone
// once the stage's home is emptied (runner.MakePreflightGo) and removed when
// it ends; its module cache is the person's own, in which `go mod verify`
// checks the repository's own dependencies before the preflight starts
// (runner.VerifyModules): a dependency changed since Go unpacked it, or a
// verification that cannot be made, stops the preflight before any stage of it
// runs, and a checkout whose build reads nothing from the module cache, or has
// no root go.mod, is said to have had nothing verified. The verification runs
// before the load gate, which the preflight program itself waits at, as a
// process of its own. The records-only check takes its merge base with the
// tip origin reports for its default branch, read by the drive itself in its
// own checkout at repoRoot (originDefaultTip) just before the preflight
// starts, so it does not rest on a local remote-tracking ref; a tip it could
// not read is passed as not a commit, which is the full run.
//
// The programs the preflight's make target and scripts start by name
// (runner.PreflightPrograms), each by content, the names in every directory on
// the PATH the preflight is given, and, where repoRoot has a go.mod, every
// file under the Go root its go selects there and every link there by its
// text, asked with nothing forced (runner.PreflightTools), are held to the
// reading tools took as the drive began in this process, before any stage ran
// (driveTools); the drive's own binary and the names a move writes beside it
// are left out. Just before the module check, whose go is one of them, any
// difference stops the preflight before any of it runs, naming what changed
// and where, and the lane is refused as a failed preflight is. The drive's own
// binary, the preflight's first program, is held to the digest the drive
// pinned (runner.CheckPinnedBinaries) directly before the preflight starts,
// and a preflight that passed is held to the reading and the pins once more
// as it ends. It is a check, not a fence: a change made between the check and
// the start of a program and put back before the preflight ends is not seen,
// nor one in place to a program held only by its directory's names.
// Nothing else is read: not a Go root the preflight selects otherwise (a
// lane's go.mod, a Makefile's own GOTOOLCHAIN), a tool installed by version,
// what a link under that Go root reaches outside it, or anything a program
// loads from outside PATH and that Go root.
//
// What the program left running in its group is ended as it exits, before its
// output is read to the end (runDrivePreflight), and a process that left the
// group holds that read no longer than drivePreflightWaitDelay. A run still
// going once drivePreflightBound has been counted since its gate let it through
// is ended and returned as a loop.PreflightOverran, never as a pass.
//
// A run that failed has the disk read before its Go folder is removed, and a
// short disk is returned as a loop.PreflightDiskLow wrapping what the run would
// otherwise return: the drive waits on it rather than count it against the
// lane. It rests on the drive's own reading, never on a line the run prints.
func drivePreflight(w io.Writer, p runner.Profile, repoRoot string, tools *driveTools) func(ctx context.Context, checkout, head string, log io.Writer) error {
	return func(ctx context.Context, checkout, head string, log io.Writer) error {
		program, args, err := drivePreflightProgram()
		if err != nil {
			return err
		}
		if err := runner.ResetStageHome(p); err != nil {
			return err
		}
		goDir, err := runner.MakePreflightGo(p)
		if err != nil {
			return err
		}
		defer func() {
			if err := runner.RemovePreflightGo(p, goDir); err != nil {
				fmt.Fprintln(w, "abcd drain --drive: "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
		}()
		env := preflightGoEnv(runner.PreflightEnv(p, goDir), checkout, head)
		if err := tools.check(env); err != nil {
			return err
		}
		note, err := runner.VerifyModules(ctx, checkout, env)
		if err != nil {
			return err
		}
		if note != "" {
			fmt.Fprintln(w, "abcd drain --drive: "+note)
		}
		tip := originDefaultTip(repoRoot)
		// The drive's own binary, the preflight's first program, is held to the
		// digest the drive pinned last, directly before it is started.
		if err := runner.CheckPinnedBinaries(p); err != nil {
			return err
		}
		// The preflight's own output goes to the drive's log and to log, which
		// the loop hands to the lane's fix round when it fails.
		// The output's last lines are also kept here, where a gate that gave
		// up inside the preflight's recipe is read from them.
		tail := &preflightTail{max: preflightTailSize}
		out := io.MultiWriter(w, tail)
		if log != nil {
			out = io.MultiWriter(w, tail, log)
		}
		// The run is bounded from its gate's opening, which the gate's own
		// line, written before the target starts, says; a later wait for its
		// turn is said by lines of its own, and left out.
		runCtx, end := context.WithCancel(ctx)
		defer end()
		clock := newPreflightClock(end)
		cmd := drivePreflightCmd(runCtx, program, args, checkout, withRecordsOnlyBase(env, tip), loop.WatchPreflightTurns(out, clock.opened, clock.turn))
		overran := false
		err = runDrivePreflight(cmd, func() { overran = clock.stop() })
		if overran && ctx.Err() == nil {
			return &loop.PreflightOverran{Bound: clock.bound, Waited: clock.waited, Err: err}
		}
		if errors.Is(err, exec.ErrWaitDelay) && cmd.ProcessState != nil && cmd.ProcessState.Success() {
			fmt.Fprintln(w, "abcd drain --drive: the preflight exited 0, and a process it left outside its group still held its output, so the drive stopped reading it")
			err = nil
		}
		if err != nil {
			kept := tail.bytes()
			if line := gateGaveUpIn(kept); line != "" {
				// The line itself, with its run's figures, goes to the drive's
				// log; the refusal gives one reason whichever gate words it read.
				fmt.Fprintln(w, "abcd drain --drive: the preflight's own gate gave up: "+wholeField(summaryFrame(w, false), fsutil.RedactHome(line)))
			}
			failed := preflightRunError(ctx, err, kept)
			// Read here, before the deferred removal of the run's folder frees
			// what it took.
			if ctx.Err() == nil {
				if short := driveDisk(loop.DiskLook{}); short != (loop.DiskShort{}) {
					return &loop.PreflightDiskLow{Short: short, Err: failed}
				}
			}
			return failed
		}
		// A preflight that passed is held to the reading and the pins once more, so
		// a change made while it ran, and left in place, refuses it. What refuses
		// it then is the check, not the preflight, and is said as such
		// (iss-2612111459402750).
		if err := tools.check(env); err != nil {
			return passedCheckFailed("the check of the programs the preflight runs", err)
		}
		if err := runner.CheckPinnedBinaries(p); err != nil {
			return passedCheckFailed("the check of the drive's pinned binaries", err)
		}
		return nil
	}
}

// passedCheckFailed is err, from the check a drive makes after a lane's
// preflight passed, as the loop says it: the preflight passed, and the check
// named stopped the lane. A wall's own name and detail are the check's, and a
// changed tool gives its reason alone, since the preflight was run.
func passedCheckFailed(check string, err error) error {
	detail := err.Error()
	var we *runner.WallError
	if errors.As(err, &we) {
		check, detail = fmt.Sprintf("the check %q", we.Wall), we.Detail
	}
	var changed *runner.ToolChangedError
	if errors.As(err, &changed) {
		detail = changed.Reason()
	}
	return &loop.PreflightPassedCheckFailed{Check: check, Detail: detail, Err: err}
}

// preflightMakeFailed is the exit status make gives when a recipe of its target
// failed: the preflight ran and its own checks failed on the head's content.
const preflightMakeFailed = 2

// preflightTailSize is how much of a preflight's output the drive keeps to read
// a gate's closing line from: make stops at the recipe that failed, so the line
// a gate printed as it gave up is among the last.
const preflightTailSize = 8 << 10

// preflightTail keeps the last bytes written to it.
type preflightTail struct {
	mu  sync.Mutex
	max int
	b   []byte
}

func (w *preflightTail) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.b = append(w.b, p...)
	if len(w.b) > 2*w.max {
		// One byte more than is kept, so bytes still sees whether the kept
		// output opens on a whole line.
		w.b = append([]byte(nil), w.b[len(w.b)-w.max-1:]...)
	}
	return len(p), nil
}

// bytes is the output kept, its last max bytes, opening on a whole line: a cut
// inside a line drops what is left of it, so no line is made of part of one.
func (w *preflightTail) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.b) <= w.max {
		return slices.Clone(w.b)
	}
	whole := w.b[len(w.b)-w.max-1] == '\n'
	b := w.b[len(w.b)-w.max:]
	if !whole {
		// The window opens inside a line, so what is left of that line is
		// dropped; a window with no line's end in it is all fragment, and
		// keeps nothing.
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			return nil
		}
		b = b[i+1:]
	}
	return slices.Clone(b)
}

// gateGaveUpIn is the closing line of a load or race gate that gave up with
// nothing run, as it opens a line of tail (loadGateTimedOutMark,
// loadGateGaveUpMark), or "". The words are the branch's to print as much as
// the gate's: a test, a TestMain or a recipe's echo can write them at a line's
// start. A forged line sends a failing preflight to the stuck check, which
// hands the lane back after its count of refusals, where a failing preflight
// went before fix rounds existed; so the stuck path is the safe side of a
// forgery, and a fix round is never opened by one. Every refusal at a
// preflight counts toward the stuck check alike, so a forged line, whichever
// words it prints, hands the lane back after its count of refusals.
func gateGaveUpIn(tail []byte) string {
	for line := range strings.SplitSeq(string(tail), "\n") {
		if strings.HasPrefix(line, loadGateTimedOutMark) || strings.HasPrefix(line, loadGateGaveUpMark) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// gateGaveUpReason is the one refusal text for a gate inside the preflight
// that gave up. It names neither the line nor which gate words it read: the
// line carries the load, pids and seconds of its run, and the branch chooses
// which words it prints. The drive's log says which line was read.
const gateGaveUpReason = "its preflight's load gate gave up, with nothing it gated run"

// preflightRunError is the error of a lane's preflight program that was started
// and ended with err, tail the last of its output: a loop.PreflightRunFailed,
// which opens a fix round at the landing, only when make itself exited with its
// failure status (preflightMakeFailed), the drive did not end it, and no load or
// race gate inside its recipe gave up (gateGaveUpIn), which keeps the stuck
// path with a reason of fixed text (gateGaveUpReason). Every other ending keeps
// its plain error and goes to the stuck check: the outer load gate giving up
// exits 1 and a program never started 127 (`implement load --wait`), and a kill
// or a signal has no exit status. Other refusals inside make's recipes still
// exit 2 and open a fix round, not told apart here: a recipe's child killed for
// memory, a receipt check over a tree that moved, a merge check that refuses,
// and a missing preflight target (dcn-2612091934560186). Where the drive finds
// the disk short after the run, drivePreflight wraps the error either way, and
// the loop waits before it reads what is wrapped.
func preflightRunError(ctx context.Context, err error, tail []byte) error {
	var ee *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &ee) || ee.ExitCode() != preflightMakeFailed {
		return err
	}
	if line := gateGaveUpIn(tail); line != "" {
		return fmt.Errorf("%s: %w", gateGaveUpReason, err)
	}
	return &loop.PreflightRunFailed{Err: err}
}

// drivePreflightCmd is a lane's preflight as it is started: in checkout, its
// standard input the null device and its output w (the drive's log, never the
// terminal), leading a process group of its own, so neither the terminal's
// interrupt nor a read of the terminal reaches it, killed whole when ctx ends.
// A process that left the group and holds the output is waited for no longer
// than drivePreflightWaitDelay.
func drivePreflightCmd(ctx context.Context, program string, args []string, checkout string, env []string, w io.Writer) *exec.Cmd {
	// #nosec G204 -- program is the running binary; the arguments are fixed.
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = checkout
	cmd.Env = env
	cmd.Stdin = nil
	cmd.Stdout, cmd.Stderr = w, w
	procgroup.Lead(cmd)
	cmd.Cancel = func() error { return procgroup.Kill(cmd) }
	cmd.WaitDelay = drivePreflightWaitDelay
	return cmd
}

// preflightGoEnv is env with no GOWORK of its own and Go told to read no
// settings file of its own (GOENV=off), which lies under the stage's home;
// GOWORK is then off unless head tracks a go.work at the checkout's root
// (headTracksRootGoWork), when it is left unset, so Go's own search upward
// from a directory inside the checkout finds the nearest go.work the head
// tracks and stops at the checkout's root at the latest; a Go command started
// outside the checkout searches from where it starts, as it does in any run. GOFLAGS is stated, empty, when
// env carries none, so nothing else supplies it.
func preflightGoEnv(env []string, checkout, head string) []string {
	out := make([]string, 0, len(env)+3)
	flags := false
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "GOWORK", "GOENV":
			continue
		case "GOFLAGS":
			flags = true
		}
		out = append(out, kv)
	}
	if !headTracksRootGoWork(checkout, head) {
		out = append(out, "GOWORK=off")
	}
	out = append(out, "GOENV=off")
	if !flags {
		out = append(out, "GOFLAGS=")
	}
	return out
}

// withRecordsOnlyBase is env with every recordsOnlyBaseEnv it carries taken
// out and tip passed in it last, so the value the drive read is the one the
// preflight sees.
func withRecordsOnlyBase(env []string, tip string) []string {
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return k == recordsOnlyBaseEnv
	})
	return append(out, recordsOnlyBaseEnv+"="+tip)
}

// headTracksRootGoWork says whether head, a full commit id, tracks go.work at
// its root as a regular file, read as stored in the repository of checkout,
// whose content the drive has just compared with the head's. A read that
// fails, or a head that is not a full commit id, answers no.
func headTracksRootGoWork(checkout, head string) bool {
	if !gitutil.IsFullSHA(head) {
		return false
	}
	out, err := gitutil.RunCappedAsStored(checkout, 4096, "ls-tree", "-z", head, "--", "go.work")
	if err != nil {
		return false
	}
	meta, name, ok := strings.Cut(out, "\t")
	f := strings.Fields(meta)
	return ok && strings.TrimRight(name, "\x00") == "go.work" && len(f) == 3 && f[1] == "blob" && (f[0] == "100644" || f[0] == "100755")
}

// driveWhy is what stopped a drive, as a clause to follow its end words.
func driveWhy(res loop.TerminalResult) string {
	if res.Why == "" {
		return ""
	}
	return ": " + termsafe.Sanitize(fsutil.RedactHome(res.Why))
}

// renderDriveEnd is how the drive ended and what it left. The command a person
// types to resume stands whole on a line of its own.
func renderDriveEnd(w io.Writer, res loop.TerminalResult) {
	fmt.Fprintf(w, "abcd drain --drive: ended: %s%s\n", driveEndWords(res.Ended), driveWhy(res))
	c := res.Last.Counts
	fmt.Fprintf(w, "  lanes: %d opened, %d pull request(s), %d handed back; about %d agent run(s) spent\n",
		c.LanesOpened, c.PullRequests, c.LanesHandedBack, c.Spend.AgentRuns)
	for _, id := range res.HeldBack {
		fmt.Fprintf(w, "  held back: %s: its judge ran and did not answer (kept in the main checkout's %s)\n", termsafe.Sanitize(id), loop.HeldBackRel)
	}
	for _, p := range res.PassedOver {
		fmt.Fprintf(w, "  passed over: %s: %s\n", termsafe.Sanitize(p.ID), termsafe.Sanitize(p.Reason))
	}
	for _, p := range res.PassedLanes {
		since := "since this drive may not save it"
		if p.Session {
			since = "since a session sends its connected review"
		}
		fmt.Fprintf(w, "  passed over, %s: %s, run %s: %s\n", since, termsafe.Sanitize(p.Issue), termsafe.Sanitize(p.Run), termsafe.Sanitize(p.Reason))
	}
	// A lane set aside is named in its own words, with how long it waited and its own
	// reason: it is no lane the drive may not save, and a later drive tries it again. Its
	// hold lapses with its lease unless a take-up works it, or, where a live driver holds
	// the run, is that driver's to renew.
	// Where only some of a lane's holds were left to lapse, a renewal of the run keeps every
	// one of them, so each issue is named with what became of its hold
	// (dcn-2611271952390075).
	for _, s := range res.SetAside {
		hold := "its reservation lapses with its lease " + loop.UnlessKeptTakenUp
		switch left, kept := loop.SplitHolds(s.Holds); {
		case len(s.Holds) > 0:
			hold = fmt.Sprintf("the reservation of %s was left to lapse and that of %s could not be, so a renewal of the run keeps each, and each lapses with its lease %s",
				termsafe.Sanitize(strings.Join(left, ", ")), termsafe.Sanitize(strings.Join(kept, ", ")), loop.UnlessRunRenewed)
		case !s.LeftToLapse:
			hold = "its reservation is the driver's that holds the run, and lapses with its lease " + loop.UnlessRunRenewed
		}
		fmt.Fprintf(w, "  set aside: %s, run %s, after waiting %s: %s; %s\n",
			termsafe.Sanitize(s.Issue), termsafe.Sanitize(s.Run), s.At.Sub(s.Since).Round(time.Second), termsafe.Sanitize(s.Reason), hold)
	}
	if res.Run != "" {
		fmt.Fprintf(w, "  left on its branch: %s, run %s, %s\n", termsafe.Sanitize(res.Issue), termsafe.Sanitize(res.Run), termsafe.Sanitize(res.Lane))
		if res.Resume != "" {
			fmt.Fprintf(w, "  to resume, type:\n    %s\n", res.Resume)
		}
		if res.Lapses != nil {
			// A hold left to lapse, its stop not applied, is renewed by no waiter. The
			// line reads no run, and a kill can leave its lane parked at its pull
			// request, which `abcd implement status` passes over, so the call is not
			// named (loop.UnlessRunRenewed).
			unless := loop.UnlessRunRenewed
			if res.LeftToLapse {
				unless = loop.UnlessKeptTakenUp
			}
			fmt.Fprintf(w, "  its reservation lapses at %s %s\n", res.Lapses.UTC().Format(time.RFC3339), unless)
		}
	} else if res.Resume != "" {
		fmt.Fprintf(w, "  to resume, type:\n    %s\n", res.Resume)
	}
	if res.FastForwarded != "" {
		fmt.Fprintf(w, "  the start had fast-forwarded the checkout to %s\n", wholeField(summaryFrame(w, false), shortSHA(res.FastForwarded)))
	}
	if res.Swept != "" {
		fmt.Fprintf(w, "  %s\n", termsafe.SanitizeLine(res.Swept))
	}
}

// driveEndWords says why a drive ended.
func driveEndWords(ended string) string {
	why := map[string]string{
		loop.DrainStoppedCap:    "the cap is reached",
		loop.TerminalCap:        "the drive's lane cap is reached",
		loop.DrainStoppedEmpty:  "nothing eligible is left",
		loop.DrainStoppedOutage: "a run gave up on a lost connection",
		loop.DrainStoppedOrigin: "the drain gave up waiting on origin",
		loop.TerminalOutage:     "eight hours of runner failures",
		loop.TerminalStopped:    "stopped",
		loop.TerminalHalted:     "a stop holds the run",
		loop.TerminalLimited:    "the profile's rate limit outlasts what a drive waits",
		loop.TerminalWaited:     "nothing moved for eight hours",
		loop.TerminalUntil:      "the time --until named has passed",
		loop.TerminalWall:       "a check before a stage no longer holds",
		loop.TerminalRefused:    "a move was refused",
		loop.TerminalKilled:     "killed",
		loop.TerminalAfterLane:  "stopped after its lane",
		loop.TerminalPassedLanes: "the only lanes left in progress are ones this drive passed over, since it may not save them " +
			"or a session sends their connected review; the drain stays open for a drive or a session that may",
	}[ended]
	if why == "" {
		return ended
	}
	return why
}
