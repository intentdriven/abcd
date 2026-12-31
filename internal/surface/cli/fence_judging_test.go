package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// TestAJudgementAFencedRunEndedIsNotAskedOfTheHost: a move that leaves such a
// request awaited names the drain as what to run next, never an answer by hand.
func TestAJudgementAFencedRunEndedIsNotAskedOfTheHost(t *testing.T) {
	res := loop.DrainResult{Judging: &loop.DrainJudging{Issue: "iss-1", Request: "r.md", Answer: "a.json", FencedEnd: true}}
	if run := drainMoveRun(res, nil, time.Time{}); string(run.Command) != "abcd drain" {
		t.Errorf("run next: %q", run.Command)
	}
	if mode := drainMoveMode(res); strings.Contains(mode, "asked") {
		t.Errorf("the mode is %q", mode)
	}
}
