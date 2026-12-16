package fencetest

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// TestDoubleStandsInForAFence: a consumer that holds only the interface can
// check, wrap, clean up and read refusals through the double, and its refusals
// to do so come back as errors.
func TestDoubleStandsInForAFence(t *testing.T) {
	d := &Double{Evidence: fence.Evidence{Version: "1"}, Refused: []fence.Refusal{{Path: "/x", Tool: "sh"}}}
	var f fence.Fence = d
	ev, err := f.Check(context.Background(), nil, fence.Policy{Temp: "/trial"})
	if err != nil || ev.Version != "1" || len(d.Trials) != 1 || d.Trials[0].Temp != "/trial" {
		t.Fatalf("Check gave %+v, %v and kept %+v", ev, err, d.Trials)
	}
	c, err := f.Wrap(fence.Policy{Temp: "/t"}, []string{"a", "b"}, []string{"K=v"})
	if err != nil || !slices.Equal(c.Argv, []string{"a", "b"}) || !slices.Equal(c.Env, []string{"K=v"}) {
		t.Fatalf("Wrap gave %+v, %v", c, err)
	}
	if err := c.Cleanup(); err != nil || d.Cleaned != 1 || len(d.Wrapped) != 1 || d.Wrapped[0].Temp != "/t" {
		t.Fatalf("after one wrap: cleanup %v, cleaned %d, kept %+v", err, d.Cleaned, d.Wrapped)
	}
	if got := f.Refusals(nil, nil); len(got) != 1 || got[0].Path != "/x" {
		t.Fatalf("Refusals gave %+v", got)
	}
	d.WrapErr = errors.New("no fence")
	if _, err := f.Wrap(fence.Policy{}, nil, nil); !errors.Is(err, d.WrapErr) || len(d.Wrapped) != 1 {
		t.Fatalf("a refused wrap gave %v and kept %d policies", err, len(d.Wrapped))
	}
}
