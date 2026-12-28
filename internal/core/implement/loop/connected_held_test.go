package loop

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// A held connected review (spc-2612281014127771 step 5): it stays where it is
// until a deliberate act moves it, the named step asks the model once more, and
// a change to the person's settings is followed at the next step.

// noVerdict makes the stand-in answer with no verdict, which holds the review.
func noVerdict(c *connectedRun) {
	c.in.body = func(string) string { return "I read it and say nothing either way.\n" }
}

// held takes one step and fails unless it left the ruthless place held.
func (c *connectedRun) held() StepResult {
	c.t.Helper()
	res := c.step()
	if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld {
		c.t.Fatalf("premise: the review is held: %+v", got)
	}
	return res
}

// named is one `implement step --ask-again` of the lane.
func (c *connectedRun) named() StepResult {
	c.t.Helper()
	lane := currentLane(c.t, c.repo, c.id).ID
	if err := CheckAskAgain(c.repo.Root(), c.id, lane); err != nil {
		c.t.Fatal(err)
	}
	c.route.Again = lane
	defer func() { c.route.Again = "" }()
	return c.step()
}

// wantSays fails unless text holds every one of wants.
func wantSays(t *testing.T, where, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%s does not say %q: %s", where, w, text)
		}
	}
}

// TestAHeldReviewIsAskedAgainOnlyByTheNamedStep: an ordinary step after a
// failed request sends nothing; the step that names the lane sends once, a new
// paid call, and what comes back is judged as any answer is.
func TestAHeldReviewIsAskedAgainOnlyByTheNamedStep(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	res := c.held()
	lane := currentLane(t, c.repo, c.id).ID
	ask := "`abcd implement step --run " + c.id + " --ask-again " + lane + "`"
	wantSays(t, "the step", res.Next, ask)
	wantSays(t, "the record", c.record(), ask)
	before, _ := charged(c.ledger())

	c.step()
	c.step()
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("an ordinary step sent the held review again: %d requests", n)
	}
	if after, _ := charged(c.ledger()); after != before {
		t.Fatalf("an ordinary step charged: %d, then %d", before, after)
	}

	c.named()
	if n := len(c.in.requests()); n != 2 {
		t.Fatalf("requests = %d, want one more", n)
	}
	if after, open := charged(c.ledger()); after <= before || open != 0 {
		t.Fatalf("the named step's request is a paid call of its own: %d, then %d", before, after)
	}
	if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld {
		t.Fatalf("connected = %+v", got)
	}

	c.in.body = nil
	c.named()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "SHIP" || v.Connected.Status != ConnectedFiled || len(c.in.requests()) != 3 {
		t.Fatalf("v = %+v %+v, %d requests", v, v.Connected, len(c.in.requests()))
	}
	c.wantNoKey()
}

// TestANamedStepThatMeetsNotEveryRuleSendsNothing: the review stays held, the
// step says what stands in the way, and a later ordinary step still sends
// nothing.
func TestANamedStepThatMeetsNotEveryRuleSendsNothing(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	c.held()
	// A week's figure below the request's own worst cost.
	connectedMoneyConfig(t, `["top"]`, c.in.srv.URL, connectedKeyMember, `{"weekly_limit_usd":0.000001}`)
	res := c.named()
	got := c.place(RoleRuthless, 0).Connected
	if got.Status != ConnectedHeld || len(c.in.requests()) != 1 {
		t.Fatalf("connected = %+v, %d requests", got, len(c.in.requests()))
	}
	wantSays(t, "the place", got.Why, "asked again and nothing was sent", "limit")
	wantSays(t, "the step", res.Next, "asked again and nothing was sent")
	c.in.body = nil
	connectedMoneyConfig(t, `["top"]`, c.in.srv.URL, connectedKeyMember, connectedSpending)
	c.step()
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("the rule being met again, an ordinary step sent it: %d requests", n)
	}
}

// TestANamedStepWaitsForARestingRun: a step that may not send sends nothing,
// whatever it names.
func TestANamedStepWaitsForARestingRun(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	c.held()
	c.route.Again = currentLane(t, c.repo, c.id).ID
	resting := time.Now().Add(time.Hour)
	res, err := connectedPass(context.Background(), c.repo.Root(), c.id, StepResult{NextEligibleAt: &resting}, DefaultStages(), c.o, c.route)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(c.in.requests()); n != 1 {
		t.Fatalf("requests = %d", n)
	}
	wantSays(t, "the step", res.Next, "the run is resting, so nothing was asked")
}

// TestOnlyAHeldReviewCanBeNamed: a lane with no held connected review is
// refused, and nothing is written.
func TestOnlyAHeldReviewCanBeNamed(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	before := readStateBytes(t, c.repo.Root(), c.id)
	for _, lane := range []string{currentLane(t, c.repo, c.id).ID, "lane-9"} {
		err := CheckAskAgain(c.repo.Root(), c.id, lane)
		rf, ok := AsRefusal(err)
		if !ok || !strings.Contains(rf.Reason, "no held connected review") {
			t.Fatalf("%s: %v", lane, err)
		}
	}
	if string(before) != string(readStateBytes(t, c.repo.Root(), c.id)) {
		t.Fatal("the refusal wrote")
	}
}

// TestATryChargedWithNothingSentIsHeld: a try the ledger charges though nothing
// reached the model is not tried again by an ordinary step, so a connection
// that keeps failing is not charged at every step; the named step tries again.
func TestATryChargedWithNothingSentIsHeld(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	connectedMoneyConfig(t, `["top"]`, srv.URL, connectedKeyMember, connectedSpending)
	res := c.held()
	once, open := charged(c.ledger())
	if once <= 0 || open != 0 {
		t.Fatalf("premise: the failed handshake is charged: %+v", c.ledger())
	}
	got := c.place(RoleRuthless, 0).Connected
	wantSays(t, "the place", got.Why, "set aside is charged", "nothing reached the model")
	lane := currentLane(t, c.repo, c.id).ID
	wantSays(t, "the step", res.Next, "--ask-again "+lane)
	if strings.Contains(c.record(), "saw only what it was sent") {
		t.Fatalf("nothing was sent, and the record says the reviewer saw something:\n%s", c.record())
	}
	c.step()
	c.step()
	if again, _ := charged(c.ledger()); again != once {
		t.Fatalf("an ordinary step charged again: %d, then %d", once, again)
	}
	c.named()
	if again, _ := charged(c.ledger()); again <= once {
		t.Fatalf("the named step tries, and is charged: %d, then %d", once, again)
	}
	if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld {
		t.Fatalf("connected = %+v", got)
	}
}

// TestAHeldReviewFollowsTheSettings: a setting that takes the place away gives
// it to the host, and one that names another model sends it there, at the next
// step.
func TestAHeldReviewFollowsTheSettings(t *testing.T) {
	t.Run("taken away", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		noVerdict(c)
		c.held()
		c.o.Connected = nil
		c.step()
		if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHost || len(c.in.requests()) != 1 {
			t.Fatalf("connected = %+v, %d requests", got, len(c.in.requests()))
		}
	})
	t.Run("another model", func(t *testing.T) {
		c := newConnectedRun(t, `["top"]`, "code", "")
		noVerdict(c)
		c.held()
		c.in.body, c.in.model = nil, "gemini-2.5-pro-001"
		c.o.Connected = &oracle.Connected{Role: "code", Provider: "work-gemini", Model: "gemini-2.5-pro", Admitted: true}
		c.step()
		v := c.place(RoleRuthless, 0)
		if v.Verdict != "SHIP" || v.Connected.Model != "gemini-2.5-pro" || len(c.in.requests()) != 2 {
			t.Fatalf("v = %+v %+v, %d requests", v, v.Connected, len(c.in.requests()))
		}
	})
}

// TestAHoldNothingWasSentForFollowsItsCause: a change too large to go is held
// with nothing sent; while the cause stands an ordinary step leaves it, and
// once it is gone the next step sends.
func TestAHoldNothingWasSentForFollowsItsCause(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	old := connectedMaterialLimit
	setLimit(t, 10)
	res := c.held()
	got := c.place(RoleRuthless, 0).Connected
	if got.SentAt != nil || len(c.in.requests()) != 0 {
		t.Fatalf("premise: held with nothing sent: %+v", got)
	}
	lane := currentLane(t, c.repo, c.id).ID
	wantSays(t, "the step", res.Next, "--discard "+lane, "remove the cause")
	if strings.Contains(res.Next, "--ask-again") {
		t.Errorf("a hold nothing was sent for is not moved by asking again: %s", res.Next)
	}
	c.step()
	if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld || len(c.in.requests()) != 0 {
		t.Fatalf("connected = %+v", got)
	}
	connectedMaterialLimit = old
	c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
		t.Fatalf("v = %+v %+v, %d requests", v, v.Connected, len(c.in.requests()))
	}
}

// TestNeitherAReturnNorAFileMovesAHeldReview: a return offered or found in
// place is turned away and told why, with nothing filed from it
// (dcn-2612281053259570), and no role waits on the held place.
func TestAReturnForAHeldReviewIsTurnedAway(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	c.held()
	c.refusesTheHost("OFFERED")
	res := c.step()
	v := c.place(RoleRuthless, 0)
	if v.Verdict != "" || v.Connected.Status != ConnectedHeld {
		t.Fatalf("v = %+v %+v", v, v.Connected)
	}
	wantSays(t, "the step", res.Next, "set aside")
	for _, a := range currentLane(t, c.repo, c.id).Awaits {
		if a.Receipt == v.Return {
			t.Fatalf("a role waits on the connected place: %+v", a)
		}
	}
}

// TestARetryAndAReleaseLeaveAConnectedReviewAlone: a connected place has no
// await, so neither the retry of a held role, on its route or a --route, nor the
// release of a role to the host hands it to another reviewer.
func TestARetryAndAReleaseLeaveAConnectedReviewAlone(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	noVerdict(c)
	c.held()
	cfg := runnerConfig(t, `{"roles":{"ruthless-reviewer":{"runner":"opencode"}}}`, "")
	later := time.Now().Add(24 * time.Hour)
	for _, only := range []map[string]string{nil, {RoleRuthless: "runner:opencode"}} {
		h, ok := heldRole(c.repo.Root(), stateOnDisk(t, c.repo.Root(), c.id), cfg, later, only)
		if ok && h.await.Role == RoleRuthless {
			t.Fatalf("a retry takes the connected place: %+v", h)
		}
	}
	res, _, err := releaseToHost(c.repo.Root(), c.id, c.o, Runners{Config: runnerConfig(t, "", "")}, StepResult{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Awaiting != nil && res.Awaiting.Role == RoleRuthless {
		t.Fatalf("the release hands the connected place to the host: %+v", res.Awaiting)
	}
	v := c.place(RoleRuthless, 0)
	if v.Connected.Status != ConnectedHeld || v.Verdict != "" || len(c.in.requests()) != 1 {
		t.Fatalf("v = %+v %+v, %d requests", v, v.Connected, len(c.in.requests()))
	}
}
