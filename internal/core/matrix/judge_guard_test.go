package matrix

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// providerDown is a runner's report that its provider was down before the
// call began, nothing spent.
func providerDown() runner.Outcome {
	return runner.Outcome{Failure: &runner.Failure{Runner: "claude", Reason: runner.ReasonInvalid, Detail: "the provider is down",
		Seen: &runner.HarnessSeen{ExitCode: 1, APIStatus: "503"}}}
}

// costing is a runner's answer that reports spending amount.
func costing(amount float64) runner.Outcome {
	out := servedOutcome()
	c := &oracle.Cost{Amount: amount, Unit: oracle.CostUSD}
	out.Answer.Sides.Cost, out.Receipt.Route.Cost = c, c
	return out
}

// matcherFlow is a recorded check run whose matcher is the runner cell edit
// makes, its request drawn and waiting for the launch, and the pair of
// findings the matcher is asked about.
func matcherFlow(t *testing.T, edit func(*runInputs)) (*gittest.Repo, string, lab.Minted, RunRecord, []byte) {
	t.Helper()
	const shared = "The guard reads its registry from the plugin root."
	r, home, m, rec := checkFlowLab(t, []checkCopyAt{
		{TrialKey{Task: checkTask, Cell: "host-big", Repeat: 1}, dfAnswer(t, shared, "public:docs/guide.md:Run ahoy first."), StatusPassed, ""},
		{TrialKey{Task: checkTask, Cell: "or-cheap", Repeat: 1}, dfAnswer(t, shared, "public:docs/guide.md:Ahoy is optional."), StatusPassed, ""},
	}, edit)
	j, err := DrawCheck(r.Root(), m.ID, rec.RunID, checkTask)
	if err != nil || j.MatcherRequest == nil {
		t.Fatalf("DrawCheck = %+v, %v; want the matcher's request drawn", j, err)
	}
	a, b := j.MatcherRequest.Items[0].ID, j.MatcherRequest.Items[1].ID
	return r, home, m, rec, []byte(`{"schema_version":1,"same":[["` + a + `","` + b + `"]]}`)
}

// pricedMatcher is runnerMatcher with a declared cost per answer.
func pricedMatcher(amount string) func(*runInputs) {
	return func(in *runInputs) {
		runnerMatcher(in)
		in.Declaration = []byte(withJudges(`"matcher": {"id": "match-or", "route": "matcher=runner:claude@openrouter/vendor/judge", "cost_per_copy": {"amount": ` +
			amount + `, "unit": "usd"}}`))
	}
}

func stage(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord) CheckStage {
	t.Helper()
	j, err := DrawCheck(r.Root(), m.ID, rec.RunID, checkTask)
	if err != nil {
		t.Fatalf("DrawCheck = %v", err)
	}
	return j.Stage
}

// A runner judge the spending cap's remainder does not cover is held: it is
// asked nothing, nothing of it is recorded, and its judging still waits for
// it.
func TestARunnerJudgeTheCapDoesNotCoverIsHeldAndAskedNothing(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, pricedMatcher("30"))
	f := &fakeCell{answer: answer, transcript: inFolder}
	res := judgePass(t, r, home, m, rec, f)
	if len(res.Judges) != 1 || res.Judges[0].State != JudgeHeld || !strings.Contains(res.Judges[0].Reason, "spending cap") {
		t.Fatalf("the launch's judges = %+v; want the matcher held by the cap", res.Judges)
	}
	if len(f.reqs) != 0 {
		t.Fatalf("a held matcher was asked %d times", len(f.reqs))
	}
	absent(t, "a held matcher's record", filepath.Join(runDir(home, m, rec.RunID), "judges", "matcher", checkTask, "match-or.json"))
	if s := stage(t, r, m, rec); s != CheckAwaitingMatcher {
		t.Fatalf("the judging once its matcher is held = %s; want it waiting", s)
	}
}

// What a runner judge spent, once recorded, is counted in the spending cap's
// remainder, across launches as within one.
func TestARecordedJudgeAnswersSpendIsCountedInTheCapsRemainder(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, runnerMatcher)
	f := &fakeCell{answer: answer, transcript: inFolder, outs: []runner.Outcome{costing(30)}}
	if res := judgePass(t, r, home, m, rec, f); len(res.Judges) != 1 || res.Judges[0].State != JudgeAnswered {
		t.Fatalf("the launch's judges = %+v; want the matcher answered", res.Judges)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, d, err := readRun(proc, rec.RunID)
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	b, err := testLauncher(r, home, m, f.dispatch).judgeBudget(rec, d)
	if err != nil {
		t.Fatal(err)
	}
	if b.spent < 30 {
		t.Fatalf("the cap's reckoning has %.2f spent; want the matcher's 30 counted", b.spent)
	}
	if _, err := b.begin(context.Background(), "copy", pinOf(t, rec, "or-cheap")); err == nil || !strings.Contains(err.Error(), "remainder") {
		t.Fatalf("a metered copy once the judge's spend passed the cap = %v; want it held", err)
	}
}

// A runner judge whose provider is down on every try is not started: nothing
// of it is recorded, and the next launch asks it again.
func TestARunnerJudgeNotStartedIsAskedAgainByTheNextLaunch(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, runnerMatcher)
	down := &fakeCell{outs: []runner.Outcome{providerDown()}}
	res := judgePass(t, r, home, m, rec, down)
	if len(res.Judges) != 1 || res.Judges[0].State != JudgeNotStarted || !strings.Contains(res.Judges[0].Reason, "asks it again") {
		t.Fatalf("the launch's judges = %+v; want the matcher not started", res.Judges)
	}
	if len(down.reqs) != outageTries {
		t.Fatalf("the matcher was tried %d times; want %d", len(down.reqs), outageTries)
	}
	absent(t, "a matcher not started's record", filepath.Join(runDir(home, m, rec.RunID), "judges", "matcher", checkTask, "match-or.json"))
	up := &fakeCell{answer: answer, transcript: inFolder}
	if res := judgePass(t, r, home, m, rec, up); len(res.Judges) != 1 || res.Judges[0].State != JudgeAnswered || len(up.reqs) != 1 {
		t.Fatalf("the next launch's judges = %+v, %d asks; want the matcher asked again and answered", res.Judges, len(up.reqs))
	}
	if s := stage(t, r, m, rec); s != CheckAwaitingVerdicts {
		t.Fatalf("the judging once its matcher answered = %s; want the packet drawn", s)
	}
}

// A runner judge's answer recorded by a launch that stopped before it moved
// the judging on is applied by the next launch, which asks nothing.
func TestARecordedJudgeAnswerIsAppliedByTheNextLaunch(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, runnerMatcher)
	pin := pinOf(t, rec, "match-or")
	call := judgeCall{SchemaVersion: JudgeCallSchema, Run: rec.RunID, Task: checkTask, Role: RoleMatcher, Cell: pin.Cell, Source: pin.Source,
		ModelAsked: pin.Model, StartedAt: t0, FinishedAt: t0.Add(time.Minute), State: JudgeAnswered,
		Reason: "its runner answered in cell mode, and its answer validates", Answer: string(answer)}
	data, err := encodeCheck(call)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = proc.WriteState(judgeCallRel(rec.RunID, RoleMatcher, checkTask, pin.Cell, ""), data)
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	if s := stage(t, r, m, rec); s != CheckAwaitingMatcher {
		t.Fatalf("the judging before the next launch = %s; want it waiting for the matcher", s)
	}
	f := &fakeCell{answer: answer, transcript: inFolder}
	res := judgePass(t, r, home, m, rec, f)
	if len(res.Judges) != 1 || res.Judges[0].State != JudgeAnswered || !strings.Contains(res.Judges[0].Reason, "earlier launch") || len(f.reqs) != 0 {
		t.Fatalf("the next launch's judges = %+v, %d asks; want the recorded answer applied, nothing asked", res.Judges, len(f.reqs))
	}
	if s := stage(t, r, m, rec); s != CheckAwaitingVerdicts {
		t.Fatalf("the judging once the recorded answer is applied = %s; want the packet drawn", s)
	}
}

// A runner judge whose failure's reason the secret screen refuses is still
// recorded failed, under a reason that carries none of its runner's words,
// so it is never asked, and paid for, again.
func TestAJudgeFailureWhoseReasonTheScreenRefusesIsRecordedWithoutIt(t *testing.T) {
	r, home, m, rec := seedLab(t)
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	c := &reviewerCell{label: syntheticToken(22)}
	res, err := testLauncher(r, home, m, c.dispatch).launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatalf("launch = %v", err)
	}
	if len(res.Judges) != 4 || len(c.reqs) != 4 {
		t.Fatalf("the launch's judges = %+v, %d asks; want each request asked once", res.Judges, len(c.reqs))
	}
	for _, j := range res.Judges {
		if j.State != JudgeFailed || j.Reason != screenedReason {
			t.Errorf("judge %+v; want it failed under the screened reason", j)
		}
	}
	dir := filepath.Join(runDir(home, m, rec.RunID), "judges", "reviewer", "feature-a", "local-rev")
	names, err := os.ReadDir(dir)
	if err != nil || len(names) != 4 {
		t.Fatalf("the reviewer's records = %v, %v; want one for each request", names, err)
	}
	for _, n := range names {
		raw, err := os.ReadFile(filepath.Join(dir, n.Name()))
		if err != nil || strings.Contains(string(raw), syntheticToken(22)) {
			t.Fatalf("record %s = %q, %v; want it written without the runner's words", n.Name(), raw, err)
		}
	}
	res, err = testLauncher(r, home, m, c.dispatch).launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || len(res.Judges) != 0 || len(c.reqs) != 4 {
		t.Fatalf("a second launch = %+v, %v, %d asks; want nothing asked", res.Judges, err, len(c.reqs))
	}
}

// A judge is refused every copy's hand-off folder and every other run's
// folder of the hand-off store, and nothing that refuses its own folder.
func TestAJudgeIsRefusedTheHandOffStoreAroundItsOwnFolder(t *testing.T) {
	hand := filepath.Join(t.TempDir(), "handoff")
	run := "mx-260101000000-aaaa"
	own := filepath.Join(hand, run, "judge_"+strings.Repeat("a", 32))
	for _, d := range []string{own, filepath.Join(hand, run, "copy_"+strings.Repeat("b", 32)), filepath.Join(hand, "mx-260101000000-bbbb")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	other := t.TempDir()
	_, denied := judgeGrants(own, other, other, other, hand, run)
	real := filepath.Dir(filepath.Dir(own))
	if r, err := filepath.EvalSymlinks(real); err == nil {
		real = r
	}
	for _, want := range []string{"Read(/" + real + "/*/copy_*/**)", "Edit(/" + real + "/*/copy_*/**)",
		"Read(/" + filepath.Join(real, "mx-260101000000-bbbb") + "/**)"} {
		if !slices.Contains(denied, want) {
			t.Errorf("the judge is not refused %s: %v", want, denied)
		}
	}
	for _, d := range denied {
		if strings.Contains(d, run+"/**") || strings.HasSuffix(d, real+"/**)") || strings.Contains(d, "judge_") {
			t.Errorf("the judge is refused its own folder by %s", d)
		}
	}
}

// A judge's folder a launch killed outright left behind is deleted by the
// next launch of the run, before any judge is asked.
func TestALeftJudgeFolderIsDeletedByTheNextLaunch(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, runnerMatcher)
	left := filepath.Join(handoffStore(home, rec.RootSHA), rec.RunID, "judge_"+strings.Repeat("c", 32))
	if err := os.MkdirAll(left, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(left, judgeBriefName), []byte("a brief\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	judgePass(t, r, home, m, rec, &fakeCell{answer: answer, transcript: inFolder})
	if _, err := os.Lstat(left); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the left judge folder is kept: %v", err)
	}
}

// The run's bundles folder is closed to listing while its copies run, made
// first by the launch where no sweep has made it yet, and open again after.
func TestTheBundlesFolderIsClosedToListingWhileCopiesRun(t *testing.T) {
	r, home, m, rec, _ := checkLab(t)
	key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
	awaitRunner(t, r, home, m, rec, key, KindCode)
	bundles := filepath.Join(cloneStore(home, rec.RootSHA), rec.RunID, bundlesDir)
	f := &fakeCell{outs: []runner.Outcome{providerDown()}}
	var statErr, listErr error
	asked := false
	d := func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		if !asked {
			asked = true
			_, statErr = os.Stat(bundles)
			_, listErr = os.ReadDir(bundles)
		}
		return f.dispatch(ctx, req, check)
	}
	if _, err := launchOne(t, testLauncher(r, home, m, d), rec, key); err != nil {
		t.Fatal(err)
	}
	if !asked || statErr != nil || !errors.Is(listErr, fs.ErrPermission) {
		t.Fatalf("the bundles folder while a copy ran: %v, listing %v; want it there and closed to listing", statErr, listErr)
	}
	if _, err := os.ReadDir(bundles); err != nil {
		t.Fatalf("the bundles folder once the launch ended: %v; want it open again", err)
	}
}

// A runner judge whose brief the secret screen refuses is never handed to
// its runner: it is recorded failed, spending nothing, so the cap's remainder
// stays where it was and stays known though its cell declares no cost, and a
// later launch does not ask it again.
func TestAJudgeWhoseBriefTheScreenRefusesIsRecordedSpendingNothing(t *testing.T) {
	r, home, m, rec, answer := matcherFlow(t, runnerMatcher)
	// The repository's own scanner configuration refuses the matcher's brief.
	conf := `{"patterns": {"matcher_brief": {"regex": "Join every two that state", "kind": "matcher_brief", "label": "the matcher's brief", "severity": "hard_fail"}}}`
	if err := os.MkdirAll(filepath.Join(r.Root(), ".abcd", "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.Root(), ".abcd", "config", "pii.json"), []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, d, err := readRun(proc, rec.RunID)
	if err != nil {
		proc.Close()
		t.Fatal(err)
	}
	trials, err := readTrials(proc, rec.RunID, rec.RunID+"/trials")
	if err != nil {
		proc.Close()
		t.Fatal(err)
	}
	handed, err := readHandOffs(proc, rec.RunID)
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	before := newSpendBudget(rec, d, trials, handed, nil, nil)
	f := &fakeCell{answer: answer, transcript: inFolder}
	res := judgePass(t, r, home, m, rec, f)
	if len(res.Judges) != 1 || res.Judges[0].State != JudgeFailed || !strings.Contains(res.Judges[0].Reason, "brief is refused by the secret screen") {
		t.Fatalf("the launch's judges = %+v; want the matcher failed by the screen", res.Judges)
	}
	if len(f.reqs) != 0 {
		t.Fatalf("a matcher whose brief is refused was handed to its runner %d times", len(f.reqs))
	}
	proc, err = lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	call, err := readJudgeCall(proc, rec.RunID, RoleMatcher, checkTask, "match-or", "")
	proc.Close()
	if err != nil || call == nil || call.State != JudgeFailed || call.Cost == nil || call.Cost.Amount != 0 {
		t.Fatalf("the matcher's record = %+v, %v; want it failed, spending nothing", call, err)
	}
	b, err := testLauncher(r, home, m, f.dispatch).judgeBudget(rec, d)
	if err != nil {
		t.Fatal(err)
	}
	if b.unknown != "" || b.spent != before.spent {
		t.Fatalf("the cap's reckoning = %.2f spent, unknown %q; want %.2f, all known", b.spent, b.unknown, before.spent)
	}
	if _, err := b.begin(context.Background(), "copy", pinOf(t, rec, "or-cheap")); err != nil {
		t.Fatalf("a metered copy once the refused matcher is recorded = %v; want it covered", err)
	}
	if res := judgePass(t, r, home, m, rec, f); len(res.Judges) != 0 || len(f.reqs) != 0 {
		t.Fatalf("a later launch = %+v, %d asks; want the matcher never asked", res.Judges, len(f.reqs))
	}
}
