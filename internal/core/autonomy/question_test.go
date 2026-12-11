package autonomy

import (
	"strings"
	"testing"
)

// TestAwayReasonListsPersonOnlyActs (spc-2610180914469489, step 6): the
// reroute's reason names every act only the person may approve, each a
// phrase the spec's list carries, says that the away mode adds nothing to
// landing, sends those acts to `abcd mode queue` and every other question
// to `abcd decide`, and says nothing detects the act mechanically.
func TestAwayReasonListsPersonOnlyActs(t *testing.T) {
	route := QuestionRoute(false)
	for _, want := range []struct{ what, phrase string }{
		{"the embargo --approve digest", "--approve <digest>"},
		{"the digest is never supplied on the agent's own", "never supply it on your own"},
		{"the embargo triage verdict", "embargo triage verdict"},
		{"the drain's hand-back", "drain's hand-back"},
		{"the remote-configuration apply verb", "apply verb for remote configuration"},
		{"a release sign-off", "a release sign-off"},
		{"what a release sign-off means", "asks for the person by name, or that no standing instruction of theirs allows"},
		{"a standing permission for automatic cuts stands", "standing permission for automatic cuts stands"},
		{"arming or merging a pull request", "arming or merging a pull request, which waits for the person while the technical facilitator is not on auto"},
		{"the away mode adds nothing to landing", "the away mode adds nothing to this"},
		{"publishing and visibility", "publishing anything, changing a repository's visibility"},
		{"an outward comment or message", "posting a comment or message outward"},
		{"a new dependency", "adding a dependency"},
		{"secrets and Apps", "a secret, a credential or an App"},
		{"a website step", "only a website or a browser can do"},
		{"a destructive act", "a destructive act"},
		{"a force push", "a force push"},
		{"a peer's work", "discarding a peer's work"},
		{"spending", "spends money"},
		{"the review mark", "abcd decide --reviewed <dcn-id>"},
		{"the catch-all", "any other act a command page or a brief invariant names as the person's"},
		{"the queue route", "abcd mode queue \"<step>\""},
		{"carrying on meanwhile", "carry on with other work"},
		{"the decide route", "abcd decide"},
		{"grounds and how to reverse it", "its grounds and how to reverse it"},
		{"nothing detects the act", "Nothing detects the act"},
		{"the mode grants nothing", "grants no rights"},
	} {
		if !strings.Contains(route, want.phrase) {
			t.Errorf("the reason does not name %s (%q):\n%s", want.what, want.phrase, route)
		}
	}
	acts := personOnlyActs
	if len(acts) == 0 {
		t.Fatal("personOnlyActs is empty")
	}
	for _, a := range acts {
		if !strings.Contains(route, a) {
			t.Errorf("the reason leaves out the act %q", a)
		}
		if strings.Contains(a, "\n") {
			t.Errorf("an act runs over one line: %q", a)
		}
	}
	if last := acts[len(acts)-1]; !strings.Contains(last, "any other act") {
		t.Errorf("the list does not end on the catch-all: %q", last)
	}
	// The queue route comes before the decide route, so the agent reads
	// which acts are the person's before it reads that it decides the rest.
	if q, d := strings.Index(route, "abcd mode queue"), strings.Index(route, "abcd decide"); q < 0 || d < 0 || q > d {
		t.Errorf("the queue route (at %d) does not come before the decide route (at %d)", q, d)
	}
}

// TestAwayRouteUnderAutoGrantsLanding (iss-2612080902589719,
// dcn-2612080902430433, dcn-2612080932075101): with the technical facilitator
// on auto, the route's person-only list drops the agent's own landing and says
// that auto grants it, the landing gates still holding; with the mode not on
// auto, the list keeps its landing line, which leaves the arming to the
// person.
func TestAwayRouteUnderAutoGrantsLanding(t *testing.T) {
	auto, human := QuestionRoute(true), QuestionRoute(false)
	if strings.Contains(auto, humanLandingAct) {
		t.Errorf("under auto the route still lists landing as the person's:\n%s", auto)
	}
	for _, want := range []string{autoLandingGrant, "the review receipts and a passing preflight", "push its branch, open its pull request, arm it",
		// The guard and land read the mode as origin holds it, not this
		// copy's last fetch, so a stale ref cannot promise what they refuse.
		"the guard and abcd land judge the mode as origin's default branch holds it"} {
		if !strings.Contains(auto, want) {
			t.Errorf("under auto the route does not carry %q:\n%s", want, auto)
		}
	}
	if !strings.Contains(human, humanLandingAct) {
		t.Errorf("with the mode not auto the route drops its landing line:\n%s", human)
	}
	for _, want := range []string{"open its pull request", "leave it unarmed", "the person arms it"} {
		if !strings.Contains(human, want) {
			t.Errorf("with the mode not auto the route does not say %q:\n%s", want, human)
		}
	}
	if strings.Contains(human, autoLandingGrant) {
		t.Errorf("with the mode not auto the route carries the auto grant:\n%s", human)
	}
}

// TestJudgeQuestionReasonFollowsTheFacilitatorMode (iss-2612080902589719):
// the stop check's refusal of a question asked in prose carries the route for
// the mode its input names: under auto the landing grant, otherwise the
// landing line that leaves the arming to the person.
func TestJudgeQuestionReasonFollowsTheFacilitatorMode(t *testing.T) {
	now := at(t, "2026-10-18 21:01")
	for _, auto := range []bool{true, false} {
		v := judgeAt(t, awayRec(now, false), Owed{}, StopInput{LastAssistantMessage: "Shall I merge it?", FacilitatorAuto: auto}, SessionState{}, now)
		if v.Row != 1 || !v.Block {
			t.Fatalf("auto %v: row %d, block %v; want the question row", auto, v.Row, v.Block)
		}
		if !strings.Contains(v.Reason, QuestionRoute(auto)) || strings.Contains(v.Reason, QuestionRoute(!auto)) {
			t.Errorf("auto %v: the reason does not carry its mode's route:\n%s", auto, v.Reason)
		}
	}
}

// TestAwayRouteUnderAutoGrantsTriageAndHandBack (iss-2612111730242945,
// dcn-2612111730178396): with the technical facilitator on auto, the
// person-only list drops the embargo triage verdict and the drain's
// hand-back, and the route says auto grants both, recorded as the technical
// facilitator's; with the mode not on auto, both stay the person's.
func TestAwayRouteUnderAutoGrantsTriageAndHandBack(t *testing.T) {
	auto, human := QuestionRoute(true), QuestionRoute(false)
	for _, line := range []string{"the embargo triage verdict, which is the person's decision", "the drain's hand-back, which is a person's decision"} {
		if strings.Contains(auto, line) {
			t.Errorf("under auto the route still lists %q as the person's:\n%s", line, auto)
		}
		if !strings.Contains(human, line) {
			t.Errorf("with the mode not auto the route drops %q:\n%s", line, human)
		}
	}
	const grant = "auto grants the embargo triage verdict and the drain's hand-back"
	for _, want := range []string{grant, "--by technical-facilitator", "abcd decide", "decision_needed:"} {
		if !strings.Contains(auto, want) {
			t.Errorf("under auto the route does not carry %q:\n%s", want, auto)
		}
	}
	if strings.Contains(human, grant) {
		t.Errorf("with the mode not auto the route carries the auto grant:\n%s", human)
	}
}

// TestAwayRouteNamesSettingsAndChoicesInEitherMode (dcn-2612111730178396's
// fix round): off auto the person-only list names a committed settings change
// as the person's, and under auto the stricter-only allowance replaces that
// line; every choice is listed in both modes, and lowering a machine limit for
// a run is said to be open in both.
func TestAwayRouteNamesSettingsAndChoicesInEitherMode(t *testing.T) {
	auto, human := QuestionRoute(true), QuestionRoute(false)
	const settings = "a committed change to .abcd/config.json, which is the person's"
	if !strings.Contains(human, settings) {
		t.Errorf("with the mode not auto the route does not name a settings change as the person's:\n%s", human)
	}
	if strings.Contains(auto, settings) {
		t.Errorf("under auto the route still lists every settings change as the person's:\n%s", auto)
	}
	if !strings.Contains(auto, "only when `abcd guard settings` passes it as stricter") {
		t.Errorf("under auto the route does not carry the stricter-only allowance:\n%s", auto)
	}
	for _, route := range []string{auto, human} {
		for _, want := range []string{"every choice, in either mode", "a reviewer's model class", "facilitator.mode itself", "the dogfood opt-in", "the trusted roots"} {
			if !strings.Contains(route, want) {
				t.Errorf("the route does not say %q:\n%s", want, route)
			}
		}
	}
	for _, route := range []string{auto, human} {
		if !strings.Contains(route, "`abcd implement load limit` is open in either mode") {
			t.Errorf("the route does not say a run's limit may be lowered in either mode:\n%s", route)
		}
	}
}
