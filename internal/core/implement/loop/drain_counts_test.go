package loop

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
)

// The summary's counts (itd-82 scope 8, spc-2609212015054359 step 2): the
// pull requests opened, the promotions made and the spend are counted in the
// summary, every hand-back by its route, and a drain whose lanes all ended
// without a pull request says so as a normal ending.

// landLaneOf writes a drain's run as its landing would leave it: two
// implementers' receipts (the implement stage's and one fix round's), two
// rounds of the two reviewers, and the lane done with its pull request.
func landLaneOf(t *testing.T, repo interface{ Root() string }, runID string, pr int) {
	t.Helper()
	err := mutate(repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
		l := &st.Lanes[0]
		l.Receipts = []ReceiptRecord{{Role: RoleImplementer, Receipt: "r1.json", Model: "grok-test-1"}, {Role: RoleImplementer, Receipt: "r2.json", Model: "grok-test-1"}}
		// Each reviewer records the lane's writer and the model it ran on,
		// as the loop writes them.
		judged := func(role, verdict string, pass bool) ValidatorRun {
			return ValidatorRun{Role: role, Verdict: verdict, Pass: pass, WriterModels: []string{"grok-test-1"}, ReviewerModel: "claude-sonnet-5-5"}
		}
		l.Validation = []ValidationRound{
			{Round: 1, HeadSHA: "a", Validators: []ValidatorRun{judged(RoleRuthless, "NEEDS_WORK", false), judged(RoleSecurity, "SHIP", true)}, Fix: "r2.json"},
			{Round: 2, HeadSHA: "b", Validators: []ValidatorRun{judged(RoleRuthless, "SHIP", true), judged(RoleSecurity, "SHIP", true)}},
		}
		l.Landing = &Landing{RecordsDone: true, Merge: "queue", Armed: true}
		l.PR, l.Stage, l.Awaits = pr, StageDone, nil
		st.Pending = nil
		return true, nil
	})
	if err != nil {
		t.Fatalf("landing the drain's lane: %v", err)
	}
}

// TestTheDrainSummaryCountsPullRequestsHandBacksAndSpend: a lane that landed
// its pull request and a remedy the host judgement handed back are each counted,
// the spend is the agent runs the lanes' runs record (each implementer's
// verified receipt and each validator's return), and a lane done before the
// drain read it keeps its pull request number.
func TestTheDrainSummaryCountsPullRequestsHandBacksAndSpend(t *testing.T) {
	repo := drainRepo(t)
	first := drainedToLaneOnce(t, repo, DrainOptions{})
	if c := first.Counts; c.LanesOpened != 1 || c.InProgress != 1 || c.Judgements != 1 || c.Spend.AgentRuns != 0 {
		t.Fatalf("the move that opens a lane counts it, in progress, and the judgement it took: %+v", c)
	}
	landLaneOf(t, repo, first.Start.RunID, 41)

	next, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if next.Lanes[0].Outcome != DrainLaneDone || next.Lanes[0].PR != 41 {
		t.Fatalf("a lane done before the drain read it keeps its pull request: %+v", next.Lanes[0])
	}
	end := judge(t, repo, Options{}, next, JudgementYes, HandBackUserVisible, "the page gains a flag users see")
	if end.Stopped != DrainStoppedEmpty {
		t.Fatalf("with nothing eligible left the drain ends: %+v", end)
	}
	c := end.Counts
	if c.LanesOpened != 1 || c.InProgress != 0 || c.PullRequests != 1 || c.LanesHandedBack != 0 {
		t.Errorf("one lane opened, which reached its pull request: %+v", c)
	}
	if c.Promotions != 0 || c.DecisionRecords != 0 || c.Homes != 1 {
		t.Errorf("the judgement's user-visible hand-back is routed home, never a promotion: %+v", c)
	}
	if c.Judgements != 2 || c.RuleFlags != len(end.Flags) || c.RuleFlags == 0 || c.Passed != len(end.Passed) {
		t.Errorf("the judgements, the rule's flags and the passed issues are counted: %+v (flags %d)", c, len(end.Flags))
	}
	if s := c.Spend; s.Implementers != 2 || s.Validators != 4 || s.AgentRuns != 6 || len(s.Unread) != 0 {
		t.Errorf("the spend is every implementer's receipt and every validator's return: %+v", s)
	}
	if strings.Contains(end.Next, "no lane ended in a pull request") {
		t.Errorf("a drain that opened a pull request does not say none did: %s", end.Next)
	}
}

// TestADrainWhoseLanesAllEndedWithoutAPullRequestSaysSo: a capped drain whose
// one lane was handed back counts no pull request, the hand-back by its
// route and the lane's implementer in the spend, and its end says that no lane
// ended in a pull request, a normal ending.
func TestADrainWhoseLanesAllEndedWithoutAPullRequestSaysSo(t *testing.T) {
	repo := drainRepo(t)
	first := drainedToLaneOnce(t, repo, DrainOptions{Max: 1})
	handBackLaneOf(t, repo, first.Start.RunID, Options{}, LaneHandBack{Kind: HandBackTrustRule, Reason: "may a guard skip the owner check?"})
	capped, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	c := capped.Counts
	if capped.Stopped != DrainStoppedCap || c.PullRequests != 0 || c.LanesHandedBack != 1 || c.DecisionRecords != 1 || c.Promotions != 0 {
		t.Fatalf("the capped drain counts its handed-back lane and the decision-record flag: %+v", c)
	}
	if s := c.Spend; s.Implementers != 1 || s.Validators != 0 || s.AgentRuns != 1 {
		t.Errorf("the hand-back's implementer is the lane's spend: %+v", s)
	}
	if !strings.Contains(capped.Next, "no lane ended in a pull request") || !strings.Contains(capped.Next, "normal ending") {
		t.Errorf("a drain ending without a pull request says so as a normal ending: %s", capped.Next)
	}
}

// TestASpendWhoseRunCannotBeReadIsNamed: a lane whose run state is gone is
// named in the spend, which is then a floor, rather than refusing the drain.
func TestASpendWhoseRunCannotBeReadIsNamed(t *testing.T) {
	repo := drainRepo(t)
	first := drainedToLaneOnce(t, repo, DrainOptions{Max: 1})
	st := DrainState{Lanes: []DrainLane{{Issue: first.Lane.Issue, RunID: "run-0000000000000001", Outcome: DrainLanePullRequest, PR: 3}}}
	c := drainCounts(repo.Root(), st, nil, nil)
	if len(c.Spend.Unread) != 1 || c.Spend.Unread[0] != "run-0000000000000001" || c.PullRequests != 1 {
		t.Fatalf("an unreadable run is named in the spend: %+v", c)
	}
}

// TestADrainStoppedOnAnOutageWithALaneInProgressClaimsNoNormalEnding: a drain
// the run's outage give-up stops while its lane is still in progress has no
// pull request, but its lane has not ended, so its next move does not call the
// stop a normal ending.
func TestADrainStoppedOnAnOutageWithALaneInProgressClaimsNoNormalEnding(t *testing.T) {
	repo := drainRepo(t)
	c := &clock{t: time.Date(2026, 10, 9, 9, 0, 0, 0, time.UTC)}
	o := Options{Now: c.now}
	first := drainToLane(t, repo, o, DrainOptions{})
	if first.Start == nil {
		t.Fatalf("the drain opens its first lane: %+v", first)
	}
	giveUp(t, joinShared(t, repo.Root(), c.now), "host-a", func(d time.Duration) { c.t = c.t.Add(d) })

	res, err := Drain(repo.Root(), o, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Stopped != DrainStoppedOutage || res.Counts.InProgress != 1 || res.Counts.PullRequests != 0 {
		t.Fatalf("the drain stops on the outage with its lane in progress: %+v", res.Counts)
	}
	if strings.Contains(res.Next, "normal ending") || strings.Contains(res.Next, "no lane ended in a pull request") {
		t.Errorf("a drain stopped with a lane in progress does not call it a normal ending: %s", res.Next)
	}
}

// TestADrainsOwnUserVisibleHandBackIsCountedOnce: a judgement's user-visible
// yes is routed home, what to look at written as the issue's handed_back:,
// and promotes nothing (dcn-2612161143490004, dcn-2612161203110730): no draft, no promotion counted.
// The move after counts it once among the homes, the issue is not flagged as
// the rule's, and the rule's flags hold across the two moves while nothing
// else changed. The JSON tells the rule from the route by field: a hand-back
// the drain routed carries `route: home` and no draft, and a field flag
// carries `from: field`, `route: rule` and the rule in `rule`.
func TestADrainsOwnUserVisibleHandBackIsCountedOnce(t *testing.T) {
	repo := drainRepo(t)
	first, err := drainedOnce(t, repo, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	handed := judge(t, repo, Options{}, first, JudgementYes, HandBackUserVisible, "the page gains a flag users see")
	r := routeOf(t, handed.Routed, secondIssue)
	if r.Route != RouteHome || r.Draft != "" || !strings.HasPrefix(r.Wrote, "handed_back: on "+secondIssue) {
		t.Fatalf("the judgement's yes routes the issue home with its handed_back: line, and promotes nothing: %+v", r)
	}
	if c := handed.Counts; c.Promotions != 0 || c.Homes != 1 || c.RuleFlags != 1 {
		t.Fatalf("the move counts one home, no promotion and the major issue's flag: %+v", c)
	}

	next := judge(t, repo, Options{}, handed, JudgementNo, "", "internal")
	if next.Start == nil {
		t.Fatalf("the next move opens the next issue's lane: %+v", next)
	}
	if c := next.Counts; c.Promotions != 0 || c.Homes != 1 || c.RuleFlags != 1 || c.RuleFlags != len(next.Flags) {
		t.Errorf("the drain's own hand-back is counted once across the moves: %+v (flags %+v)", c, next.Flags)
	}
	for _, f := range next.Flags {
		if f.Issue == secondIssue {
			t.Errorf("the drain's own hand-back is flagged as the rule's as well: %+v", f)
		}
	}
	if i := slices.IndexFunc(next.Dispositions, func(v capture.DrainVerdict) bool { return v.ID == secondIssue }); i < 0 ||
		next.Dispositions[i].Rule == capture.RulePromoted {
		t.Errorf("the disposition does not read the issue as promoted: %+v", next.Dispositions)
	}

	// The two are told apart by their fields, never by the shared word alone.
	var out struct {
		HandBacks []map[string]any `json:"hand_backs"`
	}
	raw, err := json.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	hb := out.HandBacks[slices.IndexFunc(out.HandBacks, func(m map[string]any) bool { return m["issue"] == secondIssue })]
	if hb["route"] != RouteHome || hb["from"] != DrainFromJudgement || hb["kind"] != HandBackUserVisible || hb["draft"] != nil || hb["rule"] != nil {
		t.Errorf("the drain's hand-back is a route home, with no draft and no rule: %v", hb)
	}
	flag := fieldFlags(capture.DrainPlan{Dispositions: []capture.DrainVerdict{{ID: secondIssue, Outcome: capture.DrainHandBack,
		Rule: capture.RulePromoted, Reason: "related_intents names itd-1"}}}, nil)
	if len(flag) != 1 || flag[0].From != "field" || flag[0].Route != RouteRule || flag[0].Rule != string(capture.RulePromoted) || flag[0].Draft != "" {
		t.Errorf("a promotion this drain did not make is the rule's flag, from field, route rule: %+v", flag)
	}
}
