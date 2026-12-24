package matrix

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A run's spending stops at its cap while its copies work (spc-2612160118357936
// step 5).

// priceRemote gives each of laneLab's remote cells amount as its cost per copy.
func priceRemote(amount string) func(string) string {
	return func(d string) string {
		for _, m := range []string{"openrouter/vendor/model", "openrouter/vendor/other", "elsewhere/model"} {
			d = strings.Replace(d, `@`+m+`"}`, `@`+m+`", "cost_per_copy": {"amount": `+amount+`, "unit": "usd"}}`, 1)
		}
		return d
	}
}

// spendingLaunch launches every copy of a laneLab at concurrency: each metered
// one on a real process that reports one step at cost and works on until it is
// killed, writing its process id in dir, and each local one on a runner that
// makes its copy only once no metered harness is at work any more.
func spendingLaunch(t *testing.T, concurrency int, cost string) (res LaunchResult, trials map[string]TrialRecord, pids []int, spent []spending) {
	t.Helper()
	r, home, m, rec := laneLab(t, concurrency, 1, priceRemote("10"))
	dir := t.TempDir()
	metered := launchCell(t, home, "#!/bin/sh\necho $$ > '"+dir+"'/$$.pid\n"+
		`echo '{"type":"step_finish","sessionID":"ses_1","part":{"type":"step-finish","reason":"tool-calls","cost":`+cost+`,"tokens":{"input":900,"output":50}}}'`+
		"\nexec /bin/sleep 300\n")
	atWork := func() (n int, all []int) {
		files, _ := filepath.Glob(filepath.Join(dir, "*.pid"))
		for _, f := range files {
			pid := readPid(t, f)
			all = append(all, pid)
			if alive(pid) {
				n++
			}
		}
		return n, all
	}
	l := testLauncher(r, home, m, nil)
	// A cap that ends nothing fails the test, not the machine.
	l.limit = 30 * time.Second
	l.configure = func(pin CellPin) (cellDispatch, error) {
		if pin.Source.Metered() {
			return metered, nil
		}
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			if req.Spend != nil {
				t.Error("a local copy's spending is followed")
			}
			for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
				if n, all := atWork(); len(all) >= concurrency && n == 0 {
					break
				}
			}
			return made().dispatch(ctx, req, check)
		}, nil
	}
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	trials = map[string]TrialRecord{}
	for _, c := range res.Copies {
		if tr, ok := trialOf(t, r, m, rec, c.Key); ok {
			trials[c.Key.Cell] = tr
		}
	}
	_, pids = atWork()
	if spent, err = l.spendings(rec.RunID); err != nil {
		t.Fatal(err)
	}
	return res, trials, pids, spent
}

// checkCapped holds a spendingLaunch's result to want metered copies ended by
// the cap, none of the rest started, and both local copies made.
func checkCapped(t *testing.T, want int, cost float64, res LaunchResult, trials map[string]TrialRecord, pids []int, spent []spending) {
	t.Helper()
	ended, waiting, local := 0, 0, 0
	for _, c := range res.Copies {
		tr, tried := trials[c.Key.Cell]
		switch {
		case strings.HasPrefix(c.Key.Cell, "local"):
			if c.State == HandOffLaunched {
				local++
			}
		case tried:
			ended++
			if tr.Status != StatusNotStarted || !strings.Contains(tr.Reason, "spending cap was reached") {
				t.Errorf("the copy the cap ended is recorded %s (%s); want it not the model's failure, saying why", tr.Status, tr.Reason)
			}
			if tr.Cost == nil || tr.Cost.Amount != cost || tr.ModelTimeMS == 0 {
				t.Errorf("the copy the cap ended keeps the cost %+v and the time %d ms; want %v and its time", tr.Cost, tr.ModelTimeMS, cost)
			}
		case c.State == HandOffAwaitingRunner && strings.Contains(c.Reason, "spending cap"):
			waiting++
		default:
			t.Errorf("copy %s = %+v", c.Key, c)
		}
	}
	if ended != want || waiting != 3-want || local != 2 {
		t.Errorf("%d metered copies were ended, %d wait and %d local ones were made; want %d, %d and 2: %+v", ended, waiting, local, want, 3-want, res.Copies)
	}
	if len(pids) != want {
		t.Errorf("%d metered harnesses were started, want %d", len(pids), want)
	}
	for _, pid := range pids {
		if !pidGone(pid) {
			t.Errorf("the harness %d the cap ended is still at work", pid)
		}
	}
	if !res.CapReached {
		t.Error("the launch does not say the cap was reached")
	}
	sum := 0.0
	for _, s := range spent {
		if s.Spent == nil {
			t.Errorf("no record says what %s spent", s.What)
			continue
		}
		sum += *s.Spent
	}
	if len(spent) != want || sum != float64(want)*cost {
		t.Errorf("the run's records count %v over %d copies; want %v over %d", sum, len(spent), float64(want)*cost, want)
	}
}

// TestACopyOverTheCapIsEndedInItsMiddleAndLocalOnesGoOn: a metered copy that
// reports a step over the cap is ended while it works, nothing metered starts
// after it, and the local lane makes its copies.
func TestACopyOverTheCapIsEndedInItsMiddleAndLocalOnesGoOn(t *testing.T) {
	res, trials, pids, spent := spendingLaunch(t, 1, "30")
	checkCapped(t, 1, 30, res, trials, pids, spent)
}

// TestTwoCopiesInFlightAreCountedTogether: two metered copies in two lanes, each
// well under the cap and over it together, are both ended.
func TestTwoCopiesInFlightAreCountedTogether(t *testing.T) {
	res, trials, pids, spent := spendingLaunch(t, 2, "13")
	checkCapped(t, 2, 13, res, trials, pids, spent)
}

// The cells the budget's own tests spend on: two whose harness reports by step
// and one whose harness reports at its end.
var (
	bySteps  = CellPin{Cell: "steps", Source: SourceProvider, Runner: "opencode"}
	bySteps2 = CellPin{Cell: "steps-2", Source: SourceOpenRouter, Runner: "opencode"}
	unpriced = CellPin{Cell: "unpriced", Source: SourceProvider, Runner: "opencode"}
	atItsEnd = CellPin{Cell: "ends", Source: SourceProvider, Runner: "claude"}
)

// testBudget is a budget of cap whose cells cost 2 a copy, unpriced's aside.
func testBudget(cap float64) *spendBudget {
	price := &Money{Amount: 2, Unit: "usd"}
	d := Declaration{Builders: []Cell{{ID: "steps", CostPerCopy: price}, {ID: "steps-2", CostPerCopy: price}, {ID: "ends", CostPerCopy: price}, {ID: "unpriced"}}}
	return newSpendBudget(RunRecord{SpendCap: &Money{Amount: cap, Unit: "usd"}}, d, nil, nil, nil, nil)
}

// flight is one spender's try: its context, and its meter.
type flight struct {
	*spender
	ctx context.Context
	m   *runner.SpendMeter
}

func fly(t *testing.T, b *spendBudget, pin CellPin) flight {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	s, err := b.begin(ctx, "copy of "+pin.Cell, pin)
	if err != nil {
		t.Fatalf("a copy of %s = %v", pin.Cell, err)
	}
	fctx, m, done := s.meter(context.Background())
	t.Cleanup(done)
	m.Started()
	return flight{s, fctx, m}
}

// ended is why f was ended, "" while it was not.
func (f flight) ended() string {
	var why *runner.SpendStop
	if errors.As(context.Cause(f.ctx), &why) {
		return why.Why
	}
	return ""
}

func usd(n float64) *oracle.Cost { return &oracle.Cost{Amount: n, Unit: oracle.CostUSD} }

func sameSum(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestACopyThatReportsAtItsEndHoldsWhatIsLeftOfTheCap: where five times its
// declared price is more than what is left, such a copy is handed what is left as
// its harness's own limit and holds it, so a copy beside it that reports by step
// cannot spend it and one not yet begun waits for it; an end with a cost gives
// the rest back, and an end with none settles at all it held.
func TestACopyThatReportsAtItsEndHoldsWhatIsLeftOfTheCap(t *testing.T) {
	b := testBudget(10)
	step, end := fly(t, b, bySteps), fly(t, b, atItsEnd)
	if end.m.Budget != 8 || step.m.Budget != 0 {
		t.Fatalf("the limits handed over are %v and %v; want what is left of the cap, 8, and none", end.m.Budget, step.m.Budget)
	}
	waiting := make(chan *spender, 1)
	go func() {
		s, err := b.begin(context.Background(), "a copy that waits", bySteps2)
		if err != nil {
			t.Errorf("a copy that waited = %v", err)
		}
		waiting <- s
	}()
	step.m.Report(runner.SpendReport{Cost: 1.5})
	if step.ended() != "" {
		t.Fatalf("a copy within its own part was ended: %s", step.ended())
	}
	step.m.Report(runner.SpendReport{Cost: 1})
	if !strings.Contains(step.ended(), "held for a copy beside it") || end.ended() != "" {
		t.Fatalf("the copy that spent into what is held was ended %q, and the one that holds it %q", step.ended(), end.ended())
	}
	if err := step.settle(usd(2.5), true); err != nil {
		t.Fatal(err)
	}
	select {
	case s := <-waiting:
		t.Fatalf("a copy began on what another holds: %+v", s)
	case <-time.After(100 * time.Millisecond):
	}
	end.m.Report(runner.SpendReport{Cost: 3})
	if err := end.settle(usd(3), true); err != nil {
		t.Fatal(err)
	}
	if !sameSum(b.spent, 5.5) {
		t.Fatalf("%v is counted; want 5.5", b.spent)
	}
	if err := (<-waiting).settle(nil, false); err != nil {
		t.Fatal(err)
	}
	last := fly(t, b, atItsEnd)
	if last.m.Budget != 4.5 {
		t.Fatalf("the limit handed over is %v; want 4.5", last.m.Budget)
	}
	if err := last.settle(nil, true); err != nil || !sameSum(b.spent, 10) {
		t.Fatalf("%v is counted for an end with no cost (%v); want all it held, to the cap", b.spent, err)
	}
	if _, err := b.begin(context.Background(), "another", bySteps); err == nil || !strings.Contains(err.Error(), "cap") {
		t.Errorf("a copy begun with nothing left = %v", err)
	}
}

// TestWorkReportedAtACostOfZeroIsNeverFree: steps that report tokens and a cost
// of zero count at the person's price for the copy, once, and end the copy where
// that reaches the cap; where its cell declares no price the spending is
// unknown, and nothing metered starts after it, in this launch or the next.
func TestWorkReportedAtACostOfZeroIsNeverFree(t *testing.T) {
	b := testBudget(10)
	f := fly(t, b, bySteps)
	for range 3 {
		f.m.Report(runner.SpendReport{Unpriced: true})
	}
	if f.ended() != "" || !sameSum(b.reported(), 2) {
		t.Fatalf("three steps at a cost of zero are counted %v (ended %q); want the copy's price, 2, once", b.reported(), f.ended())
	}
	// Its answer's own figure is the zero nobody believes.
	if err := f.settle(usd(0), true); err != nil || !sameSum(b.spent, 2) {
		t.Fatalf("%v is counted (%v); want 2", b.spent, err)
	}
	u := fly(t, b, unpriced)
	var last spending
	b.keep = func(_, _ string, s spending) error { last = s; return nil }
	u.m.Report(runner.SpendReport{Unpriced: true})
	for _, when := range []string{"at work", "done"} {
		if _, err := b.begin(context.Background(), "another", bySteps); err == nil || !strings.Contains(err.Error(), "cost_per_copy") {
			t.Errorf("a copy begun once one with no price, %s, worked at a cost of zero = %v; want it held, naming the price", when, err)
		}
		if err := u.settle(usd(0), true); err != nil {
			t.Fatal(err)
		}
	}
	if !last.Unknown {
		t.Errorf("the run's record of it is %+v; want its spending unknown", last)
	}
	tight := testBudget(3)
	one := fly(t, tight, bySteps)
	one.m.Report(runner.SpendReport{Cost: 1})
	one.m.Report(runner.SpendReport{Unpriced: true})
	if one.ended() != capReached {
		t.Errorf("a price that reaches the cap ended the copy %q", one.ended())
	}
}

// TestAnUnreadableStepEndsItsCopy: it alone, counted at its declared cost at
// least, since what the step cost is not known.
func TestAnUnreadableStepEndsItsCopy(t *testing.T) {
	b := testBudget(10)
	f, beside := fly(t, b, bySteps), fly(t, b, bySteps2)
	f.m.Report(runner.SpendReport{Cost: 0.5})
	f.m.Report(runner.SpendReport{Unread: true})
	if !strings.Contains(f.ended(), "could not be read") || beside.ended() != "" {
		t.Fatalf("the copy was ended %q and the one beside it %q", f.ended(), beside.ended())
	}
	if err := f.settle(usd(0.5), true); err != nil || !sameSum(b.spent, 2) {
		t.Errorf("%v is counted (%v); want its declared 2", b.spent, err)
	}
}

// steppingLab is a run of two copies of one priced metered cell, made one after
// the other: the first finishes a step at cost first and works on until it is
// killed, the second the same at second.
func steppingLab(t *testing.T, first, second string) (*gittest.Repo, lab.Minted, RunRecord, *copyLauncher, [2]TrialKey) {
	t.Helper()
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"settings": {"temperature": 0.6}`,
			`"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 2, "unit": "usd"}`, 1))
	})
	keys := [2]TrialKey{{Task: "feature-a", Cell: "or-cheap", Repeat: 1}, {Task: "feature-a", Cell: "or-cheap", Repeat: 2}}
	for _, k := range keys {
		awaitRunner(t, r, home, m, rec, k, KindCode)
	}
	ran := filepath.Join(t.TempDir(), "ran")
	d := launchCell(t, home, "#!/bin/sh\ncost="+first+"\nif [ -e '"+ran+"' ]; then cost="+second+"; fi\n: > '"+ran+"'\n"+
		`echo '{"type":"step_finish","sessionID":"ses_1","part":{"type":"step-finish","reason":"tool-calls","cost":'$cost',"tokens":{"input":900,"output":50}}}'`+
		"\nexec /bin/sleep 300\n")
	l := testLauncher(r, home, m, d)
	l.limit = 3 * time.Second
	return r, m, rec, l, keys
}

// TestACopyCutOffCountsAtItsDeclaredCostAtLeast: a copy killed at its limit, in
// a step no one reports, spent more than it said, so it counts at its declared
// cost, or at what it said where that is more.
func TestACopyCutOffCountsAtItsDeclaredCostAtLeast(t *testing.T) {
	_, _, rec, l, keys := steppingLab(t, "0.5", "3")
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
		t.Fatal(err)
	}
	kept, err := l.spendings(rec.RunID)
	if err != nil || len(kept) != 2 {
		t.Fatalf("the run's spending records read %+v, %v; want two", kept, err)
	}
	for _, s := range kept {
		want := map[string]float64{copySpend(keys[0]): 2, copySpend(keys[1]): 3}[s.What]
		if s.Spent == nil || !sameSum(*s.Spent, want) {
			t.Errorf("%s was cut off and is counted %+v; want %v", s.What, s, want)
		}
	}
}

// TestACopyEndedOverTheCapLeavesItsCellUnrankedAndOneAtItsLimitDoesNot: of two
// copies cut off at work, the one its limit ended is its model's failure, in the
// rates, and the one the spending cap ended is in none, so its cell is unranked
// and the report names that copy alone, with the cap as why.
func TestACopyEndedOverTheCapLeavesItsCellUnrankedAndOneAtItsLimitDoesNot(t *testing.T) {
	r, m, rec, l, keys := steppingLab(t, "0.5", "30")
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || !res.CapReached {
		t.Fatalf("the launch = %+v, %v; want its cap reached", res, err)
	}
	if tr, ok := trialOf(t, r, m, rec, keys[0]); !ok || tr.Status != StatusFailed || tr.cutShort() {
		t.Errorf("the copy at its limit = %+v; want it tried and failed", tr)
	}
	if tr, ok := trialOf(t, r, m, rec, keys[1]); !ok || tr.Status != StatusNotStarted || !tr.cutShort() {
		t.Errorf("the copy over the cap = %+v; want it not run, its model begun", tr)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if got := rep.CutShortOf("feature-a", "or-cheap"); len(got) != 1 || got[0] != 2 {
		t.Errorf("the copies that leave the cell unranked are %v; want repeat 2, the one over the cap", got)
	}
	if c := codeCell(t, rep, "or-cheap"); c.PassAt1.Attempts != 1 || c.PassAt1.Passed != 0 || c.NotStarted != 1 {
		t.Errorf("the cell = %+v; want one attempt, the copy at its limit, and one that did not run", c)
	}
	if said := strings.Join(rep.Limitations, "\n"); !strings.Contains(said, "(repeat 2) did not run") || !strings.Contains(said, capReached) ||
		!strings.Contains(said, "or-cheap is not ranked on feature-a") || strings.Contains(said, "(repeat 1) did not run") {
		t.Errorf("the limitations do not say which copy the cap ended and what that does:\n%s", said)
	}
}

// TestTheNextLaunchCountsWhatTheRunsRecordsHeld: a launch killed outright wrote
// what each copy held and not what it spent, so the next counts all it held,
// and one that settled counts at what it spent, whatever its trial says.
func TestTheNextLaunchCountsWhatTheRunsRecordsHeld(t *testing.T) {
	r, home, m, rec := laneLab(t, 1, 1, priceRemote("10"))
	l := testLauncher(r, home, m, made().dispatch)
	key := func(cell string) string { return copySpend(TrialKey{Task: "feature-a", Cell: cell, Repeat: 1}) }
	keep, spent := l.keepSpending(rec.RunID), 4.0
	for i, s := range []spending{
		{What: key("or-cheap"), Cell: "or-cheap", Held: 18},
		{What: key("or-dear"), Cell: "or-dear", Held: 10},
		{What: key("or-dear"), Cell: "or-dear", Held: 10, Spent: &spent},
	} {
		s.SchemaVersion = spendingSchema
		id, stage := fmt.Sprintf("%016d", min(i, 1)), "held"
		if s.Spent != nil {
			stage = "spent"
		}
		if err := keep(id, stage, s); err != nil {
			t.Fatal(err)
		}
	}
	kept, err := l.spendings(rec.RunID)
	if err != nil || len(kept) != 2 {
		t.Fatalf("the run's spending records read %+v, %v; want two", kept, err)
	}
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range res.Copies {
		if metered := !strings.HasPrefix(c.Key.Cell, "local"); metered && c.State != HandOffAwaitingRunner {
			t.Errorf("copy %s was launched with 22 of the cap's 25 held or spent: %+v", c.Key, c)
		}
	}
	if err := os.WriteFile(filepath.Join(runDir(home, m, rec.RunID), "spending", "0000000000000009.held.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err == nil || !strings.Contains(err.Error(), "spending record") {
		t.Errorf("a launch over a spending record that does not read = %v; want it refused", err)
	}
}

// TestAJudgesSpendingIsHeldAndFollowedAsACopysIs: a runner judge whose harness
// reports at its end is handed five times its declared price as its limit, and
// counts at all of it where its end reports no cost.
func TestAJudgesSpendingIsHeldAndFollowedAsACopysIs(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, pricedMatcher("2"))
	silent := servedOutcome()
	silent.Answer.Sides.Cost, silent.Receipt.Route.Sides.Cost = nil, nil
	f := &fakeCell{outs: []runner.Outcome{silent}, answer: answer, transcript: inFolder}
	res := judgePass(t, r, home, m, rec, f)
	if len(res.Judges) != 1 || res.Judges[0].State != JudgeAnswered || len(f.reqs) != 1 {
		t.Fatalf("the launch's judges = %+v; want the matcher answered", res.Judges)
	}
	if sp := f.reqs[0].Spend; sp == nil || sp.Budget != 10 {
		t.Fatalf("the judge was handed the limit %+v; want five times its price, 10", sp)
	}
	kept, err := testLauncher(r, home, m, nil).spendings(rec.RunID)
	if err != nil || len(kept) != 1 || kept[0].Spent == nil || !sameSum(*kept[0].Spent, f.reqs[0].Spend.Budget) {
		t.Errorf("the judge is counted %+v (%v); want all it held, %v", kept, err, f.reqs[0].Spend.Budget)
	}
}

// TestNoTryStartsOnceItsCopyWasEndedOverTheCap: a copy waiting between its tries,
// or not yet at its first, as the cap is reached starts none after it and counts
// for nothing it did not spend; and a harness that reports at its end is handed
// on a later try only what its earlier ones left of what it holds.
func TestNoTryStartsOnceItsCopyWasEndedOverTheCap(t *testing.T) {
	b := testBudget(10)
	var kept []spending
	b.keep = func(_, stage string, s spending) error {
		if stage == "spent" {
			kept = append(kept, s)
		}
		return nil
	}
	waiting, err := b.begin(context.Background(), "a copy not yet at its first try", bySteps2)
	if err != nil {
		t.Fatal(err)
	}
	fly(t, b, bySteps).m.Report(runner.SpendReport{Cost: 10})
	ctx, m, done := waiting.meter(context.Background())
	defer done()
	if f := (flight{waiting, ctx, m}); f.ended() == "" {
		t.Error("a copy's first try began after the cap was reached")
	}
	m.Started()
	if err := waiting.settle(nil, waiting.started()); err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || kept[0].Spent == nil || *kept[0].Spent != 0 {
		t.Errorf("the copy that never started is counted %+v; want nothing spent", kept)
	}

	b = testBudget(10)
	f := fly(t, b, atItsEnd)
	for _, want := range []float64{6, 2} {
		f.m.Report(runner.SpendReport{Cost: 4})
		_, m, done := f.meter(context.Background())
		defer done()
		f.m = m
		if !sameSum(m.Budget, want) {
			t.Errorf("a later try is handed %v; want what the copy has left, %v", m.Budget, want)
		}
	}
	f.m.Report(runner.SpendReport{Cost: 2})
	ctx, m, done = f.meter(context.Background())
	defer done()
	if f := (flight{f.spender, ctx, m}); f.ended() == "" {
		t.Errorf("a try began with %v left of what its copy holds", m.Budget)
	}
}
