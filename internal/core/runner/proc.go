package runner

// proc.go is the one place this package starts a process, and Exec is the one
// place another package starts a vendor binary through it. The trust boundary:
// a runner starts a harness with a prompt and a repository path, so
//
//   - the argv is a vector handed to exec, never a shell line, and the prompt
//     travels as one argument behind the end-of-options marker;
//   - the binary is resolved on PATH by its fixed name and refused when it is
//     not absolute, when other can write it or its directory, when a group
//     other than darwin's admin group (gid 80, on darwin only) can write
//     either, or when it resolves inside the repository the role runs in, or
//     the checkout a lane's worktree belongs to, or any git working tree
//     either lies in, lexically or through a symlink (a PATH entry into any
//     of them is repository content, never run);
//   - the environment is the parent's with every git repository-selection and
//     config-injection variable scrubbed (gitutil.ScrubbedEnv), so an inherited
//     GIT_DIR cannot aim the role's git at another repository, while the
//     person's own git identity and the harness's own credential variables
//     pass through untouched: abcd never logs a harness in; an adapter's own
//     sealing switches (seal) are set over whatever the parent holds for
//     them, so the parent cannot reopen what the adapter closes;
//   - stdin is the null device, the working directory is the repository (for
//     Exec, the directory its caller names);
//   - stdout and stderr are each bounded; a harness writing past the bound is
//     cut off and the run fails naming the bound;
//   - the child leads its own process group, and a run past its time, or one
//     whose context ends, is killed with that group through the pid this
//     handle holds: never a pattern, never another process;
//   - a model-matrix cell's child joins a group abcd's supervisor leads
//     instead (procgroup.Supervise), which ends the group with no word from
//     abcd once abcd is gone, however it ended, or once the longest the run
//     can last has passed;
//   - once the child has gone, what is left of its group is killed, and the
//     output is read, and any input still being written, for a bounded grace: a
//     process the child started that still holds either then has left the
//     group, and lives on, so the run says so (procResult.outputHeld,
//     OnOutputHeld). That is the known limit of killing a group: a process that
//     leaves it, and closes its output and its input, is neither reached nor
//     seen;
//   - an error is written by abcd and never carries the harness's output.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/needs"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/procgroup"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Output bounds. A transcript is the whole event stream of one role's run;
// stderr is diagnostics only.
const (
	defaultMaxStdout = 32 << 20
	defaultMaxStderr = 64 << 10
)

// pipeGrace is how long a run keeps reading output once the harness has exited
// or been killed and what is left of its group has been killed with it: only a
// descendant that left the group can hold the pipe open past that.
const pipeGrace = 5 * time.Second

// launcher starts one harness binary. Its fields are the seams the tests
// narrow; production uses defaultLauncher.
type launcher struct {
	lookPath func(string) (string, error)
	// reachedThrough is where a pinned harness was found on PATH, judged against the
	// repository as what lookPath answers is; "" for none.
	reachedThrough string
	maxStdout      int
	maxStderr      int
	// gateWaiting reports whether the process tree a run's harness leads
	// holds a waiter queued at abcd's load gate (queuedAtGate); nil asks
	// nothing, and the run's clock never stops. gatePoll is how often it is
	// asked; zero is gatePollInterval.
	gateWaiting func(pid int) bool
	gatePoll    time.Duration
	// supervised runs the harness in a group abcd's supervisor leads, so it
	// ends with abcd (cellAdapter).
	supervised bool
	// carry, when set, is all a launch carries of the parent's environment.
	carry func(env []string) []string
	// grace is how long the output is read once the group is killed; zero is
	// pipeGrace.
	grace time.Duration
	// stdoutTap, when set, is handed stdout as it is read, beside the bounded
	// buffer; it must never fail or wait (activityTap).
	stdoutTap io.Writer
	// gateBin is abcd's own admitted binary, set for a launch whose waiters
	// cannot judge the load gate themselves: the launch is named a gate
	// directory and it is served while the launch runs (gatedir.go). ""
	// serves none.
	gateBin string
	// stdin is what the program reads; nil is the null device.
	stdin io.Reader
	// heedStop starts no program once the context has ended. Without it one is
	// started and its group then ended, by when it may have read its input.
	heedStop bool
	// wrap, when set, puts the launch behind the fence (wrap.go).
	wrap wrapFunc
	// files are what a refusal for the fence names (fenceFiles).
	files fenceFiles
	// signsIn is a launch that signs in with the person's key, so a fenced one
	// is given that variable.
	signsIn bool
	// ended, when set, is called once a fenced launch has ended, before the
	// fence removes the launch's folders.
	ended func() error
}

// defaultLauncher is a harness's launcher: its clock stops while the role
// waits at the load gate (gatewait.go).
func defaultLauncher() launcher {
	return launcher{lookPath: exec.LookPath, maxStdout: defaultMaxStdout, maxStderr: defaultMaxStderr,
		gateWaiting: queuedAtGate}
}

// procResult is what one run produced.
type procResult struct {
	stdout, stderr []byte
	// said is abcd's own lines of the launch's gate, no part of stderr.
	said []string
	// overflow names the stream that passed its bound, "" when neither did.
	overflow string
	// exit is the process's status, -1 when it was killed or did not exit.
	exit int
	// silent is how long it had written nothing when it ended.
	silent time.Duration
	// outputHeld says a process the run started still held stdout or stderr
	// open, or the input unread, once the group was killed and the grace had
	// passed: it left the group, so the kill did not reach it, and it may still
	// be running.
	outputHeld bool
}

// heldKey is the context key OnOutputHeld sets.
type heldKey struct{}

// OnOutputHeld is ctx with held called for each launch run under it whose
// output a process it started still held open once its group was killed and
// the grace had passed (procResult.outputHeld). That process left the group
// and may outlive the launch. A process that closed its output first is never
// seen: this reads what holds the pipe, and fences nothing.
func OnOutputHeld(ctx context.Context, held func()) context.Context {
	return context.WithValue(ctx, heldKey{}, held)
}

// outputHeld tells the caller ctx carries (OnOutputHeld) that a launch's output
// was held.
func outputHeld(ctx context.Context) {
	if f, ok := ctx.Value(heldKey{}).(func()); ok {
		f()
	}
}

// admit resolves name on PATH and holds what it finds to the one judge of a
// program's copy (needs.Rule.Admit, extracted from here): refused when it is
// not absolute, when group or other can write it or a directory it is reached
// through (darwin's admin group aside), or when it lies inside any of repos
// (the directory the role runs in, and the checkout it belongs to), lexically,
// after symlink resolution, or where any link on its route really lies, as a
// link the repository holds does, reached through a directory link or sitting
// in the middle of a folder path.
func (l launcher) admit(runner, name string, repos ...string) (string, error) {
	p, err := l.lookPath(name)
	if err != nil {
		return "", failAt(ErrNotOnPath, runner, ReasonAbsent, "%s is not on PATH", name)
	}
	resolved, err := needs.Rule{Guards: repos, ReachedThrough: l.reachedThrough, Group: fileGroup}.Admit(p)
	if err == nil {
		return resolved, nil
	}
	var refused *needs.Refusal
	if !errors.As(err, &refused) {
		return "", failAt(ErrRefused, runner, ReasonAbsent, "%s could not be examined before it is run", name)
	}
	switch refused.Kind {
	case needs.Relative:
		return "", failAt(ErrRefused, runner, ReasonAbsent, "%s resolves to a relative path, which is never run", name)
	case needs.Unresolved, needs.Unreachable:
		return "", failAt(ErrNotOnPath, runner, ReasonAbsent, "%s does not resolve to a file", name)
	case needs.Writable:
		return "", failAt(ErrRefused, runner, ReasonAbsent, "%s, or a directory it is reached through, is one group or other can write, "+
			"so it is never run; chmod go-w it", name)
	case needs.Inside:
		return "", failAt(ErrRefused, runner, ReasonAbsent, "%s resolves inside the repository the role runs in or the checkout it belongs to; "+
			"a program there is repository content and is never run", name)
	}
	if refused.Cause != nil {
		return "", failAt(ErrRefused, runner, ReasonAbsent, "%s could not be examined before it is run: %v", name, refused.Cause)
	}
	return "", failAt(ErrRefused, runner, ReasonAbsent, "%s could not be examined before it is run", name)
}

// fileGroup reads the owning group of a stat result for the judge's darwin
// admin-group allowance; ok is false when the platform does not report one. A
// variable so a test can name a group it cannot chown to.
var fileGroup = func(fi os.FileInfo) (uint32, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return st.Gid, true
}

// run starts bin with args in dir and waits for it, at most timeout. seal is
// the adapter's KEY=value switches, set over the parent's. Nothing is started
// once ctx was ended over what the launch spends (SpendStop).
func (l launcher) run(ctx context.Context, runner, bin string, args, seal []string, dir string, timeout time.Duration) (_ procResult, err error) {
	if over := spendStopped(ctx); over != nil {
		return procResult{}, failAt(errors.Join(ErrNotStarted, ErrSpendCap), runner, ReasonFailed, "%s was not started: %s", filepath.Base(bin), over.Why)
	}
	// #nosec G204 -- bin is a fixed harness name resolved by admit (absolute,
	// outside the repository); args are a vector built by the adapter, never a
	// shell line.
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	env := gitutil.ScrubbedEnv()
	switch {
	case l.carry != nil:
		env = l.carry(env)
	case l.wrap != nil:
		// A fenced launch takes the person's environment by the walled list.
		env = fencedCarry(env, l.signsIn)
	}
	cmd.Env = sealedEnv(env, seal)
	if l.wrap != nil {
		// A fenced launch is named no gate directory but the one made for it.
		cmd.Env = sealedEnv(cmd.Env, []string{GateDirEnv})
	}
	var gate *GateServer
	if l.gateBin != "" {
		// A fenced launch may write no shared temporary folder, so its gate
		// directory is made below abcd's home.
		in, err := "", error(nil)
		if l.wrap != nil {
			var home string
			if home, err = gitutil.AccountHome(); err == nil {
				in, err = fence.NewGateParent(home)
			}
		}
		var g *GateServer
		if err == nil {
			g, err = newGateServerIn(in, l.gateBin, dir, lastEnv(cmd.Env, StageWritesEnv))
		}
		if err != nil {
			if l.wrap != nil {
				// A fenced launch's gate is part of its fence, so it is fenced and
				// takes no other route.
				return procResult{}, notFenced(l.files, runner, fmt.Errorf("the gate directory of %s could not be made: %w", filepath.Base(bin), err))
			}
			return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s was not started, since its gate directory could not be made", filepath.Base(bin))
		}
		// Closed on every way out; a run that ends says when the directory
		// stayed.
		defer func() { _ = g.Close() }()
		gate, cmd.Env = g, sealedEnv(cmd.Env, []string{GateDirEnv + "=" + g.Dir()})
	}
	// wrapped and up say whether this launch is fenced, and whether its fence
	// went up (fence.Command.Up).
	wrapped, up := false, func() bool { return false }
	if l.wrap != nil {
		fenced, werr := l.wrap(append([]string{bin}, args...), cmd.Env, gate)
		if werr != nil {
			return procResult{}, notFenced(l.files, runner, fmt.Errorf("%s could not be fenced: %w", filepath.Base(bin), werr))
		}
		wrapped = true
		if fenced.Up != nil {
			up = fenced.Up
		}
		// However the launch ends, what it left is taken first and the fence's
		// folders are removed after. Where the fence did not go up there is
		// nothing to take: nothing was started, or what had started was ended
		// as it did.
		defer func() {
			if l.ended != nil && up() {
				if eerr := l.ended(); eerr != nil {
					err = errors.Join(fail(runner, ReasonInvalid, "%s", termsafeError(eerr)), err)
				}
			}
			if fenced.Cleanup != nil {
				// A folder it could not remove is said to the person (wrap.go),
				// names its owner and is step 23's to sweep.
				_ = fenced.Cleanup()
			}
		}()
		cmd = exec.Command(fenced.Argv[0], fenced.Argv[1:]...)
		cmd.Dir, cmd.Env = dir, fenced.Env
	}
	var out, errb bytes.Buffer
	ow := &bounded{w: &out, remaining: l.maxStdout}
	ew := &bounded{w: &errb, remaining: l.maxStderr}
	// The pipes are this run's own, read and written here, so Wait returns when
	// the child does and both are timed from the group's kill (awaitEOF).
	outR, outW, err := os.Pipe()
	if err != nil {
		return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s could not be started", filepath.Base(bin))
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		closeAll(outR, outW)
		return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s could not be started", filepath.Base(bin))
	}
	// Stdin is the null device for every harness but codex, whose launch line
	// takes its request there. A nil file is left nil, and closes as nothing.
	var inR, inW *os.File
	if l.stdin != nil {
		if inR, inW, err = os.Pipe(); err != nil {
			closeAll(outR, outW, errR, errW)
			return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s could not be started", filepath.Base(bin))
		}
		cmd.Stdin = inR
	}
	cmd.Stdout = outW
	cmd.Stderr = errW
	group := ownGroup(cmd)
	if l.supervised {
		if group, err = supervisedGroup(ctx, cmd, timeout); err != nil {
			closeAll(outR, outW, errR, errW, inR, inW)
			return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s was not started, since its process group could not be held to abcd: %s",
				filepath.Base(bin), err)
		}
	}
	// The last look before the fork, so nothing abcd does comes between a stop
	// and the start it should have prevented.
	if l.heedStop && ctx.Err() != nil {
		group.end()
		closeAll(outR, outW, errR, errW, inR, inW)
		return procResult{}, failAt(errors.Join(ErrNotStarted, ctx.Err()), runner, ReasonFailed,
			"the launch was stopped before %s was started", filepath.Base(bin))
	}
	// Read before the start returns: a process's start is when it forked, and
	// Start returns only once exec has, which can take seconds.
	forked := time.Now()
	err = cmd.Start()
	// The child holds its own copies; the parent's would keep the pipes open.
	closeAll(outW, errW, inR)
	if err != nil {
		group.end()
		closeAll(outR, errR, inW)
		if wrapped {
			return procResult{}, notFenced(l.files, runner, fmt.Errorf("the fence's own program could not be started for %s", filepath.Base(bin)))
		}
		return procResult{}, failAt(ErrNotStarted, runner, ReasonFailed, "%s could not be started", filepath.Base(bin))
	}
	var outSink io.Writer = ow
	if l.stdoutTap != nil {
		outSink = io.MultiWriter(ow, l.stdoutTap)
	}
	var reads sync.WaitGroup
	reads.Go(func() { _, _ = io.Copy(outSink, outR) })
	reads.Go(func() { _, _ = io.Copy(ew, errR) })
	if inW != nil {
		// A program that ends without reading it all breaks the pipe, which is
		// no fault of the run's.
		reads.Go(func() {
			_, _ = io.Copy(inW, l.stdin)
			_ = inW.Close()
		})
	}
	read := make(chan struct{})
	go func() { reads.Wait(); close(read) }()
	// The group is tracked until its leader is waited for, so a pause of the
	// drive stops it too (procgroup.SignalLed, iss-2612080850202953).
	forget := group.track()
	launchStarted(ctx, cmd.Process.Pid, forked)
	if gate != nil {
		gate.Serve(cmd.Process.Pid, forked)
	}
	// The clock stands still while the harness's tree waits at the load gate
	// (gatewait.go): each look that finds a waiter queued moves the deadline
	// by the time since the last look, up to gateCredit.
	deadline := time.Now().Add(timeout)
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var looks <-chan time.Time
	if l.gateWaiting != nil {
		every := l.gatePoll
		if every <= 0 {
			every = gatePollInterval
		}
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		looks = ticker.C
	}
	lastLook := time.Now()
	var waited time.Duration
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		// Between Wait reaping the leader and forget, procgroup.SignalLed
		// may still send to what is left of its group, as KillLeft does.
		forget()
		done <- err
	}()
	var werr error
	killed, why := "", ErrKilled
wait:
	for {
		select {
		case werr = <-done:
			break wait
		case at := <-looks:
			d := at.Sub(lastLook)
			lastLook = at
			if left := gateCredit(timeout) - waited; left > 0 && (l.gateWaiting(cmd.Process.Pid) || gate.Queued()) {
				d = min(d, left)
				waited += d
				deadline = deadline.Add(d)
				timer.Reset(time.Until(deadline))
			}
		case <-timer.C:
			killed = fmt.Sprintf("did not finish within the time allowed (%s)", timeout)
			if waited > 0 {
				killed = fmt.Sprintf("did not finish within the time allowed (%s, and %s it waited at the load gate)",
					timeout, waited.Round(time.Second))
			}
			break wait
		case <-ctx.Done():
			killed = "was stopped: the run it belongs to ended"
			if over := spendStopped(ctx); over != nil {
				killed, why = "was ended: "+over.Why, errors.Join(ErrKilled, ErrSpendCap)
			}
			break wait
		}
	}
	if killed != "" {
		group.kill()
		<-done
	}
	// Nothing the harness started outlives it in its group, however it ended.
	group.end()
	grace := l.grace
	if grace <= 0 {
		grace = pipeGrace
	}
	held := awaitEOF(read, grace, outR, errR, inW)
	closed := gate.Close()
	res := procResult{stdout: out.Bytes(), stderr: errb.Bytes(), exit: -1,
		silent: time.Since(latest(forked, ow.last, ew.last)), outputHeld: held}
	if held {
		outputHeld(ctx)
	}
	var ee *exec.ExitError
	switch {
	case killed != "":
	case werr == nil:
		res.exit = 0
	case errors.As(werr, &ee):
		res.exit = ee.ExitCode()
	}
	switch {
	case ow.overflowed:
		res.overflow = "stdout"
	case ew.overflowed:
		res.overflow = "stderr"
	}
	// What abcd says of the gate is its own, apart from what the harness wrote
	// and past its bound.
	res.said = gate.saidLines(closed)
	name := filepath.Base(bin)
	// A fence that did not report itself up is a refusal of its own, which takes
	// no other route, whatever the wrapper's exit and whatever was printed. A
	// run that is ending keeps its own reason.
	if wrapped && ctx.Err() == nil && !up() {
		return res, fenceDown(l.files, runner, name, res.stderr)
	}
	switch {
	case killed != "":
		what := "its process group was killed"
		if held {
			what += ", and a process it started had left its group and may still be running"
		}
		return res, failAt(why, runner, ReasonFailed, "%s %s; %s", name, killed, what)
	case res.overflow != "":
		fl := fail(runner, ReasonFailed, "%s wrote past the %s bound (%d bytes); the rest was discarded",
			name, res.overflow, l.bound(res.overflow))
		fl.Cut = res.overflow == "stdout"
		return res, fl
	case held && werr == nil:
		return res, fail(runner, ReasonFailed, "%s exited, but a process it started left its group and held its output or its input", name)
	case werr != nil:
		if errors.As(werr, &ee) {
			return res, fail(runner, ReasonFailed, "%s exited with status %d", name, ee.ExitCode())
		}
		return res, fail(runner, ReasonFailed, "%s did not complete", name)
	}
	return res, nil
}

// backstopMargin is how long past the longest a supervised run can last its
// supervisor waits before it ends the group itself: long enough that abcd's own
// kill, which says why, always comes first while abcd lives.
const backstopMargin = 30 * time.Second

// backstopFor is when the supervisor of a run bounded by timeout ends its group
// with no word from abcd: past the longest the load gate lets the run last
// (LongestRun), never at timeout itself, which would end a run that waited there.
func backstopFor(timeout time.Duration) time.Duration { return LongestRun(timeout) + backstopMargin }

// runGroup is the process group a launch runs its child in.
type runGroup struct {
	// track records the group while the child runs, for a pause (Track).
	track func() (forget func())
	// kill kills the group whole while the child may still run.
	kill func()
	// end kills what is left of the group once the child has gone, or never
	// started.
	end func()
}

// ownGroup makes cmd lead a group of its own, killed through the pid cmd's
// handle holds.
func ownGroup(cmd *exec.Cmd) runGroup {
	procgroup.Lead(cmd)
	return runGroup{
		track: func() func() { return procgroup.Track(cmd.Process.Pid) },
		// The child is not yet reaped, so the group id is still its own.
		kill: func() { _ = procgroup.Kill(cmd) },
		end:  func() { procgroup.KillLeft(cmd) },
	}
}

// supervisedGroup makes cmd join a group abcd's supervisor leads, its backstop
// past the longest a run of timeout can last (backstopFor). The child stays this
// process's own, so its start, its status, its output and its environment are
// read and given as any other run's.
func supervisedGroup(ctx context.Context, cmd *exec.Cmd, timeout time.Duration) (runGroup, error) {
	sup, err := procgroup.Supervise(ctx, backstopFor(timeout))
	if err != nil {
		return runGroup{}, err
	}
	sup.Take(cmd)
	return runGroup{
		// The supervisor tracks its own group.
		track: func() func() { return func() {} },
		// A child that does not lead its group can leave it, so it is killed
		// through its own handle as well.
		kill: func() { sup.End(); _ = cmd.Process.Kill() },
		end:  sup.End,
	}, nil
}

// awaitEOF waits up to grace for a run's pipes to reach their end, which they
// do once every process holding them has gone, and reports whether one was
// still open then. read is closed when both reads, and the write of the input
// where there is one, have ended. The pipes are closed and all of them finished
// either way, so nothing writes the run's buffers after it returns.
func awaitEOF(read <-chan struct{}, grace time.Duration, pipes ...*os.File) bool {
	timer := time.NewTimer(grace)
	defer timer.Stop()
	held := false
	select {
	case <-read:
	case <-timer.C:
		select {
		case <-read:
		default:
			held = true
		}
	}
	// A pipe of os.Pipe is pollable, so its close ends a read or a write waiting
	// on it.
	closeAll(pipes...)
	<-read
	return held
}

// closeAll closes each file, ignoring the errors: a pipe end's close has
// nothing to report that the run acts on.
func closeAll(files ...*os.File) {
	for _, f := range files {
		_ = f.Close()
	}
}

// The launch stages a Failure can name through errors.Is: the program was not
// found, it was found and refused, or it was admitted and could not start.
// ErrKilled names a run that started and was killed, past its time or when
// the run it belongs to ended (iss-2611021751406429): its work may stand in
// its working tree, and what it spent shows only in its transcript. Every
// other failure (a non-zero exit, an overrun bound) is none of them.
var (
	ErrNotOnPath  = errors.New("not on PATH")
	ErrRefused    = errors.New("refused before it is run")
	ErrNotStarted = errors.New("could not be started")
	ErrKilled     = errors.New("killed")
)

// Command is one program found on PATH that another package runs under this
// file's discipline: the one launch primitive abcd has for a vendor binary,
// so a second copy of the admission, the group kill and the bounds is never
// written. Zero output bounds take a harness's own.
type Command struct {
	// Name is the program's fixed name, looked up on PATH; a name carrying a
	// path separator is refused, so no caller can point Exec at a file.
	Name string
	// Args is the argument vector, never a shell line.
	Args []string
	// Dir is the working directory the program runs in; empty runs it at the
	// file-system root, never in the caller's directory, which for abcd is
	// usually a project whose settings a vendor binary must not read.
	Dir string
	// Guards are the folders a program resolving inside is refused from,
	// lexically or through a link: repository content is never run. A caller
	// running in or for a project passes it here; Exec cannot know it.
	Guards []string
	// Env changes the environment the program is given: a KEY=value entry sets
	// the key, a bare name takes it out.
	Env []string
	// Timeout bounds the run; past it the program's group is killed. A
	// command without one is never run.
	Timeout time.Duration
	// MaxStdout and MaxStderr bound each stream; past either the run fails.
	MaxStdout, MaxStderr int
}

// Output is what an Exec run wrote, each stream up to its bound.
type Output struct {
	Stdout, Stderr []byte
}

// Exec admits c.Name exactly as a harness is admitted (admit) and runs it
// exactly as a harness is run (run): the scrubbed environment, the null
// device on stdin, the bounds, and the process group killed through this
// handle at the timeout or when ctx ends. A failure is a *Failure, whose
// errors.Is names the stage for ErrNotOnPath, ErrRefused and ErrNotStarted;
// the output is returned whenever the program produced some. Its clock never
// stops: the load gate's credit is a role's (gatewait.go), and c.Timeout is
// the caller's own bound.
func Exec(ctx context.Context, c Command) (Output, error) {
	l := defaultLauncher()
	l.gateWaiting = nil
	if c.MaxStdout > 0 {
		l.maxStdout = c.MaxStdout
	}
	if c.MaxStderr > 0 {
		l.maxStderr = c.MaxStderr
	}
	if c.Timeout <= 0 {
		return Output{}, fail(c.Name, ReasonFailed, "%s was given no time bound, so it is never run", c.Name)
	}
	if c.Name == "" || filepath.Base(c.Name) != c.Name {
		return Output{}, failAt(ErrRefused, c.Name, ReasonAbsent, "%s is not a fixed program name looked up on PATH, so it is never run", c.Name)
	}
	dir := c.Dir
	if dir == "" {
		dir = string(filepath.Separator)
	}
	bin, err := l.admit(c.Name, c.Name, c.Guards...)
	if err != nil {
		return Output{}, err
	}
	res, err := l.run(ctx, c.Name, bin, c.Args, c.Env, dir, c.Timeout)
	return Output{Stdout: res.stdout, Stderr: res.stderr}, err
}

// Admit resolves a fixed program name on PATH and holds what it finds to the
// rule Exec admits a program by: absolute, neither it nor a directory it is
// reached through writable by group or other, and outside guards. It is for a
// caller that must attach the person's terminal to the program, which Exec
// never does; such a caller runs it with the environment Exec gives
// (gitutil.ScrubbedEnv).
func Admit(name string, guards ...string) (string, error) {
	if name == "" || filepath.Base(name) != name {
		return "", failAt(ErrRefused, name, ReasonAbsent, "%s is not a fixed program name looked up on PATH, so it is never run", name)
	}
	return defaultLauncher().admit(name, name, guards...)
}

// stageEnvExtra are further variables a walled launch carries: only a test's
// stand-in harness needs any.
var stageEnvExtra []string

// stageEnvNames are what a walled launch carries of the parent's environment:
// the harness's own needs, a shell's, and a build's. Nothing else passes.
var stageEnvNames = []string{
	"PATH", "HOME", "USER", "LOGNAME", "SHELL", "TMPDIR", "TERM", "TZ", "LANG",
	"LC_ALL", "LC_COLLATE", "LC_CTYPE", "LC_MESSAGES", "LC_MONETARY", "LC_NUMERIC", "LC_TIME",
	"NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE", "SSL_CERT_DIR",
	"GOROOT", "GOFLAGS", "GOPRIVATE", "GONOSUMDB", "GONOPROXY", "GOTOOLCHAIN", "GOMAXPROCS",
}

// stageProxyNames are carried with any credentials in their URLs taken out.
var stageProxyNames = []string{"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy"}

// stageEnv is what a walled launch carries of env, and what a model-matrix
// cell does beside its route's key (cellEnv).
func stageEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		switch {
		case slices.Contains(stageProxyNames, k):
			if clean, ok := proxyWithoutCredentials(v); ok {
				out = append(out, k+"="+clean)
			}
		case k == "GOPROXY":
			if clean, ok := proxyListWithoutCredentials(v); ok {
				out = append(out, k+"="+clean)
			}
		case slices.Contains(stageEnvNames, k) || slices.Contains(stageEnvExtra, k):
			out = append(out, kv)
		}
	}
	return out
}

// proxyWithoutCredentials is a proxy value with its URL's credentials removed; ok
// is false for a value that holds some in a shape that cannot be taken apart.
func proxyWithoutCredentials(v string) (string, bool) {
	if !strings.Contains(v, "@") {
		return v, true
	}
	u, err := url.Parse(v)
	if err != nil || u.User == nil {
		return "", false
	}
	u.User = nil
	return u.String(), true
}

// proxyListWithoutCredentials is a Go proxy list, whose entries a comma or a bar
// separates, with each entry's credentials taken out.
func proxyListWithoutCredentials(v string) (string, bool) {
	var b strings.Builder
	start := 0
	for i := 0; i <= len(v); i++ {
		if i < len(v) && v[i] != ',' && v[i] != '|' {
			continue
		}
		clean, ok := proxyWithoutCredentials(v[start:i])
		if !ok {
			return "", false
		}
		b.WriteString(clean)
		if i < len(v) {
			b.WriteByte(v[i])
		}
		start = i + 1
	}
	return b.String(), true
}

// stageShellNames are what the harness and the shell itself add to a stage's
// shell, beside what it carries.
var stageShellNames = []string{"PWD", "OLDPWD", "SHLVL", "_", "CLAUDECODE", "AI_AGENT", "GIT_EDITOR", "COREPACK_ENABLE_AUTO_PIN",
	"NoDefaultCurrentDirectoryInExePath", "__CF_USER_TEXT_ENCODING", "GOCACHE", "GOMODCACHE", "GOPATH", "GOBIN", "GOPROXY", abcdhome.PersonHomeEnv,
	stageUpdatesOff}

// stageShellUnset are what a stage's shell file takes back out of what the harness
// starts the shell with: the walled directory, under each name it goes by, the file the
// run proved and the harness's messaging variables. The hooks and the approver read their
// own environment and flags, not the shell's. These stay outside what a stage's shell may
// hold.
var stageShellUnset = []string{"CLAUDE_CONFIG_DIR", StageProtectEnv, StageHarnessEnv, "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET"}

// harnessSecretWords are what a word of a name under the harness's prefix may not end in,
// one or many, so a joined or plural spelling reads as the plain one. The prefix stays open
// because each harness release adds names of its own, and a stage holding a new setting
// costs nothing; a new name of one of these shapes stops the drive and says the version.
var harnessSecretWords = []string{"TOKEN", "OAUTH", "KEY", "SECRET", "PASSWORD", "PASSWD", "PASSPHRASE", "CREDENTIAL", "CREDENTIALS", "CREDS",
	"AUTH", "AUTHENTICATE", "AUTHENTICATION", "AUTHORIZATION", "COOKIE", "GRANT", "SOCKET", "SOCK", "JWT", "BEARER"}

// harnessPlainPlurals are words that read as a plural of those and mean something else
// in the harness's own names: how many tokens a model may use, and the proxy protocol.
var harnessPlainPlurals = []string{"TOKENS", "SOCKS"}

// stageShellSecret reports whether name reads as a credential or a socket: one abcd
// knows, or one under the harness's prefix with a word of that shape.
func stageShellSecret(name string) bool {
	if slices.Contains(credentialVars, name) {
		return true
	}
	rest, ok := strings.CutPrefix(name, "CLAUDE_")
	if !ok {
		return false
	}
	return slices.ContainsFunc(strings.Split(rest, "_"), func(word string) bool {
		plural := strings.TrimSuffix(word, "S")
		if slices.Contains(harnessPlainPlurals, word) {
			plural = word
		}
		return slices.ContainsFunc(harnessSecretWords, func(secret string) bool {
			return strings.HasSuffix(word, secret) || strings.HasSuffix(plural, secret)
		})
	})
}

// stageShellAllowed reports whether a stage's shell may hold the variable name.
func stageShellAllowed(name string) bool {
	if stageShellSecret(name) || slices.Contains(stageShellUnset, name) {
		return false
	}
	return slices.Contains(stageEnvNames, name) || slices.Contains(stageProxyNames, name) || slices.Contains(stageShellNames, name) ||
		strings.HasPrefix(name, "CLAUDE_") || strings.HasPrefix(name, "ABCD_STAGE_")
}

// sealedEnv is env with every key seal names removed, then each of seal's
// KEY=value entries appended: one entry per switch, the adapter's value. A
// bare name in seal takes the variable out and sets nothing.
func sealedEnv(env, seal []string) []string {
	if len(seal) == 0 {
		return env
	}
	set := map[string]bool{}
	for _, kv := range seal {
		k, _, _ := strings.Cut(kv, "=")
		set[k] = true
	}
	out := make([]string, 0, len(env)+len(seal))
	for _, kv := range env {
		if k, _, _ := strings.Cut(kv, "="); !set[k] {
			out = append(out, kv)
		}
	}
	for _, kv := range seal {
		if strings.Contains(kv, "=") {
			out = append(out, kv)
		}
	}
	return out
}

func (l launcher) bound(stream string) int {
	if stream == "stderr" {
		return l.maxStderr
	}
	return l.maxStdout
}

// bounded keeps at most remaining bytes and drops the rest without failing the
// writer, recording that it dropped some.
type bounded struct {
	w          *bytes.Buffer
	remaining  int
	overflowed bool
	// last is when anything was last written, the zero time for nothing yet.
	last time.Time
}

// latest is the latest of times.
func latest(times ...time.Time) time.Time {
	var at time.Time
	for _, t := range times {
		if t.After(at) {
			at = t
		}
	}
	return at
}

func (b *bounded) Write(p []byte) (int, error) {
	b.last = time.Now()
	n := len(p)
	k := n
	if k > b.remaining {
		k = b.remaining
		b.overflowed = true
	}
	if k > 0 {
		b.w.Write(p[:k])
		b.remaining -= k
	}
	return n, nil
}

// stderrMarker is the line a transcript's stderr follows.
const stderrMarker = "== abcd runner: the harness's stderr =="

// SaidMarker is the line abcd's own lines of a launch follow in a transcript.
// The harness's event stream and its stderr end before it.
const SaidMarker = "== abcd runner: abcd's own lines =="

// transcript is what a run's record keeps: the event stream, then the
// harness's stderr under a marker line when it wrote any, then abcd's own lines
// under theirs when there are any. The store redacts it on write.
func (r procResult) transcript() []byte {
	out := belowSaidMarker(r.stdout)
	if len(r.stderr) == 0 && len(r.said) == 0 {
		return out
	}
	var b bytes.Buffer
	b.Write(out)
	// Each marker opens with "==", never a "---" run, so no frontmatter reader
	// takes it for a block delimiter.
	mark := func(marker string) {
		if n := b.Len(); n > 0 && b.Bytes()[n-1] != '\n' {
			b.WriteByte('\n')
		}
		b.WriteString(marker + "\n")
	}
	if len(r.stderr) > 0 {
		mark(stderrMarker)
		b.Write(belowSaidMarker(r.stderr))
	}
	if len(r.said) > 0 {
		mark(SaidMarker)
		for _, line := range r.said {
			b.WriteString(line + "\n")
		}
	}
	return b.Bytes()
}

// belowSaidMarker is text of the harness's in which nothing reads as
// SaidMarker to a person. No character a terminal or an editor may act on
// stands in it as it is (actedOn), a line's end and a tab aside, and a line
// that holds the marker once its terminal codes and hidden characters are
// dropped is quoted. A line that is one JSON object, as the event stream's
// are, keeps its meaning (eventLine): what it holds stands within its own
// quotes, and the stream's readers take it whole.
func belowSaidMarker(text []byte) []byte {
	var out bytes.Buffer
	for len(text) > 0 {
		line := text
		if i := bytes.IndexByte(text, '\n'); i >= 0 {
			line = text[:i+1]
		}
		text = text[len(line):]
		if event, ok := eventLine(line); ok {
			out.Write(event)
			continue
		}
		said, end := line, ""
		for _, e := range []string{"\r\n", "\n"} {
			if cut, ok := bytes.CutSuffix(line, []byte(e)); ok {
				said, end = cut, e
				break
			}
		}
		if readsAsSaidMarker(said) {
			out.WriteString("> ")
		}
		out.Write(escaped(said))
		out.WriteString(end)
	}
	return out.Bytes()
}

// escapeCode is a terminal's control sequence: a CSI or an OSC one, or a short
// escape.
var escapeCode = regexp.MustCompile("\x1b(\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(\x07|\x1b\\\\)?|[ -/]*[0-~])|\u009b[0-?]*[ -/]*[@-~]")

// eventLine reports whether line is one JSON object, as the event stream's are,
// and gives it as the transcript keeps it: a character of one of its strings a
// terminal or an editor may act on is written as its escape, and a carriage
// return between its values as a space, which mean the same.
func eventLine(line []byte) ([]byte, bool) {
	// JSON's own whitespace alone stands aside: a line holding another beside
	// the object is not one object, and is escaped whole.
	object := bytes.Trim(line, " \t\r\n")
	if len(object) <= 1 || object[0] != '{' || !json.Valid(object) {
		return nil, false
	}
	at := bytes.Index(line, object)
	kept := append(slices.Clone(line[:at]), escaped(bytes.ReplaceAll(object, []byte("\r"), []byte(" ")))...)
	return append(kept, line[at+len(object):]...), true
}

// actedOn reports whether a terminal or an editor may act on r rather than show
// it: a control character, a Unicode line or paragraph separator, or one
// termsafe calls hidden.
func actedOn(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' || termsafe.IsHidden(r)
}

// escaped is text with each character actedOn names written as its JSON escape,
// a tab and a newline aside. Every other byte stays as it is.
func escaped(text []byte) []byte {
	out := make([]byte, 0, len(text))
	for len(text) > 0 {
		r, n := utf8.DecodeRune(text)
		switch {
		case r == '\t' || r == '\n' || !actedOn(r):
			out = append(out, text[:n]...)
		case r > 0xffff:
			high, low := utf16.EncodeRune(r)
			out = fmt.Appendf(out, `\u%04x\u%04x`, high, low)
		default:
			out = fmt.Appendf(out, `\u%04x`, r)
		}
		text = text[n:]
	}
	return out
}

// readsAsSaidMarker reports whether a person would find SaidMarker in line,
// with its escape sequences read as a terminal reads them or shown as text.
func readsAsSaidMarker(line []byte) bool {
	// The marker has four of these, and no dropping of characters adds one.
	if bytes.Count(line, []byte("=")) < strings.Count(SaidMarker, "=") {
		return false
	}
	marker := []byte(SaidMarker)
	return bytes.Contains(seen(escapeCode.ReplaceAll(line, nil)), marker) || bytes.Contains(seen(line), marker)
}

// seen is line without its control, format and hidden characters, every space
// in it a plain one.
func seen(line []byte) []byte {
	return bytes.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), unicode.Is(unicode.Variation_Selector, r), termsafe.IsHidden(r):
			return -1
		}
		return r
	}, line)
}
