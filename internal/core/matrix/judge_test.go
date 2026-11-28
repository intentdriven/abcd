package matrix

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// reviewerCell answers each blinded request a runner reviewer is handed:
// defect on every label, save the one named bad, which it answers
// unparsably.
type reviewerCell struct {
	mu   sync.Mutex
	bad  string
	reqs []runner.Request
}

var briefLabel = regexp.MustCompile(`copy-[0-9a-f]{8}`)

func (c *reviewerCell) dispatch(_ context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
	if req.Role != "ruthless-reviewer" {
		// A builder copy the launch makes first: it fails, made of nothing.
		return runner.Outcome{Failure: &runner.Failure{Runner: "opencode", Reason: runner.ReasonInvalid, Detail: "no copy"},
			Receipt: runner.RoleReceipt{Role: req.Role, Route: runner.RouteRecord{Asked: "opencode", Ran: "none"}}}, nil
	}
	c.mu.Lock()
	c.reqs = append(c.reqs, req)
	c.mu.Unlock()
	brief, err := os.ReadFile(req.Brief)
	if err != nil {
		return runner.Outcome{}, err
	}
	label := briefLabel.FindString(string(brief))
	answer := `{"label":"` + label + `","verdict":"defect","findings":[],"author_guess":""}`
	if label == c.bad {
		answer = `{"label":"` + label + `","verdict":"maybe"}`
	}
	if err := os.WriteFile(req.Receipt, []byte(answer), 0o600); err != nil {
		return runner.Outcome{}, err
	}
	if err := check.Store("opencode", req, runner.Answer{}, []byte(inFolder(req))); err != nil {
		return runner.Outcome{}, err
	}
	out := servedOutcome()
	if err := check.validate("opencode", req, *out.Answer); err != nil {
		return runner.Outcome{Failure: &runner.Failure{Runner: "opencode", Reason: runner.ReasonInvalid, Detail: err.Error()},
			Receipt: runner.RoleReceipt{Role: req.Role, Route: runner.RouteRecord{Asked: "opencode", Ran: "none"}}}, nil
	}
	return out, nil
}

// A runner reviewer cell answers each blinded request of a drawn review in
// cell mode when the run is launched, with nothing standing in for it: an
// answer that does not validate is that judge's failure, recorded with why
// and never asked again, the others are recorded as its verdicts, the
// review's hand-offs show how each came out, and the report scores them with
// the host's, recall on the seeded copy among them.
func TestARunnerReviewerAnswersInCellModeAndAFailureStaysFailed(t *testing.T) {
	r, home, m, rec := seedLab(t)
	asked, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a")
	if err != nil {
		t.Fatalf("ReviewRequests = %v", err)
	}
	if len(asked) != 4 || asked[0].State != HandOffAwaitingRunner {
		t.Fatalf("the review's hand-offs = %+v; want four requests waiting for local-rev's runner", asked)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := readAsked(proc, rec.RunID, "feature-a")
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	c := &reviewerCell{}
	for _, cp := range a.Copies {
		if cp.Truth == TruthFailing {
			c.bad = cp.Label
		}
	}
	res, err := testLauncher(r, home, m, c.dispatch).launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatalf("launch = %v", err)
	}
	if len(res.Judges) != 4 || len(c.reqs) != 4 {
		t.Fatalf("the launch's judges = %+v, %d asks; want one for each request", res.Judges, len(c.reqs))
	}
	for _, j := range res.Judges {
		want := JudgeAnswered
		if j.Label == c.bad {
			want = JudgeFailed
		}
		if j.Role != RoleReviewer || j.Cell != "local-rev" || j.State != want || j.Reason == "" {
			t.Errorf("judge %+v; want %s, saying why", j, want)
		}
	}
	for _, req := range c.reqs {
		brief, _ := os.ReadFile(req.Brief)
		if req.Role != "ruthless-reviewer" || strings.Contains(string(brief), rec.RunID) || strings.Contains(string(brief), "host-big") {
			t.Errorf("a reviewer's brief names its run or builder, or its role is %s:\n%s", req.Role, brief)
		}
	}
	again, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range again {
		if h.State != HandOffLaunched || (h.Label == c.bad) != strings.HasPrefix(h.Reason, "failed") {
			t.Errorf("hand-off %s = %s %q; want it launched, saying how it came out", h.Label, h.State, h.Reason)
		}
	}
	// A failed reviewer is never asked again.
	res, err = testLauncher(r, home, m, c.dispatch).launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || len(res.Judges) != 0 || len(c.reqs) != 4 {
		t.Fatalf("a second launch = %+v, %v, %d asks; want nothing asked", res.Judges, err, len(c.reqs))
	}
	// The host never answers for the runner.
	if _, err := RecordReviewAnswers(r.Root(), m.ID, rec.RunID, "feature-a", map[string]map[string][]byte{"local-rev": {c.bad: []byte(`{}`)}}); err == nil {
		t.Fatal("the host answered for a runner reviewer")
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("BuildReport = %v", err)
	}
	if len(rep.Code) != 1 || len(rep.Code[0].Reviewers) != 1 {
		t.Fatalf("the report's reviewers = %+v", rep.Code)
	}
	sc := rep.Code[0].Reviewers[0]
	if sc.Unanswered != 1 {
		t.Errorf("local-rev's unanswered = %d; want the failed request", sc.Unanswered)
	}
	if seededRecall(sc) != (Rate{Hits: 1, Of: 1}) {
		t.Errorf("local-rev's recall on seeded defects = %+v; want it measured on the seeded copy", seededRecall(sc))
	}
}

// A judge whose runner does not hold it to its folder is held to its
// transcript: one that names a place outside its folder (the run's records
// among them), or that left none, fails and stays failed; and an answer the
// secret screen refuses fails the judge, recorded without it, so it is never
// asked, and paid for, again.
func TestARunnerJudgeReadingOutsideItsFolderOrAnsweringASecretFails(t *testing.T) {
	const shared = "The guard reads its registry from the plugin root."
	copies := []checkCopyAt{
		{TrialKey{Task: checkTask, Cell: "host-big", Repeat: 1}, dfAnswer(t, shared, "public:docs/guide.md:Run ahoy first."), StatusPassed, ""},
		{TrialKey{Task: checkTask, Cell: "or-cheap", Repeat: 1}, dfAnswer(t, shared, "public:docs/guide.md:Ahoy is optional."), StatusPassed, ""},
	}
	for name, transcript := range map[string]func(runner.Request) string{
		"read the lab state": func(req runner.Request) string {
			return inFolder(req) + "cat " + labStore(os.Getenv("HOME"), "") + "/asked.json\n"
		},
		"left no transcript": nil,
	} {
		t.Run(name, func(t *testing.T) {
			r, home, m, rec := checkFlowLab(t, copies, runnerMatcher)
			j, err := DrawCheck(r.Root(), m.ID, rec.RunID, checkTask)
			if err != nil {
				t.Fatal(err)
			}
			a, b := j.MatcherRequest.Items[0].ID, j.MatcherRequest.Items[1].ID
			f := &fakeCell{answer: []byte(`{"schema_version":1,"same":[["` + a + `","` + b + `"]]}`), transcript: transcript}
			res := judgePass(t, r, home, m, rec, f)
			if len(res.Judges) != 1 || res.Judges[0].State != JudgeFailed {
				t.Fatalf("the launch's judges = %+v; want the matcher failed", res.Judges)
			}
			if j, err := DrawCheck(r.Root(), m.ID, rec.RunID, checkTask); err != nil || j.Stage != CheckAwaitingMatcher || !strings.Contains(j.Waiting, "failed") {
				t.Fatalf("judging = %+v, %v; want it stopped at the matcher, failed", j, err)
			}
		})
	}
	t.Run("a secret in its answer", func(t *testing.T) {
		r, home, m, rec := checkFlowLab(t, copies, runnerProposer)
		j, err := DrawCheck(r.Root(), m.ID, rec.RunID, checkTask)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RecordCheckVerdicts(r.Root(), m.ID, rec.RunID, checkTask, checkVerdicts(t, *j.Packet, CheckKey{Packet: j.PacketDigest}, true, nil)); err != nil {
			t.Fatal(err)
		}
		var props []string
		for _, it := range j.Packet.Items {
			props = append(props, `{"code":"`+it.Code+`","valid":true,"reason":"keyed `+syntheticToken(21)+`"}`)
		}
		f := &fakeCell{answer: []byte(`{"schema_version":1,"packet":"` + j.PacketDigest + `","proposed":[` + strings.Join(props, ",") + `]}`), transcript: inFolder}
		res := judgePass(t, r, home, m, rec, f)
		if len(res.Judges) != 1 || res.Judges[0].State != JudgeFailed || !strings.Contains(res.Judges[0].Reason, "secret screen") {
			t.Fatalf("the launch's judges = %+v; want the proposer failed by the screen", res.Judges)
		}
		raw, err := os.ReadFile(filepath.Join(runDir(home, m, rec.RunID), "judges", "proposer", checkTask, "propose-or.json"))
		if err != nil || strings.Contains(string(raw), syntheticToken(21)) {
			t.Fatalf("the failed proposer's record = %q, %v; want it recorded without the answer", raw, err)
		}
		if res := judgePass(t, r, home, m, rec, f); len(res.Judges) != 0 || len(f.reqs) != 1 {
			t.Fatalf("a later launch = %+v, %d asks; want the proposer never asked again", res.Judges, len(f.reqs))
		}
	})
}
