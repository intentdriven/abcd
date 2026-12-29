package landing

import (
	"strings"
	"testing"
)

// personOnly is how a message that names --ignore-checks words it.
const personOnly = "overriding this is for the person alone, with abcd land --ignore-checks"

// A list cut at 100 is relied on only if it includes a required check and the
// merge state says every required check passed and the pull request can merge.
// BLOCKED from an outstanding review, and BEHIND, could each conceal a failure
// further down the list.
func TestACutListIsTrustedOnlyWhenCleanWithARequiredCheck(t *testing.T) {
	required := []string{checkRunNode("check", "COMPLETED", "SUCCESS", "ci", 100, 10, true)}
	for _, merge := range []string{"CLEAN", "HAS_HOOKS"} {
		f := checksFixture(t, noQueueRuleset, checksOf{merge: merge, more: true, nodes: required})
		if s, armed := enqueueOf(t, f, f.options()); !armed {
			t.Fatalf("%s: enqueue step %+v: want a required check among the first 100 trusted", merge, s)
		}
	}
	for name, c := range map[string]checksOf{
		"a review missing":     {merge: "BLOCKED", review: "REVIEW_REQUIRED", more: true, nodes: required},
		"behind":               {merge: "BEHIND", more: true, nodes: required},
		"unstable":             {merge: "UNSTABLE", more: true, nodes: required},
		"clean, none required": {more: true, nodes: []string{passedRun("unit")}},
		"a cut suite list":     {moreSuites: true, nodes: required},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, c)
			wantStopped(t, f, "first 100", personOnly)
		})
	}
}

// A stop for a failed check names the flag as the person's alone.
func TestAStopNamesTheFlagAsThePersonsAlone(t *testing.T) {
	f := checksFixture(t, noQueueRuleset, checksOf{merge: "UNSTABLE", nodes: []string{
		checkRunNode("lint", "COMPLETED", "FAILURE", "ci", 101, 10, false),
	}})
	s, _ := enqueueOf(t, f, f.options())
	wantSays(t, s.Note, personOnly, "abcd land again")
	if strings.Contains(s.Note, "typed by you") {
		t.Fatalf("enqueue note %q addresses the flag to whoever reads it", s.Note)
	}
}

// Another run can help with a cut list in one case: the checks alone were cut,
// the part read holds a required one, and the forge does not yet call the pull
// request clean. The stop then offers that before it mentions the flag. Nothing
// of the kind helps when the suites were cut.
func TestACutListSaysToRunLandAgainOnlyWhereCleanWouldArm(t *testing.T) {
	const again = "after the forge reports the pull request clean, run abcd land once more"
	required := []string{checkRunNode("check", "COMPLETED", "SUCCESS", "ci", 100, 10, true)}
	for name, c := range map[string]struct {
		of    checksOf
		again bool
	}{
		"a review missing":      {checksOf{merge: "BLOCKED", review: "REVIEW_REQUIRED", more: true, nodes: required}, true},
		"behind":                {checksOf{merge: "BEHIND", more: true, nodes: required}, true},
		"clean already":         {checksOf{more: true, nodes: []string{passedRun("unit")}}, false},
		"none required among":   {checksOf{merge: "BEHIND", more: true, nodes: []string{passedRun("unit")}}, false},
		"the suites cut too":    {checksOf{merge: "BEHIND", more: true, moreSuites: true, nodes: required}, false},
		"the suites alone, cut": {checksOf{merge: "BEHIND", moreSuites: true, nodes: required}, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := checksFixture(t, noQueueRuleset, c.of)
			s, armed := enqueueOf(t, f, f.options())
			if armed || s.Status != StatusStopped {
				t.Fatalf("enqueue step %+v, calls %v: want nothing armed", s, f.forge.calls)
			}
			wantSays(t, s.Note, "first 100", personOnly)
			if at := strings.Index(s.Note, again); (at >= 0) != c.again || at > strings.Index(s.Note, personOnly) {
				t.Fatalf("enqueue note %q: want %q said before the flag: %t", s.Note, again, c.again)
			}
		})
	}
}
