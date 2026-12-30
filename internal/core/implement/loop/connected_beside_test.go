package loop

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/gittest"
)

// besideRun is the connected review over a run of two lanes, against a
// stand-in, one reviewer per role. No key is stored yet, so its review waits.
func besideRun(t *testing.T, repo *gittest.Repo, runID string, in *connectedStandIn, o Options) *connectedRun {
	t.Helper()
	home := testHome(t)
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	o.Connected = &oracle.Connected{Role: "code", Provider: "work-gemini", Model: "gemini-2.5-flash", Admitted: true}
	return (&connectedRun{t: t, repo: repo, id: runID, home: home, in: in, o: o,
		route: ConnectedRoute{Roots: layered.Roots{Repo: repo.Root(), Home: home},
			AgentPrompt: func(role string) (string, error) { return "name: " + role + "\n", nil }}}).settingInMemory()
}

// twoLaneFixture is a run whose second step needs nothing of its first.
func twoLaneFixture(t *testing.T, o Options) (*parFixture, *connectedRun) {
	t.Helper()
	f := newParFixture(t, "1. One\n2. Two\n   - needs: none\n", o)
	in := newConnectedStandIn(t)
	connectedHomeConfig(t, `["top"]`, in.srv.URL)
	// The fixture's clock is its own, so its prices are read by it.
	madeUpPricesRead(t, f.opts().now().AddDate(0, 0, -1))
	return f, besideRun(t, f.repo, f.runID, in, f.opts())
}

// beside is `implement step` as the front door takes it: the loop's move, then
// what follows it.
func (c *connectedRun) beside() (StepResult, error) {
	c.t.Helper()
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	return ConnectedAfterStep(context.Background(), c.repo.Root(), c.id, res, err, DefaultStages(), c.o, c.route)
}

// lane is the run's lane id.
func (c *connectedRun) lane(id string) Lane {
	c.t.Helper()
	st := stateOnDisk(c.t, c.repo.Root(), c.id)
	i := slices.IndexFunc(st.Lanes, func(l Lane) bool { return l.ID == id })
	if i < 0 {
		c.t.Fatalf("no lane %s", id)
	}
	return st.Lanes[i]
}

// connectedIn is the connected place of the lane's latest round.
func (c *connectedRun) connectedIn(id string) ValidatorRun {
	c.t.Helper()
	l := c.lane(id)
	if len(l.Validation) > 0 {
		for _, v := range l.Validation[len(l.Validation)-1].Validators {
			if v.Connected != nil {
				return v
			}
		}
	}
	c.t.Fatalf("%s has no connected place: %+v", id, l)
	return ValidatorRun{}
}

// onlyConnectedOpen steps the run, the host answering every place of the lane
// it is handed, until the connected place is the lane's only one without a
// verdict.
func (c *connectedRun) onlyConnectedOpen(id string) {
	c.t.Helper()
	for range 30 {
		l := c.lane(id)
		if len(l.Awaits) > 0 {
			a := l.Awaits[0]
			returnAt(c.t, c.repo, c.id, DefaultStages(), a, passingReturn(a.Role))
			continue
		}
		if l.Stage == StageValidate && len(l.Validation) > 0 {
			var open []ValidatorRun
			for _, v := range l.Validation[len(l.Validation)-1].Validators {
				if v.Verdict == "" {
					open = append(open, v)
				}
			}
			if len(open) == 1 && open[0].connectedModels() {
				return
			}
		}
		if _, err := c.beside(); err != nil {
			c.t.Fatalf("a step on the way: %v", err)
		}
	}
	c.t.Fatalf("%s never waited on the connected place alone: %+v", id, c.lane(id))
}

// wantBesideTheAnswer takes a step whose answer is a refusal and checks that
// the answer says what the connected pass did and names the lane.
func (c *connectedRun) wantBesideTheAnswer(stage Stage, lane, said string) *Refusal {
	c.t.Helper()
	_, err := c.beside()
	r := mustRefusal(c.t, err)
	if r.Stage != string(stage) {
		c.t.Fatalf("the step keeps its own answer, at %s: %+v", stage, r)
	}
	if !strings.Contains(r.Wrote, lane+": the connected review") || !strings.Contains(r.Wrote, said) {
		c.t.Fatalf("the answer does not say %q of %s's review: %q", said, lane, r.Wrote)
	}
	return r
}

// handedBackBeside is a run whose first lane is handed back and whose second
// lane's connected review waits, with no agent out.
func handedBackBeside(t *testing.T) (*parFixture, *connectedRun) {
	t.Helper()
	f, c := twoLaneFixture(t, Options{SubAgents: strp("3"), FixRounds: strp("1")})
	f.stepUntil(t, "both implementers are out", func(st State) bool {
		return len(st.Lanes) == 2 && len(st.Lanes[0].Awaits) == 1 && len(st.Lanes[1].Awaits) == 1
	})
	f.implement(t, "lane-1", "one.txt")
	for round := 1; round <= 2; round++ {
		f.stepUntil(t, "lane-1's reviewers are out", func(st State) bool { return len(st.Lanes[0].Awaits) == 2 })
		f.ret(t, "lane-1", RoleRuthless, "FIX FIRST")
		f.ret(t, "lane-1", RoleSecurity, "APPROVE")
		if round == 1 {
			f.stepUntil(t, "lane-1's fix implementer is out", func(st State) bool { return len(st.Lanes[0].Awaits) == 1 })
			f.receipt(t, "lane-1", f.await(t, "lane-1", RoleImplementer), laneCommit(t, f.repo, f.lane(t, "lane-1"), "fix.txt"))
		}
	}
	f.stepUntil(t, "lane-1 is handed back", func(st State) bool { return st.Lanes[0].Stage == StageHandedBack })
	f.implement(t, "lane-2", "two.txt")
	c.onlyConnectedOpen("lane-2")
	return f, c
}

// TestAWaitingReviewIsSentBesideAHandBacksRefusal: a lane handed back is every
// later step's answer, and the other lane's review is still sent and filed.
func TestAWaitingReviewIsSentBesideAHandBacksRefusal(t *testing.T) {
	_, c := handedBackBeside(t)
	c.wantBesideTheAnswer(StageHandedBack, "lane-2", "waits, nothing sent")
	storeConnectedKey(t, c.home)
	c.wantBesideTheAnswer(StageHandedBack, "lane-2", "is filed, SHIP")
	if v := c.connectedIn("lane-2"); v.Verdict != "SHIP" || v.Connected.Status != ConnectedFiled {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
}

// TestBesideARefusalAKeptAnswerIsSaidToBeKept: the answer arrives beside a
// hand-back's refusal and the run lock stays busy. The step's answer says the
// model's is on disk.
func TestBesideARefusalAKeptAnswerIsSaidToBeKept(t *testing.T) {
	_, c := handedBackBeside(t)
	storeConnectedKey(t, c.home)
	shortLockTimeout(t)
	lockPatience(t, 0)
	var release func()
	c.in.during = func(string) { release = holdRunLock(t, c.repo.Root()) }
	_, err := c.beside()
	if release == nil {
		t.Fatal("nothing was sent")
	}
	release()
	r := mustRefusal(t, err)
	if r.Stage != string(StageHandedBack) {
		t.Fatalf("the step keeps its own answer: %+v", r)
	}
	for _, want := range []string{"answer is kept at", "lane-2", "did not finish"} {
		if !strings.Contains(r.Wrote, want) {
			t.Errorf("the answer does not say %q: %q", want, r.Wrote)
		}
	}
}

// TestNothingIsSentUnderAPauseOrAStop: an answer that rests the run stands
// alone.
func TestNothingIsSentUnderAPauseOrAStop(t *testing.T) {
	for name, tc := range map[string]struct {
		rest  func(t *testing.T, c *connectedRun)
		stage string
	}{
		"a pause": {func(t *testing.T, c *connectedRun) {
			editState(t, c.repo.Root(), c.id, func(doc map[string]any) {
				doc["next_eligible_at"] = c.o.Now().Add(time.Hour).Format(time.RFC3339)
			})
		}, "pause"},
		"a stop": {func(t *testing.T, c *connectedRun) {
			// The package reads no stop unless a test names its home.
			c.o.stopHome = c.home
			if _, err := runstop.Set(c.home, time.Now()); err != nil {
				t.Fatal(err)
			}
		}, StageStop},
	} {
		t.Run(name, func(t *testing.T) {
			_, c := handedBackBeside(t)
			storeConnectedKey(t, c.home)
			tc.rest(t, c)
			_, err := c.beside()
			if r := mustRefusal(t, err); r.Stage != tc.stage || strings.Contains(r.Wrote, "connected review") {
				t.Fatalf("the answer stands alone: %+v", r)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}

// TestAKeptReplyIsFiledBesideALandingsWait: the first lane waits for its full
// check, which is the step's answer; the second lane's review is sent beside
// it, and a reply a killed step kept is filed beside it too.
func TestAKeptReplyIsFiledBesideALandingsWait(t *testing.T) {
	f, c := twoLaneFixture(t, Options{SubAgents: strp("3")})
	// Walked here, not kept: the fixture has written its settings into the
	// world's HOME, and a kept walk would hand them on.
	f.stepUntil(t, "both implementers are out", func(st State) bool {
		return len(st.Lanes) == 2 && len(st.Lanes[0].Awaits) == 1 && len(st.Lanes[1].Awaits) == 1
	})
	f.implement(t, "lane-1", "one.txt")
	f.roundPassed(t, "lane-1")
	waited := false
	for range 10 {
		if _, err := advance(f.repo.Root(), f.runID, f.stages, f.opts()); err != nil {
			mustRefusal(t, err)
			waited = true
			break
		}
	}
	if !waited {
		t.Fatal("lane-1 never waited for its full check")
	}
	f.implement(t, "lane-2", "two.txt")
	c.onlyConnectedOpen("lane-2")
	c.wantBesideTheAnswer(StageLand, "lane-2", "waits, nothing sent")

	storeConnectedKey(t, c.home)
	old := connectedAfterKeep
	connectedAfterKeep = func() { panic("the step is killed") }
	defer func() { connectedAfterKeep = old }()
	killed := false
	func() {
		defer func() { killed = recover() != nil }()
		_, _ = c.beside()
	}()
	connectedAfterKeep = old
	if !killed {
		t.Fatal("the step did not send beside the wait")
	}
	if r := c.wantBesideTheAnswer(StageLand, "lane-2", "is filed, SHIP"); !r.Contention || r.Lane != "lane-1" {
		t.Fatalf("the wait is still lane-1's: %+v", r)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d, want the one the killed step sent", n)
	}
}

// TestAWaitingReviewIsSentBesideAnOpeningsWait: the second step's lane cannot
// open while another holds its package, which is the step's answer; the first
// lane's review is sent beside it.
func TestAWaitingReviewIsSentBesideAnOpeningsWait(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(
		"1. The needs\n   - packages: internal/core/needs\n"+
			"2. The surface\n   - needs: none\n   - packages: internal/surface/cli\n")+
		"\n## Footprint\n\n- packages: internal/core/needs, internal/surface/cli\n- tests: the needs\n")
	in := newConnectedStandIn(t)
	connectedHomeConfig(t, `["top"]`, in.srv.URL)
	repo.Write("AGENTS.md", agentsMarked)
	repo.Commit("conventions")
	bare := onOrigin(t, repo)
	quinnHolds(t, bare, heldIssue, claim.Options{}, "internal/surface/cli/root.go")
	// A start asks that the key is held; it is taken away again, so the review
	// waits until it is back.
	storeConnectedKey(t, testHome(t))
	start, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(abcdhome.Path(testHome(t), "credentials.json")); err != nil {
		t.Fatal(err)
	}
	c := besideRun(t, repo, start.RunID, in, Options{})
	implementedWith(t, repo, start.RunID, DefaultStages(), func(l Lane) string {
		return laneCommitAt(t, repo, l, "internal/core/needs/needs.go", "package needs\n")
	})
	c.onlyConnectedOpen("lane-1")
	c.wantBesideTheAnswer(StageWorktree, "lane-1", "waits, nothing sent")
	storeConnectedKey(t, c.home)
	c.wantBesideTheAnswer(StageWorktree, "lane-1", "is filed, SHIP")
	if n := len(in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
}

// TestAnOutageMarksNoAnswer: a wait an outage holds, or one met while the
// network was down, stands alone.
func TestAnOutageMarksNoAnswer(t *testing.T) {
	wait := contend(string(StageLand), "", "lane-1", "waits", "step again")
	if besideConnected(&outageGate{}, wait); !wait.connectedBeside {
		t.Fatal("a landing's wait with the network up carries the mark")
	}
	for name, tc := range map[string]struct {
		g *outageGate
		r *Refusal
	}{
		"an outage met by this call": {&outageGate{reports: []outageReport{{service: "network", what: "a push"}}},
			contend(string(StageLand), "", "lane-1", "waits", "step again")},
		"a wait on the shared probe": {&outageGate{}, func() *Refusal {
			r := contend(string(StageLand), "", "lane-1", "waits", "step again")
			r.Outage = &OutageInfo{}
			return r
		}()},
	} {
		if besideConnected(tc.g, tc.r); tc.r.connectedBeside {
			t.Errorf("%s carries the mark", name)
		}
	}
}
