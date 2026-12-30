package loop

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// The unattended drive beside the connected review (spc-2612281014127771 step
// 5; dcn-2612280908243992, dcn-2612280935514314).

// connectedTerminal is a terminal world with the connected review set in the
// test home, and one lane a session's drain opened, at validate.
type connectedTerminal struct {
	*terminalWorld
	*connectedDrain
	runID, issue string
}

// newConnectedTerminal opens the session's lane with the start's options o and
// takes it to validate.
func newConnectedTerminal(t *testing.T, o Options) *connectedTerminal {
	t.Helper()
	return newConnectedTerminalNaming(t, o, false, "")
}

// newConnectedTerminalNaming is newConnectedTerminal with two code reviewers
// where pair says, and the setting naming place.
func newConnectedTerminalNaming(t *testing.T, o Options, pair bool, place string) *connectedTerminal {
	t.Helper()
	w := newTerminalWorld(t)
	in := newConnectedStandIn(t)
	madeUpPrices(t, 1)
	c := &connectedDrain{t: t, repo: w.repo, in: in, home: testHome(t), pair: pair, place: place}
	c.setting("gemini-2.5-flash")
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	c.route = ConnectedRoute{Roots: layered.Roots{Repo: w.repo.Root(), Home: c.home},
		AgentPrompt: func(role string) (string, error) { return "name: " + role + "\nRead the diff and judge it.\n", nil }}
	res := drainToLane(t, w.repo, o, DrainOptions{})
	if res.Start == nil {
		t.Fatalf("premise: the session's drain opens a lane: %s", res.Next)
	}
	issueAtValidate(t, w.repo, res.Start.RunID)
	return &connectedTerminal{terminalWorld: w, connectedDrain: c, runID: res.Start.RunID,
		issue: stateOnDisk(t, w.repo.Root(), res.Start.RunID).Issue()}
}

// realValidate gives the session's lane the loop's own validate stage in place
// of the world's stand-in.
func (c *connectedTerminal) realValidate(t *testing.T) {
	t.Helper()
	def, ok := DefaultStages().lookup(StageValidate)
	if !ok {
		t.Fatal("no validate stage")
	}
	i := slices.IndexFunc(c.stages, func(s StageDef) bool { return s.Name == StageValidate })
	stand := c.stages[i]
	c.stages[i] = def
	c.stages[i].Run = func(ctx Context, l *Lane) (Outcome, error) {
		if ctx.State.RunID == c.runID {
			return def.Run(ctx, l)
		}
		return stand.Run(ctx, l)
	}
}

// drive drives with room for one lane of the drive's own, which is enough to
// show that its other work goes on beside a lane it passes over.
func (c *connectedTerminal) drive(t *testing.T, profile string) TerminalResult {
	t.Helper()
	o := c.options(t)
	o.MaxLanes, o.Options.Profile = 1, profile
	res, err := RunTerminal(context.Background(), c.terminalWorld.repo.Root(), o)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// place is the code reviewer's place on the session's lane.
func (c *connectedTerminal) place(t *testing.T) ValidatorRun {
	t.Helper()
	l := stateOnDisk(t, c.terminalWorld.repo.Root(), c.runID).Lanes[0]
	if len(l.Validation) == 0 {
		t.Fatal("the lane has no round")
	}
	for _, v := range l.Validation[len(l.Validation)-1].Validators {
		if v.Role == RoleRuthless {
			return v
		}
	}
	t.Fatal("the round has no code reviewer")
	return ValidatorRun{}
}

// wantPassedOver fails unless the drive passed the session's lane over for its
// connected review, left no driver on it and no reviewer waiting.
func (c *connectedTerminal) wantPassedOver(t *testing.T, res TerminalResult, stands string) {
	t.Helper()
	root := c.terminalWorld.repo.Root()
	said := strings.Join(c.lines, "\n")
	if len(res.PassedLanes) != 1 || res.PassedLanes[0].Run != c.runID {
		t.Fatalf("passed lanes = %+v\n%s", res.PassedLanes, said)
	}
	wantSays(t, "the reason", res.PassedLanes[0].Reason, "connected review", stands, "`abcd implement step --run "+c.runID+"`")
	v := c.place(t)
	if v.Verdict != "" || v.Connected == nil {
		t.Fatalf("the place: %+v", v)
	}
	run := stateOnDisk(t, root, c.runID)
	for _, a := range run.Lanes[0].Awaits {
		t.Fatalf("an agent was asked on the passed lane: %+v", a)
	}
	ctl, err := runControl(root, c.runID)
	if err != nil || ctl.Driver != nil {
		t.Fatalf("the drive's claim is left on the run: %+v %v", ctl.Driver, err)
	}
	if n := len(c.in.requests()); n != 0 && stands != "is held" {
		t.Fatalf("the drive sent the review: %d requests", n)
	}
	// The drive's other work goes on.
	if done := lanesDone(t, c.terminalWorld.repo); len(done) != 1 {
		t.Fatalf("done = %v\n%s", done, said)
	}
}

// TestTheDrivePassesASessionsStandingReviewOver: a lane a session opened whose
// review waits or is held is left as it stands for a session.
func TestTheDrivePassesASessionsStandingReviewOver(t *testing.T) {
	for name, held := range map[string]bool{"waiting": false, "held": true} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedTerminal(t, Options{})
			stands := "waits"
			if held {
				stands = "is held"
				storeConnectedKey(t, c.home)
				noVerdictFrom(c.in)
			}
			c.step(c.runID)
			asked := len(c.in.requests())
			res := c.drive(t, "work")
			c.wantPassedOver(t, res, stands)
			if n := len(c.in.requests()); n != asked {
				t.Fatalf("requests = %d, want %d", n, asked)
			}
		})
	}
}

// TestAReviewThatFirstFallsDueUnderTheDriveIsMarkedAndLeft: the session's lane
// reaches its reviews under the drive, which marks the named place, sends
// nothing and hands no one else that review.
func TestAReviewThatFirstFallsDueUnderTheDriveIsMarkedAndLeft(t *testing.T) {
	c := newConnectedTerminal(t, Options{})
	c.realValidate(t)
	storeConnectedKey(t, c.home)
	res := c.drive(t, "work")
	c.wantPassedOver(t, res, "waits")
}

// TestAnUnclearPlaceUnderTheDriveLeavesTheLaneToASession: the person's setting
// stops saying which of two reviewers it names after the session's lane has
// started. The drive keeps the review as the connected model's, sends nothing,
// hands it to no one and passes the lane over; a session's step says why it
// waits.
func TestAnUnclearPlaceUnderTheDriveLeavesTheLaneToASession(t *testing.T) {
	c := newConnectedTerminalNaming(t, Options{}, true, "first")
	c.realValidate(t)
	storeConnectedKey(t, c.home)
	c.connectedDrain.place = ""
	c.setting("gemini-2.5-flash")
	res := c.drive(t, "work")
	c.wantPassedOver(t, res, "waits")
	c.step(c.runID)
	if v := c.place(t); v.Connected.Status != ConnectedWaiting || !strings.Contains(v.Connected.Why, "names no place") {
		t.Fatalf("the place: %+v", v.Connected)
	}
	if n := len(c.in.requests()); n != 0 {
		t.Fatalf("requests = %d", n)
	}
}

// TestARuleStillGivesTheChangeToTheDrivesReview: a repository that keeps its
// reviews with the host, or settings that no longer name the place, hand a
// waiting review to the host, and the drive goes on with the lane.
func TestARuleStillGivesTheChangeToTheDrivesReview(t *testing.T) {
	for name, rule := range map[string]func(c *connectedTerminal){
		"the repository keeps reviews with the host": func(c *connectedTerminal) {
			writeUnder(c.t, c.connectedDrain.repo.Root(), map[string]string{".abcd/config.json": `{"oracle":{"review":"host"}}`})
		},
		"the settings take the place away": func(c *connectedTerminal) {
			machineConfig(c.t, `{"review":{"reviewers":["top"]}}`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedTerminal(t, Options{})
			c.step(c.runID)
			if got := c.place(t).Connected.Status; got != ConnectedWaiting {
				t.Fatalf("premise: waiting: %s", got)
			}
			rule(c)
			res := c.drive(t, "work")
			if len(res.PassedLanes) != 0 {
				t.Fatalf("passed lanes = %+v", res.PassedLanes)
			}
			if done := lanesDone(t, c.terminalWorld.repo); !slices.Contains(done, c.issue) {
				t.Fatalf("the lane was not driven: %v\n%s", done, strings.Join(c.lines, "\n"))
			}
		})
	}
}

// TestTheDriveReviewsItsOwnLanesAsBefore: the step over a lane the drive
// opened takes no connected review, so its reviews are handed out as before;
// the step over a session's lane takes the person's.
func TestTheDriveReviewsItsOwnLanesAsBefore(t *testing.T) {
	for name, tc := range map[string]struct {
		start  Options
		marked bool
	}{
		"opened by a drive":   {Options{Profile: "work"}, false},
		"opened by a session": {Options{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedTerminal(t, tc.start)
			root := c.terminalWorld.repo.Root()
			term := &terminal{repoRoot: root, o: c.options(t)}
			o, why := term.driveStepOptions(stateOnDisk(t, root, c.runID))
			if why != "" || (o.Connected != nil) != tc.marked {
				t.Fatalf("connected = %+v, why %q", o.Connected, why)
			}
		})
	}
}
