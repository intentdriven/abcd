package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/heldcall"
)

// refusal_raisers_agents_test.go — the probes for the codes of `abcd agents`
// (TestRaisedByIsWhatTheVerbsRaise). The held sub-verb's refusals of a flag
// or a folder are plain probes; a watch stopped before any hold needs its
// wait to end, so that probe runs apart with the wait replaced by one that
// reports a cancelled context.

var _ = registerRaiserProbes("agents", agentsRaiserProbes)

// agentsRaiserProbes returns one probe for each of the verb's refusals.
func agentsRaiserProbes(t *testing.T) []raiserProbe {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, heldcall.SubagentsDir), 0o700); err != nil {
		t.Fatal(err)
	}
	stoppedWait := func(t *testing.T) {
		old := heldSleep
		heldSleep = func(context.Context, time.Duration) error { return context.Canceled }
		t.Cleanup(func() { heldSleep = old })
	}
	return []raiserProbe{
		probe("agents/held-no-session", "agents", "held"),
		probe("agents/held-below-floor", "agents", "held", "--session-dir", dir, "--after", "5m"),
		probe("agents/held-poll-too-short", "agents", "held", "--session-dir", dir, "--watch", "--poll", "10s"),
		probe("agents/held-unreadable", "agents", "held", "--session-dir", filepath.Join(dir, "absent")),
		probe("agents/held-watch-stopped", "agents", "held", "--session-dir", dir, "--watch", "--poll", "30s").apart(stoppedWait),
	}
}
