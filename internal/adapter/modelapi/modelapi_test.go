package modelapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"testing"
	"time"
)

// TestNoOptionAsksNothing: a call built with no option sets no limit and
// asks for no log-probabilities, so each adapter keeps its own defaults.
func TestNoOptionAsksNothing(t *testing.T) {
	o := Collect()
	if o.Total != 0 || o.FirstByte != 0 || o.Idle != 0 || o.TopLogprobs != 0 || o.Sink != nil {
		t.Fatalf("no option collected %+v, want the zero options", o)
	}
}

// TestALimitOptionKeepsTheLastPositiveValue: a limit of zero or less is no
// ask, so it never undoes one given before it; a later positive one wins.
func TestALimitOptionKeepsTheLastPositiveValue(t *testing.T) {
	o := Collect(
		WithTimeout(time.Hour), WithTimeout(0),
		WithFirstByteTimeout(time.Minute), WithFirstByteTimeout(-time.Second),
		WithIdleTimeout(time.Second), WithIdleTimeout(2*time.Second),
	)
	if o.Total != time.Hour {
		t.Errorf("total = %v, want the hour a zero did not undo", o.Total)
	}
	if o.FirstByte != time.Minute {
		t.Errorf("first byte = %v, want the minute a negative did not undo", o.FirstByte)
	}
	if o.Idle != 2*time.Second {
		t.Errorf("idle = %v, want the later positive limit", o.Idle)
	}
	if o := Collect(WithTimeout(-1), WithFirstByteTimeout(0), WithIdleTimeout(0)); o.Total != 0 || o.FirstByte != 0 || o.Idle != 0 {
		t.Errorf("limits of zero or less alone collected %+v, want none set", o)
	}
}

// TestTheLogprobOptionAsksOnlyWithASinkAndBoundsTheCount: a nil sink or a
// count below one asks nothing, and a count above the ceiling asks the
// ceiling.
func TestTheLogprobOptionAsksOnlyWithASinkAndBoundsTheCount(t *testing.T) {
	called := false
	sink := LogprobSink(func([]TokenLogprob, bool) { called = true })
	if o := Collect(WithTopLogprobs(5, nil)); o.TopLogprobs != 0 || o.Sink != nil {
		t.Errorf("a nil sink asked %+v, want nothing", o)
	}
	if o := Collect(WithTopLogprobs(0, sink)); o.TopLogprobs != 0 || o.Sink != nil {
		t.Errorf("a count of zero asked %+v, want nothing", o)
	}
	o := Collect(WithTopLogprobs(MaxTopLogprobs+30, sink))
	if o.TopLogprobs != MaxTopLogprobs || o.Sink == nil {
		t.Fatalf("an oversized count asked %d alternatives, want the ceiling %d", o.TopLogprobs, MaxTopLogprobs)
	}
	o.Sink(nil, false)
	if !called {
		t.Error("the collected sink is not the one handed in")
	}
	if o := Collect(WithTopLogprobs(3, sink), WithTopLogprobs(0, sink)); o.TopLogprobs != 3 {
		t.Errorf("an empty ask after a real one left %d alternatives, want 3", o.TopLogprobs)
	}
}

// TestThePromptHashIsTheTwoRoleRendering pins the brief's hash to the
// two-role rendering every receipt has recorded it by, so moving it here
// changes no recorded hash.
func TestThePromptHashIsTheTwoRoleRendering(t *testing.T) {
	b := Brief{Instructions: "judge it", Input: "the request"}
	raw, err := json.Marshal([]map[string]string{
		{"role": "system", "content": b.Instructions},
		{"role": "user", "content": b.Input},
	})
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if got, want := PromptSHA256(b), hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("PromptSHA256 = %s, want %s", got, want)
	}
}

// TestReadableCostKeepsOnlyAFiniteCostOfZeroOrMore.
func TestReadableCostKeepsOnlyAFiniteCostOfZeroOrMore(t *testing.T) {
	for c, want := range map[float64]bool{0: true, 0.25: true, -0.01: false, math.Inf(1): false, math.Inf(-1): false, math.NaN(): false} {
		if ReadableCost(c) != want {
			t.Errorf("ReadableCost(%v) = %v, want %v", c, !want, want)
		}
	}
}
