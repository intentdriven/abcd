package matrix

// resume.go is coming back to an experiment's run (spc-2612160118357936 step
// 25). A run an experiment started can be stopped in the middle (Ctrl-C, a
// closed window, abcd killed outright), leaving finished tries and tries cut
// short. Resuming it is the person's own act, as the start was: it rebuilds the
// plan from the run's records and refuses unless that is the plan the person
// first said yes to (the plan is kept beside the run when the yes is given, and
// a refusal names what changed), proves every process group the run recorded
// gone (groupproof.go), makes each cut-short try again in a fresh copy of its
// own, and launches what is left, holding the run to what it had already spent.
// A try that has its trial is never made again.
//
// The records of a lab are written once, so a copy made again is named for the
// times it was made again, in its hand-off, its alias and its launch's records
// (HandOff.Again); the copy it replaces keeps its own and is not read again, and
// its clone is removed. The trial the new copy writes says how many times it was
// made again (TrialRecord.MadeAgain).

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ErrNotApproved is a run that kept no record of the plan its person said yes
// to, so none can be shown to have changed or not.
var ErrNotApproved = errors.New("the run kept no record of the plan it was approved with")

// ErrCapSpent is a resume refused because what is left under the run's spending
// cap, counted from its spending records, cannot cover one copy of any metered
// cell that still has work left, so every such try is certain to be refused.
var ErrCapSpent = errors.New("the run's spending cap cannot cover another copy")

// ErrPlanChanged is a resume refused because the plan rebuilt from the run is
// no longer the one the person first approved.
var ErrPlanChanged = errors.New("the plan is no longer the one that was approved")

// PlanChanged is what differs between the approved plan and the one rebuilt.
type PlanChanged struct {
	// Changes names each thing that differs, in words for the person.
	Changes []string
}

func (e PlanChanged) Error() string {
	return ErrPlanChanged.Error() + ": " + strings.Join(e.Changes, "; ") + "; the run is not resumed, and a new experiment is started instead"
}

func (e PlanChanged) Is(target error) bool { return target == ErrPlanChanged }

// planRecordSchema is the approved plan's record's shape version.
const planRecordSchema = 1

// approvedPlanRel is the plan a run was approved with, in its directory.
func approvedPlanRel(run string) string { return run + "/plan.json" }

// approvedPlan is the plan the person said yes to, as kept beside the run.
type approvedPlan struct {
	SchemaVersion int    `json:"schema_version"`
	Run           string `json:"run"`
	Plan          Plan   `json:"plan"`
}

// keepApproved is a Starter that writes the plan the yes was given to beside the
// run's record, before the next starter hands any copy off: a run that keeps no
// such record cannot be resumed.
type keepApproved struct {
	repoRoot, labID string
	next            Starter
}

func (k keepApproved) Start(p Plan, rec RunRecord) error {
	data, err := encodeCheck(approvedPlan{SchemaVersion: planRecordSchema, Run: rec.RunID, Plan: p})
	if err != nil {
		return err
	}
	proc, err := lab.OpenProcedure(k.repoRoot, k.labID)
	if err != nil {
		return err
	}
	err = proc.WriteState(approvedPlanRel(rec.RunID), data)
	proc.Close()
	if err != nil {
		return fmt.Errorf("the plan approved is not kept, so the run could never be resumed: %w", err)
	}
	return k.next.Start(p, rec)
}

// readApproved is the plan run was approved with, held to its own digest.
func readApproved(proc stateReader, run string) (Plan, error) {
	raw, err := proc.ReadState(approvedPlanRel(run))
	if errors.Is(err, fs.ErrNotExist) {
		return Plan{}, fmt.Errorf("%w, so it cannot be resumed", ErrNotApproved)
	}
	if err != nil {
		return Plan{}, err
	}
	var a approvedPlan
	if err := jsonstrict.Decode(raw, &a); err != nil || a.SchemaVersion != planRecordSchema || a.Run != run {
		return Plan{}, fmt.Errorf("the plan kept for the run %s does not read as its own", run)
	}
	if got, err := a.Plan.digest(); err != nil || got != a.Plan.Digest {
		return Plan{}, fmt.Errorf("the plan kept for the run %s is not the plan its digest names, so it is not taken for what the person approved", run)
	}
	return a.Plan, nil
}

// changesBetween names what differs between the plan approved and the plan now
// rebuilt: the commit, the check, the routes, the prices, the cap and the rest.
func changesBetween(was, now Plan) []string {
	var out []string
	if was.FrozenCommit != now.FrozenCommit {
		out = append(out, "the commit, "+was.FrozenCommit+" then and "+now.FrozenCommit+" now")
	}
	if !equalJSON(was.DeclaredCheck, now.DeclaredCheck) {
		out = append(out, "the check that scores a try")
	}
	if !equalJSON(was.HiddenTests, now.HiddenTests) {
		out = append(out, "the hidden tests")
	}
	byCell := func(p Plan) map[string]PlannedCell {
		m := map[string]PlannedCell{}
		for _, c := range p.Cells {
			m[c.Cell] = c
		}
		return m
	}
	a, b := byCell(was), byCell(now)
	for _, c := range was.Cells {
		n, ok := b[c.Cell]
		switch {
		case !ok:
			out = append(out, "the model "+termsafe.SanitizeLine(clip(c.Cell))+" is no longer in the plan")
		case !equalJSON(c, n):
			out = append(out, "the route of "+termsafe.SanitizeLine(clip(c.Cell))+" ("+termsafe.SanitizeLine(clip(c.Model))+")")
		}
	}
	for _, c := range now.Cells {
		if _, ok := a[c.Cell]; !ok {
			out = append(out, "the model "+termsafe.SanitizeLine(clip(c.Cell))+" is new to the plan")
		}
	}
	if !equalJSON(was.Cost, now.Cost) {
		out = append(out, "the price of a copy")
	}
	if !equalJSON(was.SpendCap, now.SpendCap) || was.SpendCapOrigin != now.SpendCapOrigin {
		out = append(out, "the spending cap")
	}
	if was.Cores != now.Cores || !equalJSON(was.LoadCap, now.LoadCap) || was.Concurrency != now.Concurrency {
		out = append(out, "the machine's cores or the load it may carry")
	}
	if was.Declaration != now.Declaration {
		out = append(out, "the declaration the run was started from")
	}
	if len(out) == 0 && was.Digest != now.Digest {
		out = append(out, "the plan's own figures")
	}
	return out
}

func equalJSON(a, b any) bool {
	x, err1 := encodeCheck(a)
	y, err2 := encodeCheck(b)
	return err1 == nil && err2 == nil && string(x) == string(y)
}

// Progress is how far a run has come, from its records alone.
type Progress struct {
	Lab, Run string
	// Planned is every try the run planned: each task on each builder cell,
	// repeat by repeat to its pilot.
	Planned int
	// Done is the tries with a trial; Ended those that ended with none and never
	// will (a copy refused before it started).
	Done, Ended int
	// Kept is the tries whose trial says the copy was made and has its result,
	// a copy that never ran not among them.
	Kept int
	// Left is the tries still to make, and Cut those of them whose copy was
	// started and cut short, which a resume makes again in a fresh copy.
	Left, Cut []TrialKey
	// Unscored is the tries whose runner finished and was paid for, and whose
	// hidden tests or declared check did not reach an outcome: a copy in the
	// launched state with no trial. It is never made again and its clone is
	// kept; a resume scores it where that can run unattended.
	Unscored []TrialKey
	// Scorable is those of Unscored a resume can score unattended (its kept
	// trial, a check abcd runs and its clone's alias are on record): the run is
	// not finished while any is unscored, as the resume is what scores it.
	Scorable []TrialKey
	// LeftByCell counts Left for each builder cell.
	LeftByCell map[string]int
	// Unreviewed is how many tries belong to a task whose review is not drawn
	// yet, which the reviewer is still to read.
	Unreviewed int
	// ReviewsLeft says a review is still to be drawn or answered.
	ReviewsLeft bool
}

// Finished says nothing of the run is left to do: no try to make, no review to
// draw and no copy a resume could still score unattended. A copy no resume can
// score does not hold a run unfinished, as resuming it would change nothing.
func (p Progress) Finished() bool { return len(p.Left) == 0 && !p.ReviewsLeft && len(p.Scorable) == 0 }

// scorableUnattended says a resume can score the launched copy h, which has no
// trial, without anyone's hand: the trial its runner kept is on record, it is a
// code copy, the declared or hidden check is one abcd runs, and the clone is
// the one recorded for its alias. scoreUnfinished scores exactly these.
func scorableUnattended(proc *lab.Procedure, store string, rec RunRecord, d Declaration, h HandOff) (bool, error) {
	task, _, err := taskAndPin(rec, d, h.Key)
	if err != nil {
		return false, err
	}
	hidden, _, err := readHiddenRecord(proc, rec.RunID, h.Key.Task)
	if err != nil {
		return false, err
	}
	alias, aerr := readAliasAt(proc, rec.RunID, h.Key, h.Again)
	if h.Trial == nil || h.Kind != KindCode || checksOf(d, task, hidden) == nil || aerr != nil || h.Clone != cloneDir(store, rec.RunID, alias) {
		return false, nil
	}
	return true, nil
}

// cutShortCopy reports whether a copy at state was started and left without a
// trial, its runner not known to have finished. A launch that began and is not
// at work reads as interrupted; one read as launching is cut short too where the
// caller holds the run's lock. A copy launched, whose runner finished and was
// paid for, is none of these: it is never made again (Progress.Unscored).
func cutShortCopy(state HandOffState) bool {
	return state == HandOffLaunching || state == HandOffInterrupted
}

// ReadProgress reads how far run in lab labID has come. It writes nothing.
func ReadProgress(repoRoot, home, labID, run string) (Progress, error) {
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return Progress{}, err
	}
	defer proc.Close()
	rec, d, err := readRun(proc, run)
	if err != nil {
		return Progress{}, err
	}
	return readProgress(proc, repoRoot, home, labID, rec, d)
}

func readProgress(proc *lab.Procedure, repoRoot, home, labID string, rec RunRecord, d Declaration) (Progress, error) {
	run := rec.RunID
	handed, err := readHandOffs(proc, run)
	if err != nil {
		return Progress{}, err
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return Progress{}, err
	}
	tried := map[TrialKey]bool{}
	out := Progress{Lab: labID, Run: run, LeftByCell: map[string]int{}}
	for _, t := range trials {
		tried[t.Key] = true
		if t.Status != StatusNotStarted {
			out.Kept++
		}
	}
	byKey := map[TrialKey]HandOff{}
	for _, h := range handed {
		byKey[h.Key] = h
	}
	store := cloneStore(home, rec.RootSHA)
	unread := map[string]int{}
	reviewed := reviewedTasks(rec, d)
	drawn := map[string]bool{}
	for _, t := range reviewed {
		if drawn[t], err = stateExists(proc, reviewAskRel(run, t, "asked.json")); err != nil {
			return Progress{}, err
		}
		out.ReviewsLeft = out.ReviewsLeft || !drawn[t]
	}
	for _, task := range d.Tasks {
		for _, pin := range rec.Cells {
			if pin.Role != RoleBuilder {
				continue
			}
			for r := 1; r <= d.Repeats.Pilot; r++ {
				key := TrialKey{Task: task.ID, Cell: pin.Cell, Repeat: r}
				out.Planned++
				if slices.Contains(reviewed, task.ID) && !drawn[task.ID] {
					unread[task.ID]++
				}
				h, handedOff := byKey[key]
				switch {
				case tried[key]:
					out.Done++
				case handedOff && h.State == HandOffRefused:
					out.Ended++
				case handedOff && h.State == HandOffLaunched:
					// Its runner finished and was paid for; its check did not reach an
					// outcome. It is neither left to make nor made again.
					out.Unscored = append(out.Unscored, key)
					ok, err := scorableUnattended(proc, store, rec, d, h)
					if err != nil {
						return Progress{}, err
					}
					if ok {
						out.Scorable = append(out.Scorable, key)
					}
				default:
					out.Left = append(out.Left, key)
					out.LeftByCell[pin.Cell]++
					if handedOff && cutShortCopy(h.State) {
						out.Cut = append(out.Cut, key)
					}
				}
			}
		}
	}
	for _, n := range unread {
		out.Unreviewed += n
	}
	if !out.ReviewsLeft && len(reviewed) > 0 {
		l := &copyLauncher{repoRoot: repoRoot, home: home, labID: labID}
		jobs, err := l.judgeJobs(rec, d)
		if err != nil {
			return Progress{}, err
		}
		out.ReviewsLeft = len(jobs) > 0
	}
	return out, nil
}

// Resumption is a run ready to be resumed: its plan rebuilt and held to the one
// first approved, and what is left of it. Nothing is written or started until
// Resume.
type Resumption struct {
	// Rec is the run's record, and Plan the plan rebuilt from it, whose digest
	// is the approved plan's.
	Rec  RunRecord
	Plan Plan
	// Declaration is the run's declaration, as recorded.
	Declaration Declaration
	Progress    Progress
	// CapLeft is what is left under the run's spending cap, counted from its
	// spending records as a launch counts it; nil where the run names no cap.
	CapLeft *Money
	// Notes are the configuration reader's.
	Notes []string

	repoRoot, home string
	// decl and cores are what the plan was rebuilt from, which Resume rebuilds it
	// from again at the moment of the yes.
	decl  []byte
	cores int
}

// PlanResume reads run in lab labID and holds it to what the person approved:
// the plan rebuilt from its records, on this machine, must give the digest the
// run was approved with, or the resume is refused naming what changed
// (PlanChanged). It refuses a run that is finished, a run a launch holds
// (ErrLaunchHeld), and one a cell of which cannot run here. It writes nothing.
func PlanResume(ctx context.Context, repoRoot, home, labID, run string, cores int) (Resumption, error) {
	if !runIDRe.MatchString(run) {
		return Resumption{}, fmt.Errorf("%q is not a run id", clip(run))
	}
	proc, err := lab.OpenProcedureAs(repoRoot, labID, lab.DriverExperiment)
	if err != nil {
		return Resumption{}, err
	}
	entry := proc.Entry()
	rec, d, err := readRun(proc, run)
	if err != nil {
		proc.Close()
		return Resumption{}, err
	}
	approved, err := readApproved(proc, run)
	if err != nil {
		proc.Close()
		return Resumption{}, err
	}
	decl, err := proc.ReadState(run + "/declaration.json")
	if err != nil {
		proc.Close()
		return Resumption{}, err
	}
	progress, err := readProgress(proc, repoRoot, home, labID, rec, d)
	var left *Money
	var capErr error
	if err == nil {
		left, capErr = capRemainder(proc, rec, d, progress)
	}
	proc.Close()
	if err != nil {
		return Resumption{}, err
	}
	if rec.RootSHA != entry.RootSHA {
		return Resumption{}, fmt.Errorf("the run %s is keyed on another repository's root commit than its lab", run)
	}
	if progress.Finished() {
		if n := len(progress.Unscored); n > 0 {
			return Resumption{}, fmt.Errorf("%w: the run %s is finished, bar %d copies its runners finished and no check scored, which no resume can score unattended (no kept trial, no check abcd runs or no clone to score from), so their clones are kept: %s",
				ErrFinished, run, n, unscoredWords(progress.Unscored))
		}
		return Resumption{}, fmt.Errorf("%w: the run %s is finished", ErrFinished, run)
	}
	if runLockHeld(launchLockPath(handoffStore(home, entry.RootSHA), run)) {
		return Resumption{}, fmt.Errorf("%w: a launch of the run %s is at work, so it cannot be resumed beside it", ErrLaunchHeld, run)
	}
	plan, notes, err := planIn(repoRoot, labID, lab.DriverExperiment, decl, cores)
	if err != nil {
		return Resumption{}, fmt.Errorf("%w: the plan rebuilt from the run is refused now: %w", ErrPlanChanged, err)
	}
	if plan.Digest != approved.Digest {
		return Resumption{}, PlanChanged{Changes: changesBetween(approved, plan)}
	}
	if capErr != nil {
		return Resumption{}, capErr
	}
	if err := ExperimentReady(ctx, repoRoot, decl, plan); err != nil {
		return Resumption{}, err
	}
	return Resumption{Rec: rec, Plan: plan, Declaration: d, Progress: progress, Notes: notes, CapLeft: left, repoRoot: repoRoot, home: home, decl: decl, cores: cores}, nil
}

// ErrFinished is a resume of a run with nothing left to do.
var ErrFinished = errors.New("nothing is left to do")

// Resume makes each cut-short try again in a fresh copy and launches what is
// left, with the person's yes to the plan PlanResume showed; reading is as
// LaunchExperiment takes it, and began, where given, called once the groups are
// proved gone and the plan is held, before the first write (a copy scored or made
// again) and before any copy runs. It runs while it holds the run's launch lock, so
// two resumes, or one beside a launch, never both run: the second is refused
// (ErrLaunchHeld). It proves every group the run recorded gone first, and
// makes no copy while one lives (ErrGroupsLive). The result names the tries it
// made again.
func (r Resumption) Resume(ctx context.Context, approve string, began, reading func()) (LaunchResult, error) {
	if approve == "" {
		return LaunchResult{}, ErrNotConsented
	}
	if approve != r.Plan.Digest {
		return LaunchResult{}, fmt.Errorf("the approval %s is not the plan's digest %s: it names another plan; show the person this one", clip(approve), r.Plan.Digest)
	}
	var again, scored, unscored []TrialKey
	res, err := launchCopiesWith(ctx, r.repoRoot, r.home, r.Rec.Lab, lab.DriverExperiment, r.Rec.RunID, &r.Rec, reading,
		func(ctx context.Context, l *copyLauncher, rec RunRecord, d Declaration) error {
			if err := groupsGone(ctx, l.repoRoot, l.labID, rec.RunID); err != nil {
				return err
			}
			// What was shown may have changed while the screen was open: the plan is
			// rebuilt now, under the lock, and held to the one the yes was given to,
			// as a start's is at the moment of its consent.
			now, _, err := planIn(l.repoRoot, l.labID, lab.DriverExperiment, r.decl, r.cores)
			if err != nil {
				return fmt.Errorf("%w: the plan rebuilt from the run is refused now: %w", ErrPlanChanged, err)
			}
			if now.Digest != approve {
				return PlanChanged{Changes: changesBetween(r.Plan, now)}
			}
			// Every runner cell is asked for its key again before anything is
			// written: a key that went since the screen refuses here, not after a
			// copy was scored or made again.
			if err := ExperimentReady(ctx, l.repoRoot, r.decl, now); err != nil {
				return err
			}
			// From here the resume writes (a trial scored, a copy made again), so it
			// has begun: a stop or a refusal after this point is not "nothing was
			// started".
			if began != nil {
				began()
			}
			if scored, unscored, err = l.scoreUnfinished(ctx, rec, d); err != nil {
				return err
			}
			again, err = l.remakeCut(ctx, rec, d)
			return err
		})
	res.Again, res.Scored, res.Unscored = again, scored, unscored
	return res, err
}

// remakeCut makes every try of the run that has no trial and whose copy was
// started again in a fresh copy of its own, as the run began each one, and a
// try the run never handed off for the first time. The copy it replaces has its
// clone removed. A launch that began and is not at work reads as interrupted;
// here the run's lock is held, so no launch is at work.
func (l *copyLauncher) remakeCut(ctx context.Context, rec RunRecord, d Declaration) ([]TrialKey, error) {
	proc, err := lab.OpenProcedureAs(l.repoRoot, l.labID, l.driver)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	run := rec.RunID
	handed, err := readHandOffs(proc, run)
	if err != nil {
		return nil, err
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return nil, err
	}
	tried := map[TrialKey]bool{}
	for _, t := range trials {
		tried[t.Key] = true
	}
	byKey := map[TrialKey]HandOff{}
	for _, h := range handed {
		byKey[h.Key] = h
	}
	store := cloneStore(l.home, rec.RootSHA)
	maker := &Launcher{RepoRoot: l.repoRoot, Home: l.home}
	var made []TrialKey
	for _, task := range d.Tasks {
		for _, pin := range rec.Cells {
			if pin.Role != RoleBuilder || pin.Source == SourceHost {
				continue
			}
			for r := 1; r <= d.Repeats.Pilot; r++ {
				key := TrialKey{Task: task.ID, Cell: pin.Cell, Repeat: r}
				if err := ctx.Err(); err != nil {
					return made, err
				}
				h, handedOff := byKey[key]
				again := 0
				switch {
				case tried[key]:
					continue
				case !handedOff:
				case cutShortCopy(h.State):
					if again = h.Again + 1; again > maxAgain {
						return made, fmt.Errorf("copy %s was made again %d times already, which is as often as a copy is", key, h.Again)
					}
				default:
					continue
				}
				hidden, _, err := readHiddenRecord(proc, run, task.ID)
				if err != nil {
					return made, err
				}
				// An abcd killed outright after this copy's alias and clone were made,
				// and before its hand-off was written, left a clone no record holds
				// under the alias recorded for it: it is removed, at the path the alias
				// record names and nowhere else, and the copy made again under that
				// alias, or every later resume would be refused for it.
				if alias, err := readAliasAt(proc, run, key, again); err == nil {
					left := cloneDir(store, run, alias)
					if _, err := os.Lstat(left); err == nil {
						if err := removeClone(left); err != nil {
							return made, afterWrite(fmt.Errorf("copy %s is not made again: what an earlier resume left of its next clone cannot be removed: %w", key, err))
						}
					}
				}
				if _, err := maker.handOffAgain(rec, store, task, pin, key, hidden, again); err != nil {
					return made, afterWrite(fmt.Errorf("copy %s is not made again: %w", key, err))
				}
				if !handedOff {
					continue
				}
				made = append(made, key)
				if alias, err := readAliasAt(proc, run, key, h.Again); err == nil && h.Clone == cloneDir(store, run, alias) {
					// What its runner left in the clone is not read again; a clone
					// that cannot be removed stays, and no copy depends on it.
					_ = removeClone(h.Clone)
				}
			}
		}
	}
	return made, nil
}

// scoreUnfinished scores, under the run's lock, each copy whose runner finished
// and was paid for and whose hidden tests or declared check did not reach an
// outcome (a copy launched with no trial), with the scoring the hand-back uses
// (scoreLaunchedByAbcd for hidden tests, and scoreByAbcd, which it wraps, for the
// declared check), against the tree its launch read and the clone it kept. A copy
// is never made again and its clone is never removed here: one that cannot be
// scored unattended (no trial kept to score from, no check abcd runs, a clone
// gone, a check that again reached no outcome) stays, counted as present and
// unscored, and is named in unscored for its owner to score by hand. A stop of
// ctx ends the work with its error.
func (l *copyLauncher) scoreUnfinished(ctx context.Context, rec RunRecord, d Declaration) (scored, unscored []TrialKey, err error) {
	proc, err := lab.OpenProcedureAs(l.repoRoot, l.labID, l.driver)
	if err != nil {
		return nil, nil, err
	}
	defer proc.Close()
	run := rec.RunID
	handed, err := readHandOffs(proc, run)
	if err != nil {
		return nil, nil, err
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return nil, nil, err
	}
	tried := map[TrialKey]bool{}
	for _, t := range trials {
		tried[t.Key] = true
	}
	store := cloneStore(l.home, rec.RootSHA)
	for _, h := range handed {
		if tried[h.Key] || h.State != HandOffLaunched {
			continue
		}
		if err := ctx.Err(); err != nil {
			return scored, unscored, err
		}
		ok, err := scorableUnattended(proc, store, rec, d, h)
		if err != nil {
			return scored, unscored, err
		}
		if !ok {
			unscored = append(unscored, h.Key)
			continue
		}
		task, _, err := taskAndPin(rec, d, h.Key)
		if err != nil {
			return scored, unscored, err
		}
		hidden, abcdRuns, err := readHiddenRecord(proc, run, h.Key.Task)
		if err != nil {
			return scored, unscored, err
		}
		alias, _ := readAliasAt(proc, run, h.Key, h.Again)
		checks := checksOf(d, task, hidden)
		sctx := l.recordGroups(ctx, run, "scores/"+h.Key.Task+"/"+h.Key.Cell+"/"+againName(h.Key.Repeat, h.Again))
		if abcdRuns {
			_, err = scoreLaunchedByAbcd(sctx, l.repoRoot, l.home, l.labID, rec, task, hidden, alias, h, CopyReceipt{SchemaVersion: HandOffSchema, Outcome: OutcomeMade}, CopyBack{})
		} else {
			_, err = scoreByAbcd(sctx, l.repoRoot, l.labID, store, rec.Declaration, *checks, h.Clone, *h.Trial)
		}
		switch {
		case ctx.Err() != nil:
			return scored, unscored, ctx.Err()
		case err != nil && !errors.Is(err, ErrWrittenInPart):
			unscored = append(unscored, h.Key)
		default:
			scored = append(scored, h.Key)
		}
	}
	return scored, unscored, nil
}

// ScoreCommand is the command that scores a launched copy again where abcd can
// score it unattended: a resume of its run. The by-hand copy command is no way,
// as it refuses every lab an experiment minted.
func ScoreCommand(run string) string { return "abcd experiment resume " + run }

// unscoredWords names each of keys, bounded.
func unscoredWords(keys []TrialKey) string {
	var out []string
	for i, k := range keys {
		if i == 3 {
			out = append(out, fmt.Sprintf("and %d more", len(keys)-3))
			break
		}
		out = append(out, termsafe.SanitizeLine(clip(k.String())))
	}
	return strings.Join(out, ", ")
}

// StopSpend is what a stop says of a run and its spending cap.
type StopSpend struct {
	// HeldCalls is how many tries and readings ended without saying what they
	// cost and are counted at what they held, and HeldUSD what that comes to.
	HeldCalls int
	HeldUSD   float64
	// Refusal is why a resume of the run would be refused, finished or over its
	// cap, nil where neither stands in its way.
	Refusal error
}

// SpendAtStop reads run in lab labID once its launch has ended, so a stop
// advises no resume that PlanResume would refuse over what is left of the run
// or of its cap. It writes nothing.
func SpendAtStop(repoRoot, home, labID, run string) (StopSpend, error) {
	proc, err := lab.OpenProcedureAs(repoRoot, labID, lab.DriverExperiment)
	if err != nil {
		return StopSpend{}, err
	}
	defer proc.Close()
	rec, d, err := readRun(proc, run)
	if err != nil {
		return StopSpend{}, err
	}
	progress, err := readProgress(proc, repoRoot, home, labID, rec, d)
	if err != nil {
		return StopSpend{}, err
	}
	kept, err := readSpending(proc, run)
	if err != nil {
		return StopSpend{}, err
	}
	var out StopSpend
	out.HeldCalls, out.HeldUSD = countedAtHeld(kept)
	if progress.Finished() {
		out.Refusal = fmt.Errorf("%w: the run %s is finished", ErrFinished, run)
		return out, nil
	}
	if _, err := capRemainder(proc, rec, d, progress); errors.Is(err, ErrCapSpent) {
		out.Refusal = err
	} else if err != nil {
		return out, err
	}
	return out, nil
}

// capRemainder is what is left under rec's spending cap, counted from its
// spending records as a launch counts it (newSpendBudget): what each try spent,
// and, for one cut off before it said, what it held, which for a harness that
// reports its cost only at its end is five times its declared price and never
// more than was left of the cap. It refuses,
// naming the cells, where that remainder cannot cover one copy of any metered
// cell that still has work left, as no copy of them could be made, and where a
// metered try's spend is neither recorded nor declared. It is nil where the run
// names no cap.
func capRemainder(proc stateReader, rec RunRecord, d Declaration, p Progress) (*Money, error) {
	if rec.SpendCap == nil {
		return nil, nil
	}
	handed, err := readHandOffs(proc, rec.RunID)
	if err != nil {
		return nil, err
	}
	trials, err := readTrials(proc, rec.RunID, rec.RunID+"/trials")
	if err != nil {
		return nil, err
	}
	kept, err := readSpending(proc, rec.RunID)
	if err != nil {
		return nil, err
	}
	calls, err := readJudgeCalls(proc, rec, d)
	if err != nil {
		return nil, err
	}
	b := newSpendBudget(rec, d, trials, handed, calls, kept)
	left := rec.SpendCap.Amount - b.spent
	out := &Money{Amount: math.Round(max(left, 0)*10_000) / 10_000, Unit: rec.SpendCap.Unit}
	var cells []string
	covered := false
	for _, pin := range rec.Cells {
		if !pin.Source.Metered() || pin.Role == RoleBuilder && p.LeftByCell[pin.Cell] == 0 || pin.Role != RoleBuilder && !p.ReviewsLeft {
			continue
		}
		room, cost := left, 0.0
		if m := b.perCopy[pin.Cell]; m != nil {
			cost = m.Amount
		}
		if runner.CostReportOf(pin.Runner) == runner.CostAtEnd {
			room = math.Floor(room*10_000) / 10_000
		}
		if room > 0 && cost <= room {
			covered = true
		}
		cells = append(cells, termsafe.SanitizeLine(clip(pin.Cell))+fmt.Sprintf(" (%.2f declared)", cost))
	}
	switch {
	case len(cells) == 0:
		return out, nil
	case b.unknown != "":
		return out, fmt.Errorf("%w: the spend of %s is neither recorded nor declared, so what is left cannot be reckoned and no metered copy is launched; nothing was started",
			ErrCapSpent, termsafe.SanitizeLine(clip(b.unknown)))
	case !covered:
		return out, fmt.Errorf("%w: %.2f %s is left of the cap of %.2f, counting each try at what it spent or, where it was cut off before it said, at all it held, "+
			"which does not cover one copy of %s; nothing was started", ErrCapSpent, out.Amount, out.Unit, rec.SpendCap.Amount, strings.Join(cells[:min(len(cells), 3)], ", "))
	}
	return out, nil
}
