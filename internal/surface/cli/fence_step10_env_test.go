package cli

import (
	"context"
	"strings"
	"testing"
)

// TestAFencedRunNamesTheVariablesItsAgentsAreNotGiven: every fenced run and
// interview says once, by name and never with a value, which of the person's
// variables its agents are not given.
func TestAFencedRunNamesTheVariablesItsAgentsAreNotGiven(t *testing.T) {
	seamFence(t, "darwin")
	fenceGoOld = func(context.Context, string) bool { return false }
	t.Setenv("ABCD_PERSONS_OWN", "a-value-of-theirs")
	t.Setenv("ANTHROPIC_API_KEY", "a-key")
	for name, c := range map[string]struct {
		ask     fenceAsk
		keyLeft bool
	}{
		"an interview": {fenceAsk{prefix: "abcd reflect"}, false},
		"a build":      {fenceAsk{prefix: "abcd build", checks: true, tests: true}, false},
		"a drive":      {fenceAsk{prefix: "abcd drain --drive", checks: true, tests: true, walled: true}, true},
	} {
		var said strings.Builder
		cmd := installCommand()
		cmd.SetErr(&said)
		fenceSayFenced(cmd, c.ask)
		fenceSayFenced(cmd, c.ask)
		out := said.String()
		if n := strings.Count(out, "ABCD_PERSONS_OWN"); n != 1 {
			t.Errorf("%s: the variable was named %d times:\n%s", name, n, out)
		}
		if strings.Contains(out, "a-value-of-theirs") || strings.Contains(out, "a-key") {
			t.Errorf("%s: a value was said:\n%s", name, out)
		}
		if got := strings.Contains(out, "ANTHROPIC_API_KEY"); got != c.keyLeft {
			t.Errorf("%s: the key named as left out is %v, want %v:\n%s", name, got, c.keyLeft, out)
		}
	}
}

// TestEveryFencedRunIsToldTheRuledLimit: each kind of fenced run and interview
// is told once, before its agents start, that the fence does not hold what an
// installed background service does, and is not told it is the only limit.
func TestEveryFencedRunIsToldTheRuledLimit(t *testing.T) {
	seamFence(t, "darwin")
	fenceGoOld = func(context.Context, string) bool { return false }
	for name, ask := range map[string]fenceAsk{
		"an interview":        {prefix: "abcd reflect"},
		"a run with no tests": {prefix: "abcd drain", checks: true},
		"a build":             {prefix: "abcd build", checks: true, tests: true},
		"a drive":             {prefix: "abcd drain --drive", checks: true, tests: true, walled: true},
	} {
		var said strings.Builder
		cmd := installCommand()
		cmd.SetErr(&said)
		fenceSayFenced(cmd, ask)
		fenceSayFenced(cmd, ask)
		out := said.String()
		if n := strings.Count(out, "can start a background service already installed on your account, "+
			"and what that service does is not held by the fence"); n != 1 {
			t.Errorf("%s: the limit was said %d times:\n%s", name, n, out)
		}
		if strings.Contains(out, "only limit") || strings.Contains(out, "one limit") {
			t.Errorf("%s: the limit is said as the only one:\n%s", name, out)
		}
	}
}
