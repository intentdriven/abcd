package runner

// fenced_test.go is spc-2610161751056096 step 8's runner half: what a launch is
// told about the fence, and what starts without the evidence of one.

import (
	"context"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// toldToFence adds runner.sandbox.off: false to a machine configuration whose
// runner block starts with `"runner":{`.
const (
	askedClaude   = `{"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":false}}}`
	askedHostless = `{"roles":{"implementer":{"runner":"opencode"}},` + localProvider +
		`,"runner":{"fallback_host":"claude","claude":{},"opencode":{"model":"local/qwen3-coder"},"sandbox":{"off":false}}}`
	// askedNoSession is a claude role for a run with no host session, which
	// needs a fallback host to have anywhere to land.
	askedNoSession = `{"roles":{"implementer":{"runner":"claude"}},"runner":{"fallback_host":"claude","claude":{},"sandbox":{"off":false}}}`
)

func wantFenced(t *testing.T, err error, at string) {
	t.Helper()
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFenced || !errors.Is(err, ErrNotStarted) {
		t.Errorf("%s: err = %v, want a fenced failure that started nothing", at, err)
	}
}

// The launch point starts no agent on a configuration told to fence that carries
// no evidence, and a fenced failure goes to no other route.
func TestNoAgentStartsOnAConfigurationToldToFenceWithNoEvidence(t *testing.T) {
	for name, c := range map[string]struct {
		machine string
		host    bool
	}{"claude in a session": {askedClaude, true}, "claude with none": {askedNoSession, false},
		"a fallback host": {askedHostless, false}, "a cell": {askedClaude, true}} {
		f := newFake(t, "ok", Claude, OpenCode)
		cfg := loadOwn(t, c.machine)
		h := newHarness(t, cfg, c.host)
		h.d.Cell = name == "a cell"
		out, err := h.d.Dispatch(context.Background(), f.request("implementer"))
		wantFenced(t, err, name)
		if out.Handoff || out.Fallback != nil || out.Failure != nil || len(h.receipts) != 0 {
			t.Errorf("%s: a fenced failure hands the role to no one and records no fallback: %+v %v", name, out, h.receipts)
		}
		if f.launched(Claude) || f.launched(OpenCode) || len(h.store.got) != 0 {
			t.Errorf("%s: an agent was started", name)
		}
	}
	// With nothing asked, the same role runs. With a check that passed it runs
	// through the wrap (TestAFencedLaunchStartsThroughTheWrap).
	for name, cfg := range map[string]*Config{
		"unset": loadOwn(t, `{"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{}}}`),
		"off":   loadOwn(t, `{"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{},"sandbox":{"off":true}}}`),
	} {
		f := newFake(t, "ok", Claude)
		out, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), f.request("implementer"))
		if err != nil || out.Answer == nil || !f.launched(Claude) {
			t.Errorf("%s: the role did not run: %+v %v", name, out, err)
		}
	}
}

// A connected Codex review is a launch too.
func TestNoCodexReviewStartsOnAConfigurationToldToFence(t *testing.T) {
	cfg := loadOwn(t, `{"runner":{"sandbox":{"off":false}}}`)
	_, err := NewCodexReviewer(cfg).Review(context.Background(), CodexReview{})
	wantFenced(t, err, "codex review")
}

// A profile carries the word on the fence, and one that carries none starts no
// login status and no wall proof, at a drive's start and when its harness is
// proved again.
func TestNoLoginStatusOrWallProofWithoutTheFencesWord(t *testing.T) {
	w := newReproveWorld(t, "")
	w.update(t)
	asked := loadOwn(t, askedClaude)
	for name, p := range map[string]Profile{"told to fence with no evidence": asked.FenceProfile(w.p),
		"told nothing": walledBare(w.p)} {
		wantFenced(t, CheckLogin(context.Background(), p), name+", login")
		wantFenced(t, ProveWall(context.Background(), p, w.c.approver), name+", wall proof")
		if got := w.ran(t); len(got) != 0 {
			t.Errorf("%s: the harness's file was run: %q", name, got)
		}
		_, err := ReproveHarness(context.Background(), p, w.c.approver)
		wantFenced(t, err, name+", proved again")
		if got := w.ran(t); len(got) != 0 {
			t.Errorf("%s: proving again ran the harness's file: %q", name, got)
		}
	}
	// The limit probe runs on the configuration's own profile.
	if _, fl := asked.Walled(w.p).ProbeLimit(context.Background(), "implementer", ""); fl == nil || fl.Reason != ReasonFenced {
		t.Errorf("limit probe: %v, want a fenced failure", fl)
	}
	if got := w.ran(t); len(got) != 0 {
		t.Errorf("the limit probe ran the harness's file: %q", got)
	}
	// The evidence reaches the profile, whichever of the two is set first.
	ev, stand := fence.Evidence{Version: "test"}, &standFence{}
	for name, p := range map[string]Profile{
		"evidence then profile": asked.WithFence(stand, ev).FenceProfile(w.p),
		"walled then evidence":  *asked.Walled(w.p).WithFence(stand, ev).profile,
	} {
		if fl := p.fencing.refuse(Claude); fl != nil || p.fencing.by == nil {
			t.Errorf("%s: the profile does not carry the fence that passed: %v", name, fl)
		}
	}
	for name, p := range map[string]Profile{
		"unfenced": walledBare(w.p).Unfenced(),
	} {
		if err := CheckLogin(context.Background(), p); err != nil {
			t.Errorf("%s: login: %v", name, err)
		}
		if got := w.ran(t); len(got) == 0 {
			t.Errorf("%s: the login status was not asked", name)
		}
	}
}

// A run reaches a runner only where one of its roles is routed to an enabled one.
func TestLaunchesSaysWhetherARunReachesARunner(t *testing.T) {
	c := mustLoad(t, `{"roles":{"planning-interviewer":{"runner":"claude"}},"runner":{"claude":{}}}`, "")
	if c.Launches("implementer", "security-reviewer") {
		t.Error("roles that stay on the host reach no runner")
	}
	if !c.Launches("implementer", "planning-interviewer") {
		t.Error("a routed role reaches its runner")
	}
	if mustLoad(t, `{"roles":{"implementer":{"runner":"opencode"}},"runner":{"claude":{}}}`, "").Launches("implementer") {
		t.Error("a route to a runner this machine has not enabled launches nothing")
	}
}

// walledBare is p with no word on the fence, as DriveProfile returns it.
func walledBare(p Profile) Profile {
	p.fencing = fenceWord{}
	return p
}
