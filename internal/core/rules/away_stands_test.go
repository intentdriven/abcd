package rules

import (
	"encoding/json"
	"testing"
)

// TestAwayStands: a block stands when it is the one last sent, on every prompt
// but a backstop one, and never for a state written before the field.
func TestAwayStands(t *testing.T) {
	sig := BlockSignature("window", "block")
	if sig == BlockSignature("window", "block, changed") || sig == BlockSignature("another window", "block") ||
		BlockSignature("ab", "c") == BlockSignature("a", "bc") {
		t.Fatal("a changed part keeps the signature")
	}
	var old SessionState
	if err := json.Unmarshal([]byte(`{"count":3,"ledger":{}}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.AwayStands(sig, 0) || old.AwayStands("", 0) {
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
	} {
		st := SessionState{Count: c.count, AwaySent: sig}
		if got := st.AwayStands(sig, c.backstop); got != c.want {
			t.Errorf("after %d prompts with a backstop of %d: stands = %v, want %v", c.count, c.backstop, got, c.want)
		}
	}
	if (SessionState{Count: 1, AwaySent: sig}).AwayStands(BlockSignature("window", "block, changed"), 0) {
		t.Error("a changed block stands")
	}
}

// TestInjectWithinKeepsAwaySent: the loader hands the field on, so a caller
// that saves the state it got back does not forget what was sent.
func TestInjectWithinKeepsAwaySent(t *testing.T) {
	res := InjectWithin(RuleSet{}, "hello", SessionState{AwaySent: "sig"}, 0, BracketUnknown, RulesBudget(0))
	if res.State.AwaySent != "sig" {
		t.Errorf("AwaySent = %q", res.State.AwaySent)
	}
}
