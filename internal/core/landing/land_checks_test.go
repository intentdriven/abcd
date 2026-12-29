package landing

import (
	"strings"
	"testing"
)

// These tests cover the reading of the checks that precedes an arming
// (iss-2612231314447367), and its one exemption, a pull request that a required
// check already keeps back. Land's clock is set to 12:00:00 UTC, well after the
// fake pull request's opening.

// checksFixture is a fixture whose branch is on origin already, so land's push
// moves nothing and no time counts from it, with one open pull request.
func checksFixture(t *testing.T, ruleset string, checks ...checksOf) *fixture {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	at(t, "12:00:00")
	f := newFixture(t, ruleset)
	f.repo.Git("push", "-q", "origin", "feat/x")
	f.forge.prs = f.prFor(f.head())
	f.forge.views = []string{viewBlocked, viewQueued}
	for _, c := range checks {
		f.forge.checks = append(f.forge.checks, c.answer())
	}
	return f
}

// enqueueOf lands and gives the enqueue step, with whether land armed.
func enqueueOf(t *testing.T, f *fixture, o Options) (Step, bool) {
	t.Helper()
	res, err := f.land(o)
	if err != nil {
		t.Fatal(err)
	}
	return step(t, res, "enqueue"), f.forge.called("pr", "merge", "7", "--auto") == 1
}

// wantStopped asserts nothing was armed, the step stopped and its note says
// each of says.
func wantStopped(t *testing.T, f *fixture, says ...string) {
	t.Helper()
	s, armed := enqueueOf(t, f, f.options())
	if armed || f.forge.called("pr", "merge") != 0 || s.Status != StatusStopped {
		t.Fatalf("enqueue step %+v, calls %v: want nothing armed and the step stopped", s, f.forge.calls)
	}
	wantSays(t, s.Note, says...)
}

func TestLandArmsAListThatHasPassed(t *testing.T) {
	for _, ruleset := range []string{queueRuleset, noQueueRuleset} {
		f := checksFixture(t, ruleset, checksOf{nodes: []string{
			passedRun("unit"),
			checkRunNode("docs", "COMPLETED", "SKIPPED", "ci", 101, 10, false),
			checkRunNode("style", "COMPLETED", "NEUTRAL", "ci", 102, 10, false),
			statusNode("ci/legacy", "SUCCESS"),
		}, suites: []string{suiteNode("ci", "COMPLETED", "SUCCESS", 10, 3)}})
		if s, armed := enqueueOf(t, f, f.options()); !armed || s.Status != StatusDone {
			t.Fatalf("enqueue step %+v, calls %v: want a passed list armed", s, f.forge.calls)
		}
	}
}

func TestLandDoesNotArmWhileACheckRunsOrHasNotBegun(t *testing.T) {
	for _, ruleset := range []string{queueRuleset, noQueueRuleset} {
		f := checksFixture(t, ruleset, checksOf{merge: "UNSTABLE", nodes: []string{
			passedRun("unit"),
			checkRunNode("screens", "IN_PROGRESS", "", "ci", 101, 10, false),
			checkRunNode("deploy", "QUEUED", "", "ci", 102, 10, false),
			statusNode("ci/legacy", "PENDING"),
		}})
		wantStopped(t, f, "nothing was armed", "screens (in progress)", "deploy (queued)", "ci/legacy (pending",
			"does not say whether it has begun", "runner", "abcd land again")
	}
}

func TestLandDoesNotArmPastACheckThatFailed(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: []string{
		passedRun("unit"),
		checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false),
		checkRunNode("slow", "COMPLETED", "TIMED_OUT", "ci", 102, 10, false),
		statusNode("ci/legacy", "ERROR"),
	}})
	wantStopped(t, f, "nothing was armed", "failed", "lint (failure)", "slow (timed out)", "ci/legacy (error)", "abcd land again")
}

// A name from the forge is cleaned and cut before it is said.
func TestAFailedChecksNameIsCleanedAndCut(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: []string{
		checkRunNode("\x1b[2J"+strings.Repeat("n", 300), "COMPLETED", "FAILURE", "ci", 101, 10, false),
		checkRunNode("two\u2028lines\u2029here", "COMPLETED", "FAILURE", "ci", 102, 10, false),
	}})
	s, armed := enqueueOf(t, f, f.options())
	if armed || strings.ContainsAny(s.Note, "\x1b\u2028\u2029") || strings.Contains(s.Note, strings.Repeat("n", maxCheckName+1)) {
		t.Fatalf("enqueue note %q: want the name cleaned and cut, nothing armed", s.Note)
	}
}

// Green within three minutes of the push this run made is not yet trusted: a
// check may still appear. Run again after the three minutes, it arms.
func TestLandDoesNotTrustAGreenListSoonAfterItsOwnPush(t *testing.T) {
	green := checksOf{nodes: []string{passedRun("unit")}}
	f := checksFixture(t, noQueueRuleset, green)
	f.repo.Write("more.txt", "more\n")
	f.repo.Commit("more")
	f.forge.prs = f.prFor(f.head())
	wantStopped(t, f, "checks may still appear", "3 minutes", "after 12:03 UTC", "abcd land again")

	at(t, "12:03:00")
	f.forge.calls = nil
	f.forge.views = []string{viewBlocked, viewArmed}
	if s, armed := enqueueOf(t, f, f.options()); !armed {
		t.Fatalf("enqueue step %+v: want the re-run, which pushes nothing new, to arm", s)
	}
}

// An old pull request that changed a moment ago is not trusted either: its
// head may be new, pushed by hand.
func TestLandCountsFromThePullRequestsLastChange(t *testing.T) {
	for _, c := range []checksOf{
		{updated: "2026-10-15T11:58:30Z", nodes: []string{passedRun("unit")}},
		{updated: "2026-10-15T11:58:30Z"},
		{created: "2026-10-15T11:58:30Z", updated: "2026-10-15T11:58:30Z"},
	} {
		f := checksFixture(t, noQueueRuleset, c)
		wantStopped(t, f, "checks may still appear", "after 12:02 UTC")
	}
}

func TestLandArmsAHeadWithNoCheckAfterThreeMinutesAndSaysSo(t *testing.T) {
	for _, ruleset := range []string{queueRuleset, noQueueRuleset} {
		f := checksFixture(t, ruleset, checksOf{})
		s, armed := enqueueOf(t, f, f.options())
		if !armed || s.Status != StatusDone {
			t.Fatalf("enqueue step %+v, calls %v: want a head with no check armed", s, f.forge.calls)
		}
		wantSays(t, s.Note, "saw no check")
	}
}

// Jobs still to be created keep a workflow's suite open even when every listed
// check is green. An app's suite that never gets a run stops nothing.
func TestAnUnfinishedSuiteHoldsOnlyWithAWorkflowOrACheckRun(t *testing.T) {
	green := []string{passedRun("unit")}
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: green, suites: []string{suiteNode("ci", "IN_PROGRESS", "", 10, 1)}})
	wantStopped(t, f, "ci (in progress)")

	f = checksFixture(t, noQueueRuleset, checksOf{nodes: green, suites: []string{suiteNode("release", "QUEUED", "", 20, 0)}})
	wantStopped(t, f, "release (queued)")

	f = checksFixture(t, noQueueRuleset, checksOf{nodes: green, suites: []string{suiteNode("", "QUEUED", "", 30, 1)}})
	wantStopped(t, f, "Some App (queued)")

	f = checksFixture(t, noQueueRuleset, checksOf{nodes: green, suites: []string{suiteNode("", "QUEUED", "", 40, 0)}})
	if s, armed := enqueueOf(t, f, f.options()); !armed {
		t.Fatalf("enqueue step %+v: an app's suite with no check run must hold nothing", s)
	}
}

// A workflow that failed before it made a check run (a file it cannot start
// from, a run nobody has approved) lists no check, and is still not passed.
func TestAWorkflowThatFailedWithNoCheckRunIsNotPassed(t *testing.T) {
	for conclusion, word := range map[string]string{"STARTUP_FAILURE": "startup failure", "ACTION_REQUIRED": "action required"} {
		f := checksFixture(t, noQueueRuleset, checksOf{suites: []string{suiteNode("ci", "COMPLETED", conclusion, 10, 0)}})
		wantStopped(t, f, "ci ("+word+")")
	}
}

// A failed or cancelled run is replaced only by a newer success of that check,
// with workflow and event unchanged, in a later suite; a shared name is not
// enough. UNSTABLE persists on the forge after such a replacement.
func TestAReplacedRunIsPassedOverOnlyForANewerPass(t *testing.T) {
	run := func(conclusion string, id, suite int) string {
		return checkRunNode("unit", "COMPLETED", conclusion, "ci", id, suite, false)
	}
	for _, conclusion := range []string{"CANCELLED", "FAILURE", "TIMED_OUT"} {
		t.Run(conclusion, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: []string{run(conclusion, 100, 10), run("SUCCESS", 200, 11)}})
			if s, armed := enqueueOf(t, f, f.options()); !armed {
				t.Fatalf("enqueue step %+v: a replaced run must not hold", s)
			}
		})
	}
	for _, old := range []struct{ conclusion, word string }{{"CANCELLED", "cancelled"}, {"FAILURE", "failure"}} {
		was := run(old.conclusion, 100, 10)
		for name, nodes := range map[string][]string{
			"alone":                 {was},
			"a skipped one":         {was, run("SKIPPED", 200, 11)},
			"a neutral one":         {was, run("NEUTRAL", 200, 11)},
			"one of another event":  {was, onEvent(run("SUCCESS", 200, 11), "push")},
			"one in the same suite": {was, run("SUCCESS", 200, 10)},
			"another workflow":      {was, checkRunNode("unit", "COMPLETED", "SUCCESS", "other", 200, 11, false)},
			"an older suite":        {run(old.conclusion, 300, 12), run("SUCCESS", 200, 11)},
			"a status":              {was, statusNode("unit", "SUCCESS")},
		} {
			t.Run(old.word+", "+name, func(t *testing.T) {
				f := checksFixture(t, noQueueRuleset, checksOf{nodes: nodes})
				wantStopped(t, f, "unit ("+old.word+")")
			})
		}
	}
}

// A bad suite that never got a run stops counting only once the same workflow,
// on the same event, has a later suite that succeeded.
func TestAFailedSuiteWithNoRunIsPassedOverOnlyForANewerPass(t *testing.T) {
	green := []string{checkRunNode("unit", "COMPLETED", "SUCCESS", "ci", 200, 11, false)}
	suite := func(conclusion string, id int) string { return suiteNode("ci", "COMPLETED", conclusion, id, 0) }
	newer := suiteNode("ci", "COMPLETED", "SUCCESS", 11, 1)
	for conclusion, word := range map[string]string{"STARTUP_FAILURE": "startup failure", "CANCELLED": "cancelled"} {
		t.Run(conclusion, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: green, suites: []string{suite(conclusion, 10), newer}})
			if s, armed := enqueueOf(t, f, f.options()); !armed {
				t.Fatalf("enqueue step %+v: a replaced suite must not hold", s)
			}
		})
		for name, suites := range map[string][]string{
			"alone":                {suite(conclusion, 10)},
			"a skipped one":        {suite(conclusion, 10), suiteNode("ci", "COMPLETED", "SKIPPED", 11, 1)},
			"one of another event": {suite(conclusion, 10), onEvent(newer, "push")},
			"an older pass":        {suite(conclusion, 12), newer},
		} {
			t.Run(conclusion+", "+name, func(t *testing.T) {
				f := checksFixture(t, noQueueRuleset, checksOf{nodes: green, suites: suites})
				wantStopped(t, f, "ci ("+word+")")
			})
		}
	}
}

// Where the forge holds the pull request itself for a required check, land
// arms as it did: the forge will not merge past what it requires. BLOCKED
// alone is no such hold, since an unresolved conversation gives it too. A
// review that is missing is none either: the approval alone would then merge
// past a red check.
func TestWhereTheForgeHoldsItselfLandArms(t *testing.T) {
	red := checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false)
	running := checkRunNode("screens", "IN_PROGRESS", "", "ci", 103, 10, false)
	required := checkRunNode("check", "IN_PROGRESS", "", "ci", 102, 10, true)
	passed := checkRunNode("check", "COMPLETED", "SUCCESS", "ci", 102, 10, true)
	needs := []string{"check"}
	// young is a change a minute ago: an arming then rests on the forge's hold
	// alone, never on the list.
	const young = "2026-10-15T11:59:00Z"
	for name, c := range map[string]checksOf{
		"a required check listed":                  {merge: "BLOCKED", requires: needs, nodes: []string{red, required}},
		"a required check listed, approved":        {merge: "BLOCKED", review: "APPROVED", requires: needs, nodes: []string{red, required}},
		"a required check behind":                  {merge: "BEHIND", nodes: []string{red, required}},
		"one a ruleset requires not listed yet":    {merge: "BLOCKED", requires: needs, nodes: []string{red}},
		"one the protection requires not listed":   {merge: "BLOCKED", protects: needs, nodes: []string{red}},
		"one of the two lists not listed yet":      {merge: "BLOCKED", protects: []string{"unit"}, requires: needs, nodes: []string{passedRun("unit")}, updated: young},
		"blocked before any check shows":           {merge: "BLOCKED", requires: needs, updated: young},
		"behind, a required check not listed yet":  {merge: "BEHIND", requires: needs, nodes: []string{running}},
		"behind, nothing listed yet":               {merge: "BEHIND", requires: needs, updated: young},
		"the required checks unread, none failed":  {merge: "BLOCKED", noBase: true, nodes: []string{passedRun("unit")}},
		"the required checks cut, none failed":     {merge: "BLOCKED", rulesCut: true, nodes: []string{passedRun("unit")}},
		"every required check passed and the rest": {merge: "BLOCKED", requires: needs, nodes: []string{passed, passedRun("unit")}},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, queueRuleset, c)
			if s, armed := enqueueOf(t, f, f.options()); !armed {
				t.Fatalf("enqueue step %+v, calls %v: want armed", s, f.forge.calls)
			}
		})
	}
	for name, c := range map[string]struct {
		of   checksOf
		says string
	}{
		"every required check passed, one failed":  {checksOf{merge: "BLOCKED", requires: needs, nodes: []string{red, passed}}, "lint (failure)"},
		"nothing required, one failed":             {checksOf{merge: "BLOCKED", nodes: []string{red}}, "lint (failure)"},
		"nothing required, one failed, approved":   {checksOf{merge: "BLOCKED", review: "APPROVED", nodes: []string{red}}, "lint (failure)"},
		"every required check passed, one running": {checksOf{merge: "BLOCKED", requires: needs, nodes: []string{running, passed}}, "screens (in progress)"},
		"the required checks unread, one failed":   {checksOf{merge: "BLOCKED", noBase: true, nodes: []string{red}}, "lint (failure)"},
		"the required checks cut, one running":     {checksOf{merge: "BLOCKED", rulesCut: true, nodes: []string{running}}, "screens (in progress)"},
		"the required checks unread, a moment ago": {checksOf{merge: "BLOCKED", noBase: true, nodes: []string{passedRun("unit")}, updated: young}, "checks may still appear"},
		"the required checks cut, a moment ago":    {checksOf{merge: "BLOCKED", rulesCut: true, nodes: []string{passedRun("unit")}, updated: young}, "checks may still appear"},
		"all passed, but a moment ago":             {checksOf{merge: "BLOCKED", requires: needs, nodes: []string{passed}, updated: young}, "checks may still appear"},
		"blocked, a review missing":                {checksOf{merge: "BLOCKED", review: "REVIEW_REQUIRED", requires: needs, nodes: []string{red}}, "lint (failure)"},
		"blocked, changes requested":               {checksOf{merge: "BLOCKED", review: "CHANGES_REQUESTED", requires: needs, nodes: []string{red}}, "lint (failure)"},
		"required, a review missing":               {checksOf{merge: "BLOCKED", review: "REVIEW_REQUIRED", requires: needs, nodes: []string{red, required}}, "lint (failure)"},
		"behind, no required pending":              {checksOf{merge: "BEHIND", nodes: []string{red}}, "lint (failure)"},
		"behind, the required passed, one running": {checksOf{merge: "BEHIND", requires: needs, nodes: []string{running, passed}}, "screens (in progress)"},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, queueRuleset, c.of)
			wantStopped(t, f, c.says)
		})
	}
}

func TestLandDoesNotArmWhereTheChecksCannotBeRead(t *testing.T) {
	many := checksOf{merge: "CLEAN", more: true, nodes: []string{passedRun("unit")}}
	for name, c := range map[string]struct {
		answer string
		says   []string
	}{
		"the forge refuses the read": {"!gh: Resource not accessible by personal access token", []string{"Resource not accessible", "read access to checks"}},
		"an answer with errors": {`{"data":{"repository":{"pullRequest":null,"object":null}},"errors":[{"type":"FORBIDDEN","message":"Resource not accessible by integration"}]}`,
			[]string{"Resource not accessible by integration", "read access to checks"}},
		"an answer that does not parse": {"<html>", []string{"does not parse"}},
		"no merge state":                {strings.Replace(checksOf{}.answer(), `"mergeStateStatus":"CLEAN",`, "", 1), []string{"mergeStateStatus"}},
		"no suites":                     {strings.Replace(checksOf{}.answer(), `"object":`, `"other":`, 1), []string{"check suites"}},
		"unstable with nothing listed":  {checksOf{merge: "UNSTABLE", nodes: []string{passedRun("unit")}}.answer(), []string{"UNSTABLE", "lists no check"}},
		"a cut list with none required": {many.answer(), []string{"first 100"}},
		"a cut suite list":              {checksOf{moreSuites: true}.answer(), []string{"first 100"}},
		"a suite of no readable state":  {checksOf{suites: []string{`{"databaseId":1,"workflowRun":{"workflow":{"id":"W","name":"ci"}},"checkRuns":{"totalCount":0}}`}}.answer(), []string{"status"}},
		"a change time that is no time": {checksOf{updated: "soon"}.answer(), []string{"updatedAt"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset)
			f.forge.checks = []string{c.answer}
			wantStopped(t, f, append([]string{"cannot be read", "nothing was armed"}, c.says...)...)
		})
	}
}

// UNKNOWN is the forge not done computing: land asks again, and gives up
// after a bounded number of readings.
func TestLandAsksAgainWhileTheMergeStateIsUnknown(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNKNOWN"}, checksOf{})
	if s, armed := enqueueOf(t, f, f.options()); !armed || len(f.slept) != 1 {
		t.Fatalf("enqueue step %+v, %d pauses: want one more reading, then the arming", s, len(f.slept))
	}
	f = checksFixture(t, noQueueRuleset, checksOf{merge: "UNKNOWN"})
	wantStopped(t, f, "has not computed", "abcd land again")
	if want := int(headWaitCap / headWaitInterval); len(f.slept) != want {
		t.Fatalf("%d pauses, want %d", len(f.slept), want)
	}
}

func TestLandRefusesChecksOfAnotherHead(t *testing.T) {
	other := strings.Repeat("b", 40)
	f := checksFixture(t, noQueueRuleset, checksOf{head: other})
	_, err := f.land(f.options())
	wantRefusal(t, err, short(other))
	wantRefusal(t, err, short(f.head()))
	wantRefusal(t, err, "abcd land again")
	if f.forge.called("pr", "merge") != 0 {
		t.Fatalf("forge calls %v, want nothing armed", f.forge.calls)
	}
}

// The checks matter only when land is about to arm. It does not disturb an
// existing arming, from this account or any other.
func TestAnArmingAlreadyThereIsLeftWhateverTheChecksSay(t *testing.T) {
	red := checksOf{merge: "UNSTABLE", nodes: []string{checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false)}}
	for name, view := range map[string]string{"own": viewCleanUn, "another account's": viewArmedByOther} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, red)
			f.forge.views = []string{view}
			res, err := f.land(f.options())
			if err != nil {
				t.Fatal(err)
			}
			if f.forge.called("pr", "merge") != 0 || step(t, res, "enqueue").Status != StatusDone {
				t.Fatalf("enqueue step %+v, calls %v: want the arming left as it is", step(t, res, "enqueue"), f.forge.calls)
			}
		})
	}
}

// A required run that was cancelled and run again is no required check left
// unpassed, so it is no hold of the forge's and the look still counts.
func TestAReplacedCancelledRequiredRunIsNoHold(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "BEHIND", nodes: []string{
		checkRunNode("unit", "COMPLETED", "CANCELLED", "ci", 100, 10, true),
		checkRunNode("unit", "COMPLETED", "SUCCESS", "ci", 101, 11, true),
		checkRunNode("screens", "IN_PROGRESS", "", "ci", 102, 11, false),
	}})
	wantStopped(t, f, "nothing was armed", "screens (in progress)")
}

// A required check that failed and passed in a newer run is no required check
// left unpassed: a check that still runs beside it is named and waited for.
func TestAReplacedFailedRequiredRunIsNoHold(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "BEHIND", nodes: []string{
		checkRunNode("unit", "COMPLETED", "FAILURE", "ci", 100, 10, true),
		checkRunNode("unit", "COMPLETED", "SUCCESS", "ci", 101, 11, true),
		checkRunNode("screens", "IN_PROGRESS", "", "ci", 102, 11, false),
	}})
	s, armed := enqueueOf(t, f, f.options())
	if armed || s.Status != StatusStopped {
		t.Fatalf("enqueue step %+v, calls %v: want nothing armed while a check runs", s, f.forge.calls)
	}
	wantSays(t, s.Note, "nothing was armed", "screens (in progress)")
	if strings.Contains(s.Note, "unit (failure)") {
		t.Fatalf("enqueue note %q names the replaced run", s.Note)
	}
}

// The forge takes a skipped or neutral run as passed, so a required run that
// failed is what holds a pull request only until a newer run of its name ends
// in a way the forge lets through, whatever that run's event. The older run
// still counts as failed: no newer pass took its place, so land names it.
func TestAnOldRequiredFailureANewerRunLetThroughIsNoHold(t *testing.T) {
	run := func(conclusion string, id, suite int) string {
		return checkRunNode("check", "COMPLETED", conclusion, "ci", id, suite, true)
	}
	failed := run("FAILURE", 100, 10)
	for name, newer := range map[string]string{
		"skipped":                  run("SKIPPED", 200, 11),
		"neutral":                  run("NEUTRAL", 200, 11),
		"passed, of another event": onEvent(run("SUCCESS", 200, 11), "push"),
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, checksOf{merge: "BLOCKED", requires: []string{"check"}, nodes: []string{failed, newer}})
			wantStopped(t, f, "a check failed", "check (failure)")
		})
	}
	// A failure newer than the skipped run is still what holds it.
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "BLOCKED", requires: []string{"check"}, nodes: []string{run("SKIPPED", 100, 10), run("FAILURE", 200, 11)}})
	if s, armed := enqueueOf(t, f, f.options()); !armed {
		t.Fatalf("enqueue step %+v, calls %v: want a newer required failure to hold, so armed", s, f.forge.calls)
	}
}

func TestAStopForAFailedCheckNamesThoseStillRunning(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: []string{
		checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false),
		checkRunNode("screens", "IN_PROGRESS", "", "ci", 102, 10, false),
		checkRunNode("deploy", "QUEUED", "", "ci", 103, 10, false),
	}})
	wantStopped(t, f, "a check failed: lint (failure)", "screens (in progress)", "deploy (queued)", "abcd land again")
}

// Land may arm under the forge's hold although something has failed. The note
// then names it, and keeps the words "not required" for checks that are not.
func TestAnArmingOnTheForgesHoldNamesAFailedCheckThatDoesNotHold(t *testing.T) {
	red := checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false)
	required := checkRunNode("check", "IN_PROGRESS", "", "ci", 102, 10, true)
	requiredRed := checkRunNode("check", "COMPLETED", "FAILURE", "ci", 102, 10, true)
	const says = "failed, but not required: lint (failure)"
	for name, c := range map[string]struct {
		of    checksOf
		names bool
	}{
		"an optional one":             {checksOf{merge: "BLOCKED", requires: []string{"check"}, nodes: []string{red, required}}, true},
		"beside a required failure":   {checksOf{merge: "BEHIND", nodes: []string{red, requiredRed}}, true},
		"a required failure alone":    {checksOf{merge: "BEHIND", nodes: []string{requiredRed}}, false},
		"a workflow with no run":      {checksOf{merge: "BLOCKED", requires: []string{"check"}, suites: []string{suiteNode("ci", "COMPLETED", "STARTUP_FAILURE", 10, 0)}}, false},
		"nothing failed, one running": {checksOf{merge: "BLOCKED", requires: []string{"check"}, nodes: []string{required}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, c.of)
			s, armed := enqueueOf(t, f, f.options())
			if !armed || s.Status != StatusDone {
				t.Fatalf("enqueue step %+v, calls %v: want armed", s, f.forge.calls)
			}
			if c.names {
				wantSays(t, s.Note, says)
			}
			if strings.Contains(s.Note, "not required") != c.names || strings.Contains(s.Note, "check (failure)") {
				t.Fatalf("enqueue note %q: want %q said: %t, and no required check among them", s.Note, says, c.names)
			}
		})
	}
}

// Required checks that cannot be read hold nothing by themselves: a blocked
// head with no check listed is armed on the empty list, and says so.
func TestLandSaysItSawNoCheckWhereTheRequiredOnesCannotBeRead(t *testing.T) {
	for name, c := range map[string]checksOf{
		"unread": {merge: "BLOCKED", noBase: true},
		"cut":    {merge: "BLOCKED", rulesCut: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, queueRuleset, c)
			s, armed := enqueueOf(t, f, f.options())
			if !armed || s.Status != StatusDone {
				t.Fatalf("enqueue step %+v, calls %v: want armed", s, f.forge.calls)
			}
			wantSays(t, s.Note, "land saw no check on this head")
		})
	}
}

// The merge state the checks read gives is newer than the one land read
// first: a conflict it reports is refused as land refuses a conflicting pull
// request, --ignore-checks or not.
func TestLandRefusesAConflictTheChecksReadReports(t *testing.T) {
	for _, ignore := range []bool{false, true} {
		f := checksFixture(t, noQueueRuleset, checksOf{merge: "DIRTY", nodes: []string{passedRun("unit")}})
		o := f.options()
		o.IgnoreChecks = ignore
		_, err := f.land(o)
		wantRefusal(t, err, "pull request #7 conflicts with main")
		wantRefusal(t, err, "settle the conflict, then run abcd land again")
		if f.forge.called("pr", "merge") != 0 {
			t.Fatalf("forge calls %v, want nothing armed", f.forge.calls)
		}
	}
}

// One required check keeps the pull request back while another's failure has
// been cleared by a later run. The cleared one gets its own mention.
func TestAnArmingOnTheForgesHoldNamesARequiredCheckANewerRunLetThrough(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "BLOCKED", requires: []string{"check", "screens"}, nodes: []string{
		checkRunNode("check", "COMPLETED", "FAILURE", "ci", 100, 10, true),
		checkRunNode("check", "COMPLETED", "SKIPPED", "ci", 200, 11, true),
		checkRunNode("screens", "IN_PROGRESS", "", "ci", 201, 11, true),
	}})
	s, armed := enqueueOf(t, f, f.options())
	if !armed || s.Status != StatusDone {
		t.Fatalf("enqueue step %+v, calls %v: want armed", s, f.forge.calls)
	}
	wantSays(t, s.Note, "failed, though a later run satisfied the forge: check (failure)")
	if strings.Contains(s.Note, "not required") {
		t.Fatalf("enqueue note %q calls a required check not required", s.Note)
	}
}
