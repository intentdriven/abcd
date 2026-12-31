package loop

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// The connected review and codex in one build (itd-2612241131523235,
// itd-2612090324132384): each is sent a request and no repository, so between
// them and RepoPrompt one review role has to keep a reviewer that opens files.

// connects adds the person's connected review, taking role's place, to a codex
// set-up, against a stand-in provider.
func (c *codexRun) connects(role, place string) {
	c.t.Helper()
	c.in = newConnectedStandIn(c.t)
	madeUpPrices(c.t, 1)
	storeConnectedKey(c.t, c.home)
	c.t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	setting := map[string]any{"role": role, "provider": "work-gemini", "model": "gemini-2.5-flash"}
	if place != "" {
		setting["place"] = place
	}
	c.listed = []string{"codex", "work-gemini"}
	c.oracle = map[string]any{"connected_review": setting, "api": map[string]any{"work-gemini": map[string]any{
		"api": "vertex", "base_url": c.in.srv.URL + "/v1/projects/my-proj/locations/global",
		"key": "work-gemini", "models": []string{"gemini-2.5-flash"}}}}
	c.top = map[string]any{"spending": map[string]any{"work-gemini": map[string]any{"weekly_limit_usd": 100}}}
	c.configure()
}

// repoPrompt sends every review the host would run to RepoPrompt.
func (c *codexRun) repoPrompt() {
	c.t.Helper()
	c.oracle["review"] = "rp"
	c.oracle["rp"] = map[string]any{"url": "http://127.0.0.1:1/mcp"}
	c.configure()
}

// readSetting has the run's steps use the connected review as the person's
// file holds it, as the front door does.
func (c *codexRun) readSetting() {
	c.t.Helper()
	s, _, err := oracle.LoadConnected(c.pass(c.config()).Roots)
	if err != nil || s == nil {
		c.t.Fatalf("the connected setting: %+v, %v", s, err)
	}
	c.o.Connected = s
}

// atValidate starts the run and drives its lane to validate.
func (c *codexRun) atValidate() {
	c.t.Helper()
	start, err := c.begin()
	if err != nil {
		c.t.Fatal(err)
	}
	c.start, c.id = start, start.RunID
	implemented(c.t, c.repo, start.RunID, DefaultStages(), "built.txt")
	c.readSetting()
}

// stepNaming is `implement step --ask-again` for the run's lane, or a plain
// step where again is false. A refusal for want of an agent to hand out is not
// a failure.
func (c *codexRun) stepNaming(again bool) StepResult {
	c.t.Helper()
	cfg := c.config()
	cr := c.pass(cfg)
	if again {
		cr.Again = currentLane(c.t, c.repo, c.id).ID
	}
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	res, err = ConnectedAfterStep(context.Background(), c.repo.Root(), c.id, res, err, DefaultStages(), c.o, cr)
	if err != nil {
		if _, ok := AsRefusal(err); !ok {
			c.t.Fatal(err)
		}
	}
	return res
}

// filesSetup is one person's set-up of the connected review beside codex.
type filesSetup struct {
	routed    string
	connected string
	place     string
	pair, rp  bool
	instead   map[string]string
}

// setUp is a codex set-up under s, with change applied to it last.
func (s filesSetup) setUp(t *testing.T, change func(c *codexRun)) *codexRun {
	t.Helper()
	c := codexSetUp(t, s.routed)
	c.pair, c.instead = s.pair, s.instead
	c.connects(s.connected, s.place)
	if s.rp {
		c.repoPrompt()
	}
	if change != nil {
		change(c)
		c.configure()
	}
	return c
}

// printedChanges are the changes a files refusal offers, each as the person
// would make it: every one the remedy prints has to be among these.
func printedChanges(t *testing.T, remedy string) map[string]func(c *codexRun) {
	t.Helper()
	said := strings.TrimSuffix(remedy, "; nothing was written")
	said = said[:strings.LastIndex(said, ", in ")]
	changes := map[string]func(c *codexRun){}
	for _, one := range strings.Split(said, ", or ") {
		switch {
		case one == "take oracle.review rp out of your settings":
			changes[one] = func(c *codexRun) { delete(c.oracle, "review"); delete(c.oracle, "rp") }
		case one == "take oracle.connected_review out":
			changes[one] = func(c *codexRun) { delete(c.oracle, "connected_review") }
		case strings.HasPrefix(one, "give the "):
			role, _, _ := strings.Cut(strings.TrimPrefix(one, "give the "), " ")
			names := []string{"claude", "opencode"}
			if strings.Contains(one, " or to the host") {
				names = append(names, runner.Host)
			}
			for _, name := range names {
				changes[one+" ["+name+"]"] = func(c *codexRun) { c.instead = map[string]string{role: name} }
			}
		default:
			t.Fatalf("a change no test applies: %q", one)
		}
	}
	return changes
}

// TestAStartThatLeavesNoReviewerWithTheFilesIsRefused: whichever of the
// connected model, codex and RepoPrompt takes the places, and each change the
// remedy prints leads to a set-up that starts.
func TestAStartThatLeavesNoReviewerWithTheFilesIsRefused(t *testing.T) {
	const out = "take oracle.connected_review out"
	for name, tc := range map[string]struct {
		setup          filesSetup
		changes, never []string
	}{
		"connected on code, codex on security": {setup: filesSetup{routed: RoleSecurity, connected: "code"},
			changes: []string{"give the security-reviewer to the claude or opencode runner or to the host", out},
			never:   []string{"oracle.review", "give the ruthless-reviewer"}},
		"connected on security, codex on code": {setup: filesSetup{routed: RoleRuthless, connected: "security"},
			changes: []string{"give the ruthless-reviewer to the claude or opencode runner or to the host", out},
			never:   []string{"oracle.review", "give the security-reviewer"}},
		"the same with RepoPrompt, on security": {setup: filesSetup{routed: RoleSecurity, connected: "code", rp: true},
			changes: []string{"give the security-reviewer", out}, never: []string{"oracle.review", "to the host"}},
		"two reviewers a role with RepoPrompt": {setup: filesSetup{routed: RoleSecurity, connected: "code", place: "first", pair: true, rp: true},
			changes: []string{"take oracle.review rp out", "give the security-reviewer", "give the ruthless-reviewer", out}},
	} {
		t.Run(name, func(t *testing.T) {
			c := tc.setup.setUp(t, nil)
			_, err := c.begin()
			r := mustRefusal(t, err)
			if r.Stage != StageReview || !strings.Contains(r.Reason, "open files") || !strings.Contains(r.Reason, "codex") {
				t.Fatalf("refusal at %s: %q", r.Stage, r.Reason)
			}
			for _, want := range tc.changes {
				if !strings.Contains(r.Remedy, want) {
					t.Errorf("the remedy lacks %q: %s", want, r.Remedy)
				}
			}
			for _, not := range tc.never {
				if strings.Contains(r.Remedy, not) {
					t.Errorf("the remedy offers %q: %s", not, r.Remedy)
				}
			}
			runTierAbsent(t, c.repo.Root())
			for change, apply := range printedChanges(t, r.Remedy) {
				if _, err := tc.setup.setUp(t, apply).begin(); err != nil {
					t.Errorf("after %q the run did not start: %v", change, err)
				}
			}
		})
	}
}

// TestAStartThatKeepsAReviewerWithTheFilesGoesAhead: a valid set-up of each
// kind.
func TestAStartThatKeepsAReviewerWithTheFilesGoesAhead(t *testing.T) {
	for name, setup := range map[string]filesSetup{
		"codex on the connected role":          {routed: RoleRuthless, connected: "code"},
		"the same for security":                {routed: RoleSecurity, connected: "security"},
		"two reviewers, codex on the other":    {routed: RoleSecurity, connected: "code", place: "first", pair: true},
		"two reviewers, on security and first": {routed: RoleRuthless, connected: "security", place: "second", pair: true},
		"a role on a runner beside RepoPrompt": {routed: RoleRuthless, connected: "code", rp: true,
			instead: map[string]string{RoleSecurity: "claude"}},
		"two reviewers, a runner and RepoPrompt": {routed: RoleSecurity, connected: "code", place: "first", pair: true, rp: true,
			instead: map[string]string{RoleRuthless: "claude"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := setup.setUp(t, nil).begin(); err != nil {
				t.Fatalf("the run did not start: %v", err)
			}
		})
	}
}

// TestACodexRouteCountsWhereCodexCannotBeUsed: codex can become usable while a
// run goes on, so its route counts as taking its place all the same.
func TestACodexRouteCountsWhereCodexCannotBeUsed(t *testing.T) {
	unusable := func(c *codexRun) { c.profile = "missing" }
	alone := codexSetUp(t, RoleSecurity)
	unusable(alone)
	alone.configure()
	start, err := alone.begin()
	if err != nil || !strings.Contains(strings.Join(start.Diagnostics, "\n"), "codex cannot be used") {
		t.Fatalf("premise: %v, %q", err, start.Diagnostics)
	}
	_, err = filesSetup{routed: RoleSecurity, connected: "code"}.setUp(t, unusable).begin()
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "open files") {
		t.Fatalf("%q", r.Reason)
	}
}

// TestADrainIsRefusedWhereTheConnectedModelAndCodexTakeBothRoles: a drain's
// move asks before it reserves anything.
func TestADrainIsRefusedWhereTheConnectedModelAndCodexTakeBothRoles(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	madeUpPrices(t, 1)
	machineConfig(t, startSetup{top: securityOnCodex}.config())
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	cfg := (&codexRun{connectedRun: &connectedRun{t: t, repo: repo, home: testHome(t)}}).config()
	_, err := Drain(repo.Root(), Options{Runners: cfg}, DrainOptions{})
	if rf := mustRefusal(t, err); rf.Stage != StageReview || !strings.Contains(rf.Reason, "open files") {
		t.Fatalf("%+v", rf)
	}
	for _, id := range []string{secondIssue, eligibleIssue} {
		if got := refOf(t, bare, id); got != "" {
			t.Fatalf("the move reserved %s before it refused: %s", id, got)
		}
	}
}

// TestAReviewAlreadyMadeIsJudgedByWhoMadeIt: RepoPrompt's review opened no
// files though it is off now, and the host's did though RepoPrompt is on now.
func TestAReviewAlreadyMadeIsJudgedByWhoMadeIt(t *testing.T) {
	rp := &runner.RouteRecord{Asked: oracle.ReviewRP, Ran: oracle.ReviewRP}
	const on = `{"oracle":{"review":"rp","rp":{"url":"http://127.0.0.1:1/mcp"}}}`
	for name, tc := range map[string]struct {
		settings string
		made     ValidatorRun
		awaits   []Await
		refused  bool
	}{
		"made by RepoPrompt, off since": {settings: `{}`,
			made: ValidatorRun{Role: RoleRuthless, Return: "code", Verdict: "SHIP", Route: rp}, refused: true},
		"answered by RepoPrompt, not yet recorded": {settings: `{}`,
			made:    ValidatorRun{Role: RoleRuthless, Return: "code"},
			awaits:  []Await{{Role: RoleRuthless, Receipt: "code", Answered: &RouteAnswer{Route: oracle.ReviewRP}}},
			refused: true},
		"made by the host, RepoPrompt on since": {settings: on,
			made: ValidatorRun{Role: RoleRuthless, Return: "code", Verdict: "SHIP"}},
		"made by a runner, RepoPrompt on since": {settings: on,
			made: ValidatorRun{Role: RoleRuthless, Return: "code", Verdict: "SHIP",
				Route: &runner.RouteRecord{Asked: "claude", Ran: "claude"}}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			testHome(t)
			machineConfig(t, tc.settings)
			lane := Lane{Awaits: tc.awaits, Validation: []ValidationRound{{Validators: []ValidatorRun{tc.made,
				{Role: RoleSecurity, Return: "security", Connected: &ConnectedPlace{Status: ConnectedWaiting}}}}}}
			f := filesFault(Options{}.roots(repo.Root()), nil, State{}, lane, RoleSecurity, "")
			if (f != nil) != tc.refused {
				t.Fatalf("fault = %+v, want refused %v", f, tc.refused)
			}
			if f != nil && strings.Contains(f.change, "rp out") {
				t.Errorf("taking RepoPrompt out is offered for a review it made: %s", f.change)
			}
		})
	}
}

// TestASettingTakenOutLeavesTheModelsPlaceCounted: the connected model's review
// stands in the round though its setting is gone, so codex is not started to
// take the only other.
func TestASettingTakenOutLeavesTheModelsPlaceCounted(t *testing.T) {
	c := codexSetUp(t)
	c.connects("code", "")
	c.atValidate()
	c.stepNaming(false)
	if v := c.place(RoleRuthless, 0); v.Verdict == "" || v.Connected == nil {
		t.Fatalf("premise: %+v", v)
	}
	c.routed = []string{RoleSecurity}
	delete(c.oracle, "connected_review")
	c.configure()
	c.o.Connected = nil
	codextest.Answered(t, c.fake, c.says("APPROVE"))
	for range 2 {
		c.stepNaming(false)
	}
	if n := c.launches(); n != 0 {
		t.Fatalf("codex was started %d times", n)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || !strings.Contains(fbs[0].Detail, "open files") || strings.Contains(fbs[0].Detail, "connected_review out") {
		t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
}

// TestARouteTakenAwayAsCodexWaitsForItsProfileStartsNothing: the check under
// the profile's slot reads the runner settings as they stand then.
func TestARouteTakenAwayAsCodexWaitsForItsProfileStartsNothing(t *testing.T) {
	setup := filesSetup{routed: RoleRuthless, connected: "code", place: "first", pair: true, rp: true,
		instead: map[string]string{RoleSecurity: "claude"}}
	c := setup.setUp(t, nil)
	c.atValidate()
	c.stepNaming(false)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	changed := false
	underSlot(t, func() { c.instead, changed = nil, true; c.configure() })
	res := c.stepNaming(false)
	if n := c.launches(); !changed || n != 0 {
		t.Fatalf("the change ran %v, codex was started %d times (%s)", changed, n, res.Next)
	}
	v := c.place(RoleRuthless, 1)
	if v.Connected == nil || !v.Connected.Codex || !strings.Contains(v.Connected.Why, "open files") {
		t.Fatalf("codex's place does not give the rule on files as its cause: %+v %+v", v, v.Connected)
	}
}

// TestASettingMovedMidRoundNamesAChangeThatEndsTheWait: the model has filed the
// code review when the setting is moved to security, so neither role would be
// left a reviewer with files. The waiting place names taking the setting out,
// and that ends the wait.
func TestASettingMovedMidRoundNamesAChangeThatEndsTheWait(t *testing.T) {
	c := codexSetUp(t)
	c.connects("code", "")
	c.atValidate()
	c.stepNaming(false)
	if v := c.place(RoleRuthless, 0); v.Verdict == "" || v.Connected == nil {
		t.Fatalf("premise: %+v", v)
	}
	c.oracle["connected_review"].(map[string]any)["role"] = "security"
	c.configure()
	c.readSetting()
	res := c.stepNaming(false)
	v := c.place(RoleSecurity, 0)
	if v.Connected == nil || v.Connected.Status != ConnectedWaiting {
		t.Fatalf("premise: the security place does not wait: %+v %+v (%s)", v, v.Connected, res.Next)
	}
	if !strings.Contains(v.Connected.Why, "open files") || !strings.Contains(v.Connected.Why, "take oracle.connected_review out") {
		t.Fatalf("the wait names no change: %q", v.Connected.Why)
	}
	delete(c.oracle, "connected_review")
	c.configure()
	c.o.Connected = nil
	c.stepNaming(false)
	res = c.stepNaming(false)
	if res.Awaiting == nil || res.Awaiting.Role != RoleSecurity || len(c.in.requests()) != 1 {
		t.Fatalf("the change did not end the wait: %+v, requests %d (%s)", res.Awaiting, len(c.in.requests()), res.Next)
	}
}

// TestARouteToCodexAfterTheModelFiledGivesTheReasonAlone: the connected model
// has filed the code review when security is routed to codex. No change of the
// settings is left to offer and the host's reviewer takes the place, so the
// receipt states the cause and nothing more.
func TestARouteToCodexAfterTheModelFiledGivesTheReasonAlone(t *testing.T) {
	c := codexSetUp(t)
	c.connects("code", "")
	c.atValidate()
	c.stepNaming(false)
	if v := c.place(RoleRuthless, 0); v.Verdict == "" || v.Connected == nil {
		t.Fatalf("premise: %+v", v)
	}
	c.routed = []string{RoleSecurity}
	c.configure()
	codextest.Answered(t, c.fake, c.says("APPROVE"))
	for range 2 {
		c.stepNaming(false)
	}
	if n := c.launches(); n != 0 {
		t.Fatalf("codex was started %d times", n)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || fbs[0].Ran != runner.Host || !strings.Contains(fbs[0].Detail, "open files") ||
		!strings.HasSuffix(fbs[0].Detail, "takes a place of the "+RoleSecurity) {
		t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
}

// TestTakingTheSettingOutIsOfferedWhileAPlaceOfTheModelsIsNotAsked: the model
// has filed the code review and the setting now names security. It is offered
// while the security place is free, waiting or held, and not once that place
// has been asked, where the cause stands alone.
func TestTakingTheSettingOutIsOfferedWhileAPlaceOfTheModelsIsNotAsked(t *testing.T) {
	for name, tc := range map[string]struct {
		security *ConnectedPlace
		offered  bool
	}{
		"free":    {offered: true},
		"waiting": {security: &ConnectedPlace{Status: ConnectedWaiting}, offered: true},
		"held":    {security: &ConnectedPlace{Status: ConnectedHeld}, offered: true},
		"sent":    {security: &ConnectedPlace{Status: ConnectedSent}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			testHome(t)
			machineConfig(t, `{}`)
			lane := Lane{Validation: []ValidationRound{{Validators: []ValidatorRun{
				{Role: RoleRuthless, Return: "code", Verdict: "SHIP", Connected: &ConnectedPlace{Status: ConnectedFiled}},
				{Role: RoleSecurity, Return: "security", Connected: tc.security}}}}}
			f := filesFault(Options{}.roots(repo.Root()), nil, State{}, lane, RoleSecurity, "")
			if f == nil {
				t.Fatal("no fault")
			}
			if got := strings.Contains(f.change, "take oracle.connected_review out"); got != tc.offered {
				t.Fatalf("change = %q, want the setting offered %v", f.change, tc.offered)
			}
			if !tc.offered && f.sentence() != f.why {
				t.Fatalf("with no change to offer the sentence is %q", f.sentence())
			}
		})
	}
}

// TestAModelTrialLeavesCodexNoPlaceAtTheStart: a trial asks codex nothing, so a
// route to it beside the connected review leaves the host a role with files.
func TestAModelTrialLeavesCodexNoPlaceAtTheStart(t *testing.T) {
	c := filesSetup{routed: RoleSecurity, connected: "code"}.setUp(t, nil)
	cfg := c.config()
	o := Options{noReserve: true, Runners: cfg, Codex: c.pass(cfg).Codex}
	_, err := connectedStartRefusal(c.repo.Root(), o, ReviewSet{}, false)
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "open files") {
		t.Fatalf("premise: %q", r.Reason)
	}
	o.Trial = true
	if _, err := connectedStartRefusal(c.repo.Root(), o, ReviewSet{}, false); err != nil {
		t.Fatalf("a trial is refused: %v", err)
	}
}

// TestARoleTheRepositoryKeepsWithTheHostIsNotCodexs: the default branch keeps
// security with the host though the checkout's file no longer says so, so the
// route to codex takes no place of it and the run starts.
func TestARoleTheRepositoryKeepsWithTheHostIsNotCodexs(t *testing.T) {
	setup := filesSetup{routed: RoleSecurity, connected: "code"}
	_, err := setup.setUp(t, nil).begin()
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "open files") {
		t.Fatalf("premise: %q", r.Reason)
	}
	c := setup.setUp(t, nil)
	c.repo.Write(".abcd/config.json", `{"roles":{"security-reviewer":{"runner":"host"}}}`+"\n")
	c.repo.Commit("security is kept with the host")
	c.repo.Write(".abcd/config.json", "{}\n")
	if got := c.config().RouteFor(RoleSecurity).Runner; got != runner.Codex {
		t.Fatalf("premise: security runs on %s", got)
	}
	if _, err := c.begin(); err != nil {
		t.Fatalf("the run did not start: %v", err)
	}
}

// TestARouteTakenAwayAsTheRequestLeavesSendsNothing: the connected request's
// last check reads the runner settings as they stand then.
func TestARouteTakenAwayAsTheRequestLeavesSendsNothing(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	setup := startSetup{base: c.in.srv.URL, review: "rp", top: securityOnRunner}
	machineConfig(t, setup.config())
	cfg, err := runner.Load(c.route.Roots)
	if err != nil {
		t.Fatal(err)
	}
	c.route.Runners = cfg
	asLeaving(t, func() { machineConfig(t, startSetup{base: c.in.srv.URL, review: "rp"}.config()) })
	res := c.step()
	c.wantNothingSent(res, ConnectedWaiting, "open files")
}

// TestTheRuleOnFilesHoldsInASecondRound: a fix round's places are judged on
// their own, whatever the first round's reviewers could open.
func TestTheRuleOnFilesHoldsInASecondRound(t *testing.T) {
	c := codexSetUp(t)
	c.connects("code", "")
	c.atValidate()
	c.in.verdict = "FIX FIRST"
	c.in.body = func(head string) string {
		return "- built.txt:1 [minor] the line says nothing.\n\n### Verdict\n\n**FIX FIRST** " + head + "\n"
	}
	c.stepNaming(false)
	res := c.stepNaming(false)
	if res.Awaiting == nil || res.Awaiting.Role != RoleSecurity {
		t.Fatalf("want the host handed security: %+v (%s)", res.Awaiting, res.Next)
	}
	returnAt(t, c.repo, c.id, DefaultStages(), *res.Awaiting, reviewerReturn("APPROVE"))
	for range 3 {
		if res = c.stepNaming(false); res.Awaiting == nil {
			t.Fatalf("nothing handed out: %s", res.Next)
		}
		if res.Awaiting.Role == RoleImplementer {
			break
		}
		returnAt(t, c.repo, c.id, DefaultStages(), *res.Awaiting, "MET")
	}
	l := currentLane(t, c.repo, c.id)
	sha := laneCommit(t, c.repo, l, "fixed.txt")
	dir := filepath.Join(c.repo.Root(), filepath.FromSlash(RunRelDir), c.id, l.ID)
	fixDir := filepath.Join(c.repo.Root(), filepath.Dir(filepath.FromSlash(l.awaiting().Receipt)))
	rc := goodReceipt(t, c.id, l, dir, sha)
	rc.Report = "fix-report.md"
	if err := os.WriteFile(filepath.Join(dir, rc.Report), []byte("applied\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Receipt(c.repo.Root(), c.id, writeReceipt(t, fixDir, rc), DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
	c.in.body, c.in.verdict = nil, "SHIP"
	c.routed = []string{RoleSecurity}
	c.configure()
	codextest.Answered(t, c.fake, c.says("APPROVE"))
	for range 4 {
		c.stepNaming(false)
	}
	if n := c.launches(); n != 0 {
		t.Fatalf("codex was started %d times", n)
	}
	if round := c.round(); round.Round != 2 {
		t.Fatalf("round %d", round.Round)
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 2 {
		t.Fatalf("round 2's connected review: %+v, requests %d", v.Connected, len(c.in.requests()))
	}
	if fbs := c.fallbacks(); len(fbs) != 1 || !strings.Contains(fbs[0].Detail, "open files") {
		t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
}

// TestARouteToCodexSetMidRunSendsNothingUntilAReviewerHasTheFiles: the rule is
// asked before codex is started and before the connected request. Codex is not
// started, the host's reviewer takes its place, and the connected review then
// goes.
func TestARouteToCodexSetMidRunSendsNothingUntilAReviewerHasTheFiles(t *testing.T) {
	// word is a pass in the words of the connected model's role.
	for name, tc := range map[string]struct{ connected, mine, routed, word string }{
		"codex on security": {"code", RoleRuthless, RoleSecurity, "SHIP"},
		"codex on code":     {"security", RoleSecurity, RoleRuthless, "APPROVE"},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t)
			c.connects(tc.connected, "")
			c.in.verdict = tc.word
			c.atValidate()
			c.routed = []string{tc.routed}
			c.configure()
			codextest.Answered(t, c.fake, c.says("SHIP"))
			for range 4 {
				c.stepNaming(false)
			}
			if n := c.launches(); n != 0 {
				t.Fatalf("codex was started %d times", n)
			}
			fbs := c.fallbacks()
			if len(fbs) != 1 || fbs[0].Role != tc.routed || !strings.Contains(fbs[0].Detail, "open files") {
				t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
			}
			if v := c.place(tc.mine, 0); v.Verdict == "" || len(c.in.requests()) != 1 {
				t.Fatalf("the connected review: %+v, requests %d", v.Connected, len(c.in.requests()))
			}
		})
	}
}

// TestARoleOfTwoGivesCodexAndTheConnectedModelAPlaceEach: whichever place the
// setting names, and also where the connected review waits while codex files.
func TestARoleOfTwoGivesCodexAndTheConnectedModelAPlaceEach(t *testing.T) {
	for name, tc := range map[string]struct {
		place       string
		mine, codex int
		waitsFirst  bool
	}{
		"the first":                        {place: "first", mine: 0, codex: 1},
		"the second":                       {place: "second", mine: 1, codex: 0},
		"the first, waiting while codex":   {place: "first", mine: 0, codex: 1, waitsFirst: true},
		"the second, waiting beside codex": {place: "second", mine: 1, codex: 0, waitsFirst: true},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, RoleRuthless)
			c.pair = true
			c.connects("code", tc.place)
			c.atValidate()
			if tc.waitsFirst {
				c.listed = []string{"codex"}
				c.configure()
			}
			codextest.Answered(t, c.fake, c.says("SHIP"))
			for range 4 {
				c.stepNaming(false)
			}
			if v := c.place(RoleRuthless, tc.codex); v.Connected == nil || !v.Connected.Codex || v.Verdict != "SHIP" {
				t.Fatalf("codex's place: %+v %+v", v, v.Connected)
			}
			if tc.waitsFirst {
				if v := c.place(RoleRuthless, tc.mine); v.Connected == nil || v.Connected.Status != ConnectedWaiting {
					t.Fatalf("the connected place is not waiting: %+v", v.Connected)
				}
				c.listed = []string{"codex", "work-gemini"}
				c.configure()
				c.stepNaming(false)
			}
			v := c.place(RoleRuthless, tc.mine)
			if v.Connected == nil || v.Connected.Codex || v.Connected.Status == ConnectedHost || v.Verdict != "SHIP" {
				t.Fatalf("the connected model's place: %+v %+v", v, v.Connected)
			}
			if c.launches() != 1 || len(c.in.requests()) != 1 {
				t.Fatalf("codex started %d times, requests %d", c.launches(), len(c.in.requests()))
			}
		})
	}
}

// TestAskingAHeldReviewAgainStartsNoCodexReview: a step that names a lane sends
// its held review, though a codex review of the lane is due too.
func TestAskingAHeldReviewAgainStartsNoCodexReview(t *testing.T) {
	c := codexSetUp(t, RoleRuthless)
	c.pair = true
	c.connects("security", "first")
	now := c.clock()
	c.atValidate()
	noVerdictFrom(c.in)
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	for range 4 {
		c.stepNaming(false)
	}
	held := func() bool {
		v := c.place(RoleSecurity, 0)
		return v.Connected != nil && v.Connected.Status == ConnectedHeld
	}
	if !held() || c.launches() != 1 || len(c.in.requests()) != 1 {
		t.Fatalf("premise: held %v, codex started %d times, requests %d", held(), c.launches(), len(c.in.requests()))
	}
	*now = now.Add(time.Hour)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	c.stepNaming(true)
	if c.launches() != 1 || len(c.in.requests()) != 2 {
		t.Fatalf("naming the lane: codex started %d times, requests %d", c.launches(), len(c.in.requests()))
	}
	c.stepNaming(false)
	if c.launches() != 2 {
		t.Fatalf("a plain step then starts codex: %d starts", c.launches())
	}
}

// TestAProviderBlockNamedCodexRefusesTheStart: the person's list could not tell
// it from the Codex reviewer, so every review would go to the host later.
func TestAProviderBlockNamedCodexRefusesTheStart(t *testing.T) {
	c := codexSetUp(t, RoleSecurity)
	c.oracle = map[string]any{"api": map[string]any{"codex": map[string]any{
		"base_url": "http://127.0.0.1:1/v1", "models": []string{"house-model"}}}}
	c.configure()
	_, err := c.begin()
	r := mustRefusal(t, err)
	if !strings.Contains(r.Reason, "a provider block is named codex") || !strings.Contains(r.Remedy, "rename the block oracle.api.codex") {
		t.Fatalf("%q / %q", r.Reason, r.Remedy)
	}
	runTierAbsent(t, c.repo.Root())
}
