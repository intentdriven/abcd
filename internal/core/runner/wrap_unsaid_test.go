package runner

import (
	"context"
	"errors"
	"testing"
)

// unfencedClaude is a claude adapter as a configuration that does not ask for
// the fence builds it.
func unfencedClaude(route string) *ClaudeCLI {
	c := newClaude(route)
	c.fencing = fenceWord{said: true}
	return c
}

// TestAClaudeAdapterNobodySaidAWordAboutStartsNothing: an adapter built past
// the configuration has no word on the fence, and starts nothing.
func TestAClaudeAdapterNobodySaidAWordAboutStartsNothing(t *testing.T) {
	f := newFake(t, "ok", Claude)
	_, _, err := newClaude("").Run(context.Background(), f.request("scribe"))
	var fl *Failure
	if !errors.As(err, &fl) || fl.Reason != ReasonFenced {
		t.Fatalf("it ended %v", err)
	}
	if f.launched(Claude) {
		t.Error("the harness was started")
	}
}
