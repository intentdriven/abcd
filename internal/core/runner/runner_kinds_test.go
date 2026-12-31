package runner

import (
	"context"
	"errors"
	"testing"
)

// TestARunnerNameWithNoEntryStartsNothing: a name abcd builds no adapter for is
// never started as claude (iss-2612241133342921): it runs nothing and says so.
func TestARunnerNameWithNoEntryStartsNothing(t *testing.T) {
	c := mustLoad(t, "", "")
	a := c.adapter(RunnerConfig{Name: "nobody"})
	if a.Name() != "nobody" {
		t.Fatalf("the adapter for an unknown name is %q, want %q", a.Name(), "nobody")
	}
	_, _, err := a.Run(context.Background(), Request{Role: "ruthless-reviewer"})
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonAbsent || !fl.Unstarted {
		t.Fatalf("run = %v, want an absent runner that started nothing", err)
	}
}
