package matrix

// reviews.go has an experiment's launch ask its own reviews
// (spc-2612160118357936 step 14). Once a task's last try is in, its review is
// drawn (handback.go) and the run's runner reviewer is asked about each copy
// (judge.go), beside the lanes the other tasks' tries are still made in and
// with no second command. Two rules keep a reading from costing a try:
//
//   - No reading starts while a metered try is still to be made. A reviewer
//     whose harness reports its cost only at its end holds up to five times its
//     declared price while it reads, all that is left of the spending cap where
//     that is less, and a builder beside it that passed its own declared cost
//     could be ended for it (spending.go).
//   - A reading that fails as the run's error stops the readings, not the
//     builders: it is the launch's error once every try is in.
//
// What is left once the lanes have ended (a task an earlier launch finished, a
// reading its provider or the cap kept from starting, a local reviewer, which
// shares the machine with no local builder) is drawn and asked then. A review
// that could not be drawn is named with why, and is never the run's error: its
// tries stand.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sync"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// UndrawnReview is a task whose review an experiment's launch could not draw,
// so no copy of it was read, and why.
type UndrawnReview struct {
	Task   string `json:"task"`
	Reason string `json:"reason"`
}

// reviewedTasks is the tasks whose reviews a launch of rec's run draws and asks
// itself: an experiment's code tasks, where the run pins a reviewer.
func reviewedTasks(rec RunRecord, d Declaration) []string {
	if d.Experiment == nil || !slices.ContainsFunc(rec.Cells, func(p CellPin) bool { return p.Role == RoleReviewer }) {
		return nil
	}
	var out []string
	for _, t := range d.Tasks {
		if t.Kind == KindCode {
			out = append(out, t.ID)
		}
	}
	return out
}

// drawReview draws task's review, once; one drawn before is left as it is.
func (l *copyLauncher) drawReview(ctx context.Context, run, task string) error {
	proc, err := lab.OpenProcedureAs(l.repoRoot, l.labID, l.driver)
	if err != nil {
		return err
	}
	defer proc.Close()
	err = proc.WithStateLock(sizingLock(run), sizingLockWait, func() error {
		_, err := reviewRequests(ctx, proc, l.repoRoot, l.home, run, task, true)
		return err
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return fmt.Errorf("another abcd has held the run's copies for %s, so the review of %s is not drawn: %w", sizingLockWait, task, err)
	}
	return err
}

// drawReviews draws each review of run an experiment's launch asks for and that
// is not drawn yet, and names those it could not draw. Only a stop is an error.
func (l *copyLauncher) drawReviews(ctx context.Context, run string) ([]UndrawnReview, error) {
	proc, err := lab.OpenProcedure(l.repoRoot, l.labID)
	if err != nil {
		return nil, err
	}
	rec, d, err := readRun(proc, run)
	proc.Close()
	if err != nil {
		return nil, err
	}
	var out []UndrawnReview
	for _, task := range reviewedTasks(rec, d) {
		err := l.drawReview(ctx, run, task)
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		if err != nil {
			out = append(out, UndrawnReview{Task: task, Reason: clipTo(termsafe.SanitizeLine(err.Error()), maxReasonBytes)})
		}
	}
	return out, nil
}

// reviewLane asks the reviews of a launch's tasks as each task's last try comes
// in, one reading at a time. A nil one asks none.
type reviewLane struct {
	l     *copyLauncher
	rec   RunRecord
	d     Declaration
	tasks []string
	// due is the tasks to review now, closed once no more tries come.
	due chan string

	mu sync.Mutex
	// left is each task's tries the launch has yet to end, gone once the task
	// is due, and metered those of them, in every task, that spend.
	left    map[string]int
	metered int

	// answers and err are the lane's own until it has ended.
	answers []JudgeAnswer
	err     error
}

// newReviewLane is the lane of a launch that makes picks, nil where it asks no
// review itself.
func (l *copyLauncher) newReviewLane(rec RunRecord, d Declaration, picks []launchPick) *reviewLane {
	tasks := reviewedTasks(rec, d)
	if len(tasks) == 0 {
		return nil
	}
	v := &reviewLane{l: l, rec: rec, d: d, tasks: tasks, due: make(chan string, len(tasks)), left: map[string]int{}}
	for _, p := range picks {
		v.left[p.h.Key.Task]++
		if p.pin.Source.Metered() {
			v.metered++
		}
	}
	return v
}

// in says p's try is in: made, or left unmade for a reason that stands.
func (v *reviewLane) in(p launchPick) {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.left[p.h.Key.Task]--
	if p.pin.Source.Metered() {
		v.metered--
	}
	if v.metered > 0 {
		return
	}
	for _, t := range v.tasks {
		if n, waits := v.left[t]; waits && n == 0 {
			delete(v.left, t)
			v.due <- t
		}
	}
}

// run asks each due task's review until no more tries come, held to the
// launch's budget, and asks no more once the launch has stopped.
func (v *reviewLane) run(ctx context.Context, budget *spendBudget, slot *localSlot, stopped func() bool) {
	for task := range v.due {
		if v.err != nil || ctx.Err() != nil || stopped() {
			continue
		}
		// One that could not be drawn is drawn again, and named, once every try
		// is in (drawReviews).
		if v.l.drawReview(ctx, v.rec.RunID, task) != nil {
			continue
		}
		jobs, err := v.l.judgeJobs(v.rec, v.d)
		if err != nil {
			v.err = err
			continue
		}
		jobs = slices.DeleteFunc(jobs, func(j judgeJob) bool {
			return j.task != task || j.pin.Role != RoleReviewer || j.pin.Source == SourceLocal
		})
		got, err := v.l.askJudges(ctx, v.rec, jobs, budget, slot, stopped)
		v.answers = append(v.answers, got...)
		if err != nil && ctx.Err() == nil {
			v.err = err
		}
	}
}

// ended is what the lane asked, and its error, once it has ended.
func (v *reviewLane) ended() ([]JudgeAnswer, error) {
	if v == nil {
		return nil, nil
	}
	return v.answers, v.err
}

// recordedJudge reports whether a's answer is on the run's records; one that is
// not is asked again.
func recordedJudge(a JudgeAnswer) bool { return a.State == JudgeAnswered || a.State == JudgeFailed }

// taskReviews is a code task's reviews as its run's records hold them.
type taskReviews struct {
	task string
	// recorded says the host's reviewers' answers are on record, and drawn that
	// the review is; copies is what it asks about.
	recorded, drawn bool
	copies          []ReviewedCopy
	apart           []ApartCopy
	// verdicts is every reviewer's, the host's and the runners'.
	verdicts []ReviewVerdict
	// failed is the answers a runner reviewer gave and that are none.
	failed []judgeCall
}

// readReviews reads task's reviews: the host reviewers' verdicts, and the runner
// reviewers', which their launch records each apart (judge.go).
func readReviews(proc stateReader, rec RunRecord, task string) (taskReviews, error) {
	out := taskReviews{task: task}
	if raw, err := proc.ReadState(reviewRel(rec.RunID, task)); err == nil {
		var r reviewRecord
		if err := jsonstrict.Decode(raw, &r); err != nil || r.Run != rec.RunID || r.Task != task {
			return out, fmt.Errorf("the reviews of %s do not read as its own", task)
		}
		out.recorded, out.copies, out.verdicts = true, r.Copies, r.Verdicts
	} else if !errors.Is(err, fs.ErrNotExist) {
		return out, err
	}
	a, asked, err := readAsked(proc, rec.RunID, task)
	if err != nil || !asked {
		return out, err
	}
	out.drawn, out.apart = true, a.Apart
	if !out.recorded {
		out.copies = a.Copies
	}
	rv, err := runnerVerdicts(proc, rec, task, a)
	if err != nil {
		return out, err
	}
	out.verdicts = append(slices.Clone(out.verdicts), rv...)
	for _, p := range rec.Cells {
		if p.Role != RoleReviewer || p.Source == SourceHost {
			continue
		}
		for _, c := range a.Copies {
			call, err := readJudgeCall(proc, rec.RunID, RoleReviewer, task, p.Cell, c.Label)
			if err != nil {
				return out, err
			}
			if call != nil && call.State == JudgeFailed {
				out.failed = append(out.failed, *call)
			}
		}
	}
	return out, nil
}

// labelOf is the label key went to the reviewers under, "" where it did not go;
// a copy seeded from it is another copy.
func (rv taskReviews) labelOf(key TrialKey) string {
	for _, c := range rv.copies {
		if c.Key == key && c.Truth != TruthSeeded {
			return c.Label
		}
	}
	return ""
}

// unreadLimits names each copy of task a runner reviewer failed on, or none
// could be handed, with why.
func (b *reportBuilder) unreadLimits(task string, rv taskReviews) {
	keys := map[string]TrialKey{}
	for _, c := range rv.copies {
		if c.Truth != TruthSeeded {
			keys[c.Label] = c.Key
		}
	}
	for _, c := range rv.failed {
		if k, ok := keys[c.Label]; ok {
			b.limit("the reviewer %s gave no verdict on the copy of %s on %s (repeat %d): %s", c.Cell, task, k.Cell, k.Repeat, c.Reason)
		}
	}
	for _, c := range rv.copies {
		if c.Truth != TruthSeeded && c.IgnoredPaths > 0 {
			b.limit("the reviewers of the copy of %s on %s (repeat %d) were not shown %d path(s) the frozen commit's ignore rules name", task, c.Key.Cell, c.Key.Repeat, c.IgnoredPaths)
		}
	}
	for _, a := range rv.apart {
		b.limit("no reviewer was asked about the copy of %s on %s (repeat %d): %s", task, a.Key.Cell, a.Key.Repeat, a.Reason)
	}
}
