package matrix

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// The tests in this file are iss-2612160134060530: a copy whose launch was
// refused or ended by something apart from its model did not run, so it is
// never scored, and every failure of the model's own still is.

func failing(f runner.Failure) runner.Outcome {
	if f.Runner == "" {
		f.Runner = "opencode"
	}
	if f.Detail == "" {
		f.Detail = "it said no"
	}
	return runner.Outcome{Failure: &f, Receipt: runner.RoleReceipt{Role: "implementer", Route: runner.RouteRecord{Asked: "opencode", Ran: "none"}}}
}

func seen(status string, spent bool) *runner.HarnessSeen {
	return &runner.HarnessSeen{ExitCode: 1, APIStatus: status, Spent: spent}
}

// TestALaunchFaultIsNotStartedWithItsReason: each failure that is not the
// model's leaves the copy not started after one try, naming why and what the
// runner's failure said.
func TestALaunchFaultIsNotStartedWithItsReason(t *testing.T) {
	for _, tc := range []struct {
		name string
		fl   runner.Failure
		says string
	}{
		{"a program missing", runner.Failure{Reason: runner.ReasonAbsent}, "was not started"},
		{"a launch abcd refused", runner.Failure{Reason: runner.ReasonFailed, Unstarted: true}, "was not started"},
		{"a login refused", runner.Failure{Reason: runner.ReasonLogin}, "login or key"},
		{"a key refused", runner.Failure{Reason: runner.ReasonRefused, Seen: seen("401", false)}, "login or key"},
		{"the spending cap", runner.Failure{Reason: runner.ReasonRefused, Seen: seen("402", true)}, "spending cap"},
		{"the provider down at work", runner.Failure{Reason: runner.ReasonRefused, Seen: seen("503", true)}, "provider"},
		{"its own receipt refused", runner.Failure{Reason: runner.ReasonInvalid, EndedOn: "receipt"}, "refused the receipt abcd named"},
	} {
		s := &scripted{outs: []runner.Outcome{failing(tc.fl)}}
		res, err := runCopy(context.Background(), openRouterPin, 3, noWait, s.make)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != StatusNotStarted || res.Made() || len(s.pins) != 1 {
			t.Errorf("%s: %+v after %d tries; want the copy not started after one", tc.name, res, len(s.pins))
		}
		if !strings.Contains(res.Reason, tc.says) || !strings.Contains(res.Reason, "it said no") {
			t.Errorf("%s: the reason %q does not say %q and what its runner said", tc.name, res.Reason, tc.says)
		}
	}
}

// TestACellWhoseProgramIsMissingIsNotStarted: the same through the runners'
// real cell mode, with no opencode on PATH.
func TestACellWhoseProgramIsMissingIsNotStarted(t *testing.T) {
	c := newRealCell(t, "", 0)
	t.Setenv("PATH", t.TempDir())
	res, err := runCopy(context.Background(), openRouterPin, 3, noWait, c.make)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusNotStarted || !strings.Contains(res.Reason, "not on PATH") {
		t.Fatalf("a copy with no program to run it = %+v; want it not started, saying why", res)
	}
}

// refusedSession is the session opencode 1.18.31 ended on a refused write, as
// its run mode wrote it, the refused path in place.
func refusedSession(t *testing.T, dir, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "runner", "testdata", "opencode-refused-1.18.31.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReplacer("@DIR@", dir, "@RECEIPT@", path).Replace(strings.TrimSpace(string(raw)))
}

// TestACopyEndedOnItsOwnReceiptDidNotRun: a launched copy whose recorded
// session ended on its own receipt's path is recorded not started, with its
// reason and what it spent, unscored, unchecked and in no review, though its
// model had worked; one that ended on a path the model chose, one that
// stopped with nothing changed, and one its time ran out on are its cell's
// failures.
func TestACopyEndedOnItsOwnReceiptDidNotRun(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream func(t *testing.T, clone, hand string) string
		status TrialStatus
		// flagged says the failed copy names the path its session ended on.
		flagged bool
	}{
		{"its receipt", func(t *testing.T, clone, hand string) string {
			return refusedSession(t, clone, filepath.Join(hand, receiptName(KindCode)))
		}, StatusNotStarted, false},
		{"a sibling of its receipt", func(t *testing.T, clone, hand string) string {
			return refusedSession(t, clone, filepath.Join(hand, "notes.json"))
		}, StatusFailed, true},
		{"a path elsewhere", func(t *testing.T, clone, _ string) string { return refusedSession(t, clone, "/nowhere/notes") }, StatusFailed, true},
		{"no refusal, and nothing changed", func(t *testing.T, _, _ string) string { return openCodeStream(t) }, StatusFailed, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, home, m, rec, _ := checkLab(t)
			key := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}
			clone := awaitRunner(t, r, home, m, rec, key, KindCode)
			hand := handoffDir(handoffStore(home, rec.RootSHA), rec.RunID, cloneAlias(t, home, m, rec, key))
			d := launchCell(t, home, fakeOpenCode(t.TempDir(), "", tc.stream(t, clone, hand), 0))
			res, err := launchOne(t, testLauncher(r, home, m, d), rec, key)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := trialOf(t, r, m, rec, key)
			if !ok || got.Status != tc.status || got.Score != nil || len(res.Copies) != 1 || res.Copies[0].Status != tc.status {
				t.Fatalf("the copy = %+v, %+v; want it %s with no score", got, res.Copies, tc.status)
			}
			if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err == nil {
				t.Error("a review was drawn of a copy with no score")
			}
			if tc.status == StatusFailed {
				if !got.Failed() {
					t.Error("the copy is not its cell's failure")
				}
				if (got.RefusedPath != "") != tc.flagged || tc.flagged && !strings.Contains(got.Reason, got.RefusedPath) {
					t.Errorf("the failed copy is flagged with %q (%q); want a path named: %v", got.RefusedPath, got.Reason, tc.flagged)
				}
				if tc.flagged {
					f, err := ReadFindings(r.Root(), m.ID, rec.RunID, LaunchResult{})
					if err != nil {
						t.Fatal(err)
					}
					var noted []TryNote
					for _, b := range f.Builders {
						noted = append(noted, b.Refused...)
					}
					if len(noted) != 1 || noted[0].Key != key || len(noted[0].Files) != 1 || noted[0].Files[0] != got.RefusedPath {
						t.Errorf("the findings flag %+v; want %s with its path %q", noted, key, got.RefusedPath)
					}
				}
				return
			}
			if got.Attempted() || got.Failed() || got.Compliance != nil || !strings.Contains(got.Reason, "receipt") {
				t.Errorf("a copy that did not run is counted or checked, or does not say why: %+v", got)
			}
			if got.Usage.PromptTokens != 2 || got.Cost == nil || got.ModelTimeMS < 1 || !got.began() {
				t.Errorf("what the copy had spent is not recorded: %+v", got)
			}
			if got.RefusedPath != "" || strings.Contains(got.Reason, "chose") {
				t.Errorf("a copy that did not run is flagged with a path: %+v", got)
			}
			if strings.Contains(got.Reason, home) {
				t.Errorf("the reason names a path of this machine: %q", got.Reason)
			}
		})
	}
}

// TestWhatACopyThatDidNotRunSpentCountsAgainstTheCap: a copy whose model had
// begun before something else ended it spent, so its cost, or its cell's
// declared one where its stream shows none, is held against the spending cap
// by the launch it ran in and by the next.
func TestWhatACopyThatDidNotRunSpentCountsAgainstTheCap(t *testing.T) {
	for name, used := range map[string]*runner.Spend{
		"its cost":     {Usage: &oracle.Usage{PromptTokens: 10}, Cost: &oracle.Cost{Amount: 11, Unit: oracle.CostUSD}},
		"none it says": nil,
	} {
		t.Run(name, func(t *testing.T) {
			r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
				in.Declaration = []byte(strings.Replace(string(in.Declaration), `"settings": {"temperature": 0.6}`,
					`"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 10, "unit": "usd"}`, 1))
			})
			for rep := 1; rep <= 3; rep++ {
				awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: rep}, KindCode)
			}
			f := &fakeCell{outs: []runner.Outcome{failing(runner.Failure{Reason: runner.ReasonInvalid, EndedOn: "receipt", Used: used})}}
			for range 2 {
				// 25 cap: two copies fit, and the third does not, in this
				// launch or in the next.
				if _, err := testLauncher(r, home, m, f.dispatch).launch(context.Background(), rec.RunID, nil, nil); err != nil {
					t.Fatal(err)
				}
				if len(f.reqs) != 2 {
					t.Fatalf("%d copies were launched; want the cap to hold the third", len(f.reqs))
				}
			}
		})
	}
}

// TestACopyThatNeverBeganCarriesNoSpend: only a copy whose model had begun,
// which its time says, carries tokens or a cost, and none carries a score.
func TestACopyThatNeverBeganCarriesNoSpend(t *testing.T) {
	_, _, _, rec, _ := checkLab(t)
	tr := codeTrial(t, rec, "or-cheap", 1, StatusNotStarted)
	tr.Cost = &oracle.Cost{Amount: 0.5, Unit: oracle.CostUSD}
	if tr.validate() == nil {
		t.Error("a copy that never began was admitted with a cost")
	}
	tr.ModelTimeMS = 1
	if err := tr.validate(); err != nil {
		t.Errorf("a copy that had begun was refused its cost: %v", err)
	}
	tr.Score = &Score{Total: 1}
	if tr.validate() == nil {
		t.Error("a copy that did not run was admitted with a score")
	}
}

// TestTheReportNamesEachCopyThatDidNotRunWithItsReason: the copies that did
// not run are in no rate, and are named by their repeats under each reason;
// what one had spent is in its cell's total and not in its cost per pass.
func TestTheReportNamesEachCopyThatDidNotRunWithItsReason(t *testing.T) {
	r, _, m, rec := reportLab(t)
	before, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for rep := 6; rep <= 7; rep++ {
		tr := codeTrial(t, rec, "or-cheap", rep, StatusNotStarted)
		tr.Reason, tr.ModelTimeMS, tr.Cost = "its harness refused the receipt", 1, &oracle.Cost{Amount: 4, Unit: oracle.CostUSD}
		if err := writeTrial(r.Root(), m.ID, tr); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	was, now := codeCell(t, before, "or-cheap"), codeCell(t, rep, "or-cheap")
	if now.NotStarted != 3 || now.PassAt1.Attempts != was.PassAt1.Attempts || now.ModelTimeMS != was.ModelTimeMS {
		t.Errorf("or-cheap = %+v; want three copies apart and its rates as they were: %+v", now, was)
	}
	if now.Costs[0].Total != was.Costs[0].Total+8 || *now.Costs[0].PerPass != *was.Costs[0].PerPass {
		t.Errorf("or-cheap's costs = %+v, were %+v; want the total 8 more and the cost per pass the same", now.Costs, was.Costs)
	}
	said := strings.Join(rep.Limitations, "\n")
	for _, want := range []string{"1 copies of feature-a on or-cheap (repeat 4) did not run: the provider was down before the copy began",
		"2 copies of feature-a on or-cheap (repeats 6 and 7) did not run: its harness refused the receipt"} {
		if !strings.Contains(said, want) {
			t.Errorf("the report does not say %q:\n%s", want, said)
		}
	}
}

// TestTheReportNamesEachCopyWhoseLastTurnStoppedAtTheOutputCap: a failed copy whose
// reason says its last turn stopped at the harness's output cap is named by its
// repeats in a limitation, and stays a failure in its cell's rate; a failed copy
// that says nothing of the kind is not named (iss-2612160134088532).
func TestTheReportNamesEachCopyWhoseLastTurnStoppedAtTheOutputCap(t *testing.T) {
	r, _, m, rec := reportLab(t)
	before, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(before.Limitations, "\n"), "output cap") {
		t.Fatalf("a run with no such copy names the cap:\n%s", strings.Join(before.Limitations, "\n"))
	}
	for rep := 6; rep <= 7; rep++ {
		tr := codeTrial(t, rec, "or-cheap", rep, StatusFailed)
		tr.Reason = "runner opencode invalid inside the cell: it wrote no receipt; the model's last turn " + outputCapStop +
			" (finish reason length), a turn cut short and not a model that chose to stop"
		addTrial(t, r.Root(), m.ID, tr)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if was, now := codeCell(t, before, "or-cheap").PassAt1, codeCell(t, rep, "or-cheap").PassAt1; now.Attempts != was.Attempts+2 {
		t.Errorf("the two copies are failures of their cell: %+v, was %+v", now, was)
	}
	want := "2 copies of feature-a on or-cheap (repeats 6 and 7) failed with their model's last turn stopped at the harness's output cap, a turn cut short and not a model that chose to stop"
	if said := strings.Join(rep.Limitations, "\n"); !strings.Contains(said, want) {
		t.Errorf("the report does not say %q:\n%s", want, said)
	}
}

// addTrial writes tr beside its run's others.
func addTrial(t *testing.T, root, labID string, tr TrialRecord) {
	t.Helper()
	if err := writeTrial(root, labID, tr); err != nil {
		t.Fatal(err)
	}
}

// cutShortTrial is copy repeat of cell on feature-a, ended by its provider once
// its model had begun.
func cutShortTrial(t *testing.T, rec RunRecord, cell string, repeat int) TrialRecord {
	t.Helper()
	tr := codeTrial(t, rec, cell, repeat, StatusNotStarted)
	tr.Reason, tr.ModelTimeMS = "its provider went down once it had begun", 1
	return tr
}

// TestACellWithACopyCutShortIsUnrankedUntilItIsMadeAgain: a copy something apart
// from its model ended once the model had begun is in no rate, and the cell's
// comparisons are not ranked: the report names the copy and why, and how it is
// made again. A copy whose model never began changes no ranking.
func TestACellWithACopyCutShortIsUnrankedUntilItIsMadeAgain(t *testing.T) {
	r, _, m, rec := reportLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"max": 20}`, `"max": 20, "min_difference": 0.95}`, 1))
	})
	addTrial(t, r.Root(), m.ID, codeTrial(t, rec, "or-cheap", 6, StatusNotStarted))
	before, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if c := before.Code[0].Comparisons[0]; !c.Ranked || len(before.CutShort) != 0 {
		t.Fatalf("with copies that never began the comparison = %+v, cut short %+v; want it ranked and none", c, before.CutShort)
	}
	addTrial(t, r.Root(), m.ID, cutShortTrial(t, rec, "or-cheap", 7))
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	c := rep.Code[0].Comparisons[0]
	if c.Ranked || c.Ahead != "" || !strings.Contains(c.Note, "or-cheap is not ranked until repeat 7") || strings.Contains(c.Note, "chance") {
		t.Errorf("the comparison = %+v; want it unranked until repeat 7 is made again", c)
	}
	if was := before.Code[0].Comparisons[0]; *c.Difference != *was.Difference || codeCell(t, rep, "or-cheap").PassAt1.Attempts != codeCell(t, before, "or-cheap").PassAt1.Attempts {
		t.Errorf("the copy moved a rate: %+v, was %+v", c, was)
	}
	if got := rep.CutShortOf("feature-a", "or-cheap"); len(got) != 1 || got[0] != 7 || len(rep.CutShortOf("feature-a", "host-big")) != 0 {
		t.Errorf("or-cheap's copies cut short = %v; want repeat 7, and none of host-big's", got)
	}
	if said := strings.Join(rep.Limitations, "\n"); !strings.Contains(said, "1 copies of feature-a on or-cheap (repeat 7) did not run: its provider went down once it had begun") ||
		!strings.Contains(said, "or-cheap is not ranked on feature-a") {
		t.Errorf("the limitations do not name the copy, why, and that its cell is unranked:\n%s", said)
	}
	if said := strings.Join(rep.Improvements, "\n"); !strings.Contains(said, "abcd lab matrix rerun") {
		t.Errorf("the improvements do not say how the copy is made again:\n%s", said)
	}
	// An experiment's lab is not run again, so there it is a new experiment's.
	b := reportBuilder{decl: Declaration{Experiment: &Experiment{}}, cutShort: rep.CutShort}
	b.cutShortLimits()
	if said := strings.Join(b.improves, "\n"); !strings.Contains(said, "in a new experiment") || strings.Contains(said, "rerun") {
		t.Errorf("an experiment's improvements = %q; want a new experiment named", said)
	}
}

// TestAWritersRatingWithACopyCutShortIsUnranked: the same of a written page's
// ratings: the model is separable from none and none from it.
func TestAWritersRatingWithACopyCutShortIsUnranked(t *testing.T) {
	b := reportBuilder{cutShort: []CutShortCopies{{Task: "doc-page", Cell: "b", Repeats: []int{2}}}}
	ratings := []BTRating{{Model: "a", Separable: true, SeparableFrom: []string{"b", "c"}}, {Model: "b", Separable: true, SeparableFrom: []string{"a", "c"}},
		{Model: "c", Separable: true, SeparableFrom: []string{"b"}}}
	b.unrankModels("doc-page", ratings)
	if raw, err := json.Marshal(ratings); err != nil || strings.Contains(string(raw), `"separable_from":null`) {
		t.Errorf("a rating's separable_from is null where it is separable from none: %s %v", raw, err)
	}
	for i, want := range []BTRating{{Model: "a", Separable: true, SeparableFrom: []string{"c"}}, {Model: "b", Unranked: true}, {Model: "c"}} {
		got := ratings[i]
		if got.Unranked != want.Unranked || got.Separable != want.Separable || strings.Join(got.SeparableFrom, " ") != strings.Join(want.SeparableFrom, " ") {
			t.Errorf("%s = %+v, want %+v", want.Model, got, want)
		}
	}

	r, _, m, rec := reportLab(t)
	writingRun(t, r, m, rec, 3)
	tr := cutShortTrial(t, rec, "or-cheap", 4)
	tr.Key.Task, tr.Kind, tr.Intent = "doc-page", KindWriting, ""
	addTrial(t, r.Root(), m.ID, tr)
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range rep.Writing[0].Ratings {
		if got.Unranked != (got.Model == "or-cheap") || got.Separable {
			t.Errorf("%+v; want or-cheap alone unranked, and neither separable", got)
		}
	}
	if said := strings.Join(rep.Limitations, "\n"); strings.Contains(said, "the model or-cheap cannot be separated") {
		t.Errorf("an unranked model is also called one that cannot be separated:\n%s", said)
	}
}

// TestACopyWhoseModelWorkedIsNotTriedAgain: a provider that went down once the
// model had worked leaves its copy cut short after one try, in a session that
// reports no spend, since its clone holds what the model left there.
func TestACopyWhoseModelWorkedIsNotTriedAgain(t *testing.T) {
	s := &scripted{outs: []runner.Outcome{failing(runner.Failure{Reason: runner.ReasonRefused, Worked: true, Seen: seen("503", false)})}}
	res, err := runCopy(context.Background(), openRouterPin, 3, noWait, s.make)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != StatusNotStarted || len(s.pins) != 1 || !strings.Contains(res.Reason, "once it had begun") {
		t.Errorf("%+v after %d tries; want the copy not started after one, its model begun", res, len(s.pins))
	}
}

// TestAnOlderRunsRecordsReadAsTheyWereScored: the trials an abcd before this
// change wrote still load: a copy it scored failed on a launch fault stays a
// failure, since its record says no more than that its runner failed, and one
// it left not started on an outage stays in no rate.
func TestAnOlderRunsRecordsReadAsTheyWereScored(t *testing.T) {
	r, _, m, rec, _ := checkLab(t)
	const older = `{"schema_version":1,"run":"@RUN@","key":{"task":"feature-a","cell":"or-cheap","repeat":@REPEAT@},"kind":"code",` +
		`"intent":"itd-2610161733316518","frozen_commit":"@COMMIT@","source":"openrouter","runner":"opencode","harness_version":"",` +
		`"model_asked":"openrouter/vendor/model","model_served":"","served_provider":"","settings":null,@STATUS@,"score":null,` +
		`"compliance":null,"roles":[],"calls":[],"fallbacks":[],"usage":{},"cost":null,` +
		`"started_at":"2026-12-14T15:10:00Z","finished_at":"2026-12-14T15:10:31Z","model_time_ms":@TIME@,"gate_wait_ms":0,"unpinned":[]}`
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	for repeat, c := range map[string][2]string{
		"1": {`"status":"failed","reason":"runner opencode invalid inside the cell: the contract's validator refused: the copy wrote no answer at the Receipt path"`, "31000"},
		"2": {`"status":"not_started","reason":"the provider was down or throttling before the copy began, on all 3 tries on the cell's pin"`, "0"},
	} {
		text := strings.NewReplacer("@RUN@", rec.RunID, "@REPEAT@", repeat, "@COMMIT@", rec.FrozenCommit, "@STATUS@", c[0], "@TIME@", c[1]).Replace(older)
		if err := proc.WriteState(rec.RunID+"/trials/feature-a/or-cheap/"+repeat+".json", []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("an older run's report = %v", err)
	}
	cell := codeCell(t, rep, "or-cheap")
	if cell.PassAt1.Attempts != 1 || cell.PassAt1.Passed != 0 || cell.NotStarted != 1 {
		t.Fatalf("an older run reads %+v; want its failure counted and its outage apart, as they were recorded", cell)
	}
}

// TestARunnerJudgeALaunchFaultStoppedIsAskedAgainUnlessItSpent: a runner judge
// something apart from its model stopped before it began is asked again by the
// next launch; one whose model had begun is recorded failed with what it
// spent, so it is never paid for twice and the cap counts it.
func TestARunnerJudgeALaunchFaultStoppedIsAskedAgainUnlessItSpent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fl    runner.Failure
		state JudgeState
	}{
		{"its login is refused", runner.Failure{Reason: runner.ReasonLogin}, JudgeNotStarted},
		{"the provider went down at work", runner.Failure{Reason: runner.ReasonRefused, Seen: seen("503", true),
			Used: &runner.Spend{Cost: &oracle.Cost{Amount: 30, Unit: oracle.CostUSD}}}, JudgeFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, home, m, rec, _ := matcherFlow(t, runnerMatcher)
			f := &fakeCell{outs: []runner.Outcome{failing(tc.fl)}}
			res := judgePass(t, r, home, m, rec, f)
			if len(res.Judges) != 1 || res.Judges[0].State != tc.state {
				t.Fatalf("the launch's judges = %+v; want the matcher %s", res.Judges, tc.state)
			}
			if tc.state != JudgeFailed {
				return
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
			if err != nil || b.spent < 30 {
				t.Fatalf("the cap's reckoning has %.2f spent, %v; want the matcher's 30 counted", b.spent, err)
			}
		})
	}
}

// TestAModelsOwnFailureIsNeverNotStarted: a launch that reached its limit, one
// whose answer does not hold, one whose output cannot be read and one whose
// request was too long are the copy's failure after one try, however far its
// model had got, so a copy is never taken out of its cell's count on a guess.
func TestAModelsOwnFailureIsNeverNotStarted(t *testing.T) {
	for _, tc := range []struct {
		name string
		fl   runner.Failure
	}{
		{"a limit reached", runner.Failure{Reason: runner.ReasonFailed, Worked: true, Seen: &runner.HarnessSeen{ExitCode: -1, Spent: true}}},
		{"an answer that does not validate", runner.Failure{Reason: runner.ReasonInvalid}},
		{"an output that does not parse", runner.Failure{Reason: runner.ReasonUnparsable}},
		{"a request too long", runner.Failure{Reason: runner.ReasonRefused, Seen: seen("400", true)}},
	} {
		s := &scripted{outs: []runner.Outcome{failing(tc.fl)}}
		res, err := runCopy(context.Background(), openRouterPin, 3, noWait, s.make)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != StatusFailed || len(s.pins) != 1 {
			t.Errorf("%s: %+v after %d tries; want the copy failed after one", tc.name, res, len(s.pins))
		}
	}
}

// A reason whose validator detail merely holds the bare phrase, with no clause
// the writer appends, is not a stopped-short copy; one that is cut short for
// another reason is named on its own line, and no copy under both
// (iss-2612160134088532).
func TestTheReportMatchesTheStoppedShortClauseExactly(t *testing.T) {
	r, _, m, rec := reportLab(t)
	set := func(rep int, reason string) {
		tr := codeTrial(t, rec, "or-cheap", rep, StatusFailed)
		tr.Reason = reason
		addTrial(t, r.Root(), m.ID, tr)
	}
	set(6, "runner opencode invalid inside the cell: the model wrote that its last turn "+outputCapStop+" and was cut short, not ended by the model")
	set(7, "runner opencode invalid inside the cell: it wrote no receipt; the model's last turn was cut short, not ended by the model (finish reason content_filter)")
	set(8, "runner opencode invalid inside the cell: x; the model's last turn was cut short, not ended by the model (finish reason length); the model's last turn "+outputCapStop+
		" (finish reason length), a turn cut short and not a model that chose to stop")
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	said := strings.Join(rep.Limitations, "\n")
	if strings.Contains(said, "repeat 6") || strings.Contains(said, "6 and") || strings.Contains(said, "and 6") {
		t.Errorf("a bare phrase in a detail is counted:\n%s", said)
	}
	for _, want := range []string{
		"1 copies of feature-a on or-cheap (repeat 7) failed with their model's last turn cut short, not ended by the model; they count as failures of the cell",
		"1 copies of feature-a on or-cheap (repeat 8) failed with their model's last turn " + outputCapStop,
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the report does not say %q:\n%s", want, said)
		}
	}
	if strings.Contains(said, "(repeats 7 and 8)") || strings.Contains(said, "cut short, not ended by the model; they count as failures of the cell") && strings.Count(said, "repeat 8") != 1 {
		t.Errorf("a copy is named under both lines:\n%s", said)
	}
}
