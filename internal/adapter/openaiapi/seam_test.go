package openaiapi

import (
	"errors"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// TestTheNeutralTypesAreTheSeams: the adapter's neutral types, sentinels and
// options are the model-API seam's own, so a caller holding one holds the
// other and a later adapter shares them (spc-2612081304326083 step 1).
func TestTheNeutralTypesAreTheSeams(t *testing.T) {
	var (
		_ modelapi.Brief        = Brief{}
		_ modelapi.Result       = Result{}
		_ *modelapi.Usage       = &Usage{}
		_ modelapi.TokenLogprob = TokenLogprob{}
		_ modelapi.LogprobSink  = LogprobSink(nil)
		_ modelapi.Option       = WithTimeout(time.Second)
	)
	for _, pair := range [][2]error{
		{ErrUnreachable, modelapi.ErrUnreachable},
		{ErrNoAnswer, modelapi.ErrNoAnswer},
		{ErrBriefCounted, modelapi.ErrBriefCounted},
	} {
		if !errors.Is(pair[0], pair[1]) || !errors.Is(pair[1], pair[0]) {
			t.Errorf("%v is not the seam's own sentinel %v", pair[0], pair[1])
		}
	}
	if MaxTopLogprobs != modelapi.MaxTopLogprobs {
		t.Errorf("MaxTopLogprobs = %d, the seam's ceiling is %d", MaxTopLogprobs, modelapi.MaxTopLogprobs)
	}
	b := Brief{Instructions: "i", Input: "u"}
	if PromptSHA256(b) != modelapi.PromptSHA256(b) {
		t.Error("the adapter hashes a brief otherwise than the seam")
	}
}

// TestNewTakesItsLimitsFromTheSeamOptions: the options a caller collects
// through the seam set the client's limits and log-probability ask exactly as
// the adapter's own did.
func TestNewTakesItsLimitsFromTheSeamOptions(t *testing.T) {
	sink := modelapi.LogprobSink(func([]modelapi.TokenLogprob, bool) {})
	c, err := New("https://example.com/v1", "k",
		modelapi.WithTimeout(time.Hour), WithTimeout(0),
		modelapi.WithFirstByteTimeout(time.Minute),
		modelapi.WithIdleTimeout(time.Second),
		modelapi.WithTopLogprobs(99, sink))
	if err != nil {
		t.Fatal(err)
	}
	if c.timeout != time.Hour || c.firstByte != time.Minute || c.idle != time.Second {
		t.Errorf("limits = %v/%v/%v, want 1h/1m/1s", c.timeout, c.firstByte, c.idle)
	}
	if c.topLogprobs != MaxTopLogprobs || c.logprobSink == nil {
		t.Errorf("log-probability ask = %d (sink set %v), want %d with the sink", c.topLogprobs, c.logprobSink != nil, MaxTopLogprobs)
	}
	d, err := New("https://example.com/v1", "k")
	if err != nil {
		t.Fatal(err)
	}
	if d.timeout != DefaultTotalTimeout || d.firstByte != DefaultFirstByteTimeout || d.idle != DefaultIdleTimeout || d.topLogprobs != 0 || d.logprobSink != nil {
		t.Errorf("no option left %v/%v/%v and ask %d, want the defaults and no ask", d.timeout, d.firstByte, d.idle, d.topLogprobs)
	}
}
