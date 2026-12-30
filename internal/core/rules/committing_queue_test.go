package rules

import (
	"strings"
	"testing"
)

// TestCommittingSaysWhatAPushAfterArmingNeeds: a merge queue merges the head it
// took, so a push after auto-merge is armed can be dropped while the pull
// request still reads merged. Every repository with a queue is exposed, so the
// shipped COMMITTING domain carries the rule (iss-2609181223354098). It says
// whose arming an agent may take off, what `abcd land` takes off itself, and how
// the last step is checked where a queue rewrites the commits.
func TestCommittingSaysWhatAPushAfterArmingNeeds(t *testing.T) {
	res := Inject(Defaults(), "arm auto-merge, then push to the branch again", SessionState{}, 0, BracketUnknown)
	low := strings.ToLower(res.Text)
	for _, want := range []string{
		"## committing",
		"merge queue",
		"do not push",
		"disarm",
		"re-arm",
		"only an arming you or your person made",
		"ask before",
		"`abcd land`",
		"withdraws the arming itself",
		"another account's",
		"receipt or approval",
		"before deleting the branch",
		"merged commit contains your last local commit",
		"squash or rebase",
		"compare the changes",
	} {
		if !strings.Contains(low, want) {
			t.Errorf("the rendered domain does not say %q:\n%s", want, res.Text)
		}
	}
}

// TestCommittingStillArrivesWhole: the domain renders every one of its rules
// within the turn's rules budget when a prompt recalls it alone.
func TestCommittingStillArrivesWhole(t *testing.T) {
	rs := Defaults()
	committing, ok := rs.Lookup("COMMITTING")
	if !ok {
		t.Fatal("COMMITTING domain missing from the bundled defaults")
	}
	res := Inject(rs, "*COMMITTING", SessionState{}, 0, BracketUnknown)
	if len(res.Text) > RulesBudget(0) {
		t.Fatalf("%d bytes, over %d", len(res.Text), RulesBudget(0))
	}
	for _, rule := range committing.Rules {
		if !strings.Contains(res.Text, rule) {
			t.Errorf("rule not sent whole: %q", rule)
		}
	}
}
