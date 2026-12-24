package experiment

// resume.go is coming back to a stopped run (spc-2612160118357936 step 25): the
// runs the repository's labs hold that are not finished, one of them read back
// as a plan of what is left (Resuming), and its start. It reads what the
// matrix keeps and adds no second engine: the plan is the one the person first
// said yes to, rebuilt from the run (matrix.PlanResume), and the continuation
// is the matrix's launch with each cut-short try made again.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// ErrNothingToResume is a resume where no run of the repository is unfinished,
// or the run named is finished.
var ErrNothingToResume = errors.New("nothing to resume")

// ErrSeveralUnfinished is a resume that named no run where more than one is
// unfinished; the error carries each, newest first, for the front door to list.
type ErrSeveralUnfinished struct{ Runs []UnfinishedRun }

func (e ErrSeveralUnfinished) Error() string {
	ids := make([]string, len(e.Runs))
	for i, r := range e.Runs {
		ids[i] = r.Run
	}
	return fmt.Sprintf("%d runs are unfinished (%s); name the one to resume", len(e.Runs), strings.Join(ids, ", "))
}

// UnfinishedRun is a run an experiment started that is not finished.
type UnfinishedRun struct {
	Run, Lab string
	// Planned is every try the run planned, Done those that have a result and
	// Left those still to make.
	Planned, Done, Left int
}

// Unfinished is every run an experiment started in the repository's labs that
// is not finished, newest first, and notes for what could not be read.
func (h Host) Unfinished(ctx context.Context) ([]UnfinishedRun, []string, error) {
	var all []UnfinishedRun
	runs, unread, err := h.experimentRuns(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range runs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		p, err := matrix.ReadProgress(h.RepoRoot, h.Home, r.lab, r.run)
		if err != nil {
			unread++
			continue
		}
		if !p.Finished() {
			all = append(all, UnfinishedRun{Run: r.run, Lab: r.lab, Planned: p.Planned, Done: p.Done + p.Ended, Left: len(p.Left)})
		}
	}
	var notes []string
	if unread > 0 {
		notes = append(notes, fmt.Sprintf("%s could not be read, so a run may be unfinished there", count(unread, "lab or run")))
	}
	return all, notes, nil
}

type foundRun struct{ lab, run string }

// experimentRuns is the runs of the labs an experiment minted, newest first, and
// how many labs or runs could not be read.
func (h Host) experimentRuns(ctx context.Context) ([]foundRun, int, error) {
	if has, err := hasCommit(h.RepoRoot); err != nil || !has {
		return nil, 0, err
	}
	ls, err := lab.List(h.RepoRoot)
	if err != nil {
		return nil, 0, err
	}
	var runs []foundRun
	unread := ls.Unparsed
	for _, l := range ls.Labs {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		switch {
		case l.Missing || l.Driver != lab.DriverExperiment || l.Discarded != "":
			continue
		case len(l.Halted) > 0:
			unread++
			continue
		}
		ids, err := lab.RecordFolders(h.RepoRoot, l.ID, runRecord)
		if err != nil {
			unread++
			continue
		}
		for _, id := range ids {
			if runID.MatchString(id) {
				runs = append(runs, foundRun{l.ID, id})
			}
		}
	}
	slices.SortFunc(runs, func(a, b foundRun) int { return strings.Compare(b.run, a.run) })
	return runs, unread, nil
}

// Resuming is a stopped run ready to be resumed: its plan rebuilt and held to
// the one first approved, and what is left of it. Nothing is written or started
// until Start.
type Resuming struct {
	// Run is the run's id.
	Run string
	// Plan is the plan rebuilt, whose digest is the one approved.
	Plan matrix.Plan
	// Estimate is what is left of the tries, the time and the cost.
	Estimate Estimate
	// Tries is every try the run planned, Done those with a result already, and
	// Again those that were cut short and are made again from the start.
	Tries, Done, Again int
	// ReviewsLeft says a review is still to be drawn or answered.
	ReviewsLeft bool
	// Unscored is the tries whose runner finished and whose check did not reach
	// an outcome: never made again, their clones kept, scored by the resume where
	// that can run unattended (matrix.Progress.Unscored).
	Unscored []matrix.TrialKey
	// CapLeft is what is left under the run's spending cap, counted from the run's
	// spending records (what each try spent, or held where it was cut off before
	// it said), and Cap the cap itself; both nil where the run names none.
	CapLeft, Cap *matrix.Money
	// Lab is the run's lab.
	Lab string
	// Metrics are what the run records of the machine while its local models run.
	Metrics []matrix.Metric
	// Notes are the configuration reader's, for the front door to print.
	Notes []string
	host  Host
	r     matrix.Resumption
}

// PrepareResume reads the run to resume: the one named, or the one unfinished
// run when none is. It refuses, naming why, a repository with no run
// (ErrNoRun), none unfinished or the one named finished (ErrNothingToResume),
// several unfinished with none named (ErrSeveralUnfinished), a plan that is no
// longer the one approved (matrix.ErrPlanChanged), and a run a launch holds
// (matrix.ErrLaunchHeld). It writes nothing.
func (h Host) PrepareResume(ctx context.Context, run string) (Resuming, error) {
	if run != "" && !runID.MatchString(run) {
		return Resuming{}, fmt.Errorf("%w: what was given is not a run id (mx-<yymmddHHMMSS>-<4 hex>)", ErrNoRun)
	}
	runs, unread, err := h.experimentRuns(ctx)
	if err != nil {
		return Resuming{}, err
	}
	var at foundRun
	switch {
	case run != "":
		i := slices.IndexFunc(runs, func(r foundRun) bool { return r.run == run })
		if i < 0 {
			return Resuming{}, fmt.Errorf("%w: no run of that id was started by an experiment in this repository's labs%s", ErrNoRun, unreadWords(unread))
		}
		at = runs[i]
	default:
		if len(runs) == 0 {
			return Resuming{}, fmt.Errorf("%w: no experiment's run is recorded in this repository's labs%s", ErrNoRun, unreadWords(unread))
		}
		open, notes, err := h.Unfinished(ctx)
		if err != nil {
			return Resuming{}, err
		}
		switch len(open) {
		case 0:
			return Resuming{}, fmt.Errorf("%w: the latest run, %s, is finished%s", ErrNothingToResume, runs[0].run, unreadWords(unread+len(notes)))
		case 1:
			at = foundRun{open[0].Lab, open[0].Run}
		default:
			return Resuming{}, ErrSeveralUnfinished{Runs: open}
		}
	}
	r, err := matrix.PlanResume(ctx, h.RepoRoot, h.Home, at.lab, at.run, h.Cores)
	if errors.Is(err, matrix.ErrFinished) {
		// The matrix's wording is kept: it names the copies left unscored that no
		// resume can score, which a bare "finished" would drop.
		return Resuming{}, fmt.Errorf("%w: %s", ErrNothingToResume, strings.TrimPrefix(err.Error(), matrix.ErrFinished.Error()+": "))
	}
	if err != nil {
		return Resuming{}, err
	}
	p := r.Progress
	return Resuming{Run: at.run, Plan: r.Plan, Tries: p.Planned, Done: p.Done + p.Ended, Again: len(p.Cut), ReviewsLeft: p.ReviewsLeft, Unscored: p.Unscored, Lab: at.lab, Cap: r.Rec.SpendCap, CapLeft: r.CapLeft, Metrics: r.Declaration.Experiment.Metrics,
		Estimate: estimateLeft(r), Notes: r.Notes, host: h, r: r}, nil
}

func unreadWords(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(", and %s could not be read", count(n, "lab or run"))
}

// estimateLeft sizes what is left of a resumed run as estimateOf sizes a whole
// one: its tries still to make, the most time they take at the limit each, and
// the person's prices over them and over the readings still to come.
func estimateLeft(r matrix.Resumption) Estimate {
	d, p := r.Declaration, r.Progress
	limit := d.Experiment.LimitMinutes
	e := Estimate{Tries: len(p.Left)}
	price := map[string]*matrix.Money{}
	for _, c := range d.Builders {
		price[c.ID] = c.CostPerCopy
	}
	for _, c := range d.Reviewers {
		price[c.ID] = c.CostPerCopy
	}
	lanes, metered, turns, total := map[string]int{}, 0, false, 0.0
	for _, c := range r.Plan.Cells {
		copies := p.Unreviewed
		if c.Role == matrix.RoleBuilder {
			copies = p.LeftByCell[c.Cell]
			lane := c.Provider
			if c.Source == matrix.SourceLocal {
				lane = ""
			}
			lanes[lane] += copies
			e.CeilingMinutes = max(e.CeilingMinutes, lanes[lane]*limit)
			if c.Source.Metered() {
				metered, turns = metered+copies, turns || takesTurns(c)
			}
		}
		m := price[c.Cell]
		if m != nil && c.Role == matrix.RoleBuilder && copies > 0 && takesTurns(c) {
			e.TryLimits = append(e.TryLimits, TryLimit{Model: c.Model, USD: matrix.TryLimit(m.Amount)})
		}
		if c.Source.Metered() && m != nil {
			total += m.Amount * float64(copies)
		}
	}
	if turns {
		e.CeilingMinutes = max(e.CeilingMinutes, metered*limit)
	}
	e.Cost = matrix.Money{Amount: float64(int(total*100+0.5)) / 100, Unit: "usd"}
	return e
}

// Start makes each cut-short try again, launches what is left and returns when
// every try has ended and every review is in, or ctx ends; approve is the
// digest of the plan the person said yes to, which is the one approved before.
// recorded is called once, when every group the run recorded is proved gone and
// the plan is held, before the resume writes anything (a copy scored or made
// again) and before any copy runs; reading as Prepared.Start takes it. The error is
// matrix.ErrGroupsLive where a process group the run recorded still lives, and
// matrix.ErrLaunchHeld where another launch or resume holds the run; a refusal
// before the run began returns the zero record, so a caller reads nothing of the
// run and packs nothing.
func (p Resuming) Start(ctx context.Context, approve string, recorded func(matrix.RunRecord), reading func()) (matrix.RunRecord, matrix.LaunchResult, error) {
	started := false
	began := func() {
		started = true
		if recorded != nil {
			recorded(p.r.Rec)
		}
	}
	res, err := p.r.Resume(ctx, approve, began, reading)
	if err != nil && !started {
		// Refused after the yes and before the resume wrote anything: the run was
		// recorded long before, and nothing of this call began, so the caller
		// reads a refusal, reads no findings and packs nothing.
		return matrix.RunRecord{}, res, err
	}
	return p.r.Rec, res, err
}

// Findings is what the run found, as Prepared.Findings reads it.
func (p Resuming) Findings(rec matrix.RunRecord, res matrix.LaunchResult) (matrix.Findings, error) {
	return matrix.ReadFindings(p.host.RepoRoot, rec.Lab, rec.RunID, res)
}

// Bundle packs each scored try's copy away, as Prepared.Bundle does: a copy
// packed before the stop stays packed, and one kept for a review not drawn yet
// is packed once it is.
func (p Resuming) Bundle(ctx context.Context, rec matrix.RunRecord) ([]matrix.BundledCopy, error) {
	copies, err := matrix.BundleScored(ctx, p.host.RepoRoot, p.host.Home, rec.Lab, rec.RunID)
	return slices.DeleteFunc(copies, func(c matrix.BundledCopy) bool { return c.State != matrix.BundleKept }), err
}

// KeptTries is how many of the run's tries have a result: those it had when it
// was read back, those the launch res made, and the unscored copies the resume
// scored itself.
func (p Resuming) KeptTries(res matrix.LaunchResult) int {
	return p.r.Progress.Kept + Kept(res) + len(res.Scored)
}

// Total is every try the run planned.
func (p Resuming) Total() int { return p.Tries }
