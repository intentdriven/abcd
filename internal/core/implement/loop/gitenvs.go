package loop

// gitenvs.go names every environment a drive's git runs in
// (iss-2611131308266006, fix round 2, ruling 2). driveGitCommands is one
// table of every constructor of a git command a drive can run, each with the
// environment it gives git and whether that command runs the repository's
// hooks; TestEveryGitCommandADriveRunsIsInTheTable fails when a constructor a
// drive's entry reaches is not a row, or a row is one it no longer reaches.
// The hold (remoteid.go) iterates the distinct environments of that table
// (driveEnvs): in each it lists the settings, holds the files they include
// and the attributes files git reads there, and, where a command of that
// environment runs hooks, the hooks directory git names there. Where two
// environments name the same file or directory it is held once.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// gitEnv is one environment a drive's git runs in: its name in words, for a
// refusal and the page; how a read-only git command runs in it (ask), given
// the variables environ gave as the reading started, its output past limit
// bytes an error and the error of a git that ran and failed carrying git's
// exit status (exitStatus); and the variables its git is given (environ),
// for what git reads from them.
type gitEnv struct {
	name    string
	ask     func(ctx context.Context, env []string, dir string, limit int, args ...string) (string, error)
	environ func() []string
}

// hooks reports whether any command of the table runs the repository's
// hooks in e.
func (e *gitEnv) hooks() bool {
	for _, c := range driveGitCommands {
		if c.env == e && c.hooks {
			return true
		}
	}
	return false
}

// The environments a drive's git runs in.
var (
	// personEnv is the person's own: their home, their global and system
	// settings and their credentials (gitutil.ScrubbedEnv). The landing
	// push and the reservation's pushes and fetches run in it with the
	// repository's hooks on; the ask of origin, the other reads in it and
	// the start's fast-forward of the person's checkout run with the hooks
	// pinned off.
	personEnv = &gitEnv{
		name: "the person's own environment (their home and global settings: the landing push, the reservation's pushes and fetches, the ask of origin, the start's fast-forward)",
		ask:  personAsk,
		environ: func() []string {
			return gitutil.NetEnviron()
		},
	}
	// stageEnv is the environment of the lane's add, commit, merge and
	// reset (gitutil.WorkingTreeCommitCommand, gitutil.LocalGit): in a drive,
	// the stage's home and global settings file (gitutil.SetHookedEnv),
	// with the repository's hooks on.
	stageEnv = &gitEnv{
		name: "the lane's add and commit's environment (in a drive, the stage's home and global settings file, HOME as the drive sets it for them)",
		ask:  workingTreeAsk,
		environ: func() []string {
			return gitutil.WorkingTreeCommitCommand(context.Background(), ".", "version").Env
		},
	}
	// isolatedEnv is the environment of abcd's own reads of refs and
	// objects (gitutil.Run and its kin): global and system settings off,
	// every program-starting setting pinned off, the hooks among them.
	isolatedEnv = &gitEnv{
		name: "abcd's isolated reads (no global or system settings, hooks pinned off)",
		ask:  isolatedAsk,
		environ: func() []string {
			return gitutil.IsolatedEnv()
		},
	}
)

// driveGitCommand is one row of driveGitCommands: a constructor of a git
// command a drive can run (its package-qualified name), the environment it
// gives git, and whether a command it builds runs the repository's hooks.
type driveGitCommand struct {
	name  string
	env   *gitEnv
	hooks bool
}

// driveGitCommands is every constructor of a git command a drive can run,
// with the environment each uses.
var driveGitCommands = []driveGitCommand{
	// The landing push and the reservation's pushes and fetches, with the
	// repository's hooks on (pre-push, reference-transaction).
	{"gitutil.Net", personEnv, true},
	{"gitutil.NetEach", personEnv, true},
	{"gitutil.NetInputContext", personEnv, true},
	// The ask of origin and other commands in the person's own environment,
	// the hooks pinned off (core.hooksPath=/dev/null or every exec pin).
	{"gitutil.NetContext", personEnv, false},
	// NetContext's listing form, line by line: the spot-check's fetch
	// confirms a branch origin lacks with it.
	{"gitutil.NetEachContext", personEnv, false},
	{"gitutil.NetAskContext", personEnv, false},
	// The start's fast-forward of the person's own checkout: its reads of the
	// default branch's settings and its merge, as the person's own pull runs
	// them (the hooks pinned off on its command line).
	{"gitutil.PersonLocalGit", personEnv, true},
	{"gitutil.RemoteHeadTip", personEnv, false},
	{"gitutil.WorkingTreeCommand", personEnv, false},
	{"gitutil.WorkingTreeCommandContext", personEnv, false},
	{"gitutil.GitAtLeast", personEnv, false},
	{"gitutil.GitAtLeastContext", personEnv, false},
	{"claim.personalGitContext", personEnv, false},
	{"scanner.configListing", personEnv, false},
	// The lane's add, commit, merge and reset, and the other commands that
	// run the repository's hooks on a working tree abcd makes.
	{"gitutil.WorkingTreeCommitCommand", stageEnv, true},
	{"gitutil.LocalGit", stageEnv, true},
	{"gitutil.RunCommitCommandBounded", stageEnv, true},
	{"gitutil.RunCommitCommandBoundedAsStored", stageEnv, true},
	{"gitutil.BuiltinMergeDriver", stageEnv, false},
	{"gitutil.BuiltinMergeDriverContext", stageEnv, false},
	// The comparison of the drive's own preflight checkout with the head,
	// in the environment that checkout was made in, the hooks pinned off.
	{"gitutil.RunWithIndexAsCheckedOut", stageEnv, false},
	{"gitutil.StreamWithIndexAsCheckedOut", stageEnv, false},
	// abcd's own reads of refs, objects and the repository's settings.
	{"gitutil.CatFileBatch", isolatedEnv, false},
	// The held-back check of what a connected review is about to send
	// (embargo.CheckContext), which a drive reaches by way of that send.
	{"gitutil.CatFileBatchContext", isolatedEnv, false},
	{"gitutil.ResolveCommit", isolatedEnv, false},
	// The project a connected review's list of parts is keyed on
	// (oracle.bundles), which a drive reaches by way of that send.
	{"gitutil.RequireFullHistory", isolatedEnv, false},
	{"gitutil.RootCommitAsStored", isolatedEnv, false},
	{"gitutil.CheckoutRoot", isolatedEnv, false},
	{"gitutil.CommonDir", isolatedEnv, false},
	{"gitutil.CommonDirContext", isolatedEnv, false},
	{"gitutil.DefaultRef", isolatedEnv, false},
	{"gitutil.DefaultRefContext", isolatedEnv, false},
	{"gitutil.EachAsStoredContext", isolatedEnv, false},
	{"gitutil.EachWorktree", isolatedEnv, false},
	{"gitutil.EmptyTree", isolatedEnv, false},
	{"gitutil.EmptyTreeName", isolatedEnv, false},
	// A matrix trial's clone-store reads and its clone, in the isolated
	// environment (or its as-stored twin), the hooks pinned off.
	{"matrix.gitRawEnvCtx", isolatedEnv, false},
	{"gitutil.EmptyTreeNameContext", isolatedEnv, false},
	// The index listing and the read of which submodules moved, which the
	// drive's staging reads to leave unmoved submodules out (addAllArgs), and
	// the listing a sync's merge reads first (checkedOutGitlink).
	{"gitutil.Gitlinks", isolatedEnv, false},
	{"gitutil.GitlinksWithIndex", isolatedEnv, false},
	{"gitutil.MovedGitlinks", isolatedEnv, false},
	{"gitutil.IsAncestor", isolatedEnv, false},
	{"gitutil.IsAncestorAsStored", isolatedEnv, false},
	// The floor guard the spot-check store's git passes: git's version and
	// the repository's promisor settings, read in the isolated environment.
	{"gitutil.LazyFetchGuard", isolatedEnv, false},
	{"gitutil.ListWorktrees", isolatedEnv, false},
	{"gitutil.ListWorktreesContext", isolatedEnv, false},
	{"gitutil.MergeDriverOverrides", isolatedEnv, false},
	{"gitutil.MergeDriverOverridesContext", isolatedEnv, false},
	// Where origin is, asked only where an outside report's address has to be
	// compared with it; a drive's deferral capture can reach the question.
	{"gitutil.OriginURL", isolatedEnv, false},
	{"gitutil.RepoConfig", isolatedEnv, false},
	{"gitutil.RevParseAbsPath", isolatedEnv, false},
	{"gitutil.RootCommit", isolatedEnv, false},
	{"gitutil.RootCommitContext", isolatedEnv, false},
	{"gitutil.Run", isolatedEnv, false},
	{"gitutil.RunCapped", isolatedEnv, false},
	{"gitutil.RunCappedAsStored", isolatedEnv, false},
	{"gitutil.RunCappedBytes", isolatedEnv, false},
	{"gitutil.RunCappedBytesAsStoredContext", isolatedEnv, false},
	{"gitutil.RunCappedBytesContext", isolatedEnv, false},
	{"gitutil.RunCappedContext", isolatedEnv, false},
	{"gitutil.RunCappedExitOne", isolatedEnv, false},
	{"gitutil.RunCappedExitOneAsStored", isolatedEnv, false},
	{"gitutil.RunCappedExitOneAsStoredContext", isolatedEnv, false},
	{"gitutil.RunCappedExitOneContext", isolatedEnv, false},
	{"gitutil.RunLimitedNetContext", isolatedEnv, false},
	{"gitutil.RunWithIndex", isolatedEnv, false},
	{"gitutil.Status", isolatedEnv, false},
	// The bundle a hand-back saves the lane's commits in (saveLaneBundle).
	{"gitutil.StreamAsStored", isolatedEnv, false},
	{"gitutil.StreamWithIndex", isolatedEnv, false},
	{"gitutil.Toplevel", isolatedEnv, false},
	{"gitutil.TrackedDefaultBranch", isolatedEnv, false},
	{"gitutil.TrackedDefaultBranchContext", isolatedEnv, false},
	{"gitutil.TrackedFiles", isolatedEnv, false},
	{"gitutil.TrackedInTreeContext", isolatedEnv, false},
	{"gitutil.TreePathTypes", isolatedEnv, false},
	// The spot-check store's writes: git under ExecPins and the isolated
	// environment (gitutil.IsolatedEnv) with abcd's identity, built by the
	// store itself, so it does not consult gitutil's table of what a command
	// can start; the walk checks that each command it runs starts nothing.
	{"spotcheck.storeGit", isolatedEnv, false},
}

// driveEnvs are the distinct environments of driveGitCommands, in the
// table's order.
func driveEnvs() []*gitEnv {
	var out []*gitEnv
	seen := map[*gitEnv]bool{}
	for _, c := range driveGitCommands {
		if !seen[c.env] {
			seen[c.env] = true
			out = append(out, c.env)
		}
	}
	return out
}

// heldReadTimeout bounds each read the hold makes, its second ask included
// (gitEnv.read): the first ask has half of what is left after the wait
// between the two, the second the rest. A reading takes it once, as it
// starts (boundsNow).
var heldReadTimeout = originAskTimeout

// heldReadRetryWait is how long a read that did not finish waits before it
// is asked once more (gitEnv.read).
var heldReadRetryWait = 2 * time.Second

// heldCompareTimeout bounds one comparison of what a drive holds with what
// its git would read now, as a whole, every environment's reads included
// (boundedCompare); each read inside it keeps its own bound and its one
// retry, and none runs past it: at the bound every read still going is
// stopped, and the comparison waits for each to end (compareGrace) before it
// returns.
//
// It is far below a reservation's renewal margin (a renewal falls due at half
// its lease, an hour into the default two), and above the drain lock's wait
// (lockTimeout, three seconds). A drive's let-go compares before it takes
// that lock, so a difference is met with the lock never taken; but each push
// of its release, inside the lock, asks a comparison of its own, so one runs
// under the lock, usually in about one read's time and at most this bound
// and the few seconds its stopped reads take to end, and another session waiting on the lock for its three seconds can be told
// another drain is moving. The renewal pass holds its own lock (claim's
// renew.lock, waited on for two minutes) across its pushes, one comparison
// per due reservation: two due at once can take two of these bounds, past
// another pass's wait, which then renews nothing that time and leaves the
// renewal to the next pass, well inside the hour's margin.
var heldCompareTimeout = time.Minute

// errCompareUnfinished is a comparison of what a drive holds that did not
// finish within heldCompareTimeout: neither a difference nor none. The
// comparison's own error (boundedCompare) is a *compareUnfinished, which
// names the bound it had and is errCompareUnfinished.
var errCompareUnfinished = errors.New("the comparison did not finish")

// compareUnfinished is boundedCompare's errCompareUnfinished, carrying the
// bound the comparison had (whole), for its refusal to name
// (unfinishedReason).
type compareUnfinished struct{ whole time.Duration }

func (e *compareUnfinished) Error() string        { return errCompareUnfinished.Error() }
func (e *compareUnfinished) Is(target error) bool { return target == errCompareUnfinished }

// compareGrace bounds how long a comparison whose deadline has passed waits
// for what it started to end. At the deadline every read still going is
// cancelled: its git is killed through the context it runs under, and its
// wait for git's output is bounded by its runner (gitutil.NetAskContext's
// two seconds; workingTreeAsk and the isolated runner read git's output to
// its end and stop at once: procgroup.RunToEOF), so each read ends well
// inside this. What cannot be
// cancelled is the walk of a hooks directory and the hashing of a file a
// setting names, a filesystem call that a hung disk can hold: past this
// grace the comparison returns without it, and what is left touches only
// the values that reading made for itself (readSettings, readHooks), never
// shared state, and returns errCompareUnfinished as soon as it ends.
const compareGrace = 5 * time.Second

// readBounds is what one reading of the hold runs under, taken once, as the
// reading starts (boundsNow, boundedCompare), and passed down by value: no
// goroutine of a reading reads a knob of the package, so a test that sets
// one back once the reading has returned changes nothing the reading uses.
// ctx ends at the comparison's deadline, and every git the reading starts
// runs under it; by is that deadline (zero outside a comparison); read and
// wait are heldReadTimeout and heldReadRetryWait; envs are the variables
// each environment's git is given (gitEnv.environ, which reads
// gitutil.SetHookedEnv's narrowing for the stage's); memo, set on a reading
// that keeps what git answers (keeping), is what that reading has asked so
// far (readingMemo), nil on any other.
type readBounds struct {
	ctx  context.Context
	by   time.Time
	read time.Duration
	wait time.Duration
	envs map[*gitEnv][]string
	memo *readingMemo
}

// boundsNow is the bounds of a reading starting now, outside a comparison,
// with the variables of the environments it reads in (envs) and no others:
// a reading in every environment (a comparison, the identity a drive takes
// at its start) names them all (driveEnvs).
func boundsNow(envs ...*gitEnv) readBounds {
	vars := make(map[*gitEnv][]string, len(envs))
	for _, e := range envs {
		vars[e] = e.environ()
	}
	return readBounds{ctx: context.Background(), read: heldReadTimeout, wait: heldReadRetryWait, envs: vars}
}

// environ is the variables e's git is given in this reading: those taken as
// it started, or, for an environment the reading did not name, e's own now.
func (b readBounds) environ(e *gitEnv) []string {
	if env, ok := b.envs[e]; ok {
		return env
	}
	return e.environ()
}

// cut reports whether the comparison's deadline has passed.
func (b readBounds) cut() bool {
	return b.ctx.Err() != nil || !b.by.IsZero() && !time.Now().Before(b.by)
}

// pause waits d, or until the comparison's deadline, and reports whether
// the whole of d passed.
func (b readBounds) pause(d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-b.ctx.Done():
		return false
	}
}

// boundedCompare runs compare, given the bounds of its reading, and returns
// what it returns, or a *compareUnfinished once heldCompareTimeout has
// passed: at that deadline the reading's context ends, which stops every
// read still going, and boundedCompare waits for compare to return, up to
// compareGrace, before it answers. So no read of a comparison is left
// running once it has answered. A read compare makes that the deadline cut
// is errCompareUnfinished too. The reading keeps what git answered
// (keeping): once compare has returned without error, inside the same
// deadline, the answers it asked for are kept where its listings confirm
// them (keepConfirmed), for the next comparison to reuse; compare's answer
// is returned whatever that confirmation does, once it has ended, so a
// confirmation the deadline cuts keeps nothing and leaves no read running.
func boundedCompare[T any](compare func(b readBounds) (T, error)) (T, error) {
	b := boundsNow(driveEnvs()...).keeping()
	whole := heldCompareTimeout
	b.by = time.Now().Add(whole)
	ctx, cancel := context.WithDeadline(b.ctx, b.by)
	defer cancel()
	b.ctx = ctx
	type result struct {
		v   T
		err error
	}
	// compared carries compare's answer as soon as it has one; settled
	// closes once the confirmation of what it asked git for has ended too.
	compared := make(chan result, 1)
	settled := make(chan struct{})
	go func() {
		defer close(settled)
		v, err := compare(b)
		compared <- result{v, err}
		if err == nil {
			b.keepConfirmed()
		}
	}()
	// wait holds the return until every read the reading started has ended:
	// at the deadline each is stopped, and each ends well inside the grace.
	// The grace is counted from the deadline, never from the comparison's
	// start: a comparison that runs longer than the grace would otherwise
	// reach its deadline with the grace already spent, and answer with its
	// stopped reads still running.
	wait := func() {
		select {
		case <-settled:
			return
		case <-ctx.Done():
		}
		grace := time.NewTimer(compareGrace)
		defer grace.Stop()
		select {
		case <-settled:
		case <-grace.C:
		}
	}
	var zero T
	unfinished := &compareUnfinished{whole: whole}
	select {
	case r := <-compared:
		// The answer stands whatever its confirmation does: one the deadline
		// cuts keeps nothing, and changes nothing compare found.
		wait()
		if errors.Is(r.err, errCompareUnfinished) {
			return zero, unfinished
		}
		return r.v, r.err
	case <-ctx.Done():
	}
	wait()
	return zero, unfinished
}

// unfinishedReason is what a step stopped by err, an errCompareUnfinished,
// is told: the bound the comparison had, where err carries it.
func unfinishedReason(err error) string {
	whole := heldCompareTimeout
	var u *compareUnfinished
	if errors.As(err, &u) {
		whole = u.whole
	}
	return "the comparison of what the drive holds with what its git would read now did not finish within " + whole.String() +
		" (its reads run side by side, each with a bound of its own inside that one), so what its git would run is taken neither as changed nor as unchanged"
}

// unfinishedRemedy is what the person does about errCompareUnfinished.
const unfinishedRemedy = "look at what makes git slow here (a loaded machine, a home or a hooks directory on a slow disk), then run the step again; nothing was made"

// readFailure is a read the hold depends on that gave no answer the hold
// can take: git failed, did not finish in time, or answered in a form abcd
// does not take. It stops the step (or the drive's start) at the config
// stage, naming the read and why: it is never read as nothing there, nor as
// nothing changed.
type readFailure struct{ what, why string }

func (e *readFailure) Error() string { return e.what + ": " + e.why }

// exitStatus is the exit status of the git a read ran, -1 when there is none.
// A git that was not run (gitutil.NotRunError) has none, whatever exit status
// its cause wraps (the read of core.sshCommand's own), so its read is a
// readFailure, never git's "there is none" or a git too old to know a name.
func exitStatus(err error) int {
	var nr *gitutil.NotRunError
	if errors.As(err, &nr) {
		return -1
	}
	var ec interface{ ExitCode() int }
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}
	return -1
}

// answer is what one git read returned: what it wrote to its output, its
// exit status (0 on success), and, for a status other than 0, what git said
// of it (its error and standard error, the home and any URL credential
// taken out). stderr is git's own standard error as it wrote it, for an
// environment whose ask gives it apart (gitStderr), never shown: a caller
// reads git's first words from it (noRepository).
type answer struct {
	out    string
	code   int
	said   string
	stderr string
}

// gitStderr is the error of an ask that gives git's standard error apart
// from the text it shows (workingTreeAsk): err is what is shown, stderr git's
// own words as written.
type gitStderr struct {
	err    error
	stderr string
}

func (e *gitStderr) Error() string { return e.err.Error() }
func (e *gitStderr) Unwrap() error { return e.err }

// read runs one read-only git command at dir in e and returns its answer.
// A drive makes many reads a lane, and a loaded machine can make one slow,
// so a git that did not finish is asked once more after heldReadRetryWait;
// both asks together stay inside heldReadTimeout, the first given half of
// what is left after the wait, the second the rest. A git that did not
// finish either time, could not start, was not run, or answered past limit
// bytes is a readFailure naming what, and the bound each ask had; a git that ran and
// exited non-zero is not, its status returned with what it wrote and said,
// for the caller to judge.
func (e *gitEnv) read(dir, what string, limit int, args ...string) (answer, error) {
	return e.readBy(boundsNow(e), dir, what, limit, args...)
}

// readBy is read under b, the bounds of the reading it is part of: its
// bound, its retry wait and e's variables are b's, never the package's. Inside
// a comparison (b.by set: boundedCompare) no ask runs past the comparison's
// deadline, each runs under b's context, which ends there and kills its git,
// and a read the deadline cuts short is errCompareUnfinished, never a
// readFailure of its own; the wait before a second ask ends there too.
func (e *gitEnv) readBy(b readBounds, dir, what string, limit int, args ...string) (answer, error) {
	deadline := time.Now().Add(b.read)
	first := (b.read - b.wait) / 2
	if first <= 0 {
		first = b.read
	}
	// byLimits: the comparison's deadline, not the read's own bound, is what
	// ends this read's asks, so a retry it leaves no room for, or an ask it
	// cuts, is the comparison not finishing.
	byLimits := !b.by.IsZero() && !b.by.After(deadline)
	if byLimits {
		deadline = b.by
	}
	env := b.environ(e)
	var had []time.Duration
	for try := 1; ; try++ {
		if b.cut() {
			return answer{code: -1}, errCompareUnfinished
		}
		bound := time.Until(deadline)
		if try == 1 && first < bound {
			bound = first
		}
		if bound <= 0 {
			bound = time.Millisecond
		}
		// Every read the hold makes is the comparison's own: marked so no
		// runner it goes through asks the drive's check, which is that
		// comparison, whatever its command line holds (gitutil.WithinCheck).
		ctx, cancel := context.WithTimeout(gitutil.WithinCheck(b.ctx), bound)
		out, err := e.ask(ctx, env, dir, limit, args...)
		late := err != nil && ctx.Err() != nil
		cancel()
		if late {
			had = append(had, bound)
			if try == 1 && time.Until(deadline) > b.wait {
				if !b.pause(b.wait) {
					return answer{code: -1}, errCompareUnfinished
				}
				continue
			}
			if b.cut() || byLimits {
				return answer{code: -1}, errCompareUnfinished
			}
			why := "git did not finish in the " + shownBound(had[0]) + " its ask had, so the read is not taken"
			if len(had) == 2 {
				why = "git did not finish in the " + shownBound(had[0]) + " its first ask had, nor in the " + shownBound(had[1]) +
					" its second had, " + b.wait.String() + " later, so the read is not taken"
			}
			return answer{code: -1}, &readFailure{what: what + ", in " + e.name, why: why}
		}
		if err == nil {
			return answer{out: out}, nil
		}
		said := fsutil.RedactHome(gitutil.ScrubURLCredentials(err.Error()))
		if code := exitStatus(err); code > 0 {
			a := answer{out: out, code: code, said: said}
			var gs *gitStderr
			if errors.As(err, &gs) {
				a.stderr = gs.stderr
			}
			return a, nil
		}
		return answer{code: -1}, &readFailure{what: what + ", in " + e.name, why: said}
	}
}

// shownBound is d as a refusal names it: to the second from ten seconds,
// to the tenth below.
func shownBound(d time.Duration) string {
	if d >= 10*time.Second {
		return d.Round(time.Second).String()
	}
	return d.Round(100 * time.Millisecond).String()
}

// failed is the readFailure of a read in e that git answered in a form abcd
// does not take (why).
func (e *gitEnv) failed(what, why string) error {
	return &readFailure{what: what + ", in " + e.name, why: why}
}

// exited is the readFailure of a read in e that git answered with a status
// the caller does not take, naming the status and what git said.
func (e *gitEnv) exited(what string, a answer) error {
	why := "git exited " + strconv.Itoa(a.code)
	if a.said != "" {
		why += ": " + a.said
	}
	return e.failed(what, why)
}

// onePath is git's answer out read as one path: a path holding a newline or
// a NUL, or none, is not taken.
func onePath(out string) (string, bool) {
	p := strings.TrimSuffix(out, "\n")
	return p, p != "" && !strings.ContainsAny(p, "\n\x00")
}

// exitOne is a git that ran and exited 1.
type exitOne struct{}

func (exitOne) Error() string { return "exit status 1" }
func (exitOne) ExitCode() int { return 1 }

// personAsk is personEnv's ask (gitutil.NetAskContext), which gives git the
// variables environ gives (gitutil.NetEnviron), built from the process's own
// as it runs: it reads no knob of a package a test changes, so env is not
// needed.
func personAsk(ctx context.Context, _ []string, dir string, limit int, args ...string) (string, error) {
	return gitutil.NetAskContext(ctx, dir, limit, args...)
}

// isolatedAsk is isolatedEnv's ask (gitutil.RunCappedExitOneContext), which
// gives git the variables environ gives (gitutil.IsolatedEnv), built from the
// process's own as it runs: it reads no knob of a package a test changes, so
// env is not needed.
func isolatedAsk(ctx context.Context, _ []string, dir string, limit int, args ...string) (string, error) {
	out, one, err := gitutil.RunCappedExitOneContext(ctx, dir, limit, args...)
	if err != nil {
		return "", err
	}
	if one {
		return string(out), exitOne{}
	}
	return string(out), nil
}

// lastEnv is the value env gives key, as exec gives it (its last), and
// whether it is set.
func lastEnv(env []string, key string) (string, bool) {
	v, ok := "", false
	for _, kv := range env {
		if k, val, found := strings.Cut(kv, "="); found && k == key {
			v, ok = val, true
		}
	}
	return v, ok
}

// gitBool reads an environment value as git reads a boolean one: ok is
// false for a value git refuses.
func gitBool(v string) (on, ok bool) {
	switch strings.ToLower(v) {
	case "", "false", "no", "off":
		return false, true
	case "true", "yes", "on":
		return true, true
	}
	n, err := strconv.ParseInt(v, 0, 64)
	if err != nil {
		return false, false
	}
	return n != 0, true
}

// attributesFiles are the global and system attributes files git reads at
// dir in e. Each is asked of git (`git var GIT_ATTR_GLOBAL`,
// `GIT_ATTR_SYSTEM`); a git that says there is none (status 1, nothing
// written) holds none. Where git does not know the names (git older than
// 2.42 answers its usage, status 129), the global file is the
// core.attributesFile git expands in e, else git's documented default
// under e's XDG_CONFIG_HOME or home; the system file is none where
// GIT_ATTR_NOSYSTEM is set true in e, else the gitattributes beside the
// system settings file the listing names (system), else none: it is then
// not held. Any other answer is a readFailure.
func attributesFiles(e *gitEnv, dir, system string) ([]string, error) {
	b := boundsNow(e)
	return attributesFrom(e, dir, system, askAttributes(e, dir, b), b)
}

// attributeWhich are the two attributes files git names, global then system.
var attributeWhich = [2]string{"GLOBAL", "SYSTEM"}

// attributeAnswer is one `git var GIT_ATTR_<which>` read: its answer, or
// why there is none.
type attributeAnswer struct {
	a   answer
	err error
}

// askAttributes asks git in e at dir for both attributes files, side by
// side, under the reading's bounds b, and returns once both reads have ended.
// Each answer follows from e's settings and variables, so a reading that
// keeps answers reuses one kept under the same listing (derivedBy).
func askAttributes(e *gitEnv, dir string, b readBounds) [2]attributeAnswer {
	var out [2]attributeAnswer
	var wg sync.WaitGroup
	for i, which := range attributeWhich {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i].a, out[i].err = e.derivedBy(b, dir, nil, attributeWhat(which), 4096, "var", "GIT_ATTR_"+which)
		}()
	}
	wg.Wait()
	return out
}

// attributeWhat names the read of one attributes file.
func attributeWhat(which string) string {
	return "asking git for its " + strings.ToLower(which) + " attributes file (git var GIT_ATTR_" + which + ")"
}

// attributesFrom is attributesFiles from the answers askAttributes gave.
func attributesFrom(e *gitEnv, dir, system string, asked [2]attributeAnswer, b readBounds) ([]string, error) {
	var out []string
	for i, which := range attributeWhich {
		what := attributeWhat(which)
		a, err := asked[i].a, asked[i].err
		if err != nil {
			return nil, err
		}
		switch {
		case a.code == 0:
			p, ok := onePath(a.out)
			if !ok {
				return nil, e.failed(what, "git did not answer with one path, so the answer is not taken")
			}
			out = append(out, p)
			continue
		case a.code == 1 && a.out == "":
			continue
		case a.code != 129:
			return nil, e.exited(what, a)
		}
		var p string
		if which == "GLOBAL" {
			p, err = globalAttributes(e, dir, b)
		} else {
			p, err = systemAttributes(e, b, system)
		}
		if err != nil {
			return nil, err
		}
		if p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}

// globalAttributes is the global attributes file git older than 2.42 reads
// in e, as git finds it: core.attributesFile as a path, else
// $XDG_CONFIG_HOME/git/attributes, else $HOME/.config/git/attributes, else
// none.
func globalAttributes(e *gitEnv, dir string, b readBounds) (string, error) {
	what := "asking git for core.attributesFile as a path (git config --type=path --get core.attributesFile)"
	a, err := e.derivedBy(b, dir, nil, what, 4096, "config", "--type=path", "--get", "core.attributesFile")
	if err != nil {
		return "", err
	}
	switch {
	case a.code == 0:
		p, ok := onePath(a.out)
		if !ok {
			return "", e.failed(what, "git did not answer with one path, so the answer is not taken")
		}
		return p, nil
	case a.code != 1:
		return "", e.exited(what, a)
	}
	env := b.environ(e)
	if xdg, _ := lastEnv(env, "XDG_CONFIG_HOME"); xdg != "" {
		return xdg + "/git/attributes", nil
	}
	if home, _ := lastEnv(env, "HOME"); home != "" {
		return home + "/.config/git/attributes", nil
	}
	return "", nil
}

// systemAttributes is the system attributes file git older than 2.42 reads
// in e, as the reading b gives it: none where GIT_ATTR_NOSYSTEM is set true
// there, else the gitattributes beside system, the system settings file the
// listing names, else none.
func systemAttributes(e *gitEnv, b readBounds, system string) (string, error) {
	if v, set := lastEnv(b.environ(e), "GIT_ATTR_NOSYSTEM"); set {
		on, ok := gitBool(v)
		if !ok {
			return "", e.failed("reading GIT_ATTR_NOSYSTEM", "it holds a value git does not read as true or false")
		}
		if on {
			return "", nil
		}
	}
	if system == "" {
		return "", nil
	}
	return system[:strings.LastIndexByte(system, '/')+1] + "gitattributes", nil
}

// What a reading keeps (iss-2612031247307145). A drive compares what it holds
// before every git that runs hooks or reaches the network, so a step makes
// many readings, and each asked git afresh for answers that follow from the
// settings the same reading lists: the attributes files (`git var
// GIT_ATTR_*`), the hooks directory (`git rev-parse --git-path hooks`),
// whether git reads a worktree's own settings, and each include's path. A
// reading that keeps (keeping: a comparison, boundedCompare, and the reading
// a drive takes as it starts, readRemoteIdentityUnder) lists each
// environment's settings at a directory once, however many of its reads key
// on that listing (listingBy), and reuses such an answer kept by an earlier
// reading (derivedBy) under this rule, the one place a kept answer is judged:
//
// A kept answer is reused only by a read in the same environment, given the
// same variables (environ, as the reading took them), at the same directory,
// with the same command line and output cap, run by the same git (its path on
// this process's PATH and that file's device, inode, size, mode and
// modification time: gitExecutable), where the environment's listing of its
// settings at that directory (`git config --null --list --show-scope
// --show-origin`: every scope git reads, the files an include names followed,
// and a conditional include as it resolves now, HEAD's branch included),
// read afresh by this very reading, is byte for byte the listing the answer
// was kept under; the hooks directory's answer also needs the common git
// directory and the sparse-checkout patterns file git names, asked afresh by
// this reading (layoutBy), to be the same. So a setting changed, added or
// removed at any scope (core.hooksPath and core.attributesFile among them), a
// file an include names changed, HEAD moved to a branch a conditional
// include names, a variable changed or another git on PATH is another key,
// and git is asked again. An answer is kept only where git answered (exit 0,
// or 1, its "there is none"); only once the reading has ended without error
// and each listing it keyed on, read once more after every read of the
// reading, is still the one the answer was asked under, so a setting changed
// while the reading ran keeps nothing (keepConfirmed); only where the
// environment's variables, read again after the ask and at that
// confirmation, are still the ones the reading took (asTaken), since an ask
// gives git the process's variables of the moment; and never where the
// listing holds a ~ that does not start a path under the home (a ~user form,
// which git expands from the system's user database, not from the settings).
// What is not seen: a setting changed and put back, byte for byte, between a
// reading's first listing and its confirming one while a read of the reading
// ran, as the hold does not see a change put back between its reads
// (remoteid.go's header); a writer able to do that can as well change a
// setting between a comparison and git's own run of the command, which no
// comparison sees.
//
// Never kept: a listing itself (it is what the comparison compares, read by
// every reading), the bytes of any file or directory a kept answer names
// (hashed afresh by every reading), and the common git directory and the
// patterns file's path (asked once a reading, in one read: layoutBy).

// listingArgs is the listing of an environment's settings a reading makes at
// a directory: every scope, its origin, NUL-delimited.
var listingArgs = []string{"config", "--null", "--list", "--show-scope", "--show-origin"}

// heldListingWhat names the listing a drive holds its settings by, in each
// environment at the checkout (readHeldSettingsBy).
const heldListingWhat = "listing " + Remote + "'s and the other settings a drive holds (git config --list --show-scope --show-origin)"

// readingMemo is what one reading that keeps answers has asked: each
// environment's listing at a directory (listings), asked once and waited on
// by every other read of the reading that needs it; the answers asked of git
// for it to keep, held back until the reading confirms them (pending:
// keepConfirmed); and the git it ran (git, read once).
type readingMemo struct {
	mu       sync.Mutex
	listings map[listingAt]*listingCall
	pending  []pendingAnswer
	gitOnce  sync.Once
	git      string
}

// listingAt is an environment and the directory its settings are listed at.
type listingAt struct {
	e   *gitEnv
	dir string
}

// listingCall is one listing of a reading: done closes once a and err are
// set.
type listingCall struct {
	done chan struct{}
	a    answer
	err  error
}

// pendingAnswer is an answer a reading asked git for (a), to be kept under
// key once the listing at at is confirmed to still be under.
type pendingAnswer struct {
	at    listingAt
	key   [sha256.Size]byte
	a     answer
	under string
}

// keeping is b as a reading that keeps answers: it lists each environment's
// settings at a directory once and reuses, or holds back to keep, the
// answers that follow from them (derivedBy). Its caller calls keepConfirmed
// once the reading has ended without error; until then nothing it asked is
// kept.
func (b readBounds) keeping() readBounds {
	b.memo = &readingMemo{listings: map[listingAt]*listingCall{}}
	return b
}

// listingBy is e's listing of its settings at dir in the reading b: on a
// reading that keeps answers, asked of git once, the first read to need it
// asking and every other waiting for that answer; on any other, asked each
// time. Inside a comparison a wait the deadline cuts is
// errCompareUnfinished.
func (e *gitEnv) listingBy(b readBounds, dir string) (answer, error) {
	if b.memo == nil {
		return e.readBy(b, dir, heldListingWhat, maxSettingsBytes, listingArgs...)
	}
	at := listingAt{e, dir}
	b.memo.mu.Lock()
	c, asked := b.memo.listings[at]
	if !asked {
		c = &listingCall{done: make(chan struct{})}
		b.memo.listings[at] = c
	}
	b.memo.mu.Unlock()
	if !asked {
		c.a, c.err = e.readBy(b, dir, heldListingWhat, maxSettingsBytes, listingArgs...)
		close(c.done)
		return c.a, c.err
	}
	select {
	case <-c.done:
		return c.a, c.err
	case <-b.ctx.Done():
		return answer{code: -1}, errCompareUnfinished
	}
}

// userForm is a ~ that does not start a path under the home, as a listing
// can hold it (a ~user form, which git expands from the system's user
// database): a listing holding one keeps no answer.
var userForm = regexp.MustCompile(`~[^/]`)

// derivedBy is the read args at dir in e, under the reading's bounds b, of an
// answer that follows from e's settings at dir and its variables, together
// with also (what else the answer follows from, as this reading read it): on
// a reading that keeps answers, an answer kept under the same key is reused,
// and git is asked only for one that is not, its answer held back to be kept
// (keepConfirmed). The key, and when an answer is kept, are the rule above
// (What a reading keeps). On any other reading, or where e's listing at dir
// gave no answer of git's, it is e.readBy as it stands.
func (e *gitEnv) derivedBy(b readBounds, dir string, also []string, what string, limit int, args ...string) (answer, error) {
	if b.memo == nil {
		return e.readBy(b, dir, what, limit, args...)
	}
	l, err := e.listingBy(b, dir)
	git := b.memo.gitExecutable()
	if err != nil || l.code != 0 || git == "" || userForm.MatchString(l.out) {
		return e.readBy(b, dir, what, limit, args...)
	}
	key := keptKey(e, b.environ(e), dir, git, l.out, limit, also, args)
	if a, ok := kept.get(key); ok {
		return a, nil
	}
	a, err := e.readBy(b, dir, what, limit, args...)
	if err == nil && (a.code == 0 || a.code == 1) && b.asTaken(e) {
		b.memo.mu.Lock()
		b.memo.pending = append(b.memo.pending, pendingAnswer{at: listingAt{e, dir}, key: key, a: a, under: l.out})
		b.memo.mu.Unlock()
	}
	return a, err
}

// keepConfirmed keeps the answers the reading b asked git for (derivedBy)
// whose listing, asked once more now that every read of the reading has
// ended, side by side, one read for each environment and directory, is still
// the one each answer was asked under: an answer asked across a change of
// the settings is never kept. A listing that gives no answer of git's keeps
// nothing of its environment's, and so does an environment whose variables
// are no longer the ones the reading took as it started (asTaken): an ask
// builds them from the process as it runs, not from the reading, so an
// answer asked across such a change was given other variables than its key
// names. A deadline that cuts the reading, or another git on PATH than the
// one the reading started with, keeps nothing at all.
func (b readBounds) keepConfirmed() {
	if b.memo == nil {
		return
	}
	b.memo.mu.Lock()
	pending := b.memo.pending
	b.memo.pending = nil
	b.memo.mu.Unlock()
	var ats []listingAt
	for _, p := range pending {
		if !slices.Contains(ats, p.at) {
			ats = append(ats, p.at)
		}
	}
	again := make([]answer, len(ats))
	errs := make([]error, len(ats))
	var wg sync.WaitGroup
	for i, at := range ats {
		wg.Add(1)
		go func() {
			defer wg.Done()
			again[i], errs[i] = at.e.readBy(b, at.dir, heldListingWhat, maxSettingsBytes, listingArgs...)
		}()
	}
	wg.Wait()
	if b.cut() || gitExecutable() != b.memo.gitExecutable() {
		return
	}
	taken := map[*gitEnv]bool{}
	for _, at := range ats {
		if _, seen := taken[at.e]; !seen {
			taken[at.e] = b.asTaken(at.e)
		}
	}
	for _, p := range pending {
		i := slices.Index(ats, p.at)
		if taken[p.at.e] && errs[i] == nil && again[i].code == 0 && again[i].out == p.under {
			kept.put(p.key, p.a)
		}
	}
}

// asTaken reports whether e's variables now are the ones the reading b took
// for it as it started (boundsNow): an environment the reading did not name,
// or one whose variables changed since (a PATH prepended in-process, the
// stage's narrowing set), keeps no answer, since its ask gave git the
// variables of the moment, not the ones the answer's key names.
func (b readBounds) asTaken(e *gitEnv) bool {
	env, ok := b.envs[e]
	return ok && slices.Equal(e.environ(), env)
}

// gitExecutable is the git this reading runs, read once (gitExecutable).
func (m *readingMemo) gitExecutable() string {
	m.gitOnce.Do(func() { m.git = gitExecutable() })
	return m.git
}

// gitExecutable names the git a read runs: the path exec finds for "git" on
// this process's PATH now, with that file's device, inode, size, mode and
// modification time, so an answer is never reused by another git, nor by
// this one replaced in place. "" where it cannot be told, and nothing is
// then kept.
func gitExecutable() string {
	p, err := exec.LookPath("git")
	if err != nil || !filepath.IsAbs(p) {
		return ""
	}
	fi, err := os.Stat(p)
	if err != nil {
		return ""
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s\x00%d\x00%d\x00%d\x00%o\x00%d", p, st.Dev, st.Ino, fi.Size(), fi.Mode(), fi.ModTime().UnixNano())
}

// keptKey is the key an answer is kept and found under: every input the
// rule above names, each framed by its length.
func keptKey(e *gitEnv, env []string, dir, git, listing string, limit int, also, args []string) [sha256.Size]byte {
	h := sha256.New()
	writePart(h, e.name)
	for _, group := range [][]string{env, {dir, git, listing, strconv.Itoa(limit)}, also, args} {
		writePart(h, strconv.Itoa(len(group)))
		for _, s := range group {
			writePart(h, s)
		}
	}
	var k [sha256.Size]byte
	h.Sum(k[:0])
	return k
}

// maxKeptAnswers bounds how many answers are kept: past it every one is let
// go, and the next readings ask git again. A drive keeps a few for each state
// of its settings, so the bound is met only by a process that reads many
// repositories (a test binary).
const maxKeptAnswers = 512

// keptAnswers are the answers kept, by key (keptKey).
type keptAnswers struct {
	mu sync.Mutex
	m  map[[sha256.Size]byte]answer
}

// kept is this process's kept answers.
var kept = &keptAnswers{m: map[[sha256.Size]byte]answer{}}

func (k *keptAnswers) get(key [sha256.Size]byte) (answer, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	a, ok := k.m[key]
	return a, ok
}

func (k *keptAnswers) put(key [sha256.Size]byte, a answer) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if len(k.m) >= maxKeptAnswers {
		clear(k.m)
	}
	k.m[key] = a
}
