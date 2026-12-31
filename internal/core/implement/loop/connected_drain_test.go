package loop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A session's drain over lanes whose connected review waits or is held
// (spc-2612281014127771 step 5; dcn-2612281002409742).

// drainMoreIssues are eligible issues beside the reserving drain's two, each on
// a page of its own.
var drainMoreIssues = map[string]string{
	"iss-2609300000000111": "commands/a.md",
	"iss-2609300000000113": "commands/b.md",
	"iss-2609300000000115": "commands/c.md",
}

// connectedDrain is a drain over five eligible issues whose lanes' code review
// is the connected model's.
type connectedDrain struct {
	t     *testing.T
	repo  *gittest.Repo
	in    *connectedStandIn
	home  string
	route ConnectedRoute
	o     Options
	// pair leaves the package's two code reviewers in place of one, and place
	// is which of them the setting names, "" for neither.
	pair  bool
	place string
}

// setting writes the test home's configuration: the connected review by model,
// its provider, listed as one a checkout's text may go to, and its spending
// figure.
func (c *connectedDrain) setting(model string) {
	c.t.Helper()
	review, place := `"review":{"reviewers":["top"]},`, ""
	if c.pair {
		review = ""
	}
	if c.place != "" {
		place = `,"place":"` + c.place + `"`
	}
	machineConfig(c.t, `{`+review+`"oracle":{"connected_review":{"role":"code","provider":"work-gemini","model":"`+model+`"`+place+
		`},"api":{"work-gemini":{"api":"vertex","base_url":"`+c.in.srv.URL+`/v1/projects/my-proj/locations/global",`+connectedKeyMember+
		`"models":["gemini-2.5-flash","gemini-2.5-pro"]}},"bundled_context_providers":["work-gemini"]},"spending":{"work-gemini":`+
		connectedSpending+`}}`)
	c.o = Options{Connected: &oracle.Connected{Role: "code", Place: c.place, Provider: "work-gemini", Model: model, Admitted: true}}
}

func newConnectedDrain(t *testing.T) *connectedDrain {
	t.Helper()
	repo, _ := reservingDrainRepoWith(t, "commands/drain.md", "commands/a.md", "commands/b.md", "commands/c.md")
	for id, page := range drainMoreIssues {
		fileIssueAt(t, repo, id, capture.SeverityMinor, capture.Category("documentation"), "Name the flag in the page.", page)
	}
	repo.Commit("more issues")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	in := newConnectedStandIn(t)
	madeUpPrices(t, 1)
	c := &connectedDrain{t: t, repo: repo, in: in, home: testHome(t)}
	c.setting("gemini-2.5-flash")
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	c.route = ConnectedRoute{Roots: layered.Roots{Repo: repo.Root(), Home: c.home},
		AgentPrompt: func(role string) (string, error) { return "name: " + role + "\nRead the diff and judge it.\n", nil }}
	return c
}

// move is one `abcd drain`, its host judgement answered.
func (c *connectedDrain) move(d DrainOptions) DrainResult {
	c.t.Helper()
	return c.moveWith(Options{}, d)
}

// moveWith is move with o as the lane's start takes it.
func (c *connectedDrain) moveWith(o Options, d DrainOptions) DrainResult {
	c.t.Helper()
	defer c.holdKey()()
	return drainToLane(c.t, c.repo, o, d)
}

// holdKey stores the key where the test has not, and returns what takes it away
// again. A move that would open a lane asks that the key is held; without it the
// lane's review then waits.
func (c *connectedDrain) holdKey() (release func()) {
	c.t.Helper()
	store := abcdhome.Path(c.home, "credentials.json")
	if _, err := os.Stat(store); !os.IsNotExist(err) {
		return func() {}
	}
	storeConnectedKey(c.t, c.home)
	return func() {
		if err := os.Remove(store); err != nil {
			c.t.Fatal(err)
		}
	}
}

// open is a move that opens a lane, and the lane's run.
func (c *connectedDrain) open(d DrainOptions) string {
	c.t.Helper()
	res := c.move(d)
	if res.Start == nil {
		c.t.Fatalf("premise: the move opens a lane: %s", res.Next)
	}
	return res.Start.RunID
}

// step is one `implement step` of the run, the connected review after it.
func (c *connectedDrain) step(runID string) {
	c.t.Helper()
	res, err := advance(c.repo.Root(), runID, DefaultStages(), c.o)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := connectedPass(context.Background(), c.repo.Root(), runID, res, DefaultStages(), c.o, c.route); err != nil {
		c.t.Fatal(err)
	}
}

// reviewDue takes the run's issue lane to validate and marks and tries its
// connected review: with no key stored it waits.
func (c *connectedDrain) reviewDue(runID string) {
	c.t.Helper()
	issueAtValidate(c.t, c.repo, runID)
	c.step(runID)
}

// issueAtValidate takes the run's issue lane to validate with a receipt that
// resolves its issue.
func issueAtValidate(t *testing.T, repo *gittest.Repo, runID string) {
	t.Helper()
	stages := DefaultStages()
	stepTo(t, repo, runID, stages, StageImplement)
	if res, err := advance(repo.Root(), runID, stages, Options{}); err != nil || res.Awaiting == nil {
		t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, runID)
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), runID, l.ID)
	sha := laneCommit(t, repo, l, "fix.txt")
	rc := goodReceipt(t, runID, l, dir, sha)
	rc.Model = "claude-mythos-5"
	issue := stateOnDisk(t, repo.Root(), runID).Issue()
	rc.Resolves = []Resolution{{Issue: issue, Commit: sha, Note: "the page names the flag", Impact: "fix",
		Grounds: "pursued: the page names the flag; shown wrong if it still does not"}}
	if _, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, rc), stages, Options{}); err != nil {
		t.Fatal(err)
	}
}

// status is the connected place's status on the run's lane.
func (c *connectedDrain) status(runID string) string {
	c.t.Helper()
	l := currentLane(c.t, c.repo, runID)
	for _, v := range l.Validation[len(l.Validation)-1].Validators {
		if v.Connected != nil {
			return v.Connected.Status
		}
	}
	c.t.Fatalf("run %s has no connected place", runID)
	return ""
}

// standing opens n lanes and leaves each one's connected review waiting.
func (c *connectedDrain) standing(n int, d DrainOptions) []string {
	c.t.Helper()
	var runs []string
	for range n {
		runID := c.open(d)
		c.reviewDue(runID)
		if got := c.status(runID); got != ConnectedWaiting {
			c.t.Fatalf("premise: the review waits: %s", got)
		}
		runs = append(runs, runID)
	}
	return runs
}

// wantStanding fails unless the move's result and its next step name each run.
func wantStanding(t *testing.T, res DrainResult, runs ...string) {
	t.Helper()
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Connected []struct {
			RunID  string `json:"run_id"`
			Status string `json:"status"`
			Why    string `json:"why"`
		} `json:"connected"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Connected) != len(runs) {
		t.Fatalf("connected = %s, want %d lanes", raw, len(runs))
	}
	for i, runID := range runs {
		if got.Connected[i].RunID != runID || got.Connected[i].Why == "" {
			t.Fatalf("connected = %+v, want %s with why", got.Connected[i], runID)
		}
		wantSays(t, "next", res.Next, "run "+runID+", is not counted as in work", ownWords(got.Connected[i].Why))
		if _, theirs := splitWords(got.Connected[i].Why); theirs != "" && strings.Contains(res.Next, theirs) {
			t.Errorf("next repeats what the provider wrote: %s", res.Next)
		}
	}
}

// TestAWaitingLaneLeavesRoomForAnother: with one lane in work allowed, a first
// lane whose review waits lets a second open, keeps its reservation and is
// named with the step that tries it again; it is sent at a later pass once its
// rules are met, and counts again.
func TestAWaitingLaneLeavesRoomForAnother(t *testing.T) {
	c := newConnectedDrain(t)
	first := c.standing(1, DrainOptions{})[0]
	res := c.move(DrainOptions{})
	if res.Start == nil || res.Start.RunID == first {
		t.Fatalf("a second lane opens: %s", res.Next)
	}
	second := res.Start.RunID
	wantStanding(t, res, first)
	wantSays(t, "next", res.Next, "`abcd implement step --run "+first+"`")
	if res.InWork.Count != 1 || res.Lane == nil || res.Lane.RunID != second {
		t.Fatalf("the second lane alone is in work: %+v %+v", res.InWork, res.Lane)
	}
	if issue := stateOnDisk(t, c.repo.Root(), first).Issue(); !liveOnOrigin(t, c.repo.Root(), issue) {
		t.Fatalf("the waiting lane keeps its reservation on %s", issue)
	}
	if iw, err := DrainInWork(c.repo.Root()); err != nil || iw == nil || iw.Count != 1 {
		t.Fatalf("in work, as peers reads it: %+v %v", iw, err)
	}
	storeConnectedKey(t, c.home)
	c.step(first)
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d, want the waiting review sent", n)
	}
	res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Connected) != 0 || res.InWork.Count != 2 {
		t.Fatalf("the filed lane is in work again: %+v %+v", res.Connected, res.InWork)
	}
}

// TestAtThreeStandingLanesNoFourthOpens: waiting and held count together, and
// each is named with why and what would move it.
func TestAtThreeStandingLanesNoFourthOpens(t *testing.T) {
	c := newConnectedDrain(t)
	runs := c.standing(2, DrainOptions{})
	storeConnectedKey(t, c.home)
	noVerdictFrom(c.in)
	held := c.open(DrainOptions{})
	c.reviewDue(held)
	if got := c.status(held); got != ConnectedHeld {
		t.Fatalf("premise: held: %s", got)
	}
	res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Start != nil || res.Judging != nil || res.Complete || runCount(t, c.repo) != 3 {
		t.Fatalf("no fourth opens: %s", res.Next)
	}
	wantStanding(t, res, runs[0], runs[1], held)
	wantSays(t, "next", res.Next, "it opens no lane", "3 lanes have a connected review waiting or held",
		"`abcd implement step --run "+held+" --ask-again lane-1`", "`abcd implement step --run "+runs[0]+"`")
	// An ordinary step moves a waiting one, never the held one.
	if res.Lane == nil || res.Lane.RunID == held {
		t.Fatalf("the lane the move names: %+v", res.Lane)
	}
}

// TestFourStandingLanesOpenNoneUnderAHigherLimit: the figure is fixed, whatever
// the lanes in work may be.
func TestFourStandingLanesOpenNoneUnderAHigherLimit(t *testing.T) {
	c := newConnectedDrain(t)
	var runs []string
	for range 4 {
		runs = append(runs, c.open(DrainOptions{InWork: 5}))
	}
	for _, runID := range runs {
		c.reviewDue(runID)
	}
	res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Start != nil || res.Judging != nil || runCount(t, c.repo) != 4 || res.InWork.Count != 0 || res.InWork.Limit != 5 {
		t.Fatalf("none opens: %+v %s", res.InWork, res.Next)
	}
	wantStanding(t, res, runs...)
}

// TestAStandingLaneIsNotHandedBackAsStuck: past the stuck bounds, by count or
// by time, it stays the drain's; once nothing stands the same log hands it back.
func TestAStandingLaneIsNotHandedBackAsStuck(t *testing.T) {
	for name, refused := range map[string]LaneRefused{
		"by count": {Count: 9},
		"by time":  {Count: 1},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedDrain(t)
			runID := c.standing(1, DrainOptions{Max: 1})[0]
			now := time.Now().UTC()
			refused.Stage, refused.Reason, refused.Since, refused.Last = string(StageValidate), "a refusal", now, now
			if refused.Count == 1 {
				refused.Since = now.Add(-3 * time.Hour)
			}
			set := func(change func(*Lane)) {
				if err := mutate(c.repo.Root(), runID, func(_ *os.Root, st *State) (bool, error) {
					change(&st.Lanes[st.current()])
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			set(func(l *Lane) { r := refused; l.Refused = &r })
			res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Routed) != 0 || currentLane(t, c.repo, runID).HandBack != nil || res.Lanes[0].Outcome != DrainLaneInProgress {
				t.Fatalf("the standing lane was handed back: %s", res.Next)
			}
			// Not yet tried, the place is work in hand.
			set(func(l *Lane) {
				last := &l.Validation[len(l.Validation)-1]
				for i := range last.Validators {
					if p := last.Validators[i].Connected; p != nil {
						p.Why = ""
					}
				}
			})
			res, err = Drain(c.repo.Root(), Options{}, DrainOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if res.Lanes[0].Outcome != DrainLaneHandedBack {
				t.Fatalf("premise: the bound is passed: %+v %s", res.Lanes[0], res.Next)
			}
		})
	}
}

// TestAStandingLaneKeepsTheDrainOpen: neither a reached --max nor an empty
// ledger ends a drain while one lane stands.
func TestAStandingLaneKeepsTheDrainOpen(t *testing.T) {
	others := []string{eligibleIssue}
	for id := range drainMoreIssues {
		others = append(others, id)
	}
	for name, tc := range map[string]struct {
		d    DrainOptions
		says string
	}{
		"the cap":          {DrainOptions{Max: 1}, "the cap is reached"},
		"no issue is left": {DrainOptions{Skip: others, SkipReason: "for this test"}, "nothing eligible is left"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedDrain(t)
			runID := c.standing(1, tc.d)[0]
			res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if res.Complete || res.Stopped != "" || res.Start != nil {
				t.Fatalf("the drain ended: %q %s", res.Stopped, res.Next)
			}
			wantStanding(t, res, runID)
			wantSays(t, "next", res.Next, tc.says, "the drain stays open while a lane's connected review waits or is held")
		})
	}
}

// noVerdictFrom makes the stand-in answer with no verdict, which holds a review.
func noVerdictFrom(in *connectedStandIn) {
	in.body = func(string) string { return "I read it and say nothing either way.\n" }
}

// TestAHeldLaneIsComeBackToOnceTheSettingsMoveIt: a held lane is not the lane a
// move names until a changed setting would move it.
func TestAHeldLaneIsComeBackToOnceTheSettingsMoveIt(t *testing.T) {
	c := newConnectedDrain(t)
	storeConnectedKey(t, c.home)
	noVerdictFrom(c.in)
	runID := c.open(DrainOptions{Max: 1})
	c.reviewDue(runID)
	res, err := Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wantStanding(t, res, runID)
	if res.Lane != nil {
		t.Fatalf("a held lane is named to be driven: %+v", res.Lane)
	}
	c.setting("gemini-2.5-pro")
	res, err = Drain(c.repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Lane == nil || res.Lane.RunID != runID {
		t.Fatalf("the drain comes back to it: %+v", res.Lane)
	}
	wantSays(t, "next", res.Next, "your settings now say otherwise: `abcd implement step --run "+runID+"` follows them")
	if strings.Contains(res.Next, "--ask-again") {
		t.Errorf("the settings move it, so nothing need be asked again: %s", res.Next)
	}
}
