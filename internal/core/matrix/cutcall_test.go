package matrix

import (
	"context"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// killedOnce is a reviewer whose first reading is killed before it says what it
// cost; the rest answer.
type killedOnce struct {
	reviewerCell
	once sync.Once
}

func (c *killedOnce) dispatch(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
	if req.Spend != nil && req.Spend.Started != nil {
		req.Spend.Started()
	}
	first := false
	if req.Role == "ruthless-reviewer" {
		c.once.Do(func() { first = true })
	}
	if first {
		return runner.Outcome{Failure: &runner.Failure{Runner: "claude", Reason: runner.ReasonUnparsable, Detail: "its run was killed"},
			Receipt: runner.RoleReceipt{Role: req.Role, Route: runner.RouteRecord{Asked: "claude", Ran: "claude"}}}, nil
	}
	return c.reviewerCell.dispatch(ctx, req, check)
}

// A reading killed before it says what it cost is counted at five times its
// declared price, not at all that is left of the cap: the readings after it are
// asked, and the run can still be resumed.
func TestAKilledReadingDoesNotTakeTheRestOfTheCap(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "1", 1)
	c := &killedOnce{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, c.dispatch, func(_ context.Context, _ TrialKey, clone string) { write(t, clone, "made.md", "made\n") })
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	states := map[JudgeState]int{}
	for _, j := range res.Judges {
		states[j.State]++
	}
	if states[JudgeAnswered] != 3 || states[JudgeFailed] != 1 || res.CapReached {
		t.Fatalf("the readings are %+v, cap reached %v; want one killed and three answered inside the cap", res.Judges, res.CapReached)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	kept, err := readSpending(proc, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	most := 0.0
	for _, s := range kept {
		if s.Spent != nil {
			most = max(most, *s.Spent)
		}
	}
	if !sameSum(most, 0.1) {
		t.Errorf("the killed reading is counted at %v; want five times its price, 0.1", most)
	}
	_, d, err := readRun(proc, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := capRemainder(proc, rec, d, Progress{ReviewsLeft: true, LeftByCell: map[string]int{}}); err != nil {
		t.Errorf("a resume for the readings left would be refused: %v", err)
	}
}

// A try stopped at its own limit, five times its declared price, is shown with
// that reason and never as the run's spending cap.
func TestATryStoppedAtItsOwnLimitIsNotTheRunsCap(t *testing.T) {
	b := testBudget(25)
	f := fly(t, b, atItsEnd)
	if f.m.Budget != 10 || !f.m.Own {
		t.Fatalf("the limit handed over is %v, its own %v; want five times the price, 10, and its own", f.m.Budget, f.m.Own)
	}
	if short := fly(t, testBudget(4), atItsEnd); short.m.Own {
		t.Errorf("a try handed the %v left of the cap is told the limit is its own", short.m.Budget)
	}
	f.m.Report(runner.SpendReport{Cost: 10})
	ctx, m, done := f.meter(context.Background())
	defer done()
	why := (flight{f.spender, ctx, m}).ended()
	if why == "" || byTheCap(why) || b.capped() {
		t.Errorf("a try past its own limit is ended %q, read as the cap %v, the run capped %v; want it ended for its own limit", why, byTheCap(why), b.capped())
	}
}
