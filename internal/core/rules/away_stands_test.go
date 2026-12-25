package rules

import (
	"encoding/json"
	"testing"
)

// TestAwayStands: a block stands when it is the one last sent, on every prompt
// but a backstop one, never in another repository, and never for a state
// written before the field.
func TestAwayStands(t *testing.T) {
	sig := BlockSignature("window", "block")
	if sig == BlockSignature("window", "block, changed") || sig == BlockSignature("another window", "block") ||
		BlockSignature("ab", "c") == BlockSignature("a", "bc") {
		t.Fatal("a changed part keeps the signature")
	}
	var old SessionState
	if err := json.Unmarshal([]byte(`{"count":3,"ledger":{},"away_sent":"`+sig+`"}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.AwayStands("repo", sig, 0) || old.AwayStands("repo", "", 0) {
		t.Error("a state written before the field reads as having sent the block")
	}
	for _, c := range []struct {
		count, backstop int
		want            bool
	}{
		{1, 0, true}, {13, 0, true}, {14, 0, false}, {15, 0, true}, {29, 0, false},
		{1, 3, true}, {2, 3, false}, {3, 3, true},
		// A larger configured interval never thins the block out.
		{14, 1_000_000, false}, {29, 1_000_000, false}, {14, 16, false}, {15, 16, true},
		// Nor does a smaller one that is no divisor of it: another repository the
		// session stands in may have taken the prompt this interval falls on.
		{12, 13, false}, {13, 13, true}, {14, 13, false}, {25, 13, false}, {29, 13, false},
	} {
		st := SessionState{Count: c.count, AwaySent: map[string]string{"repo": sig}}
		if got := st.AwayStands("repo", sig, c.backstop); got != c.want {
			t.Errorf("after %d prompts with a backstop of %d: stands = %v, want %v", c.count, c.backstop, got, c.want)
		}
		if st.AwayStands("another", sig, c.backstop) {
			t.Error("a block stands in a repository it was not sent for")
		}
	}
	if (SessionState{Count: 1, AwaySent: map[string]string{"repo": sig}}).AwayStands("repo", BlockSignature("window", "block, changed"), 0) {
		t.Error("a changed block stands")
	}
}

// TestInjectWithinKeepsAwaySent: the loader hands the field on, so a caller
// that saves the state it got back does not forget what was sent.
func TestInjectWithinKeepsAwaySent(t *testing.T) {
	prev := SessionState{AwaySent: map[string]string{"repo": "sig", "another": "other"}}
	res := InjectWithin(RuleSet{}, "hello", prev, 0, BracketUnknown, RulesBudget(0))
	if res.State.AwaySent["repo"] != "sig" || res.State.AwaySent["another"] != "other" {
		t.Errorf("AwaySent = %q", res.State.AwaySent)
	}
	// Setting one repository's mark leaves the other's, and the state before.
	res.State.MarkAway("repo", "")
	if _, there := res.State.AwaySent["repo"]; there || res.State.AwaySent["another"] != "other" || prev.AwaySent["repo"] != "sig" {
		t.Errorf("after the mark: %q, before it %q", res.State.AwaySent, prev.AwaySent)
	}
}
