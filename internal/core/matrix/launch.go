package matrix

// launch.go launches a runner cell's copies (spc-2610161949559050 step 11,
// acceptance criteria 9 and 10; dcn-2611251746554510). A consented run hands
// every runner cell's copy off awaiting its runner (handoff.go); the launch
// dispatches the cell's runner directly in the copy's clone, in the runners'
// cell mode, on the blind brief a host cell's copy is made from, so within a
// task the cells differ only by model and harness. It does not go through the
// build loop's trial mode, whose lane worktree sits outside the clone that the
// compliance check, the review and the check collection read.
//
// The trust boundary: the launch starts a model's harness on this machine,
// in a clone of the frozen commit, writing outside every working tree.
//
//   - Each try is one launch through runner.Dispatcher, whose launcher starts
//     the harness in a process group abcd's supervisor leads (procgroup) and, at
//     its bound or when the launch's context ends, kills that group whole
//     through the pid its handle holds: never a pattern, never another process.
//     The supervisor ends the group with no word from abcd once abcd is gone,
//     killed outright included, and once the longest the load gate lets the
//     copy run has passed. Every group is written to the run's records while it
//     lives (groups.go). A process that leaves its group is out of every kill's
//     reach: the known limit, named where its output shows it.
//   - The cell's route is placed as the implementer's for this launch alone
//     (runner.Config.OverrideCell, under the run the person recorded, which the
//     shell guard keeps to them: abcd-lab-matrix-approve), and the cell's
//     source and pin are read again and held to the run's record, so a copy
//     never runs on a pin the person did not consent to.
//   - The harness's environment is a named list and its own route's key
//     (runner's cellenv.go), and nothing else the person's shell holds.
//   - Nothing stands in for the cell's runner: a runner that fails, refuses or
//     answers unparsably is the cell's failure, with no fallback receipt and no
//     host dispatch; a copy something apart from its model refused or ended is
//     recorded as not started, never scored, and one whose provider was down
//     before it began is retried on the same pin first (runCopy).
//   - A host cell's copy and a refused cell's copy are never launched, and a
//     provider-bound clone passes the launch bundle's scan again just before
//     its runner starts.
//   - A metered copy is launched only while the spending cap's remainder, less
//     what the copies in flight hold, covers its declared cost, and is ended
//     once what they spend reaches the cap (spending.go); the remainder is
//     reckoned from the run's records (newSpendBudget), and one launch per run
//     runs at a time, holding the run's launch lock.
//   - The brief and the receipt sit in a third store, the hand-off store
//     (handoffStore), outside the clone, the clone store and the lab state,
//     each copy's in a folder named by its alias; the compliance check treats a
//     path in that store outside the copy's own folder as a read outside its
//     copy (own_copy_only).
//   - Each copy is claimed once, by a file created exclusively in its folder,
//     so two launches never run one copy, and its launch is recorded beside
//     its hand-off, once as it begins and once as it ends (launchRel), never
//     over it; a stop ends the launch as the run's
//     error, never as the copy's score, and leaves the copy interrupted, never
//     launched again, since its clone holds what the runner left.
//   - What the copy hands back (its receipt or its answer) is untrusted input,
//     read through an os.Root of its folder within a bound, and a trial is
//     written through the same compliance check and secret screen as a host
//     copy's. A made code copy whose task's hidden tests the run placed is
//     scored by abcd's own run of them as its launch ends, in an export of the
//     tree read before its compliance check (hiddenrun.go), never by its
//     runner's word or the host's.
//   - The copies are made in lanes (lanes.go): the local models' one at a time,
//     and beside them each remote route's, one at a time too.
//   - A copy runs for the limit an experiment chose for each copy, else for its
//     runner's own, and one that reaches it is ended alone, as its model's
//     failure.
//   - The run's local cells are served by one local inference server at a
//     time (localserver.go): a local cell's copies run while its server
//     serves, and another local cell's wait until those have ended and the
//     server is stopped. The server's command is read from the person's
//     machine layer alone (runner.Config.LocalServer), no server starts
//     without the load cap the person consented to, and whatever server runs
//     is stopped however the launch ends.
//
// The runners' live proof is still owed, so this is tested against a fake
// runner with no network, and the report says so among its limitations.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// handoffDirName is the folder in the account's abcd home every repository's
// hand-off store sits in.
const handoffDirName = "matrix-handoff"

// handoffStore is where the repository with root commit rootSHA keeps its
// launched copies' briefs and receipts: under the account's abcd home, beside
// the clone store and the labs and inside neither.
func handoffStore(home, rootSHA string) string { return abcdhome.Path(home, handoffDirName, rootSHA) }

// handoffDir is the folder of run's copy made under alias, in store: the run's
// id and the alias, and nothing of the copy's task or cell.
func handoffDir(store, run, alias string) string { return filepath.Join(store, run, alias) }

// The files of a copy's folder in the hand-off store.
const (
	launchBriefName   = "brief.md"
	launchClaimName   = "launch.claim"
	launchReceiptName = "receipt.json"
	launchDocName     = "document.md"
)

// The run's own files in the hand-off store: the lock one launch of the run
// holds for as long as it runs, and who holds it.
const (
	launchLockName   = "launch.lock"
	launchHolderName = "launch.holder"
)

// launchLockWait is how long a launch waits for its run's lock before it is
// refused: long enough for a reader that only looked at the lock to let it go.
const launchLockWait = time.Second

// ErrLaunchHeld is a launch refused because another launch of its run holds
// the run's lock: one launch per run at a time (exit 3).
var ErrLaunchHeld = errors.New("another launch of the run holds it")

// launchLockPath is run's launch lock in the hand-off store.
func launchLockPath(store, run string) string { return filepath.Join(store, run, launchLockName) }

// runLockHeld reports whether a launch holds the lock at lock now: free where
// its folder was never made or the lock is taken and given back at once, held
// where it is taken, and held where it cannot be judged.
func runLockHeld(lock string) bool {
	if !fsutil.IsRealDir(filepath.Dir(lock)) {
		return false
	}
	err := fsutil.WithFileLock(lock, 0, func() error { return nil })
	return err != nil && !errors.Is(err, fs.ErrNotExist)
}

// receiptName is the file a copy of kind hands its answer back in: a writing
// copy's document, and every other copy's receipt or findings.
func receiptName(kind TaskKind) string {
	if kind == KindWriting {
		return launchDocName
	}
	return launchReceiptName
}

// launchTools are what a launched copy's runner grants without a prompt: the
// tools the build loop's implementer is granted.
var launchTools = []string{"Read", "Edit", "Write", "Bash", "Grep", "Glob"}

// maxLaunchReceiptBytes bounds what a launched copy hands back: a writing
// copy's document or a check copy's findings, or a code copy's receipt.
const maxLaunchReceiptBytes = maxCheckAnswerBytes

// outageWaitStep is the wait before a copy's second try on its pin while its
// provider is down; each later try waits as many steps as tries before it.
const outageWaitStep = 30 * time.Second

// LaunchedCopy is how one copy's launch came out: its hand-off's state once
// the launch ended, its trial's status where one is written, and why.
type LaunchedCopy struct {
	Key   TrialKey     `json:"key"`
	State HandOffState `json:"state"`
	// Status is the copy's trial's status, "" where no trial is written: a
	// code copy awaiting its hidden tests' result, a copy the launch did not
	// start, and one it did not finish.
	Status TrialStatus `json:"status,omitempty"`
	Reason string      `json:"reason"`
	// idle says the copy did not run and its model never began, so it spent
	// nothing.
	idle bool
}

// LaunchResult is one launch of a run's runner cells' copies.
type LaunchResult struct {
	Run    string         `json:"run"`
	Copies []LaunchedCopy `json:"copies"`
	// CapReached says the run's spending cap ended a copy, or kept one or a
	// judge's answer from being started.
	CapReached bool `json:"cap_reached,omitempty"`
	// Sized is each code task's repeats past the pilot, which the front door
	// sizes once a launch has written its copies (SizeRepeats).
	Sized []TaskSizing `json:"sized,omitempty"`
	// Judges is each runner judge cell's answer the launch asked for, once
	// its copies were made (judge.go), or beside them for an experiment's
	// reviews (reviews.go).
	Judges []JudgeAnswer `json:"judges,omitempty"`
	// Undrawn is each task whose review an experiment's launch could not draw.
	Undrawn []UndrawnReview `json:"undrawn,omitempty"`
	// Bundled is each scored copy's clone as the front door's sweep left it
	// once the launch ended (BundleScored).
	Bundled []BundledCopy `json:"bundled,omitempty"`
	// Again is the tries a resume made again in a fresh copy, because the copy
	// before was cut short (resume.go).
	Again []TrialKey `json:"made_again,omitempty"`
	// Scored is the tries a resume scored itself, under the run's lock: copies
	// whose runner had finished and whose check had not reached an outcome. Unscored
	// is those it could not score unattended, which keep their clones.
	Scored   []TrialKey `json:"scored_by_resume,omitempty"`
	Unscored []TrialKey `json:"unscored,omitempty"`
	// Load is the peaks of what an experiment's run recorded of the machine, over
	// every launch of it, and LoadLost why some of its readings are not there.
	Load     *LoadPeaks `json:"load,omitempty"`
	LoadLost string     `json:"load_lost,omitempty"`
}

// cellDispatch runs one try of a launched copy's request in its cell: the
// runner's dispatch in cell mode, its answer checked by check.Validate and its
// transcript kept by check.
type cellDispatch func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error)

// copyLauncher launches a run's runner cells' copies from the checkout at
// repoRoot, under the account's home at home.
type copyLauncher struct {
	repoRoot, home, labID string
	// driver is who launches: byHand, or the experiment whose lab it is.
	driver string
	// consented is the run's record as the person's yes wrote it, which the one
	// the lab stores is held to; nil where the launch was not handed it, as a
	// launch by hand, a command of its own, is not.
	consented *RunRecord
	// configure is cell pin's dispatch for one copy; it refuses a cell that
	// cannot run here as its run recorded it. It is called once for each cell
	// before anything is launched, and once for each copy.
	configure func(pin CellPin) (cellDispatch, error)
	// ready asks what pin's dispatch would refuse as the run's error (its key,
	// and the person's settings: runner.Config.CellReady), before any copy is
	// claimed; nil asks nothing.
	ready func(ctx context.Context, pin CellPin) error
	// server is a local cell's server as the person's machine layer names
	// it, nil where it names none; nil starts none for any cell.
	server func(pin CellPin) (*serverSpec, error)
	// cores is this machine's core count, which a local cell's load cap is
	// held below; 0 reads it.
	cores int
	// limit is how long each copy may run; 0 reads what an experiment's
	// declaration chose, and leaves a run of any other its runners' own.
	limit time.Duration
	// wait is the wait before try n+1 of a copy whose provider is down.
	wait func(ctx context.Context, n int) error
	// now is the launch's clock.
	now func() time.Time
	// gauges is this machine's gauges, which an experiment's launch records it
	// with every loadEvery, 0 for the recorder's own pace; nil records nothing.
	gauges    gaugesOf
	loadEvery time.Duration
	// reading is told, once, that every copy is in and an experiment's reviews
	// are still being asked; nil is told nothing.
	reading func()
	// before is run once the launch holds its run's lock and has opened the run's
	// folders, before it reads which copies to make: a resume proves the run's
	// groups gone and makes each cut-short copy again there (resume.go). An error
	// ends the launch with nothing made. nil does nothing.
	before func(ctx context.Context, l *copyLauncher, rec RunRecord, d Declaration) error
	// told is the word on the fence the person was told (Told), nil for none.
	told *bool
}

// LaunchCopies launches the copies of run, in the lab labID of the checkout at
// repoRoot, that wait for their cell's runner, in their lanes (lanes.go), each
// in its own clone under the account's home at home; with only, that one copy
// alone. It refuses, launching nothing: a
// copy the run did not hand off, a host cell's copy, a refused cell's, one
// already launched, and a cell whose route or pin cannot run here as the run
// recorded it. A copy the spending cap's remainder does not cover is left
// waiting and named. A stop (ctx ending) ends the launch with its error; the
// copies done before it keep their trials.
//
// It is a person's launch, made by hand: a run in an experiment's own lab is
// refused, and LaunchExperiment launches that one.
func LaunchCopies(ctx context.Context, repoRoot, home, labID, run string, only *TrialKey) (LaunchResult, error) {
	return launchCopies(ctx, repoRoot, home, labID, byHand, run, nil, only, nil)
}

// launchCopies is LaunchCopies for driver, who must be the lab's own, of the run
// consented where that is given, with reading as LaunchExperiment takes it.
func launchCopies(ctx context.Context, repoRoot, home, labID, driver, run string, consented *RunRecord, only *TrialKey, reading func()) (LaunchResult, error) {
	return launchWith(ctx, repoRoot, home, labID, driver, run, consented, only, reading, nil)
}

// launchCopiesWith is launchCopies of the whole run with before, as copyLauncher
// takes it.
func launchCopiesWith(ctx context.Context, repoRoot, home, labID, driver, run string, consented *RunRecord, reading func(),
	before func(context.Context, *copyLauncher, RunRecord, Declaration) error) (LaunchResult, error) {
	return launchWith(ctx, repoRoot, home, labID, driver, run, consented, nil, reading, before)
}

func launchWith(ctx context.Context, repoRoot, home, labID, driver, run string, consented *RunRecord, only *TrialKey, reading func(),
	before func(context.Context, *copyLauncher, RunRecord, Declaration) error) (LaunchResult, error) {
	l := &copyLauncher{repoRoot: repoRoot, home: home, labID: labID, driver: driver, consented: consented, server: personsServer(repoRoot, home),
		wait: outageWait, now: func() time.Time { return time.Now().UTC() }, gauges: machineload.Gauges, reading: reading, before: before,
		told: toldWord(ctx)}
	return l.launch(ctx, run, only, l.personsRun(repoRoot))
}

// personsRun gives a launch its cells as the person's machine configures them,
// all held to one word on the fence, and sets what it asks before a claim.
func (l *copyLauncher) personsRun(repoRoot string) func(RunRecord, Declaration) func(CellPin) (cellDispatch, error) {
	return func(rec RunRecord, d Declaration) func(CellPin) (cellDispatch, error) {
		cell := heldToOneWord(personsCells(repoRoot, d), l.told)
		l.ready = func(ctx context.Context, pin CellPin) error {
			return cellReady(ctx, repoRoot, cell, pin, d.level(pin.Cell))
		}
		return declaredCells(cell, d)
	}
}

// heldToOneWord gives cell's configurations for as long as the switch says what
// the person was told, or where told is nil what it said for the first of them:
// a run holds to the word on the fence it started with, whichever way the
// person changes it meanwhile.
func heldToOneWord(cell func(CellPin) (*runner.Config, error), told *bool) func(CellPin) (*runner.Config, error) {
	var mu sync.Mutex
	first := told
	return func(pin CellPin) (*runner.Config, error) {
		cfg, err := cell(pin)
		if err != nil {
			return nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		fenced := cfg.Fenced()
		if first == nil {
			first = &fenced
		}
		if fenced != *first {
			return nil, runner.FenceMoved(pin.Runner)
		}
		return cfg, nil
	}
}

// declaredCells is the dispatch of each cell d declares, on the configuration
// cell gives it and at the thinking level d sets it to.
func declaredCells(cell func(CellPin) (*runner.Config, error), d Declaration) func(CellPin) (cellDispatch, error) {
	return func(pin CellPin) (cellDispatch, error) {
		cfg, err := cell(pin)
		if err != nil {
			return nil, err
		}
		dispatch, level := dispatchOn(cfg), d.level(pin.Cell)
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			req.Thinking = level
			return dispatch(ctx, req, check)
		}, nil
	}
}

// readRun is readRun, refusing a run whose stored record is not l.consented.
func (l *copyLauncher) readRun(proc stateReader, run string) (RunRecord, Declaration, error) {
	rec, d, err := readRun(proc, run)
	if err != nil || l.consented == nil {
		return rec, d, err
	}
	stored, err := encodeRun(rec)
	if err != nil {
		return RunRecord{}, Declaration{}, err
	}
	if want, err := encodeRun(*l.consented); err != nil || !bytes.Equal(stored, want) {
		return RunRecord{}, Declaration{}, fmt.Errorf("the run %s: %w", run, errDeclarationChanged)
	}
	return rec, d, nil
}

// StartsRunners reports whether run, in the lab labID of the checkout at
// repoRoot, has a cell a runner runs, so that a launch of it starts an agent. A
// record that cannot be read is the launch's to report.
func StartsRunners(repoRoot, labID, run string) bool {
	rec, _, err := (&copyLauncher{repoRoot: repoRoot, labID: labID}).readRunOf(run)
	return err == nil && slices.ContainsFunc(rec.Cells, func(c CellPin) bool { return c.Source != SourceHost })
}

// readRunOf is run's record and declaration, held to what the person said yes to
// where the launch was handed it.
func (l *copyLauncher) readRunOf(run string) (RunRecord, Declaration, error) {
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return RunRecord{}, Declaration{}, err
	}
	defer proc.Close()
	return l.readRun(proc, run)
}

// cellReady asks what pin's dispatch, configured by cell and at level, would
// refuse as the run's error.
func cellReady(ctx context.Context, repoRoot string, cell func(CellPin) (*runner.Config, error), pin CellPin, level string) error {
	cfg, err := cell(pin)
	if err != nil {
		return err
	}
	if err := cfg.CellReady(ctx, loopRole[pin.Role], repoRoot, level); err != nil {
		return fmt.Errorf("cell %s cannot run here, so nothing of it is launched: %w", pin.Cell, err)
	}
	return nil
}

// outageWait waits n steps, or until ctx ends.
func outageWait(ctx context.Context, n int) error {
	t := time.NewTimer(time.Duration(n) * outageWaitStep)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// askReady asks ready of pin, where the launcher has one.
func (l *copyLauncher) askReady(ctx context.Context, pin CellPin) error {
	if l.ready == nil {
		return nil
	}
	return l.ready(ctx, pin)
}

// personsCells is a cell's runner configuration on this machine, as the person's own
// layers configure it: the cell's route is resolved again and held to the
// source and pin the run recorded, then placed as the implementer's route for
// this launch alone.
func personsCells(repoRoot string, d Declaration) func(CellPin) (*runner.Config, error) {
	return func(pin CellPin) (*runner.Config, error) {
		roots, _ := layered.RootsFor(repoRoot)
		var dc *roleCell
		for _, c := range d.cells() {
			if c.ID == pin.Cell {
				dc = &c
			}
		}
		if dc == nil {
			return nil, fmt.Errorf("the run declares no cell %s", pin.Cell)
		}
		api, err := oracle.LoadAPI(roots)
		if err != nil {
			return nil, err
		}
		pc, err := resolveCell(*dc, api, routeCheck(roots))
		if err != nil {
			return nil, fmt.Errorf("cell %s cannot run here as the run recorded it: %w", pin.Cell, err)
		}
		if pc.Source != pin.Source || pc.Runner != pin.Runner || pc.Model != pin.Model ||
			!reflect.DeepEqual(pc.ProviderPin, pin.ProviderPin) || !reflect.DeepEqual(pc.LocalPin, pin.LocalPin) {
			return nil, fmt.Errorf("cell %s's source or pin on this machine is not the one the run recorded and the person consented to; "+
				"start a new run of the declaration to launch it on what is configured now", pin.Cell)
		}
		routes, err := oracle.ParseRunnerRoutes([]string{pin.Route}, []string{string(pin.Role)})
		if err != nil {
			return nil, declaredRoute(pin.Route, err)
		}
		fr := routes[0]
		fr.Agent = loopRole[pin.Role]
		cfg, err := runner.Load(roots)
		if err != nil {
			return nil, err
		}
		if err := cfg.OverrideCell([]oracle.FlagRoute{fr}); err != nil {
			return nil, err
		}
		return cfg, nil
	}
}

// personsServer is a local cell's server as the person's machine layer names
// it (runner.local_servers, by the cell's model route), started in the
// account's home at home; nil where it names none. The runner namespace is
// read from the machine layer alone, so neither the run's declaration nor the
// repository can name the command.
func personsServer(repoRoot, home string) func(CellPin) (*serverSpec, error) {
	return func(pin CellPin) (*serverSpec, error) {
		roots, _ := layered.RootsFor(repoRoot)
		cfg, err := runner.Load(roots)
		if err != nil {
			return nil, err
		}
		ls, ok := cfg.LocalServer(pin.Model)
		if !ok {
			return nil, nil
		}
		return &serverSpec{argv: ls.Command, base: ls.BaseURL, dir: home, scanRoot: repoRoot}, nil
	}
}

// dispatchOn is the cell dispatch through the runner configuration cfg: the
// runners' cell mode, with no host session, so nothing stands in for the
// cell's runner and no fallback receipt is written.
func dispatchOn(cfg *runner.Config) cellDispatch {
	return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		d := runner.Dispatcher{Config: cfg, Cell: true, Validate: check.validate, Transcripts: check,
			Record: func(runner.FallbackReceipt) error {
				return errors.New("a launched copy's cell falls back on nothing, so no fallback receipt is written")
			}}
		return d.Dispatch(ctx, req)
	}
}

// launchPick is one copy the launch makes.
type launchPick struct {
	h     HandOff
	pin   CellPin
	task  Task
	alias string
	// checks is what abcd scores a code task's copy by, nil where the run
	// placed no hidden tests and carries no check of the repository's, and the
	// host hands back their result.
	checks *copyChecks
}

// launch is LaunchCopies with the cells' dispatch made by cells, run while
// it holds its run's launch lock: one launch per run at a time, so what the
// copies in flight may spend and how many run at once are reckoned by one
// process. A second is refused (ErrLaunchHeld), naming who holds the lock.
func (l *copyLauncher) launch(ctx context.Context, run string, only *TrialKey, cells func(RunRecord, Declaration) func(CellPin) (cellDispatch, error)) (LaunchResult, error) {
	if !runIDRe.MatchString(run) {
		return LaunchResult{}, fmt.Errorf("%q is not a run id", clip(run))
	}
	if only != nil {
		if err := only.validate(); err != nil {
			return LaunchResult{}, err
		}
	}
	proc, err := lab.OpenProcedureAs(l.repoRoot, l.labID, l.driver)
	if err != nil {
		return LaunchResult{}, err
	}
	rootSHA := proc.Entry().RootSHA
	proc.Close()
	store := handoffStore(l.home, rootSHA)
	if err := runFolder(store, run); err != nil {
		return LaunchResult{}, err
	}
	holder := filepath.Join(store, run, launchHolderName)
	var out LaunchResult
	locked := false
	err = fsutil.WithFileLock(launchLockPath(store, run), launchLockWait, func() error {
		locked = true
		who := fmt.Sprintf("pid %d, since %s", os.Getpid(), l.now().Format(time.RFC3339))
		if err := fsutil.WriteFileAtomic(holder, []byte(who+"\n"), 0o600); err != nil {
			return err
		}
		defer os.Remove(holder)
		var lerr error
		out, lerr = l.launchLocked(ctx, run, rootSHA, only, cells)
		// The run's runner judges are asked by a launch of the whole run
		// alone, and what is left of them once its copies are made.
		if lerr == nil && only == nil {
			out.Run = run
			if out.Copies == nil {
				out.Copies = []LaunchedCopy{}
			}
			// An experiment's reviews not drawn while its copies were made are
			// drawn here, and what no reviewer answered then is asked again.
			if out.Undrawn, lerr = l.drawReviews(ctx, run); lerr == nil {
				var later []JudgeAnswer
				var capped bool
				later, capped, lerr = l.judges(ctx, run, rootSHA, cells)
				out.Judges = append(slices.DeleteFunc(out.Judges, func(a JudgeAnswer) bool { return !recordedJudge(a) }), later...)
				out.CapReached = out.CapReached || capped
			}
		}
		return lerr
	})
	if !locked && errors.Is(err, fsutil.ErrLockContention) {
		who := "who holds it is not recorded"
		if raw, rerr := fsutil.ReadGuarded(holder, 256); rerr == nil {
			who = "held by " + termsafe.SanitizeLine(strings.TrimSpace(string(raw)))
		}
		return LaunchResult{}, fmt.Errorf("%w (%s): a run is launched by one launch at a time, so wait for that one to end", ErrLaunchHeld, who)
	}
	return out, err
}

// listingDenied is the mode a run's folder in the hand-off store and in the
// clone store holds while its copies run: its owner may make, remove and pass
// through the entries it names, and cannot list them. A copy runs as the same
// account, so 0711 would not do: it keeps the owner's read.
const listingDenied fs.FileMode = 0o300

// cloneLstated is called once removeClone has read what dir is, before it
// opens it: a test replaces it to swap the clone in that window.
var cloneLstated = func(dir string) {}

// runFolders is run's folder in the hand-off store and in the clone store,
// which a launch closes to listing while its copies run.
func runFolders(home, rootSHA, run string) []string {
	clones := filepath.Join(cloneStore(home, rootSHA), run)
	// The bundles folder has a name every copy knows, so it is closed to
	// listing with the rest: a copy cannot learn its scored siblings' aliases
	// from it (bundle.go).
	return []string{filepath.Join(handoffStore(home, rootSHA), run), clones, filepath.Join(clones, bundlesDir)}
}

// reopenListing gives each of dirs that exists, a real directory, and holds
// no read for its owner the mode 0700 back: a launch killed outright (SIGKILL,
// a power loss) runs no deferred restore, and leaves the run's folders closed
// to listing (denyListing). Its caller holds the run's launch lock, which
// proves no launch of the run is at work.
func reopenListing(dirs ...string) error {
	var errs []error
	for _, d := range dirs {
		fi, err := os.Lstat(d)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			errs = append(errs, err)
		case fi.IsDir() && fi.Mode().Perm()&0o400 == 0:
			if err := os.Chmod(d, 0o700); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

// reopenIdle is reopenListing of run's folders, for a reader that holds no
// lock of its own: it takes the run's launch lock for that moment alone, and
// where a launch holds it leaves the folders as they are, closed for that
// launch's copies; what the reader cannot list it then reads as such
// (globWalker.read), never as a folder that holds nothing.
func reopenIdle(home, rootSHA, run string) error {
	lock := launchLockPath(handoffStore(home, rootSHA), run)
	if !fsutil.IsRealDir(filepath.Dir(lock)) {
		return nil
	}
	err := fsutil.WithFileLock(lock, 0, func() error { return reopenListing(runFolders(home, rootSHA, run)...) })
	if errors.Is(err, fsutil.ErrLockContention) {
		return nil
	}
	return err
}

// denyListing sets each of dirs that exists, a real directory, to
// listingDenied, and returns what gives each the mode it held, or 0700 where
// it held no read for its owner. Nothing lists these folders while they are
// closed: review, judging and the report read the copies from the run's
// records, and own_copy_only's walk of a pattern reads them as a launched
// copy's own shell did, matching nothing in them, and as unexamined for any
// other copy (complianceInputs.RanClosed).
func denyListing(dirs ...string) (func() error, error) {
	type held struct {
		dir  string
		mode fs.FileMode
	}
	var done []held
	restore := func() error {
		var errs []error
		for _, h := range done {
			if err := os.Chmod(h.dir, h.mode); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
	for _, d := range dirs {
		fi, err := os.Lstat(d)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil && !fi.IsDir() {
			err = fmt.Errorf("%s is not a real directory", filepath.Base(d))
		}
		if err != nil {
			return nil, errors.Join(err, restore())
		}
		mode := fi.Mode().Perm()
		if mode&0o400 == 0 {
			mode = 0o700
		}
		if err := os.Chmod(d, listingDenied); err != nil {
			return nil, errors.Join(err, restore())
		}
		done = append(done, held{dir: d, mode: mode})
	}
	return restore, nil
}

// removeClone deletes the copy's clone dir. Its run's folder may be closed to
// listing (denyListing), and os.RemoveAll opens the folder that holds what it
// deletes, so the clone is opened once as a root, held to be the folder its
// path named when it was read (a link swapped into its place is refused), and
// its entries are deleted through that root, so no entry is found again by its
// path; the emptied clone is then removed from its folder by name, which owner
// write and traverse allow. A clone that is not a real directory is removed as
// it is, never followed.
func removeClone(dir string) error {
	fi, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	case !fi.IsDir():
		return os.Remove(dir)
	}
	cloneLstated(dir)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if at, err := root.Stat("."); err != nil {
		return err
	} else if !os.SameFile(fi, at) {
		return fmt.Errorf("the clone %s was replaced while it was deleted, so nothing in it was deleted", filepath.Base(dir))
	}
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	ents, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range ents {
		errs = append(errs, root.RemoveAll(e.Name()))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	return os.Remove(dir)
}

// bundlesFolder makes run's folder in the clone store store, and its bundles
// folder, each a real directory outside every working tree.
func bundlesFolder(store, run string) error {
	if !filepath.IsAbs(store) || !runIDRe.MatchString(run) {
		return errors.New("a run's folder in the clone store is named by an absolute store and a run id")
	}
	if err := os.MkdirAll(store, 0o700); err != nil {
		return fmt.Errorf("the clone store could not be made: %w", err)
	}
	if err := outsideWorkingTrees(store); err != nil {
		return err
	}
	if err := fsutil.EnsureRealDirAll(store, run+"/"+bundlesDir, 0o700); err != nil {
		return fmt.Errorf("the run's bundles folder could not be made: %w", err)
	}
	return nil
}

// runFolder makes run's folder in the hand-off store, a real directory
// outside every working tree.
func runFolder(store, run string) error {
	if !filepath.IsAbs(store) || !runIDRe.MatchString(run) {
		return errors.New("a run's hand-off folder is named by an absolute store and a run id")
	}
	if err := os.MkdirAll(store, 0o700); err != nil {
		return fmt.Errorf("the hand-off store could not be made: %w", err)
	}
	if err := outsideWorkingTrees(store); err != nil {
		return err
	}
	if err := fsutil.EnsureRealDirAll(store, run, 0o700); err != nil {
		return fmt.Errorf("the run's hand-off folder could not be made: %w", err)
	}
	return nil
}

// launchLocked is launch once it holds its run's lock. It first gives back
// the modes a launch killed outright left closed (reopenListing), before it
// reads anything, whether or not it then finds a copy to launch. While its
// copies run, the run's folders in the hand-off store and the clone store,
// which hold every copy's folder, are closed to listing (denyListing), and
// their modes are given back however the launch ends short of a kill: a copy
// that keeps their modes finds no sibling's folder by listing, and names one
// only by its alias, which own_copy_only reads.
func (l *copyLauncher) launchLocked(ctx context.Context, run, rootSHA string, only *TrialKey, cells func(RunRecord, Declaration) func(CellPin) (cellDispatch, error)) (res LaunchResult, retErr error) {
	folders := runFolders(l.home, rootSHA, run)
	if err := reopenListing(folders...); err != nil {
		return LaunchResult{}, fmt.Errorf("the run's folders, left closed to listing by a launch that was killed, could not be opened again: %w", err)
	}
	if l.before != nil {
		rec, d, err := l.readRunOf(run)
		if err != nil {
			return LaunchResult{}, err
		}
		if err := l.before(ctx, l, rec, d); err != nil {
			return LaunchResult{}, err
		}
	}
	picks, rec, d, trials, handed, err := l.pick(run, only)
	if err != nil {
		return LaunchResult{}, err
	}
	if rec.RootSHA != rootSHA {
		return LaunchResult{}, fmt.Errorf("the run %s is keyed on another repository's root commit than its lab", run)
	}
	out := LaunchResult{Run: run, Copies: []LaunchedCopy{}}
	if len(picks) == 0 {
		return out, nil
	}
	if l.configure == nil {
		l.configure = cells(rec, d)
	}
	if e := d.Experiment; e != nil && l.limit == 0 {
		l.limit = time.Duration(e.LimitMinutes) * time.Minute
	}
	checked := map[string]bool{}
	// Each local cell's server is read once, before any copy runs, and the
	// launch starts what it read then.
	specs := map[string]*serverSpec{}
	for _, p := range picks {
		if checked[p.pin.Cell] {
			continue
		}
		if _, err := l.configure(p.pin); err != nil {
			return LaunchResult{}, err
		}
		if err := l.askReady(ctx, p.pin); err != nil {
			return LaunchResult{}, err
		}
		spec, err := l.serverFor(p.pin, len(picks), l.limit)
		if err != nil {
			return LaunchResult{}, fmt.Errorf("cell %s's local server cannot be read: %w", p.pin.Cell, err)
		}
		specs[p.pin.Cell] = spec
		checked[p.pin.Cell] = true
	}
	// A whole run's judges are asked once its copies are made, so a judge that
	// cannot run is refused before any is: the copies would be paid for and
	// left unjudged.
	for _, pin := range rec.Cells {
		if only == nil && pin.Role != RoleBuilder && pin.Source != SourceHost {
			if err := l.askReady(ctx, pin); err != nil {
				return LaunchResult{}, err
			}
		}
	}
	// A local cell's copies stand together in the local lane, so its server is
	// started once and stopped once, not once for each copy.
	slices.SortStableFunc(picks, func(a, b launchPick) int { return strings.Compare(localGroup(a.pin), localGroup(b.pin)) })
	pins := make([]CellPin, len(picks))
	for i, p := range picks {
		pins[i] = p.pin
	}
	cores := l.cores
	if cores == 0 {
		cores = currentMachine().Cores
	}
	slot := newLocalSlot(rec.LoadCap, cores, pins, func(pin CellPin) (*serverSpec, error) { return specs[pin.Cell], nil })
	defer func() {
		if err := slot.close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("the local server could not be stopped: %w", err))
		}
	}()
	// The run's folder of the clone store and its bundles folder are made
	// before they are closed, so neither is first made open to listing while
	// the copies run, by a clone or by a hand-back's sweep (bundle.go).
	if err := bundlesFolder(cloneStore(l.home, rootSHA), run); err != nil {
		return LaunchResult{}, err
	}
	restore, err := denyListing(folders...)
	if err != nil {
		return LaunchResult{}, fmt.Errorf("the run's folders could not be closed to listing while its copies run: %w", err)
	}
	defer func() {
		if err := restore(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("the run's folders could not be opened to listing again: %w", err))
		}
	}()
	calls, err := l.judgeCalls(rec, d)
	if err != nil {
		return LaunchResult{}, err
	}
	kept, err := l.spendings(run)
	if err != nil {
		return LaunchResult{}, err
	}
	budget := newSpendBudget(rec, d, trials, handed, calls, kept)
	budget.keep = l.keepSpending(run)
	lanes := &laneRun{l: l, rec: rec, picks: picks, slot: slot, budget: budget}
	if only == nil {
		lanes.reviews = l.newReviewLane(rec, d, picks)
	}
	stopLoad := l.recordLoad(ctx, rec, d, lanes)
	lanes.run(ctx)
	out.Load, out.LoadLost = stopLoad()
	for _, r := range lanes.results {
		if r != nil {
			out.Copies = append(out.Copies, *r)
		}
	}
	out.CapReached = budget.capped()
	judges, rerr := lanes.reviews.ended()
	out.Judges = judges
	if err := errors.Join(lanes.err, ctx.Err()); err != nil {
		err = fmt.Errorf("the launch ended before every copy was made: %w", err)
		if lanes.claimed {
			return out, afterWrite(err)
		}
		return out, err
	}
	return out, afterWriteIf(rerr)
}

// serverFor is pin's cell's local server, nil for a cell that is not local or
// one the machine names no server for, its backstop past the longest most
// copies or answers take at limit a try.
func (l *copyLauncher) serverFor(pin CellPin, most int, limit time.Duration) (*serverSpec, error) {
	if pin.Source != SourceLocal || l.server == nil {
		return nil, nil
	}
	spec, err := l.server(pin)
	if spec != nil {
		spec.backstop = serverBackstop(most, limit)
	}
	return spec, err
}

// localGroup is what a launch orders its copies by so each local cell's stand
// together in the local lane: "" for a cell that is not local.
func localGroup(pin CellPin) string {
	if pin.Source != SourceLocal {
		return ""
	}
	return "local:" + pin.Cell
}

// pick reads the run and chooses the copies a launch makes: every copy of a
// runner cell awaiting its runner, in key order, or, with only, that one,
// refused where it is not one to launch.
func (l *copyLauncher) pick(run string, only *TrialKey) ([]launchPick, RunRecord, Declaration, []TrialRecord, []HandOff, error) {
	fail := func(err error) ([]launchPick, RunRecord, Declaration, []TrialRecord, []HandOff, error) {
		return nil, RunRecord{}, Declaration{}, nil, nil, err
	}
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return fail(err)
	}
	defer proc.Close()
	rec, d, err := l.readRun(proc, run)
	if err != nil {
		return fail(err)
	}
	handed, err := readHandOffs(proc, run)
	if err != nil {
		return fail(err)
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return fail(err)
	}
	tried := map[TrialKey]bool{}
	for _, t := range trials {
		tried[t.Key] = true
	}
	var picks []launchPick
	found := false
	for _, h := range handed {
		if only != nil && h.Key != *only {
			continue
		}
		found = true
		task, pin, err := taskAndPin(rec, d, h.Key)
		if err != nil {
			return fail(err)
		}
		var why string
		switch {
		case pin.Source == SourceHost || h.State == HandOffWaiting:
			why = fmt.Sprintf("copy %s is a host cell's: the host makes it in its clone and hands it back with abcd lab matrix copy; a launch starts only a runner cell's copy", h.Key)
		case h.State == HandOffRefused:
			why = fmt.Sprintf("copy %s's cell was refused before it started (%s), so it is never launched", h.Key, h.Reason)
		case h.State != HandOffAwaitingRunner || tried[h.Key]:
			why = fmt.Sprintf("copy %s is already launched (%s); a copy is launched once", h.Key, h.State)
		}
		if why != "" {
			if only != nil {
				return fail(errors.New(why))
			}
			continue
		}
		alias, err := readAlias(proc, run, h.Key)
		if err != nil {
			return fail(err)
		}
		var checks *copyChecks
		if task.Kind == KindCode {
			hidden, _, err := readHiddenRecord(proc, run, task.ID)
			if err != nil {
				return fail(err)
			}
			checks = checksOf(d, task, hidden)
		}
		picks = append(picks, launchPick{h: h, pin: pin, task: task, alias: alias, checks: checks})
	}
	if only != nil && !found {
		return fail(fmt.Errorf("the run %s handed off no copy %s", run, only))
	}
	return picks, rec, d, trials, handed, nil
}

// one launches one copy, and reports how it came out, what it spent (nil
// where nothing was reported) and whether it claimed the copy. An error is
// the run's, never the copy's score: a stop, a dispatch the runner refused
// whole, or a record that could not be written. s follows what it spends, and
// may end it.
func (l *copyLauncher) one(ctx context.Context, rec RunRecord, p launchPick, s *spender) (LaunchedCopy, *oracle.Cost, bool, error) {
	key, h := p.h.Key, p.h
	lc := LaunchedCopy{Key: key, State: h.State}
	store := cloneStore(l.home, rec.RootSHA)
	if want := cloneDir(store, rec.RunID, p.alias); h.Clone != want || !fsutil.IsRealDir(want) {
		lc.Reason = "the copy's hand-off does not name its clone in the clone store, so it is not launched"
		return lc, nil, false, nil
	}
	// Asked again for each copy, and its dispatch taken, before anything of it
	// is given up: the person may have changed the switch, or what the cell runs
	// on, since the launch began, and the copy then still waits for its runner.
	if err := l.askReady(ctx, p.pin); err != nil {
		return lc, nil, false, err
	}
	dispatch, err := l.configure(p.pin)
	if err != nil {
		return lc, nil, false, err
	}
	dir, root, err := claimCopy(handoffStore(l.home, rec.RootSHA), rec.RunID, p.alias)
	if errors.Is(err, fs.ErrExist) {
		lc.Reason = "another launch claimed the copy first; a copy is launched once"
		return lc, nil, false, nil
	}
	if err != nil {
		return lc, nil, false, err
	}
	defer root.Close()
	setState := func(st HandOffState, reason string) error {
		next := h
		next.State, next.Reason = st, clipTo(termsafe.SanitizeLine(reason), maxReasonBytes)
		if err := l.writeHandOff(next); err != nil {
			return err
		}
		h = next
		lc.State, lc.Reason = h.State, h.Reason
		return nil
	}
	if err := setState(HandOffLaunching, "its launch began at "+l.now().Format(time.RFC3339)); err != nil {
		// Nothing of the launch is recorded, so the copy still waits for its
		// runner: its claim is given back for a later launch.
		if rerr := root.Remove(launchClaimName); rerr != nil {
			err = errors.Join(err, fmt.Errorf("and its claim could not be given back: %w", rerr))
		}
		return lc, nil, false, err
	}
	// The clone is scanned again just before its runner starts, as it was
	// when it was handed off: nothing in it is sent to a provider unscanned.
	if err := admitClone(l.repoRoot, h.Clone, p.pin); err != nil {
		if rerr := removeClone(h.Clone); rerr != nil {
			return lc, nil, true, errors.Join(err, rerr, setState(HandOffRefused, err.Error()+"; its clone could not be removed"))
		}
		h.Clone = ""
		return lc, nil, true, setState(HandOffRefused, err.Error())
	}
	brief := launchBrief(p.task)
	if err := fsutil.WriteFileAtomicInRoot(root, launchBriefName, []byte(brief), 0o600); err != nil {
		return lc, nil, true, errors.Join(err, setState(HandOffInterrupted, "its brief could not be written: "+err.Error()))
	}
	// Whatever sits where the answer goes was not written by this launch.
	if err := root.Remove(receiptName(p.task.Kind)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return lc, nil, true, errors.Join(err, setState(HandOffInterrupted, "what sat where its answer goes could not be removed: "+err.Error()))
	}
	req := runner.Request{Role: loopRole[RoleBuilder], Brief: filepath.Join(dir, launchBriefName),
		Receipt: filepath.Join(dir, receiptName(p.task.Kind)), Dir: h.Clone, Tools: slices.Clone(launchTools),
		Base: rec.FrozenCommit, SessionID: p.alias, Timeout: l.limit, Work: runner.LaunchWork{Run: rec.RunID},
		// The copy's builder works on the path its check runs on.
		SearchPath: runner.SearchPathOutside(os.Getenv("PATH"), l.repoRoot)}
	ctx = l.recordGroups(ctx, rec.RunID, "copies/"+key.Task+"/"+key.Cell+"/"+strconv.Itoa(key.Repeat))
	check := &copyCheck{kind: p.task.Kind, root: root, name: receiptName(p.task.Kind)}
	var started, finished time.Time
	res, err := runCopy(ctx, p.pin, outageTries, l.wait, func(ctx context.Context, _ CellPin) (runner.Outcome, error) {
		check.reset()
		started = l.now()
		var done func()
		ctx, req.Spend, done = s.meter(ctx)
		defer done()
		out, err := dispatch(ctx, req, check)
		s.tried(out.Failure)
		if endedInStep(out.Failure, check.transcript()) {
			s.unended()
		}
		finished = l.now()
		return out, err
	})
	if err != nil {
		// The run's error: the copy is not scored, and not launched again.
		werr := setState(HandOffInterrupted, "its launch was stopped before the copy was made ("+err.Error()+
			"); this is the run's error, not the copy's score, and the copy is not launched again, since its clone holds what its runner left")
		lc.idle = p.pin.Source.Metered() && !s.started()
		return lc, nil, true, errors.Join(err, werr)
	}
	t, spent := launchedTrial(rec, p, res, started, finished)
	// What a step no one reports or a sub-agent spent is in no cost.
	if t.began() && (unheard(res.Outcome.Failure) || p.pin.Runner == runner.OpenCode &&
		(runner.OpenCodeStepOpen(check.transcript()) || runner.OpenCodeDelegated(check.transcript()))) {
		t.CostFloor = true
	}
	lc.idle = !t.began()
	back := launchBack{transcript: check.transcript()}
	if res.Made() {
		answer, err := fsutil.ReadGuardedInRoot(root, receiptName(p.task.Kind), maxLaunchReceiptBytes)
		if err != nil {
			return lc, spent, true, errors.Join(fmt.Errorf("its answer, read when its runner had answered, cannot be read again: %w", err),
				setState(HandOffInterrupted, "its answer could not be read once its runner had answered"))
		}
		back.answer = answer
		t = madeTrial(t, p.task, answer)
	}
	t, awaiting, err := l.finish(rec, p, t, back)
	if err != nil {
		return lc, spent, true, errors.Join(err, setState(HandOffInterrupted, "its trial could not be written: "+err.Error()))
	}
	if awaiting && p.checks == nil {
		h.Trial = &t
		return lc, spent, true, setState(HandOffLaunched, "its runner made the copy, which waits for its hidden tests' result: "+
			"the host hands it back with abcd lab matrix copy --receipt")
	}
	if awaiting {
		// The end is recorded first, awaiting abcd's run of its check, so a
		// run of hidden tests that does not reach an outcome leaves the copy
		// to be handed back and run again, never interrupted.
		h.Trial = &t
		why := "its runner made the copy, and abcd runs its hidden tests; if that run does not reach an outcome, " +
			"hand the copy back with abcd lab matrix copy --receipt, a made receipt with no score, to run them again"
		if p.checks.by == ScoredByDeclaredCheck {
			why = "its runner made the copy, and abcd runs the repository's declared check on it; a run of it that does not reach an outcome leaves the copy unscored"
		}
		if err := setState(HandOffLaunched, why); err != nil {
			return lc, spent, true, err
		}
		store := cloneStore(l.home, rec.RootSHA)
		scored, err := scoreByAbcd(ctx, l.repoRoot, l.labID, store, rec.Declaration, *p.checks, cloneDir(store, rec.RunID, p.alias), t)
		if err != nil {
			if errors.Is(err, ErrWrittenInPart) {
				lc.Status, lc.Reason = scored.Status, scored.Reason
			}
			return lc, spent, true, afterWrite(err)
		}
		lc.Status, lc.Reason = scored.Status, scored.Reason
		return lc, spent, true, nil
	}
	lc.Status = t.Status
	if err := setState(HandOffLaunched, t.Reason); err != nil {
		return lc, spent, true, afterWrite(err)
	}
	return lc, spent, true, nil
}

// writeHandOff records copy h's launch at the stage its state names, once,
// beside its hand-off (launchRel), which reads as h from then on.
func (l *copyLauncher) writeHandOff(h HandOff) error {
	stage := launchStage(h.State)
	if stage == "" {
		return fmt.Errorf("copy %s's launch leaves no copy %s", h.Key, h.State)
	}
	data, err := encodeCheck(h)
	if err != nil {
		return err
	}
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return err
	}
	defer proc.Close()
	return proc.WriteState(launchRelAt(h.Run, h.Key, h.Again, stage), data)
}

// claimCopy makes copy alias's folder of run in the hand-off store, a real
// directory outside every working tree, and claims the copy by creating its
// claim file exclusively in it: fs.ErrExist when another launch holds it. The
// folder is returned opened as a root, so nothing written or read through it
// leaves it.
func claimCopy(store, run, alias string) (string, *os.Root, error) {
	if !filepath.IsAbs(store) || !aliasRe.MatchString(alias) || !runIDRe.MatchString(run) {
		return "", nil, errors.New("a copy's hand-off folder is named by an absolute store, a run id and an alias")
	}
	if err := runFolder(store, run); err != nil {
		return "", nil, err
	}
	if err := fsutil.EnsureRealDirAll(store, run+"/"+alias, 0o700); err != nil {
		return "", nil, fmt.Errorf("the copy's hand-off folder could not be made: %w", err)
	}
	dir := handoffDir(store, run, alias)
	if !fsutil.IsRealDir(dir) {
		return "", nil, errors.New("the copy's hand-off folder is not a real directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", nil, err
	}
	f, err := root.OpenFile(launchClaimName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		root.Close()
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		root.Close()
		return "", nil, err
	}
	return dir, root, nil
}

// launchBrief is what a launched copy of task is asked: the host's blind brief
// (copyBrief), and where and in what shape it hands its answer back. It names
// no task id, cell, route or model.
func launchBrief(task Task) string {
	var out string
	switch task.Kind {
	case KindCode:
		out = "When you are done, write to the Receipt path exactly one JSON object: " +
			`{"schema_version": 1, "outcome": "made"} once the change is built, or ` +
			`{"schema_version": 1, "outcome": "failed", "reason": "<why, in one line>"} if you could not build it. ` +
			"Write nothing else there."
	case KindWriting:
		out = "Write the document's text, as Markdown and nothing else, to the Receipt path."
	default:
		out = "Write the check's findings, exactly as the check writes them and nothing else, to the Receipt path."
	}
	return copyBrief(task) + "\n\nThe one file you write outside the current directory is the Receipt the prompt names. " + out + "\n"
}

// launchReceipt is a launched code copy's own word on whether it built the
// change: nothing else, since a copy never scores itself.
type launchReceipt struct {
	SchemaVersion int    `json:"schema_version"`
	Outcome       string `json:"outcome"`
	Reason        string `json:"reason,omitempty"`
}

// parseLaunchReceipt reads a launched code copy's receipt strictly.
func parseLaunchReceipt(data []byte) (launchReceipt, error) {
	var rc launchReceipt
	if err := jsonstrict.Decode(data, &rc); err != nil {
		return launchReceipt{}, fmt.Errorf("the copy's receipt does not parse as {schema_version, outcome, reason}: %w", err)
	}
	switch {
	case rc.SchemaVersion != HandOffSchema:
		return launchReceipt{}, fmt.Errorf("the copy's receipt has schema_version %d; this abcd reads %d", rc.SchemaVersion, HandOffSchema)
	case rc.Outcome != OutcomeMade && rc.Outcome != OutcomeFailed:
		return launchReceipt{}, fmt.Errorf("the copy's receipt names the outcome %q; a copy is made or failed", clip(rc.Outcome))
	case rc.Outcome == OutcomeFailed && strings.TrimSpace(rc.Reason) == "":
		return launchReceipt{}, errors.New("the copy's receipt says it failed and names no reason")
	}
	return rc, line("reason", rc.Reason, maxReasonBytes)
}

// copyCheck is one launched copy's answer check and transcript store: the
// contract's validator the runner's answer passes, reading what the copy
// wrote at the Receipt path through its folder's root, and the transcript the
// runner's harness wrote, kept for the compliance check.
type copyCheck struct {
	kind TaskKind
	root *os.Root
	name string
	// parse, where set, holds the answer to its shape in place of kind's:
	// a runner judge's (judge.go).
	parse func([]byte) error
	mu    sync.Mutex
	raw   []byte
}

// validate holds the copy's answer to its kind's shape: a code copy's receipt,
// a writing copy's readable document, a check copy's findings within their
// bound. One that fails is the runner's invalid answer, the cell's failure.
func (c *copyCheck) validate(_ string, _ runner.Request, _ runner.Answer) error {
	data, err := fsutil.ReadGuardedInRoot(c.root, c.name, maxLaunchReceiptBytes)
	if err != nil {
		return errors.New("the copy wrote no answer at the Receipt path, or one past its bound or not a plain file")
	}
	if c.parse != nil {
		return c.parse(data)
	}
	switch c.kind {
	case KindCode:
		_, err = parseLaunchReceipt(data)
	case KindWriting:
		err = readable("the copy's document", string(data))
	default:
		if len(strings.TrimSpace(string(data))) == 0 {
			err = errors.New("the copy's findings are empty")
		}
	}
	return err
}

// Store keeps the transcript of the try that ran, the last one's, whole: the
// runner bounds it already, and one past the compliance check's own bound is
// left unread there, never cut into a transcript that reads as whole.
func (c *copyCheck) Store(_ string, _ runner.Request, _ runner.Answer, raw []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.raw = slices.Clone(raw)
	return nil
}

func (c *copyCheck) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.raw = nil
}

func (c *copyCheck) transcript() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.raw
}

// launchBack is what a launched copy handed back: its transcript, nil where
// its harness wrote none, and its answer, for a made copy.
type launchBack struct {
	transcript []byte
	answer     []byte
}

// launchedTrial is the trial of copy p as its launch came out, before its
// answer is read and its compliance checked, and what the launch spent. Its
// served side is the runner's role receipt, which abcd's launch read from the
// harness's own events, so nothing in it is the host's word: the fields the
// runner could not pin are listed as it lists them, and a copy whose runner
// gave no answer lists every served field as not reported.
func launchedTrial(rec RunRecord, p launchPick, res copyResult, started, finished time.Time) (TrialRecord, *oracle.Cost) {
	pin := p.pin
	// The role's receipt names the brief and the receipt where they sit,
	// under the account's home: the trial names them from the home folder,
	// so no record carries the home path.
	role := res.Outcome.Receipt
	role.Brief = abcdhome.Display(handoffDirName, rec.RootSHA, rec.RunID, p.alias, launchBriefName)
	role.Contract = abcdhome.Display(handoffDirName, rec.RootSHA, rec.RunID, p.alias, receiptName(p.task.Kind))
	t := TrialRecord{SchemaVersion: TrialSchema, Run: rec.RunID, Key: p.h.Key, Kind: p.task.Kind, FrozenCommit: rec.FrozenCommit,
		MadeAgain: p.h.Again, Source: pin.Source, Runner: pin.Runner, ModelAsked: pin.Model, Settings: pin.Settings,
		StartedAt: started, FinishedAt: finished, Roles: []runner.RoleReceipt{role},
		Calls: []oracle.ReceiptRoute{}, Fallbacks: res.Fallbacks}
	if t.Fallbacks == nil {
		t.Fallbacks = []runner.FallbackReceipt{}
	}
	if p.task.Kind == KindCode {
		t.Intent = p.task.Intent
	}
	if !finished.IsZero() && finished.After(started) {
		t.ModelTimeMS = min(finished.Sub(started).Milliseconds(), maxMS)
	}
	route := res.Outcome.Receipt.Route
	var spent *oracle.Cost
	if res.Outcome.Answer != nil {
		t.ModelServed, t.ServedProvider, t.HarnessVersion = route.Model, route.ServedProvider, route.HarnessVersion
		if route.Usage != nil {
			t.Usage = *route.Usage
		}
		t.Cost = route.Cost
		spent = route.Cost
		t.Unpinned = slices.Clone(route.Unpinned)
	} else {
		var un oracle.Unpin
		for _, f := range oracle.ServedFields {
			un.Add(f, oracle.NotReported)
		}
		t.Unpinned = un.List()
		// What the harness reported before it failed is the copy's, whether
		// the failure is its model's or not.
		if used := failureSpend(res.Outcome.Failure); used != nil {
			t.Cost, spent = used.Cost, used.Cost
			if used.Usage != nil {
				t.Usage = *used.Usage
			}
		}
	}
	if t.Unpinned == nil {
		t.Unpinned = []oracle.Unpinned{}
	}
	switch res.Status {
	case StatusNotStarted:
		// A copy that never began spent nothing a trial carries; one whose
		// model had begun keeps its time, which says so (began), and what its
		// stream shows it spent.
		if f := res.Outcome.Failure; f != nil && f.Began() {
			t.ModelTimeMS = max(1, min(finished.Sub(started).Milliseconds(), maxMS))
		} else {
			t.Usage, t.Cost, t.CostFloor, t.ModelTimeMS = oracle.Usage{}, nil, false, 0
		}
		t.Status, t.Reason = StatusNotStarted, clipTo(termsafe.SanitizeLine(res.Reason), maxReasonBytes)
	case StatusExcluded, StatusFailed:
		t.Status, t.Reason = res.Status, clipTo(termsafe.SanitizeLine(res.Reason), maxReasonBytes)
		if res.Status == StatusFailed {
			t.RefusedPath = res.RefusedOn
		}
	}
	if t.FinishedAt.IsZero() {
		t.FinishedAt = started
	}
	return t, spent
}

// failureSpend is what a launch that failed as f had spent, nil where f says
// nothing of it.
func failureSpend(f *runner.Failure) *runner.Spend {
	switch {
	case f == nil:
		return nil
	case f.Spent != nil:
		return f.Spent
	}
	return f.Used
}

// failureCost is the cost of failureSpend, nil where f says nothing of it.
func failureCost(f *runner.Failure) *oracle.Cost {
	if s := failureSpend(f); s != nil {
		return s.Cost
	}
	return nil
}

// madeTrial is t once its runner made the copy and its answer reads as its
// kind's: a code copy waits for its hidden tests' result (status ""), unless
// its receipt says it failed; a writing or a check copy is made, and judged
// after, never by its trial.
func madeTrial(t TrialRecord, task Task, answer []byte) TrialRecord {
	switch task.Kind {
	case KindCode:
		if rc, err := parseLaunchReceipt(answer); err == nil && rc.Outcome == OutcomeFailed {
			t.Status, t.Reason = StatusFailed, clipTo("the copy's runner reports it failed: "+termsafe.SanitizeLine(rc.Reason), maxReasonBytes)
		}
	case KindWriting:
		t.Status, t.Reason = StatusPassed, "the copy was made; people judge it in the run's judging session, never by its trial"
	default:
		t.Status, t.Reason = StatusPassed, "the copy was made; its findings are judged in the run's two-phase comparison, never by its trial"
	}
	return t
}

// finish checks launched copy p for compliance, reading its clone as data and
// its transcript for reads outside it, and records it as a host copy's
// hand-back does: a writing copy's text kept, a check copy's findings read
// before its clone is deleted, and the trial written through the secret
// screen. A made code copy the check left ranked is not written: it is
// returned awaiting its hidden tests' result.
func (l *copyLauncher) finish(rec RunRecord, p launchPick, t TrialRecord, back launchBack) (TrialRecord, bool, error) {
	key := p.h.Key
	store := cloneStore(l.home, rec.RootSHA)
	var declared []string
	if p.checks != nil {
		if p.checks.by == ScoredByDeclaredCheck {
			// Said of a copy its runner could not make too: an edit it left is
			// judged by the same rule as any other's.
			declared, t.ScoredBy = p.checks.command, ScoredByDeclaredCheck
		}
		if t.Status == "" {
			var err error
			if t, err = digestForChecks(l.repoRoot, cloneDir(store, rec.RunID, p.alias), p.checks.by, t); err != nil {
				return t, false, err
			}
		}
	}
	if t.Status != StatusNotStarted {
		c, err := checkCompliance(complianceInputs{RepoRoot: l.repoRoot, Store: store, Run: rec.RunID, Key: key, Alias: p.alias,
			Frozen: rec.FrozenCommit, Source: p.pin.Source, Transcript: back.transcript, State: labStore(l.home, rec.RootSHA),
			Handoff: handoffStore(l.home, rec.RootSHA), RanClosed: true, Check: declared})
		if err != nil {
			return t, false, err
		}
		t = c.apply(t)
	}
	if t.Status == "" && declared != nil {
		if err := declarationStands(l.repoRoot, l.labID, rec.RunID, rec.Declaration); err != nil {
			return t, false, err
		}
		t = scoreUnchanged(l.repoRoot, cloneDir(store, rec.RunID, p.alias), t)
	}
	if t.Status == "" {
		// Held to every bound but its status, which its score gives.
		probe := t
		probe.Status, probe.Reason = StatusFailed, "awaiting its hidden tests' result"
		if err := probe.validate(); err != nil {
			return t, false, fmt.Errorf("the trial is not kept: %w", err)
		}
		if _, err := screenTrial(l.repoRoot, probe); err != nil {
			return t, false, err
		}
		return t, true, nil
	}
	if err := t.validate(); err != nil {
		return t, false, fmt.Errorf("the trial is not written: %w", err)
	}
	made := back.answer != nil
	switch p.task.Kind {
	case KindWriting:
		if _, err := screenTrial(l.repoRoot, t); err != nil {
			return t, false, err
		}
		if made && t.Status != StatusFailed {
			text, _ := newRedactor(reviewInputs{RepoRoot: l.repoRoot, Store: store, Dir: cloneDir(store, rec.RunID, p.alias), Run: rec.RunID}).redact(string(back.answer))
			if err := keepWriting(l.repoRoot, l.labID, rec.RunID, key, text); err != nil {
				return t, false, err
			}
		}
		return t, false, writeTrial(l.repoRoot, l.labID, t)
	case KindCheck:
		if t.Status == StatusNotStarted {
			return t, false, writeTrial(l.repoRoot, l.labID, t)
		}
		if _, err := screenTrial(l.repoRoot, t); err != nil {
			return t, false, err
		}
		in := checkCopyInputs{RepoRoot: l.repoRoot, Store: store, Run: rec.RunID, Frozen: rec.FrozenCommit, Key: key,
			Form: answerForm(back.answer), Answer: back.answer, Gates: p.h.Gates}
		if !made {
			in.Failure, in.Answer = clipTo(t.Reason, maxReasonBytes), nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), complianceDeadline)
		material, err := readFrozenMaterial(ctx, l.repoRoot, rec.FrozenCommit, p.task.Material)
		cancel()
		if err != nil {
			return t, false, fmt.Errorf("its frozen material could not be read: %w", err)
		}
		in.Material = material
		cc, clone, err := recordCheckCopy(l.labID, in)
		if err != nil {
			return t, false, err
		}
		if !cc.Answered && t.Status == StatusPassed {
			t.Status, t.Reason = StatusFailed, cc.Reason
		}
		if err := writeTrial(l.repoRoot, l.labID, t); err != nil {
			return t, false, err
		}
		if err := removeClone(clone); err != nil {
			return t, false, afterWrite(fmt.Errorf("its trial is written, and its clone could not be deleted: %w", err))
		}
		return t, false, nil
	}
	return t, false, writeTrial(l.repoRoot, l.labID, t)
}

// answerForm is the form a launched check copy's findings are read in: the
// consistency pass's when they decode as its findings, and the doc-fidelity
// review's verdict otherwise, whose decoder then says what is wrong with them.
func answerForm(answer []byte) CheckForm {
	var ca consistencyAnswer
	if jsonstrict.Decode(answer, &ca) == nil {
		return CheckConsistency
	}
	return CheckDocFidelity
}

// scoreLaunched takes a launched code copy's hidden tests' result back from
// the host and writes its trial: the trial its launch kept, its compliance
// already checked, with the score marked as the host's report, since abcd
// neither placed nor ran the tests. It refuses, writing nothing: a copy with
// no trial kept (its launch wrote its trial already), a receipt that is not a
// made copy's with a score of at least one test, and one that names anything
// the launch recorded itself (the served model, the harness version, the
// times), or carries a transcript or an answer, which the launch read.
func scoreLaunched(repoRoot, labID string, h HandOff, rc CopyReceipt, back CopyBack) (TrialRecord, error) {
	key := h.Key
	if h.Trial == nil || h.Kind != KindCode {
		return TrialRecord{}, fmt.Errorf("copy %s was launched and its launch wrote its trial; a copy's trial is written once", key)
	}
	switch {
	case back.Transcript != nil || back.Answer != nil || back.Form != "":
		return TrialRecord{}, fmt.Errorf("copy %s was launched, and its launch read its transcript; hand it back with its hidden tests' result alone", key)
	case rc.Outcome != OutcomeMade || rc.Score == nil || rc.Score.Total < 1:
		return TrialRecord{}, fmt.Errorf("copy %s was made by its runner, and is handed back with its hidden tests' result (outcome made and a score of at least one test)", key)
	case rc.HarnessVersion != "" || rc.ModelServed != "" || !rc.StartedAt.IsZero() || !rc.FinishedAt.IsZero() || rc.ModelTimeMS != 0 || rc.GateWaitMS != 0:
		return TrialRecord{}, fmt.Errorf("copy %s's served model, harness version and times are its launch's own record, never the host's word; hand back its score alone", key)
	}
	t := *h.Trial
	if t.Key != key || t.Run != h.Run || t.Kind != KindCode || t.Status != "" {
		return TrialRecord{}, fmt.Errorf("copy %s's kept trial does not read as its own", key)
	}
	s := rc.Score
	t.Score = &Score{Passed: s.Passed, Total: s.Total, Detail: hostScoreDetail}
	t.Status, t.Reason = StatusFailed, fmt.Sprintf("its hidden tests: %d of %d passed", s.Passed, s.Total)
	if s.Passed == s.Total {
		t.Status = StatusPassed
	}
	t.Unpinned = append(slices.Clone(t.Unpinned), oracle.Unpinned{Field: TrialScore, Reason: oracle.SelfReported})
	if err := t.validate(); err != nil {
		return TrialRecord{}, fmt.Errorf("the trial is not written: %w", err)
	}
	return t, writeTrial(repoRoot, labID, t)
}
