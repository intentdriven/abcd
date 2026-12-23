package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// TestAKilledLaunchKeepsWhatItSpent: a launch killed at its bound writes no
// closing event, so the cost it would have reported there never comes. Its
// fallback receipt carries what its transcript shows instead: claude's tokens,
// summed once per message, with the launch charged as one agent run since no
// cost shows; opencode's tokens and the cost its finished steps carried. The
// run's tally counts both (iss-2611021751406429).
func TestAKilledLaunchKeepsWhatItSpent(t *testing.T) {
	for _, tc := range []struct {
		runner string
		usage  oracle.Usage
		cost   *oracle.Cost
		runs   int
	}{
		{Claude, oracle.Usage{PromptTokens: 107, CompletionTokens: 23, CacheReadTokens: 2100, CacheWriteTokens: 50}, nil, 1},
		{OpenCode, oracle.Usage{PromptTokens: 300, CompletionTokens: 50, CacheReadTokens: 10, CacheWriteTokens: 2},
			&oracle.Cost{Amount: 0.75, Unit: oracle.CostUSD}, 0},
	} {
		t.Run(tc.runner, func(t *testing.T) {
			f := newFake(t, "spend-hang", Claude, OpenCode)
			machine := `{"roles":{"ruthless-reviewer":{"runner":"` + tc.runner + `"}},` + strings.TrimPrefix(routedMachine, "{")
			var h *harness
			var out Outcome
			launchUntilSpoken(t, f.log, fakeSpoke, time.Second, func(bound time.Duration) error {
				h = newHarness(t, mustLoad(t, machine, ""), true)
				req := f.request("ruthless-reviewer")
				req.Timeout = bound
				var err error
				if out, err = h.d.Dispatch(context.Background(), req); err != nil {
					t.Fatal(err)
				}
				return failureOf(out)
			})
			if !out.Handoff || len(h.receipts) != 1 {
				t.Fatalf("outcome = %+v, receipts %v; want one fallback to the host", out, h.receipts)
			}
			if out.Failure == nil || !errors.Is(out.Failure, ErrKilled) {
				t.Errorf("the outcome's failure = %v, want the kill", out.Failure)
			}
			s := h.receipts[0].Spent
			if s == nil {
				t.Fatal("the killed launch's fallback receipt carries no spend: it was dropped")
			}
			if s.Usage == nil || *s.Usage != tc.usage {
				t.Errorf("usage = %+v, want %+v", s.Usage, tc.usage)
			}
			if (s.Cost == nil) != (tc.cost == nil) || s.Cost != nil && *s.Cost != *tc.cost {
				t.Errorf("cost = %+v, want %+v", s.Cost, tc.cost)
			}
			if s.ChargedRuns != tc.runs {
				t.Errorf("charged runs = %d, want %d", s.ChargedRuns, tc.runs)
			}
			c := Tally(h.receipts)
			if c.ChargedRuns != tc.runs || (tc.cost != nil && c.CostUSD != tc.cost.Amount) {
				t.Errorf("tally = %+v, want the spend counted", c)
			}
		})
	}
}

// TestAFakeSlowToSpeakIsLaunchedAgain: a fake killed before it had said
// anything is launched again under a longer limit, and the launch it did speak
// in is the one judged (iss-2612230107083257). The first launch's fake says
// nothing and sleeps past every limit, so no machine's speed decides whether
// there is a second.
func TestAFakeSlowToSpeakIsLaunchedAgain(t *testing.T) {
	f := newFake(t, "sleeper", Claude)
	var c *Config
	launches := 0
	launchUntilSpoken(t, f.log, fakeSpoke, time.Second/2, func(bound time.Duration) error {
		launches++
		mode := "spend-hang"
		if launches == 1 {
			mode = "sleeper"
		}
		t.Setenv(fakeModeEnv, mode)
		c = mustLoad(t, claudeRoute, "")
		req := f.request("ruthless-reviewer")
		req.Timeout = bound
		out, err := newHarness(t, c, true).d.Dispatch(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		return failureOf(out)
	})
	if launches < 2 {
		t.Errorf("launches = %d, want the one killed before the fake spoke and another", launches)
	}
	if e := oneEntry(t, c); e.Outcome != OutcomeStopped || e.Usage == nil || e.Usage.PromptTokens != 107 {
		t.Errorf("entry = %+v", e)
	}
}

// TestOnlyAKillBeforeTheFakeSpokeLaunchesAgain: a launch that was not killed,
// whether it failed or not, and one that left its marker are each judged as they
// stand (iss-2612230107083257). Each case's launch leaves the marker from its
// second turn on, so one wrongly run again shows as a second launch.
func TestOnlyAKillBeforeTheFakeSpokeLaunchesAgain(t *testing.T) {
	killed := failAt(ErrKilled, Claude, ReasonFailed, "killed")
	for _, tc := range []struct {
		name     string
		failure  error
		spoke    bool
		launches int
	}{
		{"no failure", nil, false, 1},
		{"a failure that is no kill", fail(Claude, ReasonFailed, "it could not be started"), false, 1},
		{"a kill after it spoke", killed, true, 1},
		{"a kill before it spoke", killed, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			launches := 0
			launchUntilSpoken(t, dir, fakeSpoke, time.Second, func(time.Duration) error {
				launches++
				if tc.spoke || launches > 1 {
					if err := os.WriteFile(filepath.Join(dir, fakeSpoke), nil, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				return tc.failure
			})
			if launches != tc.launches {
				t.Errorf("launches = %d, want %d", launches, tc.launches)
			}
		})
	}
}

// TestAFailureThatIsNoKillCarriesNoSpend: a harness that exits on its own
// reports what it reports; only a kill is read for its spend.
func TestAFailureThatIsNoKillCarriesNoSpend(t *testing.T) {
	f := newFake(t, "exit1", Claude, OpenCode)
	h := newHarness(t, mustLoad(t, routed(routedMachine), ""), true)
	out, err := h.d.Dispatch(context.Background(), f.request("ruthless-reviewer"))
	if err != nil {
		t.Fatal(err)
	}
	if len(h.receipts) != 1 || h.receipts[0].Spent != nil || errors.Is(out.Failure, ErrKilled) {
		t.Fatalf("receipts = %+v, failure %v; want one with no spend and no kill", h.receipts, out.Failure)
	}
}
