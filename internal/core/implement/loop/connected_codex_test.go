package loop

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/oracle"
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

// TestAStartThatLeavesNoReviewerWithTheFilesIsRefused: whichever of the
// connected model, codex and RepoPrompt takes the places, and the remedy names
// only a change that leads to a set-up that starts.
func TestAStartThatLeavesNoReviewerWithTheFilesIsRefused(t *testing.T) {
	const out = "take oracle.connected_review out"
	for name, tc := range map[string]struct {
		routed         string
		connected      string
		place          string
		pair, rp       bool
		changes, never []string
	}{
		"connected on code, codex on security": {routed: RoleSecurity, connected: "code",
			changes: []string{"give the security-reviewer to the claude or opencode runner", out},
			never:   []string{"oracle.review", "give the ruthless-reviewer"}},
		"connected on security, codex on code": {routed: RoleRuthless, connected: "security",
			changes: []string{"give the ruthless-reviewer to the claude or opencode runner", out},
			never:   []string{"oracle.review", "give the security-reviewer"}},
		"the same with RepoPrompt, on security": {routed: RoleSecurity, connected: "code", rp: true,
			changes: []string{"give the security-reviewer", out}, never: []string{"oracle.review"}},
		"the same with RepoPrompt, on code": {routed: RoleRuthless, connected: "security", rp: true,
			changes: []string{"give the ruthless-reviewer", out}, never: []string{"oracle.review"}},
		"two reviewers a role with RepoPrompt": {routed: RoleSecurity, connected: "code", place: "first", pair: true, rp: true,
			changes: []string{"take oracle.review rp out", "give the security-reviewer", "give the ruthless-reviewer", out}},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, tc.routed)
			c.pair = tc.pair
			c.connects(tc.connected, tc.place)
			if tc.rp {
				c.repoPrompt()
			}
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
		})
	}
}

// TestAStartThatKeepsAReviewerWithTheFilesGoesAhead: a valid set-up of each
// kind.
func TestAStartThatKeepsAReviewerWithTheFilesGoesAhead(t *testing.T) {
	for name, tc := range map[string]struct {
		routed    string
		connected string
		place     string
		pair, rp  bool
		onClaude  []string
	}{
		"codex on the connected role":          {routed: RoleRuthless, connected: "code"},
		"the same for security":                {routed: RoleSecurity, connected: "security"},
		"two reviewers, codex on the other":    {routed: RoleSecurity, connected: "code", place: "first", pair: true},
		"two reviewers, on security and first": {routed: RoleRuthless, connected: "security", place: "second", pair: true},
		"a role on a runner beside RepoPrompt": {routed: RoleRuthless, connected: "code", rp: true, onClaude: []string{RoleSecurity}},
		"two reviewers, a runner and RepoPrompt": {routed: RoleSecurity, connected: "code", place: "first", pair: true, rp: true,
			onClaude: []string{RoleRuthless}},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, tc.routed)
			c.pair, c.onClaude = tc.pair, tc.onClaude
			c.connects(tc.connected, tc.place)
			if tc.rp {
				c.repoPrompt()
			}
			if _, err := c.begin(); err != nil {
				t.Fatalf("the run did not start: %v", err)
			}
		})
	}
}

// TestARouteToCodexSetMidRunSendsNothingUntilAReviewerHasTheFiles: the rule is
// asked before codex is started and before the connected request. Codex is not
// started, the host's reviewer takes its place, and the connected review then
// goes.
func TestARouteToCodexSetMidRunSendsNothingUntilAReviewerHasTheFiles(t *testing.T) {
	for name, tc := range map[string]struct{ connected, mine, routed string }{
		"codex on security": {"code", RoleRuthless, RoleSecurity},
		"codex on code":     {"security", RoleSecurity, RoleRuthless},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t)
			c.connects(tc.connected, "")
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
